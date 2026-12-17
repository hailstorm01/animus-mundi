package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Card tests for Chainbreaker Phalanx (T-0204), written from the CSV rules text
// in data/cards/units-and-structures-path.csv: Path Unit, Infantry,
// Chainbreaker, R4 T0, deploys to Reserves, 4/5, "Whenever this unit moves to
// the Main Theater, you may move chosen allied unit from your Reserves to the
// Main Theater. That unit gains 2 armor."
// Rules: FR-ZON-002 and SVY-R1 (what counts as moving: a deploy does not),
// FR-TGT-001 and FR-TGT-003 (legal targets; SVY-R25, SVY-R26: the armor step
// still applies to the unit the move step just moved), FR-MOD-001 section 7
// and SVY-R9 ("you may" is asked as the trigger is placed, a decline or
// timeout means it is not placed), FR-TRG-003 and FR-TRG-004 (a moved unit
// fires its own trigger, placed after the first one resolves).

// phalanxScene has the real Phalanx and a plain allied unit X in player 0's
// Reserves.
func phalanxScene(t *testing.T) (s *Scene, p, x *Asset) {
	t.Helper()
	s = NewScene(t)
	p = s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	x = s.Put(0, ZoneReserves, Unit("X", 2, 4, ability.Keywords{}))
	return s, p, x
}

// Covers: FR-ZON-002, FR-TGT-003, SVY-R25
func TestCard_ChainbreakerPhalanx_MarchMovesChosenUnitAndArmorsIt(t *testing.T) {
	s, p, x := phalanxScene(t)
	PhalanxChooser(s, Yes, x)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
	if got := s.G.Asset(p.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the March moves the Phalanx to the Main Theater, got %v", got)
	}
	if got := s.G.Asset(x.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Errorf("the chosen allied unit moves from Reserves to the Main Theater (FR-ZON-002): %v", got)
	}
	if x.Armor != 2 {
		t.Errorf("the moved unit gains 2 armor although it no longer matches the slot's zone (SVY-R25, SVY-R26): armor %d, want 2", x.Armor)
	}
	if p.Armor != 0 {
		t.Errorf("the Phalanx gains no armor, only the chosen unit does: armor %d, want 0", p.Armor)
	}
	if n := CountKind(s.Asked(0), DecideOptional); n != 1 {
		t.Errorf("'you may' is asked once, as the trigger is placed (SVY-R9): asked %d times", n)
	}
	s.WantSettled("a Phalanx March that moves a unit")
}

// Covers: SVY-R48, FR-MOD-001
func TestCard_ChainbreakerPhalanx_NoAlliedUnitInReservesAsksNothing(t *testing.T) {
	s := NewScene(t)
	p := s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	PhalanxChooser(s, Yes)
	items := RecordPlaced(s)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
	if got := s.G.Asset(p.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the March moves the Phalanx to the Main Theater, got %v", got)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no allied unit in Reserves, so the 'you may' could do nothing and is not asked (SVY-R48): asked %d times", n)
	}
	for _, it := range *items {
		if it.Kind == StackAbility && it.Source == p.ID {
			t.Errorf("the trigger is not placed (SVY-R48): placed %+v", it)
		}
	}
}

// Covers: SVY-R9, FR-MOD-001
func TestCard_ChainbreakerPhalanx_DeclineIsNotPlaced(t *testing.T) {
	cases := []struct {
		name   string
		answer Answer
	}{
		{"decline", No},
		{"timeout", Answer{Timeout: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, p, x := phalanxScene(t)
			PhalanxChooser(s, tc.answer, x)
			items := RecordPlaced(s)
			s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
			if got := s.G.Asset(p.ID); got == nil || got.Zone != ZoneMainTheater {
				t.Fatalf("precondition: the March moves the Phalanx, got %v", got)
			}
			if n := CountKind(s.Asked(0), DecideOptional); n != 1 {
				t.Errorf("'you may' is asked once: asked %d times (SVY-R9)", n)
			}
			if n := CountKind(s.Asked(0), DecideTarget); n != 0 {
				t.Errorf("a declined or timed-out 'you may' is not placed, so no target is asked for: asked %d times (SVY-R9, FR-MOD-001)", n)
			}
			for _, it := range *items {
				if it.Kind == StackAbility && it.Source == p.ID {
					t.Errorf("a declined or timed-out trigger is not placed: placed %+v (SVY-R9)", it)
				}
			}
			if got := s.G.Asset(x.ID); got == nil || got.Zone != ZoneReserves {
				t.Errorf("X stays in Reserves: %v", got)
			}
			if x.Armor != 0 {
				t.Errorf("X gains no armor: %d", x.Armor)
			}
			s.WantSettled("a declined Phalanx trigger")
		})
	}
}

// Covers: FR-ZON-002
func TestCard_ChainbreakerPhalanx_MarchToReservesFiresNothing(t *testing.T) {
	s := NewScene(t)
	p := s.Put(0, ZoneMainTheater, s.Card("Chainbreaker Phalanx"))
	x := s.Put(0, ZoneReserves, Unit("X", 2, 4, ability.Keywords{}))
	PhalanxChooser(s, Yes, x)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
	if got := s.G.Asset(p.ID); got == nil || got.Zone != ZoneReserves {
		t.Fatalf("precondition: the March moves the Phalanx to Reserves, got %v", got)
	}
	if len(s.Asked(0)) != 0 {
		t.Errorf("moving to Reserves is not moving to the Main Theater, so nothing is asked: %v (FR-ZON-002)", KindsOf(s.Asked(0)))
	}
	if got := s.G.Asset(x.ID); got == nil || got.Zone != ZoneReserves || x.Armor != 0 {
		t.Errorf("X does not move and gains no armor: %v armor %d", got, x.Armor)
	}
	s.WantSettled("a Phalanx March to Reserves")
}

// Covers: SVY-R1
func TestCard_ChainbreakerPhalanx_DeployFiresNothing(t *testing.T) {
	s := NewScene(t)
	x := s.Put(0, ZoneReserves, Unit("X", 2, 4, ability.Keywords{}))
	s.G.Players[0].Req, s.G.Players[0].Tac = 4, 0
	PhalanxChooser(s, Yes, x)
	s.DeployFromHand(0, s.Card("Chainbreaker Phalanx"))
	if len(s.Asked(0)) != 0 {
		t.Errorf("deploying is entering the battlefield, not moving, so nothing is asked: %v (SVY-R1)", KindsOf(s.Asked(0)))
	}
	if got := s.G.Asset(x.ID); got == nil || got.Zone != ZoneReserves || x.Armor != 0 {
		t.Errorf("X does not move and gains no armor: %v armor %d", got, x.Armor)
	}
	s.WantSettled("a Phalanx deploy")
}

// Covers: FR-TGT-001, FR-TGT-003
func TestCard_ChainbreakerPhalanx_OnlyAlliedUnitsInReserves(t *testing.T) {
	s := NewScene(t)
	p := s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	enemy := s.Put(1, ZoneReserves, Unit("Enemy", 2, 4, ability.Keywords{}))
	front := s.Put(0, ZoneMainTheater, Unit("Front", 2, 4, ability.Keywords{}))
	PhalanxChooser(s, Yes, enemy, front)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
	for _, d := range s.Asked(0) {
		if d.Kind != DecideTarget {
			continue
		}
		for _, o := range d.Options {
			if o.Ref == enemy.ID || o.Ref == front.ID {
				t.Errorf("only allied units in your Reserves are legal targets: option %+v offered (FR-TGT-001)", o)
			}
		}
	}
	if got := s.G.Asset(enemy.ID); got == nil || got.Zone != ZoneReserves || enemy.Armor != 0 {
		t.Errorf("the opposing unit does not move and gains no armor: %v armor %d", got, enemy.Armor)
	}
	if got := s.G.Asset(front.ID); got == nil || got.Zone != ZoneMainTheater || front.Armor != 0 {
		t.Errorf("the allied Main Theater unit gains no armor: %v armor %d", got, front.Armor)
	}
	if p.Armor != 0 {
		t.Errorf("the Phalanx gains no armor: %d", p.Armor)
	}
	s.WantSettled("a Phalanx March with no legal target")
}

// Covers: FR-TRG-004, FR-TRG-003
func TestCard_ChainbreakerPhalanx_ChainsIntoAnotherPhalanx(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	b := s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	c := s.Put(0, ZoneReserves, Unit("C", 2, 4, ability.Keywords{}))
	PhalanxChooser(s, Yes, b, c)
	// Record, as each ability is placed, its source, the stack depth and
	// whether Phalanx B is already in the Main Theater with its armor.
	type placed struct {
		src     int
		depth   int
		bArmor  int
		bInMain bool
	}
	var seen []placed
	r := &Recorder{}
	r.OnEvent = func(e Event) {
		if e.Kind == "place" {
			it := s.G.Stack[len(s.G.Stack)-1]
			if it.Kind == StackAbility {
				seen = append(seen, placed{it.Source, len(s.G.Stack), b.Armor, b.Zone == ZoneMainTheater})
			}
		}
	}
	s.Fx.SetObserver(r)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	if b.Zone != ZoneMainTheater || b.Armor != 2 {
		t.Fatalf("precondition: A's trigger moves Phalanx B to the Main Theater with 2 armor: zone %v armor %d", b.Zone, b.Armor)
	}
	if c.Zone != ZoneMainTheater || c.Armor != 2 {
		t.Errorf("B's own trigger fires and moves C to the Main Theater with 2 armor (FR-TRG-004): zone %v armor %d", c.Zone, c.Armor)
	}
	if a.Armor != 0 {
		t.Errorf("A gains no armor: %d", a.Armor)
	}
	if len(seen) != 2 || seen[0].src != a.ID || seen[1].src != b.ID {
		t.Fatalf("A's trigger is placed, then B's: got %+v", seen)
	}
	if seen[1].depth != 1 || !seen[1].bInMain || seen[1].bArmor != 2 {
		t.Errorf("B's trigger is placed after A's has resolved, so the stack holds only it and B already has its armor (FR-TRG-003): %+v", seen[1])
	}
	if n := CountKind(s.Asked(0), DecideOptional); n != 2 {
		t.Errorf("'you may' is asked once for each Phalanx trigger: %d times", n)
	}
	s.WantSettled("a chain of two Phalanxes")
}

package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0353 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-KWD-002h): the
// Concordia Maneuver Consuming Earth, loaded from data/cards. Player 0
// enacts and is the active player; player 1 is the opponent.
//
// Consuming Earth: "Kill chosen opposing unit with power less than or equal to
// the total Requisition yield of all structures you control."

func TestCard_ConsumingEarth_KillsChosenOpposingUnitUpToTheTotalYield(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001, SVY-R57
	s := NewScene(t)
	Exhausted(YieldStructure(s, 0, "Tired Wall", 2))
	YieldStructure(s, 0, "Ready Wall", 1)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 9, ability.Keywords{}))
	u3 := s.Put(1, ZoneMainTheater, Unit("Three", 3, 9, ability.Keywords{}))
	r3 := Exhausted(s.Put(1, ZoneReserves, Unit("Reserve Three", 3, 9, ability.Keywords{})))
	u4 := s.Put(1, ZoneMainTheater, Unit("Four", 4, 9, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Structure("Their Wall", 0, 9, ability.Keywords{}))
	card := s.Card("Consuming Earth")
	inst := GivePaid(s, 0, card, 0, 3)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	WantOptions(t, d, "total yield 3 offers the opposing units of power 3 or less, in either zone and Exhausted or not, and nothing else (FR-TGT-001, SVY-R57)", u3, r3)
	if s.Alive(u3) {
		t.Errorf("the chosen Main Theater power 3 unit is killed (FR-MNV-001)")
	}
	if !InDiscardPile(s.G.Players[1], u3.Inst) {
		t.Errorf("a killed unit's card is in its owner's discard pile (FR-MNV-001)")
	}
	for _, a := range []*Asset{r3, u4, wall, ally, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if !s.Alive(a) {
			t.Errorf("%s was not chosen and stays on the battlefield (FR-MNV-001)", a)
		}
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("Consuming Earth costs T3, leaving the pool empty: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the resolved Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_ConsumingEarth_ReadsEffectivePower(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	YieldStructure(s, 0, "Mine Two", 2)
	weakened := s.Put(1, ZoneMainTheater, Unit("Weakened", 4, 9, ability.Keywords{}))
	weakened.Modifiers = []Modifier{{Layer: 5, Power: -2}}
	plain := s.Put(1, ZoneMainTheater, Unit("Plain Two", 2, 9, ability.Keywords{}))
	boosted := s.Put(1, ZoneMainTheater, Unit("Boosted", 1, 9, ability.Keywords{}))
	boosted.Modifiers = []Modifier{{Layer: 5, Power: 2}}
	inst := GivePaid(s, 0, s.Card("Consuming Earth"), 0, 3)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	WantOptions(t, d, "the bound compares effective power: power 4-2 and power 2 are within 2, power 1+2 is not (FR-TGT-001)", weakened, plain)
	if s.Alive(weakened) {
		t.Errorf("the chosen effective power 2 unit is killed (FR-TGT-001)")
	}
	if !s.Alive(boosted) || !s.Alive(plain) {
		t.Errorf("the units that were not chosen stay (FR-TGT-001)")
	}
}

func TestCard_ConsumingEarth_NeedsALegalTarget(t *testing.T) {
	// Covers: FR-MNV-001, SVY-R29
	t.Run("no legal target means no Enact", func(t *testing.T) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("One", 1, 9, ability.Keywords{}))
		inst := GivePaid(s, 0, s.Card("Consuming Earth"), 0, 3)
		s.Reject(EnactAction(inst))
		if !InHand(s.G.Players[0], inst) {
			t.Errorf("a Maneuver that can't be enacted stays in hand (SVY-R29)")
		}
		if p := s.G.Players[0]; p.Tac != 3 {
			t.Errorf("a rejected Enact costs nothing: T%d, want T3 (FR-MNV-001)", p.Tac)
		}
	})
	t.Run("a face-down Scratch Company is a power 1 unit and a legal target", func(t *testing.T) {
		s := NewScene(t)
		YieldStructure(s, 0, "Mine One", 1)
		two := s.Put(1, ZoneMainTheater, Unit("Two", 2, 9, ability.Keywords{}))
		sc := s.PutScratch(1)
		inst := GivePaid(s, 0, s.Card("Consuming Earth"), 0, 3)
		s.Do(EnactAction(inst))
		if s.Alive(sc) {
			t.Errorf("a face-down Scratch Company is a 1/1 unit within bound 1, and is the one legal target, so it is killed (FR-ZON-005, FR-TGT-001)")
		}
		if !s.Alive(two) {
			t.Errorf("the power 2 unit is above the bound 1 and stays (FR-TGT-001)")
		}
		if !InDiscardPile(s.G.Players[0], inst) {
			t.Errorf("the resolved Maneuver ends in its owner's discard pile (FR-MNV-001)")
		}
	})
}

func TestCard_ConsumingEarth_CostsThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	YieldStructure(s, 0, "Mine One", 1)
	s.Put(1, ZoneMainTheater, Unit("One", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Consuming Earth"), 9, 2)
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("T2 does not pay for a T3 Maneuver, so it stays in hand (FR-MNV-001)")
	}
}

func TestCard_ConsumingEarth_WardUnitIsNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	YieldStructure(s, 0, "Mine Five", 5)
	s.Put(1, ZoneMainTheater, Unit("Warded", 1, 9, ability.Keywords{Ward: true}))
	plain := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 9, ability.Keywords{}))
	plain2 := s.Put(1, ZoneMainTheater, Unit("Plain B", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Consuming Earth"), 0, 3)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	WantOptions(t, d, "an opposing Ward unit is never a legal target (FR-KWD-002h)", plain, plain2)
}

func TestCard_ConsumingEarth_TargetIllegalWhenTheYieldDropsBeforeResolution(t *testing.T) {
	// Covers: FR-TGT-003
	cases := []struct {
		name  string
		power int
		dies  bool
	}{
		{"a power 5 target is above the new bound 2 and is skipped", 5, false},
		{"a power 2 target is still within the bound and is killed", 2, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewScene(t)
			YieldStructure(s, 0, "Mine Two", 2)
			lost := YieldStructure(s, 0, "Mine Three", 3)
			target := s.Put(1, ZoneMainTheater, Unit("Target", c.power, 9, ability.Keywords{}))
			inst := GivePaid(s, 0, s.Card("Consuming Earth"), 0, 3)
			ChooseAsset(s, target)
			s.AtPlace(func(e Event) bool { return e.Card == "Consuming Earth" }, func() { s.Fx.Remove(lost) })
			from := len(s.G.Log)
			s.Do(EnactAction(inst))
			if s.Alive(lost) {
				t.Fatalf("setup: the yield 3 structure should have left at the Maneuver's placement")
			}
			if got := !s.Alive(target); got != c.dies {
				t.Errorf("target killed = %v, want %v (bound read again on resolution, FR-TGT-003)", got, c.dies)
			}
			if got := BoundDestroyed(s, from, target); got != c.dies {
				t.Errorf("destroy event for the target = %v, want %v (FR-TGT-003)", got, c.dies)
			}
			if !InDiscardPile(s.G.Players[0], inst) {
				t.Errorf("the Maneuver ends in its owner's discard pile either way (FR-TGT-003)")
			}
		})
	}
}

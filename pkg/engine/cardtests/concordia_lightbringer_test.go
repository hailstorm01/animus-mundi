package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0350: Sandstorm Lightbringer (unit, Sands Mage, R1 T1, 1/4, Reserves
// only): "Exhaust: Move chosen allied unit to the Main Theater or Reserves."
// The real card is loaded from data/cards. Player 0 controls the Lightbringer,
// Readied in player 0's Reserves, and is the active player unless a case says
// otherwise.

const slName = "Sandstorm Lightbringer"

// slScene is a scene with a Readied Lightbringer in player 0's Reserves, pool R3 T3.
func slScene(t *testing.T) (*Scene, *Asset) {
	t.Helper()
	s := NewScene(t)
	lb := s.Put(0, ZoneReserves, s.Card(slName))
	s.SetPool(0, 3, 3)
	return s, lb
}

func TestCard_SandstormLightbringer_DeploysToReservesAsOneFour(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	c := s.Card(slName)
	DeployPaid(s, 0, c, ZoneReserves, 1, 1)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Lightbringer is on the battlefield in player 0's Reserves after deploying there (FR-TRN-003): %v", a)
	}
	if p := a.Printed(); p.Power != 1 || p.Health != 4 || p.Type != TypeUnit {
		t.Errorf("the Lightbringer is a 1/4 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Lightbringer costs R1 T1: pool R%d T%d left", p.Req, p.Tac)
	}
	if !OffersActivate(s.G, a, 0) {
		t.Errorf("Activate is not offered the turn it deploys (FR-SET-004: no summoning sickness)")
	}

	// It deploys to Reserves only.
	s2 := NewScene(t)
	c2 := s2.Card(slName)
	inst := GivePaid(s2, 0, c2, 1, 1)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if AssetOf(s2.G, c2) != nil || !InHand(s2.G.Players[0], inst) {
		t.Errorf("a deploy to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_SandstormLightbringer_MovesAnAlliedUnitFromReservesToTheMainTheater(t *testing.T) {
	// Covers: SVY-R62, FR-ZON-002, FR-ZON-004, FR-ACT-001
	s, lb := slScene(t)
	a := Exhausted(s.Put(0, ZoneReserves, Unit("A", 1, 5, ability.Keywords{})))
	a.Damage = 1
	a.Armor = 1
	a.Modifiers = []Modifier{{Layer: 5, Power: 2}}
	b := s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	asked := s.ScriptTargetsAndZones(0, []int{a.ID}, []Answer{ChooseMainTheater})
	from := len(s.G.Log)
	s.Do(Activate(lb, 0))
	kinds := KindsOf(*asked)
	if len(kinds) != 2 || kinds[0] != DecideTarget || kinds[1] != DecideZone {
		t.Fatalf("on placement player 0 is asked the target, then the zone: %v (SVY-R62)", kinds)
	}
	if got := s.G.Asset(a.ID); got != a || a.Zone != ZoneMainTheater {
		t.Errorf("A is the same asset, now in the Main Theater (FR-ZON-002): zone %v", a.Zone)
	}
	for _, x := range s.G.Players[0].Reserves {
		if x == a {
			t.Errorf("A is still listed in Reserves (FR-ZON-002)")
		}
	}
	if !a.Exhausted || a.Damage != 1 || a.Armor != 1 || len(a.Modifiers) != 1 {
		t.Errorf("a move between battlefield zones keeps readiness, damage, Armor and modifiers (FR-ZON-004): exhausted %v damage %d armor %d mods %d",
			a.Exhausted, a.Damage, a.Armor, len(a.Modifiers))
	}
	if evs := EffectEvents(s.G, from, EventMove); len(evs) != 1 || evs[0].Target != a.ID {
		t.Errorf("want one move event naming A, got %+v", evs)
	}
	if !lb.Exhausted || lb.Zone != ZoneReserves {
		t.Errorf("the Lightbringer is Exhausted (its cost, FR-ACT-001) and stays in Reserves: exhausted %v zone %v", lb.Exhausted, lb.Zone)
	}
	if b.Zone != ZoneMainTheater {
		t.Errorf("B did not move")
	}
	if p := s.G.Players[0]; p.Req != 3 || p.Tac != 3 {
		t.Errorf("pool R%d T%d, want R3 T3 (exhaust is the only cost, FR-ACT-001)", p.Req, p.Tac)
	}
}

func TestCard_SandstormLightbringer_MovesAnAlliedUnitFromTheMainTheaterToReserves(t *testing.T) {
	// Covers: SVY-R62, FR-ZON-002
	s, lb := slScene(t)
	s.Put(0, ZoneReserves, Unit("A", 1, 5, ability.Keywords{}))
	b := s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	s.ScriptTargetsAndZones(0, []int{b.ID}, []Answer{ChooseReserves})
	from := len(s.G.Log)
	s.Do(Activate(lb, 0))
	if got := s.G.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Errorf("B moves to player 0's Reserves (SVY-R62, FR-ZON-002): %v", got)
	}
	if evs := EffectEvents(s.G, from, EventMove); len(evs) != 1 || evs[0].Target != b.ID {
		t.Errorf("want one move event naming B, got %+v", evs)
	}
}

func TestCard_SandstormLightbringer_MayMoveItself(t *testing.T) {
	// Covers: SVY-R34, FR-TGT-001, FR-MOD-001
	s, lb := slScene(t)
	asked := s.ScriptTargetsAndZones(0, nil, []Answer{ChooseMainTheater})
	s.Do(Activate(lb, 0))
	kinds := KindsOf(*asked)
	if len(kinds) != 1 || kinds[0] != DecideZone {
		t.Errorf("the Lightbringer is the only legal target so it is not asked, only the zone: %v (FR-MOD-001 sec. 1)", kinds)
	}
	if lb.Zone != ZoneMainTheater {
		t.Errorf("the Lightbringer moved itself to the Main Theater (SVY-R34): zone %v", lb.Zone)
	}
	if !lb.Exhausted {
		t.Errorf("the Lightbringer is Exhausted")
	}
}

func TestCard_SandstormLightbringer_OffersEveryAlliedUnitAndNothingElse(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R57, FR-KWD-002h, FR-ZON-002, SVY-R65
	s, lb := slScene(t)
	u1 := s.Put(0, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
	u2 := Exhausted(s.Put(0, ZoneReserves, Unit("Tired", 1, 5, ability.Keywords{})))
	sc := s.PutScratch(0)
	w := s.Put(0, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	st := s.PutControlled(1, 0, Unit("Stolen", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 5, ability.Keywords{}))
	asked := s.ScriptTargetsAndZones(0, []int{lb.ID}, []Answer{ChooseReserves})
	s.Do(Activate(lb, 0))
	if len(*asked) == 0 || (*asked)[0].Kind != DecideTarget {
		t.Fatalf("the first question is the target: %v", KindsOf(*asked))
	}
	d := (*asked)[0]
	WantOptions(t, d, "the Lightbringer and player 0's five other units (Ward stops only opponents; Scratch and controlled units count)", lb, u1, u2, sc, w, st)
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("exactly one target: Min %d Max %d", d.Min, d.Max)
	}
}

func TestCard_SandstormLightbringer_ChoosingTheUnitsOwnZoneMovesNothing(t *testing.T) {
	// Covers: SVY-R62
	for _, c := range []struct {
		name   string
		z      Zone
		answer Answer
	}{{"Reserves for a unit in Reserves", ZoneReserves, ChooseReserves}, {"Main Theater for a unit in the Main Theater", ZoneMainTheater, ChooseMainTheater}} {
		t.Run(c.name, func(t *testing.T) {
			s, lb := slScene(t)
			u := s.Put(0, c.z, Unit("U", 1, 5, ability.Keywords{}))
			s.ScriptTargetsAndZones(0, []int{u.ID}, []Answer{c.answer})
			from := len(s.G.Log)
			s.Do(Activate(lb, 0))
			if got := s.G.Asset(u.ID); got == nil || got.Zone != c.z {
				t.Errorf("the unit stays where it is (SVY-R62): %v", got)
			}
			if n := len(EffectEvents(s.G, from, EventMove)); n != 0 {
				t.Errorf("%d move events, want 0 for a unit already in the chosen zone (SVY-R62)", n)
			}
			if !lb.Exhausted {
				t.Errorf("the Lightbringer is Exhausted: its cost is paid regardless (FR-ACT-001)")
			}
		})
	}
}

func TestCard_SandstormLightbringer_ZoneTimeoutTakesReserves(t *testing.T) {
	// Covers: SVY-R62, FR-MOD-001
	s, lb := slScene(t)
	b := s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	s.ScriptTargetsAndZones(0, []int{b.ID}, []Answer{{Timeout: true}})
	s.Do(Activate(lb, 0))
	if got := s.G.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Errorf("a zone question that times out takes Reserves (FR-MOD-001 sec. 6, SVY-R62): %v", got)
	}
}

func TestCard_SandstormLightbringer_ControlledUnitGoesToItsControllersReserves(t *testing.T) {
	// Covers: SVY-R65, FR-ZON-002
	s, lb := slScene(t)
	st := s.PutControlled(1, 0, Unit("Stolen", 1, 5, ability.Keywords{}))
	s.ScriptTargetsAndZones(0, []int{st.ID}, []Answer{ChooseReserves})
	s.Do(Activate(lb, 0))
	got := s.G.Asset(st.ID)
	if got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Fatalf("the unit is in Reserves still controlled by player 0: %v", got)
	}
	in0, in1 := false, false
	for _, x := range s.G.Players[0].Reserves {
		in0 = in0 || x == got
	}
	for _, x := range s.G.Players[1].Reserves {
		in1 = in1 || x == got
	}
	if !in0 || in1 {
		t.Errorf("it goes to its controller's Reserves, not its owner's (SVY-R65): in player 0's %v, in player 1's %v", in0, in1)
	}
}

func TestCard_SandstormLightbringer_NotOfferedWhileExhausted(t *testing.T) {
	// Covers: FR-ACT-002
	s, lb := slScene(t)
	lb.Exhausted = true
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	if OffersActivate(s.G, lb, 0) {
		t.Errorf("Activate is offered while the Lightbringer is Exhausted (FR-ACT-002)")
	}
	s.Reject(Activate(lb, 0))
	if u.Zone != ZoneMainTheater {
		t.Errorf("a rejected Activate moved a unit")
	}
}

func TestCard_SandstormLightbringer_TargetGoneMovesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s, lb := slScene(t)
	b := s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	other := s.Put(0, ZoneReserves, Unit("Other", 1, 5, ability.Keywords{}))
	s.ScriptTargetsAndZones(0, []int{b.ID}, []Answer{ChooseReserves})
	s.AtPlace(nil, func() { StormKill(s, b) })
	s.Do(Activate(lb, 0))
	if s.Alive(b) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the placement")
	}
	if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
		t.Errorf("%d move events, want 0: a target that is gone is skipped (FR-TGT-003)", n)
	}
	if other.Zone != ZoneReserves || lb.Zone != ZoneReserves {
		t.Errorf("no other unit moved (FR-TGT-003)")
	}
	if !lb.Exhausted {
		t.Errorf("the Lightbringer stays Exhausted (FR-ACT-001)")
	}
}

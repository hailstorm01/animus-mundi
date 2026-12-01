package engine

import (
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
func slScene(t *testing.T) (*scene, *Asset) {
	t.Helper()
	s := newScene(t)
	lb := s.put(0, ZoneReserves, s.card(slName))
	s.setPool(0, 3, 3)
	return s, lb
}

func TestCard_SandstormLightbringer_DeploysToReservesAsOneFour(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := newScene(t)
	c := s.card(slName)
	s.deployPaid(0, c, ZoneReserves, 1, 1)
	a := assetOf(s.g, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Lightbringer is on the battlefield in player 0's Reserves after deploying there (FR-TRN-003): %v", a)
	}
	if p := a.Printed(); p.Power != 1 || p.Health != 4 || p.Type != TypeUnit {
		t.Errorf("the Lightbringer is a 1/4 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Lightbringer costs R1 T1: pool R%d T%d left", p.Req, p.Tac)
	}
	if !offersActivate(s.g, a, 0) {
		t.Errorf("Activate is not offered the turn it deploys (FR-SET-004: no summoning sickness)")
	}

	// It deploys to Reserves only.
	s2 := newScene(t)
	c2 := s2.card(slName)
	inst := s2.givePaid(0, c2, 1, 1)
	s2.reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if assetOf(s2.g, c2) != nil || !inHand(s2.g.Players[0], inst) {
		t.Errorf("a deploy to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_SandstormLightbringer_MovesAnAlliedUnitFromReservesToTheMainTheater(t *testing.T) {
	// Covers: SVY-R62, FR-ZON-002, FR-ZON-004, FR-ACT-001
	s, lb := slScene(t)
	a := exhausted(s.put(0, ZoneReserves, unit("A", 1, 5, ability.Keywords{})))
	a.Damage = 1
	a.Armor = 1
	a.Modifiers = []Modifier{{Layer: 5, Power: 2}}
	b := s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{}))
	asked := s.mdChooser(0, []int{a.ID}, []Answer{mdMain})
	from := len(s.g.Log)
	s.do(activate(lb, 0))
	kinds := kindsOf(*asked)
	if len(kinds) != 2 || kinds[0] != DecideTarget || kinds[1] != DecideZone {
		t.Fatalf("on placement player 0 is asked the target, then the zone: %v (SVY-R62)", kinds)
	}
	if got := s.g.Asset(a.ID); got != a || a.Zone != ZoneMainTheater {
		t.Errorf("A is the same asset, now in the Main Theater (FR-ZON-002): zone %v", a.Zone)
	}
	for _, x := range s.g.Players[0].Reserves {
		if x == a {
			t.Errorf("A is still listed in Reserves (FR-ZON-002)")
		}
	}
	if !a.Exhausted || a.Damage != 1 || a.Armor != 1 || len(a.Modifiers) != 1 {
		t.Errorf("a move between battlefield zones keeps readiness, damage, Armor and modifiers (FR-ZON-004): exhausted %v damage %d armor %d mods %d",
			a.Exhausted, a.Damage, a.Armor, len(a.Modifiers))
	}
	if evs := effectEvents(s.g, from, EventMove); len(evs) != 1 || evs[0].Target != a.ID {
		t.Errorf("want one move event naming A, got %+v", evs)
	}
	if !lb.Exhausted || lb.Zone != ZoneReserves {
		t.Errorf("the Lightbringer is Exhausted (its cost, FR-ACT-001) and stays in Reserves: exhausted %v zone %v", lb.Exhausted, lb.Zone)
	}
	if b.Zone != ZoneMainTheater {
		t.Errorf("B did not move")
	}
	if p := s.g.Players[0]; p.Req != 3 || p.Tac != 3 {
		t.Errorf("pool R%d T%d, want R3 T3 (exhaust is the only cost, FR-ACT-001)", p.Req, p.Tac)
	}
}

func TestCard_SandstormLightbringer_MovesAnAlliedUnitFromTheMainTheaterToReserves(t *testing.T) {
	// Covers: SVY-R62, FR-ZON-002
	s, lb := slScene(t)
	s.put(0, ZoneReserves, unit("A", 1, 5, ability.Keywords{}))
	b := s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{}))
	s.mdChooser(0, []int{b.ID}, []Answer{mdReserves})
	from := len(s.g.Log)
	s.do(activate(lb, 0))
	if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Errorf("B moves to player 0's Reserves (SVY-R62, FR-ZON-002): %v", got)
	}
	if evs := effectEvents(s.g, from, EventMove); len(evs) != 1 || evs[0].Target != b.ID {
		t.Errorf("want one move event naming B, got %+v", evs)
	}
}

func TestCard_SandstormLightbringer_MayMoveItself(t *testing.T) {
	// Covers: SVY-R34, FR-TGT-001, FR-MOD-001
	s, lb := slScene(t)
	asked := s.mdChooser(0, nil, []Answer{mdMain})
	s.do(activate(lb, 0))
	kinds := kindsOf(*asked)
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
	u1 := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	u2 := exhausted(s.put(0, ZoneReserves, unit("Tired", 1, 5, ability.Keywords{})))
	sc := s.putScratch(0)
	w := s.put(0, ZoneMainTheater, unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	st := s.putControlled(1, 0, unit("Stolen", 1, 5, ability.Keywords{}))
	s.put(0, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	s.put(1, ZoneReserves, unit("FoeRes", 1, 5, ability.Keywords{}))
	s.put(1, ZoneMainTheater, structure("FoeWall", 0, 5, ability.Keywords{}))
	asked := s.mdChooser(0, []int{lb.ID}, []Answer{mdReserves})
	s.do(activate(lb, 0))
	if len(*asked) == 0 || (*asked)[0].Kind != DecideTarget {
		t.Fatalf("the first question is the target: %v", kindsOf(*asked))
	}
	d := (*asked)[0]
	wantOptions(t, d, "the Lightbringer and player 0's five other units (Ward stops only opponents; Scratch and controlled units count)", lb, u1, u2, sc, w, st)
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
	}{{"Reserves for a unit in Reserves", ZoneReserves, mdReserves}, {"Main Theater for a unit in the Main Theater", ZoneMainTheater, mdMain}} {
		t.Run(c.name, func(t *testing.T) {
			s, lb := slScene(t)
			u := s.put(0, c.z, unit("U", 1, 5, ability.Keywords{}))
			s.mdChooser(0, []int{u.ID}, []Answer{c.answer})
			from := len(s.g.Log)
			s.do(activate(lb, 0))
			if got := s.g.Asset(u.ID); got == nil || got.Zone != c.z {
				t.Errorf("the unit stays where it is (SVY-R62): %v", got)
			}
			if n := len(effectEvents(s.g, from, EventMove)); n != 0 {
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
	b := s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{}))
	s.mdChooser(0, []int{b.ID}, []Answer{{Timeout: true}})
	s.do(activate(lb, 0))
	if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Errorf("a zone question that times out takes Reserves (FR-MOD-001 sec. 6, SVY-R62): %v", got)
	}
}

func TestCard_SandstormLightbringer_ControlledUnitGoesToItsControllersReserves(t *testing.T) {
	// Covers: SVY-R65, FR-ZON-002
	s, lb := slScene(t)
	st := s.putControlled(1, 0, unit("Stolen", 1, 5, ability.Keywords{}))
	s.mdChooser(0, []int{st.ID}, []Answer{mdReserves})
	s.do(activate(lb, 0))
	got := s.g.Asset(st.ID)
	if got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
		t.Fatalf("the unit is in Reserves still controlled by player 0: %v", got)
	}
	in0, in1 := false, false
	for _, x := range s.g.Players[0].Reserves {
		in0 = in0 || x == got
	}
	for _, x := range s.g.Players[1].Reserves {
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
	u := s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{}))
	if offersActivate(s.g, lb, 0) {
		t.Errorf("Activate is offered while the Lightbringer is Exhausted (FR-ACT-002)")
	}
	s.reject(activate(lb, 0))
	if u.Zone != ZoneMainTheater {
		t.Errorf("a rejected Activate moved a unit")
	}
}

func TestCard_SandstormLightbringer_TargetGoneMovesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s, lb := slScene(t)
	b := s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{}))
	other := s.put(0, ZoneReserves, unit("Other", 1, 5, ability.Keywords{}))
	s.mdChooser(0, []int{b.ID}, []Answer{mdReserves})
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == EventPlace && s.alive(b) {
			stormKill(s, b)
		}
	}
	s.g.obs = r
	s.do(activate(lb, 0))
	if s.alive(b) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the placement")
	}
	if n := len(eventsOfKind(s.g.Log, EventMove)); n != 0 {
		t.Errorf("%d move events, want 0: a target that is gone is skipped (FR-TGT-003)", n)
	}
	if other.Zone != ZoneReserves || lb.Zone != ZoneReserves {
		t.Errorf("no other unit moved (FR-TGT-003)")
	}
	if !lb.Exhausted {
		t.Errorf("the Lightbringer stays Exhausted (FR-ACT-001)")
	}
}

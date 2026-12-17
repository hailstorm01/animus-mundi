package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0354: Dread Manifestation (Concordia unit, Spirit, Dread, R7 T0,
// 7/8, Main Theater only), loaded from data/cards: "Whenever this unit attacks
// and kills another unit, you may move chosen unit in the Main Theater to its
// controller's Reserves." and "Opposing units in the same zone have -2 power."
// Player 0 controls it and is the active player. Units of other names are
// synthetic. Rulings: SVY-R9, SVY-R44, SVY-R56, SVY-R65.

const dreadName = "Dread Manifestation"

// dreadKill is the shared board: the Manifestation attacks and kills a weak
// opposing defender. Player 0 also has an allied unit in the Main Theater;
// player 1 has a unit in the Main Theater and one in Reserves.
type dreadKill struct {
	s                        *Scene
	dread, ally, foe, foeRes *Asset
	defender                 *Asset
}

func newDreadKill(t *testing.T) *dreadKill {
	s := NewScene(t)
	k := &dreadKill{s: s}
	k.dread = s.Put(0, ZoneMainTheater, s.Card(dreadName))
	k.ally = s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	k.foe = s.Put(1, ZoneMainTheater, Unit("Foe", 4, 9, ability.Keywords{}))
	k.foeRes = s.Put(1, ZoneReserves, Unit("FoeReserves", 4, 9, ability.Keywords{}))
	k.defender = s.Put(1, ZoneMainTheater, Unit("Defender", 2, 7, ability.Keywords{}))
	return k
}

func TestCard_DreadManifestation_DeploysToTheMainTheaterAsSevenEight(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	c := s.Card(dreadName)
	DeployPaid(s, 0, c, ZoneMainTheater, 7, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater || a.Controller != 0 || !slices.Contains(s.G.Theater, a) {
		t.Fatalf("the Manifestation is in the Main Theater after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 7 || p.Health != 8 || p.Type != TypeUnit {
		t.Errorf("the Manifestation is a 7/8 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R7 T0: R%d T%d (FR-TRN-003)", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card(dreadName)
	inst2 := GivePaid(s2, 0, c2, 7, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneReserves})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Manifestation to Reserves is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_DreadManifestation_OpposingUnitsInTheSameZoneHaveMinusTwoPower(t *testing.T) {
	// Covers: FR-LAY-001, SVY-R44, FR-TGT-001
	s := NewScene(t)
	d := s.Put(0, ZoneMainTheater, s.Card(dreadName))
	big := s.Put(1, ZoneMainTheater, Unit("Big", 5, 5, ability.Keywords{}))
	small := s.Put(1, ZoneMainTheater, Unit("Small", 1, 5, ability.Keywords{}))
	res := s.Put(1, ZoneReserves, Unit("Res", 5, 5, ability.Keywords{}))
	str := s.Put(1, ZoneMainTheater, Structure("Wall", 5, 5, ability.Keywords{}))
	own := s.Put(0, ZoneMainTheater, Unit("Own", 5, 5, ability.Keywords{}))
	hq := s.G.Players[1].HQ
	hqPower := hq.Printed().Power
	for _, c := range []struct {
		a    *Asset
		want int
		why  string
	}{
		{big, 3, "an opposing unit of power 5 in the Main Theater has power 3 (SVY-R44)"},
		{small, 0, "an opposing unit of power 1 has power 0: effective power clamps at 0 (FR-LAY-001)"},
		{res, 5, "an opposing unit in player 1's Reserves is not in the Manifestation's zone"},
		{str, 5, "a structure is not a unit"},
		{hq, hqPower, "a Headquarters is not a unit"},
		{own, 5, "an allied unit is not opposing"},
		{d, 7, "the Manifestation itself keeps its power"},
	} {
		if got := s.G.Power(c.a); got != c.want {
			t.Errorf("%s: got power %d, want %d", c.why, got, c.want)
		}
	}

	s2 := NewScene(t)
	s2.Put(0, ZoneReserves, s2.Card(dreadName))
	mainFoe := s2.Put(1, ZoneMainTheater, Unit("MainFoe", 5, 5, ability.Keywords{}))
	resFoe := s2.Put(1, ZoneReserves, Unit("ResFoe", 5, 5, ability.Keywords{}))
	ownRes := s2.Put(0, ZoneReserves, Unit("OwnRes", 5, 5, ability.Keywords{}))
	for _, a := range []*Asset{mainFoe, resFoe, ownRes} {
		if got := s2.G.Power(a); got != 5 {
			t.Errorf("%s: with the Manifestation in player 0's Reserves no unit shares its zone, so power stays 5, got %d (SVY-R44, FR-ZON-002)", a, got)
		}
	}
}

func TestCard_DreadManifestation_DefenderRetaliatesAtMinusTwo(t *testing.T) {
	// Covers: FR-CBT-002, FR-LAY-001
	s := NewScene(t)
	d := s.Put(0, ZoneMainTheater, s.Card(dreadName))
	def := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 3, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{No})
	s.Do(s.Attack(d, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the 7 damage destroys the 3-health defender")
	}
	if !s.Alive(d) {
		t.Fatalf("the Manifestation survives: the defender's power is 9-2 = 7 against 8 health (FR-LAY-001)")
	}
	s.WantDamage(d, 7)
}

func TestCard_DreadManifestation_KillMovesAChosenOpposingUnitToItsControllersReserves(t *testing.T) {
	// Covers: FR-CBT-002, FR-ZON-002, SVY-R65, SVY-R9
	k := newDreadKill(t)
	s := k.s
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(k.foe))
	s.Script(1)
	s.Do(s.Attack(k.dread, k.defender))
	if s.Alive(k.defender) {
		t.Fatalf("precondition: the defender is destroyed")
	}
	asked := s.Asked(0)
	if len(asked) != 2 || asked[0].Kind != DecideOptional || asked[1].Kind != DecideTarget {
		t.Fatalf("player 0 is asked the optional, then the target (SVY-R9): got %v", KindsOf(asked))
	}
	WantOptions(t, asked[1], "chosen unit in the Main Theater: the Manifestation and both Main Theater units, not the Reserves unit or the destroyed defender", k.dread, k.ally, k.foe)
	if k.foe.Zone != ZoneReserves || !slices.Contains(s.G.Players[1].Reserves, k.foe) || slices.Contains(s.G.Players[0].Reserves, k.foe) {
		t.Errorf("the chosen unit is in its controller's (player 1's) Reserves (FR-ZON-002, SVY-R65)")
	}
	if got := s.G.Power(k.foe); got != 4 {
		t.Errorf("in Reserves the unit is no longer in the Manifestation's zone, so its power is 4 again, got %d", got)
	}
	if k.dread.Zone != ZoneMainTheater || k.ally.Zone != ZoneMainTheater {
		t.Errorf("the Manifestation and player 0's unit stay in the Main Theater")
	}
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("player 1 is asked nothing, got %d decisions", n)
	}
}

func TestCard_DreadManifestation_MayMoveItselfToReserves(t *testing.T) {
	// Covers: FR-CBT-002, SVY-R44
	k := newDreadKill(t)
	s := k.s
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(k.dread))
	s.Do(s.Attack(k.dread, k.defender))
	if k.dread.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, k.dread) || slices.Contains(s.G.Theater, k.dread) {
		t.Fatalf("the Manifestation moved itself to player 0's Reserves (FR-ZON-002)")
	}
	if !k.dread.Exhausted {
		t.Errorf("the Manifestation is still Exhausted from its attack (FR-ZON-004)")
	}
	if got := s.G.Power(k.foe); got != 4 {
		t.Errorf("the aura reads its source's current zone: the Manifestation in Reserves shares no zone with the Main Theater unit, power 4, got %d (SVY-R44)", got)
	}
}

func TestCard_DreadManifestation_DeclinedOrTimedOutMovesNothing(t *testing.T) {
	// Covers: SVY-R9, FR-MOD-001
	for name, ans := range map[string]Answer{"declined": No, "timed out": {Timeout: true}} {
		k := newDreadKill(t)
		s := k.s
		s.Script(0, ans)
		s.Do(s.Attack(k.dread, k.defender))
		if s.Alive(k.defender) {
			t.Fatalf("%s: precondition: the defender is destroyed", name)
		}
		if n := len(s.Asked(0)); n != 1 {
			t.Errorf("%s: player 0 is asked exactly the optional, got %d decisions (SVY-R9)", name, n)
		}
		if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
			t.Errorf("%s: no unit moves, got %d move events", name, n)
		}
	}
}

func TestCard_DreadManifestation_KillingAStructureDoesNotTrigger(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	d := s.Put(0, ZoneMainTheater, s.Card(dreadName))
	wall := s.Put(1, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 4, 9, ability.Keywords{}))
	s.Script(0)
	s.Do(s.Attack(d, wall))
	if s.Alive(wall) {
		t.Fatalf("precondition: the structure is destroyed")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("killing a structure is not killing a unit: player 0 is asked nothing, got %d decisions", n)
	}
	if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
		t.Errorf("no unit moves, got %d move events", n)
	}
}

func TestCard_DreadManifestation_KilledInATradeStillMovesItsChosenUnit(t *testing.T) {
	// Covers: SVY-R56, FR-ZON-004, FR-CBT-002
	for _, own := range []bool{true, false} {
		s := NewScene(t)
		d := s.Put(0, ZoneMainTheater, s.Card(dreadName))
		ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
		foe := s.Put(1, ZoneMainTheater, Unit("Foe", 3, 9, ability.Keywords{}))
		def := s.Put(1, ZoneMainTheater, Unit("Hitter", 10, 7, ability.Keywords{}))
		inst := d.Inst
		chosen := foe
		if own {
			chosen = ally
		}
		s.ScriptPlan(0, nil, []Answer{Yes}, Pick(chosen))
		s.Do(s.Attack(d, def))
		if s.Alive(d) || s.Alive(def) {
			t.Fatalf("precondition: both are destroyed (the defender hits for 10-2 = 8)")
		}
		asked := s.Asked(0)
		if len(asked) != 2 {
			t.Fatalf("own=%v: player 0, the last-known controller, is asked the optional and the target, got %d decisions (SVY-R56)", own, len(asked))
		}
		WantOptions(t, asked[1], "the target options are exactly the two survivors", ally, foe)
		if own && (ally.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, ally)) {
			t.Errorf("the chosen allied unit is in player 0's Reserves (SVY-R56)")
		}
		if !own && (foe.Zone != ZoneReserves || !slices.Contains(s.G.Players[1].Reserves, foe)) {
			t.Errorf("the chosen opposing unit is in player 1's Reserves (SVY-R56)")
		}
		if got := s.G.Power(foe); got != 3 {
			t.Errorf("own=%v: with the Manifestation gone the opposing unit has power 3, got %d", own, got)
		}
		if !InDiscardPile(s.G.Players[0], inst) {
			t.Errorf("own=%v: the Manifestation is in player 0's discard pile", own)
		}
	}
}

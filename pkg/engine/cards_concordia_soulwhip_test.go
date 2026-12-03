// Tests for T-0303 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-REP-004): the
// Concordia Maneuver Soul Whip, loaded from data/cards. Player 0 enacts;
// player 1 is the opponent.
//
// Soul Whip: "Chosen allied unit deals damage equal to its power to chosen
// opposing unit." Cost 2 Tactics.
package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// swBoard is an allied dealer (power 3) and an opposing unit (power 1), both
// in the Main Theater with health 30.
type swBoard struct {
	s         *Scene
	ally, foe *Asset
}

func newSWBoard(t *testing.T) *swBoard {
	t.Helper()
	s := NewScene(t)
	return &swBoard{
		s:    s,
		ally: s.Put(0, ZoneMainTheater, Unit("Ally", 3, 30, ability.Keywords{})),
		foe:  s.Put(1, ZoneMainTheater, Unit("Foe", 1, 30, ability.Keywords{})),
	}
}

// swTargetAsks are the DecideTarget decisions seat 0 was asked, in order.
func swTargetAsks(s *Scene) []Decision {
	var out []Decision
	for _, d := range s.Asks[0] {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	return out
}

func swOffers(d Decision, a *Asset) bool {
	for _, o := range d.Options {
		if o.Ref == a.ID {
			return true
		}
	}
	return false
}

func TestCard_SoulWhip_ChosenAllyDealsItsPower(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R27, FR-MNV-001
	b := newSWBoard(t)
	other := b.s.Put(1, ZoneMainTheater, Unit("Other", 2, 30, ability.Keywords{}))
	allyOther := b.s.Put(0, ZoneMainTheater, Unit("AllyOther", 5, 30, ability.Keywords{}))
	inst := EnactFor(b.s, "Soul Whip")
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.foe, b.ally, 3, "the opposing unit takes the dealer's power")
	if got := len(NonCombatDamage(b.s.G.Log)); got != 1 {
		t.Errorf("exactly one damage event, got %d (SVY-R27)", got)
	}
	b.s.WantDamage(b.ally, 0)
	if b.ally.Exhausted {
		t.Errorf("dealing damage does not Exhaust the dealer (FR-TGT-003)")
	}
	b.s.WantDamage(other, 0)
	b.s.WantDamage(allyOther, 0)
	if LastDiscard(b.s.G.Players[0]) != inst {
		t.Errorf("Soul Whip ends on top of its owner's discard pile (FR-MNV-001)")
	}
	NoFormatErrors(t, b.s.G)
}

func TestCard_SoulWhip_TwoTargetQuestions(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("A1", 2, 30, ability.Keywords{}))
	a2 := s.Put(0, ZoneReserves, Unit("A2", 3, 30, ability.Keywords{}))
	aSc := s.PutScratch(0)
	aStruct := s.Put(0, ZoneMainTheater, Structure("AStruct", 0, 30, ability.Keywords{}))
	f1 := s.Put(1, ZoneMainTheater, Unit("F1", 2, 30, ability.Keywords{}))
	f2 := s.Put(1, ZoneReserves, Unit("F2", 3, 30, ability.Keywords{}))
	fSc := s.PutScratch(1)
	fStruct := s.Put(1, ZoneMainTheater, Structure("FStruct", 0, 30, ability.Keywords{}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(a1), Pick(f1))
	s.Do(EnactAction(inst))
	asks := swTargetAsks(s)
	if len(asks) != 2 {
		t.Fatalf("two target questions are asked, got %d (FR-TGT-001)", len(asks))
	}
	if got, want := Refs(asks[0]), SortedCopy(Ids(a1, a2, aSc)); !reflect.DeepEqual(got, want) {
		t.Errorf("the first question offers exactly player 0's units: got %v, want %v (FR-TGT-001)", got, want)
	}
	if got, want := Refs(asks[1]), SortedCopy(Ids(f1, f2, fSc)); !reflect.DeepEqual(got, want) {
		t.Errorf("the second question offers exactly player 1's units: got %v, want %v (FR-TGT-001)", got, want)
	}
	for _, d := range asks {
		if d.Min != 1 || d.Max != 1 {
			t.Errorf("each question takes exactly one pick: Min %d, Max %d (FR-TGT-001)", d.Min, d.Max)
		}
		if swOffers(d, aStruct) || swOffers(d, fStruct) {
			t.Errorf("structures are never offered (FR-TGT-001)")
		}
		for _, o := range d.Options {
			if x := s.G.Asset(o.Ref); x != nil && x.Inst.Card.Type == TypeHeadquarters {
				t.Errorf("a Headquarters is never offered: option %q (FR-TGT-001)", o.Label)
			}
		}
	}
}

func TestCard_SoulWhip_AnyZoneAndExhausted(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R27
	s := NewScene(t)
	dealer := s.Put(0, ZoneReserves, Unit("Dealer", 4, 30, ability.Keywords{}))
	dealer.Exhausted = true
	foe := s.Put(1, ZoneReserves, Unit("Foe", 1, 30, ability.Keywords{}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(dealer), Pick(foe))
	s.Do(EnactAction(inst))
	WantDamageFrom(t, s.G, foe, dealer, 4, "an Exhausted dealer in Reserves deals to an opposing unit in Reserves")
}

func TestCard_SoulWhip_DealerUsesItsCurrentPower(t *testing.T) {
	// Covers: SVY-R27, FR-LAY-001
	b := newSWBoard(t)
	boost := EnactFor(b.s, "Chainbreaker's Tenacity")
	ChooseAsset(b.s, b.ally)
	b.s.Do(EnactAction(boost))
	if got := b.s.G.Power(b.ally); got != 4 {
		t.Fatalf("precondition: Chainbreaker's Tenacity gives power 3 +1 = 4, got %d", got)
	}
	inst := EnactFor(b.s, "Soul Whip")
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.foe, b.ally, 4, "the dealer deals its current power, printed 3 plus 1")
}

func TestCard_SoulWhip_PowerReadOnResolution(t *testing.T) {
	// Covers: SVY-R27, SVY-R3
	b := newSWBoard(t)
	inst := EnactFor(b.s, "Soul Whip")
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	r := &Recorder{}
	r.OnEvent = func(e Event) {
		// After Soul Whip is placed and before it resolves, the dealer's power changes.
		if e.Kind == "place" && e.Card == "Soul Whip" {
			b.ally.Inst.Card = Unit("Ally", 7, 30, ability.Keywords{})
		}
	}
	b.s.Fx.SetObserver(r)
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.foe, b.ally, 7, "the dealer deals the power it has on resolution, not the 3 it had when chosen")
}

func TestCard_SoulWhip_DealerGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R27, FR-ZON-004
	b := newSWBoard(t)
	inst := EnactFor(b.s, "Soul Whip")
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	b.s.AtPlace(func(e Event) bool { return e.Card == "Soul Whip" }, func() { b.s.Fx.Remove(b.ally) })
	b.s.Do(EnactAction(inst))
	if b.s.Alive(b.ally) {
		t.Fatalf("precondition: the dealer left the battlefield while Soul Whip waited on the stack")
	}
	if got := len(NonCombatDamage(b.s.G.Log)); got != 0 {
		t.Errorf("a dealer that is gone at resolution deals nothing, with no last-known power: %d damage events, want 0 (SVY-R27)", got)
	}
	b.s.WantDamage(b.foe, 0)
	if LastDiscard(b.s.G.Players[0]) != inst {
		t.Errorf("Soul Whip still ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_SoulWhip_TargetGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003
	b := newSWBoard(t)
	inst := EnactFor(b.s, "Soul Whip")
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	b.s.AtPlace(func(e Event) bool { return e.Card == "Soul Whip" }, func() { b.s.Fx.Remove(b.foe) })
	b.s.Do(EnactAction(inst))
	if b.s.Alive(b.foe) {
		t.Fatalf("precondition: the opposing unit left the battlefield while Soul Whip waited on the stack")
	}
	if got := len(NonCombatDamage(b.s.G.Log)); got != 0 {
		t.Errorf("an opposing unit that is gone at resolution takes nothing: %d damage events, want 0 (FR-TGT-003)", got)
	}
	if !b.s.Alive(b.ally) {
		t.Errorf("the dealer stays on the battlefield (FR-TGT-003)")
	}
	b.s.WantDamage(b.ally, 0)
}

func TestCard_SoulWhip_StalwartDoesNotCapIt(t *testing.T) {
	// Covers: FR-REP-004
	s := NewScene(t)
	dealer := s.Put(0, ZoneMainTheater, Unit("Dealer", 5, 30, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Bulwark", 1, 30, ability.Keywords{Stalwart: true}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(dealer), Pick(foe))
	s.Do(EnactAction(inst))
	s.WantDamage(foe, 5)
}

func TestCard_SoulWhip_ResistantAndArmorApply(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002b, FR-KWD-002k
	s := NewScene(t)
	dealer := s.Put(0, ZoneMainTheater, Unit("Dealer", 4, 30, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Plated", 1, 30, ability.Keywords{Resistant: 1, Armor: 1}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(dealer), Pick(foe))
	s.Do(EnactAction(inst))
	s.WantDamage(foe, 2)
	if foe.Armor != 0 {
		t.Errorf("power 4 less Resistant 1 leaves 3; Armor 1 absorbs one, so 2 damage is marked and the Armor is gone: Armor %d (FR-REP-004)", foe.Armor)
	}
}

func TestCard_SoulWhip_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	dealer := s.Put(0, ZoneMainTheater, Unit("Dealer", 4, 30, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 4, ability.Keywords{}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(dealer), Pick(foe))
	s.Do(EnactAction(inst))
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("a unit with Health equal to the damage dies and its card goes to its owner's discard pile (FR-LAY-002)")
	}
}

func TestCard_SoulWhip_UnbowedTriggers(t *testing.T) {
	// Covers: FR-KWD-002a
	s := NewScene(t)
	dealer := s.Put(0, ZoneMainTheater, Unit("Dealer", 2, 30, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Bowed("Bowed", 1, 30, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(dealer), Pick(foe))
	s.Do(EnactAction(inst))
	s.WantDamage(foe, 2)
	s.WantScratches(1, 1, "the surviving opposing unit's Unbowed triggers once (FR-KWD-002a)")
	s.WantScratches(0, 0, "the trigger belongs to its asset's controller")
}

func TestCard_SoulWhip_WardedOpposingUnitNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h, FR-TGT-001
	s := NewScene(t)
	allyWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 2, 30, ability.Keywords{Ward: true}))
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 2, 30, ability.Keywords{Ward: true}))
	ally2 := s.Put(0, ZoneMainTheater, Unit("Ally2", 2, 30, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 30, ability.Keywords{}))
	foe2 := s.Put(1, ZoneReserves, Unit("Foe2", 2, 30, ability.Keywords{}))
	inst := EnactFor(s, "Soul Whip")
	s.ScriptModal(0, nil, nil, nil, Pick(allyWard), Pick(foe))
	s.Do(EnactAction(inst))
	asks := swTargetAsks(s)
	if len(asks) != 2 {
		t.Fatalf("two target questions are asked, got %d", len(asks))
	}
	if !swOffers(asks[0], allyWard) || !swOffers(asks[0], ally2) {
		t.Errorf("an allied Ward unit is offered as the dealer (FR-KWD-002h)")
	}
	if got, want := Refs(asks[1]), SortedCopy(Ids(foe, foe2)); !reflect.DeepEqual(got, want) || swOffers(asks[1], foeWard) {
		t.Errorf("the second question offers exactly the two opposing units without Ward: options %v (FR-KWD-002h)", Labels(asks[1]))
	}

	s2 := NewScene(t)
	s2.Put(0, ZoneMainTheater, Unit("Ally", 2, 30, ability.Keywords{}))
	s2.Put(1, ZoneMainTheater, Unit("OnlyWard", 2, 30, ability.Keywords{Ward: true}))
	inst2 := EnactFor(s2, "Soul Whip")
	if OffersEnact(s2.G, inst2) {
		t.Errorf("with a Ward unit the only opposing unit, Soul Whip is not offered (FR-KWD-002h)")
	}
}

func TestCard_SoulWhip_NeedsBothUnits(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 30, ability.Keywords{}))
	inst := EnactFor(s, "Soul Whip")
	if OffersEnact(s.G, inst) {
		t.Errorf("with no allied unit, Soul Whip is not offered (SVY-R29)")
	}
	s.Reject(EnactAction(inst))

	s2 := NewScene(t)
	s2.Put(0, ZoneMainTheater, Unit("Ally", 2, 30, ability.Keywords{}))
	inst2 := EnactFor(s2, "Soul Whip")
	if OffersEnact(s2.G, inst2) {
		t.Errorf("with no opposing unit, Soul Whip is not offered (SVY-R29)")
	}
	s2.Reject(EnactAction(inst2))

	b := newSWBoard(t)
	inst3 := EnactFor(b.s, "Soul Whip")
	if !OffersEnact(b.s.G, inst3) {
		t.Errorf("with one allied and one opposing unit, Soul Whip is offered (SVY-R29)")
	}
}

func TestCard_SoulWhip_PaysTwoTactics(t *testing.T) {
	// Covers: FR-MNV-001
	b := newSWBoard(t)
	inst := EnactFor(b.s, "Soul Whip")
	b.s.SetPool(0, 5, 1)
	if OffersEnact(b.s.G, inst) {
		t.Errorf("with 1 Tactic, Soul Whip costing 2 is not offered (FR-MNV-001)")
	}
	b.s.SetPool(0, 3, 5)
	b.s.ScriptModal(0, nil, nil, nil, Pick(b.ally), Pick(b.foe))
	b.s.Do(EnactAction(inst))
	if p := b.s.G.Players[0]; p.Req != 3 || p.Tac != 3 {
		t.Errorf("enacting costs 2 Tactics and no Requisition: pool R%d T%d, want R3 T3 (FR-MNV-001)", p.Req, p.Tac)
	}
}

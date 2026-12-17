package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Tests for T-0226 (FR-ZON-004, FR-TRN-003a, FR-TRG-002, FR-MOD-001,
// FR-KWD-002l; SVY-R9; board directive #136): the Path unit Eerie Remnant,
// loaded from data/cards. "Deploys Exhausted. When this card is put into your
// discard pile from your hand, you may deploy it from your discard pile for
// free." Unit, Skeleton, Reaver, 1 Requisition, Reserves, 3/1.

func TestCard_EerieRemnant_DeploysFromHandAsAThreeOneExhaustedForOneRequisition(t *testing.T) {
	// Covers: FR-KWD-002l
	s := NewScene(t)
	s.Script(0)
	s.Script(1)
	c := DeployPath(s, "Eerie Remnant", 1)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Eerie Remnant is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 3 || p.Health != 1 {
		t.Errorf("Eerie Remnant is a 3/1: got %d/%d", p.Power, p.Health)
	}
	if !a.Exhausted {
		t.Errorf("a card with Deploys Exhausted enters Exhausted (FR-KWD-002l)")
	}
	if p := s.G.Players[0]; p.Req != 0 {
		t.Errorf("Eerie Remnant costs 1 Requisition: pool R%d, want R0", p.Req)
	}
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("deploying from hand fires no discard trigger and asks nothing: asked %d times (FR-ZON-004)", n)
	}
}

func TestCard_EerieRemnant_ImprovisedOrdersDiscardDeploysItExhausted(t *testing.T) {
	// Covers: FR-ZON-004, FR-TRN-003a
	s, orders, rem, deck := RemnantOrdersScene(t, "Improvised Orders", "Eerie Remnant", Yes)
	p := s.G.Players[0]
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Fatalf("player 0 is asked one optional question for Remnant's trigger, got %d (FR-MOD-001)", len(got))
	}
	if !RemnantExhaustedInReserves(s, 0, rem) {
		t.Errorf("the accepted trigger deploys Remnant into player 0's Reserves, Exhausted (FR-ZON-004, FR-KWD-002l)")
	}
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("the deploy is free: pool R%d T%d, want R0 T0 (FR-TRN-003a, FR-CST-001)", p.Req, p.Tac)
	}
	if len(p.Hand) != 3 || p.Hand[0] != deck[0] || p.Hand[1] != deck[1] || p.Hand[2] != deck[2] {
		t.Errorf("the three drawn cards are in hand, got %d cards", len(p.Hand))
	}
	if !slices.Contains(p.Discard, orders) {
		t.Errorf("Improvised Orders is in the discard pile (FR-MNV-001)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once everything resolves: %d items", len(s.G.Stack))
	}
}

func TestCard_EerieRemnant_SteelRainCostDiscardFiresAboveTheManeuver(t *testing.T) {
	// Covers: FR-TRN-003a, FR-TRG-002
	s := NewScene(t)
	p := s.G.Players[0]
	p.Hand = nil
	rain := s.Give(0, s.Card("Steel Rain"))
	rem := s.Give(0, s.Card("Eerie Remnant"))
	s.Give(0, Unit("Other", 1, 1, ability.Keywords{}))
	p.Req, p.Tac = 0, 4
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	RemnantChooser(s, 0, rem, Yes, foe)
	s.Script(1)
	s.Do(EnactAction(rain))
	if !RemnantExhaustedInReserves(s, 0, rem) {
		t.Fatalf("Remnant discarded to Steel Rain's cost fires its trigger and is deployed Exhausted (FR-TRN-003a, FR-ZON-004)")
	}
	s.WantDamage(foe, 2)
	var deploy, dmg int
	for _, e := range s.G.Log {
		switch {
		case e.Kind == "deploy" && e.Inst == rem.ID && deploy == 0:
			deploy = e.Seq
		case e.Kind == EventDamage && e.Target == foe.ID && dmg == 0:
			dmg = e.Seq
		}
	}
	if deploy == 0 || dmg == 0 {
		t.Fatalf("missing events: Remnant deploy %d, Steel Rain damage %d", deploy, dmg)
	}
	if deploy > dmg {
		t.Errorf("the cost's trigger is placed above Steel Rain and resolves first: deploy seq %d, damage seq %d (FR-TRG-002)", deploy, dmg)
	}
}

func TestCard_EerieRemnant_IrregularsUnbowedDiscardDeploysIt(t *testing.T) {
	// Covers: FR-ZON-004, FR-TRG-003
	s := NewScene(t)
	p1 := s.G.Players[1]
	p1.Hand = nil
	rem := s.Give(1, s.Card("Eerie Remnant"))
	s.OnTop(1, Vanilla("D")...)
	def := s.Put(1, ZoneMainTheater, s.Card("Chainbreaker Irregulars"))
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.Script(0)
	RemnantChooser(s, 1, rem, Yes, nil)
	s.Do(s.Attack(att, def))
	if !s.Alive(def) {
		t.Fatalf("precondition: the Irregulars survive 1 damage")
	}
	if got := AskedKind(s, 1, DecideOptional); len(got) != 1 {
		t.Fatalf("player 1, the card's owner, is asked the optional question, got %d (FR-TRG-003)", len(got))
	}
	if !RemnantExhaustedInReserves(s, 1, rem) {
		t.Errorf("Remnant discarded by Unbowed is deployed into player 1's Reserves, Exhausted, under player 1 (FR-ZON-004)")
	}
}

func TestCard_EerieRemnant_IsStillAskedWithNothingToTarget(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R48
	s, _, _, _ := RemnantOrdersScene(t, "Improvised Orders", "Eerie Remnant", No)
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Errorf("its step acts on itself, not a target, so the 'you may' is asked once, got %d (SVY-R48)", len(got))
	}
}

func TestCard_EerieRemnant_DeclinedStaysInThePile(t *testing.T) {
	// Covers: FR-MOD-001
	s, _, rem, _ := RemnantOrdersScene(t, "Improvised Orders", "Eerie Remnant", No)
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Fatalf("player 0 is asked one optional question, got %d (FR-MOD-001)", len(got))
	}
	if OnField(s.G, rem) != nil {
		t.Errorf("a declined trigger deploys nothing: Remnant is not an asset (FR-MOD-001 sec. 7)")
	}
	if !slices.Contains(s.G.Players[0].Discard, rem) {
		t.Errorf("Remnant stays in player 0's discard pile (FR-ZON-004)")
	}
}

func TestCard_EerieRemnant_TimeoutStaysInThePile(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R9
	s, _, rem, _ := RemnantOrdersScene(t, "Improvised Orders", "Eerie Remnant", Answer{Timeout: true})
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Fatalf("player 0 is asked one optional question, got %d (FR-MOD-001)", len(got))
	}
	if OnField(s.G, rem) != nil {
		t.Errorf("an optional trigger that times out is declined: Remnant is not an asset (FR-MOD-001 sec. 6, SVY-R9)")
	}
	if !slices.Contains(s.G.Players[0].Discard, rem) {
		t.Errorf("Remnant stays in player 0's discard pile (FR-ZON-004)")
	}
}

func TestCard_EerieRemnant_KilledOnTheBattlefieldFiresNothing(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	rem := s.Put(0, ZoneMainTheater, s.Card("Eerie Remnant"))
	foe := s.Put(1, ZoneMainTheater, Unit("Brute", 5, 9, ability.Keywords{}))
	inst := rem.Inst
	s.Script(0)
	s.Script(1)
	s.Do(s.Attack(rem, foe))
	if s.Alive(rem) {
		t.Fatalf("precondition: the 3/1 Remnant is destroyed by the 5-power defender")
	}
	if n := len(AskedKind(s, 0, DecideOptional)) + len(AskedKind(s, 1, DecideOptional)); n != 0 {
		t.Errorf("a card put into the discard pile from the battlefield, not the hand, fires no trigger: %d optional questions (FR-ZON-004)", n)
	}
	if !slices.Contains(s.G.Players[0].Discard, inst) {
		t.Errorf("the killed Remnant is in player 0's discard pile (FR-ZON-004)")
	}
	if OnField(s.G, inst) != nil {
		t.Errorf("the killed Remnant is not an asset afterwards (FR-ZON-004)")
	}
}

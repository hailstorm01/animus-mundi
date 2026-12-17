package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0307: Hurricane Outrigger (Concordia unit, R2 T0, 2/1, Reserves):
// "When this unit deploys, your Headquarters gets +1 power until the end of your
// turn." The real card is loaded from data/cards. Player 0 deploys it and is the
// active player unless a case says otherwise.

func TestCard_HurricaneOutrigger_EntersReservesAsTwoOne(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	c := s.Card("Hurricane Outrigger")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Outrigger is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 2 || p.Health != 1 {
		t.Errorf("the Outrigger is a 2/1: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("the Outrigger costs 2 Requisition: %d left", s.G.Players[0].Req)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Hurricane Outrigger")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 2, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Outrigger to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Hurricane Outrigger")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 1, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 1 Requisition the Outrigger (cost 2) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_HurricaneOutrigger_HeadquartersGetsOnePower(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	hq0, hq1 := VrHQ(s, 0), VrHQ(s, 1)
	from := len(s.G.Log)
	c := s.Card("Hurricane Outrigger")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if got := s.G.Power(hq0); got != 4 {
		t.Errorf("player 0's Headquarters has power 4 (3 + 1): got %d (FR-LAY-001)", got)
	}
	if got := s.G.Power(hq1); got != 3 {
		t.Errorf("player 1's Headquarters stays at power 3: got %d (FR-LAY-001)", got)
	}
	if got := s.G.Power(AssetOf(s.G, c)); got != 2 {
		t.Errorf("the Outrigger itself stays at power 2: got %d", got)
	}
	if got := s.G.Power(ally); got != 2 {
		t.Errorf("another allied unit keeps its power 2: got %d", got)
	}
	evs := EffectEvents(s.G, from, EventPower)
	if len(evs) != 1 || evs[0].Target != hq0.ID || evs[0].Amount != 1 {
		t.Errorf("exactly one power event of +1 naming player 0's Headquarters: %+v", evs)
	}
	if n := len(EffectEvents(s.G, from, EventMaxHealth)); n != 0 {
		t.Errorf("no max-health event is logged: %d", n)
	}
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("nothing is asked: %d decisions", n)
	}
	s.WantDamage(hq0, 0)
	s.WantDamage(hq1, 0)
	s.WantDamage(ally, 0)
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no damage is dealt: total %d", got)
	}
}

func TestCard_HurricaneOutrigger_ExpiresAtEndOfTurn(t *testing.T) {
	// Covers: FR-LAY-003, FR-TRN-001
	s := NewScene(t)
	DeployPaid(s, 0, s.Card("Hurricane Outrigger"), ZoneReserves, 2, 0)
	hq0 := VrHQ(s, 0)
	if got := s.G.Power(hq0); got != 4 {
		t.Fatalf("setup: the Headquarters has power 4 this turn, got %d", got)
	}
	s.EndTurn()
	if got := s.G.Power(hq0); got != 3 {
		t.Errorf("the +1 ends with player 0's turn: power %d, want 3 (FR-LAY-003, FR-TRN-001)", got)
	}
	s.EndTurn()
	if got := s.G.Power(hq0); got != 3 {
		t.Errorf("the +1 does not return after player 1's turn: power %d, want 3 (FR-LAY-003)", got)
	}
}

func TestCard_HurricaneOutrigger_HeadquartersAttacksForFour(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	DeployPaid(s, 0, s.Card("Hurricane Outrigger"), ZoneReserves, 2, 0)
	hq0, hq1 := VrHQ(s, 0), VrHQ(s, 1)
	s.Do(s.Attack(hq0, hq1))
	s.WantDamage(hq1, 4)
	s.WantDamage(hq0, 3)
}

func TestCard_HurricaneOutrigger_TwoDeploysStack(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	c1, c2 := s.Card("Hurricane Outrigger"), s.Card("Hurricane Outrigger")
	i1, i2 := s.Give(0, c1), s.Give(0, c2)
	s.SetPool(0, 4, 0)
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: i1.ID, Zone: ZoneReserves})
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: i2.ID, Zone: ZoneReserves})
	if got := s.G.Power(VrHQ(s, 0)); got != 5 {
		t.Errorf("two Outriggers give the Headquarters +2: power %d, want 5 (FR-LAY-001)", got)
	}
}

func TestCard_HurricaneOutrigger_OpponentsOutriggerBoostsTheirHeadquarters(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	s.EndTurn()
	c := s.Card("Hurricane Outrigger")
	DeployPaid(s, 1, c, ZoneReserves, 2, 0)
	if got := s.G.Power(VrHQ(s, 1)); got != 4 {
		t.Errorf("player 1's Headquarters has power 4: got %d (FR-LAY-001)", got)
	}
	if got := s.G.Power(VrHQ(s, 0)); got != 3 {
		t.Errorf("player 0's Headquarters stays at power 3: got %d (FR-LAY-001)", got)
	}
}

func TestCard_HurricaneOutrigger_OtherDeploysDoNothing(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	s.Put(0, ZoneReserves, s.Card("Hurricane Outrigger"))
	s.DeployTo(0, Unit("Vanilla", 1, 1, ability.Keywords{}), ZoneReserves)
	if got := s.G.Power(VrHQ(s, 0)); got != 3 {
		t.Errorf("only the Outrigger's own deploy triggers it: player 0's Headquarters power %d, want 3 (FR-TRN-003)", got)
	}
	if got := s.G.Power(VrHQ(s, 1)); got != 3 {
		t.Errorf("player 1's Headquarters power %d, want 3", got)
	}
}

func TestCard_HurricaneOutrigger_SourceGoneStillBoosts(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	c := s.Card("Hurricane Outrigger")
	s.OnAbilityPlaced(func(int, StackItem) {
		if a := AssetOf(s.G, c); a != nil {
			s.Fx.Remove(a)
			s.Fx.PutCard(a.Inst, ZoneDiscard, false)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: the Outrigger should have left before its trigger resolved")
	}
	if got := s.G.Power(VrHQ(s, 0)); got != 4 {
		t.Errorf("the trigger still resolves from last-known state: power %d, want 4 (FR-ZON-004)", got)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the Outrigger's card is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_HurricaneOutrigger_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	s.OnTop(0, s.Card("Hurricane Outrigger"))
	s.Do(EnactAction(GivePaid(s, 0, s.Card("Growing Legion"), 0, 1)))
	p := s.G.Players[0]
	if n := FaceDownCount(p); n != 1 {
		t.Fatalf("setup: Scratch 1 makes one face-down Scratch Company, got %d", n)
	}
	if got := s.G.Power(VrHQ(s, 0)); got != 3 {
		t.Errorf("a face-down Scratch Company has no printed ability but Deploys Exhausted: player 0's Headquarters power %d, want 3 (FR-ZON-005)", got)
	}
	if got := s.G.Power(VrHQ(s, 1)); got != 3 {
		t.Errorf("player 1's Headquarters power %d, want 3", got)
	}
}

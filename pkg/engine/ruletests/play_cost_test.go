package ruletests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0231 (directive #147, FR-CST-001, FR-TRN-003): PlayCost, the one
// reader a client plans a card play with, from its owner's hand or discard
// pile. It uses T-0214's DiscardDeployUnit, whose permission costs killing an allied unit,
// and T-0140's AnotherEffect for a supported Maneuver. Player 0 owns every card.

func TestPlayCost_HandCards(t *testing.T) {
	s := NewScene(t)
	u := Unit("Grunt", 1, 1, ability.Keywords{})
	u.ReqCost, u.TacCost = 2, 1
	if req, tac, ok := s.G.PlayCost(s.Give(0, u)); req != 2 || tac != 1 || !ok {
		t.Errorf("a supported unit in hand: got R%d T%d %v, want R2 T1 true (EffectiveCost)", req, tac, ok)
	}
	if req, tac, ok := s.G.PlayCost(s.Give(0, Maneuver("Ambush", 1, 2, AnotherEffect()))); req != 1 || tac != 2 || !ok {
		t.Errorf("a supported Maneuver in hand: got R%d T%d %v, want R1 T2 true", req, tac, ok)
	}
	odd := Unit("Odd", 1, 1, ability.Keywords{})
	odd.Unsupported = []string{"an unexecutable line"}
	if _, _, ok := s.G.PlayCost(s.Give(0, odd)); ok {
		t.Errorf("an unsupported card in hand: ok true, want false")
	}
	if _, _, ok := s.G.PlayCost(s.Give(0, &Card{Name: "Dud", Type: TypeManeuver, TacCost: 2})); ok {
		t.Errorf("a Maneuver with no effect in hand: ok true, want false (not Supported)")
	}
	stuck := Unit("Stuck", 1, 1, ability.Keywords{})
	stuck.DeployZones = nil
	if _, _, ok := s.G.PlayCost(s.Give(0, stuck)); ok {
		t.Errorf("a hand card with no deploy zone that is not a Maneuver: ok true, want false")
	}
}

func TestPlayCost_DiscardCards(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	if req, tac, ok := s.G.PlayCost(s.InDiscard(0, DiscardDeployUnit("Phoenix", 2, 1))[0]); req != 2 || tac != 1 || !ok {
		t.Errorf("a permitted discard card with payable costs: got R%d T%d %v, want R2 T1 true (DiscardDeployCost)", req, tac, ok)
	}
	zoneless := DiscardDeployUnit("Zoneless", 2, 1)
	zoneless.DeployZones = nil
	if _, _, ok := s.G.PlayCost(s.InDiscard(0, zoneless)[0]); ok {
		t.Errorf("a discard card with no deploy zone: ok true, want false")
	}
	if _, _, ok := s.G.PlayCost(s.InDiscard(0, Unit("Plain", 1, 1, ability.Keywords{}))[0]); ok {
		t.Errorf("a discard card with no permission: ok true, want false (FR-TRN-003)")
	}
}

func TestPlayCost_OtherZones(t *testing.T) {
	s := NewScene(t)
	if _, _, ok := s.G.PlayCost(s.Put(0, ZoneMainTheater, Unit("Fielded", 1, 1, ability.Keywords{})).Inst); ok {
		t.Errorf("a card on the battlefield: ok true, want false")
	}
	if _, _, ok := s.G.PlayCost(s.OnTop(0, DiscardDeployUnit("Buried", 2, 1))[0]); ok {
		t.Errorf("a card in a deck: ok true, want false")
	}
}

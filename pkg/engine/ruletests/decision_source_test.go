package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0233 (directive #149 (a), FR-MOD-001, FR-ZON-005): every
// decision asked while a Deploy, a Maneuver or an activated ability is declared
// names the card it comes from (Decision.Source), so a client can show that
// card's rules text, and SourceCard names a stack item's card as both seats see
// it. Cards are synthetic; player 0 declares.

func TestDecisionSource_ManeuverModes(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("X", 1, 9, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Y", 1, 9, ability.Keywords{}))
	c := Maneuver("Pick One", 0, 0, ability.Effect{Modes: []ability.Effect{ReturnMode(), DealerMode()}, ChooseN: 1})
	inst := s.Give(0, c)
	s.Script(0, Answer{Picks: []int{0}}, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	WantSources(t, s.Asked(0), c)
	if s.Asked(0)[0].Kind != DecideMode {
		t.Errorf("first decision %s, want Mode", s.Asked(0)[0].Kind)
	}
}

func TestDecisionSource_ActivatedCostPicks(t *testing.T) {
	s := NewScene(t)
	costs := []ability.Cost{{Kind: ability.CostDiscard, UpTo: 1}, {Kind: ability.CostKill, Filter: AlliedUnitFilter}}
	a := s.Put(0, ZoneMainTheater, ActivatedUnit("Engine", nil, ActivatedAbility(costs, DrawN(1))))
	s.Put(0, ZoneMainTheater, Unit("Fodder", 1, 1, ability.Keywords{}))
	s.Give(0, Unit("Spare", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{}}, Answer{Picks: []int{1}})
	s.Do(Activate(a, 0))
	WantSources(t, s.Asked(0), a.Inst.Card)
	if len(s.Asked(0)) != 2 || s.Asked(0)[0].Kind != DecideHand || s.Asked(0)[1].Kind != DecidePick {
		t.Errorf("asked %d decisions, want the discard cost's Hand then the kill cost's Pick", len(s.Asked(0)))
	}
}

func TestDecisionSource_DeployCostPick(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("A", 1, 1, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("B", 1, 1, ability.Keywords{}))
	c := KillCostUnit("Sacrificer", 0, 0)
	inst := s.Give(0, c)
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(DeployToReservesAction(inst))
	WantSources(t, s.Asked(0), c)
}

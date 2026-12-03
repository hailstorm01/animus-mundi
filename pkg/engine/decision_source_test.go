package engine_test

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

func TestDecisionSource_ManeuverTargets(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("X", 1, 9, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Y", 1, 9, ability.Keywords{}))
	c := Maneuver("Ambush", 0, 0, AnotherEffect())
	c.RulesText = "Chosen unit deals damage equal to its power to another chosen unit."
	inst := s.Give(0, c)
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	WantSources(t, s.Asked(0), c)
	if got := s.Asked(0)[0].Source.RulesText; got != c.RulesText {
		t.Errorf("Source.RulesText %q, want %q", got, c.RulesText)
	}
	if s.G.Asking() != nil {
		t.Errorf("after the declaration the scope is still open: asking %s, want nil", s.G.Asking().Name)
	}
}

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
	a := s.Put(0, ZoneMainTheater, ActUnit("Engine", nil, ActAbility(costs, DrawN(1))))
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
	s.Do(DcDeployToReserves(inst))
	WantSources(t, s.Asked(0), c)
}

func TestDecisionSource_ScopesNestAndAnExplicitSourceStays(t *testing.T) {
	s := NewScene(t)
	outer, inner, own := Unit("Outer", 1, 1, ability.Keywords{}), Unit("Inner", 1, 1, ability.Keywords{}), Unit("Own", 1, 1, ability.Keywords{})
	ask := func(src *Card) *Card {
		s.Script(0, Answer{Picks: []int{0}})
		s.G.Choose(Decision{Player: 0, Kind: DecideTarget, Prompt: "pick", Min: 1, Max: 1, Source: src,
			Options: []Option{{Label: "a", Ref: 1}, {Label: "b", Ref: 2}}})
		return s.Asked(0)[0].Source
	}
	if got := ask(nil); got != nil {
		t.Errorf("outside any scope: Source %v, want nil", got)
	}
	closeOuter := s.G.AskFor(outer)
	if got := ask(nil); got != outer {
		t.Errorf("in the outer scope: Source %v, want Outer", got)
	}
	closeInner := s.G.AskFor(inner)
	if got := ask(nil); got != inner {
		t.Errorf("in the inner scope: Source %v, want Inner", got)
	}
	if got := ask(own); got != own {
		t.Errorf("an explicit Source in a scope: Source %v, want Own", got)
	}
	closeInner()
	if got := ask(nil); got != outer {
		t.Errorf("after the inner scope closed: Source %v, want Outer", got)
	}
	closeOuter()
	if got := ask(nil); got != nil {
		t.Errorf("after both closed: Source %v, want nil", got)
	}
}

func TestSourceCard(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Hidden", 1, 1, ability.Keywords{}))
	it := &StackItem{Kind: StackAbility, Controller: 0, Source: a.ID, Inst: a.Inst}
	if got := s.G.SourceCard(it); got != a.Inst.Card {
		t.Errorf("a face-up source asset: %v, want its card", got)
	}
	a.FaceDown = true
	if got := s.G.SourceCard(it); got != ScratchFaceCard() {
		t.Errorf("a face-down source asset: %v, want the Scratch face (FR-ZON-005)", got)
	}
	gone := s.InDiscard(0, Unit("Gone", 1, 1, ability.Keywords{}))[0]
	if got := s.G.SourceCard(&StackItem{Kind: StackAbility, Source: 999, Inst: gone}); got != gone.Card {
		t.Errorf("a source asset that has left the battlefield: %v, want its card instance's card", got)
	}
	m := s.Give(0, Maneuver("Played", 0, 0, AnotherEffect()))
	if got := s.G.SourceCard(&StackItem{Kind: StackManeuver, Inst: m}); got != m.Card {
		t.Errorf("a Maneuver: %v, want its own card", got)
	}
	if got := s.G.SourceCard(&StackItem{Kind: StackAbility}); got != nil {
		t.Errorf("no source asset and no instance: %v, want nil", got)
	}
}

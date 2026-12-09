package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/decision_source_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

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

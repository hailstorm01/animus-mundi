package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/stack_label_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestStackLabel_FaceDownSourceShowsOnlyTheScratchFace(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Hidden Source", 1, 1, ability.Keywords{}))
	a.FaceDown = true
	it := &StackItem{Kind: StackAbility, Controller: 0, Source: a.ID, Inst: a.Inst}
	if got, want := s.G.StackLabel(it), "ability of Scratch Company"; got != want {
		t.Errorf("StackLabel = %q, want %q (FR-ZON-005)", got, want)
	}
	s.G.Push(it)
	pl := EventsOfKind(s.G.Log, "place")
	if len(pl) == 0 {
		t.Fatalf("push logged no place event")
	}
	e := pl[len(pl)-1]
	if e.Card != "Scratch Company" {
		t.Errorf("place event Card = %q, want the Scratch face", e.Card)
	}
	if e.Inst != 0 {
		t.Errorf("place event Inst = %d, want 0: an instance ID could identify the face-down card", e.Inst)
	}
	if want := "player 0 places ability of Scratch Company on the stack"; e.Detail != want {
		t.Errorf("place event Detail = %q, want %q", e.Detail, want)
	}
	if strings.Contains(e.Detail, "Hidden Source") || e.Card == "Hidden Source" {
		t.Errorf("the place event names the face-down card: %+v", e)
	}
}

func TestStackLabel_FaceUpSourcePlaceEventNamesItsInstance(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Open Source", 1, 1, ability.Keywords{}))
	s.G.Push(&StackItem{Kind: StackAbility, Controller: 0, Source: a.ID, Inst: a.Inst, FromKeyword: ability.KeywordTriggerAggressive})
	pl := EventsOfKind(s.G.Log, "place")
	if len(pl) == 0 {
		t.Fatalf("push logged no place event")
	}
	e := pl[len(pl)-1]
	if e.Card != "Open Source" || e.Inst != a.Inst.ID {
		t.Errorf("place event Card %q, Inst %d; want %q, %d", e.Card, e.Inst, "Open Source", a.Inst.ID)
	}
	if want := "player 0 places Aggressive trigger of Open Source on the stack"; e.Detail != want {
		t.Errorf("place event Detail = %q, want %q", e.Detail, want)
	}
}

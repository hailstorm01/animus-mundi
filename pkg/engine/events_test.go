package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// The other tests of this file are in ruletests/events_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestEvents_Case5_NoSatisfiableOptionsEmitsNothing(t *testing.T) {
	s := NewScene(t)
	before := len(s.G.Log)
	s.G.Choose(Decision{Player: 0, Kind: DecideTarget, Prompt: "impossible", Options: Opts(1), Min: 2, Max: 2})
	if n := len(EventsOfKind(s.G.Log[before:], "decision")); n != 0 {
		t.Errorf("an unsatisfiable decision emitted %d decision events", n)
	}
}

// T-0192 (directive #130): ActionKind reads back the kind emitAction wrote, and
// nothing else.
func TestEvent_ActionKind(t *testing.T) {
	for k := ActGenerate; k <= ActEndTurn; k++ {
		s := NewScene(t)
		s.G.EmitAction(Action{Kind: k})
		e := s.G.Log[len(s.G.Log)-1]
		if got, ok := e.ActionKind(); !ok || got != k {
			t.Errorf("ActionKind of %q = %v, %v, want %v, true", e.Detail, got, ok, k)
		}
	}
	for _, e := range []Event{
		{Kind: EventDeploy, Detail: "Deploy"},
		{Kind: EventAction, Detail: "Dance"},
		{Kind: EventAction, Detail: ""},
	} {
		if got, ok := e.ActionKind(); ok {
			t.Errorf("ActionKind of %+v = %v, true, want false", e, got)
		}
	}
}

package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// The other tests of this file are in ruletests/pick_decision_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_MOD_001_PickDecisionTimeoutMinOneTakesFirstOption(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	d := Decision{Player: 0, Kind: DecidePick, Prompt: "pick", Options: Opts(3), Min: 1, Max: 1}
	if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{0}) {
		t.Errorf("a timed-out mandatory pick takes the first legal option in fixed order: got %v, want [0] (FR-MOD-001 §6)", got)
	}
}

func TestFR_MOD_001_PickDecisionTimeoutMinZeroTakesNone(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	d := Decision{Player: 0, Kind: DecidePick, Prompt: "pick", Options: Opts(3), Min: 0, Max: 2}
	if got := s.G.Choose(d); len(got) != 0 {
		t.Errorf("a timed-out optional pick (Min 0) selects none: got %v (FR-MOD-001 §6)", got)
	}
}

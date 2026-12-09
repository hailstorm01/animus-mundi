package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// The other tests of this file are in ruletests/trigger_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_TRG_003_OrderDecisionWithManyOptionsIsNeverFastPathed(t *testing.T) {
	for _, want := range [][]int{{1, 0}, {2, 0, 1}} {
		s := NewScene(t)
		s.Script(0, Answer{Picks: want})
		got := s.G.Choose(OrderDecision(len(want)))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("n=%d: the player's permutation is used as given: got %v, want %v", len(want), got, want)
		}
		if c := len(s.Asked(0)); c != 1 {
			t.Errorf("n=%d: order matters, so Min==Max==len(Options) does not take the take-everything fast path: asked %d times", len(want), c)
		}
	}
}

func TestFR_TRG_003_OrderDecisionFallbackIsCollectionOrder(t *testing.T) {
	cases := map[string]func(s *Scene){
		"timeout":    func(s *Scene) { s.Script(0, Answer{Timeout: true}) },
		"no chooser": func(s *Scene) {},
		"repeat":     func(s *Scene) { s.Script(0, Answer{Picks: []int{2, 2, 0}}) },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			s := NewScene(t)
			setup(s)
			got := s.G.Choose(OrderDecision(3))
			if !reflect.DeepEqual(got, []int{0, 1, 2}) {
				t.Errorf("%s: an order decision falls back to collection order: got %v, want [0 1 2]", name, got)
			}
		})
	}
}

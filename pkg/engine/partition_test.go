package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// The other tests of this file are in ruletests/partition_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

// ptE is decision E: the top card has no option in First.
func ptE() Decision {
	return Decision{
		Player: 0, Kind: DecideLook, Prompt: "partition E", Hidden: true, Min: 3, Max: 3,
		Parts: []Part{{Label: "First", Min: 1, Max: 1}, {Label: "Rest", Min: 2, Max: 2}},
		Options: []Option{
			PtOpt("1 rest", 1, 1),
			PtOpt("2 first (Reserves)", 2, 0), PtOpt("2 first (Main Theater)", 2, 0), PtOpt("2 rest", 2, 1),
			PtOpt("3 first", 3, 0), PtOpt("3 rest", 3, 1),
		},
	}
}

func ptRecord(s *Scene) *DecisionRecord {
	for _, e := range EventsOfKind(s.G.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == DecideLook.String() {
			return e.Decision
		}
	}
	return nil
}

func TestFR_MOD_001_PartitionTimeoutFillsPartsInPrintedOrder(t *testing.T) {
	// Covers: SVY-R41, SVY-R42, SVY-R43
	t.Run("TopCardFirst", func(t *testing.T) {
		s := NewScene(t)
		s.Script(0, Answer{Timeout: true})
		got := s.G.Choose(PtD())
		if want := []int{0, 5, 7}; !slices.Equal(got, want) {
			t.Errorf("a timeout fills First from the top, leaves optional Second empty, and puts the rest in the order seen: got %v, want %v (SVY-R41, SVY-R42)", got, want)
		}
	})
	t.Run("TopCardHasNoOptionInFirst", func(t *testing.T) {
		s := NewScene(t)
		s.Script(0, Answer{Timeout: true})
		got := s.G.Choose(ptE())
		if want := []int{1, 0, 5}; !slices.Equal(got, want) {
			t.Errorf("First takes the first card from the top that has an option in it (card 2, its first option), then cards 1 and 3 in the order seen: got %v, want %v (SVY-R41)", got, want)
		}
	})
	t.Run("InvalidAnswer", func(t *testing.T) {
		s := NewScene(t)
		s.Script(0, Answer{Picks: []int{3, 4, 7}})
		got := s.G.Choose(PtD())
		if want := []int{0, 5, 7}; !slices.Equal(got, want) {
			t.Errorf("an invalid answer gets the timeout's answer: got %v, want %v", got, want)
		}
		if rec := ptRecord(s); rec == nil || rec.How != "invalid" {
			t.Errorf("the decision is recorded with How invalid: %v", rec)
		}
	})
}

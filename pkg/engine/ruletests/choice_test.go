package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"reflect"
	"testing"
)

// --- RandomChooser (lead's request; ADR-0003) ---

// decisionMix returns a deterministic spread of decisions of every kind,
// including Repeats, whose Options always admit a valid answer.
func decisionMix() []Decision {
	var ds []Decision
	for n := 1; n <= 6; n++ {
		for min := 0; min <= n; min++ {
			for max := min; max <= n; max++ {
				for _, k := range []DecisionKind{DecideTarget, DecideMode, DecideOptional} {
					ds = append(ds, Decision{Player: 0, Kind: k, Prompt: "mix", Options: Opts(n), Min: min, Max: max})
				}
			}
		}
		// Repeats: Max may exceed the option count.
		ds = append(ds,
			Decision{Player: 1, Kind: DecideMode, Prompt: "rep", Options: Opts(n), Min: 2, Max: 2, Repeats: true},
			Decision{Player: 1, Kind: DecideMode, Prompt: "rep", Options: Opts(n), Min: 1, Max: 4, Repeats: true},
			Decision{Player: 1, Kind: DecideTarget, Prompt: "rep", Options: Opts(n), Min: 3, Max: 3, Repeats: true},
		)
	}
	ds = append(ds, Decision{Player: 0, Kind: DecideOptional, Prompt: "may", Options: Opts(1), Min: 0, Max: 1})
	return ds
}

func TestRandomChooser_AnswersAreAlwaysValid(t *testing.T) {
	s := NewScene(t)
	ch := RandomChooser(42)
	for round := 0; round < 5; round++ {
		for _, d := range decisionMix() {
			a := ch(s.G, d)
			if a.Timeout {
				t.Fatalf("a random chooser gives a valid answer, never a timeout: %+v", d)
			}
			if !ValidPicks(d, a.Picks) {
				t.Fatalf("random answer %v is not valid for kind=%d options=%d min=%d max=%d repeats=%v",
					a.Picks, d.Kind, len(d.Options), d.Min, d.Max, d.Repeats)
			}
		}
	}
}

func TestRandomChooser_SameSeedSameAnswers(t *testing.T) {
	record := func(seed uint64) []Answer {
		s := NewScene(t)
		ch := RandomChooser(seed)
		var out []Answer
		for _, d := range decisionMix() {
			out = append(out, ch(s.G, d))
		}
		return out
	}
	a, b := record(7), record(7)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("the same seed must give the same sequence of answers")
	}
}

func TestRandomChooser_NotConstant(t *testing.T) {
	s := NewScene(t)
	ch := RandomChooser(3)
	d := Decision{Player: 0, Kind: DecideTarget, Prompt: "spread", Options: Opts(6), Min: 1, Max: 1}
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		seen[fmt.Sprint(ch(s.G, d).Picks)] = true
	}
	if len(seen) < 3 {
		t.Errorf("a random chooser should spread over the options: 100 draws gave %v", seen)
	}
	// Optional decisions: both taking and declining should occur.
	od := Decision{Player: 0, Kind: DecideOptional, Prompt: "may", Options: Opts(1), Min: 0, Max: 1}
	lens := map[int]bool{}
	for i := 0; i < 100; i++ {
		lens[len(ch(s.G, od).Picks)] = true
	}
	if len(lens) < 2 {
		t.Errorf("a random chooser should both take and decline an optional effect over 100 draws: saw %v", lens)
	}
}

func TestRandomChooser_DifferentSeedsDiffer(t *testing.T) {
	draw := func(seed uint64) string {
		s := NewScene(t)
		ch := RandomChooser(seed)
		d := Decision{Player: 0, Kind: DecideTarget, Prompt: "spread", Options: Opts(8), Min: 1, Max: 1}
		var out []int
		for i := 0; i < 40; i++ {
			out = append(out, ch(s.G, d).Picks...)
		}
		return fmt.Sprint(out)
	}
	if draw(1) == draw(2) {
		t.Errorf("different seeds should give different answer sequences")
	}
}

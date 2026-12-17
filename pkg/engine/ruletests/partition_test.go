package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"slices"
	"testing"
)

// Tests for T-0358 (FR-MOD-001 4 and 6, SVY-R41, SVY-R42, SVY-R43, ADR 0010):
// a partitioned decision (Decision.Parts) is one answer that puts each card
// into one part: one option per card, each part within its Min and Max. They
// use synthetic decisions, so they pin the rule, not any one card.

// ptL is decision L: a look at seven cards into Deploy {0,2}, Hand {0,1}, Rest {4,7}.
func ptL() Decision {
	d := Decision{
		Player: 0, Kind: DecideLook, Prompt: "partition L", Hidden: true, Min: 7, Max: 7,
		Parts: []Part{{Label: "Deploy", Min: 0, Max: 2}, {Label: "Hand", Min: 0, Max: 1}, {Label: "Rest", Min: 4, Max: 7}},
	}
	for c := 1; c <= 7; c++ {
		if c == 1 || c == 3 || c == 5 || c == 6 {
			d.Options = append(d.Options, PartOption(fmt.Sprintf("%d deploy a", c), c, 0), PartOption(fmt.Sprintf("%d deploy b", c), c, 0))
		}
		d.Options = append(d.Options, PartOption(fmt.Sprintf("%d hand", c), c, 1), PartOption(fmt.Sprintf("%d rest", c), c, 2))
	}
	return d
}

func TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard(t *testing.T) {
	// Covers: FR-MOD-001
	d := PartitionDecision()
	for _, c := range []struct {
		picks []int
		valid bool
		why   string
	}{
		{[]int{0, 5, 7}, true, "one option per card, each part within its limits"},
		{[]int{3, 6, 2}, true, "card 2 first, card 3 second, card 1 rest"},
		{[]int{4, 7, 2}, true, "the second zone of card 2, and Rest takes two"},
		{[]int{7, 0, 5}, true, "the picks may come in any order"},
		{[]int{3, 4, 7}, false, "card 2 twice and card 1 missing"},
		{[]int{3, 5, 6}, false, "card 2 twice and card 1 missing, every part within its limits"},
		{[]int{1, 5, 7}, false, "First is under its Min"},
		{[]int{0, 3, 7}, false, "First is over its Max"},
		{[]int{0, 0, 7}, false, "an index repeated"},
		{[]int{0, 5}, false, "too few picks"},
		{[]int{0, 5, 8}, false, "an index out of range"},
	} {
		if got := d.Valid(c.picks); got != c.valid {
			t.Errorf("Valid(%v) = %v, want %v: %s (FR-MOD-001 4)", c.picks, got, c.valid, c.why)
		}
	}
}

func TestRandomChooser_PartitionAnswersAreValid(t *testing.T) {
	// Covers: FR-MOD-001
	d, l := PartitionDecision(), ptL()
	deploys2, deploys0, hand := false, false, false
	for seed := uint64(1); seed <= 300; seed++ {
		for _, x := range []Decision{d, l} {
			a := RandomChooser(seed)(nil, x)
			if a.Timeout || !x.Valid(a.Picks) {
				t.Fatalf("seed %d: RandomChooser's answer to %q is not valid: %+v (FR-MOD-001 4)", seed, x.Prompt, a)
			}
			if b := RandomChooser(seed)(nil, x); !slices.Equal(a.Picks, b.Picks) {
				t.Errorf("seed %d: the same seed gave %v then %v for %q", seed, a.Picks, b.Picks, x.Prompt)
			}
		}
		n, h := 0, false
		for _, i := range RandomChooser(seed)(nil, l).Picks {
			switch l.Options[i].Part {
			case 0:
				n++
			case 1:
				h = true
			}
		}
		deploys2 = deploys2 || n == 2
		deploys0 = deploys0 || n == 0
		hand = hand || h
	}
	if !deploys2 || !deploys0 || !hand {
		t.Errorf("over 300 seeds the random answers vary: some deploy 2 (%v), some deploy none (%v), some put a card in Hand (%v)", deploys2, deploys0, hand)
	}
}

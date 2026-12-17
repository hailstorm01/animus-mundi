package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0346: a discard X ("you may discard N cards. If you do, Y") is
// all or nothing (SVY-R63, SVY-R14), and is not asked when it could do nothing
// (SVY-R48). Cards are synthetic. Player 0 deploys a unit "Source" from hand.

// xThenScratch is "you may discard 2 cards. If you do, Scratch 1".
func xThenScratch() ability.Trigger {
	return DeployTriggerWith(true, nil, DiscardN(2), IfYouDo(ScratchN(1)))
}

func TestFR_MOD_001_DiscardXWithTooFewCardsIsNotAsked(t *testing.T) {
	// Covers: SVY-R63, SVY-R48
	for _, tc := range []struct {
		name  string
		hand  []string
		inHnd int
	}{
		{"one card in hand", []string{"A"}, 1},
		{"an empty hand", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, insts := DiscardScene(t, tc.hand)
			s.ScriptPlan(0, nil, nil)
			s.DeploySource(xThenScratch())
			if n := len(s.Asked(0)); n != 0 {
				t.Errorf("a discard 2 X with %d cards in hand could do nothing, so player 0 is asked nothing: asked %d (SVY-R63, FR-MOD-001 sec. 7)", len(tc.hand), n)
			}
			if got := PlacedOrder(s, s.G.Players[0].Reserves[0]); len(got) != 0 {
				t.Errorf("the discard X trigger could do nothing, so it is not placed: placed from %v (SVY-R63, SVY-R48)", got)
			}
			for _, in := range insts {
				if !InHand(s.G.Players[0], in) {
					t.Errorf("the card stays in hand (SVY-R63)")
				}
			}
			s.WantScratches(0, 0, "Y does nothing when X cannot be done (SVY-R63)")
		})
	}
}

func TestFR_MOD_001_DiscardXWithEnoughCardsIsAsked(t *testing.T) {
	// Covers: SVY-R63, SVY-R14
	t.Run("exactly two cards in hand", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A", "B"})
		s.ScriptPlan(0, nil, []Answer{Yes})
		s.DeploySource(xThenScratch())
		asks := s.Asked(0)
		if len(asks) != 1 || asks[0].Kind != DecideOptional {
			t.Fatalf("exactly one 'you may' is asked and no hand decision from a hand of exactly N (FR-MOD-001 sec. 1): got %d decisions", len(asks))
		}
		for _, in := range insts {
			if !InDiscardPile(s.G.Players[0], in) {
				t.Errorf("both cards are discarded (SVY-R63)")
			}
		}
		s.WantScratches(0, 1, "X was done, so Y happens (SVY-R14)")
	})
	t.Run("three cards in hand", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A", "B", "C"})
		s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
			s.Asks[0] = append(s.Asks[0], d)
			switch d.Kind {
			case DecideOptional:
				return Yes
			case DecideHand:
				return Answer{Picks: []int{0, 1}}
			}
			s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
			return Answer{Timeout: true}
		})
		s.Asks = map[PlayerID][]Decision{}
		s.DeploySource(xThenScratch())
		asks := s.Asked(0)
		if len(asks) != 2 || asks[0].Kind != DecideOptional || asks[1].Kind != DecideHand {
			t.Fatalf("a 'you may' and then a hand decision are asked: got %d decisions (SVY-R63, FR-MOD-001 sec. 1)", len(asks))
		}
		if asks[1].Min != 2 || asks[1].Max != 2 {
			t.Errorf("the hand decision picks exactly 2: Min/Max = %d/%d", asks[1].Min, asks[1].Max)
		}
		p := s.G.Players[0]
		if !InDiscardPile(p, insts[0]) || !InDiscardPile(p, insts[1]) {
			t.Errorf("the two picked cards are discarded")
		}
		if !InHand(p, insts[2]) {
			t.Errorf("the third card stays in hand")
		}
		s.WantScratches(0, 1, "X was done, so Y happens (SVY-R14)")
	})
}

func TestFR_TGT_001_DiscardXWithTooFewCardsOnResolutionDiscardsNothing(t *testing.T) {
	// Covers: SVY-R63, SVY-R14
	s, insts := DiscardScene(t, []string{"A", "B"})
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch d.Kind {
		case DecideOrder:
			return Answer{Picks: []int{0, 1}} // the X placed first, so it resolves last
		case DecideOptional:
			return Yes
		case DecideHand:
			return Answer{Picks: []int{0}}
		}
		s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	})
	s.DeployFromHand(0, TrigUnit("Source", xThenScratch(), DeployTrigger(DiscardN(1))))
	p := s.G.Players[0]
	if !InDiscardPile(p, insts[0]) || InDiscardPile(p, insts[1]) || !InHand(p, insts[1]) {
		t.Errorf("only the first card is discarded (by the discard 1); the discard 2 X finds one card and discards nothing (SVY-R63)")
	}
	s.WantScratches(0, 0, "Y does nothing when X discarded nothing (SVY-R14)")
}

func TestFR_TGT_001_MandatoryDiscardWithTooFewCardsDiscardsWhatItCan(t *testing.T) {
	// Covers: SVY-R63
	t.Run("alone", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A"})
		s.Script(0)
		s.RunDiscardSource(DiscardN(2))
		if !InDiscardPile(s.G.Players[0], insts[0]) {
			t.Errorf("a mandatory discard 2 that is no X discards the one card it can (SVY-R63)")
		}
	})
	t.Run("followed by a step that is not IfDone", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A"})
		s.Script(0)
		s.RunDiscardSource(DiscardN(2), ScratchN(1))
		if !InDiscardPile(s.G.Players[0], insts[0]) {
			t.Errorf("the discard is no X without an IfDone step, so it discards what it can (SVY-R63)")
		}
		s.WantScratches(0, 1, "the Scratch is not conditional on the discard (SVY-R63)")
	})
}

// Tests for T-0347: a discard X whose hand choice times out, or is answered
// invalidly, discards nothing (SVY-R14, SVY-R63); a discard that is no X keeps
// the most-recently-added fallback (SVY-R16).

// wantDiscardXUntouched checks that three cards stay in player 0's hand, the
// discard pile is empty and Y did nothing.
func wantDiscardXUntouched(s *Scene, insts []*Instance) {
	s.T.Helper()
	p := s.G.Players[0]
	for i, in := range insts {
		if !InHand(p, in) {
			s.T.Errorf("card %d stays in hand: the discard X selected none (SVY-R14, FR-MOD-001 sec. 6)", i)
		}
	}
	if len(p.Discard) != 0 {
		s.T.Errorf("player 0's discard pile is empty: got %v (SVY-R14)", DiscardNames(p))
	}
	s.WantScratches(0, 0, "X was not carried out, so Y does nothing (SVY-R14)")
}

func TestFR_MOD_001_DiscardXTimeoutDiscardsNothing(t *testing.T) {
	// Covers: SVY-R14, SVY-R63
	s, insts := DiscardScene(t, []string{"A", "B", "C"})
	s.Script(0, Yes, Answer{Timeout: true})
	s.DeploySource(xThenScratch())
	asks := s.Asked(0)
	if len(asks) != 2 || asks[0].Kind != DecideOptional || asks[1].Kind != DecideHand {
		t.Fatalf("a 'you may' and then a hand decision are asked: got %d decisions (SVY-R63)", len(asks))
	}
	if asks[1].Min != 2 || asks[1].Max != 2 {
		t.Errorf("the hand decision picks exactly 2: Min/Max = %d/%d (SVY-R63)", asks[1].Min, asks[1].Max)
	}
	wantDiscardXUntouched(s, insts)
}

func TestFR_MOD_001_InvalidDiscardXAnswerDiscardsNothing(t *testing.T) {
	// Covers: SVY-R14, SVY-R63
	for _, tc := range []struct {
		name string
		ans  Answer
	}{
		{"one pick for a discard of 2", Answer{Picks: []int{0}}},
		{"an out-of-range pick", Answer{Picks: []int{0, 7}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, insts := DiscardScene(t, []string{"A", "B", "C"})
			s.Script(0, Yes, tc.ans)
			s.DeploySource(xThenScratch())
			wantDiscardXUntouched(s, insts)
		})
	}
}

func TestFR_MOD_001_MandatoryDiscardTimeoutStillDiscardsTheNewest(t *testing.T) {
	// Covers: SVY-R16, SVY-R63
	check := func(t *testing.T, s *Scene, insts []*Instance) {
		t.Helper()
		p := s.G.Players[0]
		if !InDiscardPile(p, insts[1]) || !InDiscardPile(p, insts[2]) {
			t.Errorf("a timed-out discard that is no X discards the 2 most recently added cards, B and C: got %v (SVY-R16)", DiscardNames(p))
		}
		if !InHand(p, insts[0]) {
			t.Errorf("A stays in hand (SVY-R16)")
		}
	}
	t.Run("alone", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A", "B", "C"})
		s.Script(0, Answer{Timeout: true})
		s.RunDiscardSource(DiscardN(2))
		check(t, s, insts)
	})
	t.Run("followed by a step that is not IfDone", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"A", "B", "C"})
		s.Script(0, Answer{Timeout: true})
		s.RunDiscardSource(DiscardN(2), ScratchN(1))
		check(t, s, insts)
		s.WantScratches(0, 1, "the Scratch is not conditional on the discard (SVY-R63)")
	})
}

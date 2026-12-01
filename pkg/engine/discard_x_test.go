package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0346: a discard X ("you may discard N cards. If you do, Y") is
// all or nothing (SVY-R63, SVY-R14), and is not asked when it could do nothing
// (SVY-R48). Cards are synthetic. Player 0 deploys a unit "Source" from hand.

// xThenScratch is "you may discard 2 cards. If you do, Scratch 1".
func xThenScratch() ability.Trigger {
	return iydTrigger(true, nil, discardN(2), iydIfDone(scratchN(1)))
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
			s, insts := discardScene(t, tc.hand)
			s.scriptPlan(0, nil, nil)
			s.iydDeploy(xThenScratch())
			if n := len(s.asked(0)); n != 0 {
				t.Errorf("a discard 2 X with %d cards in hand could do nothing, so player 0 is asked nothing: asked %d (SVY-R63, FR-MOD-001 sec. 7)", len(tc.hand), n)
			}
			if got := placedOrder(s, s.g.Players[0].Reserves[0]); len(got) != 0 {
				t.Errorf("the discard X trigger could do nothing, so it is not placed: placed from %v (SVY-R63, SVY-R48)", got)
			}
			for _, in := range insts {
				if !inHand(s.g.Players[0], in) {
					t.Errorf("the card stays in hand (SVY-R63)")
				}
			}
			s.wantScratches(0, 0, "Y does nothing when X cannot be done (SVY-R63)")
		})
	}
}

func TestFR_MOD_001_DiscardXWithEnoughCardsIsAsked(t *testing.T) {
	// Covers: SVY-R63, SVY-R14
	t.Run("exactly two cards in hand", func(t *testing.T) {
		s, insts := discardScene(t, []string{"A", "B"})
		s.scriptPlan(0, nil, []Answer{yes})
		s.iydDeploy(xThenScratch())
		asks := s.asked(0)
		if len(asks) != 1 || asks[0].Kind != DecideOptional {
			t.Fatalf("exactly one 'you may' is asked and no hand decision from a hand of exactly N (FR-MOD-001 sec. 1): got %d decisions", len(asks))
		}
		for _, in := range insts {
			if !inDiscardPile(s.g.Players[0], in) {
				t.Errorf("both cards are discarded (SVY-R63)")
			}
		}
		s.wantScratches(0, 1, "X was done, so Y happens (SVY-R14)")
	})
	t.Run("three cards in hand", func(t *testing.T) {
		s, insts := discardScene(t, []string{"A", "B", "C"})
		s.g.choosers[0] = func(_ *Game, d Decision) Answer {
			s.asks[0] = append(s.asks[0], d)
			switch d.Kind {
			case DecideOptional:
				return yes
			case DecideHand:
				return Answer{Picks: []int{0, 1}}
			}
			s.t.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
			return Answer{Timeout: true}
		}
		s.asks = map[PlayerID][]Decision{}
		s.iydDeploy(xThenScratch())
		asks := s.asked(0)
		if len(asks) != 2 || asks[0].Kind != DecideOptional || asks[1].Kind != DecideHand {
			t.Fatalf("a 'you may' and then a hand decision are asked: got %d decisions (SVY-R63, FR-MOD-001 sec. 1)", len(asks))
		}
		if asks[1].Min != 2 || asks[1].Max != 2 {
			t.Errorf("the hand decision picks exactly 2: Min/Max = %d/%d", asks[1].Min, asks[1].Max)
		}
		p := s.g.Players[0]
		if !inDiscardPile(p, insts[0]) || !inDiscardPile(p, insts[1]) {
			t.Errorf("the two picked cards are discarded")
		}
		if !inHand(p, insts[2]) {
			t.Errorf("the third card stays in hand")
		}
		s.wantScratches(0, 1, "X was done, so Y happens (SVY-R14)")
	})
}

func TestFR_TGT_001_DiscardXWithTooFewCardsOnResolutionDiscardsNothing(t *testing.T) {
	// Covers: SVY-R63, SVY-R14
	s, insts := discardScene(t, []string{"A", "B"})
	s.asks = map[PlayerID][]Decision{}
	s.g.choosers[0] = func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch d.Kind {
		case DecideOrder:
			return Answer{Picks: []int{0, 1}} // the X placed first, so it resolves last
		case DecideOptional:
			return yes
		case DecideHand:
			return Answer{Picks: []int{0}}
		}
		s.t.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	}
	s.deployFromHand(0, trigUnit("Source", xThenScratch(), deployTrigger(discardN(1))))
	p := s.g.Players[0]
	if !inDiscardPile(p, insts[0]) || inDiscardPile(p, insts[1]) || !inHand(p, insts[1]) {
		t.Errorf("only the first card is discarded (by the discard 1); the discard 2 X finds one card and discards nothing (SVY-R63)")
	}
	s.wantScratches(0, 0, "Y does nothing when X discarded nothing (SVY-R14)")
}

func TestFR_TGT_001_MandatoryDiscardWithTooFewCardsDiscardsWhatItCan(t *testing.T) {
	// Covers: SVY-R63
	t.Run("alone", func(t *testing.T) {
		s, insts := discardScene(t, []string{"A"})
		s.script(0)
		s.runDiscardSource(discardN(2))
		if !inDiscardPile(s.g.Players[0], insts[0]) {
			t.Errorf("a mandatory discard 2 that is no X discards the one card it can (SVY-R63)")
		}
	})
	t.Run("followed by a step that is not IfDone", func(t *testing.T) {
		s, insts := discardScene(t, []string{"A"})
		s.script(0)
		s.runDiscardSource(discardN(2), scratchN(1))
		if !inDiscardPile(s.g.Players[0], insts[0]) {
			t.Errorf("the discard is no X without an IfDone step, so it discards what it can (SVY-R63)")
		}
		s.wantScratches(0, 1, "the Scratch is not conditional on the discard (SVY-R63)")
	})
}

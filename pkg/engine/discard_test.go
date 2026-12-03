package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"testing"
)

// Tests for the discard step and the own-hand decision (FR-MOD-001 §1, §6;
// SVY-R16). Synthetic cards only.

func TestFR_MOD_001_DiscardAsksTheControllerForACardFromTheirHand(t *testing.T) {
	s, insts := DiscardScene(t, []string{"A", "B", "C"})
	s.Script(0, Answer{Picks: []int{1}})
	s.Script(1)
	s.RunDiscardSource(DiscardN(1))
	if len(s.Asked(1)) != 0 {
		t.Errorf("the opponent is never asked: got %d decisions (FR-MOD-001)", len(s.Asked(1)))
	}
	asks := s.Asked(0)
	if len(asks) != 1 {
		t.Fatalf("the controller gets exactly one decision, got %d (FR-MOD-001)", len(asks))
	}
	d := asks[0]
	if d.Kind != DecideHand {
		t.Errorf("kind = %v, want Hand (SVY-R16)", d.Kind)
	}
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("picking one card is required: Min/Max = %d/%d, want 1/1", d.Min, d.Max)
	}
	if len(d.Options) != 3 {
		t.Fatalf("options are exactly the 3 hand cards, got %d", len(d.Options))
	}
	for i, o := range d.Options {
		if o.Ref != insts[i].ID {
			t.Errorf("option %d refers to instance %d, want hand card %d", i, o.Ref, insts[i].ID)
		}
	}
	p := s.G.Players[0]
	if n := len(p.Discard); n == 0 || p.Discard[n-1] != insts[1] {
		t.Errorf("the picked card B ends on top of its owner's discard pile, got %v", DiscardNames(p))
	}
	if len(p.Hand) != 2 || p.Hand[0] != insts[0] || p.Hand[1] != insts[2] {
		t.Errorf("the other two cards stay in hand, got %d cards", len(p.Hand))
	}
}

func TestFR_MOD_001_DiscardFromAOneCardHandIsAutomatic(t *testing.T) {
	s, insts := DiscardScene(t, []string{"A"})
	s.Script(0)
	s.RunDiscardSource(DiscardN(1))
	if len(s.Asked(0)) != 0 {
		t.Errorf("choosing from your own one-card hand is not an inspection: the fast path asks nothing, asked %d (FR-MOD-001 §1)", len(s.Asked(0)))
	}
	p := s.G.Players[0]
	if len(p.Hand) != 0 || len(p.Discard) == 0 || p.Discard[len(p.Discard)-1] != insts[0] {
		t.Errorf("the only card is discarded, hand %d, discard %v", len(p.Hand), DiscardNames(p))
	}
}

func TestFR_MOD_001_DiscardFromAnEmptyHandDoesNothing(t *testing.T) {
	s, _ := DiscardScene(t, nil)
	s.Script(0)
	discardBefore := len(s.G.Players[0].Discard)
	s.RunDiscardSource(DiscardN(1))
	if len(s.Asked(0)) != 0 {
		t.Errorf("an empty hand asks nothing, asked %d (FR-MOD-001)", len(s.Asked(0)))
	}
	if len(s.G.Players[0].Discard) != discardBefore {
		t.Errorf("the discard pile is unchanged with an empty hand")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the ability still resolves: stack has %d items", len(s.G.Stack))
	}
	if len(EventsOfKind(s.G.Log, "discard")) != 0 {
		t.Errorf("no discard event with nothing discarded")
	}
}

func TestFR_MOD_001_DiscardTimeoutDiscardsTheCardMostRecentlyAdded(t *testing.T) {
	s, insts := DiscardScene(t, []string{"A", "B", "C"})
	s.Script(0, Answer{Timeout: true})
	s.RunDiscardSource(DiscardN(1))
	p := s.G.Players[0]
	if n := len(p.Discard); n == 0 || p.Discard[n-1] != insts[2] {
		t.Errorf("a timeout discards the card most recently added (C), got discard %v (FR-MOD-001 §6, SVY-R16)", DiscardNames(p))
	}
	if len(p.Hand) != 2 {
		t.Errorf("hand = %d cards, want 2", len(p.Hand))
	}
}

func TestFR_MOD_001_InvalidDiscardAnswerFallsBackToTheCardMostRecentlyAdded(t *testing.T) {
	s, insts := DiscardScene(t, []string{"A", "B", "C"})
	s.Script(0, Answer{Picks: []int{7}})
	s.RunDiscardSource(DiscardN(1))
	p := s.G.Players[0]
	if n := len(p.Discard); n == 0 || p.Discard[n-1] != insts[2] {
		t.Errorf("an out-of-range pick falls back to the card most recently added (C), got discard %v (FR-MOD-001 §6)", DiscardNames(p))
	}
}

func TestFR_MOD_001_DrawThenDiscardTimeoutDiscardsTheCardJustDrawn(t *testing.T) {
	s, _ := DiscardScene(t, []string{"A", "B"})
	drawn := s.OnTop(0, Vanilla("D")...)[0]
	s.Script(0, Answer{Timeout: true})
	s.RunDiscardSource(DrawN(1), DiscardN(1))
	p := s.G.Players[0]
	if n := len(p.Discard); n == 0 || p.Discard[n-1] != drawn {
		t.Errorf("a timeout discards the card just drawn (D), got discard %v (FR-MOD-001 §6)", DiscardNames(p))
	}
	if len(p.Hand) != 2 {
		t.Errorf("hand = %d cards, want the original 2", len(p.Hand))
	}
}

func TestFR_MOD_001_DrawThenDiscardFromAnEmptyHandDiscardsTheDrawnCardAutomatically(t *testing.T) {
	s, _ := DiscardScene(t, nil)
	drawn := s.OnTop(0, Vanilla("D")...)[0]
	s.Script(0)
	s.RunDiscardSource(DrawN(1), DiscardN(1))
	if len(s.Asked(0)) != 0 {
		t.Errorf("the drawn card is the only option, so nothing is asked, asked %d (FR-MOD-001 §1, §6)", len(s.Asked(0)))
	}
	p := s.G.Players[0]
	if n := len(p.Discard); n == 0 || p.Discard[n-1] != drawn || len(p.Hand) != 0 {
		t.Errorf("the drawn card is discarded, discard %v, hand %d", DiscardNames(p), len(p.Hand))
	}
}

func TestFR_MOD_001_DiscardEmitsADiscardEvent(t *testing.T) {
	s, insts := DiscardScene(t, []string{"A", "B", "C"})
	s.Script(0, Answer{Picks: []int{1}})
	s.RunDiscardSource(DiscardN(1))
	decAt, discAt := -1, -1
	n := 0
	for i, e := range s.G.Log {
		if e.Kind == "decision" && e.Decision != nil && e.Decision.Kind == "Hand" && decAt < 0 {
			decAt = i
		}
		if e.Kind == "discard" {
			n++
			discAt = i
			if e.Player != 0 || e.Card != "B" || e.Inst != insts[1].ID {
				t.Errorf("discard event = player %d card %q inst %d, want player 0 card B inst %d", e.Player, e.Card, e.Inst, insts[1].ID)
			}
			if e.Zone != "Hand" {
				t.Errorf("discard event zone = %q, want Hand (where it came from)", e.Zone)
			}
			if want := fmt.Sprintf("player %d discards %s", 0, "B"); e.Detail != want {
				t.Errorf("discard event detail = %q, want %q", e.Detail, want)
			}
		}
	}
	if n != 1 {
		t.Fatalf("want one discard event, got %d", n)
	}
	if decAt < 0 || discAt < decAt {
		t.Errorf("the discard event comes after the step's decision event (decision at %d, discard at %d)", decAt, discAt)
	}
}

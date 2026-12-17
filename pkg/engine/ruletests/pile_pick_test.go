package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0077: an untargeted pick from your discard pile (SVY-R3, SVY-R14,
// SVY-R16), the card steps that move the picked card, and the top-down timeout
// for cards in a pile (FR-MOD-001 sec. 6, board directive #59 (1)). Cards are
// synthetic. Scenes deploy a unit "Source" from player 0's hand (see DeploySource);
// its deploy trigger runs the steps under test. Player 1 is the opponent.

func TestFR_TGT_001_PilePickOffersMatchingCardsInYourDiscardPile(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	mine := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Structure("Wall", 0, 3, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.InDiscard(1, Unit("Theirs", 1, 1, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("On Field", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, UnitInDiscard, 0)))
	asks := AskedKind(s, 0, DecidePick)
	if len(asks) != 1 {
		t.Fatalf("one pick question, got %d", len(asks))
	}
	want := InstIDs(mine[0], mine[2])
	if got := Refs(asks[0]); !slices.Equal(got, want) {
		t.Errorf("options are exactly the unit cards in your discard pile, bottom first: got %v, want %v (FR-TGT-001 Zone)", got, want)
	}
	if asks[0].Kind != DecidePick || asks[0].Player != 0 {
		t.Errorf("the controller is asked a DecidePick: %+v", asks[0])
	}
}

func TestFR_TGT_001_PilePickIsMadeOnResolutionFromWhatMatchesThen(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	old := s.InDiscard(0, Unit("Old", 1, 1, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Doomed", 1, 5, ability.Keywords{}))
	kill := ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget}
	targets := []ability.Target{{Filter: OtherAlliedUnits}}
	s.ScriptPicks(Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, targets, kill, PickStep(ability.OpReturnToHand, UnitInDiscard, 0)))
	if s.Alive(ally) {
		t.Fatalf("the kill step destroyed the chosen ally")
	}
	asks := AskedKind(s, 0, DecidePick)
	if len(asks) != 1 {
		t.Fatalf("two cards match when the pick resolves, so one question: got %d", len(asks))
	}
	want := InstIDs(old[0], ally.Inst)
	if got := Refs(asks[0]); !slices.Equal(got, want) {
		t.Errorf("a unit card that reached the pile earlier in the same resolution is offered: got %v, want %v (SVY-R3)", got, want)
	}
}

func TestFR_TGT_001_PilePickPutsTheCardOnTheBottomOfItsOwnersDeck(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Picks: []int{1}})
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpPutOnDeck, UnitInDiscard, 0)))
	p := s.G.Players[0]
	if InDiscardPile(p, cards[1]) {
		t.Errorf("the picked card leaves the discard pile")
	}
	if !InDiscardPile(p, cards[0]) {
		t.Errorf("the card that was not picked stays in the discard pile")
	}
	if n := len(p.Deck); n == 0 || p.Deck[n-1] != cards[1] {
		t.Errorf("the picked card is the last card of its owner's deck (bottom)")
	}
}

func TestFR_TGT_001_PilePickCanReturnTheCardToHand(t *testing.T) {
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, UnitInDiscard, 0)))
	p := s.G.Players[0]
	if !InHand(p, cards[0]) {
		t.Errorf("the picked card goes to its owner's hand")
	}
	if InDiscardPile(p, cards[0]) {
		t.Errorf("the picked card leaves the discard pile")
	}
	if !InDiscardPile(p, cards[1]) {
		t.Errorf("the card that was not picked stays in the discard pile")
	}
}

func TestFR_TGT_001_PilePickWithNoMatchDoesNothing(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	s.InDiscard(0, Structure("Wall", 0, 3, ability.Keywords{}))
	s.InDiscard(1, Unit("Theirs", 1, 1, ability.Keywords{}))
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, UnitInDiscard, 0), ScratchN(1)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked when nothing matches: %d decisions", n)
	}
	if n := len(EventsOfKind(s.G.Log, "decision")); n != 0 {
		t.Errorf("no decision event is emitted when nothing matches: %d", n)
	}
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Errorf("only the pick clause does nothing; the ability still resolves, so Scratch happens: %d Scratch Companies, want 1", n)
	}
}

func TestFR_MOD_001_SinglePilePickWithOneMatchIsNotAsked(t *testing.T) {
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("Only", 1, 1, ability.Keywords{}), Structure("Wall", 0, 3, ability.Keywords{}))
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, UnitInDiscard, 0)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single pick with one match is made without a question (FR-MOD-001 sec. 1): %d decisions", n)
	}
	if !InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the only match was picked and moved")
	}
}

func TestFR_MOD_001_PilePickTimeoutPicksTheTopCard(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	// Created A, B, C (A has the lowest ID), then reordered to lie bottom to top as A, C, B.
	insts := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}), Unit("C", 1, 1, ability.Keywords{}))
	ia, ib, ic := insts[0], insts[1], insts[2]
	p := s.G.Players[0]
	s.Fx.TakeCard(ib)
	s.Fx.TakeCard(ic)
	s.Fx.PutCard(ic, ZoneDiscard, false)
	s.Fx.PutCard(ib, ZoneDiscard, false)
	if got := p.Discard; len(got) != 3 || got[0] != ia || got[1] != ic || got[2] != ib {
		t.Fatalf("setup: the discard pile should be A, C, B from the bottom")
	}
	s.Script(0, Answer{Timeout: true})
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, UnitInDiscard, 0)))
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("three matches are asked once: %d", n)
	}
	if !InHand(p, ib) {
		t.Errorf("a timeout picks cards in a pile from the top down: B, the top card, is picked (FR-MOD-001 sec. 6)")
	}
	if InHand(p, ia) || InHand(p, ic) {
		t.Errorf("only the top card is picked, not the oldest (A) or the first option (A)")
	}
}

func TestFR_TRG_005_IfYouDoRunsYAfterAPilePick(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(true, OneOpposingHQ, PickStep(ability.OpPutOnDeck, UnitInDiscard, 0), IfYouDo(DmgTo(3, 0))))
	p := s.G.Players[0]
	if n := len(p.Deck); n == 0 || p.Deck[n-1] != cards[0] {
		t.Errorf("X put the picked card on the bottom of the deck")
	}
	s.WantDamage(s.G.Players[1].HQ, 3)
}

func TestFR_TRG_005_IfYouDoSkipsYWhenThePilePickPicksNothing(t *testing.T) {
	// Covers: SVY-R14, SVY-R16
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Timeout: true})
	s.DeploySource(DeployTriggerWith(true, OneOpposingHQ, PickStep(ability.OpPutOnDeck, UnitInDiscard, 1), IfYouDo(DmgTo(3, 0))))
	if n := len(AskedKind(s, 0, DecidePick)); n != 1 {
		t.Fatalf("an 'up to' pick is asked even with one option: %d", n)
	}
	if !InDiscardPile(s.G.Players[0], cards[0]) {
		t.Errorf("an 'up to' selection selects none on a timeout, so no card moves (FR-MOD-001 sec. 6)")
	}
	s.WantDamage(s.G.Players[1].HQ, 0)
}

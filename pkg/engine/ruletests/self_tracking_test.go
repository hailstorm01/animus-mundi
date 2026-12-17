package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for death triggers that move the dying card itself (FR-ZON-004,
// Self-Relocating Trigger Tracking; FR-TRG-006 identity): the trigger tracks
// the exact card instance in its owner's discard pile and does nothing if that
// instance has already left it.

func putSelfOnDeck(bottom bool) ability.Step {
	return ability.Step{Op: ability.OpPutOnDeck, Subject: ability.SubjectSelf, Bottom: bottom}
}

func TestFR_ZON_004_DeathTriggerReturnsItselfToOwnersHand(t *testing.T) {
	s := NewScene(t)
	inst := KillOnP1(s, Mortal("Tide", 1, 1, KilledTrigger(ReturnSelf())))
	p := s.G.Players[1]
	if !InHand(p, inst) {
		t.Errorf("'return it to its owner's hand' puts the killed card in its owner's hand (FR-ZON-004)")
	}
	if slices.Contains(p.Discard, inst) {
		t.Errorf("the returned card has left the discard pile (FR-ZON-004)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the trigger resolves: %d items", len(s.G.Stack))
	}
}

func TestFR_ZON_004_DeathTriggerPutsItselfOnBottomOfOwnersDeck(t *testing.T) {
	s := NewScene(t)
	inst := KillOnP1(s, Mortal("Front", 1, 1, KilledTrigger(putSelfOnDeck(true))))
	p := s.G.Players[1]
	if n := len(p.Deck); n == 0 || p.Deck[n-1] != inst {
		t.Errorf("'put it on the bottom of its owner's deck' makes the card the last card of the deck (FR-ZON-004)")
	}
	if slices.Contains(p.Discard, inst) || InHand(p, inst) {
		t.Errorf("the card is only in the deck, not in discard or hand (FR-ZON-004)")
	}
}

func TestFR_ZON_004_DeathTriggerPutsItselfOnTopOfOwnersDeck(t *testing.T) {
	s := NewScene(t)
	inst := KillOnP1(s, Mortal("Topper", 1, 1, KilledTrigger(putSelfOnDeck(false))))
	p := s.G.Players[1]
	if len(p.Deck) == 0 || p.Deck[0] != inst {
		t.Errorf("putting the card on its owner's deck without 'bottom' makes it the top card (FR-ZON-004)")
	}
	if slices.Contains(p.Discard, inst) {
		t.Errorf("the card has left the discard pile (FR-ZON-004)")
	}
}

func TestFR_ZON_004_OtherStepsOfTheSameEffectStillRun(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A", "B")...)
	inst := KillOnP1(s, Mortal("Tide", 1, 1, KilledTrigger(DrawN(1), ReturnSelf())))
	p := s.G.Players[1]
	if !InHand(p, cards[0]) || !InHand(p, inst) || InHand(p, cards[1]) {
		t.Errorf("a Draw 1 and a return-self in one effect both happen (FR-TRG-004, FR-ZON-004)")
	}
}

// twoSelfMovers prints a return-to-hand and a put-on-bottom death trigger,
// each also drawing a card. Options are in printed order: 0 = return, 1 = bottom.
func twoSelfMovers() *Card {
	return Mortal("Twin", 1, 1,
		KilledTrigger(ReturnSelf(), DrawN(1)),
		KilledTrigger(putSelfOnDeck(true), DrawN(1)))
}

func TestFR_ZON_004_ReturnResolvingFirstFizzlesThePutOnBottom(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A", "B")...)
	s.Script(0)
	s.Script(1, Answer{Picks: []int{1, 0}}) // the first pick is placed first and resolves last
	inst := KillOnP1(s, twoSelfMovers())
	p := s.G.Players[1]
	if !InHand(p, inst) {
		t.Errorf("the return trigger resolves first and moves the card to hand (FR-ZON-004)")
	}
	if slices.Contains(p.Deck, inst) || slices.Contains(p.Discard, inst) {
		t.Errorf("the put-on-bottom trigger fizzles because the card already left the discard pile (FR-ZON-004)")
	}
	if !InHand(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("the fizzled trigger's other step (Draw) still happens (FR-ZON-004)")
	}
}

func TestFR_ZON_004_PutOnBottomResolvingFirstFizzlesTheReturn(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A", "B")...)
	s.Script(0)
	s.Script(1, Answer{Picks: []int{0, 1}})
	inst := KillOnP1(s, twoSelfMovers())
	p := s.G.Players[1]
	if n := len(p.Deck); n == 0 || p.Deck[n-1] != inst {
		t.Errorf("the put-on-bottom trigger resolves first and puts the card last in the deck (FR-ZON-004)")
	}
	if InHand(p, inst) || slices.Contains(p.Discard, inst) {
		t.Errorf("the return trigger fizzles because the card already left the discard pile (FR-ZON-004)")
	}
	if !InHand(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("the fizzled trigger's other step (Draw) still happens (FR-ZON-004)")
	}
}

func TestFR_ZON_004_AnotherCopyInDiscardIsNeverMoved(t *testing.T) {
	// FR-TRG-006: tracking is by card instance, not by name. Covers both the
	// moving trigger and the fizzled one.
	for _, picks := range [][]int{{1, 0}, {0, 1}} {
		s := NewScene(t)
		s.Script(0)
		s.Script(1, Answer{Picks: picks})
		card := twoSelfMovers()
		other := &Instance{ID: s.Fx.NewID(), Card: card, Owner: 1}
		s.G.Players[1].Discard = append(s.G.Players[1].Discard, other)
		inst := KillOnP1(s, card)
		p := s.G.Players[1]
		if !slices.Contains(p.Discard, other) || InHand(p, other) || slices.Contains(p.Deck, other) {
			t.Errorf("picks %v: another copy of the same card in discard is never moved (FR-TRG-006)", picks)
		}
		if !InHand(p, inst) && !slices.Contains(p.Deck, inst) {
			t.Errorf("picks %v: the dead card itself is moved (FR-ZON-004)", picks)
		}
	}
}

func TestFR_ZON_004_SingleTriggerMovesOnlyTheDeadInstanceNotASameNamedCopy(t *testing.T) {
	// The copy was in the discard pile first; the trigger must not pick it.
	s := NewScene(t)
	card := Mortal("Tide", 1, 1, KilledTrigger(ReturnSelf()))
	other := &Instance{ID: s.Fx.NewID(), Card: card, Owner: 1}
	s.G.Players[1].Discard = append(s.G.Players[1].Discard, other)
	inst := KillOnP1(s, card)
	p := s.G.Players[1]
	if !InHand(p, inst) || InHand(p, other) || !slices.Contains(p.Discard, other) {
		t.Errorf("only the exact dead instance returns to hand; the same-named copy stays in discard (FR-TRG-006)")
	}
}

func TestFR_ZON_004_EachPlayersCardGoesToItsOwnersZone(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Mortal("Tide", 1, 1, KilledTrigger(ReturnSelf())))
	def := s.Put(1, ZoneMainTheater, Mortal("Front", 1, 1, KilledTrigger(putSelfOnDeck(true))))
	ai, di := att.Inst, def.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(att) || s.Alive(def) {
		t.Fatalf("precondition: both units die together")
	}
	p0, p1 := s.G.Players[0], s.G.Players[1]
	if !InHand(p0, ai) || InHand(p1, ai) || slices.Contains(p1.Deck, ai) {
		t.Errorf("player 0's card returns to player 0's hand (FR-ZON-004)")
	}
	if n := len(p1.Deck); n == 0 || p1.Deck[n-1] != di || slices.Contains(p0.Deck, di) || InHand(p0, di) {
		t.Errorf("player 1's card goes to the bottom of player 1's own deck (FR-ZON-004)")
	}
	if slices.Contains(p0.Discard, ai) || slices.Contains(p1.Discard, di) {
		t.Errorf("neither card is left in the discard pile (FR-ZON-004)")
	}
}

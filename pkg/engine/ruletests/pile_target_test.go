package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0081: a chosen target in a discard pile, chosen when the trigger
// is placed (SVY-R3) and verified again when it resolves (FR-TGT-003). Cards are
// synthetic. Scenes deploy a unit "Source" from player 0's hand (see DeploySource);
// its deploy trigger runs the steps under test. Player 1 is the opponent.

func TestFR_TGT_001_PileTargetOffersMatchingCardsInYourDiscardPile(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	mine := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Structure("Wall", 0, 3, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.InDiscard(1, Unit("Theirs", 1, 1, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("On Field", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpReturnToHand, 0)))
	asks := s.Asked(0)
	if len(asks) != 1 {
		t.Fatalf("one target question, got %d decisions", len(asks))
	}
	d := asks[0]
	if d.Kind != DecideTarget || d.Player != 0 {
		t.Errorf("the controller is asked a DecideTarget: %+v", d)
	}
	if got, want := Refs(d), InstIDs(mine[0], mine[2]); !slices.Equal(got, want) {
		t.Errorf("options are exactly the unit cards in your discard pile, bottom first: got %v, want %v (FR-TGT-001 zone criterion)", got, want)
	}
	var labels []string
	for _, o := range d.Options {
		labels = append(labels, o.Label)
	}
	if !slices.Equal(labels, []string{"A", "B"}) {
		t.Errorf("options are labelled with their card names: %v", labels)
	}
}

func TestFR_TGT_001_PileTargetIsChosenOnPlacement(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{1}})
	var placed []StackItem
	asksAtPlace := -1
	s.OnAbilityPlaced(func(asked int, it StackItem) {
		placed = append(placed, it)
		asksAtPlace = asked
	})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpReturnToHand, 0)))
	if len(placed) != 1 {
		t.Fatalf("one ability item is placed, got %d", len(placed))
	}
	if asksAtPlace != 1 {
		t.Errorf("the target is chosen before the ability is placed (SVY-R3): %d questions asked by then, want 1", asksAtPlace)
	}
	if len(placed[0].Chosen) != 1 || !slices.Equal(placed[0].Chosen[0], []int{cards[1].ID}) {
		t.Errorf("the item waits on the stack holding the chosen card's instance ID %d: %v", cards[1].ID, placed[0].Chosen)
	}
}

func TestFR_TGT_001_PileTargetReturnsTheChosenCardToHand(t *testing.T) {
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpReturnToHand, 0)))
	p := s.G.Players[0]
	if InDiscardPile(p, cards[0]) {
		t.Errorf("the chosen card leaves the discard pile")
	}
	if LastInstance(p.Hand) != cards[0] {
		t.Errorf("the chosen card is the last card of its owner's hand")
	}
	if !InDiscardPile(p, cards[1]) {
		t.Errorf("the card that was not chosen stays in the discard pile")
	}
}

func TestFR_TGT_001_PileTargetCanGoOnTheBottomOfTheDeck(t *testing.T) {
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{1}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpPutOnDeck, 0)))
	p := s.G.Players[0]
	if InDiscardPile(p, cards[1]) {
		t.Errorf("the chosen card leaves the discard pile")
	}
	if LastInstance(p.Deck) != cards[1] {
		t.Errorf("the chosen card is the last card of its owner's deck (bottom)")
	}
	if !InDiscardPile(p, cards[0]) {
		t.Errorf("the card that was not chosen stays in the discard pile")
	}
}

func TestFR_TGT_003_PileTargetThatLeftThePileIsIllegal(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R3
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	a := cards[0]
	s.Script(0, Answer{Picks: []int{0}})
	s.OnAbilityPlaced(func(int, StackItem) {
		// After placement and before resolution, the chosen card leaves the pile.
		if InDiscardPile(s.G.Players[0], a) {
			s.Fx.TakeCard(a)
			s.Fx.PutCard(a, ZoneDeck, true)
		}
	})
	slots := []ability.Target{UnitInDiscardTarget(0), OneOpposingHQ[0]}
	s.DeploySource(DeployTriggerWith(false, slots, DmgTo(2, 1), TargetStep(ability.OpReturnToHand, 0), IfYouDo(DmgTo(5, 1))))
	p := s.G.Players[0]
	if InHand(p, a) {
		t.Errorf("a chosen card that left the pile is illegal at resolution, so it is not returned to hand (FR-TGT-003)")
	}
	if LastInstance(p.Deck) != a {
		t.Errorf("the card stays where it went (the bottom of the deck)")
	}
	s.WantDamage(s.G.Players[1].HQ, 2)
}

func TestFR_TGT_003_PileTargetUpToNKeepsTheCardsStillInThePile(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R11
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}), Unit("C", 1, 1, ability.Keywords{}))
	a, b, c := cards[0], cards[1], cards[2]
	s.Script(0, Answer{Picks: []int{0, 1}})
	s.OnAbilityPlaced(func(int, StackItem) {
		if InDiscardPile(s.G.Players[0], a) {
			s.Fx.TakeCard(a)
			s.Fx.PutCard(a, ZoneDeck, true)
		}
	})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(2)}, TargetStep(ability.OpReturnToHand, 0)))
	p := s.G.Players[0]
	if InHand(p, a) {
		t.Errorf("the card that left the pile is not returned (FR-TGT-003)")
	}
	if !InHand(p, b) || InDiscardPile(p, b) {
		t.Errorf("the other chosen card, still in the pile, is returned to hand (partial invalidation, FR-TGT-003)")
	}
	if !InDiscardPile(p, c) {
		t.Errorf("a card that was not chosen stays in the discard pile")
	}
}

func TestFR_TGT_003_PileTargetWithNoMatchAsksNothing(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R16
	s := NewScene(t)
	s.InDiscard(0, Structure("Wall", 0, 3, ability.Keywords{}))
	theirs := s.InDiscard(1, Unit("Theirs", 1, 1, ability.Keywords{}))
	s.Script(0)
	places := 0
	s.OnAbilityPlaced(func(int, StackItem) { places++ })
	handBefore := len(s.G.Players[0].Hand)
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, ScratchN(1), TargetStep(ability.OpReturnToHand, 0)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked when no card matches: %d decisions", n)
	}
	if n := len(EventsOfKind(s.G.Log, "decision")); n != 0 {
		t.Errorf("no decision event is emitted when no card matches: %d", n)
	}
	if places != 1 {
		t.Errorf("the trigger is still placed: %d ability items placed", places)
	}
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Errorf("the ability still resolves, so Scratch happens: %d Scratch Companies, want 1", n)
	}
	if len(s.G.Players[0].Hand) != handBefore || len(s.G.Players[0].Discard) != 1 || !InDiscardPile(s.G.Players[1], theirs[0]) {
		t.Errorf("nothing moves when nothing was chosen")
	}
}

func TestFR_MOD_001_SinglePileTargetIsNotAsked(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("Only", 1, 1, ability.Keywords{}), Structure("Wall", 0, 3, ability.Keywords{}))
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpReturnToHand, 0)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single target with one legal option is chosen without a question (FR-MOD-001 sec. 1): %d decisions", n)
	}
	if !InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the only legal card was chosen and returned to hand")
	}
}

func TestFR_MOD_001_PileTargetTimeoutChoosesTheTopCard(t *testing.T) {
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
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, TargetStep(ability.OpReturnToHand, 0)))
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("three matches are asked once: %d", n)
	}
	if !InHand(p, ib) {
		t.Errorf("a timeout chooses cards in a pile from the top down: B, the top card, is chosen (FR-MOD-001 sec. 6)")
	}
	if InHand(p, ia) || InHand(p, ic) {
		t.Errorf("only the top card is chosen, not the oldest (A) or the first option (A)")
	}
}

func TestFR_TGT_001_AssetStepOnAPileSlotDoesNothing(t *testing.T) {
	s := NewScene(t)
	cards := s.InDiscard(0, Unit("A", 1, 1, ability.Keywords{}), Unit("B", 1, 1, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Bystander", 0, 5, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{UnitInDiscardTarget(0)}, DmgTo(3, 0), TargetStep(ability.OpReturnToHand, 0)))
	if dmg := NonCombatDamage(s.G.Log); len(dmg) != 0 {
		t.Errorf("a damage step on a pile slot damages nothing, there being no asset chosen: %+v", dmg)
	}
	if !InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the card step beside it still moves the chosen card")
	}
}

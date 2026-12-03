package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for "At the start of your turn" triggers (T-0245, board directive #15 (1)):
// they are placed in APNAP order and resolve completely, cascades included, in the
// Ready Phase, before the Draw Phase (FR-TRN-001 1, FR-TRG-003, FR-TRG-004).

func TestFR_TRN_001_StartOfTurnTriggerResolvesBeforeDraw(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, StartStructure("Bivouac", StartSteps(ability.TurnYours, ScratchN(1))))
	s.EndTurn()
	cards := s.OnTop(0, Vanilla("A", "B", "C")...)
	s.EndTurn()
	p := s.G.Players[0]
	if !Scratched(p, cards[0]) {
		t.Errorf("the start-of-turn Scratch resolves before the Draw Phase and takes the top card (FR-TRN-001 1)")
	}
	if !InHand(p, cards[1]) {
		t.Errorf("the Draw Phase then draws the card second from the top, because the trigger already took the top one (FR-TRN-001 1-2)")
	}
	if s.G.Phase != PhaseMain || len(s.G.Stack) != 0 {
		t.Errorf("after the turn start the phase is Main with an empty stack: phase %v, stack %d", s.G.Phase, len(s.G.Stack))
	}
}

func TestFR_TRN_001_StartOfYourTurnOnly(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, StartStructure("Bivouac", StartSteps(ability.TurnYours, ScratchN(1))))
	p := s.G.Players[0]
	deck, faceDown := len(p.Deck), FaceDownCount(p)
	s.EndTurn() // player 1's turn starts
	if len(p.Deck) != deck || FaceDownCount(p) != faceDown {
		t.Errorf("\"at the start of your turn\" does not fire when the opponent's turn starts (FR-TRN-001 1): deck %d -> %d, Scratch Companies %d -> %d",
			deck, len(p.Deck), faceDown, FaceDownCount(p))
	}
}

func TestFR_TRN_001_StartOfTurnTriggerAfterReady(t *testing.T) {
	s := NewScene(t)
	tapped := s.Put(0, ZoneMainTheater, Unit("Tired", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
	allied := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}
	s.Put(0, ZoneMainTheater, StartStructure("Bivouac",
		StartTrigger(ability.TurnYours, ability.Effect{Targets: []ability.Target{{Filter: allied}}, Steps: []ability.Step{ArmorStep(1, 0)}})))
	tapped.Exhausted = true
	s.EndTurn()
	if !tapped.Exhausted {
		t.Fatalf("precondition: the opponent's turn does not ready player 0's assets")
	}
	asked, readiedWhenAsked := 0, true
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		if d.Kind == DecideTarget {
			asked++
			if tapped.Exhausted {
				readiedWhenAsked = false
			}
		}
		return Answer{Picks: []int{0}}
	})
	s.EndTurn()
	if asked == 0 {
		t.Fatalf("with two allied units the start trigger asks its controller for a target")
	}
	if !readiedWhenAsked {
		t.Errorf("start-of-turn triggers are placed after the active player's assets ready (FR-TRN-001 1): the unit was still Exhausted when the target was chosen")
	}
}

func TestFR_TRN_001_StartOfTurnCascadeResolvesBeforeDraw(t *testing.T) {
	// Covers: FR-TRG-004
	s := NewScene(t)
	allied := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}
	s.Put(0, ZoneMainTheater, Mortal("Fragile", 1, 1, KilledTrigger(ScratchN(1))))
	s.Put(0, ZoneMainTheater, StartStructure("Bivouac", StartSteps(ability.TurnYours, AllDamage(1, allied), ScratchN(1))))
	s.EndTurn()
	cards := s.OnTop(0, Vanilla("A", "B", "C")...)
	s.EndTurn()
	p := s.G.Players[0]
	if !Scratched(p, cards[0]) || !Scratched(p, cards[1]) {
		t.Errorf("the start trigger and the death trigger it causes both resolve before the Draw Phase, taking the top two cards (FR-TRN-001 1, FR-TRG-004)")
	}
	if !InHand(p, cards[2]) {
		t.Errorf("the Draw Phase draws the third card from the top (FR-TRN-001 2)")
	}
}

func TestFR_TRG_003_StartOfTurnTriggersInAPNAPOrder(t *testing.T) {
	// Both decks are empty and both triggers are Draw 1, so whichever resolves
	// first loses at its own sweep. The non-active player's trigger is placed on
	// top and resolves first, so player 1 loses and player 0 wins.
	s := NewScene(t)
	s.EndTurn()
	s.Put(0, ZoneMainTheater, StartStructure("Mine", StartSteps(ability.TurnYours, DrawN(1))))
	s.Put(1, ZoneMainTheater, StartStructure("Theirs", StartSteps(ability.TurnAny, DrawN(1))))
	s.G.Players[0].Deck = nil
	s.G.Players[1].Deck = nil
	s.EndTurn()
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("the non-active player's start trigger resolves first (FR-TRG-003): player 1 draws from an empty deck and loses, outcome %+v", s.G.Outcome)
	}
}

func TestFR_TRG_003_TwoStartOfTurnTriggersAreOrdered(t *testing.T) {
	// Covers: SVY-R7
	// Options are in collection order: 0 = Scratch, 1 = Draw. Placing option 1
	// first puts Scratch on top, so it resolves first.
	run := func(picks []int) (*Scene, []*Instance, []Decision) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, StartStructure("Twin",
			StartSteps(ability.TurnYours, ScratchN(1)), StartSteps(ability.TurnYours, DrawN(1))))
		s.EndTurn()
		cards := s.OnTop(0, Vanilla("A", "B", "C")...)
		s.Script(0, Answer{Picks: picks})
		s.EndTurn()
		return s, cards, s.Asked(0)
	}
	s, cards, asked := run([]int{1, 0})
	if len(asked) != 1 || asked[0].Kind != DecideOrder || asked[0].Player != 0 || len(asked[0].Options) != 2 {
		t.Fatalf("two simultaneous start triggers of one player are ordered with one DecideOrder of 2 options at turn start (FR-TRG-003, SVY-R7): %+v", asked)
	}
	p := s.G.Players[0]
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("answer [1 0]: Scratch resolves first and takes the top card, then Draw takes the next (FR-TRG-003)")
	}
	s2, cards2, _ := run([]int{0, 1})
	p2 := s2.G.Players[0]
	if !InHand(p2, cards2[0]) || !Scratched(p2, cards2[1]) {
		t.Errorf("answer [0 1]: Draw resolves first and takes the top card, then Scratch takes the next (FR-TRG-003)")
	}
}

func TestFR_TRN_001_MatchEndsDuringStartOfTurn(t *testing.T) {
	s := NewScene(t)
	hqs := ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}
	s.Put(0, ZoneMainTheater, StartStructure("Bivouac", StartSteps(ability.TurnYours, AllDamage(20, hqs))))
	s.EndTurn()
	p := s.G.Players[0]
	hand, deck := len(p.Hand), len(p.Deck)
	s.EndTurn()
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Fatalf("the start trigger defeats the opposing Headquarters, so player 0 wins: outcome %+v", s.G.Outcome)
	}
	if len(p.Hand) != hand || len(p.Deck) != deck {
		t.Errorf("the match ended during the Ready Phase, so no Draw Phase happens (FR-TRN-001): hand %d -> %d, deck %d -> %d",
			hand, len(p.Hand), deck, len(p.Deck))
	}
}

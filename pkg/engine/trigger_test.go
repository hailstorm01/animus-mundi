package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// Tests for the self-deploy trigger pipeline (FR-TRG-003, FR-TRG-004) and the
// DecideOrder decision kind. Cross-player APNAP and the deep-cascade case of
// FR-TRG-004 are out of scope here (T-0008, board directive #11).

// --- deploy triggers resolve after the card is on the battlefield ---

func TestFR_TRG_004_DeployTriggerResolvesAfterCardIsOnBattlefield(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B")...)
	p := s.G.Players[0]
	handBefore := len(p.Hand)
	var sawSource bool
	var handAtAsk int
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		for _, a := range p.Reserves {
			if a.ID == d.Options[0].Ref {
				sawSource = true
			}
		}
		handAtAsk = len(p.Hand)
		return Answer{Timeout: true}
	})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	if !sawSource {
		t.Errorf("triggers are ordered after the deploy resolved, with the source asset already on the battlefield (FR-TRG-004)")
	}
	if handAtAsk != handBefore {
		t.Errorf("no trigger has resolved when the player orders them: hand %d, want %d (FR-TRG-004)", handAtAsk, handBefore)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the triggers have resolved: %d items", len(s.G.Stack))
	}
	if !InHand(p, cards[0]) && !InHand(p, cards[1]) {
		t.Errorf("the Draw trigger resolved: neither top card is in hand")
	}
	if len(p.Reserves) != 2 {
		t.Errorf("source plus one Scratch Company in Reserves, got %d assets", len(p.Reserves))
	}
}

func TestFR_TRG_004_SingleTriggerResolvesWithoutQuestion(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B", "C")...)
	s.Script(0)
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(2))))
	p := s.G.Players[0]
	if !InHand(p, cards[0]) || !InHand(p, cards[1]) || InHand(p, cards[2]) {
		t.Errorf("a Draw 2 trigger draws exactly the top two cards")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a player with one trigger is not asked to order it: asked %d times (FR-TRG-003)", n)
	}
}

func TestFR_TRG_004_StepsOfOneEffectRunInPrintedOrder(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0)
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(ScratchN(1), DrawN(1))))
	p := s.G.Players[0]
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("an effect's steps run in order: Scratch takes the top card, then Draw takes the next")
	}
}

func TestFR_TRG_004_ScratchAmountPerformsScratchCompanyThatManyTimes(t *testing.T) {
	s := NewScene(t)
	s.OnTop(0, Vanilla("A", "B", "C")...)
	s.Script(0)
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(ScratchN(2))))
	if n := FaceDownCount(s.G.Players[0]); n != 2 {
		t.Errorf("Scratch 2 deploys two face-down Scratch Companies (FR-ZON-005): got %d", n)
	}
}

func TestFR_TRG_004_TriggerControllerIsTheDeployingPlayer(t *testing.T) {
	s := NewScene(t)
	s.EndTurn() // player 1 is now active
	mine := s.OnTop(1, Vanilla("A")...)
	theirs := s.OnTop(0, Vanilla("Z")...)
	s.Script(1)
	s.Script(0)
	s.DeployFromHand(1, TrigUnit("Source", DeployTrigger(DrawN(1))))
	if !InHand(s.G.Players[1], mine[0]) || InHand(s.G.Players[0], theirs[0]) {
		t.Errorf("a trigger's controller is its source's controller: only the deploying player draws")
	}
}

// --- FR-TRG-003: ordering the player's own simultaneous triggers ---

func TestFR_TRG_003_TwoTriggersAskOneOrderDecision(t *testing.T) {
	s := NewScene(t)
	s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	s.Script(1)
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("a player with two simultaneous triggers is asked exactly once: asked %d times", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideOrder || len(d.Options) != 2 || d.Min != 2 || d.Max != 2 || d.Player != 0 {
		t.Errorf("the decision orders both triggers (DecideOrder, 2 options, Min=Max=2) for the controller: %+v", d)
	}
	src := s.G.Players[0].Reserves[0]
	for i, o := range d.Options {
		if o.Ref != src.ID {
			t.Errorf("option %d names the source asset %d, got Ref %d", i, src.ID, o.Ref)
		}
		if o.Label == "" {
			t.Errorf("option %d has no label", i)
		}
	}
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("the other player has no triggers and is not asked: %d", n)
	}
}

func TestFR_TRG_003_FirstPickIsPlacedFirstAndResolvesLast(t *testing.T) {
	// Triggers: 0 = Draw, 1 = Scratch. Answer [0,1]: Draw is placed first and
	// Scratch on top of it, so Scratch resolves first and takes the top card.
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	p := s.G.Players[0]
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("answer [0 1]: trigger 1 (Scratch) resolves first and takes the top card, trigger 0 (Draw) takes the next")
	}
}

func TestFR_TRG_003_ReversedAnswerReversesResolution(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{1, 0}})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	p := s.G.Players[0]
	if !InHand(p, cards[0]) || !Scratched(p, cards[1]) {
		t.Errorf("answer [1 0]: trigger 0 (Draw) resolves first and takes the top card, trigger 1 (Scratch) takes the next")
	}
}

func TestFR_TRG_003_ThreeTriggersFollowThePlayersPermutation(t *testing.T) {
	// 0 = Draw 1, 1 = Scratch 1, 2 = Draw 2. Answer [2,0,1] places 2 first, so
	// resolution is 1, 0, 2: Scratch takes A, Draw takes B, Draw 2 takes C and D.
	// (The identity answer would resolve 2 first and draw A.)
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A", "B", "C", "D")...)
	s.Script(0, Answer{Picks: []int{2, 0, 1}})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1)), DeployTrigger(DrawN(2))))
	p := s.G.Players[0]
	if n := len(s.Asked(0)); n != 1 {
		t.Errorf("three triggers are ordered in one decision: asked %d times", n)
	}
	if !Scratched(p, cards[0]) {
		t.Errorf("answer [2 0 1]: the Scratch trigger resolves first and takes the top card")
	}
	for _, i := range []int{1, 2, 3} {
		if !InHand(p, cards[i]) {
			t.Errorf("card %d should have been drawn", i)
		}
	}
}

func TestFR_TRG_003_FallbackIsCollectionOrder(t *testing.T) {
	// Collection order is printed order (board directive #10): the identity answer.
	// 0 = Draw, 1 = Scratch: Scratch resolves first and takes the top card.
	cases := map[string]func(s *Scene){
		"timeout":        func(s *Scene) { s.Script(0, Answer{Timeout: true}) },
		"no chooser":     func(s *Scene) {},
		"invalid repeat": func(s *Scene) { s.Script(0, Answer{Picks: []int{1, 1}}) },
		"invalid range":  func(s *Scene) { s.Script(0, Answer{Picks: []int{0, 5}}) },
		"too few":        func(s *Scene) { s.Script(0, Answer{Picks: []int{1}}) },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			s := NewScene(t)
			cards := s.OnTop(0, Vanilla("A", "B")...)
			setup(s)
			s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
			p := s.G.Players[0]
			if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
				t.Errorf("%s: falls back to collection (printed) order, placing trigger 0 first so trigger 1 resolves first", name)
			}
		})
	}
}

func TestFR_TRG_003_InvalidOrderAnswerIsLoggedAsInvalid(t *testing.T) {
	s := NewScene(t)
	s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 0}})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	if n := len(InvalidLogs(s.G)); n != 1 {
		t.Errorf("an ordering answer that is not a permutation is logged as invalid-answer: %d events, want 1", n)
	}
}

// --- FR-TRG-004: buffering and the death sweep ---

func TestFR_TRG_004_EmptyDeckDrawLosesAtItsOwnSweepBeforeNextTrigger(t *testing.T) {
	// The deck holds one card. Collection order [Scratch, Draw 2] resolves Draw 2
	// first: its second draw is from an empty deck, and the match is lost at that
	// trigger's own sweep, so the Scratch trigger below it never resolves.
	s := NewScene(t)
	p := s.G.Players[0]
	p.Deck = nil
	cards := s.OnTop(0, Vanilla("A")...)
	s.Script(0, Answer{Timeout: true})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(ScratchN(1)), DeployTrigger(DrawN(2))))
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 1 {
		t.Errorf("drawing from an empty deck loses at that trigger's sweep (FR-WIN-001): outcome %+v", s.G.Outcome)
	}
	if !InHand(p, cards[0]) {
		t.Errorf("the last card was drawn before the empty draw")
	}
	if FaceDownCount(p) != 0 {
		t.Errorf("the match ended at the Draw trigger's sweep, so the later Scratch trigger never resolved")
	}
}

func TestFR_TRG_004_MatchEndedAtDeploySweepDiscardsBufferedTriggers(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A")...)
	s.G.Players[1].DrewFromEmpty = true // player 1 loses at the next death sweep
	s.Script(0)
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1))))
	if !s.G.Outcome.Over || s.G.Outcome.Winner != 0 {
		t.Fatalf("the deploy item's sweep ends the match with player 1 losing: %+v", s.G.Outcome)
	}
	if InHand(s.G.Players[0], cards[0]) {
		t.Errorf("triggers buffered during an item are placed only after its sweep; the match ended there, so they are discarded (FR-TRG-004)")
	}
}

// --- self hook: a face-down Scratch Company never triggers ---

func TestFR_TRG_003_FaceDownScratchCompanyNeverTriggers(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := TrigUnit("Printed Trigger", DeployTrigger(DrawN(1)), DeployTrigger(DrawN(1)))
	rest := Vanilla("B", "C")
	inst := s.OnTop(0, append([]*Card{top}, rest...)...)
	s.Script(0)
	handBefore := len(p.Hand)
	s.Do(Action{Kind: ActScratch, Player: 0, Asset: p.HQ.ID})
	if !Scratched(p, inst[0]) {
		t.Fatalf("the top card became a face-down Scratch Company")
	}
	if len(p.Hand) != handBefore || InHand(p, inst[1]) {
		t.Errorf("a face-down Scratch Company has no abilities, so its printed trigger does not fire")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no triggers means no ordering question: asked %d times", n)
	}
}

// --- DecideOrder against the FR-MOD-001 choice rules ---

func orderDecision(n int) Decision {
	return Decision{Player: 0, Kind: DecideOrder, Prompt: "order", Options: Opts(n), Min: n, Max: n}
}

func TestFR_TRG_003_OrderDecisionWithManyOptionsIsNeverFastPathed(t *testing.T) {
	for _, want := range [][]int{{1, 0}, {2, 0, 1}} {
		s := NewScene(t)
		s.Script(0, Answer{Picks: want})
		got := s.G.Choose(orderDecision(len(want)))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("n=%d: the player's permutation is used as given: got %v, want %v", len(want), got, want)
		}
		if c := len(s.Asked(0)); c != 1 {
			t.Errorf("n=%d: order matters, so Min==Max==len(Options) does not take the take-everything fast path: asked %d times", len(want), c)
		}
	}
}

func TestFR_TRG_003_OrderDecisionFallbackIsCollectionOrder(t *testing.T) {
	cases := map[string]func(s *Scene){
		"timeout":    func(s *Scene) { s.Script(0, Answer{Timeout: true}) },
		"no chooser": func(s *Scene) {},
		"repeat":     func(s *Scene) { s.Script(0, Answer{Picks: []int{2, 2, 0}}) },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			s := NewScene(t)
			setup(s)
			got := s.G.Choose(orderDecision(3))
			if !reflect.DeepEqual(got, []int{0, 1, 2}) {
				t.Errorf("%s: an order decision falls back to collection order: got %v, want [0 1 2]", name, got)
			}
		})
	}
}

func TestRandomChooser_OrderDecisionIsAValidPermutation(t *testing.T) {
	s := NewScene(t)
	ch := RandomChooser(11)
	for n := 2; n <= 6; n++ {
		d := orderDecision(n)
		for i := 0; i < 20; i++ {
			a := ch(s.G, d)
			if a.Timeout || !ValidPicks(d, a.Picks) || len(a.Picks) != n {
				t.Fatalf("n=%d: random order answer %v is not a permutation of the options", n, a.Picks)
			}
		}
	}
}

func TestRandomChooser_OrderDecisionIsNotAlwaysTheIdentity(t *testing.T) {
	s := NewScene(t)
	ch := RandomChooser(5)
	d := orderDecision(5)
	identity := []int{0, 1, 2, 3, 4}
	for i := 0; i < 50; i++ {
		if !reflect.DeepEqual(ch(s.G, d).Picks, identity) {
			return
		}
	}
	t.Errorf("a random chooser must give random permutations for an order decision, but 50 draws were all the identity")
}

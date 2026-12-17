package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Tests for T-0361: Hourglass Diviner (Concordia unit, R2 T0, 1/3, Reserves):
// "When this unit deploys, look at the top 2 cards of your deck. Put one into
// your hand and the other on the bottom of your deck." The real card is loaded
// from data/cards; the deck is synthetic cards that do nothing. Player 0 deploys
// it and is the active player.

// hdDeploy sets player 0's deck to exactly cards (first on top), scripts player
// 0's answers and deploys the Diviner to Reserves with R2 T0.
func hdDeploy(t *testing.T, cards []*Card, answers ...Answer) (*Scene, *Card, []*Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, cards...)
	s.Script(0, answers...)
	c := s.Card("Hourglass Diviner")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	return s, c, insts
}

func hdWantDiviner(t *testing.T, s *Scene, c *Card) {
	t.Helper()
	if a := AssetOf(s.G, c); a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Errorf("the Diviner is on the battlefield in player 0's Reserves (FR-TRN-003)")
	}
}

func TestCard_HourglassDiviner_DeploysToReservesAsOneThree(t *testing.T) {
	// Covers: FR-TRN-003
	s, c, _ := hdDeploy(t, []*Card{BlankManeuver("A"), BlankManeuver("B")}, Answer{Timeout: true})
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Diviner is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 1 || p.Health != 3 {
		t.Errorf("the Diviner is a 1/3: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 || s.G.Players[0].Tac != 0 {
		t.Errorf("the pool is empty after paying R2 T0: Req %d Tac %d", s.G.Players[0].Req, s.G.Players[0].Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Hourglass Diviner")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 2, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Diviner to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Hourglass Diviner")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 1, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 1 Requisition the Diviner (cost 2) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_HourglassDiviner_PutsTheChosenCardIntoHand(t *testing.T) {
	// Covers: FR-MOD-001
	hand := Part{Label: "Into your hand", Min: 1, Max: 1}
	bottom := Part{Label: "Bottom of your deck", Min: 1, Max: 1}
	wantLabels := []string{
		"Card 1, A: into your hand", "Card 1, A: bottom of your deck",
		"Card 2, B: into your hand", "Card 2, B: bottom of your deck",
	}
	wantPart := []int{0, 1, 0, 1}
	deck := func() []*Card { return []*Card{BlankManeuver("A"), BlankManeuver("B"), BlankManeuver("C")} }
	check := func(t *testing.T, picks []int, inHandIdx, notInHandIdx int, wantDeck []int) {
		s := NewScene(t)
		s.G.Players[0].Deck = nil
		insts := s.OnTop(0, deck()...)
		s.Script(0, Answer{Picks: picks})
		oppDeck := slices.Clone(s.G.Players[1].Deck)
		c := s.Card("Hourglass Diviner")
		DeployPaid(s, 0, c, ZoneReserves, 2, 0)
		d := WantLookParts(t, s, []Part{hand, bottom})
		if d.Player != 0 || d.Min != 2 || d.Max != 2 {
			t.Errorf("one pick per looked card, Min = Max = 2, asked of player 0: %+v (FR-MOD-001 4)", d)
		}
		if len(d.Options) != len(wantLabels) {
			t.Fatalf("exactly %d options (cards 1 and 2 only; C is not offered), got %+v", len(wantLabels), d.Options)
		}
		for i, o := range d.Options {
			if o.Label != wantLabels[i] || o.Part != wantPart[i] {
				t.Errorf("option %d = {%q part %d}, want {%q part %d}", i, o.Label, o.Part, wantLabels[i], wantPart[i])
			}
		}
		if !InHand(s.G.Players[0], insts[inHandIdx]) {
			t.Errorf("the card put into hand is in player 0's hand (FR-MOD-001 4)")
		}
		if InHand(s.G.Players[0], insts[notInHandIdx]) {
			t.Errorf("the other card is not in hand (it goes on the bottom)")
		}
		WantDeckOrder(t, s, insts, "C stays on top and the other looked card is on the bottom", wantDeck...)
		hdWantDiviner(t, s, c)
		if !slices.Equal(s.G.Players[1].Deck, oppDeck) {
			t.Errorf("player 1's deck is unchanged (the look is its controller's)")
		}
	}
	t.Run("BIntoHand", func(t *testing.T) { check(t, []int{1, 2}, 1, 0, []int{2, 0}) })
	t.Run("AIntoHand", func(t *testing.T) { check(t, []int{0, 3}, 0, 1, []int{2, 1}) })
}

func TestCard_HourglassDiviner_TimeoutPutsTheTopCardIntoHand(t *testing.T) {
	// Covers: SVY-R41, SVY-R42
	s, c, insts := hdDeploy(t, []*Card{BlankManeuver("A"), BlankManeuver("B"), BlankManeuver("C")}, Answer{Timeout: true})
	if n := len(AskedKind(s, 0, DecideLook)); n != 1 {
		t.Fatalf("player 0 is asked one DecideLook, got %d", n)
	}
	if !InHand(s.G.Players[0], insts[0]) {
		t.Errorf("a timeout takes the first eligible card for the required pick: A is in hand (SVY-R41)")
	}
	if InHand(s.G.Players[0], insts[1]) {
		t.Errorf("B is not in hand")
	}
	WantDeckOrder(t, s, insts, "C on top, then B on the bottom (the rest in the order seen, SVY-R42)", 2, 1)
	hdWantDiviner(t, s, c)
}

func TestCard_HourglassDiviner_OneCardLeftGoesIntoHand(t *testing.T) {
	// Covers: SVY-R60, FR-MOD-001
	hand := Part{Label: "Into your hand", Min: 1, Max: 1}
	bottom := Part{Label: "Bottom of your deck", Min: 0, Max: 0}
	check := func(t *testing.T, ans Answer) (*Scene, []*Instance) {
		s, c, insts := hdDeploy(t, []*Card{BlankManeuver("A")}, ans)
		d := WantLookParts(t, s, []Part{hand, bottom})
		if len(d.Options) != 1 || d.Options[0].Label != "Card 1, A: into your hand" {
			t.Errorf("exactly one option, Card 1, A: into your hand: %+v (SVY-R60)", d.Options)
		}
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("with one card left it goes into hand, the first destination (SVY-R60)")
		}
		WantDeckOrder(t, s, insts, "the deck is empty")
		hdWantDiviner(t, s, c)
		return s, insts
	}
	t.Run("Answered", func(t *testing.T) {
		s, _ := check(t, Answer{Picks: []int{0}})
		if rec := LookRecord(s); rec == nil || rec.How != "answer" {
			t.Errorf("a deck inspection takes no fast path even with one option: want How answer, got %v (FR-MOD-001 1)", rec)
		}
	})
	t.Run("TimedOut", func(t *testing.T) {
		check(t, Answer{Timeout: true})
	})
}

func TestCard_HourglassDiviner_EmptyDeckAsksNothing(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	c := s.Card("Hourglass Diviner")
	before := len(s.G.Players[0].Hand) // the Diviner is not in hand yet: DeployPaid gives it, and the deploy takes it out again
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	hdWantDiviner(t, s, c)
	if n := len(AskedKind(s, 0, DecideLook)); n != 0 {
		t.Errorf("with no cards in the deck no look is asked: %d (FR-MOD-001 4)", n)
	}
	if got := len(s.G.Players[0].Hand); got != before {
		t.Errorf("nothing is added to the hand (only the Diviner passed through it): %d cards, want %d", got, before)
	}
	if len(s.G.Players[0].Deck) != 0 {
		t.Errorf("the deck is still empty: %d cards", len(s.G.Players[0].Deck))
	}
}

package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0351: Redlined Brawler (unit, Specialist, R6 T0, 7/6, Reserves):
// "When this unit deploys, you may discard 2 cards. If you do, move this unit
// to the Main Theater." The real card is loaded from data/cards. Player 0
// deploys it from hand to Reserves with R6 T0 and is the active player. A hand
// set with HandOf is set before the Brawler is given, so it never counts the
// Brawler, which has left the hand when its trigger is placed.

// rbStays fails unless the Brawler is still in player 0's Reserves and no move
// is logged.
func rbStays(t *testing.T, s *Scene, c *Card, why string) {
	t.Helper()
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, a) || slices.Contains(s.G.Theater, a) {
		t.Errorf("the Brawler stays in player 0's Reserves: %s (SVY-R14)", why)
	}
	if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
		t.Errorf("no move is logged: %s, got %d (SVY-R14)", why, n)
	}
}

// rbHandKept fails unless every card is still in player 0's hand and the
// discard pile is empty.
func rbHandKept(t *testing.T, s *Scene, insts []*Instance, why string) {
	t.Helper()
	p := s.G.Players[0]
	for i, in := range insts {
		if !InHand(p, in) {
			t.Errorf("card %d stays in hand: %s (SVY-R63)", i, why)
		}
	}
	if len(p.Discard) != 0 {
		t.Errorf("player 0's discard pile is empty: %s, got %v (SVY-R63)", why, DiscardNames(p))
	}
}

// rbSourced accepts a place event whose source is the Brawler on the battlefield.
func rbSourced(s *Scene, c *Card) func(Event) bool {
	return func(e Event) bool {
		a := AssetOf(s.G, c)
		return a != nil && e.Source == a.ID
	}
}

func TestCard_RedlinedBrawler_DeploysToReservesAsSevenSix(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.HandOf(0, 0)
	s.Script(0)
	c := s.Card("Redlined Brawler")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 || !slices.Contains(s.G.Players[0].Reserves, a) {
		t.Fatalf("the Brawler is in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 7 || p.Health != 6 || p.Type != TypeUnit {
		t.Errorf("the Brawler is a 7/6 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 || s.G.Players[0].Tac != 0 {
		t.Errorf("the pool is empty after paying R6 T0: R%d T%d (FR-TRN-003)", s.G.Players[0].Req, s.G.Players[0].Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Redlined Brawler")
	inst2 := GivePaid(s2, 0, c2, 6, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Brawler to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_RedlinedBrawler_DiscardsTwoAndMovesToTheMainTheater(t *testing.T) {
	// Covers: SVY-R14, SVY-R63, SVY-R9, FR-MOD-001, FR-ZON-002, FR-ZON-004
	s := NewScene(t)
	allyRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	allyMain := s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	insts := s.HandOf(0, 2)
	s.Script(0, Yes)
	c := s.Card("Redlined Brawler")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideOptional {
		t.Fatalf("exactly one 'you may' is asked and no hand decision from a hand of exactly 2 (FR-MOD-001 sec. 1): got %v", KindsOf(asks))
	}
	p := s.G.Players[0]
	for i, in := range insts {
		if !InDiscardPile(p, in) || InHand(p, in) {
			t.Errorf("card %d is discarded (SVY-R63)", i)
		}
	}
	if len(p.Hand) != 0 {
		t.Errorf("the hand is empty: %d cards (SVY-R63)", len(p.Hand))
	}
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater || !slices.Contains(s.G.Theater, a) || slices.Contains(p.Reserves, a) {
		t.Fatalf("the Brawler is in the Main Theater and not in Reserves (SVY-R14, FR-ZON-002)")
	}
	if a.Exhausted {
		t.Errorf("a moved unit keeps its state: the Brawler is still Readied (FR-ZON-004)")
	}
	moves := EventsOfKind(s.G.Log, EventMove)
	discards := EventsOfKind(s.G.Log, EventDiscard)
	if len(moves) != 1 || len(discards) != 2 {
		t.Fatalf("two discard events and one move event: got %d and %d (SVY-R14)", len(discards), len(moves))
	}
	if moves[0].Target != a.ID && moves[0].Source != a.ID {
		t.Errorf("the move event names the Brawler: %+v", moves[0])
	}
	for _, d := range discards {
		if d.Seq >= moves[0].Seq {
			t.Errorf("both discards happen before the move: discard seq %d, move seq %d (SVY-R14)", d.Seq, moves[0].Seq)
		}
	}
	if allyRes.Zone != ZoneReserves || !slices.Contains(p.Reserves, allyRes) || allyRes.Exhausted {
		t.Errorf("another allied unit in Reserves stays there, Readied: 'move this unit' moves only its source (SVY-R14)")
	}
	if allyMain.Zone != ZoneMainTheater || !slices.Contains(s.G.Theater, allyMain) || allyMain.Exhausted {
		t.Errorf("another allied unit in the Main Theater stays there, Readied: 'move this unit' moves only its source (SVY-R14)")
	}
}

func TestCard_RedlinedBrawler_ChoosesWhichTwoToDiscard(t *testing.T) {
	// Covers: SVY-R63, FR-MOD-001
	s := NewScene(t)
	insts := s.HandOf(0, 3)
	s.Script(0, Yes, Answer{Picks: []int{0, 2}})
	c := s.Card("Redlined Brawler")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	asks := s.Asked(0)
	if len(asks) != 2 || asks[0].Kind != DecideOptional || asks[1].Kind != DecideHand {
		t.Fatalf("a 'you may' and then a hand decision are asked: got %v (SVY-R63, FR-MOD-001 sec. 1)", KindsOf(asks))
	}
	if asks[1].Min != 2 || asks[1].Max != 2 {
		t.Errorf("the hand decision picks exactly 2: Min/Max = %d/%d", asks[1].Min, asks[1].Max)
	}
	p := s.G.Players[0]
	if !InDiscardPile(p, insts[0]) || !InDiscardPile(p, insts[2]) {
		t.Errorf("the first and third cards are discarded (SVY-R63)")
	}
	if !InHand(p, insts[1]) || InDiscardPile(p, insts[1]) {
		t.Errorf("the second card stays in hand (SVY-R63)")
	}
	if a := AssetOf(s.G, c); a == nil || a.Zone != ZoneMainTheater {
		t.Errorf("the Brawler is in the Main Theater (SVY-R14)")
	}
}

func TestCard_RedlinedBrawler_NotAskedWithFewerThanTwoCards(t *testing.T) {
	// Covers: SVY-R63, SVY-R48, FR-MOD-001
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"one card in hand", 1},
		{"an empty hand", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			insts := s.HandOf(0, tc.n)
			s.Script(0)
			c := s.Card("Redlined Brawler")
			DeployPaid(s, 0, c, ZoneReserves, 6, 0)
			if n := len(s.Asked(0)); n != 0 {
				t.Errorf("a discard 2 X with %d cards could do nothing, so player 0 is asked nothing: asked %d (SVY-R63, FR-MOD-001 sec. 7)", tc.n, n)
			}
			if a := AssetOf(s.G, c); a != nil {
				if got := PlacedOrder(s, a); len(got) != 0 {
					t.Errorf("the trigger could do nothing, so it is not placed: placed from %v (SVY-R48)", got)
				}
			}
			rbHandKept(t, s, insts, "too few cards to discard")
			if len(s.G.Players[0].Hand) != tc.n {
				t.Errorf("the hand is unchanged: %d cards, want %d", len(s.G.Players[0].Hand), tc.n)
			}
			rbStays(t, s, c, "X could not be done")
		})
	}
}

func TestCard_RedlinedBrawler_DecliningKeepsItInReserves(t *testing.T) {
	// Covers: SVY-R9, FR-MOD-001
	for _, tc := range []struct {
		name string
		ans  Answer
	}{
		{"declined", No},
		{"the 'you may' times out", Answer{Timeout: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			insts := s.HandOf(0, 2)
			s.Script(0, tc.ans)
			c := s.Card("Redlined Brawler")
			DeployPaid(s, 0, c, ZoneReserves, 6, 0)
			rbHandKept(t, s, insts, "the optional trigger was not accepted")
			rbStays(t, s, c, "X was not carried out")
		})
	}
}

func TestCard_RedlinedBrawler_HandChoiceTimeoutDiscardsNothing(t *testing.T) {
	// Covers: SVY-R14, SVY-R63, FR-MOD-001
	s := NewScene(t)
	insts := s.HandOf(0, 3)
	s.Script(0, Yes, Answer{Timeout: true})
	c := s.Card("Redlined Brawler")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	rbHandKept(t, s, insts, "the hand choice timed out")
	rbStays(t, s, c, "X was not carried out")
}

func TestCard_RedlinedBrawler_TooFewCardsOnResolutionDiscardsNothing(t *testing.T) {
	// Covers: SVY-R63
	s := NewScene(t)
	insts := s.HandOf(0, 2)
	s.Script(0, Yes)
	c := s.Card("Redlined Brawler")
	s.AtPlace(rbSourced(s, c), func() {
		p := s.G.Players[0]
		if len(p.Hand) == 2 {
			taken := p.Hand[0]
			p.Hand = p.Hand[1:]
			p.Discard = append(p.Discard, taken)
		}
	})
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	p := s.G.Players[0]
	if !InDiscardPile(p, insts[0]) || len(p.Discard) != 1 {
		t.Errorf("only the card the setup moved is in the discard pile: got %v (SVY-R63)", DiscardNames(p))
	}
	if !InHand(p, insts[1]) {
		t.Errorf("the remaining card stays in hand: the discard 2 found one card and discards nothing (SVY-R63)")
	}
	rbStays(t, s, c, "X was not carried out")
}

func TestCard_RedlinedBrawler_GoneBrawlerStillDiscards(t *testing.T) {
	// Covers: SVY-R14, SVY-R49, FR-ZON-004, FR-TRG-005
	s := NewScene(t)
	insts := s.HandOf(0, 2)
	s.Script(0, Yes)
	c := s.Card("Redlined Brawler")
	killed := false
	s.AtPlace(rbSourced(s, c), func() {
		killed = true
		StormKill(s, AssetOf(s.G, c))
	})
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	if !killed {
		t.Fatalf("setup: the Brawler's trigger was placed and the Brawler removed before resolution")
	}
	p := s.G.Players[0]
	for i, in := range insts {
		if !InDiscardPile(p, in) {
			t.Errorf("card %d is still discarded: X does not need its source (SVY-R14, FR-TRG-005)", i)
		}
	}
	if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
		t.Errorf("nothing moves: Y does nothing for a gone source, got %d move events (SVY-R49, FR-ZON-004)", n)
	}
	if AssetOf(s.G, c) != nil {
		t.Errorf("the Brawler is not on the battlefield (FR-ZON-004)")
	}
}

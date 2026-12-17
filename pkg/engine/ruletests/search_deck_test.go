package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0167 (FR-DEK-001, FR-DEK-002, FR-MOD-001; SVY-R14, SVY-R36,
// SVY-R37, SVY-R38): OpSearchDeck asks its controller to choose a card from
// their deck, shuffles the rest and puts the card into their hand. Cards are
// synthetic: an activated ability whose cost is exhausting its source.

func searchRecords(g *Game) []*DecisionRecord {
	var out []*DecisionRecord
	for _, e := range EventsOfKind(g.Log, EventDecision) {
		if e.Decision != nil && e.Decision.Kind == DecideSearch.String() {
			out = append(out, e.Decision)
		}
	}
	return out
}

func TestFR_DEK_001_SearchPutsTheChosenCardIntoHand(t *testing.T) {
	s := NewScene(t)
	insts := s.NamedDeck(0, 3)
	oppDeck, oppHand := InstIDs(s.G.Players[1].Deck...), InstIDs(s.G.Players[1].Hand...)
	a := s.Searcher(0, SearchStep())
	s.Script(0, Answer{Picks: []int{1}})
	s.Do(Activate(a, 0))
	p := s.G.Players[0]
	if !InHand(p, insts[1]) {
		t.Errorf("the chosen (second) card goes into the searcher's hand (FR-DEK-001)")
	}
	if got := InstIDs(p.Deck...); len(got) != 2 || !reflect.DeepEqual(SortedCopy(got), SortedCopy([]int{insts[0].ID, insts[2].ID})) {
		t.Errorf("deck = %v, want only the two cards not chosen (FR-DEK-001)", got)
	}
	if !reflect.DeepEqual(InstIDs(s.G.Players[1].Deck...), oppDeck) || !reflect.DeepEqual(InstIDs(s.G.Players[1].Hand...), oppHand) {
		t.Errorf("the opponent's deck and hand are unchanged by a search (FR-DEK-001)")
	}
	s.WantSettled("a deck search")
}

func TestFR_DEK_001_SearchListsTheWholeDeckTopFirst(t *testing.T) {
	s := NewScene(t)
	insts := s.NamedDeck(0, 4)
	a := s.Searcher(0, SearchStep())
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(Activate(a, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("a search asks its controller once, asked %d times (FR-DEK-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideSearch || d.Min != 1 || d.Max != 1 {
		t.Errorf("decision = kind %v min %d max %d, want Search, 1, 1 (SVY-R38)", d.Kind, d.Min, d.Max)
	}
	if len(d.Options) != len(insts) {
		t.Fatalf("options = %d, want every card in the deck (%d) (SVY-R38)", len(d.Options), len(insts))
	}
	for i, o := range d.Options {
		if o.Ref != insts[i].ID || o.Label != insts[i].Card.Name {
			t.Errorf("option %d = %q ref %d, want %q ref %d: the deck in order, top first (SVY-R38)",
				i, o.Label, o.Ref, insts[i].Card.Name, insts[i].ID)
		}
	}
}

func TestFR_DEK_001_UnrestrictedSearchMustChoose(t *testing.T) {
	s := NewScene(t)
	insts := s.NamedDeck(0, 3)
	a := s.Searcher(0, SearchStep())
	s.Script(0, Answer{})
	s.Do(Activate(a, 0))
	if !InHand(s.G.Players[0], insts[0]) {
		t.Errorf("an answer with no picks is invalid, so the top card goes to hand (SVY-R37, FR-MOD-001 sec. 6)")
	}
	if len(EventsOfKind(s.G.Log, EventInvalidAnswer)) != 1 {
		t.Errorf("an invalid-answer event is logged (SVY-R37, FR-MOD-001 sec. 6)")
	}
}

func TestFR_MOD_001_SearchAsksEvenWithOneCard(t *testing.T) {
	s := NewScene(t)
	insts := s.NamedDeck(0, 1)
	a := s.Searcher(0, SearchStep())
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(Activate(a, 0))
	if n := len(s.Asked(0)); n != 1 {
		t.Errorf("a deck inspection has no fast path: asked %d times with one card in the deck, want 1 (FR-MOD-001 sec. 1)", n)
	}
	if !InHand(s.G.Players[0], insts[0]) {
		t.Errorf("the only card goes to hand (FR-DEK-001)")
	}
}

func TestFR_DEK_001_EmptyDeckStillShuffles(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	a := s.Searcher(0, SearchStep())
	s.Script(0)
	hand := InstIDs(s.G.Players[0].Hand...)
	s.Do(Activate(a, 0))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("an empty deck asks nothing, asked %d times (SVY-R37)", n)
	}
	if recs := EventsOfKind(s.G.Log, EventDecision); len(recs) != 0 {
		t.Errorf("an empty deck logs no decision event, got %d (SVY-R37)", len(recs))
	}
	if !reflect.DeepEqual(InstIDs(s.G.Players[0].Hand...), hand) {
		t.Errorf("the hand is unchanged by a search of an empty deck (SVY-R37)")
	}
	sh := EventsOfKind(s.G.Log, EventShuffle)
	if len(sh) != 1 || sh[0].Player != 0 {
		t.Errorf("shuffle events = %v, want exactly one naming player 0: the deck is shuffled even when empty (FR-DEK-001, SVY-R37)", sh)
	}
	if s.G.Players[0].DrewFromEmpty || s.G.Outcome.Over {
		t.Errorf("a search is not a draw: an empty deck loses nothing (FR-WIN-001)")
	}
	s.WantSettled("a search of an empty deck")
}

func TestFR_MOD_001_SearchTimeoutTakesTopCard(t *testing.T) {
	for _, tc := range []struct {
		name    string
		chooser bool
	}{{"timeout", true}, {"no chooser", false}} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			insts := s.NamedDeck(0, 3)
			s.Put(0, ZoneMainTheater, Structure("Bystander", 0, 3, ability.Keywords{}))
			s.InDiscard(0, Unit("Discarded", 1, 1, ability.Keywords{}))
			a := s.Searcher(0, SearchStep())
			if tc.chooser {
				s.Script(0, Answer{Timeout: true})
			} else {
				s.Fx.SetChooser(0, nil)
			}
			s.Do(Activate(a, 0))
			if !InHand(s.G.Players[0], insts[0]) {
				t.Errorf("on a timeout the card that was on top goes to hand (SVY-R38)")
			}
			recs := searchRecords(s.G)
			if len(recs) != 1 || recs[0].How != "timeout" {
				t.Errorf("search decision records = %+v, want one with How %q (SVY-R38)", recs, "timeout")
			}
		})
	}
}

func TestFR_DEK_001_SearchShufflesTheRest(t *testing.T) {
	s := NewScene(t)
	insts := s.NamedDeck(0, 20)
	before := InstIDs(insts...)
	a := s.Searcher(0, SearchStep())
	s.Script(0, Answer{Picks: []int{5}})
	s.Do(Activate(a, 0))
	p := s.G.Players[0]
	rest := append(append([]int{}, before[:5]...), before[6:]...)
	got := InstIDs(p.Deck...)
	if !reflect.DeepEqual(SortedCopy(got), SortedCopy(rest)) {
		t.Fatalf("deck = %v, want the other 19 cards (FR-DEK-002)", got)
	}
	if reflect.DeepEqual(got, rest) {
		t.Errorf("the remaining 19 cards keep their old order, want them shuffled (FR-DEK-001, FR-DEK-002)")
	}
	dec, sh := -1, []int{}
	for i, e := range s.G.Log {
		switch e.Kind {
		case EventDecision:
			dec = i
		case EventShuffle:
			sh = append(sh, i)
			if e.Card != "" || e.Inst != 0 {
				t.Errorf("a shuffle event names no card: card %q inst %d (FR-DEK-001)", e.Card, e.Inst)
			}
		}
	}
	if dec < 0 || len(sh) != 1 || sh[0] < dec {
		t.Errorf("want exactly one shuffle event after the decision event, got decision at %d, shuffles at %v (FR-DEK-001)", dec, sh)
	}
}

func TestFR_DEK_001_SearchCountsTheCardItFound(t *testing.T) {
	follow := DamageOpposingHQ(1)
	follow.IfDone = true
	for _, tc := range []struct {
		name   string
		cards  int
		wantHQ int
	}{{"found a card", 2, 1}, {"empty deck", 0, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			s.NamedDeck(0, tc.cards)
			a := s.Searcher(0, SearchStep(), follow)
			s.Script(0, Answer{Picks: []int{0}})
			s.Do(Activate(a, 0))
			if got := s.G.Players[1].HQ.Damage; got != tc.wantHQ {
				t.Errorf("IfDone step after a search with %d cards in the deck: HQ damage %d, want %d: a search counts as done only if it found a card (SVY-R14)",
					tc.cards, got, tc.wantHQ)
			}
		})
	}
}

func TestFR_ACT_001_SearchAbilityActivatesWithAnEmptyDeck(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	a := s.Searcher(0, SearchStep())
	s.Script(0)
	if !OffersActivate(s.G, a, 0) {
		t.Fatalf("an ability with no target slot needs only its costs, so it is offered with an empty deck (SVY-R36)")
	}
	s.Do(Activate(a, 0))
	if !a.Exhausted {
		t.Errorf("the cost is paid (SVY-R36)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked of an empty deck, asked %d (SVY-R36)", n)
	}
	if len(EventsOfKind(s.G.Log, EventShuffle)) != 1 {
		t.Errorf("the shuffle event appears (SVY-R36, FR-DEK-001)")
	}
}

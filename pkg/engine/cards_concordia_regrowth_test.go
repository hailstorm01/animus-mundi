package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// Card tests for Leyline Regrowth (T-0301), written from the CSV text:
// Concordia Maneuver, R0 T2, "Return up to one chosen unit card from your
// discard pile to your hand. Draw a card." Player 0 enacts; player 1 is the
// opponent.

// lrChoosePile installs a chooser for seat 0 that picks the option whose Ref is
// the given pile instance, and records the decisions asked.
func lrChoosePile(s *Scene, target *Instance) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if o.Ref == target.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("pile card %d is not offered in %q: %v", target.ID, d.Prompt, d.Options)
		return Answer{Timeout: true}
	})
}

func TestCard_LeylineRegrowth_ReturnsChosenUnitCardThenDraws(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001
	s := NewScene(t)
	piles := s.InDiscard(0, RrUnit("PileA", 1), RrUnit("PileB", 2))
	chosen, other := piles[1], piles[0]
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
	inst := EnactFor(s, "Leyline Regrowth")
	lrChoosePile(s, chosen)
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if InDiscardPile(p, chosen) || !InHand(p, chosen) {
		t.Errorf("the chosen unit card leaves the discard pile for the hand (FR-MNV-001, FR-TGT-001)")
	}
	if !InDiscardPile(p, other) || InHand(p, other) {
		t.Errorf("the unchosen unit card stays in the discard pile (FR-TGT-001)")
	}
	if !InHand(p, top) {
		t.Errorf("the top card of the deck is drawn (FR-MNV-001)")
	}
	if n := len(p.Hand); n < 2 || p.Hand[n-2] != chosen || p.Hand[n-1] != top {
		t.Errorf("the card is returned before the draw: hand %v, want the returned card then the drawn card last (FR-MNV-001)", p.Hand)
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_LeylineRegrowth_ChoosingNoneStillDraws(t *testing.T) {
	// Covers: FR-TGT-002, FR-MOD-001, SVY-R16
	cases := []struct {
		name string
		ans  Answer
	}{
		{"empty answer", Answer{Picks: []int{}}},
		{"timed out", Answer{Timeout: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewScene(t)
			pile := s.InDiscard(0, RrUnit("Pile", 1))[0]
			top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
			s.Script(0, c.ans)
			s.Do(EnactAction(EnactFor(s, "Leyline Regrowth")))
			p := s.G.Players[0]
			if !InDiscardPile(p, pile) || InHand(p, pile) {
				t.Errorf("choosing no card returns nothing (FR-TGT-002, SVY-R16)")
			}
			if !InHand(p, top) {
				t.Errorf("the card is still drawn when none is chosen (FR-MNV-001)")
			}
		})
	}
}

func TestCard_LeylineRegrowth_OnlyOwnUnitCardsOffered(t *testing.T) {
	// Covers: FR-TGT-001, FR-TGT-002
	s := NewScene(t)
	units := s.InDiscard(0, RrUnit("U1", 1), RrUnit("U2", 2))
	s.InDiscard(0, Structure("Wall", 0, 3, ability.Keywords{}), Maneuver("Spell", 0, 0, Steps()))
	s.InDiscard(1, RrUnit("Theirs", 1))
	s.Put(0, ZoneMainTheater, Unit("MyUnit", 1, 3, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("FoeUnit", 1, 3, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{}})
	s.Do(EnactAction(EnactFor(s, "Leyline Regrowth")))
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideTarget {
		t.Fatalf("one target question is asked, got %d decisions (FR-TGT-001)", len(asks))
	}
	got := SortedCopy(Refs(asks[0]))
	want := SortedCopy([]int{units[0].ID, units[1].ID})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options are exactly the two unit cards in player 0's pile: got %v, want %v (FR-TGT-001)", got, want)
	}
	if asks[0].Min != 0 || asks[0].Max != 1 {
		t.Errorf("the question takes at most one pick and may take none: min %d max %d (FR-TGT-002)", asks[0].Min, asks[0].Max)
	}
}

func TestCard_LeylineRegrowth_EnactableWithNoUnitCard(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-002
	check := func(t *testing.T, s *Scene) {
		t.Helper()
		top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
		inst := EnactFor(s, "Leyline Regrowth")
		if !OffersEnact(s.G, inst) {
			t.Fatalf("an \"up to\" slot never stops an Enact, even with no unit card to choose (SVY-R29)")
		}
		s.Script(0)
		s.Do(EnactAction(inst))
		if n := len(s.Asked(0)); n != 0 {
			t.Errorf("no legal target, so no decision is asked: asked %d times (FR-TGT-002)", n)
		}
		if !InHand(s.G.Players[0], top) {
			t.Errorf("the card is still drawn (FR-MNV-001)")
		}
	}
	t.Run("empty pile", func(t *testing.T) {
		check(t, NewScene(t))
	})
	t.Run("no own unit card", func(t *testing.T) {
		s := NewScene(t)
		s.InDiscard(0, Structure("Wall", 0, 3, ability.Keywords{}), Maneuver("Spell", 0, 0, Steps()))
		s.InDiscard(1, RrUnit("Theirs", 1))
		check(t, s)
	})
}

func TestCard_LeylineRegrowth_TargetLeftThePileStillDraws(t *testing.T) {
	// Covers: FR-TGT-003, FR-MNV-001
	s := NewScene(t)
	chosen := s.InDiscard(0, RrUnit("Leaves", 2))[0]
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
	inst := EnactFor(s, "Leyline Regrowth")
	lrChoosePile(s, chosen)
	moved := false
	s.AtPlace(nil, func() {
		moved = true
		if s.Fx.TakeCard(chosen) {
			s.Fx.PutCard(chosen, ZoneDeck, true)
		}
	})
	s.Do(EnactAction(inst))
	if !moved {
		t.Fatalf("the Maneuver was placed on the stack")
	}
	p := s.G.Players[0]
	if InHand(p, chosen) {
		t.Errorf("a card that left the pile is not returned (FR-TGT-003)")
	}
	if !InHand(p, top) {
		t.Errorf("the card is still drawn when the target is gone (FR-TGT-003)")
	}
	if !InDiscardPile(p, inst) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_LeylineRegrowth_EmptyDeckReturnsThenLoses(t *testing.T) {
	// Covers: FR-WIN-001
	s := NewScene(t)
	chosen := s.InDiscard(0, RrUnit("Pile", 1))[0]
	s.G.Players[0].Deck = nil
	inst := EnactFor(s, "Leyline Regrowth")
	lrChoosePile(s, chosen)
	s.Do(EnactAction(inst))
	if !InHand(s.G.Players[0], chosen) {
		t.Errorf("the chosen card is returned before the draw (FR-MNV-001)")
	}
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 1 {
		t.Errorf("drawing from an empty deck loses the match for player 0: %+v (FR-WIN-001)", o)
	}
}

func TestCard_LeylineRegrowth_PaysTwoTactics(t *testing.T) {
	// Covers: FR-MNV-001
	t.Run("pays R0 T2", func(t *testing.T) {
		s := NewScene(t)
		s.Script(0)
		s.Do(EnactAction(EnactFor(s, "Leyline Regrowth")))
		if p := s.G.Players[0]; p.Tac != 3 || p.Req != 3 {
			t.Errorf("enacting costs 2 Tactics and no Requisition: pool R%d T%d, want R3 T3 (FR-MNV-001)", p.Req, p.Tac)
		}
	})
	t.Run("not offered with one Tactics", func(t *testing.T) {
		s := NewScene(t)
		inst := s.Give(0, s.Card("Leyline Regrowth"))
		s.SetPool(0, 5, 1)
		if OffersEnact(s.G, inst) {
			t.Errorf("Enact is not offered with R5 T1: it costs 2 Tactics (FR-MNV-001)")
		}
	})
}

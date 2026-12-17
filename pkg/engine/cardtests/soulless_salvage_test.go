package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// Card tests for Inspired Salvage (T-0319), written from the CSV text:
// Soulless Maneuver, R2 T2, "Return up to 2 chosen Mechanized cards from your
// discard pile to your hand." Player 0 enacts; player 1 is the opponent.

// isChoose installs a chooser for seat 0 that picks, in order, the options whose
// Ref is one of the given pile instances, and records the decisions asked.
func isChoose(s *Scene, targets ...*Instance) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		picks := []int{}
		for _, target := range targets {
			found := false
			for i, o := range d.Options {
				if o.Ref == target.ID {
					picks = append(picks, i)
					found = true
					break
				}
			}
			if !found {
				s.T.Errorf("pile card %d is not offered in %q: %v", target.ID, d.Prompt, d.Options)
				return Answer{Timeout: true}
			}
		}
		return Answer{Picks: picks}
	})
}

// isEntered lists the cards in the player's hand that were not in it in before.
func isEntered(p *Player, before []*Instance) []*Instance {
	had := map[*Instance]bool{}
	for _, c := range before {
		had[c] = true
	}
	var out []*Instance
	for _, c := range p.Hand {
		if !had[c] {
			out = append(out, c)
		}
	}
	return out
}

func idsOf(cs []*Instance) []int {
	out := []int{}
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out
}

func TestCard_InspiredSalvage_ReturnsTwoChosenMechanizedCards(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001
	s := NewScene(t)
	piles := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("Shrike Scout Suits"), s.Card("Sentinel Warsuit Core"))
	a, b, rest := piles[0], piles[2], piles[1]
	inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
	isChoose(s, a, b)
	before := append([]*Instance(nil), s.G.Players[0].Hand...)
	s.Do(EnactAction(inst))
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideTarget {
		t.Fatalf("one target question is asked, got %d decisions (FR-TGT-001)", len(asks))
	}
	if got, want := SortedCopy(Refs(asks[0])), SortedCopy(idsOf(piles)); !reflect.DeepEqual(got, want) {
		t.Errorf("the question offers all three Mechanized cards in the pile: got %v, want %v (FR-TGT-001)", got, want)
	}
	if asks[0].Min != 0 || asks[0].Max != 2 {
		t.Errorf("the question takes up to two of the three, and may take none: min %d max %d (FR-TGT-001, FR-TGT-002)", asks[0].Min, asks[0].Max)
	}
	p := s.G.Players[0]
	for _, c := range []*Instance{a, b} {
		if InDiscardPile(p, c) || !InHand(p, c) {
			t.Errorf("a chosen Mechanized card leaves the discard pile for the hand (FR-MNV-001, FR-TGT-001)")
		}
	}
	if !InDiscardPile(p, rest) || InHand(p, rest) {
		t.Errorf("the unchosen Mechanized card stays in the discard pile (FR-TGT-001)")
	}
	if got := SortedCopy(idsOf(isEntered(p, before))); !reflect.DeepEqual(got, SortedCopy([]int{a.ID, b.ID})) {
		t.Errorf("only the two chosen cards enter the hand: new hand cards %v (FR-MNV-001)", got)
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_InspiredSalvage_ChoosingOneReturnsOne(t *testing.T) {
	// Covers: FR-TGT-002
	s := NewScene(t)
	piles := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("Shrike Scout Suits"))
	inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
	isChoose(s, piles[1])
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if !InHand(p, piles[1]) || InDiscardPile(p, piles[1]) {
		t.Errorf("the one chosen card is returned (FR-TGT-002)")
	}
	if !InDiscardPile(p, piles[0]) || InHand(p, piles[0]) {
		t.Errorf("the unchosen card stays in the discard pile (FR-TGT-002)")
	}
}

func TestCard_InspiredSalvage_ChoosingNoneReturnsNothing(t *testing.T) {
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
			piles := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("Shrike Scout Suits"))
			inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
			s.Script(0, c.ans)
			s.Do(EnactAction(inst))
			p := s.G.Players[0]
			for _, pc := range piles {
				if !InDiscardPile(p, pc) || InHand(p, pc) {
					t.Errorf("choosing no card returns nothing (FR-TGT-002, SVY-R16)")
				}
			}
			if LastDiscard(p) != inst {
				t.Errorf("the Maneuver still goes to its owner's discard pile (FR-MNV-001)")
			}
		})
	}
}

func TestCard_InspiredSalvage_OnlyOwnMechanizedCardsOffered(t *testing.T) {
	// Covers: FR-TGT-001, FR-TGT-002
	s := NewScene(t)
	mech := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("MAX-8 Autonomous Warsuit"))
	s.InDiscard(0, s.Card("Conscript Rifles"), s.Card("Bring It Down"))
	s.InDiscard(1, s.Card("Shrike Scout Suits"))
	s.Put(0, ZoneMainTheater, s.Card("Sentinel Warsuit Core"))
	s.Put(1, ZoneMainTheater, s.Card("Sentinel Warsuit Core"))
	inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
	s.Script(0, Answer{Picks: []int{}})
	s.Do(EnactAction(inst))
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideTarget {
		t.Fatalf("one target question is asked, got %d decisions (FR-TGT-001)", len(asks))
	}
	got := SortedCopy(Refs(asks[0]))
	want := SortedCopy([]int{mech[0].ID, mech[1].ID})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options are exactly the two Mechanized cards in player 0's pile: got %v, want %v (FR-TGT-001)", got, want)
	}
	if asks[0].Min != 0 || asks[0].Max != 2 {
		t.Errorf("the question takes up to two picks and may take none: min %d max %d (FR-TGT-002)", asks[0].Min, asks[0].Max)
	}
}

func TestCard_InspiredSalvage_SameCardCannotBeChosenTwice(t *testing.T) {
	// Covers: SVY-R11, FR-TGT-002
	s := NewScene(t)
	piles := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("Shrike Scout Suits"))
	inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
	isChoose(s, piles[0], piles[0])
	before := append([]*Instance(nil), s.G.Players[0].Hand...)
	s.Do(EnactAction(inst))
	for _, d := range s.Asked(0) {
		if d.Repeats {
			t.Errorf("the up-to slot may not pick one pile card twice (SVY-R11)")
		}
	}
	if invalid := len(EventsOfKind(s.G.Log, EventInvalidAnswer)); invalid != 1 {
		t.Errorf("an answer naming one pile card twice is invalid: %d EventInvalidAnswer logged, want 1 (SVY-R11)", invalid)
	}
	p := s.G.Players[0]
	for _, c := range piles {
		if !InDiscardPile(p, c) || InHand(p, c) {
			t.Errorf("the invalid answer falls back to selecting none, so both cards stay in the pile (SVY-R11, SVY-R16, FR-MOD-001)")
		}
	}
	if got := isEntered(p, before); len(got) != 0 {
		t.Errorf("nothing enters the hand: new hand cards %v (SVY-R11)", idsOf(got))
	}
}

func TestCard_InspiredSalvage_EnactableWithNoMechanizedCard(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-002
	check := func(t *testing.T, s *Scene) {
		t.Helper()
		inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
		if !OffersEnact(s.G, inst) {
			t.Fatalf("an up-to slot never stops an Enact, even with no Mechanized card to choose (SVY-R29)")
		}
		s.Script(0)
		before := append([]*Instance(nil), s.G.Players[0].Hand...)
		s.Do(EnactAction(inst))
		if n := len(s.Asked(0)); n != 0 {
			t.Errorf("no legal target, so no decision is asked: asked %d times (FR-TGT-002)", n)
		}
		p := s.G.Players[0]
		if got := isEntered(p, before); len(got) != 0 {
			t.Errorf("nothing is returned to the hand: new hand cards %v (FR-TGT-002)", idsOf(got))
		}
		if LastDiscard(p) != inst {
			t.Errorf("the Maneuver resolves into its owner's discard pile (FR-MNV-001)")
		}
	}
	t.Run("empty pile", func(t *testing.T) {
		check(t, NewScene(t))
	})
	t.Run("no own Mechanized card", func(t *testing.T) {
		s := NewScene(t)
		s.InDiscard(0, s.Card("Conscript Rifles"), s.Card("Bring It Down"))
		s.InDiscard(1, s.Card("Brass Adjutant"))
		check(t, s)
	})
}

func TestCard_InspiredSalvage_OneTargetLeftThePileTheOtherStillReturns(t *testing.T) {
	// Covers: FR-TGT-003, FR-MNV-001
	s := NewScene(t)
	piles := s.InDiscard(0, s.Card("Brass Adjutant"), s.Card("Shrike Scout Suits"))
	leaves, stays := piles[0], piles[1]
	inst := GivePaid(s, 0, s.Card("Inspired Salvage"), 2, 2)
	isChoose(s, leaves, stays)
	moved := false
	s.AtPlace(nil, func() {
		moved = true
		if s.Fx.TakeCard(leaves) {
			s.Fx.PutCard(leaves, ZoneDeck, true)
		}
	})
	s.Do(EnactAction(inst))
	if !moved {
		t.Fatalf("the Maneuver was placed on the stack")
	}
	p := s.G.Players[0]
	if InHand(p, leaves) {
		t.Errorf("a card that left the pile is not returned (FR-TGT-003)")
	}
	if n := len(p.Deck); n == 0 || p.Deck[n-1] != leaves {
		t.Errorf("the card that left the pile stays at the bottom of the deck (FR-TGT-003)")
	}
	if !InHand(p, stays) {
		t.Errorf("the other chosen card is still returned (FR-TGT-003)")
	}
	if !InDiscardPile(p, inst) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_InspiredSalvage_PaysTwoAndTwo(t *testing.T) {
	// Covers: FR-MNV-001
	t.Run("pays R2 T2", func(t *testing.T) {
		s := NewScene(t)
		inst := s.Give(0, s.Card("Inspired Salvage"))
		s.SetPool(0, 3, 3)
		if !OffersEnact(s.G, inst) {
			t.Fatalf("Enact is offered with R3 T3 (FR-MNV-001)")
		}
		s.Script(0)
		s.Do(EnactAction(inst))
		if p := s.G.Players[0]; p.Req != 1 || p.Tac != 1 {
			t.Errorf("enacting costs 2 Requisition and 2 Tactics: pool R%d T%d, want R1 T1 (FR-MNV-001)", p.Req, p.Tac)
		}
	})
	for _, pool := range []struct {
		name     string
		req, tac int
	}{{"not offered with one Requisition", 1, 5}, {"not offered with one Tactics", 5, 1}} {
		t.Run(pool.name, func(t *testing.T) {
			s := NewScene(t)
			inst := s.Give(0, s.Card("Inspired Salvage"))
			s.SetPool(0, pool.req, pool.tac)
			if OffersEnact(s.G, inst) {
				t.Errorf("Enact is not offered with R%d T%d: it costs R2 T2 (FR-MNV-001)", pool.req, pool.tac)
			}
		})
	}
}

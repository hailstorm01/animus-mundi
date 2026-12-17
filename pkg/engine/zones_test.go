package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Tests for the one place that moves a card between deck, hand and discard
// (takeCard and putCard). They test the kernel functions that Fixture.TakeCard
// and Fixture.PutCard reach, so they are white-box and stay in pkg/engine
// (ADR 0011).

// piles is a snapshot of every pile of both players, by instance.
type piles [2][3][]*Instance

func snapPiles(g *Game) piles {
	var out piles
	for i, p := range g.Players {
		out[i] = [3][]*Instance{slices.Clone(p.Deck), slices.Clone(p.Hand), slices.Clone(p.Discard)}
	}
	return out
}

func loose(s *Scene, p PlayerID) *Instance {
	return &Instance{ID: s.Fx.NewID(), Card: Unit("Loose", 1, 1, ability.Keywords{}), Owner: p}
}

func samePiles(a, b piles) bool {
	for i := range a {
		for j := range a[i] {
			if !slices.Equal(a[i][j], b[i][j]) {
				return false
			}
		}
	}
	return true
}

func TestPutCard_DeckTop(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	before := slices.Clone(p.Deck)
	x := loose(s, 0)
	s.Fx.PutCard(x, ZoneDeck, false)
	if p.Deck[0] != x || !slices.Equal(p.Deck[1:], before) {
		t.Errorf("deck top: x not first, or the others reordered")
	}
}

func TestPutCard_DeckBottom(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	before := slices.Clone(p.Deck)
	x := loose(s, 0)
	s.Fx.PutCard(x, ZoneDeck, true)
	if p.Deck[len(p.Deck)-1] != x || !slices.Equal(p.Deck[:len(p.Deck)-1], before) {
		t.Errorf("deck bottom: x not last, or the others reordered")
	}
}

func TestPutCard_HandAndDiscardAddAtEnd(t *testing.T) {
	for _, bottom := range []bool{false, true} {
		s := NewScene(t)
		p := s.G.Players[0]
		hand, discard := slices.Clone(p.Hand), slices.Clone(p.Discard)
		x, y := loose(s, 0), loose(s, 0)
		s.Fx.PutCard(x, ZoneHand, bottom)
		s.Fx.PutCard(y, ZoneDiscard, bottom)
		if p.Hand[len(p.Hand)-1] != x || !slices.Equal(p.Hand[:len(hand)], hand) {
			t.Errorf("bottom=%v: hand does not end with x", bottom)
		}
		if p.Discard[len(p.Discard)-1] != y || !slices.Equal(p.Discard[:len(discard)], discard) {
			t.Errorf("bottom=%v: discard does not end with y", bottom)
		}
	}
}

func TestPutCard_OwnersPileWhenOtherPlayerActive(t *testing.T) {
	s := NewScene(t)
	s.G.Active = 1
	before := snapPiles(s.G)
	x := loose(s, 0)
	s.Fx.PutCard(x, ZoneHand, false)
	after := snapPiles(s.G)
	if after[0][1][len(after[0][1])-1] != x {
		t.Errorf("x is not at the end of its owner's hand")
	}
	after[0][1] = after[0][1][:len(after[0][1])-1]
	if !samePiles(before, after) {
		t.Errorf("another pile changed")
	}
}

func TestTakeCard_FromEachPile(t *testing.T) {
	for pile, name := range []string{"deck", "hand", "discard"} {
		s := NewScene(t)
		p := s.G.Players[0]
		p.Discard = append(p.Discard, loose(s, 0), loose(s, 0), loose(s, 0))
		all := [3]*[]*Instance{&p.Deck, &p.Hand, &p.Discard}
		src := *all[pile]
		x := src[1]
		want := slices.Clone(slices.DeleteFunc(slices.Clone(src), func(i *Instance) bool { return i == x }))
		if !s.Fx.TakeCard(x) {
			t.Errorf("%s: takeCard = false, want true", name)
		}
		for _, q := range all {
			if slices.Contains(*q, x) {
				t.Errorf("%s: x still in a pile", name)
			}
		}
		if !slices.Equal(*all[pile], want) {
			t.Errorf("%s: the rest of the pile changed order", name)
		}
	}
}

func TestTakeCard_InNoPile(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, Unit("Soldier", 1, 1, ability.Keywords{}))
	before := snapPiles(s.G)
	if s.Fx.TakeCard(a.Inst) {
		t.Errorf("takeCard on a battlefield asset's instance = true, want false")
	}
	if !samePiles(before, snapPiles(s.G)) {
		t.Errorf("a pile changed")
	}
}

func TestPutCard_PanicsOnOtherZones(t *testing.T) {
	for _, z := range []Zone{ZoneStack, ZoneReserves} {
		s := NewScene(t)
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("putCard to zone %v did not panic", z)
				}
			}()
			s.Fx.PutCard(loose(s, 0), z, false)
		}()
	}
}

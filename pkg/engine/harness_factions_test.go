package engine

import (
	"animus-mundi/pkg/engine/internal/access"
	"testing"
)

func inDiscard(p *Player, inst *Instance) bool {
	for _, d := range p.Discard {
		if d == inst {
			return true
		}
	}
	return false
}

// enactFor gives player 0 the named real Maneuver and enough resources, and
// returns the card instance. Req is 3 and Tac is 5 beforehand.
func enactFor(s *scene, name string) *Instance {
	inst := s.give(0, s.card(name))
	p := s.g.Players[0]
	p.Req, p.Tac = 3, 5
	return inst
}

// damageEventsOn returns how many damage events in the log hit asset a.
func damageEventsOn(s *scene, a *Asset) int {
	n := 0
	for _, e := range damageEvents(s.g.Log) {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

func inDiscardPile(p *Player, inst *Instance) bool {
	for _, d := range p.Discard {
		if d == inst {
			return true
		}
	}
	return false
}

// vrHQ is the Headquarters asset of player p.
func vrHQ(s *scene, p PlayerID) *Asset {
	s.t.Helper()
	for _, a := range s.g.Assets() {
		if a.Controller == p && a.Zone == ZoneHeadquarters {
			return a
		}
	}
	s.t.Fatalf("player %d has no Headquarters asset", p)
	return nil
}

// stormChoose makes seat 0 pick the option that refers to the asset pick
// returns when the question is asked (so the Ray itself can be chosen before its
// asset exists). It records every decision in s.asked(0).
func stormChoose(s *scene, pick func() *Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		want := pick()
		for i, o := range d.Options {
			if want != nil && o.Ref == want.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.t.Errorf("the chosen asset is not among the options %v", refs(d))
		return Answer{Timeout: true}
	})
}

// stormKill removes a from the battlefield into its owner's discard pile.
func stormKill(s *scene, a *Asset) {
	s.fx.Remove(a)
	s.fx.PutCard(a.Inst, ZoneDiscard, false)
}

// hqScene starts a match like newScene, but with the named real
// Headquarters cards in seats 0 and 1. It sets state and asserts nothing.
func hqScene(t *testing.T, hq0, hq1 string) *scene {
	t.Helper()
	var hqs [2]*Card
	for i, name := range []string{hq0, hq1} {
		c, err := realCard(name)
		if err != nil {
			t.Fatal(err)
		}
		hqs[i] = c
	}
	g, err := NewGame(Config{
		Seed:      1,
		Decks:     [2]DeckList{{HQ: hqs[0], Main: filler(20)}, {HQ: hqs[1], Main: filler(20)}},
		PlayFirst: func(decider PlayerID) bool { return decider == 0 },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &scene{t: t, g: g, fx: g.Fixture(access.Key{})}
}

// wantSettled fails unless the stack is empty and the invariants hold.
func (s *scene) wantSettled(why string) {
	s.t.Helper()
	if n := len(s.g.Stack); n != 0 {
		s.t.Errorf("stack has %d items, want 0: %s", n, why)
	}
	if err := s.g.CheckInvariants(); err != nil {
		s.t.Errorf("invariants after %s: %v", why, err)
	}
}

// crOneQuestion returns the one DecideTarget question put to player 0.
func crOneQuestion(t *testing.T, s *scene) Decision {
	t.Helper()
	asked := s.asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	return d
}

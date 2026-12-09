package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/internal/access"
	"testing"
)

func InDiscard(p *engine.Player, inst *engine.Instance) bool {
	for _, d := range p.Discard {
		if d == inst {
			return true
		}
	}
	return false
}

// EnactFor gives player 0 the named real Maneuver and enough resources, and
// returns the card instance. Req is 3 and Tac is 5 beforehand.
func EnactFor(s *Scene, name string) *engine.Instance {
	inst := s.Give(0, s.Card(name))
	p := s.G.Players[0]
	p.Req, p.Tac = 3, 5
	return inst
}

// DamageEventsOn returns how many damage events in the log hit asset a.
func DamageEventsOn(s *Scene, a *engine.Asset) int {
	n := 0
	for _, e := range DamageEvents(s.G.Log) {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

func InDiscardPile(p *engine.Player, inst *engine.Instance) bool {
	for _, d := range p.Discard {
		if d == inst {
			return true
		}
	}
	return false
}

// VrHQ is the Headquarters asset of player p.
func VrHQ(s *Scene, p engine.PlayerID) *engine.Asset {
	s.T.Helper()
	for _, a := range s.G.Assets() {
		if a.Controller == p && a.Zone == engine.ZoneHeadquarters {
			return a
		}
	}
	s.T.Fatalf("player %d has no Headquarters asset", p)
	return nil
}

// StormChoose makes seat 0 pick the option that refers to the asset pick
// returns when the question is asked (so the Ray itself can be chosen before its
// asset exists). It records every decision in s.Asked(0).
func StormChoose(s *Scene, pick func() *engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		want := pick()
		for i, o := range d.Options {
			if want != nil && o.Ref == want.ID {
				return engine.Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("the chosen asset is not among the options %v", Refs(d))
		return engine.Answer{Timeout: true}
	})
}

// StormKill removes a from the battlefield into its owner's discard pile.
func StormKill(s *Scene, a *engine.Asset) {
	s.Fx.Remove(a)
	s.Fx.PutCard(a.Inst, engine.ZoneDiscard, false)
}

// HqScene starts a match like NewScene, but with the named real
// Headquarters cards in seats 0 and 1. It sets state and asserts nothing.
func HqScene(t *testing.T, hq0, hq1 string) *Scene {
	t.Helper()
	var hqs [2]*engine.Card
	for i, name := range []string{hq0, hq1} {
		c, err := RealCard(name)
		if err != nil {
			t.Fatal(err)
		}
		hqs[i] = c
	}
	g, err := engine.NewGame(engine.Config{
		Seed:      1,
		Decks:     [2]engine.DeckList{{HQ: hqs[0], Main: Filler(20)}, {HQ: hqs[1], Main: Filler(20)}},
		PlayFirst: func(decider engine.PlayerID) bool { return decider == 0 },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &Scene{T: t, G: g, Fx: g.Fixture(access.Key{})}
}

// WantSettled fails unless the stack is empty and the invariants hold.
func (s *Scene) WantSettled(why string) {
	s.T.Helper()
	if n := len(s.G.Stack); n != 0 {
		s.T.Errorf("stack has %d items, want 0: %s", n, why)
	}
	if err := s.G.CheckInvariants(); err != nil {
		s.T.Errorf("invariants after %s: %v", why, err)
	}
}

// CrOneQuestion returns the one DecideTarget question put to player 0.
func CrOneQuestion(t *testing.T, s *Scene) engine.Decision {
	t.Helper()
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != engine.DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	return d
}

// DeployApostle gives player 0 the real card named apostle with enough
// Requisition and declares its deploy into Reserves. It returns the card's
// instance.
func DeployApostle(s *Scene, apostle string) *engine.Instance {
	s.T.Helper()
	inst := s.Give(0, s.Card(apostle))
	s.G.Players[0].Req = 4
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves})
	return inst
}

// CliffScene is a scene with the card named cliff on player 0's Main Theater,
// an n-card named deck for player 0 and R3 T2 in the pool.
func CliffScene(t *testing.T, cliff string, n int) (*Scene, *engine.Asset, []*engine.Instance) {
	t.Helper()
	s := NewScene(t)
	a := s.Put(0, engine.ZoneMainTheater, s.Card(cliff))
	insts := s.NamedDeck(0, n)
	s.SetPool(0, 3, 2)
	return s, a, insts
}

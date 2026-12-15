package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"testing"
)

func AmalgamCost(t *testing.T, s *Scene, inst *engine.Instance, wantReq int, why string) {
	t.Helper()
	req, tac := s.G.EffectiveCost(inst)
	if req != wantReq || tac != 0 {
		t.Errorf("%s: effective cost R%d T%d, want R%d T0 (FR-CST-001)", why, req, tac, wantReq)
	}
}

func AmalgamDeployLegal(s *Scene, inst *engine.Instance) bool {
	for _, a := range s.G.LegalActions() {
		if a.Kind == engine.ActDeploy && a.Card == inst.ID && a.Zone == engine.ZoneReserves {
			return true
		}
	}
	return false
}

func AmalgamDeploy(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves}
}

// CaptainBoard is player 1's Captain in the Main Theater facing player 0 (the
// active player), with units, structures and Reserves assets of both sides.
type CaptainBoard struct {
	Cap                                      *engine.Asset
	U0, S0, U1, S1, Ward0, Rs0, Rs1, Scratch *engine.Asset
}

// NewCaptainBoard puts the Captain named captain and the other CaptainBoard
// assets on the board of s.
func NewCaptainBoard(s *Scene, captain string) CaptainBoard {
	return CaptainBoard{
		Cap:     s.Put(1, engine.ZoneMainTheater, s.Card(captain)),
		U0:      s.Put(0, engine.ZoneMainTheater, Unit("Enemy Unit", 1, 5, ability.Keywords{})),
		S0:      s.Put(0, engine.ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{})),
		U1:      s.Put(1, engine.ZoneMainTheater, Unit("Ally Unit", 1, 5, ability.Keywords{})),
		S1:      s.Put(1, engine.ZoneMainTheater, Structure("Ally Structure", 0, 5, ability.Keywords{})),
		Ward0:   s.Put(0, engine.ZoneMainTheater, Unit("Warded Enemy", 1, 5, ability.Keywords{Ward: true})),
		Rs0:     s.Put(0, engine.ZoneReserves, Unit("Enemy Reserves Unit", 1, 5, ability.Keywords{})),
		Rs1:     s.Put(1, engine.ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{})),
		Scratch: s.PutScratch(0),
	}
}

// TargetAsk returns the one DecideTarget question put to seat 0.
func TargetAsk(t *testing.T, s *Scene) engine.Decision {
	t.Helper()
	var out []engine.Decision
	for _, d := range s.Asked(0) {
		if d.Kind == engine.DecideTarget {
			out = append(out, d)
		}
	}
	if len(out) != 1 {
		t.Fatalf("the chosen mode has one target slot, so exactly one target question: asked %d", len(out))
	}
	return out[0]
}

// EnactAsk scripts a for player 0, enacts inst, and returns the one target
// question put to seat 0.
func EnactAsk(t *testing.T, s *Scene, inst *engine.Instance, a engine.Answer) engine.Decision {
	t.Helper()
	s.Script(0, a)
	s.Do(EnactAction(inst))
	return TargetAsk(t, s)
}

// ChooseAsset installs a chooser for seat 0 that answers every decision by
// picking the option that refers to target, and records the decisions asked.
func ChooseAsset(s *Scene, target *engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if o.Ref == target.ID {
				return engine.Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("target %s is not offered in %q: %v", target, d.Prompt, d.Options)
		return engine.Answer{Timeout: true}
	})
}

// ActivateChoosing activates a's first activated ability, player 0 choosing
// target for every decision it asks (ChooseAsset).
func ActivateChoosing(s *Scene, a, target *engine.Asset) {
	s.T.Helper()
	ChooseAsset(s, target)
	s.Do(Activate(a, 0))
}

// TargetOffers returns the Ref set of the first target decision seat 0 was asked.
func TargetOffers(s *Scene) map[int]bool {
	for _, d := range s.Asked(0) {
		if d.Kind == engine.DecideTarget {
			m := map[int]bool{}
			for _, o := range d.Options {
				m[o.Ref] = true
			}
			return m
		}
	}
	s.T.Fatalf("no target decision was asked of seat 0")
	return nil
}

// HandDiscards returns the instances of the cards discarded from a hand, in order.
func HandDiscards(s *Scene) []int {
	var out []int
	for _, e := range s.G.Log {
		if e.Kind == engine.EventDiscard && e.Zone == engine.ZoneHand.String() {
			out = append(out, e.Inst)
		}
	}
	return out
}

// PhalanxChooser installs a chooser for seat 0 that answers "you may" with opt
// and a target question with the first option whose Ref is one of prefer, in
// the order given (a timeout if none is offered). It records every Decision.
func (s *Scene) PhalanxChooser(opt engine.Answer, prefer ...*engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch d.Kind {
		case engine.DecideOptional:
			return opt
		case engine.DecideTarget:
			for _, want := range prefer {
				for i, o := range d.Options {
					if o.Ref == want.ID {
						return engine.Answer{Picks: []int{i}}
					}
				}
			}
			return engine.Answer{Timeout: true}
		}
		return engine.Answer{Timeout: true}
	})
}

// CountKind counts the decisions of kind k.
func CountKind(ds []engine.Decision, k engine.DecisionKind) int {
	n := 0
	for _, d := range ds {
		if d.Kind == k {
			n++
		}
	}
	return n
}

// RrUnit is a Reserves-only unit card of the given power.
func RrUnit(name string, power int) *engine.Card {
	c := Unit(name, power, 3, ability.Keywords{})
	c.DeployZones = []engine.Zone{engine.ZoneReserves}
	return c
}

// RrScene gives player 0 the real card named rush with exactly R0 T3.
func RrScene(t *testing.T, rush string) (*Scene, *engine.Instance) {
	t.Helper()
	s := NewScene(t)
	inst := s.Give(0, s.Card(rush))
	s.SetPool(0, 0, 3)
	return s, inst
}

// RrGuerrillas sets up the real card named guerrillas in player 0's pile and an
// opposing unit in the Main Theater, answers the one DecideZone with ans, and
// enacts the card named rush. It returns the scene, the guerrillas card and the
// opposing unit.
func RrGuerrillas(t *testing.T, rush, guerrillas string, ans engine.Answer) (*Scene, *engine.Card, *engine.Asset) {
	t.Helper()
	s, r := RrScene(t, rush)
	g := s.Card(guerrillas)
	s.InDiscard(0, g)
	foe := s.Put(1, engine.ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	s.Script(0, ans)
	s.Do(EnactAction(r))
	if n := len(s.Asked(0)); n != 1 || len(RrZoneAsks(s)) != 1 {
		t.Fatalf("the one decision player 0 is asked is a DecideZone: %v (FR-TRN-003a 1)", KindsOf(s.Asked(0)))
	}
	return s, g, foe
}

func RrZoneAsks(s *Scene) []engine.Decision {
	var out []engine.Decision
	for _, d := range s.Asked(0) {
		if d.Kind == engine.DecideZone {
			out = append(out, d)
		}
	}
	return out
}

// RemnantChooser installs a chooser for seat p that records every decision.
// A hand question is answered with the pick (the first option when pick is
// nil), an optional question with opt, a target question with the option
// naming target (when set), and anything else times out.
func RemnantChooser(s *Scene, p engine.PlayerID, pick *engine.Instance, opt engine.Answer, target *engine.Asset) {
	s.ByKind(p, func(d engine.Decision) engine.Answer {
		switch d.Kind {
		case engine.DecideHand:
			if pick == nil {
				return engine.Answer{Picks: []int{0}}
			}
			for i, o := range d.Options {
				if o.Ref == pick.ID {
					return engine.Answer{Picks: []int{i}}
				}
			}
		case engine.DecideOptional:
			return opt
		case engine.DecideTarget:
			if target != nil {
				for i, o := range d.Options {
					if o.Ref == target.ID {
						return engine.Answer{Picks: []int{i}}
					}
				}
			}
		}
		return engine.Answer{Timeout: true}
	})
}

// RemnantOrdersScene gives player 0 a hand of the cards named orders and
// remnant, a pool of R0 T2 and three vanilla cards on top of the deck, then
// enacts the orders, discarding the remnant and answering the optional question
// with opt. It returns the scene, the orders, the remnant and the drawn cards.
func RemnantOrdersScene(t *testing.T, orders, remnant string, opt engine.Answer) (*Scene, *engine.Instance, *engine.Instance, []*engine.Instance) {
	t.Helper()
	s := NewScene(t)
	g0 := s.G.Players[0]
	g0.Hand = nil
	ord := s.Give(0, s.Card(orders))
	rem := s.Give(0, s.Card(remnant))
	g0.Req, g0.Tac = 0, 2
	deck := s.OnTop(0, Vanilla("D1", "D2", "D3")...)
	RemnantChooser(s, 0, rem, opt, nil)
	s.Script(1)
	s.Do(EnactAction(ord))
	return s, ord, rem, deck
}

// RemnantExhaustedInReserves reports whether inst is an Exhausted asset in p's
// Reserves, under p, and not in p's discard pile.
func RemnantExhaustedInReserves(s *Scene, p engine.PlayerID, inst *engine.Instance) bool {
	a := OnField(s.G, inst)
	return a != nil && a.Controller == p && a.Zone == engine.ZoneReserves && a.Exhausted &&
		!InZone(s.G.Players[p].Discard, inst)
}

// SctDeploy and SctBottom are DecideLook option labels (ADR 0010): one option per
// card and destination; k is the card's 1-based position from the top.
func SctDeploy(k int, name string, zone engine.Zone) string {
	return fmt.Sprintf("Card %d, %s: deploy to %s", k, name, zone.String())
}

func SctBottom(k int, name string) string {
	return fmt.Sprintf("Card %d, %s: bottom of your deck", k, name)
}

func SctLabels(d engine.Decision) []string {
	var out []string
	for _, o := range d.Options {
		out = append(out, o.Label)
	}
	return out
}

// SctScript scripts seat 0: a DecideLook is answered with the options labelled
// look, each picked in the order given (a timeout when look is empty); any other
// decision picks its first option.
func SctScript(s *Scene, look []string) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind != engine.DecideLook {
			return engine.Answer{Picks: []int{0}}
		}
		if len(look) == 0 {
			return engine.Answer{Timeout: true}
		}
		var picks []int
		for _, l := range look {
			found := false
			for i, o := range d.Options {
				if o.Label == l {
					picks = append(picks, i)
					found = true
					break
				}
			}
			if !found {
				s.T.Errorf("no DecideLook option is labelled %q; options: %v", l, SctLabels(d))
				return engine.Answer{Timeout: true}
			}
		}
		return engine.Answer{Picks: picks}
	})
}

// SctScene gives player 0 exactly the deck deckOf returns (first card on top)
// and the card named party with exactly R0 T2, scripts the look, and enacts the
// card. setup, if any, runs before the enactment.
func SctScene(t *testing.T, party string, deckOf func(s *Scene) []*engine.Card, look []string, setup func(s *Scene)) (*Scene, []*engine.Instance, *engine.Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, deckOf(s)...)
	if setup != nil {
		setup(s)
	}
	man := s.Give(0, s.Card(party))
	s.SetPool(0, 0, 2)
	SctScript(s, look)
	s.Do(EnactAction(man))
	return s, insts, man
}

// NewDefileScene is a scene with the structure named defile on player 1's Main
// Theater and a 3/9 vanilla attacker on player 0's. It returns the scene, the
// structure and the attacker.
func NewDefileScene(t *testing.T, defile string) (*Scene, *engine.Asset, *engine.Asset) {
	t.Helper()
	s := NewScene(t)
	d := s.Put(1, engine.ZoneMainTheater, s.Card(defile))
	att := s.Put(0, engine.ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	return s, d, att
}

// SctReal builds a deck of real cards by name; "X" is a filler Maneuver.
func SctReal(names ...string) func(s *Scene) []*engine.Card {
	return func(s *Scene) []*engine.Card {
		var cs []*engine.Card
		for _, n := range names {
			if n == "X" {
				cs = append(cs, LtOther("X"))
			} else {
				cs = append(cs, s.Card(n))
			}
		}
		return cs
	}
}

func SctNoZoneAsked(t *testing.T, s *Scene) {
	t.Helper()
	for _, d := range s.Asked(0) {
		if d.Kind == engine.DecideZone {
			t.Errorf("the zone of the free deploy is part of the look's prompt, no DecideZone is asked (SVY-R43): %q", d.Prompt)
		}
	}
}

// DeployPath gives player 0 the real card with req Requisition and declares its
// deploy into Reserves. It returns the card; find the asset with AssetOf.
func DeployPath(s *Scene, name string, req int) *engine.Card {
	s.T.Helper()
	c := s.Card(name)
	inst := s.Give(0, c)
	s.G.Players[0].Req = req
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves})
	return c
}

// ColossusCycle marches a freshly deployed Reserves unit to the Main Theater
// and passes a full round, so it is Readied there on its controller's next
// turn. Deploying is not moving (FR-ZON-002), so the march is a separate action.
func ColossusCycle(s *Scene, a *engine.Asset) {
	s.T.Helper()
	s.Do(engine.Action{Kind: engine.ActMarch, Player: a.Controller, Asset: a.ID})
	if a.Zone != engine.ZoneMainTheater {
		s.T.Fatalf("precondition: %s marched to the Main Theater, zone %s", a, a.Zone)
	}
	s.EndTurn()
	s.EndTurn()
}

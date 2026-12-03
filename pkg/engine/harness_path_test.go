package engine

import (
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"testing"
)

func amalgamCost(t *testing.T, s *scene, inst *Instance, wantReq int, why string) {
	t.Helper()
	req, tac := s.g.EffectiveCost(inst)
	if req != wantReq || tac != 0 {
		t.Errorf("%s: effective cost R%d T%d, want R%d T0 (FR-CST-001)", why, req, tac, wantReq)
	}
}

func amalgamDeployLegal(s *scene, inst *Instance) bool {
	for _, a := range s.g.LegalActions() {
		if a.Kind == ActDeploy && a.Card == inst.ID && a.Zone == ZoneReserves {
			return true
		}
	}
	return false
}

func amalgamDeploy(inst *Instance) Action {
	return Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves}
}

// captainBoard is player 1's Captain in the Main Theater facing player 0 (the
// active player), with units, structures and Reserves assets of both sides.
type captainBoard struct {
	cap                                      *Asset
	u0, s0, u1, s1, ward0, rs0, rs1, scratch *Asset
}

// targetAsk returns the one DecideTarget question put to seat 0.
func targetAsk(t *testing.T, s *scene) Decision {
	t.Helper()
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	if len(out) != 1 {
		t.Fatalf("the chosen mode has one target slot, so exactly one target question: asked %d", len(out))
	}
	return out[0]
}

// enactAsk scripts a for player 0, enacts inst, and returns the one target
// question put to seat 0.
func enactAsk(t *testing.T, s *scene, inst *Instance, a Answer) Decision {
	t.Helper()
	s.script(0, a)
	s.do(enactAction(inst))
	return targetAsk(t, s)
}

// chooseAsset installs a chooser for seat 0 that answers every decision by
// picking the option that refers to target, and records the decisions asked.
func chooseAsset(s *scene, target *Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		for i, o := range d.Options {
			if o.Ref == target.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.t.Errorf("target %s is not offered in %q: %v", target, d.Prompt, d.Options)
		return Answer{Timeout: true}
	})
}

// activateChoosing activates a's first activated ability, player 0 choosing
// target for every decision it asks (chooseAsset).
func activateChoosing(s *scene, a, target *Asset) {
	s.t.Helper()
	chooseAsset(s, target)
	s.do(activate(a, 0))
}

// targetOffers returns the Ref set of the first target decision seat 0 was asked.
func targetOffers(s *scene) map[int]bool {
	for _, d := range s.asked(0) {
		if d.Kind == DecideTarget {
			m := map[int]bool{}
			for _, o := range d.Options {
				m[o.Ref] = true
			}
			return m
		}
	}
	s.t.Fatalf("no target decision was asked of seat 0")
	return nil
}

// handDiscards returns the instances of the cards discarded from a hand, in order.
func handDiscards(s *scene) []int {
	var out []int
	for _, e := range s.g.Log {
		if e.Kind == EventDiscard && e.Zone == ZoneHand.String() {
			out = append(out, e.Inst)
		}
	}
	return out
}

// phalanxChooser installs a chooser for seat 0 that answers "you may" with opt
// and a target question with the first option whose Ref is one of prefer, in
// the order given (a timeout if none is offered). It records every Decision.
func (s *scene) phalanxChooser(opt Answer, prefer ...*Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch d.Kind {
		case DecideOptional:
			return opt
		case DecideTarget:
			for _, want := range prefer {
				for i, o := range d.Options {
					if o.Ref == want.ID {
						return Answer{Picks: []int{i}}
					}
				}
			}
			return Answer{Timeout: true}
		}
		return Answer{Timeout: true}
	})
}

// countKind counts the decisions of kind k.
func countKind(ds []Decision, k DecisionKind) int {
	n := 0
	for _, d := range ds {
		if d.Kind == k {
			n++
		}
	}
	return n
}

// rrUnit is a Reserves-only unit card of the given power.
func rrUnit(name string, power int) *Card {
	c := unit(name, power, 3, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	return c
}

func rrZoneAsks(s *scene) []Decision {
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == DecideZone {
			out = append(out, d)
		}
	}
	return out
}

// remnantChooser installs a chooser for seat p that records every decision.
// A hand question is answered with the pick (the first option when pick is
// nil), an optional question with opt, a target question with the option
// naming target (when set), and anything else times out.
func remnantChooser(s *scene, p PlayerID, pick *Instance, opt Answer, target *Asset) {
	s.byKind(p, func(d Decision) Answer {
		switch d.Kind {
		case DecideHand:
			if pick == nil {
				return Answer{Picks: []int{0}}
			}
			for i, o := range d.Options {
				if o.Ref == pick.ID {
					return Answer{Picks: []int{i}}
				}
			}
		case DecideOptional:
			return opt
		case DecideTarget:
			if target != nil {
				for i, o := range d.Options {
					if o.Ref == target.ID {
						return Answer{Picks: []int{i}}
					}
				}
			}
		}
		return Answer{Timeout: true}
	})
}

// remnantExhaustedInReserves reports whether inst is an Exhausted asset in p's
// Reserves, under p, and not in p's discard pile.
func remnantExhaustedInReserves(s *scene, p PlayerID, inst *Instance) bool {
	a := onField(s.g, inst)
	return a != nil && a.Controller == p && a.Zone == ZoneReserves && a.Exhausted &&
		!inZone(s.g.Players[p].Discard, inst)
}

// sctDeploy and sctBottom are DecideLook option labels (ADR 0010): one option per
// card and destination; k is the card's 1-based position from the top.
func sctDeploy(k int, name string, zone Zone) string {
	return fmt.Sprintf("Card %d, %s: deploy to %s", k, name, zone.String())
}

func sctBottom(k int, name string) string {
	return fmt.Sprintf("Card %d, %s: bottom of your deck", k, name)
}

func sctLabels(d Decision) []string {
	var out []string
	for _, o := range d.Options {
		out = append(out, o.Label)
	}
	return out
}

// sctScript scripts seat 0: a DecideLook is answered with the options labelled
// look, each picked in the order given (a timeout when look is empty); any other
// decision picks its first option.
func sctScript(s *scene, look []string) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		if d.Kind != DecideLook {
			return Answer{Picks: []int{0}}
		}
		if len(look) == 0 {
			return Answer{Timeout: true}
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
				s.t.Errorf("no DecideLook option is labelled %q; options: %v", l, sctLabels(d))
				return Answer{Timeout: true}
			}
		}
		return Answer{Picks: picks}
	})
}

// sctReal builds a deck of real cards by name; "X" is a filler Maneuver.
func sctReal(names ...string) func(s *scene) []*Card {
	return func(s *scene) []*Card {
		var cs []*Card
		for _, n := range names {
			if n == "X" {
				cs = append(cs, ltOther("X"))
			} else {
				cs = append(cs, s.card(n))
			}
		}
		return cs
	}
}

func sctNoZoneAsked(t *testing.T, s *scene) {
	t.Helper()
	for _, d := range s.asked(0) {
		if d.Kind == DecideZone {
			t.Errorf("the zone of the free deploy is part of the look's prompt, no DecideZone is asked (SVY-R43): %q", d.Prompt)
		}
	}
}

// deployPath gives player 0 the real card with req Requisition and declares its
// deploy into Reserves. It returns the card; find the asset with assetOf.
func deployPath(s *scene, name string, req int) *Card {
	s.t.Helper()
	c := s.card(name)
	inst := s.give(0, c)
	s.g.Players[0].Req = req
	s.do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	return c
}

// colossusCycle marches a freshly deployed Reserves unit to the Main Theater
// and passes a full round, so it is Readied there on its controller's next
// turn. Deploying is not moving (FR-ZON-002), so the march is a separate action.
func colossusCycle(s *scene, a *Asset) {
	s.t.Helper()
	s.do(Action{Kind: ActMarch, Player: a.Controller, Asset: a.ID})
	if a.Zone != ZoneMainTheater {
		s.t.Fatalf("precondition: %s marched to the Main Theater, zone %s", a, a.Zone)
	}
	s.endTurn()
	s.endTurn()
}

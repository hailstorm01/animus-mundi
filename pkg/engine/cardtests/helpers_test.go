package cardtests

// Helpers that only card tests use, and helpers that name a card, which
// enginetest may not (ADR 0011).

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"testing"
)

const shambler = "Animoceps Shambler"

// putShambler puts a Readied real Animoceps Shambler for p into zone z with
// the given damage. It sets state and asserts nothing.
func putShambler(s *Scene, p PlayerID, z Zone, damage int) *Asset {
	a := s.Put(p, z, s.Card(shambler))
	a.Damage = damage
	return a
}

const (
	rager    = "Animoceps Rager"
	watchman = "Eternal Watchman"
)

func deploySappers(s *Scene) *Card { return DeployPath(s, "Chainbreaker Sappers", 2) }

func AmalgamCost(t *testing.T, s *Scene, inst *Instance, wantReq int, why string) {
	t.Helper()
	req, tac := s.G.EffectiveCost(inst)
	if req != wantReq || tac != 0 {
		t.Errorf("%s: effective cost R%d T%d, want R%d T0 (FR-CST-001)", why, req, tac, wantReq)
	}
}

func AmalgamDeployLegal(s *Scene, inst *Instance) bool {
	for _, a := range s.G.LegalActions() {
		if a.Kind == ActDeploy && a.Card == inst.ID && a.Zone == ZoneReserves {
			return true
		}
	}
	return false
}

func AmalgamDeploy(inst *Instance) Action {
	return Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves}
}

// ActivateChoosing activates a's first activated ability, player 0 choosing
// target for every decision it asks (ChooseAsset).
func ActivateChoosing(s *Scene, a, target *Asset) {
	s.T.Helper()
	ChooseAsset(s, target)
	s.Do(Activate(a, 0))
}

// TargetOffers returns the Ref set of the first target decision seat 0 was asked.
func TargetOffers(s *Scene) map[int]bool {
	for _, d := range s.Asked(0) {
		if d.Kind == DecideTarget {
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
		if e.Kind == EventDiscard && e.Zone == ZoneHand.String() {
			out = append(out, e.Inst)
		}
	}
	return out
}

// PhalanxChooser installs a chooser for seat 0 that answers "you may" with opt
// and a target question with the first option whose Ref is one of prefer, in
// the order given (a timeout if none is offered). It records every Decision.
func PhalanxChooser(s *Scene, opt Answer, prefer ...*Asset) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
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

// RrUnit is a Reserves-only unit card of the given power.
func RrUnit(name string, power int) *Card {
	c := Unit(name, power, 3, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	return c
}

// SctDeploy and SctBottom are DecideLook option labels (ADR 0010): one option per
// card and destination; k is the card's 1-based position from the top.
func SctDeploy(k int, name string, zone Zone) string {
	return fmt.Sprintf("Card %d, %s: deploy to %s", k, name, zone.String())
}

func SctBottom(k int, name string) string {
	return fmt.Sprintf("Card %d, %s: bottom of your deck", k, name)
}

func SctNoZoneAsked(t *testing.T, s *Scene) {
	t.Helper()
	for _, d := range s.Asked(0) {
		if d.Kind == DecideZone {
			t.Errorf("the zone of the free deploy is part of the look's prompt, no DecideZone is asked (SVY-R43): %q", d.Prompt)
		}
	}
}

// ColossusCycle marches a freshly deployed Reserves unit to the Main Theater
// and passes a full round, so it is Readied there on its controller's next
// turn. Deploying is not moving (FR-ZON-002), so the march is a separate action.
func ColossusCycle(s *Scene, a *Asset) {
	s.T.Helper()
	s.Do(Action{Kind: ActMarch, Player: a.Controller, Asset: a.ID})
	if a.Zone != ZoneMainTheater {
		s.T.Fatalf("precondition: %s marched to the Main Theater, zone %s", a, a.Zone)
	}
	s.EndTurn()
	s.EndTurn()
}

// EnactFor gives player 0 the named real Maneuver and enough resources, and
// returns the card instance. Req is 3 and Tac is 5 beforehand.
func EnactFor(s *Scene, name string) *Instance {
	inst := s.Give(0, s.Card(name))
	p := s.G.Players[0]
	p.Req, p.Tac = 3, 5
	return inst
}

// DamageEventsOn returns how many damage events in the log hit asset a.
func DamageEventsOn(s *Scene, a *Asset) int {
	n := 0
	for _, e := range DamageEvents(s.G.Log) {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

// VrHQ is the Headquarters asset of player p.
func VrHQ(s *Scene, p PlayerID) *Asset {
	s.T.Helper()
	for _, a := range s.G.Assets() {
		if a.Controller == p && a.Zone == ZoneHeadquarters {
			return a
		}
	}
	s.T.Fatalf("player %d has no Headquarters asset", p)
	return nil
}

// StormChoose makes seat 0 pick the option that refers to the asset pick
// returns when the question is asked (so the Ray itself can be chosen before its
// asset exists). It records every decision in s.Asked(0).
func StormChoose(s *Scene, pick func() *Asset) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		want := pick()
		for i, o := range d.Options {
			if want != nil && o.Ref == want.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("the chosen asset is not among the options %v", Refs(d))
		return Answer{Timeout: true}
	})
}

// StormKill removes a from the battlefield into its owner's discard pile.
func StormKill(s *Scene, a *Asset) {
	s.Fx.Remove(a)
	s.Fx.PutCard(a.Inst, ZoneDiscard, false)
}

// CrOneQuestion returns the one DecideTarget question put to player 0.
func CrOneQuestion(t *testing.T, s *Scene) Decision {
	t.Helper()
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	return d
}

// GivePaid gives p the card c, sets p's pool to req Requisition and tac
// Tactics, and returns its hand instance. It doesn't enact or deploy, so a test
// can script its choices first.
func GivePaid(s *Scene, p PlayerID, c *Card, req, tac int) *Instance {
	s.T.Helper()
	inst := s.Give(p, c)
	s.SetPool(p, req, tac)
	return inst
}

// DeployPaid gives p the card c, sets p's pool to req Requisition and tac
// Tactics, deploys it from hand to zone z, and returns its hand instance.
func DeployPaid(s *Scene, p PlayerID, c *Card, z Zone, req, tac int) *Instance {
	s.T.Helper()
	inst := GivePaid(s, p, c, req, tac)
	s.Do(Action{Kind: ActDeploy, Player: p, Card: inst.ID, Zone: z})
	return inst
}

// CardWithTrigger returns a copy of the real named card whose definition's
// triggers also hold trig. The shared definition is not changed. With an
// ExhaustTrigger, paying the card's exhaust cost fires trig, so it is placed on
// top of the ability and resolves first (FR-TRN-003a, SVY-R17).
func CardWithTrigger(s *Scene, name string, trig ability.Trigger) *Card {
	s.T.Helper()
	c := s.Card(name)
	if c.Ability == nil {
		s.T.Fatalf("%s has no executable definition", name)
	}
	d := *c.Ability
	d.Triggers = append(append([]ability.Trigger(nil), d.Triggers...), trig)
	c.Ability = &d
	return c
}

// TargetAsks returns the DecideTarget questions in ds, in order.
func TargetAsks(ds []Decision) []Decision {
	var out []Decision
	for _, d := range ds {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	return out
}

// PicksOf turns assets into scripted picks, one answer each.
func PicksOf(as []*Asset) []Tpick {
	out := make([]Tpick, len(as))
	for i, a := range as {
		out[i] = Pick(a)
	}
	return out
}

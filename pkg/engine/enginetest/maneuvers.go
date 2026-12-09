package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"sort"
	"testing"
)

var (
	ActExhaust = ability.Cost{Kind: ability.CostExhaustSelf}
	ActKill    = ability.Cost{Kind: ability.CostKillSelf}
)

// ActAbility is one activated ability paying costs for the steps.
func ActAbility(costs []ability.Cost, ss ...ability.Step) ability.Activated {
	return ability.Activated{Costs: costs, Effect: ability.Effect{Steps: ss}}
}

// ActUnit is a 1/5 unit printing the activated abilities, and the triggers if any.
func ActUnit(name string, trigs []ability.Trigger, acts ...ability.Activated) *engine.Card {
	c := Unit(name, 1, 5, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs, Activated: acts}
	return c
}

func Activate(a *engine.Asset, i int) engine.Action {
	return engine.Action{Kind: engine.ActActivate, Player: a.Controller, Asset: a.ID, Ability: i}
}

func OffersActivate(g *engine.Game, a *engine.Asset, i int) bool {
	for _, x := range g.LegalActions() {
		if x.Kind == engine.ActActivate && x.Asset == a.ID && x.Ability == i {
			return true
		}
	}
	return false
}

func ActHQDamage(n int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: n}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}
}

func (s *Scene) SetPool(p engine.PlayerID, req, tac int) {
	s.G.Players[p].Req, s.G.Players[p].Tac = req, tac
}

func SortedCopy(xs []int) []int {
	out := append([]int{}, xs...)
	sort.Ints(out)
	return out
}

// ActNotOffered checks ability i of a is neither offered nor accepted, and that
// the rejection changes nothing the cost would have changed.
func ActNotOffered(t *testing.T, s *Scene, a *engine.Asset, i int, why string) {
	t.Helper()
	p := s.G.Players[a.Controller]
	req, tac, pile, hand := p.Req, p.Tac, len(p.Discard), len(p.Hand)
	if OffersActivate(s.G, a, i) {
		t.Errorf("%s: the ability is not offered (SVY-R36, FR-ACT-001)", why)
	}
	s.Reject(Activate(a, i))
	if !s.Alive(a) || a.Exhausted || p.Req != req || p.Tac != tac || len(p.Discard) != pile || len(p.Hand) != hand {
		t.Errorf("%s: a rejected Activate pays nothing and moves nothing: alive %v exhausted %v R%d T%d pile %d hand %d (SVY-R36)",
			why, s.Alive(a), a.Exhausted, p.Req, p.Tac, len(p.Discard), len(p.Hand))
	}
	if n := len(s.Asked(a.Controller)); n != 0 {
		t.Errorf("%s: no decision is asked, got %d (SVY-R36)", why, n)
	}
}

// KillCostUnit is a Unit costing req Requisition and tac Tactics whose printed
// additional cost is "kill an allied unit".
func KillCostUnit(name string, req, tac int) *engine.Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.ReqCost, c.TacCost = req, tac
	c.Ability = &ability.Def{ExtraCosts: []ability.Cost{{Kind: ability.CostKill, Filter: AlliedUnitFilter}}}
	return c
}

// DcDeployToReserves is player 0 deploying inst to Reserves.
func DcDeployToReserves(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves}
}

// DcAssetOf returns the battlefield asset of inst, or nil.
func DcAssetOf(g *engine.Game, inst *engine.Instance) *engine.Asset {
	for _, a := range g.Assets() {
		if a.Inst == inst {
			return a
		}
	}
	return nil
}

// ddPermission is the printed "deploy from your discard pile by killing an
// allied unit" permission.
func ddPermission() ability.Static {
	return ability.Static{
		Kind:       ability.StaticDeployPermission,
		ActiveZone: ability.ZoneDiscard,
		Costs:      []ability.Cost{{Kind: ability.CostKill, Filter: AlliedUnitFilter}},
	}
}

// DdUnit is a Reserves-only Unit costing req Requisition and tac Tactics that
// prints only the discard deploy permission.
func DdUnit(name string, req, tac int) *engine.Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.ReqCost, c.TacCost = req, tac
	c.DeployZones = []engine.Zone{engine.ZoneReserves}
	c.Ability = &ability.Def{Statics: []ability.Static{ddPermission()}}
	return c
}

// DdDeploy is player 0 deploying inst to Reserves from their discard pile.
func DdDeploy(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves, From: engine.ZoneDiscard}
}

// DdOffers counts the discard deploys of inst in LegalActions.
func DdOffers(g *engine.Game, inst *engine.Instance) int {
	n := 0
	for _, a := range g.LegalActions() {
		if a.Kind == engine.ActDeploy && a.Card == inst.ID && a.From == engine.ZoneDiscard {
			n++
		}
	}
	return n
}

// DfManeuver is a Maneuver costing req and tac whose one pile target is a unit
// card in the controller's discard pile and whose one step is OpDeployFree
// into to (ZoneAny: the card's printed zones).
func DfManeuver(req, tac int, to ability.Zone) *engine.Card {
	return Maneuver("Free Deploy", req, tac, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{
			Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}},
		Steps: []ability.Step{{Op: ability.OpDeployFree, Subject: ability.SubjectTarget, To: to}},
	})
}

func DfUnit(name string, zones ...engine.Zone) *engine.Card {
	c := Unit(name, 2, 2, ability.Keywords{})
	c.DeployZones = zones
	return c
}

// DiscardCostManeuver is maneuver(...) with the printed cost "As an
// additional cost to enact this maneuver, discard up to upTo cards."
func DiscardCostManeuver(name string, req, tac, upTo int, e ability.Effect) *engine.Card {
	c := Maneuver(name, req, tac, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostDiscard, UpTo: upTo}}
	return c
}

// HqPing is a step dealing 1 damage to the opposing Headquarters.
func HqPing() ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}
}

// PingCount counts damage events of 1 to player 1's Headquarters.
func PingCount(s *Scene) int {
	n := 0
	for _, e := range s.G.Log {
		if e.Kind == "damage" && e.Target == s.G.Players[1].HQ.ID && e.Amount == 1 {
			n++
		}
	}
	return n
}

var AlliedUnitFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}

// KcScript installs a chooser for seat 0 that records every Decision. A
// DecideTarget is answered with the option referring to target (an *Asset or
// an *Instance, by ID) and a DecidePick with the option referring to payer;
// either that is nil is timed out. A missing option is a test error.
func KcScript(s *Scene, target any, payer *engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	answer := func(d engine.Decision, ref int) engine.Answer {
		for i, o := range d.Options {
			if o.Ref == ref {
				return engine.Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("no option referring to %d among the options of %q", ref, d.Prompt)
		return engine.Answer{Timeout: true}
	}
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch {
		case d.Kind == engine.DecideTarget && target != nil:
			switch v := target.(type) {
			case *engine.Asset:
				return answer(d, v.ID)
			case *engine.Instance:
				return answer(d, v.ID)
			}
		case d.Kind == engine.DecidePick && payer != nil:
			return answer(d, payer.ID)
		}
		return engine.Answer{Timeout: true}
	})
}

var AlliedScratchFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Scratch: ability.ScratchOnly}

func KillCountManeuverOf(f ability.Filter, e ability.Effect, counts ...int) *engine.Card {
	c := Maneuver("Mass Sacrifice", 0, 0, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostKill, Filter: f, Counts: counts}}
	return c
}

func KcRefs(d engine.Decision) []int {
	var r []int
	for _, o := range d.Options {
		r = append(r, o.Ref)
	}
	return r
}

// Maneuver is a Maneuver costing req Requisition and tac Tactics whose
// definition has effect e.
func Maneuver(name string, req, tac int, e ability.Effect) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeManeuver, ReqCost: req, TacCost: tac,
		Ability: &ability.Def{Effect: e}}
}

func Steps(ss ...ability.Step) ability.Effect { return ability.Effect{Steps: ss} }

// EnactAction is player 0 enacting inst.
func EnactAction(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActEnact, Player: 0, Card: inst.ID}
}

func OffersEnact(g *engine.Game, inst *engine.Instance) bool {
	for _, a := range g.LegalActions() {
		if a.Kind == engine.ActEnact && a.Card == inst.ID {
			return true
		}
	}
	return false
}

func LastDiscard(p *engine.Player) *engine.Instance {
	if len(p.Discard) == 0 {
		return nil
	}
	return p.Discard[len(p.Discard)-1]
}

func KillChosenUnit(a ability.Allegiance) ability.Effect {
	return ability.Effect{
		Targets: []ability.Target{Tgt(a, ability.KindUnit, false)},
		Steps:   []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget}},
	}
}

// Limited is trig with MaxPerTurn n (0 means no limit).
func Limited(n int, trig ability.Trigger) ability.Trigger {
	trig.MaxPerTurn = n
	return trig
}

// Hitters puts n power-1 player-0 attackers on the battlefield.
func (s *Scene) Hitters(n int) []*engine.Asset {
	out := make([]*engine.Asset, n)
	for i := range out {
		out[i] = s.Put(0, engine.ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	}
	return out
}

var morphOpposingUnit = ability.Target{Filter: ability.Filter{
	Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}}

// MorphManeuver is a Maneuver whose first step morphs its one opposing-unit
// target, followed by the given steps.
func MorphManeuver(then ...ability.Step) *engine.Card {
	first := ability.Step{Op: ability.OpMorphScratch, Subject: ability.SubjectTarget}
	return Maneuver("Mutate", 0, 0, ability.Effect{
		Targets: []ability.Target{morphOpposingUnit},
		Steps:   append([]ability.Step{first}, then...),
	})
}

func MorphEnact(s *Scene, c *engine.Card) {
	s.T.Helper()
	s.Do(EnactAction(s.Give(0, c)))
}

// PdScript installs seat 0's chooser and records every Decision. A DecideHand
// is answered with the leading discards options; a DecideTarget with the
// options referring to targets in order, or a timeout when timeoutTargets.
func PdScript(s *Scene, discards int, timeoutTargets bool, targets ...*engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch d.Kind {
		case engine.DecideHand:
			picks := []int{}
			for i := 0; i < discards && i < len(d.Options); i++ {
				picks = append(picks, i)
			}
			return engine.Answer{Picks: picks}
		case engine.DecideTarget:
			if timeoutTargets {
				return engine.Answer{Timeout: true}
			}
			picks := []int{}
			for _, a := range targets {
				found := -1
				for i, o := range d.Options {
					if o.Ref == a.ID {
						found = i
					}
				}
				if found < 0 {
					s.T.Errorf("no option referring to asset %d among the options of %q", a.ID, d.Prompt)
				}
				picks = append(picks, found)
			}
			return engine.Answer{Picks: picks}
		}
		return engine.Answer{Timeout: true}
	})
}

// ManeuverDamage lists the Amount and Target of each damage event in the log.
func ManeuverDamage(s *Scene) (amounts, targets []int) {
	for _, e := range s.G.Log {
		if e.Kind == engine.EventDamage {
			amounts = append(amounts, e.Amount)
			targets = append(targets, e.Target)
		}
	}
	return
}

var GainControlStep = ability.Step{Op: ability.OpGainControl, Subject: ability.SubjectTarget, Target: 0}

// GainOpposing has player 0 enact a free Maneuver that gains control of one
// chosen opposing unit in the Main Theater.
func GainOpposing(s *Scene) {
	s.T.Helper()
	inst := s.Give(0, Maneuver("Take Over", 0, 0, ability.Effect{
		Targets: []ability.Target{TgtZone(ability.AllegianceOpposing, ability.KindUnit, false, ability.ZoneMainTheater)},
		Steps:   []ability.Step{GainControlStep},
	}))
	s.Do(EnactAction(inst))
}

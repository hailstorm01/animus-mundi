package engine

import (
	"animus-mundi/pkg/engine/ability"
	"sort"
	"testing"
)

var (
	actExhaust = ability.Cost{Kind: ability.CostExhaustSelf}
	actKill    = ability.Cost{Kind: ability.CostKillSelf}
)

// actAbility is one activated ability paying costs for the steps.
func actAbility(costs []ability.Cost, ss ...ability.Step) ability.Activated {
	return ability.Activated{Costs: costs, Effect: ability.Effect{Steps: ss}}
}

// actUnit is a 1/5 unit printing the activated abilities, and the triggers if any.
func actUnit(name string, trigs []ability.Trigger, acts ...ability.Activated) *Card {
	c := unit(name, 1, 5, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs, Activated: acts}
	return c
}

func activate(a *Asset, i int) Action {
	return Action{Kind: ActActivate, Player: a.Controller, Asset: a.ID, Ability: i}
}

func offersActivate(g *Game, a *Asset, i int) bool {
	for _, x := range g.LegalActions() {
		if x.Kind == ActActivate && x.Asset == a.ID && x.Ability == i {
			return true
		}
	}
	return false
}

func actHQDamage(n int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: n}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}
}

func (s *scene) setPool(p PlayerID, req, tac int) {
	s.g.Players[p].Req, s.g.Players[p].Tac = req, tac
}

func sortedCopy(xs []int) []int {
	out := append([]int{}, xs...)
	sort.Ints(out)
	return out
}

// actNotOffered checks ability i of a is neither offered nor accepted, and that
// the rejection changes nothing the cost would have changed.
func actNotOffered(t *testing.T, s *scene, a *Asset, i int, why string) {
	t.Helper()
	p := s.g.Players[a.Controller]
	req, tac, pile, hand := p.Req, p.Tac, len(p.Discard), len(p.Hand)
	if offersActivate(s.g, a, i) {
		t.Errorf("%s: the ability is not offered (SVY-R36, FR-ACT-001)", why)
	}
	s.reject(activate(a, i))
	if !s.alive(a) || a.Exhausted || p.Req != req || p.Tac != tac || len(p.Discard) != pile || len(p.Hand) != hand {
		t.Errorf("%s: a rejected Activate pays nothing and moves nothing: alive %v exhausted %v R%d T%d pile %d hand %d (SVY-R36)",
			why, s.alive(a), a.Exhausted, p.Req, p.Tac, len(p.Discard), len(p.Hand))
	}
	if n := len(s.asked(a.Controller)); n != 0 {
		t.Errorf("%s: no decision is asked, got %d (SVY-R36)", why, n)
	}
}

// killCostUnit is a Unit costing req Requisition and tac Tactics whose printed
// additional cost is "kill an allied unit".
func killCostUnit(name string, req, tac int) *Card {
	c := unit(name, 1, 1, ability.Keywords{})
	c.ReqCost, c.TacCost = req, tac
	c.Ability = &ability.Def{ExtraCosts: []ability.Cost{{Kind: ability.CostKill, Filter: alliedUnitFilter}}}
	return c
}

// dcDeployToReserves is player 0 deploying inst to Reserves.
func dcDeployToReserves(inst *Instance) Action {
	return Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves}
}

// dcAssetOf returns the battlefield asset of inst, or nil.
func dcAssetOf(g *Game, inst *Instance) *Asset {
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
		Costs:      []ability.Cost{{Kind: ability.CostKill, Filter: alliedUnitFilter}},
	}
}

// ddUnit is a Reserves-only Unit costing req Requisition and tac Tactics that
// prints only the discard deploy permission.
func ddUnit(name string, req, tac int) *Card {
	c := unit(name, 1, 1, ability.Keywords{})
	c.ReqCost, c.TacCost = req, tac
	c.DeployZones = []Zone{ZoneReserves}
	c.Ability = &ability.Def{Statics: []ability.Static{ddPermission()}}
	return c
}

// ddDeploy is player 0 deploying inst to Reserves from their discard pile.
func ddDeploy(inst *Instance) Action {
	return Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves, From: ZoneDiscard}
}

// ddOffers counts the discard deploys of inst in LegalActions.
func ddOffers(g *Game, inst *Instance) int {
	n := 0
	for _, a := range g.LegalActions() {
		if a.Kind == ActDeploy && a.Card == inst.ID && a.From == ZoneDiscard {
			n++
		}
	}
	return n
}

// dfManeuver is a Maneuver costing req and tac whose one pile target is a unit
// card in the controller's discard pile and whose one step is OpDeployFree
// into to (ZoneAny: the card's printed zones).
func dfManeuver(req, tac int, to ability.Zone) *Card {
	return maneuver("Free Deploy", req, tac, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{
			Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}},
		Steps: []ability.Step{{Op: ability.OpDeployFree, Subject: ability.SubjectTarget, To: to}},
	})
}

func dfUnit(name string, zones ...Zone) *Card {
	c := unit(name, 2, 2, ability.Keywords{})
	c.DeployZones = zones
	return c
}

// discardCostManeuver is maneuver(...) with the printed cost "As an
// additional cost to enact this maneuver, discard up to upTo cards."
func discardCostManeuver(name string, req, tac, upTo int, e ability.Effect) *Card {
	c := maneuver(name, req, tac, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostDiscard, UpTo: upTo}}
	return c
}

// hqPing is a step dealing 1 damage to the opposing Headquarters.
func hqPing() ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}
}

// pingCount counts damage events of 1 to player 1's Headquarters.
func pingCount(s *scene) int {
	n := 0
	for _, e := range s.g.Log {
		if e.Kind == "damage" && e.Target == s.g.Players[1].HQ.ID && e.Amount == 1 {
			n++
		}
	}
	return n
}

var alliedUnitFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}

// kcScript installs a chooser for seat 0 that records every Decision. A
// DecideTarget is answered with the option referring to target (an *Asset or
// an *Instance, by ID) and a DecidePick with the option referring to payer;
// either that is nil is timed out. A missing option is a test error.
func kcScript(s *scene, target any, payer *Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	answer := func(d Decision, ref int) Answer {
		for i, o := range d.Options {
			if o.Ref == ref {
				return Answer{Picks: []int{i}}
			}
		}
		s.t.Errorf("no option referring to %d among the options of %q", ref, d.Prompt)
		return Answer{Timeout: true}
	}
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch {
		case d.Kind == DecideTarget && target != nil:
			switch v := target.(type) {
			case *Asset:
				return answer(d, v.ID)
			case *Instance:
				return answer(d, v.ID)
			}
		case d.Kind == DecidePick && payer != nil:
			return answer(d, payer.ID)
		}
		return Answer{Timeout: true}
	})
}

var alliedScratchFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Scratch: ability.ScratchOnly}

func killCountManeuverOf(f ability.Filter, e ability.Effect, counts ...int) *Card {
	c := maneuver("Mass Sacrifice", 0, 0, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostKill, Filter: f, Counts: counts}}
	return c
}

func kcRefs(d Decision) []int {
	var r []int
	for _, o := range d.Options {
		r = append(r, o.Ref)
	}
	return r
}

// maneuver is a Maneuver costing req Requisition and tac Tactics whose
// definition has effect e.
func maneuver(name string, req, tac int, e ability.Effect) *Card {
	return &Card{Name: name, Type: TypeManeuver, ReqCost: req, TacCost: tac,
		Ability: &ability.Def{Effect: e}}
}

func steps(ss ...ability.Step) ability.Effect { return ability.Effect{Steps: ss} }

// enactAction is player 0 enacting inst.
func enactAction(inst *Instance) Action {
	return Action{Kind: ActEnact, Player: 0, Card: inst.ID}
}

func offersEnact(g *Game, inst *Instance) bool {
	for _, a := range g.LegalActions() {
		if a.Kind == ActEnact && a.Card == inst.ID {
			return true
		}
	}
	return false
}

func lastDiscard(p *Player) *Instance {
	if len(p.Discard) == 0 {
		return nil
	}
	return p.Discard[len(p.Discard)-1]
}

func killChosenUnit(a ability.Allegiance) ability.Effect {
	return ability.Effect{
		Targets: []ability.Target{tgt(a, ability.KindUnit, false)},
		Steps:   []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget}},
	}
}

// limited is trig with MaxPerTurn n (0 means no limit).
func limited(n int, trig ability.Trigger) ability.Trigger {
	trig.MaxPerTurn = n
	return trig
}

// hitters puts n power-1 player-0 attackers on the battlefield.
func (s *scene) hitters(n int) []*Asset {
	out := make([]*Asset, n)
	for i := range out {
		out[i] = s.put(0, ZoneMainTheater, unit("Hitter", 1, 9, ability.Keywords{}))
	}
	return out
}

var morphOpposingUnit = ability.Target{Filter: ability.Filter{
	Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}}

// morphManeuver is a Maneuver whose first step morphs its one opposing-unit
// target, followed by the given steps.
func morphManeuver(then ...ability.Step) *Card {
	first := ability.Step{Op: ability.OpMorphScratch, Subject: ability.SubjectTarget}
	return maneuver("Mutate", 0, 0, ability.Effect{
		Targets: []ability.Target{morphOpposingUnit},
		Steps:   append([]ability.Step{first}, then...),
	})
}

func morphEnact(s *scene, c *Card) {
	s.t.Helper()
	s.do(enactAction(s.give(0, c)))
}

// pdScript installs seat 0's chooser and records every Decision. A DecideHand
// is answered with the leading discards options; a DecideTarget with the
// options referring to targets in order, or a timeout when timeoutTargets.
func pdScript(s *scene, discards int, timeoutTargets bool, targets ...*Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch d.Kind {
		case DecideHand:
			picks := []int{}
			for i := 0; i < discards && i < len(d.Options); i++ {
				picks = append(picks, i)
			}
			return Answer{Picks: picks}
		case DecideTarget:
			if timeoutTargets {
				return Answer{Timeout: true}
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
					s.t.Errorf("no option referring to asset %d among the options of %q", a.ID, d.Prompt)
				}
				picks = append(picks, found)
			}
			return Answer{Picks: picks}
		}
		return Answer{Timeout: true}
	})
}

// maneuverDamage lists the Amount and Target of each damage event in the log.
func maneuverDamage(s *scene) (amounts, targets []int) {
	for _, e := range s.g.Log {
		if e.Kind == EventDamage {
			amounts = append(amounts, e.Amount)
			targets = append(targets, e.Target)
		}
	}
	return
}

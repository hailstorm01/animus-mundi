package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"sort"
	"testing"
)

var (
	// ExhaustSelfCost is the cost "exhaust this asset".
	ExhaustSelfCost = ability.Cost{Kind: ability.CostExhaustSelf}
	// KillSelfCost is the cost "kill this asset".
	KillSelfCost = ability.Cost{Kind: ability.CostKillSelf}
)

// ActivatedAbility is one activated ability paying costs for the steps.
func ActivatedAbility(costs []ability.Cost, ss ...ability.Step) ability.Activated {
	return ability.Activated{Costs: costs, Effect: ability.Effect{Steps: ss}}
}

// ActivatedUnit is a 1/5 unit printing the activated abilities, and the triggers if any.
func ActivatedUnit(name string, trigs []ability.Trigger, acts ...ability.Activated) *engine.Card {
	c := Unit(name, 1, 5, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs, Activated: acts}
	return c
}

// Activate is the action of a's controller activating ability i of a.
func Activate(a *engine.Asset, i int) engine.Action {
	return engine.Action{Kind: engine.ActActivate, Player: a.Controller, Asset: a.ID, Ability: i}
}

// OffersActivate reports whether the legal actions of g include activating ability i of a.
func OffersActivate(g *engine.Game, a *engine.Asset, i int) bool {
	for _, x := range g.LegalActions() {
		if x.Kind == engine.ActActivate && x.Asset == a.ID && x.Ability == i {
			return true
		}
	}
	return false
}

// DamageOpposingHQ is a step dealing n damage to the opposing Headquarters.
func DamageOpposingHQ(n int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: n}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}
}

// SetPool sets p's Requisition pool to req and Tactics pool to tac.
func (s *Scene) SetPool(p engine.PlayerID, req, tac int) {
	s.G.Players[p].Req, s.G.Players[p].Tac = req, tac
}

// SortedCopy returns xs in ascending order, leaving xs as it is.
func SortedCopy(xs []int) []int {
	out := append([]int{}, xs...)
	sort.Ints(out)
	return out
}

// WantAbilityNotOffered checks ability i of a is neither offered nor accepted, and that
// the rejection changes nothing the cost would have changed.
func WantAbilityNotOffered(t *testing.T, s *Scene, a *engine.Asset, i int, why string) {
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

// DeployToReservesAction is player 0 deploying inst to Reserves.
func DeployToReservesAction(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves}
}

// discardDeployPermission is the printed "deploy from your discard pile by killing an
// allied unit" permission.
func discardDeployPermission() ability.Static {
	return ability.Static{
		Kind:       ability.StaticDeployPermission,
		ActiveZone: ability.ZoneDiscard,
		Costs:      []ability.Cost{{Kind: ability.CostKill, Filter: AlliedUnitFilter}},
	}
}

// DiscardDeployUnit is a Reserves-only Unit costing req Requisition and tac Tactics that
// prints only the discard deploy permission.
func DiscardDeployUnit(name string, req, tac int) *engine.Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.ReqCost, c.TacCost = req, tac
	c.DeployZones = []engine.Zone{engine.ZoneReserves}
	c.Ability = &ability.Def{Statics: []ability.Static{discardDeployPermission()}}
	return c
}

// DeployFromDiscardAction is player 0 deploying inst to Reserves from their discard pile.
func DeployFromDiscardAction(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves, From: engine.ZoneDiscard}
}

// CountDiscardDeploys counts the discard deploys of inst in LegalActions.
func CountDiscardDeploys(g *engine.Game, inst *engine.Instance) int {
	n := 0
	for _, a := range g.LegalActions() {
		if a.Kind == engine.ActDeploy && a.Card == inst.ID && a.From == engine.ZoneDiscard {
			n++
		}
	}
	return n
}

// FreeDeployManeuver is a Maneuver costing req and tac whose one pile target is a unit
// card in the controller's discard pile and whose one step is OpDeployFree
// into to (ZoneAny: the card's printed zones).
func FreeDeployManeuver(req, tac int, to ability.Zone) *engine.Card {
	return Maneuver("Free Deploy", req, tac, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{
			Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}},
		Steps: []ability.Step{{Op: ability.OpDeployFree, Subject: ability.SubjectTarget, To: to}},
	})
}

// UnitDeployingTo is a 2/2 unit named name that may deploy only into zones.
func UnitDeployingTo(name string, zones ...engine.Zone) *engine.Card {
	c := Unit(name, 2, 2, ability.Keywords{})
	c.DeployZones = zones
	return c
}

// DiscardCostManeuver is Maneuver(name, req, tac, e) with the printed cost "As an
// additional cost to enact this maneuver, discard up to upTo cards."
func DiscardCostManeuver(name string, req, tac, upTo int, e ability.Effect) *engine.Card {
	c := Maneuver(name, req, tac, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostDiscard, UpTo: upTo}}
	return c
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

// AlliedUnitFilter matches allied units.
var AlliedUnitFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}

// ScriptTargetAndPayer installs a chooser for seat 0 that records every Decision. A
// DecideTarget is answered with the option referring to target (an *Asset or
// an *Instance, by ID) and a DecidePick with the option referring to payer;
// either that is nil is timed out. A missing option is a test error.
func ScriptTargetAndPayer(s *Scene, target any, payer *engine.Asset) {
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

// AlliedScratchFilter matches allied Scratch Company units only.
var AlliedScratchFilter = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Scratch: ability.ScratchOnly}

// KillCountManeuverOf is a Maneuver "Mass Sacrifice" costing no Requisition or Tactics, with
// effect e and the additional cost "kill units matching f", counts being the numbers of units it may kill.
func KillCountManeuverOf(f ability.Filter, e ability.Effect, counts ...int) *engine.Card {
	c := Maneuver("Mass Sacrifice", 0, 0, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostKill, Filter: f, Counts: counts}}
	return c
}

// Maneuver is a Maneuver costing req Requisition and tac Tactics whose
// definition has effect e.
func Maneuver(name string, req, tac int, e ability.Effect) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeManeuver, ReqCost: req, TacCost: tac,
		Ability: &ability.Def{Effect: e}}
}

// Steps is an effect with the steps ss and no targets.
func Steps(ss ...ability.Step) ability.Effect { return ability.Effect{Steps: ss} }

// EnactAction is player 0 enacting inst.
func EnactAction(inst *engine.Instance) engine.Action {
	return engine.Action{Kind: engine.ActEnact, Player: 0, Card: inst.ID}
}

// OffersEnact reports whether the legal actions of g include player 0 enacting inst.
func OffersEnact(g *engine.Game, inst *engine.Instance) bool {
	for _, a := range g.LegalActions() {
		if a.Kind == engine.ActEnact && a.Card == inst.ID {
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

// WantRequisitionCost fails unless inst's effective cost is wantReq Requisition and
// no Tactics.
func WantRequisitionCost(t *testing.T, s *Scene, inst *engine.Instance, wantReq int, why string) {
	t.Helper()
	req, tac := s.G.EffectiveCost(inst)
	if req != wantReq || tac != 0 {
		t.Errorf("%s: effective cost R%d T%d, want R%d T0 (FR-CST-001)", why, req, tac, wantReq)
	}
}

// LastDiscard returns the instance last put on p's discard pile, or nil if it is empty.
func LastDiscard(p *engine.Player) *engine.Instance {
	if len(p.Discard) == 0 {
		return nil
	}
	return p.Discard[len(p.Discard)-1]
}

// KillChosenUnit is an effect with one chosen unit of allegiance a and the
// step "kill the target".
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

// MorphEnact has player 0 take c into hand and enact it.
func MorphEnact(s *Scene, c *engine.Card) {
	s.T.Helper()
	s.Do(EnactAction(s.Give(0, c)))
}

// ScriptDiscardsAndTargets installs seat 0's chooser and records every Decision. A DecideHand
// is answered with the leading discards options; a DecideTarget with the
// options referring to targets in order, or a timeout when timeoutTargets.
func ScriptDiscardsAndTargets(s *Scene, discards int, timeoutTargets bool, targets ...*engine.Asset) {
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

// GainControlStep gains control of the effect's target 0.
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

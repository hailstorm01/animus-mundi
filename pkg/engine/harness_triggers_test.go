package engine

import (
	"animus-mundi/pkg/engine/ability"
	"testing"
)

func discardN(n int) ability.Step {
	return ability.Step{Op: ability.OpDiscard, Amount: ability.Value{N: n}}
}

// discardScene gives player 0 an empty hand, then the named vanilla cards in
// order (the last is the most recently added), and returns the scene and
// those instances. Player 0 then deploys a unit whose deploy trigger runs steps.
func discardScene(t *testing.T, names []string) (*scene, []*Instance) {
	t.Helper()
	s := newScene(t)
	s.g.Players[0].Hand = nil
	insts := make([]*Instance, len(names))
	for i, c := range vanilla(names...) {
		insts[i] = s.give(0, c)
	}
	return s, insts
}

func (s *scene) runDiscardSource(steps ...ability.Step) {
	s.t.Helper()
	s.deployFromHand(0, trigUnit("Source", deployTrigger(steps...)))
}

func discardNames(p *Player) []string {
	out := make([]string, len(p.Discard))
	for i, d := range p.Discard {
		out[i] = d.Card.Name
	}
	return out
}

// entersTrigger is one mandatory "When this card is put into your discard
// pile, <steps>" ability.
func entersTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookEntersDiscard, ActiveZone: ability.ZoneDiscard,
		Effect: ability.Effect{Steps: steps}}
}

// edMonk is a unit printing one enter-discard "draw 1" trigger.
func edMonk(name string) *Card {
	return mortal(name, 1, 1, entersTrigger(drawN(1)))
}

// enactAlliedStep gives player 0 an empty hand and a costless Maneuver whose
// one target is an allied unit and whose steps are st, and enacts it.
func (s *scene) enactAlliedStep(st ...ability.Step) {
	s.t.Helper()
	s.g.Players[0].Hand = nil
	m := s.give(0, maneuver("Purge", 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
		Steps:   st,
	}))
	s.do(enactAction(m))
}

func killTarget() ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}
}

// exhaustTrigger is one "Whenever this asset exhausts, <steps>" ability.
func exhaustTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookExhausted, Effect: ability.Effect{Steps: steps}}
}

// exhaustWatcher is a unit printing a "whenever this exhausts, Scratch 1" trigger.
func exhaustWatcher(name string) *Card {
	return striker(name, 1, 5, ability.Keywords{}, exhaustTrigger(scratchN(1)))
}

// logIndex is the position of the first event of the given kind in the log, or -1.
func logIndex(g *Game, kind string) int {
	for i, e := range g.Log {
		if e.Kind == kind {
			return i
		}
	}
	return -1
}

func ifdUnit(name string) *Card { return unit(name, 1, 1, ability.Keywords{}) }

func anyUnitSlot() []ability.Target {
	return []ability.Target{tgt(ability.AllegianceAny, ability.KindUnit, false)}
}

func wantDrew(t *testing.T, s *scene, top *Instance, hand, deck int, drew bool) {
	t.Helper()
	p := s.g.Players[0]
	if drew {
		if !inHand(p, top) || len(p.Hand) != hand || len(p.Deck) != deck-1 {
			t.Errorf("the IfKilled draw runs: the top card is in hand, hand %d -> %d (Maneuver left, one drawn), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
		}
		return
	}
	if inHand(p, top) || len(p.Hand) != hand-1 || len(p.Deck) != deck {
		t.Errorf("the IfKilled draw is skipped: hand %d -> %d (only the Maneuver left), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
	}
}

var (
	iydAlly   = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}
	iydEnemy  = ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	iydOneOpp = []ability.Target{{Filter: iydEnemy}}
)

// iydPick is "[kill] a unit matching f", picked as the step resolves.
func iydPick(f ability.Filter, upTo int) ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectPick, Filter: f, UpTo: upTo}
}

// iydIfDone gates a step on the step before it.
func iydIfDone(s ability.Step) ability.Step { s.IfDone = true; return s }

// iydTrigger is one deploy ability, optional ("you may") or not.
func iydTrigger(optional bool, targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Optional: optional,
		Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// iydDeploy deploys the Source from player 0's hand and returns its card.
func (s *scene) iydDeploy(trig ability.Trigger) *Card {
	s.t.Helper()
	c := trigUnit("Source", trig)
	s.deployFromHand(0, c)
	return c
}

func (s *scene) iydWantAlive(why string, as ...*Asset) {
	s.t.Helper()
	for _, a := range as {
		if !s.alive(a) {
			s.t.Errorf("%s should still be on the battlefield: %s", a, why)
		}
	}
}

// moveTrigger is one "Whenever this moves [to zone], <steps>" ability.
func moveTrigger(to ability.Zone, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookMoves, ToZone: to, Effect: ability.Effect{Steps: steps}}
}

// moveWatcher is a unit printing a "whenever this moves, Scratch 1" trigger.
func moveWatcher(name string) *Card {
	return striker(name, 1, 5, ability.Keywords{}, moveTrigger(ability.ZoneAny, scratchN(1)))
}

// pkCard is a unit card that prints only Reserves, so deploying it asks no zone.
func pkCard(name string) *Card {
	c := unit(name, 1, 1, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	return c
}

// pkScript installs seat 0's chooser and records every Decision. A DecideMode
// is answered with "kill <count>" (timed out when count is 0), a DecidePick by
// the options referring to kill (timed out when kill is empty), a DecideTarget
// by target (timed out when nil), anything else is timed out.
func pkScript(s *scene, count int, kill []*Asset, target func(Decision) Answer) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch {
		case d.Kind == DecideMode && count > 0:
			label := "kill " + string(rune('0'+count))
			for i, o := range d.Options {
				if o.Label == label {
					return Answer{Picks: []int{i}}
				}
			}
			s.t.Errorf("no option labelled %q among the options of %q", label, d.Prompt)
		case d.Kind == DecidePick && len(kill) > 0:
			var picks []int
			for _, a := range kill {
				for i, o := range d.Options {
					if o.Ref == a.ID {
						picks = append(picks, i)
					}
				}
			}
			return Answer{Picks: picks}
		case d.Kind == DecideTarget && target != nil:
			return target(d)
		}
		return Answer{Timeout: true}
	})
}

// pkPick answers a target decision with the options referring to insts, in order.
func pkPick(insts ...*Instance) func(Decision) Answer {
	return func(d Decision) Answer {
		var picks []int
		for _, in := range insts {
			for i, o := range d.Options {
				if o.Ref == in.ID {
					picks = append(picks, i)
				}
			}
		}
		return Answer{Picks: picks}
	}
}

func pkAsks(s *scene, k DecisionKind) []Decision {
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == k {
			out = append(out, d)
		}
	}
	return out
}

func pkDeployed(s *scene, c *Card) bool { return assetOf(s.g, c) != nil }

func pkAlive(s *scene, as []*Asset) int {
	n := 0
	for _, a := range as {
		if s.alive(a) {
			n++
		}
	}
	return n
}

func scratchN(n int) ability.Step {
	return ability.Step{Op: ability.OpScratch, Amount: ability.Value{N: n}}
}

func drawN(n int) ability.Step { return ability.Step{Op: ability.OpDraw, Amount: ability.Value{N: n}} }

// deployTrigger is one "When this deploys, <steps>" ability.
func deployTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Effect: ability.Effect{Steps: steps}}
}

// trigUnit is a free Reserves unit printing the given deploy triggers in order.
func trigUnit(name string, trigs ...ability.Trigger) *Card {
	c := unit(name, 1, 1, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

func vanilla(names ...string) []*Card {
	out := make([]*Card, len(names))
	for i, n := range names {
		out[i] = unit(n, 1, 1, ability.Keywords{})
	}
	return out
}

func (s *scene) deployFromHand(p PlayerID, c *Card) {
	s.t.Helper()
	inst := s.give(p, c)
	s.do(Action{Kind: ActDeploy, Player: p, Card: inst.ID, Zone: ZoneReserves})
}

func inHand(p *Player, inst *Instance) bool {
	for _, h := range p.Hand {
		if h == inst {
			return true
		}
	}
	return false
}

// scratched reports whether inst is one of p's face-down Scratch Companies.
func scratched(p *Player, inst *Instance) bool {
	for _, a := range p.Reserves {
		if a.FaceDown && a.Inst == inst {
			return true
		}
	}
	return false
}

func faceDownCount(p *Player) int {
	n := 0
	for _, a := range p.Reserves {
		if a.FaceDown {
			n++
		}
	}
	return n
}

// startTrigger is one "At the start of <whose> turn, <effect>" ability.
func startTrigger(turn ability.TurnOwner, e ability.Effect) ability.Trigger {
	return ability.Trigger{Hook: ability.HookTurnStart, Turn: turn, Effect: e}
}

// startSteps is a start-of-turn trigger with no targets.
func startSteps(turn ability.TurnOwner, steps ...ability.Step) ability.Trigger {
	return startTrigger(turn, ability.Effect{Steps: steps})
}

// startStructure is a structure printing the given triggers in order.
func startStructure(name string, trigs ...ability.Trigger) *Card {
	c := structure(name, 1, 9, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

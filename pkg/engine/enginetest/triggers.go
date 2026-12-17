package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"testing"
)

// DiscardN is the step "discard n cards".
func DiscardN(n int) ability.Step {
	return ability.Step{Op: ability.OpDiscard, Amount: ability.Value{N: n}}
}

// DiscardScene gives player 0 an empty hand, then the named vanilla cards in
// order (the last is the most recently added), and returns the scene and
// those instances.
func DiscardScene(t *testing.T, names []string) (*Scene, []*engine.Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	insts := make([]*engine.Instance, len(names))
	for i, c := range Vanilla(names...) {
		insts[i] = s.Give(0, c)
	}
	return s, insts
}

// RunDiscardSource has player 0 deploy a unit "Source" to Reserves whose deploy
// trigger runs steps.
func (s *Scene) RunDiscardSource(steps ...ability.Step) {
	s.T.Helper()
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(steps...)))
}

// DiscardNames returns the card names in p's discard pile, in pile order.
func DiscardNames(p *engine.Player) []string {
	out := make([]string, len(p.Discard))
	for i, d := range p.Discard {
		out[i] = d.Card.Name
	}
	return out
}

// EntersTrigger is one mandatory "When this card is put into your discard
// pile, <steps>" ability.
func EntersTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookEntersDiscard, ActiveZone: ability.ZoneDiscard,
		Effect: ability.Effect{Steps: steps}}
}

// DrawOnDiscardUnit is a unit printing one enter-discard "draw 1" trigger.
func DrawOnDiscardUnit(name string) *engine.Card {
	return Mortal(name, 1, 1, EntersTrigger(DrawN(1)))
}

// EnactAlliedStep gives player 0 an empty hand and a costless Maneuver whose
// one target is an allied unit and whose steps are st, and enacts it.
func (s *Scene) EnactAlliedStep(st ...ability.Step) {
	s.T.Helper()
	s.G.Players[0].Hand = nil
	m := s.Give(0, Maneuver("Purge", 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
		Steps:   st,
	}))
	s.Do(EnactAction(m))
}

// KillTarget is the step "kill chosen target 0".
func KillTarget() ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}
}

// ExhaustTrigger is one "Whenever this asset exhausts, <steps>" ability.
func ExhaustTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookExhausted, Effect: ability.Effect{Steps: steps}}
}

// ExhaustWatcher is a unit printing a "whenever this exhausts, Scratch 1" trigger.
func ExhaustWatcher(name string) *engine.Card {
	return Striker(name, 1, 5, ability.Keywords{}, ExhaustTrigger(ScratchN(1)))
}

// LogIndex is the position of the first event of the given kind in the log, or -1.
func LogIndex(g *engine.Game, kind string) int {
	for i, e := range g.Log {
		if e.Kind == kind {
			return i
		}
	}
	return -1
}

// VanillaUnit is a 1/1 unit named name with no keywords or abilities.
func VanillaUnit(name string) *engine.Card { return Unit(name, 1, 1, ability.Keywords{}) }

// AnyUnitSlot is one chosen-target slot for a unit of either side, in any zone.
func AnyUnitSlot() []ability.Target {
	return []ability.Target{Tgt(ability.AllegianceAny, ability.KindUnit, false)}
}

// WantDrew fails unless the draw gated on a kill, "IfKilled", ran when drew is set
// and was skipped otherwise. hand and deck are player 0's hand and deck sizes
// before the Maneuver was played and top is the deck's top card then: a draw takes
// top into hand and the deck shrinks by one, and a skip leaves only the Maneuver
// gone from hand.
func WantDrew(t *testing.T, s *Scene, top *engine.Instance, hand, deck int, drew bool) {
	t.Helper()
	p := s.G.Players[0]
	if drew {
		if !InHand(p, top) || len(p.Hand) != hand || len(p.Deck) != deck-1 {
			t.Errorf("the IfKilled draw runs: the top card is in hand, hand %d -> %d (Maneuver left, one drawn), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
		}
		return
	}
	if InHand(p, top) || len(p.Hand) != hand-1 || len(p.Deck) != deck {
		t.Errorf("the IfKilled draw is skipped: hand %d -> %d (only the Maneuver left), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
	}
}

// OneOpposingUnit is one chosen opposing unit, as an effect's targets.
var OneOpposingUnit = []ability.Target{{Filter: OpposingUnit}}

// KillPicked is "[kill] a unit matching f", picked as the step resolves.
func KillPicked(f ability.Filter, upTo int) ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectPick, Filter: f, UpTo: upTo}
}

// IfYouDo is step s, run only if the step before it did something ("if you do").
func IfYouDo(s ability.Step) ability.Step { s.IfDone = true; return s }

// DeployTriggerWith is one "When this deploys, [you may] <steps>" ability with
// optional ("you may") and chosen targets. DeployTrigger takes neither, and
// TargetTrigger takes targets but is never optional.
func DeployTriggerWith(optional bool, targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Optional: optional,
		Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// DeploySource gives player 0 a unit "Source" printing trig, deploys it to
// Reserves and returns its card.
func (s *Scene) DeploySource(trig ability.Trigger) *engine.Card {
	s.T.Helper()
	c := TrigUnit("Source", trig)
	s.DeployFromHand(0, c)
	return c
}

// WantAlive fails for each of as that is not on the battlefield; why names the case.
func (s *Scene) WantAlive(why string, as ...*engine.Asset) {
	s.T.Helper()
	for _, a := range as {
		if !s.Alive(a) {
			s.T.Errorf("%s should still be on the battlefield: %s", a, why)
		}
	}
}

// MoveTrigger is one "Whenever this moves [to zone], <steps>" ability.
func MoveTrigger(to ability.Zone, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookMoves, ToZone: to, Effect: ability.Effect{Steps: steps}}
}

// MoveWatcher is a unit printing a "whenever this moves, Scratch 1" trigger.
func MoveWatcher(name string) *engine.Card {
	return Striker(name, 1, 5, ability.Keywords{}, MoveTrigger(ability.ZoneAny, ScratchN(1)))
}

// ReservesUnit is a unit card that prints only Reserves, so deploying it asks no zone.
func ReservesUnit(name string) *engine.Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.DeployZones = []engine.Zone{engine.ZoneReserves}
	return c
}

// ScriptKillCount installs seat 0's chooser and records every Decision. A DecideMode
// is answered with "kill <count>" (timed out when count is 0), a DecidePick by
// the options referring to kill (timed out when kill is empty), a DecideTarget
// by target (timed out when nil), anything else is timed out.
func ScriptKillCount(s *Scene, count int, kill []*engine.Asset, target func(engine.Decision) engine.Answer) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch {
		case d.Kind == engine.DecideMode && count > 0:
			label := "kill " + string(rune('0'+count))
			for i, o := range d.Options {
				if o.Label == label {
					return engine.Answer{Picks: []int{i}}
				}
			}
			s.T.Errorf("no option labelled %q among the options of %q", label, d.Prompt)
		case d.Kind == engine.DecidePick && len(kill) > 0:
			var picks []int
			for _, a := range kill {
				for i, o := range d.Options {
					if o.Ref == a.ID {
						picks = append(picks, i)
					}
				}
			}
			return engine.Answer{Picks: picks}
		case d.Kind == engine.DecideTarget && target != nil:
			return target(d)
		}
		return engine.Answer{Timeout: true}
	})
}

// PickInstances answers a target decision with the options referring to insts, in order.
func PickInstances(insts ...*engine.Instance) func(engine.Decision) engine.Answer {
	return func(d engine.Decision) engine.Answer {
		var picks []int
		for _, in := range insts {
			for i, o := range d.Options {
				if o.Ref == in.ID {
					picks = append(picks, i)
				}
			}
		}
		return engine.Answer{Picks: picks}
	}
}

// IsDeployed reports whether c is on the battlefield.
func IsDeployed(s *Scene, c *engine.Card) bool { return AssetOf(s.G, c) != nil }

// CountAlive counts the assets of as still on the battlefield.
func CountAlive(s *Scene, as []*engine.Asset) int {
	n := 0
	for _, a := range as {
		if s.Alive(a) {
			n++
		}
	}
	return n
}

// ScratchN is the step "Deploy Scratch Company n times".
func ScratchN(n int) ability.Step {
	return ability.Step{Op: ability.OpScratch, Amount: ability.Value{N: n}}
}

// DrawN is the step "draw n cards".
func DrawN(n int) ability.Step { return ability.Step{Op: ability.OpDraw, Amount: ability.Value{N: n}} }

// DeployTrigger is one "When this deploys, <steps>" ability, mandatory and with
// no targets. TargetTrigger adds chosen targets and DeployTriggerWith also adds
// "you may".
func DeployTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Effect: ability.Effect{Steps: steps}}
}

// TrigUnit is a free Reserves unit printing the given deploy triggers in order.
func TrigUnit(name string, trigs ...ability.Trigger) *engine.Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.DeployZones = []engine.Zone{engine.ZoneReserves}
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// Vanilla returns a VanillaUnit for each of names, in order.
func Vanilla(names ...string) []*engine.Card {
	out := make([]*engine.Card, len(names))
	for i, n := range names {
		out[i] = Unit(n, 1, 1, ability.Keywords{})
	}
	return out
}

// DeployFromHand gives p the card c and declares its deploy into Reserves.
func (s *Scene) DeployFromHand(p engine.PlayerID, c *engine.Card) {
	s.T.Helper()
	inst := s.Give(p, c)
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: p, Card: inst.ID, Zone: engine.ZoneReserves})
}

// InHand reports whether inst is in p's hand.
func InHand(p *engine.Player, inst *engine.Instance) bool {
	for _, h := range p.Hand {
		if h == inst {
			return true
		}
	}
	return false
}

// Scratched reports whether inst is one of p's face-down Scratch Companies.
func Scratched(p *engine.Player, inst *engine.Instance) bool {
	for _, a := range p.Reserves {
		if a.FaceDown && a.Inst == inst {
			return true
		}
	}
	return false
}

// FaceDownCount counts p's face-down assets in Reserves, its Scratch Companies.
func FaceDownCount(p *engine.Player) int {
	n := 0
	for _, a := range p.Reserves {
		if a.FaceDown {
			n++
		}
	}
	return n
}

// StartTrigger is one "At the start of <whose> turn, <effect>" ability.
func StartTrigger(turn ability.TurnOwner, e ability.Effect) ability.Trigger {
	return ability.Trigger{Hook: ability.HookTurnStart, Turn: turn, Effect: e}
}

// StartSteps is a start-of-turn trigger with no targets.
func StartSteps(turn ability.TurnOwner, steps ...ability.Step) ability.Trigger {
	return StartTrigger(turn, ability.Effect{Steps: steps})
}

// StartStructure is a structure printing the given triggers in order.
func StartStructure(name string, trigs ...ability.Trigger) *engine.Card {
	c := Structure(name, 1, 9, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// WatchTrigger is one "Whenever an opposing unit attacks, <steps>" ability.
func WatchTrigger(optional bool, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Watches: true, Watch: OpposingUnit, Optional: optional,
		Effect: ability.Effect{Steps: steps}}
}

// KillWatched is the step "kill the watched asset".
func KillWatched() ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectWatched}
}

// WatcherStructure is a structure printing the given triggers.
func WatcherStructure(name string, trigs ...ability.Trigger) *engine.Card {
	c := Structure(name, 0, 5, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

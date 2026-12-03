package engine

import (
	"animus-mundi/pkg/engine/ability"
	"slices"
	"strings"
	"testing"
)

// midStack installs a chooser for seat 0 that runs mutate when it is asked the
// "you may" question, then says yes. It orders simultaneous triggers as listed,
// and picks target (if set) for any target question.
func (s *scene) midStack(mutate func(), target *Asset) {
	s.t.Helper()
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		switch d.Kind {
		case DecideOptional:
			mutate()
			return yes
		case DecideOrder:
			picks := make([]int, len(d.Options))
			for i := range picks {
				picks[i] = i
			}
			return Answer{Picks: picks}
		case DecideTarget:
			if target != nil {
				for i, o := range d.Options {
					if o.Ref == target.ID {
						return Answer{Picks: []int{i}}
					}
				}
			}
		}
		s.t.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	})
}

func mayDraw() ability.Trigger { return attackTrig(true, nil, drawN(1)) }

// attackTrigger is one "Whenever this unit attacks, <steps>" ability.
func attackTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Effect: ability.Effect{Steps: steps}}
}

// striker is a unit with the given keywords printing the given triggers.
func striker(name string, power, health int, kw ability.Keywords, trigs ...ability.Trigger) *Card {
	c := unit(name, power, health, kw)
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// foes puts n player 1 units in the Main Theater and returns them.
func (s *scene) foes(n int) []*Asset {
	var out []*Asset
	for i := 0; i < n; i++ {
		out = append(out, s.put(1, ZoneMainTheater, unit("Foe", 0, 5, ability.Keywords{})))
	}
	return out
}

// horrorUnit is a Horror unit printing Resistant r.
func horrorUnit(name string, power, health, r int) *Card {
	c := unit(name, power, health, ability.Keywords{Resistant: r})
	c.Subtypes = []string{"Horror"}
	return c
}

func (s *scene) wantResistant(a *Asset, want int, why string) {
	s.t.Helper()
	if got := s.g.Keywords(a).Resistant; got != want {
		s.t.Errorf("%s Resistant = %d, want %d (%s)", a, got, want, why)
	}
}

// auraStatic is a Layer 4 power aura with filter f and power n.
func auraStatic(f ability.Filter, n int) ability.Static {
	return ability.Static{Kind: ability.StaticAura, Filter: f, Power: n}
}

// auraUnit is a unit printing one power aura.
func auraUnit(name string, power, health int, f ability.Filter, n int) *Card {
	c := unit(name, power, health, ability.Keywords{})
	c.Ability = &ability.Def{Statics: []ability.Static{auraStatic(f, n)}}
	return c
}

// otherAlliedSame is "other allied assets in the same zone".
var otherAlliedSame = ability.Filter{Allegiance: ability.AllegianceAllied, Other: true, ZoneRef: ability.ZoneRefSame}

func (s *scene) wantPower(a *Asset, want int, why string) {
	s.t.Helper()
	if got := s.g.Power(a); got != want {
		s.t.Errorf("%s power = %d, want %d (%s)", a, got, want, why)
	}
}

// combatKillTrigger is one "Whenever this attacks and kills, <steps>" ability.
func combatKillTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookCombatKill, Effect: ability.Effect{Steps: steps}}
}

// corneredCard is a unit that prints the given triggers and, while its
// controller is Cornered, the keywords c.
func corneredCard(name string, power, health int, c ability.WhileCornered, trigs ...ability.Trigger) *Card {
	card := unit(name, power, health, ability.Keywords{})
	card.Ability = &ability.Def{Triggers: trigs, Cornered: c}
	return card
}

// damageEvent returns the damage event whose target is a.
func damageEvent(t *testing.T, s *scene, a *Asset) Event {
	t.Helper()
	for _, e := range eventsOfKind(s.g.Log, EventDamage) {
		if e.Target == a.ID {
			return e
		}
	}
	t.Fatalf("no damage event targeting %s", a)
	return Event{}
}

// modifyTarget is "chosen <slot> gets +n power until end of turn".
func modifyTarget(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpModifyStat, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// targetedAttack is one "Whenever this unit attacks" ability with chosen targets.
func targetedAttack(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// killedTrigger is one "When this is killed, <steps>" ability.
func killedTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookKilled, Effect: ability.Effect{Steps: steps}}
}

// mortal is a unit printing the given death triggers in order.
func mortal(name string, power, health int, trigs ...ability.Trigger) *Card {
	c := unit(name, power, health, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// powerFor is "chosen unit gets n power" lasting until.
func powerFor(n int, until ability.Duration) ability.Step {
	return ability.Step{Op: ability.OpModifyStat, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: 0, Until: until}
}

// enactOn has player 0 enact a free Maneuver whose one chosen unit of the given
// allegiance gets step. Each scene holds exactly one such unit, so the choice is forced.
func enactOn(s *scene, a ability.Allegiance, step ability.Step) {
	s.t.Helper()
	inst := s.give(0, maneuver("Temporary", 0, 0, ability.Effect{
		Targets: []ability.Target{tgt(a, ability.KindUnit, false)},
		Steps:   []ability.Step{step},
	}))
	s.do(enactAction(inst))
}

func wantPower(t *testing.T, s *scene, a *Asset, want int, when string) {
	t.Helper()
	if got := s.g.Power(a); got != want {
		t.Errorf("%s: power %d, want %d (FR-LAY-003)", when, got, want)
	}
}

func paSorted(xs []int) []int {
	out := slices.Clone(xs)
	slices.Sort(out)
	return out
}

// paTargetAsk returns the one DecideTarget decision asked of seat 0.
func paTargetAsk(t *testing.T, s *scene) Decision {
	t.Helper()
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	if len(out) != 1 {
		t.Fatalf("expected exactly one target question, got %d (%v)", len(out), kindsOf(s.asked(0)))
	}
	return out[0]
}

// powerStep is "deal damage equal to its power to chosen <slot>".
func powerStep(slot int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourcePower},
		Subject: ability.SubjectTarget, Target: slot}
}

// allStep is "<op> n to all assets matching f".
func allStep(op ability.Op, n int, f ability.Filter) ability.Step {
	return ability.Step{Op: op, Amount: ability.Value{N: n}, Subject: ability.SubjectAll, Filter: f}
}

func allDamage(n int, f ability.Filter) ability.Step { return allStep(ability.OpDealDamage, n, f) }

// noFormatErrors fails if any event Detail shows a fmt failure such as "%!s(<nil>)".
func noFormatErrors(t *testing.T, g *Game) {
	t.Helper()
	for _, e := range g.Log {
		if strings.Contains(e.Detail, "%!") {
			t.Errorf("event %d (%s) Detail contains a formatting failure: %q", e.Seq, e.Kind, e.Detail)
		}
	}
}

// nonCombatDamage returns the non-combat damage events of the log.
func nonCombatDamage(log []Event) []Event {
	var out []Event
	for _, e := range damageEvents(log) {
		if !e.Combat {
			out = append(out, e)
		}
	}
	return out
}

func damageTo(log []Event, target *Asset) []Event {
	var out []Event
	for _, e := range nonCombatDamage(log) {
		if e.Target == target.ID {
			out = append(out, e)
		}
	}
	return out
}

// sweeper deploys a free Reserves unit for player p whose deploy trigger is the
// given step, on a board with one entity of each kind per side. It returns the
// source's asset (nil if the step destroyed it) and its card.
func sweeper(t *testing.T, p PlayerID, step ability.Step) (*scene, tboard, *Asset, *Card) {
	t.Helper()
	s := newScene(t)
	b := s.targetBoard()
	s.script(0)
	s.script(1)
	c := trigUnit("Sweeper", targetTrigger(nil, step))
	s.deployFromHand(p, c)
	return s, b, assetOf(s.g, c), c
}

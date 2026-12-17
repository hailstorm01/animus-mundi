package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"strings"
	"testing"
)

// MidStack installs a chooser for seat 0 that runs mutate when it is asked the
// "you may" question, then says yes. It orders simultaneous triggers as listed,
// and picks target (if set and offered) for any target question. Any other
// decision is a test error and times out.
func (s *Scene) MidStack(mutate func(), target *engine.Asset) {
	s.T.Helper()
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		switch d.Kind {
		case engine.DecideOptional:
			mutate()
			return Yes
		case engine.DecideOrder:
			picks := make([]int, len(d.Options))
			for i := range picks {
				picks[i] = i
			}
			return engine.Answer{Picks: picks}
		case engine.DecideTarget:
			if target != nil {
				for i, o := range d.Options {
					if o.Ref == target.ID {
						return engine.Answer{Picks: []int{i}}
					}
				}
			}
		}
		s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return engine.Answer{Timeout: true}
	})
}

// MayDraw is the ability "Whenever this unit attacks, you may draw a card".
func MayDraw() ability.Trigger { return AttackTrig(true, nil, DrawN(1)) }

// AttackTrigger is one "Whenever this unit attacks, <steps>" ability, mandatory
// and with no targets. TargetedAttack adds chosen targets and AttackTrig also
// adds "you may".
func AttackTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Effect: ability.Effect{Steps: steps}}
}

// Striker is a unit with the given keywords printing the given triggers.
func Striker(name string, power, health int, kw ability.Keywords, trigs ...ability.Trigger) *engine.Card {
	c := Unit(name, power, health, kw)
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// Foes puts n player 1 units in the Main Theater and returns them.
func (s *Scene) Foes(n int) []*engine.Asset {
	var out []*engine.Asset
	for i := 0; i < n; i++ {
		out = append(out, s.Put(1, engine.ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{})))
	}
	return out
}

// HorrorUnit is a Horror unit printing Resistant r.
func HorrorUnit(name string, power, health, r int) *engine.Card {
	c := Unit(name, power, health, ability.Keywords{Resistant: r})
	c.Subtypes = []string{"Horror"}
	return c
}

// AlliedHorrorSame is "allied Horror units in the same zone".
var AlliedHorrorSame = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Subtypes: []string{"Horror"}, ZoneRef: ability.ZoneRefSame}

// ResistAuraHorror is a Horror unit printing "allied Horror units in the same
// zone have Resistant n" (the filter includes the source).
func ResistAuraHorror(name string, power, health, n int) *engine.Card {
	c := HorrorUnit(name, power, health, 0)
	c.Ability = &ability.Def{Statics: []ability.Static{{Kind: ability.StaticAura, Filter: AlliedHorrorSame, Keywords: ability.Keywords{Resistant: n}}}}
	return c
}

// WantResistant fails unless a's Resistant is want; why is in the failure message.
func (s *Scene) WantResistant(a *engine.Asset, want int, why string) {
	s.T.Helper()
	if got := s.G.Keywords(a).Resistant; got != want {
		s.T.Errorf("%s Resistant = %d, want %d (%s)", a, got, want, why)
	}
}

// AuraStatic is a Layer 4 power aura with filter f and power n.
func AuraStatic(f ability.Filter, n int) ability.Static {
	return ability.Static{Kind: ability.StaticAura, Filter: f, Power: n}
}

// AuraUnit is a unit printing one power aura.
func AuraUnit(name string, power, health int, f ability.Filter, n int) *engine.Card {
	c := Unit(name, power, health, ability.Keywords{})
	c.Ability = &ability.Def{Statics: []ability.Static{AuraStatic(f, n)}}
	return c
}

// OtherAlliedSame is "other allied assets in the same zone".
var OtherAlliedSame = ability.Filter{Allegiance: ability.AllegianceAllied, Other: true, ZoneRef: ability.ZoneRefSame}

// WantPower fails unless a's power is want; why is in the failure message.
func (s *Scene) WantPower(a *engine.Asset, want int, why string) {
	s.T.Helper()
	if got := s.G.Power(a); got != want {
		s.T.Errorf("%s power = %d, want %d (%s)", a, got, want, why)
	}
}

// CombatKillTrigger is one "Whenever this attacks and kills, <steps>" ability.
func CombatKillTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookCombatKill, Effect: ability.Effect{Steps: steps}}
}

// CorneredCard is a unit that prints the given triggers and, while its
// controller is Cornered, the keywords c.
func CorneredCard(name string, power, health int, c ability.WhileCornered, trigs ...ability.Trigger) *engine.Card {
	card := Unit(name, power, health, ability.Keywords{})
	card.Ability = &ability.Def{Triggers: trigs, Cornered: c}
	return card
}

// DamageEvent returns the damage event whose target is a.
func DamageEvent(t *testing.T, s *Scene, a *engine.Asset) engine.Event {
	t.Helper()
	for _, e := range EventsOfKind(s.G.Log, engine.EventDamage) {
		if e.Target == a.ID {
			return e
		}
	}
	t.Fatalf("no damage event targeting %s", a)
	return engine.Event{}
}

// ModifyTarget is "chosen <slot> gets +n power until end of turn".
func ModifyTarget(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpModifyStat, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// TargetedAttack is one "Whenever this unit attacks, <steps>" ability with chosen
// targets, mandatory. AttackTrigger takes no targets and AttackTrig also takes
// "you may".
func TargetedAttack(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// KilledTrigger is one "When this is killed, <steps>" ability.
func KilledTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookKilled, Effect: ability.Effect{Steps: steps}}
}

// Mortal is a unit printing the given death triggers in order.
func Mortal(name string, power, health int, trigs ...ability.Trigger) *engine.Card {
	c := Unit(name, power, health, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// PowerFor is "chosen unit gets n power" lasting until.
func PowerFor(n int, until ability.Duration) ability.Step {
	return ability.Step{Op: ability.OpModifyStat, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: 0, Until: until}
}

// EnactOn has player 0 enact a free Maneuver whose one chosen unit of the given
// allegiance gets step. Each scene holds exactly one such unit, so the choice is forced.
func EnactOn(s *Scene, a ability.Allegiance, step ability.Step) {
	s.T.Helper()
	inst := s.Give(0, Maneuver("Temporary", 0, 0, ability.Effect{
		Targets: []ability.Target{Tgt(a, ability.KindUnit, false)},
		Steps:   []ability.Step{step},
	}))
	s.Do(EnactAction(inst))
}

// PowerStep is "deal damage equal to its power to chosen <slot>".
func PowerStep(slot int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourcePower},
		Subject: ability.SubjectTarget, Target: slot}
}

// AllStep is "<op> n to all assets matching f".
func AllStep(op ability.Op, n int, f ability.Filter) ability.Step {
	return ability.Step{Op: op, Amount: ability.Value{N: n}, Subject: ability.SubjectAll, Filter: f}
}

// AllDamage is the step "deal n damage to all assets matching f".
func AllDamage(n int, f ability.Filter) ability.Step { return AllStep(ability.OpDealDamage, n, f) }

// NoFormatErrors fails if any event Detail shows a fmt failure such as "%!s(<nil>)".
func NoFormatErrors(t *testing.T, g *engine.Game) {
	t.Helper()
	for _, e := range g.Log {
		if strings.Contains(e.Detail, "%!") {
			t.Errorf("event %d (%s) Detail contains a formatting failure: %q", e.Seq, e.Kind, e.Detail)
		}
	}
}

// NonCombatDamage returns the non-combat damage events of the log.
func NonCombatDamage(log []engine.Event) []engine.Event {
	var out []engine.Event
	for _, e := range DamageEvents(log) {
		if !e.Combat {
			out = append(out, e)
		}
	}
	return out
}

// DamageTo returns the non-combat damage events of log whose target is target.
func DamageTo(log []engine.Event, target *engine.Asset) []engine.Event {
	var out []engine.Event
	for _, e := range NonCombatDamage(log) {
		if e.Target == target.ID {
			out = append(out, e)
		}
	}
	return out
}

// Sweeper deploys a free Reserves unit for player p whose deploy trigger is the
// given step, with no targets, on the TargetBoard of a NewScene. Neither seat is
// given any answers, so a question asked of either is a test error. It returns
// the scene, the board, the source's asset (nil if the step destroyed it) and
// its card.
func Sweeper(t *testing.T, p engine.PlayerID, step ability.Step) (*Scene, TargetBoard, *engine.Asset, *engine.Card) {
	t.Helper()
	s := NewScene(t)
	b := s.TargetBoard()
	s.Script(0)
	s.Script(1)
	c := TrigUnit("Sweeper", TargetTrigger(nil, step))
	s.DeployFromHand(p, c)
	return s, b, AssetOf(s.G, c), c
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

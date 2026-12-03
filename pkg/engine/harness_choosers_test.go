package engine

import (
	"animus-mundi/pkg/engine/ability"
	"testing"
)

type modalBoard struct {
	s              *scene
	e1, e2, a1, a2 *Asset
}

func newModalBoard(t *testing.T) *modalBoard {
	t.Helper()
	s := newScene(t)
	return &modalBoard{
		s:  s,
		e1: s.put(1, ZoneMainTheater, unit("E1", 0, 5, ability.Keywords{})),
		e2: s.put(1, ZoneMainTheater, unit("E2", 0, 30, ability.Keywords{})),
		a1: s.put(0, ZoneMainTheater, unit("A1", 0, 30, ability.Keywords{})),
		a2: s.put(0, ZoneMainTheater, unit("A2", 0, 30, ability.Keywords{})),
	}
}

// mode is one mode: its own chosen targets and steps. The slices have spare
// capacity so that appending onto them would show (see the Def test).
func mode(targets []ability.Target, steps ...ability.Step) ability.Effect {
	return ability.Effect{
		Targets: append(make([]ability.Target, 0, 4), targets...),
		Steps:   append(make([]ability.Step, 0, 4), steps...),
	}
}

func modalTrigger(optional bool, n int, modes ...ability.Effect) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Optional: optional,
		Effect: ability.Effect{Modes: modes, ChooseN: n}}
}

func hitMode() ability.Effect {
	return mode([]ability.Target{tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, dmgTo(3, 0))
}

func armorMode() ability.Effect {
	return mode([]ability.Target{tgt(ability.AllegianceAllied, ability.KindUnit, true)}, armorStep(2, 0))
}

// hitArmorTrigger is "When this deploys, choose one: hit mode, armor mode".
func hitArmorTrigger() ability.Trigger { return modalTrigger(false, 1, hitMode(), armorMode()) }

func modeRecords(g *Game) []DecisionRecord {
	var out []DecisionRecord
	for _, e := range eventsOfKind(g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == DecideMode.String() {
			out = append(out, *e.Decision)
		}
	}
	return out
}

func placeCount(g *Game) int { return len(eventsOfKind(g.Log, "place")) }

// scriptModal installs a chooser for seat p: DecideOrder gets order, the
// DecideOptionals in turn get opts, the DecideModes in turn get modes (picks are
// option indexes) and the DecideTargets in turn get tgts (by asset). It records
// every Decision, and returns the number of place events logged when each was
// asked.
func (s *scene) scriptModal(p PlayerID, order []int, opts, modes []Answer, tgts ...tpick) *[]int {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[p] = nil
	placesAtAsk := []int{}
	nOpt, nMode, nTgt := 0, 0, 0
	s.fx.SetChooser(p, func(g *Game, d Decision) Answer {
		s.asks[p] = append(s.asks[p], d)
		placesAtAsk = append(placesAtAsk, placeCount(g))
		switch d.Kind {
		case DecideOrder:
			return Answer{Picks: order}
		case DecideOptional:
			if nOpt >= len(opts) {
				s.t.Errorf("asked a further 'you may' question past the end of the plan: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			nOpt++
			return opts[nOpt-1]
		case DecideMode:
			if nMode >= len(modes) {
				s.t.Errorf("asked a further mode question past the end of the plan: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			nMode++
			return modes[nMode-1]
		case DecideTarget:
			if nTgt >= len(tgts) {
				s.t.Errorf("asked a further target question past the end of the plan: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			tp := tgts[nTgt]
			nTgt++
			if tp.timeout {
				return Answer{Timeout: true}
			}
			picks := []int{}
			for _, w := range tp.assets {
				found := false
				for i, o := range d.Options {
					if o.Ref == w.ID {
						picks = append(picks, i)
						found = true
						break
					}
				}
				if !found {
					s.t.Errorf("wanted asset %s is not among the options of %q", w, d.Prompt)
					return Answer{Timeout: true}
				}
			}
			return Answer{Picks: picks}
		}
		s.t.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	})
	return &placesAtAsk
}

func labels(d Decision) []string {
	out := make([]string, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Label
	}
	return out
}

func modeAnswer(picks ...int) Answer { return Answer{Picks: picks} }

// arena is the board of every scene. Assets that can be chosen, besides the two
// Headquarters: Hero, Dummy, E1 (health 5), E2 and A1 (Hero's ally).
type arena struct {
	s                       *scene
	hero, dummy, e1, e2, a1 *Asset
}

func newArena(t *testing.T, heroPower int, trigs ...ability.Trigger) *arena {
	t.Helper()
	s := newScene(t)
	a := &arena{s: s}
	a.hero = s.put(0, ZoneMainTheater, striker("Hero", heroPower, 30, ability.Keywords{}, trigs...))
	a.dummy = s.put(1, ZoneMainTheater, unit("Dummy", 0, 30, ability.Keywords{}))
	a.e1 = s.put(1, ZoneMainTheater, unit("E1", 0, 5, ability.Keywords{}))
	a.e2 = s.put(1, ZoneMainTheater, unit("E2", 0, 30, ability.Keywords{}))
	a.a1 = s.put(0, ZoneMainTheater, unit("A1", 0, 30, ability.Keywords{}))
	return a
}

func (a *arena) hq(p PlayerID) *Asset { return a.s.g.Players[p].HQ }

func (a *arena) attack() { a.s.do(a.s.attack(a.hero, a.dummy)) }

// attackTrig is one "Whenever this unit attacks, [you may] <steps>" ability.
func attackTrig(optional bool, targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Optional: optional,
		Effect: ability.Effect{Targets: targets, Steps: steps}}
}

func upTo(n int, f ability.Filter) ability.Target { return ability.Target{Filter: f, UpTo: n} }

var (
	opposingUnit = ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	otherAsset   = ability.Filter{Other: true}
	yes          = Answer{Picks: []int{0}}
	no           = Answer{Picks: []int{}}
)

// tpick is a scripted answer to one DecideTarget or DecidePick: the assets to
// pick, by asset, or a timeout. The same asset listed twice is a repeated pick.
type tpick struct {
	assets  []*Asset
	timeout bool
}

func pick(assets ...*Asset) tpick { return tpick{assets: assets} }

var timeoutPick = tpick{timeout: true}

// scriptPlan installs a chooser for seat p that answers every DecideOrder with
// order, the DecideOptionals in turn with opts and the DecideTargets and
// DecidePicks in turn with tgts (by asset), targets and picks sharing the one
// queue in the order they are asked. It records every Decision and reports a
// decision asked past the end of its plan.
func (s *scene) scriptPlan(p PlayerID, order []int, opts []Answer, tgts ...tpick) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[p] = nil
	nOpt, nTgt := 0, 0
	s.fx.SetChooser(p, func(_ *Game, d Decision) Answer {
		s.asks[p] = append(s.asks[p], d)
		switch d.Kind {
		case DecideOrder:
			return Answer{Picks: order}
		case DecideOptional:
			if nOpt >= len(opts) {
				s.t.Errorf("player %d is asked a further 'you may' question past the end of its plan: %q", p, d.Prompt)
				return Answer{Timeout: true}
			}
			nOpt++
			return opts[nOpt-1]
		case DecideTarget, DecidePick:
			if nTgt >= len(tgts) {
				s.t.Errorf("player %d is asked a further target question past the end of its plan: %q", p, d.Prompt)
				return Answer{Timeout: true}
			}
			tp := tgts[nTgt]
			nTgt++
			if tp.timeout {
				return Answer{Timeout: true}
			}
			picks := []int{}
			for _, w := range tp.assets {
				found := false
				for i, o := range d.Options {
					if o.Ref == w.ID {
						picks = append(picks, i)
						found = true
						break
					}
				}
				if !found {
					s.t.Errorf("wanted asset %s is not among the options of %q", w, d.Prompt)
					return Answer{Timeout: true}
				}
			}
			return Answer{Picks: picks}
		}
		s.t.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	})
}

func kindsOf(ds []Decision) []DecisionKind {
	out := make([]DecisionKind, len(ds))
	for i, d := range ds {
		out[i] = d.Kind
	}
	return out
}

// placesFrom counts the place events whose Source is a. The attack itself is one.
func placesFrom(g *Game, a *Asset) int {
	n := 0
	for _, e := range eventsOfKind(g.Log, "place") {
		if e.Source == a.ID {
			n++
		}
	}
	return n
}

// dealt is the damage committed to a by non-combat damage events.
func dealt(g *Game, a *Asset) (events, total int) {
	for _, e := range damageTo(g.Log, a) {
		events++
		total += e.Amount
	}
	return
}

func wantDealt(t *testing.T, g *Game, a *Asset, wantEvents, wantTotal int, why string) {
	t.Helper()
	if n, sum := dealt(g, a); n != wantEvents || sum != wantTotal {
		t.Errorf("%s: %d non-combat damage events totalling %d, want %d events totalling %d (%s)", a, n, sum, wantEvents, wantTotal, why)
	}
}

func wantNoNonCombatDamage(t *testing.T, g *Game, why string) {
	t.Helper()
	if ev := nonCombatDamage(g.Log); len(ev) != 0 {
		t.Errorf("no damage is dealt, got %d non-combat damage events (%s)", len(ev), why)
	}
}

func wantNoInvalid(t *testing.T, g *Game) {
	t.Helper()
	if n := len(invalidLogs(g)); n != 0 {
		t.Errorf("no invalid-answer event is logged, got %d", n)
	}
}

package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"testing"
)

type ModalBoard struct {
	S              *Scene
	E1, E2, A1, A2 *engine.Asset
}

func NewModalBoard(t *testing.T) *ModalBoard {
	t.Helper()
	s := NewScene(t)
	return &ModalBoard{
		S:  s,
		E1: s.Put(1, engine.ZoneMainTheater, Unit("E1", 0, 5, ability.Keywords{})),
		E2: s.Put(1, engine.ZoneMainTheater, Unit("E2", 0, 30, ability.Keywords{})),
		A1: s.Put(0, engine.ZoneMainTheater, Unit("A1", 0, 30, ability.Keywords{})),
		A2: s.Put(0, engine.ZoneMainTheater, Unit("A2", 0, 30, ability.Keywords{})),
	}
}

// Mode is one mode: its own chosen targets and steps. The slices have spare
// capacity so that appending onto them would show (see the Def test).
func Mode(targets []ability.Target, steps ...ability.Step) ability.Effect {
	return ability.Effect{
		Targets: append(make([]ability.Target, 0, 4), targets...),
		Steps:   append(make([]ability.Step, 0, 4), steps...),
	}
}

func ModalTrigger(optional bool, n int, modes ...ability.Effect) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Optional: optional,
		Effect: ability.Effect{Modes: modes, ChooseN: n}}
}

func HitMode() ability.Effect {
	return Mode([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
}

func ArmorMode() ability.Effect {
	return Mode([]ability.Target{Tgt(ability.AllegianceAllied, ability.KindUnit, true)}, ArmorStep(2, 0))
}

// HitArmorTrigger is "When this deploys, choose one: hit mode, armor mode".
func HitArmorTrigger() ability.Trigger { return ModalTrigger(false, 1, HitMode(), ArmorMode()) }

func ModeRecords(g *engine.Game) []engine.DecisionRecord {
	var out []engine.DecisionRecord
	for _, e := range EventsOfKind(g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == engine.DecideMode.String() {
			out = append(out, *e.Decision)
		}
	}
	return out
}

func PlaceCount(g *engine.Game) int { return len(EventsOfKind(g.Log, "place")) }

// ScriptModal installs a chooser for seat p: DecideOrder gets order, the
// DecideOptionals in turn get opts, the DecideModes in turn get modes (picks are
// option indexes) and the DecideTargets in turn get tgts (by asset). It records
// every Decision, and returns the number of place events logged when each was
// asked.
func (s *Scene) ScriptModal(p engine.PlayerID, order []int, opts, modes []engine.Answer, tgts ...Tpick) *[]int {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[p] = nil
	placesAtAsk := []int{}
	nOpt, nMode, nTgt := 0, 0, 0
	s.Fx.SetChooser(p, func(g *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[p] = append(s.Asks[p], d)
		placesAtAsk = append(placesAtAsk, PlaceCount(g))
		switch d.Kind {
		case engine.DecideOrder:
			return engine.Answer{Picks: order}
		case engine.DecideOptional:
			if nOpt >= len(opts) {
				s.T.Errorf("asked a further 'you may' question past the end of the plan: %q", d.Prompt)
				return engine.Answer{Timeout: true}
			}
			nOpt++
			return opts[nOpt-1]
		case engine.DecideMode:
			if nMode >= len(modes) {
				s.T.Errorf("asked a further mode question past the end of the plan: %q", d.Prompt)
				return engine.Answer{Timeout: true}
			}
			nMode++
			return modes[nMode-1]
		case engine.DecideTarget:
			if nTgt >= len(tgts) {
				s.T.Errorf("asked a further target question past the end of the plan: %q", d.Prompt)
				return engine.Answer{Timeout: true}
			}
			tp := tgts[nTgt]
			nTgt++
			if tp.timeout {
				return engine.Answer{Timeout: true}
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
					s.T.Errorf("wanted asset %s is not among the options of %q", w, d.Prompt)
					return engine.Answer{Timeout: true}
				}
			}
			return engine.Answer{Picks: picks}
		}
		s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return engine.Answer{Timeout: true}
	})
	return &placesAtAsk
}

func Labels(d engine.Decision) []string {
	out := make([]string, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Label
	}
	return out
}

func ModeAnswer(picks ...int) engine.Answer { return engine.Answer{Picks: picks} }

// Arena is the board of every scene. Assets that can be chosen, besides the two
// Headquarters: Hero, Dummy, E1 (health 5), E2 and A1 (Hero's ally).
type Arena struct {
	S                       *Scene
	Hero, Dummy, E1, E2, A1 *engine.Asset
}

func NewArena(t *testing.T, heroPower int, trigs ...ability.Trigger) *Arena {
	t.Helper()
	s := NewScene(t)
	a := &Arena{S: s}
	a.Hero = s.Put(0, engine.ZoneMainTheater, Striker("Hero", heroPower, 30, ability.Keywords{}, trigs...))
	a.Dummy = s.Put(1, engine.ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	a.E1 = s.Put(1, engine.ZoneMainTheater, Unit("E1", 0, 5, ability.Keywords{}))
	a.E2 = s.Put(1, engine.ZoneMainTheater, Unit("E2", 0, 30, ability.Keywords{}))
	a.A1 = s.Put(0, engine.ZoneMainTheater, Unit("A1", 0, 30, ability.Keywords{}))
	return a
}

func (a *Arena) Hq(p engine.PlayerID) *engine.Asset { return a.S.G.Players[p].HQ }

func (a *Arena) Attack() { a.S.Do(a.S.Attack(a.Hero, a.Dummy)) }

// AttackTrig is one "Whenever this unit attacks, [you may] <steps>" ability.
func AttackTrig(optional bool, targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Optional: optional,
		Effect: ability.Effect{Targets: targets, Steps: steps}}
}

func UpTo(n int, f ability.Filter) ability.Target { return ability.Target{Filter: f, UpTo: n} }

var (
	OpposingUnit = ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	OtherAsset   = ability.Filter{Other: true}
	Yes          = engine.Answer{Picks: []int{0}}
	No           = engine.Answer{Picks: []int{}}
)

// Tpick is a scripted answer to one DecideTarget or DecidePick: the assets to
// pick, by asset, or a timeout. The same asset listed twice is a repeated pick.
type Tpick struct {
	assets  []*engine.Asset
	timeout bool
}

func Pick(assets ...*engine.Asset) Tpick { return Tpick{assets: assets} }

var TimeoutPick = Tpick{timeout: true}

// ScriptPlan installs a chooser for seat p that answers every DecideOrder with
// order, the DecideOptionals in turn with opts and the DecideTargets and
// DecidePicks in turn with tgts (by asset), targets and picks sharing the one
// queue in the order they are asked. It records every Decision and reports a
// decision asked past the end of its plan.
func (s *Scene) ScriptPlan(p engine.PlayerID, order []int, opts []engine.Answer, tgts ...Tpick) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[p] = nil
	nOpt, nTgt := 0, 0
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[p] = append(s.Asks[p], d)
		switch d.Kind {
		case engine.DecideOrder:
			return engine.Answer{Picks: order}
		case engine.DecideOptional:
			if nOpt >= len(opts) {
				s.T.Errorf("player %d is asked a further 'you may' question past the end of its plan: %q", p, d.Prompt)
				return engine.Answer{Timeout: true}
			}
			nOpt++
			return opts[nOpt-1]
		case engine.DecideTarget, engine.DecidePick:
			if nTgt >= len(tgts) {
				s.T.Errorf("player %d is asked a further target question past the end of its plan: %q", p, d.Prompt)
				return engine.Answer{Timeout: true}
			}
			tp := tgts[nTgt]
			nTgt++
			if tp.timeout {
				return engine.Answer{Timeout: true}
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
					s.T.Errorf("wanted asset %s is not among the options of %q", w, d.Prompt)
					return engine.Answer{Timeout: true}
				}
			}
			return engine.Answer{Picks: picks}
		}
		s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
		return engine.Answer{Timeout: true}
	})
}

func KindsOf(ds []engine.Decision) []engine.DecisionKind {
	out := make([]engine.DecisionKind, len(ds))
	for i, d := range ds {
		out[i] = d.Kind
	}
	return out
}

// PlacesFrom counts the place events whose Source is a. The attack itself is one.
func PlacesFrom(g *engine.Game, a *engine.Asset) int {
	n := 0
	for _, e := range EventsOfKind(g.Log, "place") {
		if e.Source == a.ID {
			n++
		}
	}
	return n
}

// Dealt is the damage committed to a by non-combat damage events.
func Dealt(g *engine.Game, a *engine.Asset) (events, total int) {
	for _, e := range DamageTo(g.Log, a) {
		events++
		total += e.Amount
	}
	return
}

func WantDealt(t *testing.T, g *engine.Game, a *engine.Asset, wantEvents, wantTotal int, why string) {
	t.Helper()
	if n, sum := Dealt(g, a); n != wantEvents || sum != wantTotal {
		t.Errorf("%s: %d non-combat damage events totalling %d, want %d events totalling %d (%s)", a, n, sum, wantEvents, wantTotal, why)
	}
}

func WantNoNonCombatDamage(t *testing.T, g *engine.Game, why string) {
	t.Helper()
	if ev := NonCombatDamage(g.Log); len(ev) != 0 {
		t.Errorf("no damage is dealt, got %d non-combat damage events (%s)", len(ev), why)
	}
}

func WantNoInvalid(t *testing.T, g *engine.Game) {
	t.Helper()
	if n := len(InvalidLogs(g)); n != 0 {
		t.Errorf("no invalid-answer event is logged, got %d", n)
	}
}

// PtOpt is one option of a partition: a card (Ref) into a part.
func PtOpt(label string, ref, part int) engine.Option {
	return engine.Option{Label: label, Ref: ref, Part: part}
}

// PtD is decision D: three cards, parts First {1,1}, Second {0,1}, Rest {1,2}.
func PtD() engine.Decision {
	return engine.Decision{
		Player: 0, Kind: engine.DecideLook, Prompt: "partition D", Hidden: true, Min: 3, Max: 3,
		Parts: []engine.Part{{Label: "First", Min: 1, Max: 1}, {Label: "Second", Min: 0, Max: 1}, {Label: "Rest", Min: 1, Max: 2}},
		Options: []engine.Option{
			PtOpt("1 first", 1, 0), PtOpt("1 second", 1, 1), PtOpt("1 rest", 1, 2),
			PtOpt("2 first (zone a)", 2, 0), PtOpt("2 first (zone b)", 2, 0), PtOpt("2 rest", 2, 2),
			PtOpt("3 second", 3, 1), PtOpt("3 rest", 3, 2),
		},
	}
}

func OrderDecision(n int) engine.Decision {
	return engine.Decision{Player: 0, Kind: engine.DecideOrder, Prompt: "order", Options: Opts(n), Min: n, Max: n}
}

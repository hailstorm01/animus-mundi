package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"testing"
)

// ModalBoard is a NewScene with player 1's units E1 (0/5) and E2 (0/30) and
// player 0's units A1 and A2 (both 0/30), all in the Main Theater.
type ModalBoard struct {
	S              *Scene
	E1, E2, A1, A2 *engine.Asset
}

// NewModalBoard builds the ModalBoard.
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

// ModalTrigger is one deploy ability "choose n of modes", with optional ("you may").
func ModalTrigger(optional bool, n int, modes ...ability.Effect) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Optional: optional,
		Effect: ability.Effect{Modes: modes, ChooseN: n}}
}

// HitMode is the mode "deal 3 damage to chosen opposing unit".
func HitMode() ability.Effect {
	return Mode([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
}

// ArmorMode is the mode "chosen allied non-Scratch unit gains 2 armor".
func ArmorMode() ability.Effect {
	return Mode([]ability.Target{Tgt(ability.AllegianceAllied, ability.KindUnit, true)}, ArmorStep(2, 0))
}

// HitArmorTrigger is "When this deploys, choose one: hit mode, armor mode".
func HitArmorTrigger() ability.Trigger { return ModalTrigger(false, 1, HitMode(), ArmorMode()) }

// ModeRecords returns the logged records of the DecideMode decisions, in order.
func ModeRecords(g *engine.Game) []engine.DecisionRecord {
	var out []engine.DecisionRecord
	for _, e := range EventsOfKind(g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == engine.DecideMode.String() {
			out = append(out, *e.Decision)
		}
	}
	return out
}

// PlaceCount counts the place events in g's log.
func PlaceCount(g *engine.Game) int { return len(EventsOfKind(g.Log, "place")) }

// ScriptModal installs a chooser for seat p: DecideOrder gets order, the
// DecideOptionals in turn get opts, the DecideModes in turn get modes (picks are
// option indexes) and the DecideTargets in turn get tgts (by asset). It records
// every Decision, and returns the number of place events logged when each was
// asked.
func (s *Scene) ScriptModal(p engine.PlayerID, order []int, opts, modes []engine.Answer, tgts ...AssetPick) *[]int {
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

// Labels returns the option labels of d, in option order.
func Labels(d engine.Decision) []string {
	out := make([]string, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Label
	}
	return out
}

// ModeAnswer is the answer picking the options at the indexes picks.
func ModeAnswer(picks ...int) engine.Answer { return engine.Answer{Picks: picks} }

// Arena is the board NewArena builds, all in the Main Theater. Besides the two
// Headquarters: player 0's Hero (the attacker) and its ally A1, and player 1's
// Dummy, E1 (health 5) and E2.
type Arena struct {
	S                       *Scene
	Hero, Dummy, E1, E2, A1 *engine.Asset
}

// NewArena builds an Arena of a NewScene, giving Hero power heroPower, 30 health
// and the triggers trigs.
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

// Hq returns p's Headquarters asset.
func (a *Arena) Hq(p engine.PlayerID) *engine.Asset { return a.S.G.Players[p].HQ }

// Attack has Hero attack Dummy.
func (a *Arena) Attack() { a.S.Do(a.S.Attack(a.Hero, a.Dummy)) }

// AttackTrig is one "Whenever this unit attacks, [you may] <steps>" ability with
// optional ("you may") and chosen targets. AttackTrigger takes neither, and
// TargetedAttack takes targets but is never optional.
func AttackTrig(optional bool, targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAttacks, Optional: optional,
		Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// UpTo is a chosen-target slot for up to n assets matching f.
func UpTo(n int, f ability.Filter) ability.Target { return ability.Target{Filter: f, UpTo: n} }

var (
	// OpposingUnit matches an opposing unit.
	OpposingUnit = ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	// OtherAsset matches any asset other than the source.
	OtherAsset = ability.Filter{Other: true}
	// Yes answers a "you may" question with its first option, accepting it.
	Yes = engine.Answer{Picks: []int{0}}
	// No answers with no pick, declining a "you may" question.
	No = engine.Answer{Picks: []int{}}
)

// AssetPick is a scripted answer to one DecideTarget or DecidePick: the assets to
// pick, by asset, or a timeout. The same asset listed twice is a repeated pick.
type AssetPick struct {
	assets  []*engine.Asset
	timeout bool
}

// Pick is an AssetPick of the given assets, which may list one twice.
func Pick(assets ...*engine.Asset) AssetPick { return AssetPick{assets: assets} }

// TimeoutPick is an AssetPick that times the question out.
var TimeoutPick = AssetPick{timeout: true}

// ScriptPlan installs a chooser for seat p that answers every DecideOrder with
// order, the DecideOptionals in turn with opts and the DecideTargets and
// DecidePicks in turn with tgts (by asset), targets and picks sharing the one
// queue in the order they are asked. It records every Decision and reports a
// decision asked past the end of its plan.
func (s *Scene) ScriptPlan(p engine.PlayerID, order []int, opts []engine.Answer, tgts ...AssetPick) {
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

// KindsOf returns the kinds of ds, in order.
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

// WantDealt fails unless Dealt(g, a) is wantEvents non-combat damage events totalling
// wantTotal; why is in the failure message.
func WantDealt(t *testing.T, g *engine.Game, a *engine.Asset, wantEvents, wantTotal int, why string) {
	t.Helper()
	if n, sum := Dealt(g, a); n != wantEvents || sum != wantTotal {
		t.Errorf("%s: %d non-combat damage events totalling %d, want %d events totalling %d (%s)", a, n, sum, wantEvents, wantTotal, why)
	}
}

// WantNoNonCombatDamage fails if g's log holds a non-combat damage event; why is in
// the failure message.
func WantNoNonCombatDamage(t *testing.T, g *engine.Game, why string) {
	t.Helper()
	if ev := NonCombatDamage(g.Log); len(ev) != 0 {
		t.Errorf("no damage is dealt, got %d non-combat damage events (%s)", len(ev), why)
	}
}

// WantNoInvalid fails if g's log holds an invalid-answer event.
func WantNoInvalid(t *testing.T, g *engine.Game) {
	t.Helper()
	if n := len(InvalidLogs(g)); n != 0 {
		t.Errorf("no invalid-answer event is logged, got %d", n)
	}
}

// PartOption is one option of a partition: a card (Ref) into a part.
func PartOption(label string, ref, part int) engine.Option {
	return engine.Option{Label: label, Ref: ref, Part: part}
}

// PartitionDecision is player 0's hidden DecideLook of three cards into the
// parts First (exactly 1), Second (0 to 1) and Rest (1 to 2). Its eight options
// put card 1 in each part, card 2 in First (in either of two zones) or Rest, and
// card 3 in Second or Rest.
func PartitionDecision() engine.Decision {
	return engine.Decision{
		Player: 0, Kind: engine.DecideLook, Prompt: "partition D", Hidden: true, Min: 3, Max: 3,
		Parts: []engine.Part{{Label: "First", Min: 1, Max: 1}, {Label: "Second", Min: 0, Max: 1}, {Label: "Rest", Min: 1, Max: 2}},
		Options: []engine.Option{
			PartOption("1 first", 1, 0), PartOption("1 second", 1, 1), PartOption("1 rest", 1, 2),
			PartOption("2 first (zone a)", 2, 0), PartOption("2 first (zone b)", 2, 0), PartOption("2 rest", 2, 2),
			PartOption("3 second", 3, 1), PartOption("3 rest", 3, 2),
		},
	}
}

// OrderDecision is player 0's DecideOrder decision of n options (Opts(n)), all to be
// ordered.
func OrderDecision(n int) engine.Decision {
	return engine.Decision{Player: 0, Kind: engine.DecideOrder, Prompt: "order", Options: Opts(n), Min: n, Max: n}
}

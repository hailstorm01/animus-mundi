package engine

import (
	"animus-mundi/pkg/engine/ability"
	"reflect"
	"sort"
	"testing"
)

// anotherEffect is the non-modal "another" effect.
func anotherEffect() ability.Effect {
	e := dealerMode()
	e.Targets[1].Another = 1
	return e
}

// mdChooser installs a recording chooser for seat p: each DecideTarget takes the
// option whose Ref is the next of targets, each DecideZone takes the next of
// zones, and any other decision times out. It returns the decisions asked.
func (s *scene) mdChooser(p PlayerID, targets []int, zones []Answer) *[]Decision {
	asked := &[]Decision{}
	ti, zi := 0, 0
	s.fx.SetChooser(p, func(_ *Game, d Decision) Answer {
		*asked = append(*asked, d)
		switch d.Kind {
		case DecideTarget:
			if ti >= len(targets) {
				s.t.Errorf("asked a target past the script: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			ti++
			for i, o := range d.Options {
				if o.Ref == targets[ti-1] {
					return Answer{Picks: []int{i}}
				}
			}
			s.t.Errorf("target %d is not offered: %q", targets[ti-1], d.Prompt)
			return Answer{Timeout: true}
		case DecideZone:
			if zi >= len(zones) {
				s.t.Errorf("asked a zone past the script: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			zi++
			return zones[zi-1]
		}
		return Answer{Timeout: true}
	})
	return asked
}

var (
	mdReserves = Answer{Picks: []int{0}}
	mdMain     = Answer{Picks: []int{1}}
)

// moveStep is "move <subject> to z" (one OpMoveZone step).
func moveStep(subj ability.Subject, slot int, f ability.Filter, z ability.Zone) ability.Step {
	return ability.Step{Op: ability.OpMoveZone, Subject: subj, Target: slot, Filter: f, To: z}
}

var (
	mzAlliedUnits = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}
	mzAllAssets   = ability.Filter{}
)

// choosesAssets installs a chooser for seat p that answers every decision by
// picking the options whose Ref is one of ids, in option order, and times out
// when none matches.
func (s *scene) choosesAssets(p PlayerID, ids ...int) {
	s.fx.SetChooser(p, func(_ *Game, d Decision) Answer {
		var picks []int
		for i, o := range d.Options {
			for _, id := range ids {
				if o.Ref == id {
					picks = append(picks, i)
				}
			}
		}
		if len(picks) == 0 {
			return Answer{Timeout: true}
		}
		return Answer{Picks: picks}
	})
}

// enactFree gives player 0 a free Maneuver with effect e and enacts it.
func (s *scene) enactFree(e ability.Effect) {
	s.t.Helper()
	inst := s.give(0, maneuver("Mover", 0, 0, e))
	s.do(enactAction(inst))
}

// optionalAsks counts the "you may" questions in ds.
func optionalAsks(ds []Decision) int { return countKind(ds, DecideOptional) }

// targetAsks returns the DecideTarget questions in ds, in order.
func targetAsks(ds []Decision) []Decision {
	var out []Decision
	for _, d := range ds {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	return out
}

// picksOf turns assets into scripted picks, one answer each.
func picksOf(as []*Asset) []tpick {
	out := make([]tpick, len(as))
	for i, a := range as {
		out[i] = pick(a)
	}
	return out
}

// runPool scripts player 0's answers, leaves player 1 unscripted-but-recording
// (it must never be asked), and runs to the start of player 0's next turn.
func (s *scene) runPool(answers ...Answer) (from int) {
	s.script(0, answers...)
	s.script(1)
	from = len(s.g.Log)
	s.endTurn()
	s.endTurn()
	return from
}

func picksAsked(s *scene) []Decision {
	var out []Decision
	for _, p := range []PlayerID{0, 1} {
		for _, d := range s.asked(p) {
			if d.Kind == DecidePick {
				out = append(out, d)
			}
		}
	}
	return out
}

var rlEnemyTarget = []ability.Target{{Filter: iydEnemy}}

func rlStep(op ability.Op, subject ability.Subject, bottom bool) ability.Step {
	return ability.Step{Op: op, Subject: subject, Bottom: bottom}
}

// declareThen declares a, runs between (standing in for Step 2 triggers), then
// resolves the stack.
func (s *scene) declareThen(a Action, between func()) {
	s.t.Helper()
	if err := s.g.check(a); err != nil {
		s.t.Fatal(err)
	}
	s.g.declareAttack(a)
	between()
	s.g.resolveStack()
}

// tgt is one "chosen" slot with the given conjunction filter.
func tgt(a ability.Allegiance, k ability.Kinds, nonScratch bool) ability.Target {
	f := ability.Filter{Allegiance: a, Kinds: k}
	if nonScratch {
		f.Scratch = ability.ScratchExcluded
	}
	return ability.Target{Filter: f}
}

// dmgTo is "deal n damage to chosen <slot>".
func dmgTo(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// targetTrigger is one "When this deploys, <steps>" ability with chosen targets.
func targetTrigger(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// assetOf finds the battlefield asset whose card is c.
func assetOf(g *Game, c *Card) *Asset {
	for _, a := range g.Assets() {
		if a.Inst.Card == c {
			return a
		}
	}
	return nil
}

func refs(d Decision) []int {
	out := make([]int, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Ref
	}
	sort.Ints(out)
	return out
}

func ids(as ...*Asset) []int {
	out := make([]int, len(as))
	for i, a := range as {
		out[i] = a.ID
	}
	sort.Ints(out)
	return out
}

// wantOptions checks that d offers exactly the given assets, in any order
// (refs and ids both sort).
func wantOptions(t *testing.T, d Decision, what string, want ...*Asset) {
	t.Helper()
	if got, w := refs(d), ids(want...); !reflect.DeepEqual(got, w) {
		t.Errorf("%s: options got %v, want %v", what, got, w)
	}
}

// totalDamage is the damage on every asset still on the battlefield.
func totalDamage(g *Game) int {
	n := 0
	for _, a := range g.Assets() {
		n += a.Damage
	}
	return n
}

// scriptRefs installs a chooser for seat p that answers DecideOrder with
// order and each DecideTarget by picking the option that refers to the next
// wanted asset. It records every Decision like scene.script.
func (s *scene) scriptRefs(p PlayerID, order []int, want ...*Asset) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[p] = nil
	next := 0
	s.fx.SetChooser(p, func(_ *Game, d Decision) Answer {
		s.asks[p] = append(s.asks[p], d)
		if d.Kind == DecideOrder {
			return Answer{Picks: order}
		}
		if next >= len(want) {
			s.t.Errorf("player %d chooser asked for a target past the end of its script: %q", p, d.Prompt)
			return Answer{Timeout: true}
		}
		w := want[next]
		next++
		for i, o := range d.Options {
			if o.Ref == w.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.t.Errorf("wanted asset %d is not among the options of %q", w.ID, d.Prompt)
		return Answer{Timeout: true}
	})
}

// tboard is one entity of each kind for each player (besides the Headquarters).
type tboard struct{ u0, s0, c0, u1, s1, c1 *Asset }

func (s *scene) targetBoard() tboard {
	return tboard{
		u0: s.put(0, ZoneMainTheater, unit("Ally Unit", 1, 5, ability.Keywords{})),
		s0: s.put(0, ZoneMainTheater, structure("Ally Structure", 0, 5, ability.Keywords{})),
		c0: s.putScratch(0),
		u1: s.put(1, ZoneMainTheater, unit("Enemy Unit", 1, 5, ability.Keywords{})),
		s1: s.put(1, ZoneMainTheater, structure("Enemy Structure", 0, 5, ability.Keywords{})),
		c1: s.putScratch(1),
	}
}

// deployTargeter deploys a free Reserves unit with one deploy trigger of the
// given targets and steps, and returns the new asset.
func (s *scene) deployTargeter(p PlayerID, targets []ability.Target, steps ...ability.Step) *Asset {
	s.t.Helper()
	c := trigUnit("Source", targetTrigger(targets, steps...))
	s.deployFromHand(p, c)
	return assetOf(s.g, c)
}

// tzField is the cast of one scene: a watcher (player 0) and one other unit in
// each of the four battlefield zones that matter.
type tzField struct {
	s            *scene
	w            *Asset
	main0, main1 *Asset
	res0, res1   *Asset
}

func tzScene(t *testing.T, watcher *Card, watcherZone Zone) *tzField {
	t.Helper()
	s := newScene(t)
	f := &tzField{s: s}
	f.w = s.put(0, watcherZone, watcher)
	f.main0 = s.put(0, ZoneMainTheater, unit("Main0", 1, 5, ability.Keywords{}))
	f.main1 = s.put(1, ZoneMainTheater, unit("Main1", 1, 5, ability.Keywords{}))
	f.res0 = s.put(0, ZoneReserves, unit("Res0", 1, 5, ability.Keywords{}))
	f.res1 = s.put(1, ZoneReserves, unit("Res1", 1, 5, ability.Keywords{}))
	return f
}

// tzScript installs a chooser for seat 0 that records every Decision, picks
// the first option whose Ref is in ids on a target question (a timeout when
// none matches), and times out on anything else.
func tzScript(s *scene, ids ...int) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		if d.Kind == DecideTarget {
			for i, o := range d.Options {
				for _, id := range ids {
					if o.Ref == id {
						return Answer{Picks: []int{i}}
					}
				}
			}
		}
		return Answer{Timeout: true}
	})
}

// tzOffered returns the sorted asset IDs offered by the first decision of the
// given kind seat 0 was asked, and whether there was one.
func tzOffered(s *scene, kind DecisionKind) ([]int, bool) {
	for _, d := range s.asked(0) {
		if d.Kind == kind {
			var ids []int
			for _, o := range d.Options {
				ids = append(ids, o.Ref)
			}
			sort.Ints(ids)
			return ids, true
		}
	}
	return nil, false
}

func tzWantOffered(t *testing.T, s *scene, kind DecisionKind, why string, want ...*Asset) {
	t.Helper()
	got, ok := tzOffered(s, kind)
	if !ok {
		t.Fatalf("%s: no %v decision was put to player 0", why, kind)
	}
	var ids []int
	for _, a := range want {
		ids = append(ids, a.ID)
	}
	sort.Ints(ids)
	if len(got) != len(ids) {
		t.Errorf("%s: offered asset IDs %v, want exactly %v", why, got, ids)
		return
	}
	for i := range ids {
		if got[i] != ids[i] {
			t.Errorf("%s: offered asset IDs %v, want exactly %v", why, got, ids)
			return
		}
	}
}

func tzWantArmor(t *testing.T, a *Asset, want int, why string) {
	t.Helper()
	if a.Armor != want {
		t.Errorf("%s: %s armor = %d, want %d", why, a, a.Armor, want)
	}
}

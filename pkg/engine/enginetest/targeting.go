package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"reflect"
	"slices"
	"sort"
	"testing"
)

// AnotherEffect is the non-modal "another" effect.
func AnotherEffect() ability.Effect {
	e := DealerMode()
	e.Targets[1].Another = 1
	return e
}

// ScriptTargetsAndZones installs a recording chooser for seat p: each DecideTarget takes the
// option whose Ref is the next of targets, each DecideZone takes the next of
// zones, and any other decision times out. It returns the decisions asked.
func (s *Scene) ScriptTargetsAndZones(p engine.PlayerID, targets []int, zones []engine.Answer) *[]engine.Decision {
	asked := &[]engine.Decision{}
	ti, zi := 0, 0
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		*asked = append(*asked, d)
		switch d.Kind {
		case engine.DecideTarget:
			if ti >= len(targets) {
				s.T.Errorf("asked a target past the script: %q", d.Prompt)
				return engine.Answer{Timeout: true}
			}
			ti++
			for i, o := range d.Options {
				if o.Ref == targets[ti-1] {
					return engine.Answer{Picks: []int{i}}
				}
			}
			s.T.Errorf("target %d is not offered: %q", targets[ti-1], d.Prompt)
			return engine.Answer{Timeout: true}
		case engine.DecideZone:
			if zi >= len(zones) {
				s.T.Errorf("asked a zone past the script: %q", d.Prompt)
				return engine.Answer{Timeout: true}
			}
			zi++
			return zones[zi-1]
		}
		return engine.Answer{Timeout: true}
	})
	return asked
}

// Answers to a DecideZone question, whose options list Reserves first.
var (
	// ChooseReserves picks the first option, Reserves.
	ChooseReserves = engine.Answer{Picks: []int{0}}
	// ChooseMainTheater picks the second option, the Main Theater.
	ChooseMainTheater = engine.Answer{Picks: []int{1}}
)

// MoveStep is "move <subject> to z" (one OpMoveZone step).
func MoveStep(subj ability.Subject, slot int, f ability.Filter, z ability.Zone) ability.Step {
	return ability.Step{Op: ability.OpMoveZone, Subject: subj, Target: slot, Filter: f, To: z}
}

// AnyAsset is the filter with no criteria, matching every asset.
var AnyAsset = ability.Filter{}

// ChoosesAssets installs a chooser for seat p that answers every decision by
// picking the options whose Ref is one of ids, in option order, and times out
// when none matches.
func (s *Scene) ChoosesAssets(p engine.PlayerID, ids ...int) {
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		var picks []int
		for i, o := range d.Options {
			for _, id := range ids {
				if o.Ref == id {
					picks = append(picks, i)
				}
			}
		}
		if len(picks) == 0 {
			return engine.Answer{Timeout: true}
		}
		return engine.Answer{Picks: picks}
	})
}

// EnactFree gives player 0 a free Maneuver with effect e and enacts it.
func (s *Scene) EnactFree(e ability.Effect) {
	s.T.Helper()
	inst := s.Give(0, Maneuver("Mover", 0, 0, e))
	s.Do(EnactAction(inst))
}

// OptionalAsks counts the "you may" questions in ds.
func OptionalAsks(ds []engine.Decision) int { return CountKind(ds, engine.DecideOptional) }

// RunPool scripts player 0's answers, leaves player 1 unscripted-but-recording
// (it must never be asked), and runs to the start of player 0's next turn.
func (s *Scene) RunPool(answers ...engine.Answer) (from int) {
	s.Script(0, answers...)
	s.Script(1)
	from = len(s.G.Log)
	s.EndTurn()
	s.EndTurn()
	return from
}

// PicksAsked returns the DecidePick decisions put to player 0, then those put to player 1.
func PicksAsked(s *Scene) []engine.Decision {
	var out []engine.Decision
	for _, p := range []engine.PlayerID{0, 1} {
		for _, d := range s.Asked(p) {
			if d.Kind == engine.DecidePick {
				out = append(out, d)
			}
		}
	}
	return out
}

// SubjectStep is a step with the given op and subject, putting it on the bottom of
// the deck when bottom is set.
func SubjectStep(op ability.Op, subject ability.Subject, bottom bool) ability.Step {
	return ability.Step{Op: op, Subject: subject, Bottom: bottom}
}

// Tgt is one "chosen" slot for assets of allegiance a and kinds k, excluding
// Scratch Company when nonScratch.
func Tgt(a ability.Allegiance, k ability.Kinds, nonScratch bool) ability.Target {
	f := ability.Filter{Allegiance: a, Kinds: k}
	if nonScratch {
		f.Scratch = ability.ScratchExcluded
	}
	return ability.Target{Filter: f}
}

// DmgTo is "deal n damage to chosen <slot>".
func DmgTo(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// TargetTrigger is one "When this deploys, <steps>" ability with chosen
// targets. It takes no "you may"; DeployTriggerWith adds that, and DeployTrigger
// is the one without targets.
func TargetTrigger(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDeploy, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// AssetOf finds the battlefield asset whose card is c.
func AssetOf(g *engine.Game, c *engine.Card) *engine.Asset {
	for _, a := range g.Assets() {
		if a.Inst.Card == c {
			return a
		}
	}
	return nil
}

// Refs returns d's option refs in option order (SortedCopy sorts them).
func Refs(d engine.Decision) []int {
	out := make([]int, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Ref
	}
	return out
}

// Ids returns the IDs of as in the order given (SortedCopy sorts them).
func Ids(as ...*engine.Asset) []int {
	out := make([]int, len(as))
	for i, a := range as {
		out[i] = a.ID
	}
	return out
}

// WantOptions checks that d offers exactly the given assets, in any order.
func WantOptions(t *testing.T, d engine.Decision, what string, want ...*engine.Asset) {
	t.Helper()
	if got, w := SortedCopy(Refs(d)), SortedCopy(Ids(want...)); !reflect.DeepEqual(got, w) {
		t.Errorf("%s: options got %v, want %v", what, got, w)
	}
}

// TotalDamage is the damage on every asset still on the battlefield.
func TotalDamage(g *engine.Game) int {
	n := 0
	for _, a := range g.Assets() {
		n += a.Damage
	}
	return n
}

// ScriptRefs installs a chooser for seat p that answers DecideOrder with
// order and every other decision by picking the option that refers to the
// next wanted asset. It records every Decision like Scene.Script.
func (s *Scene) ScriptRefs(p engine.PlayerID, order []int, want ...*engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[p] = nil
	next := 0
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[p] = append(s.Asks[p], d)
		if d.Kind == engine.DecideOrder {
			return engine.Answer{Picks: order}
		}
		if next >= len(want) {
			s.T.Errorf("player %d chooser asked for a target past the end of its script: %q", p, d.Prompt)
			return engine.Answer{Timeout: true}
		}
		w := want[next]
		next++
		for i, o := range d.Options {
			if o.Ref == w.ID {
				return engine.Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("wanted asset %d is not among the options of %q", w.ID, d.Prompt)
		return engine.Answer{Timeout: true}
	})
}

// TargetBoard is a unit, a structure and a Scratch Company for each player
// (besides the Headquarters): U0, S0, C0 for player 0 and U1, S1, C1 for player 1.
type TargetBoard struct{ U0, S0, C0, U1, S1, C1 *engine.Asset }

// TargetBoard puts a TargetBoard on the board: 1/5 units and 0/5 structures in the
// Main Theater and a Scratch Company in Reserves for each player.
func (s *Scene) TargetBoard() TargetBoard {
	return TargetBoard{
		U0: s.Put(0, engine.ZoneMainTheater, Unit("Ally Unit", 1, 5, ability.Keywords{})),
		S0: s.Put(0, engine.ZoneMainTheater, Structure("Ally Structure", 0, 5, ability.Keywords{})),
		C0: s.PutScratch(0),
		U1: s.Put(1, engine.ZoneMainTheater, Unit("Enemy Unit", 1, 5, ability.Keywords{})),
		S1: s.Put(1, engine.ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{})),
		C1: s.PutScratch(1),
	}
}

// DeployTargeter deploys a free Reserves unit with one deploy trigger of the
// given targets and steps, and returns the new asset.
func (s *Scene) DeployTargeter(p engine.PlayerID, targets []ability.Target, steps ...ability.Step) *engine.Asset {
	s.T.Helper()
	c := TrigUnit("Source", TargetTrigger(targets, steps...))
	s.DeployFromHand(p, c)
	return AssetOf(s.G, c)
}

// ZoneBoard is the cast of one scene: the watcher W, a player 0 asset put in the
// zone NewZoneBoard is given, and a 1/5 unit of each player in the Main
// Theater (Main0, Main1) and in Reserves (Res0, Res1).
type ZoneBoard struct {
	S            *Scene
	W            *engine.Asset
	Main0, Main1 *engine.Asset
	Res0, Res1   *engine.Asset
}

// NewZoneBoard builds a ZoneBoard of a NewScene, with the card watcher put in
// watcherZone for player 0.
func NewZoneBoard(t *testing.T, watcher *engine.Card, watcherZone engine.Zone) *ZoneBoard {
	t.Helper()
	s := NewScene(t)
	f := &ZoneBoard{S: s}
	f.W = s.Put(0, watcherZone, watcher)
	f.Main0 = s.Put(0, engine.ZoneMainTheater, Unit("Main0", 1, 5, ability.Keywords{}))
	f.Main1 = s.Put(1, engine.ZoneMainTheater, Unit("Main1", 1, 5, ability.Keywords{}))
	f.Res0 = s.Put(0, engine.ZoneReserves, Unit("Res0", 1, 5, ability.Keywords{}))
	f.Res1 = s.Put(1, engine.ZoneReserves, Unit("Res1", 1, 5, ability.Keywords{}))
	return f
}

// ScriptTargetIDs installs a chooser for seat 0 that records every Decision, picks
// the first option whose Ref is in ids on a target question (a timeout when
// none matches), and times out on anything else.
func ScriptTargetIDs(s *Scene, ids ...int) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind == engine.DecideTarget {
			for i, o := range d.Options {
				for _, id := range ids {
					if o.Ref == id {
						return engine.Answer{Picks: []int{i}}
					}
				}
			}
		}
		return engine.Answer{Timeout: true}
	})
}

// OfferedIDs returns the sorted asset IDs offered by the first decision of the
// given kind seat 0 was asked, and whether there was one.
func OfferedIDs(s *Scene, kind engine.DecisionKind) ([]int, bool) {
	for _, d := range s.Asked(0) {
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

// WantOfferedAssets fails unless the first decision of kind put to player 0
// offered exactly the assets in want, in any order; it is fatal if there was none.
func WantOfferedAssets(t *testing.T, s *Scene, kind engine.DecisionKind, why string, want ...*engine.Asset) {
	t.Helper()
	got, ok := OfferedIDs(s, kind)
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

// WantArmor fails unless a has want armor; why names the case in the failure message.
func WantArmor(t *testing.T, a *engine.Asset, want int, why string) {
	t.Helper()
	if a.Armor != want {
		t.Errorf("%s: %s armor = %d, want %d", why, a, a.Armor, want)
	}
}

// FallbackTrigger deploys a source for p whose trigger deals 2 damage to one
// chosen target matching the filter.
func FallbackTrigger(s *Scene, p engine.PlayerID, a ability.Allegiance, k ability.Kinds) *engine.Asset {
	s.T.Helper()
	return s.DeployTargeter(p, []ability.Target{Tgt(a, k, false)}, DmgTo(2, 0))
}

// WantOnlyDamaged fails unless exactly want took the 2 damage and no other
// asset on the battlefield took any.
func WantOnlyDamaged(t *testing.T, s *Scene, want *engine.Asset, rule string) {
	t.Helper()
	for _, a := range s.G.Assets() {
		w := 0
		if a == want {
			w = 2
		}
		if a.Damage != w {
			t.Errorf("%s: %s damage = %d, want %d (the fixed-order first legal target is %s)", rule, a, a.Damage, w, want)
		}
	}
}

// MoveToChosenZone is "move the chosen unit to the zone its controller chooses".
func MoveToChosenZone() ability.Step {
	return ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, Target: 0, ChooseTo: true}
}

// TargetAsk returns the one DecideTarget question put to seat 0.
func TargetAsk(t *testing.T, s *Scene) engine.Decision {
	t.Helper()
	out := AskedKind(s, 0, engine.DecideTarget)
	if len(out) != 1 {
		t.Fatalf("expected exactly one target question, got %d (%v)", len(out), KindsOf(s.Asked(0)))
	}
	return out[0]
}

// EnactAsk scripts a for player 0, enacts inst, and returns the one target
// question put to seat 0.
func EnactAsk(t *testing.T, s *Scene, inst *engine.Instance, a engine.Answer) engine.Decision {
	t.Helper()
	s.Script(0, a)
	s.Do(EnactAction(inst))
	return TargetAsk(t, s)
}

// ChooseAsset installs a chooser for seat 0 that answers every decision by
// picking the option that refers to target, and records the decisions asked.
func ChooseAsset(s *Scene, target *engine.Asset) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if o.Ref == target.ID {
				return engine.Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("target %s is not offered in %q: %v", target, d.Prompt, d.Options)
		return engine.Answer{Timeout: true}
	})
}

// CountKind counts the decisions of kind k.
func CountKind(ds []engine.Decision, k engine.DecisionKind) int {
	n := 0
	for _, d := range ds {
		if d.Kind == k {
			n++
		}
	}
	return n
}

// Offers reports whether d has an option that refers to a.
func Offers(d engine.Decision, a *engine.Asset) bool { return slices.Contains(Refs(d), a.ID) }

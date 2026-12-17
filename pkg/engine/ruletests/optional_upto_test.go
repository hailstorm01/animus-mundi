package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0030: optional ("you may") triggers (SVY-R9), "up to N" chosen
// targets (SVY-R11, FR-TGT-002), partial invalidation (FR-TGT-003) and "other"
// (FR-TGT-001). Cards are synthetic. SVY-R9 and SVY-R11 are ruled but not yet in
// FRD 01, so tests that pin them carry a `// Covers: SVY-R9` or
// `// Covers: SVY-R11` comment and a TestFR_ name for the closest FRD 01
// requirement. The choice machinery (DecideOptional, the Min fallback of an
// "up to" DecideTarget, distinct picks) is T-0006's tested FR-MOD-001 behavior.
//
// Every scene has Hero (player 0, Main Theater, 30 health) attack Dummy with the
// given attack triggers. Hero has no Aggressive, so the attack triggers are its
// only Step 2 triggers. Dummy has 0 power, so combat adds no damage to anyone but
// Dummy; the tests count only non-combat damage.

func targetRecords(g *Game) []DecisionRecord {
	var out []DecisionRecord
	for _, e := range EventsOfKind(g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == "Target" {
			out = append(out, *e.Decision)
		}
	}
	return out
}

// --- SVY-R9: optional triggers ---

func TestFR_MOD_001_OptionalTriggerYesAsksOptionalThenTargetsThenResolves(t *testing.T) {
	// Covers: SVY-R9
	a := NewArena(t, 1, AttackTrig(true, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0)))
	a.S.ScriptPlan(0, nil, []Answer{Yes}, Pick(a.E2))
	a.S.ScriptPlan(1, nil, nil)
	a.Attack()
	asked := a.S.Asked(0)
	if want := []DecisionKind{DecideOptional, DecideTarget}; !reflect.DeepEqual(KindsOf(asked), want) {
		t.Fatalf("the controller is asked 'you may' first and its targets second: got %v, want %v (SVY-R9)", KindsOf(asked), want)
	}
	if d := asked[0]; d.Player != 0 || d.Min != 0 || d.Max != 1 || len(d.Options) != 1 || d.Prompt == "" {
		t.Errorf("the 'you may' decision goes to the controller with one option, Min 0, Max 1 and a prompt: %+v", d)
	}
	if n := len(a.S.Asked(1)); n != 0 {
		t.Errorf("the opponent is asked nothing: %d decisions", n)
	}
	WantDealt(t, a.S.G, a.E2, 1, 3, "yes: the trigger is placed with its chosen target and resolves")
	WantDealt(t, a.S.G, a.E1, 0, 0, "only the chosen target takes damage")
	if got := PlacesFrom(a.S.G, a.Hero); got != 2 {
		t.Errorf("yes places the trigger: the attack and the trigger are 2 place events from Hero, got %d", got)
	}
	NoFormatErrors(t, a.S.G)
}

func TestFR_MOD_001_OptionalTriggerNoIsNotPlacedAndAsksNoTargets(t *testing.T) {
	// Covers: SVY-R9
	// Three opposing units are legal targets, so a mandatory trigger would be asked.
	a := NewArena(t, 1, AttackTrig(true, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0)))
	a.S.ScriptPlan(0, nil, []Answer{No})
	a.S.ScriptPlan(1, nil, nil)
	a.Attack()
	if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
		t.Errorf("a declined trigger chooses no targets: asked %v, want %v (SVY-R9)", KindsOf(a.S.Asked(0)), want)
	}
	WantNoNonCombatDamage(t, a.S.G, "a declined trigger does nothing")
	if got := PlacesFrom(a.S.G, a.Hero); got != 1 {
		t.Errorf("a declined trigger is not placed: only the attack is a place event from Hero, got %d (SVY-R9)", got)
	}
	if len(a.S.G.Stack) != 0 {
		t.Errorf("the stack is empty: %d items", len(a.S.G.Stack))
	}
	if n := len(targetRecords(a.S.G)); n != 0 {
		t.Errorf("a declined trigger leaves no Target decision in the log: %d", n)
	}
	WantNoInvalid(t, a.S.G)
}

func TestFR_MOD_001_OptionalTriggerTimeoutNoChooserAndInvalidAnswerDecline(t *testing.T) {
	// Covers: SVY-R9
	for _, tc := range []struct {
		name        string
		install     func(a *Arena)
		wantAsked   bool
		wantInvalid int
	}{
		{"timeout", func(a *Arena) { a.S.ScriptPlan(0, nil, []Answer{{Timeout: true}}) }, true, 0},
		{"no chooser", func(a *Arena) { a.S.Fx.SetChooser(0, nil) }, false, 0},
		{"out-of-range answer", func(a *Arena) { a.S.ScriptPlan(0, nil, []Answer{{Picks: []int{5}}}) }, true, 1},
	} {
		a := NewArena(t, 1, AttackTrig(true, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0)))
		tc.install(a)
		a.Attack()
		if tc.wantAsked {
			if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
				t.Errorf("%s: asked %v, want only the 'you may' question", tc.name, KindsOf(a.S.Asked(0)))
			}
		}
		WantNoNonCombatDamage(t, a.S.G, tc.name+": declines (FR-MOD-001 §6, SVY-R9)")
		if got := PlacesFrom(a.S.G, a.Hero); got != 1 {
			t.Errorf("%s: a declined trigger is not placed, got %d place events from Hero, want 1 (the attack)", tc.name, got)
		}
		if n := len(InvalidLogs(a.S.G)); n != tc.wantInvalid {
			t.Errorf("%s: invalid-answer events = %d, want %d", tc.name, n, tc.wantInvalid)
		}
		if n := len(targetRecords(a.S.G)); n != 0 {
			t.Errorf("%s: no Target decision is recorded: %d", tc.name, n)
		}
	}
}

func TestFR_MOD_001_OptionalTriggerWithNoTargetsIsStillAskedBothWays(t *testing.T) {
	// Covers: SVY-R9
	// "Whenever this unit attacks, you may draw a card."
	for _, tc := range []struct {
		name      string
		ans       Answer
		wantDrawn bool
	}{{"yes", Yes, true}, {"no", No, false}, {"timeout", Answer{Timeout: true}, false}} {
		a := NewArena(t, 1, AttackTrig(true, nil, DrawN(1)))
		top := a.S.OnTop(0, Vanilla("Top")...)
		a.S.ScriptPlan(0, nil, []Answer{tc.ans})
		a.Attack()
		if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
			t.Errorf("%s: the controller is asked 'you may' even though the trigger has no targets: %v", tc.name, KindsOf(a.S.Asked(0)))
		}
		if got := InHand(a.S.G.Players[0], top[0]); got != tc.wantDrawn {
			t.Errorf("%s: the top card is drawn = %v, want %v", tc.name, got, tc.wantDrawn)
		}
		want := 1
		if tc.wantDrawn {
			want = 2
		}
		if got := PlacesFrom(a.S.G, a.Hero); got != want {
			t.Errorf("%s: place events from Hero = %d, want %d (a declined trigger is not placed)", tc.name, got, want)
		}
	}
}

func TestFR_MOD_001_OptionalQuestionComesAfterTheOrderDecisionInPlacementOrder(t *testing.T) {
	// Covers: SVY-R9, FR-TRG-003
	// Two optional triggers: T1 draws 1, T2 draws 2. Options are listed in printed
	// order, so picks [1 0] place T2 first. The first 'you may' question is T2's
	// turn: answering yes then no accepts T2 (draws 2) and declines T1.
	a := NewArena(t, 1, AttackTrig(true, nil, DrawN(1)), AttackTrig(true, nil, DrawN(2)))
	top := a.S.OnTop(0, Vanilla("C1", "C2", "C3")...)
	a.S.ScriptPlan(0, []int{1, 0}, []Answer{Yes, No})
	a.Attack()
	want := []DecisionKind{DecideOrder, DecideOptional, DecideOptional}
	if !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
		t.Fatalf("the Order decision comes first, then one 'you may' per optional trigger: got %v, want %v", KindsOf(a.S.Asked(0)), want)
	}
	if !InHand(a.S.G.Players[0], top[0]) || !InHand(a.S.G.Players[0], top[1]) || InHand(a.S.G.Players[0], top[2]) {
		t.Errorf("the first question belongs to the first trigger placed (T2, draw 2): exactly the top 2 cards are drawn")
	}
	if got := PlacesFrom(a.S.G, a.Hero); got != 2 {
		t.Errorf("the attack and the accepted trigger are placed: %d place events from Hero, want 2", got)
	}
}

func TestFR_MOD_001_OptionalAndMandatoryTriggersOfOnePlayerShareAnOrderDecision(t *testing.T) {
	// Covers: SVY-R9, FR-TRG-003
	// T1 is mandatory (draw 1), T2 optional (draw 2). The Order decision lists both
	// before any 'you may' question; declining T2 still resolves T1.
	a := NewArena(t, 1, AttackTrig(false, nil, DrawN(1)), AttackTrig(true, nil, DrawN(2)))
	top := a.S.OnTop(0, Vanilla("C1", "C2", "C3")...)
	a.S.ScriptPlan(0, []int{0, 1}, []Answer{No})
	a.Attack()
	asked := a.S.Asked(0)
	if want := []DecisionKind{DecideOrder, DecideOptional}; !reflect.DeepEqual(KindsOf(asked), want) {
		t.Fatalf("Order first (both triggers), then the optional question: got %v, want %v", KindsOf(asked), want)
	}
	if len(asked[0].Options) != 2 {
		t.Errorf("both triggers, the optional one included, are options of the Order decision: %d", len(asked[0].Options))
	}
	if !InHand(a.S.G.Players[0], top[0]) || InHand(a.S.G.Players[0], top[1]) {
		t.Errorf("T1 resolves (draws 1) and the declined T2 does not (no second card)")
	}
}

// --- SVY-R11: "up to N" ---

// upToArena is Hero with the mandatory trigger "deal 3 damage to each of up to 2
// chosen opposing units" (or the given target slot). With the default slot the
// legal options are Dummy, E1 and E2.
func upToArena(t *testing.T, ts ...ability.Target) *Arena {
	t.Helper()
	if len(ts) == 0 {
		ts = []ability.Target{UpTo(2, OpposingUnit)}
	}
	return NewArena(t, 1, AttackTrig(false, ts, DmgTo(3, 0)))
}

func TestFR_TGT_002_UpToTwoAcceptsZeroOneOrTwoDistinctTargets(t *testing.T) {
	// Covers: SVY-R11
	for _, tc := range []struct {
		name string
		pick func(a *Arena) AssetPick
		hit  func(a *Arena) []*Asset
	}{
		{"none", func(a *Arena) AssetPick { return Pick() }, func(a *Arena) []*Asset { return nil }},
		{"one", func(a *Arena) AssetPick { return Pick(a.E2) }, func(a *Arena) []*Asset { return []*Asset{a.E2} }},
		{"two", func(a *Arena) AssetPick { return Pick(a.E2, a.Dummy) }, func(a *Arena) []*Asset { return []*Asset{a.E2, a.Dummy} }},
	} {
		a := upToArena(t)
		a.S.ScriptPlan(0, nil, nil, tc.pick(a))
		a.S.ScriptPlan(1, nil, nil)
		a.Attack()
		asked := a.S.Asked(0)
		if len(asked) != 1 || asked[0].Kind != DecideTarget {
			t.Fatalf("%s: one target question for the one slot: %v", tc.name, KindsOf(asked))
		}
		if d := asked[0]; d.Min != 0 || d.Max != 2 {
			t.Errorf("%s: 'up to 2' of 3 legal options is Min 0, Max 2: got Min %d, Max %d (SVY-R11)", tc.name, d.Min, d.Max)
		}
		hit := tc.hit(a)
		for _, x := range []*Asset{a.Dummy, a.E1, a.E2} {
			n, sum := 0, 0
			for _, h := range hit {
				if h == x {
					n, sum = 1, 3
				}
			}
			WantDealt(t, a.S.G, x, n, sum, tc.name+": each chosen entity gets its own damage instance, and no other entity is hit")
		}
		for _, e := range NonCombatDamage(a.S.G.Log) {
			if e.Source != a.Hero.ID {
				t.Errorf("%s: the damage source is Hero %d, got %d", tc.name, a.Hero.ID, e.Source)
			}
		}
		if got := PlacesFrom(a.S.G, a.Hero); got != 2 {
			t.Errorf("%s: choosing %d targets still places the trigger: %d place events from Hero, want 2", tc.name, len(hit), got)
		}
		WantNoInvalid(t, a.S.G)
		NoFormatErrors(t, a.S.G)
	}
}

func TestFR_TGT_002_UpToWithOneLegalOptionIsStillAsked(t *testing.T) {
	// Covers: SVY-R11
	// Max is min(N, options): with one legal option "up to 2" is Min 0, Max 1,
	// and Min != Max means no fast path (T-0006).
	oppStructure := ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindStructure}
	a := upToArena(t, UpTo(2, oppStructure))
	st := a.S.Put(1, ZoneMainTheater, Structure("Enemy Keep", 0, 9, ability.Keywords{}))
	a.S.ScriptPlan(0, nil, nil, Pick(st))
	a.Attack()
	asked := a.S.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("with exactly one legal option the player is still asked: %d questions", len(asked))
	}
	if d := asked[0]; d.Min != 0 || d.Max != 1 || !reflect.DeepEqual(Refs(d), Ids(st)) {
		t.Errorf("options = %v, Min %d, Max %d, want only the Enemy Keep, Min 0, Max 1", Refs(d), d.Min, d.Max)
	}
	WantDealt(t, a.S.G, st, 1, 3, "the picked sole option takes damage")

	// Declining the one option is valid and deals nothing.
	b := upToArena(t, UpTo(2, oppStructure))
	b.S.Put(1, ZoneMainTheater, Structure("Enemy Keep", 0, 9, ability.Keywords{}))
	b.S.ScriptPlan(0, nil, nil, Pick())
	b.Attack()
	WantNoNonCombatDamage(t, b.S.G, "picking none of one option")
	WantNoInvalid(t, b.S.G)
}

func TestFR_TGT_002_UpToOptionsAreOldestFirst(t *testing.T) {
	// Covers: SVY-R11
	a := upToArena(t)
	a.S.ScriptPlan(0, nil, nil, Pick())
	a.Attack()
	d := a.S.Asked(0)[0]
	got := make([]int, len(d.Options))
	for i, o := range d.Options {
		got[i] = o.Ref
	}
	if want := []int{a.Dummy.ID, a.E1.ID, a.E2.ID}; !reflect.DeepEqual(got, want) {
		t.Errorf("'up to' offers the same legal options as a single choice, oldest first: got %v, want %v", got, want)
	}
}

func TestFR_TGT_002_UpToRepeatedPickIsInvalidAndFallsBackToNone(t *testing.T) {
	// Covers: SVY-R11
	a := upToArena(t)
	a.S.ScriptPlan(0, nil, nil, Pick(a.E2, a.E2))
	a.Attack()
	if n := len(InvalidLogs(a.S.G)); n != 1 {
		t.Errorf("picking one entity twice is an invalid answer and is logged: %d invalid-answer events, want 1 (SVY-R11)", n)
	}
	WantNoNonCombatDamage(t, a.S.G, "the repeated pick falls back to none (not 'E2 twice', not 'E2 once')")
	if recs := targetRecords(a.S.G); len(recs) != 1 || recs[0].How != "invalid" {
		t.Errorf("the Target decision is recorded as an invalid answer: %+v", recs)
	}
}

func TestFR_TGT_002_UpToNoLegalOptionAsksNothingAndDoesNothing(t *testing.T) {
	// Covers: SVY-R11
	// No opposing structure exists.
	a := upToArena(t, UpTo(2, ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindStructure}))
	a.S.ScriptPlan(0, nil, nil)
	a.S.ScriptPlan(1, nil, nil)
	a.Attack()
	if n := len(a.S.Asked(0)) + len(a.S.Asked(1)); n != 0 {
		t.Errorf("with no legal option nothing is asked: %d decisions", n)
	}
	if n := len(targetRecords(a.S.G)); n != 0 {
		t.Errorf("with no legal option no decision is recorded: %d", n)
	}
	WantNoNonCombatDamage(t, a.S.G, "the slot stays empty")
	if len(a.S.G.Stack) != 0 {
		t.Errorf("the stack is empty: %d items", len(a.S.G.Stack))
	}
	NoFormatErrors(t, a.S.G)
}

func TestFR_MOD_001_UpToTimeoutAndNoChooserPickNone(t *testing.T) {
	// Covers: SVY-R11
	// A mandatory single target's timeout picks the first legal target in fixed order; an
	// "up to" timeout picks Min = 0 of them.
	for _, tc := range []struct {
		name    string
		install func(a *Arena)
		how     string
	}{
		{"timeout", func(a *Arena) { a.S.ScriptPlan(0, nil, nil, TimeoutPick) }, "timeout"},
		{"no chooser", func(a *Arena) { a.S.Fx.SetChooser(0, nil) }, ""},
	} {
		a := upToArena(t)
		tc.install(a)
		a.Attack()
		WantNoNonCombatDamage(t, a.S.G, tc.name+": an 'up to' timeout picks none (FR-MOD-001 §6, SVY-R11)")
		WantNoInvalid(t, a.S.G)
		if got := PlacesFrom(a.S.G, a.Hero); got != 2 {
			t.Errorf("%s: the trigger is still placed with no targets: %d place events from Hero, want 2", tc.name, got)
		}
		if recs := targetRecords(a.S.G); tc.how != "" && (len(recs) != 1 || recs[0].How != tc.how) {
			t.Errorf("%s: the Target decision is recorded as %q: %+v", tc.name, tc.how, recs)
		}
	}
}

func TestFR_KWD_002h_UpToOptionsExcludeOpposingWardAssets(t *testing.T) {
	// Covers: SVY-R11
	a := upToArena(t)
	warded := a.S.Put(1, ZoneMainTheater, Unit("Warded", 0, 30, ability.Keywords{Ward: true}))
	a.S.ScriptPlan(0, nil, nil, Pick(a.E1, a.E2))
	a.Attack()
	d := a.S.Asked(0)[0]
	if want := SortedCopy(Ids(a.Dummy, a.E1, a.E2)); !reflect.DeepEqual(SortedCopy(Refs(d)), want) {
		t.Errorf("an opposing Ward unit is not an option of an 'up to' clause: options %v, want %v (FR-KWD-002h)", Refs(d), want)
	}
	if d.Max != 2 {
		t.Errorf("Max is min(2, 3 legal options) = 2, got %d", d.Max)
	}
	WantDealt(t, a.S.G, warded, 0, 0, "a Ward unit is not chosen")
}

// --- FR-TGT-003: partial invalidation of a multi-entity slot ---

func TestFR_TGT_003_UpToResolvesForTheSurvivingChosenEntity(t *testing.T) {
	// Hero has two mandatory attack triggers. T1: 2 damage to each of up to 2
	// chosen opposing units. T2: 9 damage to a chosen opposing unit. Picks [0 1]
	// place T1 first (resolves last) and T2 last (resolves first). T1 chooses E1
	// (health 5) and E2, T2 chooses E1: E1 is destroyed before T1 resolves.
	a := NewArena(t, 1,
		AttackTrig(false, []ability.Target{UpTo(2, OpposingUnit)}, DmgTo(2, 0)),
		AttackTrig(false, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(9, 0)))
	a.S.ScriptPlan(0, []int{0, 1}, nil, Pick(a.E1, a.E2), Pick(a.E1))
	a.Attack()
	if a.S.Alive(a.E1) {
		t.Fatalf("precondition: T2's 9 damage destroys E1 (health 5) before T1 resolves")
	}
	if want := []DecisionKind{DecideOrder, DecideTarget, DecideTarget}; !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
		t.Fatalf("precondition: Order, then T1's targets, then T2's: %v", KindsOf(a.S.Asked(0)))
	}
	WantDealt(t, a.S.G, a.E2, 1, 2, "the surviving chosen entity is still legal at resolution and takes T1's damage (FR-TGT-003 partial invalidation)")
	for _, e := range DamageTo(a.S.G.Log, a.E1) {
		if e.Raw == 2 {
			t.Errorf("the destroyed entity takes none of T1's damage: %+v", e)
		}
	}
	if len(a.S.G.Stack) != 0 {
		t.Errorf("both triggers resolved and the stack is empty: %d items", len(a.S.G.Stack))
	}
	NoFormatErrors(t, a.S.G)
}

// --- FR-TGT-001: "other" ---

func TestFR_TGT_001_OtherExcludesTheSourceFromChosenOptionsAndOnlyThat(t *testing.T) {
	for _, tc := range []struct {
		name  string
		slot  func(f ability.Filter) ability.Target
		other bool
	}{
		{"single, Other", func(f ability.Filter) ability.Target { return ability.Target{Filter: f} }, true},
		{"single, no Other", func(f ability.Filter) ability.Target { return ability.Target{Filter: f} }, false},
		{"up to 2, Other", func(f ability.Filter) ability.Target { return UpTo(2, f) }, true},
		{"up to 2, no Other", func(f ability.Filter) ability.Target { return UpTo(2, f) }, false},
	} {
		slot := tc.slot(ability.Filter{Other: tc.other})
		a := NewArena(t, 1, AttackTrig(false, []ability.Target{slot}, DmgTo(1, 0)))
		a.S.ScriptPlan(0, nil, nil, Pick(a.A1))
		a.Attack()
		asked := a.S.Asked(0)
		if len(asked) != 1 {
			t.Fatalf("%s: one target question: %d", tc.name, len(asked))
		}
		want := SortedCopy(Ids(a.Hero, a.Dummy, a.E1, a.E2, a.A1, a.Hq(0), a.Hq(1)))
		if tc.other {
			want = SortedCopy(Ids(a.Dummy, a.E1, a.E2, a.A1, a.Hq(0), a.Hq(1)))
		}
		if got := SortedCopy(Refs(asked[0])); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: options = %v, want %v ('other' removes the source and nothing else; without it the source is an option, FR-TGT-001)", tc.name, got, want)
		}
	}
}

func TestFR_TGT_002_AllWithOtherSkipsTheSourceAndHitsTheRest(t *testing.T) {
	for _, tc := range []struct {
		name       string
		f          ability.Filter
		wantHero   int
		wantHeroEv int
		wantA1     int
		wantHQ0    int
		wantEnemy  int
	}{
		{"any asset, Other", ability.Filter{Other: true}, 0, 0, 2, 2, 2},
		{"any asset, no Other", ability.Filter{}, 2, 1, 2, 2, 2},
		{"allied units, Other", ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}, 0, 0, 2, 0, 0},
		{"allied units, no Other", ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, 2, 1, 2, 0, 0},
	} {
		a := NewArena(t, 1, AttackTrig(false, nil, AllDamage(2, tc.f)))
		a.S.ScriptPlan(0, nil, nil)
		a.Attack()
		WantDealt(t, a.S.G, a.Hero, tc.wantHeroEv, tc.wantHero, tc.name+": the source is skipped only with Other")
		_, a1 := Dealt(a.S.G, a.A1)
		_, hq0 := Dealt(a.S.G, a.Hq(0))
		_, e2 := Dealt(a.S.G, a.E2)
		_, hq1 := Dealt(a.S.G, a.Hq(1))
		if a1 != tc.wantA1 || hq0 != tc.wantHQ0 || e2 != tc.wantEnemy || hq1 != tc.wantEnemy {
			t.Errorf("%s: damage A1 %d, own HQ %d, E2 %d, enemy HQ %d; want %d, %d, %d, %d", tc.name, a1, hq0, e2, hq1, tc.wantA1, tc.wantHQ0, tc.wantEnemy, tc.wantEnemy)
		}
		if n := len(a.S.Asked(0)); n != 0 {
			t.Errorf("%s: 'all' asks nothing: %d decisions", tc.name, n)
		}
	}
}

// --- Composite: "you may deal damage equal to its power to each of up to 2 other chosen assets" ---

func craterfallShape(t *testing.T) *Arena {
	t.Helper()
	return NewArena(t, 4, AttackTrig(true, []ability.Target{UpTo(2, OtherAsset)}, PowerStep(0)))
}

func TestFR_TGT_002_CompositeYesWithTwoAssetsDealsPowerToEach(t *testing.T) {
	// Covers: SVY-R9, SVY-R11
	a := craterfallShape(t)
	a.S.ScriptPlan(0, nil, []Answer{Yes}, Pick(a.Hq(0), a.E2))
	a.Attack()
	asked := a.S.Asked(0)
	if want := []DecisionKind{DecideOptional, DecideTarget}; !reflect.DeepEqual(KindsOf(asked), want) {
		t.Fatalf("'you may' first, then the target question: %v", KindsOf(asked))
	}
	if d := asked[1]; d.Min != 0 || d.Max != 2 {
		t.Errorf("up to 2 of the 6 other assets: Min 0, Max 2, got Min %d, Max %d", d.Min, d.Max)
	}
	wantOpts := SortedCopy(Ids(a.Hq(0), a.Hq(1), a.Dummy, a.E1, a.E2, a.A1))
	if got := SortedCopy(Refs(asked[1])); !reflect.DeepEqual(got, wantOpts) {
		t.Errorf("options = %v, want %v: both Headquarters are legal (any asset), Hero itself is not", got, wantOpts)
	}
	WantDealt(t, a.S.G, a.Hq(0), 1, 4, "Hero's own Headquarters took damage equal to Hero's power")
	WantDealt(t, a.S.G, a.E2, 1, 4, "the second chosen asset took damage equal to Hero's power")
	WantDealt(t, a.S.G, a.Hero, 0, 0, "Hero is never offered")
	WantDealt(t, a.S.G, a.E1, 0, 0, "unchosen assets take none")
	NoFormatErrors(t, a.S.G)
}

func TestFR_TGT_002_CompositeYesWithOneAssetDealsPowerToIt(t *testing.T) {
	// Covers: SVY-R9, SVY-R11
	a := craterfallShape(t)
	a.S.ScriptPlan(0, nil, []Answer{Yes}, Pick(a.E2))
	a.Attack()
	WantDealt(t, a.S.G, a.E2, 1, 4, "one chosen asset takes damage equal to power")
	if got := len(NonCombatDamage(a.S.G.Log)); got != 1 {
		t.Errorf("exactly one damage instance: %d (up to 2 is not exactly 2)", got)
	}
}

func TestFR_TGT_002_CompositeNoDealsNothing(t *testing.T) {
	// Covers: SVY-R9
	a := craterfallShape(t)
	a.S.ScriptPlan(0, nil, []Answer{No})
	a.Attack()
	WantNoNonCombatDamage(t, a.S.G, "declined")
	if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(a.S.Asked(0)), want) {
		t.Errorf("a declined trigger asks no targets: %v", KindsOf(a.S.Asked(0)))
	}
	if got := PlacesFrom(a.S.G, a.Hero); got != 1 {
		t.Errorf("a declined trigger is not placed: %d place events from Hero, want 1", got)
	}
}

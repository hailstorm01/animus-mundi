package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0234 (directive #149 (b), FR-MOD-001, FR-TRG-003, FR-ZON-005):
// every decision asked while a trigger is placed, or while an ability or a
// Maneuver resolves, names its source card (Decision.Source), the trigger
// order names none, and the decision record carries the source's name.

// wantSourceNamed reports every decision in ds whose Source is not a card
// named name, and an empty ds.
func wantSourceNamed(t *testing.T, ds []Decision, name string) {
	t.Helper()
	if len(ds) == 0 {
		t.Fatalf("no decision was asked")
	}
	for i, d := range ds {
		if d.Source == nil || d.Source.Name != name {
			t.Errorf("decision %d (%s, %q): Source %v, want %s", i, d.Kind, d.Prompt, d.Source, name)
		}
	}
}

// answerFirst answers every decision with its first option, a "you may" with
// yes, and a decision that may pick none with a timeout.
func answerFirst(d Decision) Answer {
	if d.Min == 0 && d.Kind != DecideOptional {
		return Answer{Timeout: true}
	}
	picks := make([]int, max(d.Min, 1))
	for i := range picks {
		picks[i] = i
	}
	return Answer{Picks: picks}
}

func TestDecisionSource_TriggerTarget_DevilhornCaptain(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ByKind(1, func(d Decision) Answer {
		for i, o := range d.Options {
			if d.Kind == DecideTarget && o.Ref == b.U0.ID {
				return Answer{Picks: []int{i}}
			}
		}
		return answerFirst(d)
	})
	s.Do(s.Attack(hitter, b.Cap))
	asked := s.Asked(1)
	WantSources(t, asked, b.Cap.Inst.Card)
	if len(AskedKind(s, 1, DecideTarget)) != 1 {
		t.Errorf("Unbowed asks one target decision: kinds %v", KindsOf(asked))
	}
	if src := asked[len(asked)-1].Source; src != nil && !strings.Contains(src.RulesText, "Unbowed: ") {
		t.Errorf("Source.RulesText %q, want the Captain's printed text", src.RulesText)
	}
}

func TestDecisionSource_OptionalTargetAndPick_InfestedApostle(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim One", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Victim Two", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(v), Pick(ally))
	inst := DeployApostle(s, "Infested Apostle")
	asks := s.Asked(0)
	if got, want := KindsOf(asks), []DecisionKind{DecideOptional, DecideTarget, DecidePick}; !slices.Equal(got, want) {
		t.Fatalf("kinds %v, want %v", got, want)
	}
	WantSources(t, asks, inst.Card)
}

func TestDecisionSource_ModalTrigger(t *testing.T) {
	b := NewModalBoard(t)
	c := TrigUnit("Modal", HitArmorTrigger())
	b.S.ByKind(0, answerFirst)
	b.S.DeployFromHand(0, c)
	asks := b.S.Asked(0)
	WantSources(t, asks, c)
	if len(asks) == 0 || asks[0].Kind != DecideMode {
		t.Errorf("first decision %v, want the mode choice", KindsOf(asks))
	}
}

func TestDecisionSource_PileTriggerAndResolvingDiscard_EerieRemnant(t *testing.T) {
	s, orders, rem, _ := RemnantOrdersScene(t, "Improvised Orders", "Eerie Remnant", Yes)
	hand := AskedKind(s, 0, DecideHand)
	opt := AskedKind(s, 0, DecideOptional)
	if len(hand) != 1 || len(opt) != 1 {
		t.Fatalf("asked %v, want one hand discard and one optional question", KindsOf(s.Asked(0)))
	}
	WantSources(t, hand, orders.Card)
	WantSources(t, opt, rem.Card)
}

func TestDecisionSource_ResolvingDeckSearch(t *testing.T) {
	s, a, _ := CliffScene(t, "Cliff of Portents", 3)
	s.Script(0, Answer{Picks: []int{1}})
	s.Do(Activate(a, 0))
	WantSources(t, s.Asked(0), a.Inst.Card)
	if len(AskedKind(s, 0, DecideSearch)) != 1 {
		t.Errorf("asked %v, want one deck search", KindsOf(s.Asked(0)))
	}
}

func TestDecisionSource_ResolvingLook(t *testing.T) {
	s, _, man := SctScene(t, "Devilhorn Scouting Party", SctReal("X", "X", "X"), nil, nil)
	if len(AskedKind(s, 0, DecideLook)) != 1 {
		t.Fatalf("asked %v, want one look", KindsOf(s.Asked(0)))
	}
	WantSources(t, s.Asked(0), man.Card)
}

func TestDecisionSource_FreeDeployZone(t *testing.T) {
	s, _, _ := RrGuerrillas(t, "Reaver's Rush", "Devilhorn Guerrillas", Answer{Timeout: true})
	wantSourceNamed(t, RrZoneAsks(s), "Reaver's Rush")
}

func TestDecisionSource_TriggerOrderNamesNone(t *testing.T) {
	s := NewScene(t)
	s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	s.DeployFromHand(0, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideOrder {
		t.Fatalf("asked %v, want one trigger order", KindsOf(asks))
	}
	if asks[0].Source != nil {
		t.Errorf("the trigger order: Source %v, want nil", asks[0].Source)
	}
}

func TestDecisionSource_FlushInsideAScopeOrdersWithNone(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	outer := Unit("Outer", 1, 1, ability.Keywords{})
	s.G.FireHook(AssetSource(src), ability.HookDeploy, nil, nil)
	s.Script(0, Answer{Picks: []int{0, 1}})
	closeOuter := s.G.AskFor(outer)
	s.G.FlushTriggers()
	if s.G.Asking() != outer {
		t.Errorf("after the flush the outer scope is not restored: asking %v, want Outer", s.G.Asking())
	}
	closeOuter()
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideOrder || asks[0].Source != nil {
		t.Errorf("asked %v, want one trigger order with no Source", KindsOf(asks))
	}
}

func TestDecisionSource_Record(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	hit := ability.Trigger{Hook: ability.HookDeploy, Effect: HitMode()}
	s.DeployFromHand(0, TrigUnit("Hitter", DeployTrigger(DrawN(1)), hit))
	var order, target *DecisionRecord
	for _, e := range EventsOfKind(s.G.Log, EventDecision) {
		switch e.Decision.Kind {
		case DecideOrder.String():
			order = e.Decision
		case DecideTarget.String():
			target = e.Decision
		}
	}
	if order == nil || target == nil {
		t.Fatalf("want a trigger-order record and a target record")
	}
	if order.Source != "" {
		t.Errorf("the trigger order's record: source %q, want none", order.Source)
	}
	if target.Source != "Hitter" || target.How != "auto" {
		t.Errorf("the sole target's record: source %q how %q, want Hitter and auto", target.Source, target.How)
	}
	for _, tc := range []struct {
		rec  DecisionRecord
		want bool
	}{{*order, false}, {*target, true}} {
		js, err := json.Marshal(tc.rec)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(js), `"source":`); got != tc.want {
			t.Errorf("%s: has \"source\" %t, want %t: %s", tc.rec.Kind, got, tc.want, js)
		}
	}
}

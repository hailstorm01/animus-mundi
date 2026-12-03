package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0238 (directive #152): an optional ("you may") trigger is not
// asked, and not placed, when accepting could do nothing (SVY-R48, FR-MOD-001
// section 7): it has target slots, every step acts only on them, and no slot
// has a legal entity at placement. A mandatory trigger is still placed with
// nothing legal (SVY-R30, FR-TGT-003). Cards are synthetic; scenes are the
// arena of optional_upto_test.go.

// noOpposingStructure matches nothing in the arena: it has no structure.
var noOpposingStructure = ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindStructure}

// abilityItemsFrom counts the placed ability items whose Source is a.
func abilityItemsFrom(items []StackItem, a *Asset) int {
	n := 0
	for _, it := range items {
		if it.Kind == StackAbility && it.Source == a.ID {
			n++
		}
	}
	return n
}

// Covers: SVY-R48
func TestFR_MOD_001_OptionalTriggerWithNoLegalTargetIsNotAskedOrPlaced(t *testing.T) {
	a := NewArena(t, 1, AttackTrig(true, []ability.Target{{Filter: noOpposingStructure}}, DmgTo(3, 0)))
	a.S.ScriptPlan(0, nil, []Answer{Yes})
	a.S.ScriptPlan(1, nil, nil)
	items := RecordPlaced(a.S)
	a.Attack()
	if n := len(a.S.Asked(0)); n != 0 {
		t.Errorf("an optional trigger whose only slot has no legal entity could do nothing and is not asked: asked %d times (SVY-R48, FR-MOD-001 sec. 7)", n)
	}
	if n := abilityItemsFrom(*items, a.Hero); n != 0 {
		t.Errorf("it is not placed either: %d ability items placed (SVY-R48)", n)
	}
	WantNoNonCombatDamage(t, a.S.G, "nothing was placed, so nothing dealt damage")
}

// Covers: SVY-R48, SVY-R11
func TestFR_MOD_001_OptionalUpToTriggerWithNoLegalTargetIsNotAsked(t *testing.T) {
	a := NewArena(t, 1, AttackTrig(true, []ability.Target{UpTo(2, noOpposingStructure)}, DmgTo(3, 0)))
	a.S.ScriptPlan(0, nil, []Answer{Yes})
	a.S.ScriptPlan(1, nil, nil)
	items := RecordPlaced(a.S)
	a.Attack()
	if n := len(a.S.Asked(0)); n != 0 {
		t.Errorf("an 'up to 2' slot with no legal entity could do nothing, so the 'you may' is not asked: asked %d times (SVY-R48)", n)
	}
	if n := abilityItemsFrom(*items, a.Hero); n != 0 {
		t.Errorf("it is not placed either: %d ability items placed (SVY-R48)", n)
	}
	WantNoNonCombatDamage(t, a.S.G, "nothing was placed, so nothing dealt damage")
}

// Covers: SVY-R48
func TestFR_MOD_001_OptionalTriggerWithOneFillableSlotOfTwoIsStillAsked(t *testing.T) {
	a := NewArena(t, 1, AttackTrig(true,
		[]ability.Target{{Filter: noOpposingStructure}, {Filter: OpposingUnit}}, DmgTo(1, 0), DmgTo(1, 1)))
	a.S.ScriptPlan(0, nil, []Answer{Yes}, Pick(a.E1))
	a.S.ScriptPlan(1, nil, nil)
	a.Attack()
	if n := OptionalAsks(a.S.Asked(0)); n != 1 {
		t.Errorf("one slot has a legal entity, so accepting could do something and the 'you may' is asked once: asked %d times (SVY-R48)", n)
	}
}

// Covers: SVY-R48, SVY-R14
func TestFR_MOD_001_OptionalTriggerWithAnUntargetedStepIsStillAsked(t *testing.T) {
	draw := ability.Step{Op: ability.OpDraw, Subject: ability.SubjectController, Amount: ability.Value{N: 1}}
	a := NewArena(t, 1, AttackTrig(true, []ability.Target{{Filter: noOpposingStructure}}, DmgTo(1, 0), draw))
	a.S.ScriptPlan(0, nil, []Answer{No})
	a.S.ScriptPlan(1, nil, nil)
	a.Attack()
	if n := OptionalAsks(a.S.Asked(0)); n != 1 {
		t.Errorf("a step that does not act on the empty slot can still do something, so the 'you may' is asked once: asked %d times (SVY-R48)", n)
	}
}

// Covers: SVY-R30, FR-TGT-003
func TestFR_MOD_001_MandatoryTriggerWithNoLegalTargetIsStillPlaced(t *testing.T) {
	a := NewArena(t, 1, AttackTrig(false, []ability.Target{{Filter: noOpposingStructure}}, DmgTo(3, 0)))
	a.S.ScriptPlan(0, nil, nil)
	a.S.ScriptPlan(1, nil, nil)
	items := RecordPlaced(a.S)
	a.Attack()
	if n := abilityItemsFrom(*items, a.Hero); n != 1 {
		t.Errorf("a mandatory trigger is placed even with nothing legal to target: %d ability items placed, want 1 (SVY-R30)", n)
	}
	if n := len(a.S.Asked(0)); n != 0 {
		t.Errorf("nothing is asked of a mandatory trigger with nothing legal: asked %d times", n)
	}
	WantNoNonCombatDamage(t, a.S.G, "the placed trigger resolves doing nothing (FR-TGT-003)")
	if len(a.S.G.Stack) != 0 {
		t.Errorf("the stack is empty once it has resolved: %d items", len(a.S.G.Stack))
	}
}

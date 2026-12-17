package engine_test

import (
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/move_destination_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestLoadCards_ChooseToIsReadOnlyOnAMove(t *testing.T) {
	// Covers: SVY-R62
	t.Run("on another op", func(t *testing.T) {
		wantLoadError(t, ShapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{
			{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, ChooseTo: true},
		}}}), "Test Unit", "Step.ChooseTo")
	})
	t.Run("with To set", func(t *testing.T) {
		wantLoadError(t, ShapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{
			{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, To: ability.ZoneReserves, ChooseTo: true},
		}}}), "Test Unit", "Step.ChooseTo")
	})
	t.Run("on a move with To unset loads", func(t *testing.T) {
		mustLoad(t, ShapeDef(ability.Def{
			Effect: ability.Effect{
				Targets: []ability.Target{{Filter: AlliedUnitFilter}},
				Steps:   []ability.Step{MoveToChosenZone()},
			},
		}))
	})
}

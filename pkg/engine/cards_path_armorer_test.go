package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for Broken Horn Armorer: the rest are in cardtests/path_armorer_test.go.
// These two call export_test.go names (FlushTriggers, ResolveStack,
// LeaveBattlefield, EffectiveState), so they are white-box tests and stay in
// pkg/engine (ADR 0011).

// Covers: SVY-R45, FR-TGT-003, FR-ZON-004
func TestCard_BrokenHornArmorer_TargetOutlivesSource(t *testing.T) {
	setup := func(t *testing.T) (*Scene, *Asset, *Asset) {
		s := NewScene(t)
		a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
		x := s.Put(1, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
		ScriptTargetIDs(s, x.ID)
		s.G.MoveOnBattlefield(a, ZoneMainTheater)
		s.G.FlushTriggers()
		return s, a, x
	}
	t.Run("source moves back to Reserves", func(t *testing.T) {
		s, a, x := setup(t)
		s.MoveTo(a, ZoneReserves)
		s.G.ResolveStack()
		WantArmor(t, x, 1, "the second check reads the locked zone, not the source's current zone (FR-TGT-003, SVY-R45)")
	})
	t.Run("source leaves the battlefield", func(t *testing.T) {
		s, a, x := setup(t)
		s.G.LeaveBattlefield(a, s.G.EffectiveState(a))
		s.G.ResolveStack()
		WantArmor(t, x, 1, "the locked zone outlives the departed source (FR-ZON-004, SVY-R45)")
	})
}

// Covers: FR-TGT-003
func TestCard_BrokenHornArmorer_TargetLeftZoneIsIllegal(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
	x := s.Put(0, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
	o := s.Put(1, ZoneMainTheater, Unit("O", 2, 4, ability.Keywords{}))
	ScriptTargetIDs(s, x.ID)
	s.G.MoveOnBattlefield(a, ZoneMainTheater)
	s.G.FlushTriggers()
	s.MoveTo(x, ZoneReserves)
	s.G.ResolveStack()
	why := "a target that left the locked zone is illegal at the second check and the clause fizzles (FR-TGT-003)"
	WantArmor(t, x, 0, why)
	WantArmor(t, a, 0, why)
	WantArmor(t, o, 0, why)
}

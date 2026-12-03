package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for a card's own Cornered power (T-0260, SVY-R18): "Cornered: This unit
// has +2 power." While its controller is Cornered (FR-KWD-002e) a face-up
// battlefield asset has +Power Combat Power as a Layer 4 static (FR-LAY-001),
// read by Game.Power. The gate is live and locked for a simultaneous step
// (FR-LAY-003). Synthetic cards come from CorneredCard with
// ability.WhileCornered{Power: 2}.
//
// This file does not compile until ability.WhileCornered has a Power field.

func TestFR_KWD_002e_CorneredPowerOnlyWhileCornered(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, CorneredCard("Highlander", 2, 9, ability.WhileCornered{Power: 2}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	s.WantPower(u, 2, "1 against 1 is not Cornered, so printed power only")
	second := s.Put(1, ZoneMainTheater, Unit("Second Foe", 0, 5, ability.Keywords{}))
	s.WantPower(u, 4, "Cornered (1 against 2): printed 2 plus the Cornered +2")
	s.MoveTo(second, ZoneReserves)
	s.WantPower(u, 2, "no longer Cornered once an enemy leaves the Main Theater")
	if got, want := s.G.Keywords(u), u.Printed().Keywords; !reflect.DeepEqual(got, want) {
		t.Errorf("a Cornered power grants no keywords: got %+v, want printed %+v", got, want)
	}
	s.Put(1, ZoneMainTheater, Unit("Third Foe", 0, 5, ability.Keywords{}))
	if got, want := s.G.Keywords(u), u.Printed().Keywords; !reflect.DeepEqual(got, want) {
		t.Errorf("a Cornered power grants no keywords while Cornered either: got %+v, want printed %+v", got, want)
	}
}

func TestFR_KWD_002e_CorneredPowerInReservesFollowsTheController(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneReserves, CorneredCard("Highlander", 2, 9, ability.WhileCornered{Power: 2}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	s.WantPower(u, 4, "Cornered belongs to the controller (0 against 1 in the Main Theater), wherever the unit is")
	s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	s.WantPower(u, 2, "1 against 1 is not Cornered; Headquarters count for neither side")
}

func TestFR_LAY_001_CorneredPowerAddsBeforeTheClamp(t *testing.T) {
	t.Run("clamp", func(t *testing.T) {
		s := NewScene(t)
		u := s.Put(0, ZoneMainTheater, CorneredCard("Highlander", 1, 9, ability.WhileCornered{Power: 2}))
		s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
		s.Put(1, ZoneMainTheater, Unit("Second Foe", 0, 5, ability.Keywords{}))
		u.Modifiers = []Modifier{{Layer: 5, Power: -4}}
		s.WantPower(u, 0, "1 + 2 - 4 clamps at 0 in Layer 6")
		u.Modifiers = []Modifier{{Layer: 5, Power: -2}}
		s.WantPower(u, 1, "1 + 2 - 2 = 1: the Cornered power is added before the clamp")
	})
	t.Run("with an aura", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneReserves, AuraUnit("Aura", 0, 5, OtherAlliedSame, 1))
		u := s.Put(0, ZoneReserves, CorneredCard("Highlander", 1, 9, ability.WhileCornered{Power: 2}))
		s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
		s.WantPower(u, 4, "printed 1 + aura 1 + Cornered 2: both are Layer 4 and add")
	})
}

func TestFR_LAY_003_SimultaneousDamageLocksCorneredPower(t *testing.T) {
	// Covers: FR-KWD-002e, FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, CorneredCard("Highlander", 1, 20, ability.WhileCornered{Power: 2}))
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 0, 3, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender takes 3 and is destroyed, which evens the counts")
	}
	s.WantDamage(def, 3) // power 1 + Cornered 2, locked for the combat step (FR-LAY-003)
	s.WantPower(att, 1, "after the sweep the counts are 1 against 1: printed power only")
}

func TestFR_ZON_004_SweepRecordsCorneredPowerBeforeAnyLeaves(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, CorneredCard("Highlander", 1, 2, ability.WhileCornered{Power: 2}))
	a := s.Put(1, ZoneMainTheater, Unit("A", 0, 2, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("B", 0, 20, ability.Keywords{}))
	u.Damage, a.Damage = 2, 2
	s.G.DeathSweep()
	if s.Alive(u) || s.Alive(a) {
		t.Fatalf("setup: both lethally damaged assets should be dead")
	}
	lk := s.G.LastKnownEffective(u.ID)
	if lk == nil || lk.Power != 3 {
		t.Errorf("last-known power of the unit = %v, want 3 (printed 1 + Cornered 2): the sweep records every dying asset before any leaves (FR-ZON-004)", lk)
	}
}

func TestFR_ZON_005_FaceDownAssetHasNoCorneredPower(t *testing.T) {
	s := NewScene(t)
	c := CorneredCard("Hidden", 5, 5, ability.WhileCornered{Power: 2})
	f := &Asset{ID: s.Fx.NewID(), Inst: &Instance{ID: s.Fx.NewID(), Card: c, Owner: 0}, Controller: 0, FaceDown: true, Exhausted: true}
	s.Fx.Place(f, ZoneReserves)
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	if got, want := s.G.Power(f), f.Printed().Power; got != want {
		t.Errorf("a face-down asset has no printed abilities, so no Cornered power: power %d, want the face-down printed %d (FR-ZON-005)", got, want)
	}
}

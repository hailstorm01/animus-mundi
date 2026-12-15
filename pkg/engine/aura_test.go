package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/aura_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_LAY_001_AuraEndsWhenSourceLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 2, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{}))
	s.WantPower(a, 3, "the aura applies while its source is on the battlefield")
	src.Damage = 2
	s.G.DeathSweep()
	if s.Alive(src) {
		t.Fatalf("setup: the lethally damaged source should be dead")
	}
	s.WantPower(a, 2, "the aura stops when its source leaves the battlefield")
}

func TestFR_ZON_004_SweepRecordsAuraPowerBeforeAnyLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 2, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 2, ability.Keywords{}))
	src.Damage, a.Damage = 2, 2
	s.G.DeathSweep()
	if s.Alive(src) || s.Alive(a) {
		t.Fatalf("setup: both lethally damaged assets should be dead")
	}
	lk := s.G.LastKnownEffective(a.ID)
	if lk == nil || lk.Power != 3 {
		t.Errorf("last-known power of A = %v, want 3: the sweep records every dying asset before any leaves (FR-ZON-004)", lk)
	}
}

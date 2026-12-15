package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/cornered_power_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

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

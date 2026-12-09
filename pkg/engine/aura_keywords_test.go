package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// The other tests of this file are in ruletests/aura_keywords_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_LAY_001_AuraResistantFollowsSourcesZone(t *testing.T) {
	// SVY-R44, last sentence: a continuous ability uses its source's current zone.
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, ResistAuraHorror("Source", 0, 5, 1))
	a := s.Put(0, ZoneReserves, HorrorUnit("A", 2, 5, 0))
	b := s.Put(0, ZoneMainTheater, HorrorUnit("B", 2, 5, 0))
	s.WantResistant(a, 1, "source in Reserves grants A")
	s.WantResistant(b, 0, "source in Reserves does not grant the Main Theater")
	s.MoveTo(src, ZoneMainTheater)
	s.WantResistant(a, 0, "source in the Main Theater no longer grants Reserves")
	s.WantResistant(b, 1, "source in the Main Theater grants B")
	src.Damage = 5
	s.G.DeathSweep()
	if s.Alive(src) {
		t.Fatalf("setup: the lethally damaged source should be dead")
	}
	s.WantResistant(b, 0, "the grant ends when its source leaves the battlefield")
}

func TestFR_ZON_004_SweepRecordsAuraResistantBeforeAnyLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, ResistAuraHorror("Source", 0, 2, 1))
	a := s.Put(0, ZoneReserves, HorrorUnit("A", 2, 2, 0))
	src.Damage, a.Damage = 2, 2
	s.G.DeathSweep()
	if s.Alive(src) || s.Alive(a) {
		t.Fatalf("setup: both lethally damaged assets should be dead")
	}
	lk := s.G.LastKnownEffective(a.ID)
	if lk == nil || lk.Keywords.Resistant != 1 {
		t.Errorf("last-known Resistant of A = %v, want 1: the sweep records every dying asset before any leaves (FR-ZON-004)", lk)
	}
}

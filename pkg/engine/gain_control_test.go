package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/gain_control_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_KWD_002e_GainedUnitCountsForNewController(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Mine", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe A", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe B", 1, 5, ability.Keywords{}))
	if !s.G.Cornered(0) || s.G.Cornered(1) {
		t.Fatalf("precondition: player 0 Cornered (1 vs 2), player 1 not")
	}
	s.Script(0, Answer{Picks: []int{0}}) // either of player 1's units
	GainOpposing(s)
	if len(s.G.TheaterOf(0)) != 2 || len(s.G.TheaterOf(1)) != 1 {
		t.Fatalf("Main Theater counts %d and %d, want 2 for player 0 and 1 for player 1", len(s.G.TheaterOf(0)), len(s.G.TheaterOf(1)))
	}
	if !s.G.Cornered(1) || s.G.Cornered(0) {
		t.Errorf("Cornered: player 0 %v, player 1 %v; want player 1 only (FR-KWD-002e)", s.G.Cornered(0), s.G.Cornered(1))
	}
}

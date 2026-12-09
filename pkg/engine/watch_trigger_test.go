package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/watch_trigger_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_TGT_001_WatchedSubjectGoneDoesNothing(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A")...)
	ifDoneDraw := DrawN(1)
	ifDoneDraw.IfDone = true
	s.Put(1, ZoneMainTheater, WatcherStructure("Watcher", WatchTrigger(false, KillWatched(), ifDoneDraw)))
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	declareThen(s, s.Attack(att, s.G.Players[1].HQ), func() {
		s.G.FlushTriggers()
		if n := len(s.G.Stack); n != 2 {
			t.Fatalf("the Attack and the watcher's trigger are on the stack: %d items", n)
		}
		s.G.LeaveBattlefield(att, s.G.EffectiveState(att))
	})
	if InHand(s.G.Players[1], cards[0]) {
		t.Errorf("the watched asset left the battlefield, so the kill did nothing and the IfDone step did not run (FR-ZON-004)")
	}
}

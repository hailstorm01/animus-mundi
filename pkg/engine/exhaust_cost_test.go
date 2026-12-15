package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// The other tests of this file are in ruletests/exhaust_cost_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_CAP_001_ExhaustingAnExhaustedAssetDoesNothing(t *testing.T) {
	// Covers: FR-CAP-001
	t.Run("already Exhausted fires nothing", func(t *testing.T) {
		s := NewScene(t)
		w := s.Put(0, ZoneMainTheater, ExhaustWatcher("Watcher"))
		w.Exhausted = true
		s.G.Exhaust(w)
		s.G.ResolveStack()
		s.WantScratches(0, 0, "exhausting an asset that is already Exhausted is not a Readied to Exhausted change, so its exhaust trigger does not fire (SVY-R17)")
		if !w.Exhausted {
			t.Errorf("the asset stays Exhausted")
		}
		s.WantSettled("exhausting an already Exhausted asset")
	})
	t.Run("Readied fires once", func(t *testing.T) {
		s := NewScene(t)
		w := s.Put(0, ZoneMainTheater, ExhaustWatcher("Watcher"))
		s.G.Exhaust(w)
		s.G.ResolveStack()
		s.WantScratches(0, 1, "control: exhausting a Readied asset fires its exhaust trigger once (SVY-R17)")
		if !w.Exhausted {
			t.Errorf("the asset is Exhausted")
		}
	})
}

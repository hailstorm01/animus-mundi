package engine_test

import (
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Card test for Blind Defile: the rest are in cardtests/path_defile_test.go.
// This one calls export_test.go names (FlushTriggers, LeaveBattlefield,
// EffectiveState) and declareThen, so it is a white-box test and stays in
// pkg/engine (ADR 0011).

func TestCard_BlindDefile_DefileGoneBeforeResolutionKillsNothing(t *testing.T) {
	s, d, att := NewDefileScene(t, "Blind Defile")
	s.Script(0)
	s.Script(1, Yes)
	declareThen(s, s.Attack(att, s.G.Players[1].HQ), func() {
		s.G.FlushTriggers()
		if n := len(s.G.Stack); n != 2 {
			t.Fatalf("the Attack and the Defile's trigger are on the stack: %d items", n)
		}
		s.G.LeaveBattlefield(d, s.G.EffectiveState(d))
	})
	if !s.Alive(att) {
		t.Errorf("the Defile left before the trigger resolved, so the self-kill selects nothing and the attacker is not killed (FR-TGT-001, SVY-R49)")
	}
	s.WantDamage(s.G.Players[1].HQ, 3)
}

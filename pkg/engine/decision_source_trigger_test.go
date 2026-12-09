package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/decision_source_trigger_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestDecisionSource_FlushInsideAScopeOrdersWithNone(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, TrigUnit("Source", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1))))
	outer := Unit("Outer", 1, 1, ability.Keywords{})
	s.G.FireHook(AssetSource(src), ability.HookDeploy, nil, nil)
	s.Script(0, Answer{Picks: []int{0, 1}})
	closeOuter := s.G.AskFor(outer)
	s.G.FlushTriggers()
	if s.G.Asking() != outer {
		t.Errorf("after the flush the outer scope is not restored: asking %v, want Outer", s.G.Asking())
	}
	closeOuter()
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideOrder || asks[0].Source != nil {
		t.Errorf("asked %v, want one trigger order with no Source", KindsOf(asks))
	}
}

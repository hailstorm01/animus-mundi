package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/effect_events_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

// A card an earlier step moved out of the discard pile is gone (FR-TGT-003): the
// step doesn't move it again, doesn't count it and logs nothing, so a later move
// never names a card that went into a hand.
func TestEffectEvents_CardNoLongerInTheDiscardPileLogsNothing(t *testing.T) {
	s := NewScene(t)
	inst := s.Give(0, Unit("Relic", 1, 1, ability.Keywords{}))
	r := NewResolution(&StackItem{Controller: 0}, [][]*Instance{{inst}})
	from := len(s.G.Log)
	if n := s.G.RunStep(r, TargetStep(ability.OpPutOnDeck, 0)); n != 0 {
		t.Errorf("the step did %d things, want 0", n)
	}
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the card left the hand")
	}
	if got := EffectEvents(s.G, from, EventCardMove); len(got) != 0 {
		t.Errorf("card-move events %+v, want none", got)
	}
}

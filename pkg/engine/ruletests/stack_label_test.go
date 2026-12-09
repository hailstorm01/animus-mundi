package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0239 (directive #153, FR-ZON-005): one function, StackLabel,
// words what a stack item is, and the place event reads it. An ability names
// its card as both seats see it, so a face-down source shows only the Scratch
// face, and its place event carries no card instance ID. Cards are synthetic;
// player 0 controls.

func TestStackLabel_EachKind(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Open Source", 1, 1, ability.Keywords{}))
	d := s.Give(0, Unit("Deployed", 1, 1, ability.Keywords{}))
	m := s.Give(0, Maneuver("Played", 0, 0, AnotherEffect()))
	gone := s.InDiscard(0, Unit("Gone", 1, 1, ability.Keywords{}))[0]
	for _, tc := range []struct {
		it   *StackItem
		want string
	}{
		{&StackItem{Kind: StackDeploy, Inst: d, Zone: ZoneReserves}, "Deploy of Deployed"},
		{&StackItem{Kind: StackMarch, Source: a.ID, Zone: ZoneMainTheater}, "March"},
		{&StackItem{Kind: StackAttack, Source: a.ID}, "Attack"},
		{&StackItem{Kind: StackScratch}, "Scratch"},
		{&StackItem{Kind: StackManeuver, Inst: m}, "Maneuver Played"},
		{&StackItem{Kind: StackAbility, Source: a.ID, Inst: a.Inst}, "ability of Open Source"},
		{&StackItem{Kind: StackAbility, Source: a.ID, Inst: a.Inst, FromKeyword: ability.KeywordTriggerAggressive}, "Aggressive trigger of Open Source"},
		{&StackItem{Kind: StackAbility, Source: 999, Inst: gone, Tracked: true}, "ability of Gone"},
	} {
		if got := s.G.StackLabel(tc.it); got != tc.want {
			t.Errorf("StackLabel(%v item) = %q, want %q", tc.it.Kind, got, tc.want)
		}
	}
}

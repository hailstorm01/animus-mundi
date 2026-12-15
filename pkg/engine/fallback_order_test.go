package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"sort"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// The other tests of this file are in ruletests/fallback_order_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

func TestFR_MOD_001_TargetTimeoutOrderIsRelativeToTheChoosingPlayer(t *testing.T) {
	// Covers: SVY-R16
	t.Run("trigger controlled by player 1", func(t *testing.T) {
		s := NewScene(t)
		s.EndTurn() // player 1 is active
		s.Put(0, ZoneMainTheater, Structure("P0 Structure", 0, 5, ability.Keywords{}))
		mine := s.Put(1, ZoneMainTheater, Structure("P1 Structure", 0, 5, ability.Keywords{}))
		s.Script(1, Answer{Timeout: true})
		FallbackTrigger(s, 1, ability.AllegianceAny, ability.KindStructure)
		WantOnlyDamaged(t, s, mine, "the choosing player's assets come first, whichever seat that is (SVY-R16)")
	})
	t.Run("chooser is not the active player", func(t *testing.T) {
		s := NewScene(t) // player 0 is active
		hq0 := s.G.Players[0].HQ
		u0 := s.Put(0, ZoneMainTheater, Unit("P0 Unit", 1, 5, ability.Keywords{}))
		r1 := s.Put(1, ZoneReserves, Unit("P1 Reserves", 1, 5, ability.Keywords{}))
		u1 := s.Put(1, ZoneMainTheater, Unit("P1 Theater", 1, 5, ability.Keywords{}))
		options := []Option{{Label: "P0 HQ", Ref: hq0.ID}, {Label: "P0 Unit", Ref: u0.ID},
			{Label: "P1 Reserves", Ref: r1.ID}, {Label: "P1 Theater", Ref: u1.ID}}
		d := Decision{Player: 1, Kind: DecideTarget, Prompt: "target", Options: options, Min: 1, Max: 1}
		if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{2}) {
			t.Errorf("player 1 choosing on player 0's turn picks player 1's own first asset, their Reserves unit: got %v, want [2] (SVY-R16)", got)
		}
		d.Player = 0
		if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{0}) {
			t.Errorf("player 0 choosing picks their own Headquarters: got %v, want [0] (SVY-R16)", got)
		}
	})
}

// Tests for the timeout of a repeated choice (T-0136, SVY-R32, board
// directive #91 (1)). A Repeats decision that times out, gets an invalid
// answer or has no chooser puts every pick on the first option (in fixed order
// for a target choice), never a cycle through the options.

// repeatFallbacks are the three ways a decision falls back to its default.
var repeatFallbacks = []struct {
	name    string
	install func(s *Scene)
}{
	{"timeout", func(s *Scene) { s.Script(0, Answer{Timeout: true}) }},
	{"invalid answer", func(s *Scene) { s.Script(0, Answer{Picks: []int{9}}) }},
	{"no chooser", func(s *Scene) { s.Fx.SetChooser(0, nil) }},
}

func TestFR_MOD_001_RepeatedTargetTimeoutConcentrates(t *testing.T) {
	// Covers: SVY-R32, FR-TGT-001
	for _, tc := range repeatFallbacks {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			theirs := s.Put(1, ZoneMainTheater, Unit("Their Unit", 1, 5, ability.Keywords{}))
			mine := s.Put(0, ZoneMainTheater, Unit("My Unit", 1, 5, ability.Keywords{}))
			tc.install(s)
			options := []Option{{Label: "Their Unit", Ref: theirs.ID}, {Label: "My Unit", Ref: mine.ID}}
			d := Decision{Player: 0, Kind: DecideTarget, Prompt: "target", Options: options, Min: 3, Max: 3, Repeats: true}
			if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{1, 1, 1}) {
				t.Errorf("%s: every repetition lands on the first legal entity in fixed order, the deciding player's own unit: got %v, want [1 1 1] (SVY-R32)", tc.name, got)
			}
		})
	}
}

func TestFR_MOD_001_RepeatedTargetTimeoutTakesOwnHeadquartersFirst(t *testing.T) {
	// Covers: SVY-R16, SVY-R32
	s := NewScene(t)
	theirs := s.Put(1, ZoneMainTheater, Unit("Their Unit", 1, 5, ability.Keywords{}))
	mine := s.Put(0, ZoneMainTheater, Unit("My Theater Unit", 1, 5, ability.Keywords{}))
	hq := s.G.Players[0].HQ
	s.Script(0, Answer{Timeout: true})
	options := []Option{{Label: "Their Unit", Ref: theirs.ID}, {Label: "My Theater Unit", Ref: mine.ID}, {Label: "My HQ", Ref: hq.ID}}
	d := Decision{Player: 0, Kind: DecideTarget, Prompt: "target", Options: options, Min: 2, Max: 2, Repeats: true}
	if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{2, 2}) {
		t.Errorf("both repetitions land on the deciding player's Headquarters, first in fixed order: got %v, want [2 2] (SVY-R16, SVY-R32)", got)
	}
}

func TestFR_MOD_001_RepeatedModeTimeoutTakesFirstListed(t *testing.T) {
	// Covers: SVY-R32
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	d := Decision{Player: 0, Kind: DecideMode, Prompt: "modes", Options: []Option{{Label: "A"}, {Label: "B"}}, Min: 3, Max: 3, Repeats: true}
	if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{0, 0, 0}) {
		t.Errorf("a repeatable mode times out to the first listed mode every time: got %v, want [0 0 0] (directive #91 (1))", got)
	}
}

func TestFR_MOD_001_NonRepeatedFallbackUnchanged(t *testing.T) {
	// Covers: SVY-R16
	t.Run("target", func(t *testing.T) {
		s := NewScene(t)
		theirs := s.Put(1, ZoneMainTheater, Unit("Their Unit", 1, 5, ability.Keywords{}))
		mine := s.Put(0, ZoneMainTheater, Unit("My Theater Unit", 1, 5, ability.Keywords{}))
		reserve := s.Put(0, ZoneReserves, Unit("My Reserves Unit", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Timeout: true})
		options := []Option{{Label: "Their Unit", Ref: theirs.ID}, {Label: "My Theater Unit", Ref: mine.ID}, {Label: "My Reserves Unit", Ref: reserve.ID}}
		d := Decision{Player: 0, Kind: DecideTarget, Prompt: "target", Options: options, Min: 2, Max: 2}
		got := append([]int(nil), s.G.Choose(d)...)
		sort.Ints(got)
		if !reflect.DeepEqual(got, []int{1, 2}) {
			t.Errorf("without Repeats the first two legal options in fixed order are picked, distinct (own Reserves, own Main Theater): got %v, want indexes 1 and 2 (SVY-R16)", got)
		}
	})
	t.Run("mode", func(t *testing.T) {
		s := NewScene(t)
		s.Script(0, Answer{Timeout: true})
		d := Decision{Player: 0, Kind: DecideMode, Prompt: "modes", Options: []Option{{Label: "A"}, {Label: "B"}, {Label: "C"}}, Min: 2, Max: 2}
		if got := s.G.Choose(d); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("without Repeats a mode timeout picks the first two listed: got %v, want [0 1] (FR-MOD-001 sec. 6)", got)
		}
	})
}

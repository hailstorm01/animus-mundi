package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the fixed-order fallback of a mandatory target choice (T-0056,
// FR-MOD-001 sec. 6, SVY-R16, board directive #47 part 3). A timeout, a
// missing chooser or an invalid answer selects the first Min legal options in
// fixed order: the choosing player's assets before the opponent's; within each
// player the Headquarters, then Reserves, then the Main Theater, each zone in
// the order its assets entered it. Nothing about the pick is random.
// Cards here are synthetic: a unit's deploy trigger deals 2 damage to one
// chosen target. The trigger's source unit enters its controller's Reserves
// last, so it is itself an option whenever the filter allows that unit.

func TestFR_MOD_001_TargetTimeoutPicksOwnAssetBeforeOpponents(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	theirs := s.Put(1, ZoneMainTheater, Structure("Their Structure", 0, 5, ability.Keywords{})) // older ID
	mine := s.Put(0, ZoneMainTheater, Structure("My Structure", 0, 5, ability.Keywords{}))
	if theirs.ID >= mine.ID {
		t.Fatalf("setup: the opponent's structure must be older (lower ID)")
	}
	s.Script(0, Answer{Timeout: true})
	FallbackTrigger(s, 0, ability.AllegianceAny, ability.KindStructure)
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("two options are asked once: %d", n)
	}
	WantOnlyDamaged(t, s, mine, "the choosing player's own assets come before the opponent's, even when older (SVY-R16)")
}

func TestFR_MOD_001_TargetTimeoutPicksHeadquartersThenReservesThenMainTheater(t *testing.T) {
	// Covers: SVY-R16
	t.Run("Headquarters first", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // oldest
		s.Put(0, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Timeout: true})
		FallbackTrigger(s, 0, ability.AllegianceAllied, ability.KindUnit|ability.KindHeadquarters)
		WantOnlyDamaged(t, s, s.G.Players[0].HQ, "the Headquarters comes before Reserves and the Main Theater (SVY-R16)")
	})
	t.Run("Reserves before Main Theater", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // oldest
		r := s.Put(0, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Timeout: true})
		FallbackTrigger(s, 0, ability.AllegianceAllied, ability.KindUnit)
		WantOnlyDamaged(t, s, r, "Reserves come before the Main Theater, even for an older Main Theater unit (SVY-R16)")
	})
}

func TestFR_MOD_001_TargetTimeoutOrdersAZoneByArrivalNotByID(t *testing.T) {
	// Covers: SVY-R16, SVY-R7
	s := NewScene(t)
	older := s.Put(1, ZoneReserves, Unit("Older Unit", 1, 5, ability.Keywords{}))
	newer := s.Put(1, ZoneMainTheater, Unit("Newer Unit", 1, 5, ability.Keywords{}))
	s.MoveTo(older, ZoneMainTheater) // enters the Main Theater after the newer unit
	if older.ID >= newer.ID {
		t.Fatalf("setup: the moved unit must have the lower ID")
	}
	s.Script(0, Answer{Timeout: true})
	FallbackTrigger(s, 0, ability.AllegianceOpposing, ability.KindUnit)
	WantOnlyDamaged(t, s, newer, "within a zone, assets are ordered by arrival, not by ID (SVY-R16, SVY-R7)")
}

func TestFR_MOD_001_TargetTimeoutOrdersOpponentsAssetsTheSameWay(t *testing.T) {
	// Covers: SVY-R16
	t.Run("Headquarters before Reserves", func(t *testing.T) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // oldest
		s.Put(1, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Timeout: true})
		FallbackTrigger(s, 0, ability.AllegianceOpposing, ability.KindUnit|ability.KindHeadquarters)
		WantOnlyDamaged(t, s, s.G.Players[1].HQ, "the opponent's Headquarters comes before their Reserves and Main Theater (SVY-R16)")
	})
	t.Run("Reserves before Main Theater", func(t *testing.T) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // oldest
		r := s.Put(1, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Timeout: true})
		FallbackTrigger(s, 0, ability.AllegianceOpposing, ability.KindUnit)
		WantOnlyDamaged(t, s, r, "the opponent's Reserves come before their Main Theater (SVY-R16)")
	})
}

func TestFR_MOD_001_TargetNoChooserAndInvalidAnswerPickLikeATimeout(t *testing.T) {
	// Covers: SVY-R16
	for _, tc := range []struct {
		name    string
		install func(s *Scene)
	}{
		{"timeout", func(s *Scene) { s.Script(0, Answer{Timeout: true}) }},
		{"no chooser", func(s *Scene) { s.Fx.SetChooser(0, nil) }},
		{"out of range", func(s *Scene) { s.Script(0, Answer{Picks: []int{9}}) }},
		{"negative", func(s *Scene) { s.Script(0, Answer{Picks: []int{-1}}) }},
		{"too many", func(s *Scene) { s.Script(0, Answer{Picks: []int{0, 1}}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			s.Put(0, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // oldest
			r := s.Put(0, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
			tc.install(s)
			FallbackTrigger(s, 0, ability.AllegianceAllied, ability.KindUnit)
			WantOnlyDamaged(t, s, r, tc.name+" picks the first legal target in fixed order (FR-MOD-001 sec. 6, SVY-R16)")
		})
	}
}

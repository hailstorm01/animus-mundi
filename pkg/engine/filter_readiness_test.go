package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0333 (FR-TGT-001, FR-TGT-003, FR-MNV-001; SVY-R29, SVY-R57): a
// filter's readiness criterion, Readied or Exhausted. Cards are synthetic.
// Player 0 is the active player.

// readinessSlot is a Maneuver's one exactly-one target slot with filter f.
func readinessSlot(f ability.Filter) []ability.Target {
	return []ability.Target{{Filter: f}}
}

// readinessManeuver is a free Maneuver healing 1 damage on its one chosen slot.
func readinessManeuver(f ability.Filter) *Card {
	return Maneuver("Readiness Probe", 0, 0, ability.Effect{
		Targets: readinessSlot(f),
		Steps: []ability.Step{{Op: ability.OpHeal, Amount: ability.Value{N: 1},
			Subject: ability.SubjectTarget, Target: 0}},
	})
}

// readinessOptions enacts a Maneuver with filter f and returns the one target
// question put to player 0.
func readinessOptions(t *testing.T, s *Scene, f ability.Filter) Decision {
	t.Helper()
	inst := s.Give(0, readinessManeuver(f))
	return EnactAsk(t, s, inst, Answer{Picks: []int{0}})
}

func TestFR_TGT_001_ExhaustedCriterionOffersOnlyExhaustedAssets(t *testing.T) {
	s := NewScene(t)
	exMain := Exhausted(s.Put(0, ZoneMainTheater, Unit("Exhausted Main", 1, 5, ability.Keywords{})))
	exRes := Exhausted(s.Put(0, ZoneReserves, Unit("Exhausted Reserve", 1, 5, ability.Keywords{})))
	s.Put(0, ZoneMainTheater, Unit("Readied", 1, 5, ability.Keywords{}))
	exStruct := Exhausted(s.Put(0, ZoneMainTheater, Structure("Exhausted Wall", 0, 9, ability.Keywords{})))
	scratch := Exhausted(s.PutScratch(0))
	hq0 := Exhausted(s.G.Players[0].HQ)
	Exhausted(s.Put(1, ZoneMainTheater, Unit("Their Exhausted", 1, 5, ability.Keywords{})))
	Exhausted(s.G.Players[1].HQ)
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessExhausted})
	WantOptions(t, d, "an Exhausted allied asset offers only Exhausted allied assets (FR-TGT-001)",
		exMain, exRes, exStruct, scratch, hq0)
}

func TestFR_TGT_001_ReadiedCriterionOffersOnlyReadiedAssets(t *testing.T) {
	s := NewScene(t)
	r1 := s.Put(0, ZoneMainTheater, Unit("Readied One", 1, 5, ability.Keywords{}))
	r2 := s.Put(0, ZoneReserves, Unit("Readied Two", 1, 5, ability.Keywords{}))
	Exhausted(s.Put(0, ZoneMainTheater, Unit("Exhausted", 1, 5, ability.Keywords{})))
	st := s.Put(0, ZoneMainTheater, Structure("Readied Wall", 0, 9, ability.Keywords{}))
	Exhausted(s.PutScratch(0))
	hq0 := s.G.Players[0].HQ
	hq0.Exhausted = false
	s.Put(1, ZoneMainTheater, Unit("Their Readied", 1, 5, ability.Keywords{}))
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessReadied})
	WantOptions(t, d, "a Readied allied asset offers only Readied allied assets (FR-TGT-001)", r1, r2, st, hq0)
}

func TestFR_TGT_001_NoReadinessCriterionOffersEitherState(t *testing.T) {
	// Covers: SVY-R57
	s := NewScene(t)
	ready := s.Put(0, ZoneMainTheater, Unit("Readied", 1, 5, ability.Keywords{}))
	tired := Exhausted(s.Put(0, ZoneMainTheater, Unit("Exhausted", 1, 5, ability.Keywords{})))
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit})
	WantOptions(t, d, "a filter that prints no readiness applies none (FR-TGT-001, SVY-R57)", ready, tired)
}

func TestFR_TGT_001_ReadinessAndOtherCriteriaAreAConjunction(t *testing.T) {
	s := NewScene(t)
	mine := Exhausted(s.Put(0, ZoneMainTheater, Unit("My Exhausted", 1, 5, ability.Keywords{})))
	theirs := Exhausted(s.Put(1, ZoneMainTheater, Unit("Their Exhausted", 1, 5, ability.Keywords{})))
	s.Put(0, ZoneMainTheater, Unit("Readied", 1, 5, ability.Keywords{}))
	Exhausted(s.PutScratch(0))
	Exhausted(s.Put(0, ZoneMainTheater, Structure("Exhausted Wall", 0, 9, ability.Keywords{})))
	d := readinessOptions(t, s, ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchExcluded,
		Readiness: ability.ReadinessExhausted})
	WantOptions(t, d, "an asset must meet every printed criterion: Exhausted and a face-up unit (FR-TGT-001)", mine, theirs)
}

func TestFR_MNV_001_ExhaustedSlotNeedsAnExhaustedAsset(t *testing.T) {
	// Covers: SVY-R29
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("One", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("Two", 1, 5, ability.Keywords{}))
	inst := s.Give(0, readinessManeuver(ability.Filter{Allegiance: ability.AllegianceAllied,
		Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}))
	if OffersEnact(s.G, inst) {
		t.Errorf("an exactly-one slot needs a legal entity: with only Readied allied units the Enact is not offered (SVY-R29)")
	}
	a.Exhausted = true
	if !OffersEnact(s.G, inst) {
		t.Errorf("with an Exhausted allied unit the slot has a legal entity, so the Enact is offered (SVY-R29)")
	}
}

func TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped(t *testing.T) {
	s := NewScene(t)
	chosen := Exhausted(s.Put(0, ZoneMainTheater, Unit("Chosen", 1, 5, ability.Keywords{})))
	other := Exhausted(s.Put(0, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{})))
	f := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}
	inst := s.Give(0, Maneuver("Readiness Strike", 0, 0, ability.Effect{
		Targets: readinessSlot(f),
		Steps:   []ability.Step{DmgTo(1, 0)},
	}))
	ChooseAsset(s, chosen)
	r := &Recorder{}
	r.OnEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Readiness Strike" {
			chosen.Exhausted = false
		}
	}
	s.Fx.SetObserver(r)
	s.Do(EnactAction(inst))
	if chosen.Exhausted {
		t.Fatalf("setup: the chosen asset should have been readied at the Maneuver's placement")
	}
	s.WantDamage(chosen, 0)
	s.WantDamage(other, 0)
	if n := len(EffectEvents(s.G, 0, EventDamage)); n != 0 {
		t.Errorf("a target that no longer meets the criterion is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

func TestFR_TGT_001_ReadinessCriterionOnAnUntargetedStep(t *testing.T) {
	s := NewScene(t)
	src := s.EffectSource(ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 1},
		Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit,
			Readiness: ability.ReadinessExhausted}})
	e1 := Exhausted(s.Put(0, ZoneMainTheater, Unit("Tired One", 1, 5, ability.Keywords{})))
	e2 := Exhausted(s.Put(0, ZoneReserves, Unit("Tired Two", 1, 5, ability.Keywords{})))
	ready := s.Put(0, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
	s.Do(Activate(src, 0))
	s.WantDamage(e1, 1)
	s.WantDamage(e2, 1)
	s.WantDamage(ready, 0)
	s.WantDamage(src, 0)
}

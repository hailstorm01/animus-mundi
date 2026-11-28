package engine

import (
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
	return maneuver("Readiness Probe", 0, 0, ability.Effect{
		Targets: readinessSlot(f),
		Steps: []ability.Step{{Op: ability.OpHeal, Amount: ability.Value{N: 1},
			Subject: ability.SubjectTarget, Target: 0}},
	})
}

// exhausted exhausts a and returns it.
func exhausted(a *Asset) *Asset {
	a.Exhausted = true
	return a
}

// readinessOptions enacts a Maneuver with filter f and returns the one target
// question put to player 0.
func readinessOptions(t *testing.T, s *scene, f ability.Filter) Decision {
	t.Helper()
	inst := s.give(0, readinessManeuver(f))
	s.script(0, Answer{Picks: []int{0}})
	s.do(enactAction(inst))
	return targetAsk(t, s)
}

func TestFR_TGT_001_ExhaustedCriterionOffersOnlyExhaustedAssets(t *testing.T) {
	s := newScene(t)
	exMain := exhausted(s.put(0, ZoneMainTheater, unit("Exhausted Main", 1, 5, ability.Keywords{})))
	exRes := exhausted(s.put(0, ZoneReserves, unit("Exhausted Reserve", 1, 5, ability.Keywords{})))
	s.put(0, ZoneMainTheater, unit("Readied", 1, 5, ability.Keywords{}))
	exStruct := exhausted(s.put(0, ZoneMainTheater, structure("Exhausted Wall", 0, 9, ability.Keywords{})))
	scratch := exhausted(s.putScratch(0))
	hq0 := exhausted(s.g.Players[0].HQ)
	exhausted(s.put(1, ZoneMainTheater, unit("Their Exhausted", 1, 5, ability.Keywords{})))
	exhausted(s.g.Players[1].HQ)
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessExhausted})
	wantOptions(t, d, "an Exhausted allied asset offers only Exhausted allied assets (FR-TGT-001)",
		exMain, exRes, exStruct, scratch, hq0)
}

func TestFR_TGT_001_ReadiedCriterionOffersOnlyReadiedAssets(t *testing.T) {
	s := newScene(t)
	r1 := s.put(0, ZoneMainTheater, unit("Readied One", 1, 5, ability.Keywords{}))
	r2 := s.put(0, ZoneReserves, unit("Readied Two", 1, 5, ability.Keywords{}))
	exhausted(s.put(0, ZoneMainTheater, unit("Exhausted", 1, 5, ability.Keywords{})))
	st := s.put(0, ZoneMainTheater, structure("Readied Wall", 0, 9, ability.Keywords{}))
	exhausted(s.putScratch(0))
	hq0 := s.g.Players[0].HQ
	hq0.Exhausted = false
	s.put(1, ZoneMainTheater, unit("Their Readied", 1, 5, ability.Keywords{}))
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessReadied})
	wantOptions(t, d, "a Readied allied asset offers only Readied allied assets (FR-TGT-001)", r1, r2, st, hq0)
}

func TestFR_TGT_001_NoReadinessCriterionOffersEitherState(t *testing.T) {
	// Covers: SVY-R57
	s := newScene(t)
	ready := s.put(0, ZoneMainTheater, unit("Readied", 1, 5, ability.Keywords{}))
	tired := exhausted(s.put(0, ZoneMainTheater, unit("Exhausted", 1, 5, ability.Keywords{})))
	d := readinessOptions(t, s, ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit})
	wantOptions(t, d, "a filter that prints no readiness applies none (FR-TGT-001, SVY-R57)", ready, tired)
}

func TestFR_TGT_001_ReadinessAndOtherCriteriaAreAConjunction(t *testing.T) {
	s := newScene(t)
	mine := exhausted(s.put(0, ZoneMainTheater, unit("My Exhausted", 1, 5, ability.Keywords{})))
	theirs := exhausted(s.put(1, ZoneMainTheater, unit("Their Exhausted", 1, 5, ability.Keywords{})))
	s.put(0, ZoneMainTheater, unit("Readied", 1, 5, ability.Keywords{}))
	exhausted(s.putScratch(0))
	exhausted(s.put(0, ZoneMainTheater, structure("Exhausted Wall", 0, 9, ability.Keywords{})))
	d := readinessOptions(t, s, ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchExcluded,
		Readiness: ability.ReadinessExhausted})
	wantOptions(t, d, "an asset must meet every printed criterion: Exhausted and a face-up unit (FR-TGT-001)", mine, theirs)
}

func TestFR_MNV_001_ExhaustedSlotNeedsAnExhaustedAsset(t *testing.T) {
	// Covers: SVY-R29
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, unit("One", 1, 5, ability.Keywords{}))
	s.put(0, ZoneMainTheater, unit("Two", 1, 5, ability.Keywords{}))
	inst := s.give(0, readinessManeuver(ability.Filter{Allegiance: ability.AllegianceAllied,
		Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}))
	if offersEnact(s.g, inst) {
		t.Errorf("an exactly-one slot needs a legal entity: with only Readied allied units the Enact is not offered (SVY-R29)")
	}
	a.Exhausted = true
	if !offersEnact(s.g, inst) {
		t.Errorf("with an Exhausted allied unit the slot has a legal entity, so the Enact is offered (SVY-R29)")
	}
}

func TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped(t *testing.T) {
	s := newScene(t)
	chosen := exhausted(s.put(0, ZoneMainTheater, unit("Chosen", 1, 5, ability.Keywords{})))
	other := exhausted(s.put(0, ZoneMainTheater, unit("Other", 1, 5, ability.Keywords{})))
	f := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}
	inst := s.give(0, maneuver("Readiness Strike", 0, 0, ability.Effect{
		Targets: readinessSlot(f),
		Steps:   []ability.Step{dmgTo(1, 0)},
	}))
	chooseAsset(s, chosen)
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Readiness Strike" {
			chosen.Exhausted = false
		}
	}
	s.g.obs = r
	s.do(enactAction(inst))
	if chosen.Exhausted {
		t.Fatalf("setup: the chosen asset should have been readied at the Maneuver's placement")
	}
	s.wantDamage(chosen, 0)
	s.wantDamage(other, 0)
	if n := len(effectEvents(s.g, 0, EventDamage)); n != 0 {
		t.Errorf("a target that no longer meets the criterion is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

func TestFR_TGT_001_ReadinessCriterionOnAnUntargetedStep(t *testing.T) {
	s := newScene(t)
	src := s.effectSource(ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 1},
		Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit,
			Readiness: ability.ReadinessExhausted}})
	e1 := exhausted(s.put(0, ZoneMainTheater, unit("Tired One", 1, 5, ability.Keywords{})))
	e2 := exhausted(s.put(0, ZoneReserves, unit("Tired Two", 1, 5, ability.Keywords{})))
	ready := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	s.do(activate(src, 0))
	s.wantDamage(e1, 1)
	s.wantDamage(e2, 1)
	s.wantDamage(ready, 0)
	s.wantDamage(src, 0)
}

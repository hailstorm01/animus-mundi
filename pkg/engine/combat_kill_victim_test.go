package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the combat-kill victim filter (T-0344): a combat-kill trigger may name
// what it must have killed, judged against the trigger's controller and source
// when the attacker's combat damage leaves the defender lethal (FR-CBT-002 Step 3,
// the combat-kill event carries victim_asset_id). A kill that does not match fires
// nothing, so it is no firing for a per-turn limit (FR-TRN-001).
//
// This file does not compile until ability.Trigger has a Victim field.

// victimTrigger is a combat-kill trigger that Scratches 1, with the given victim filter.
func victimTrigger(v *ability.Filter, maxPerTurn int) ability.Trigger {
	tr := CombatKillTrigger(ScratchN(1))
	tr.Victim = v
	tr.MaxPerTurn = maxPerTurn
	return tr
}

func TestFR_CBT_002_CombatKillVictimFilterFiresOnAMatchingKill(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Slayer", 3, 9, ability.Keywords{},
		victimTrigger(&ability.Filter{Kinds: ability.KindUnit}, 0)))
	def := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the combat damage")
	}
	s.WantScratches(0, 1, "the attacker killed a unit, which matches the trigger's victim filter, so it fires (FR-CBT-002 Step 3)")
}

func TestFR_CBT_002_CombatKillVictimFilterSkipsAKillItDoesNotMatch(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Wrecker", 3, 9, ability.Keywords{},
		victimTrigger(&ability.Filter{Kinds: ability.KindUnit}, 0),
		CombatKillTrigger(ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Structure("Bunker", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the structure is destroyed by the combat damage")
	}
	s.WantScratches(0, 1, "a structure kill does not match the unit-only victim filter, so only the unfiltered trigger fires (FR-CBT-002 Step 3)")
}

func TestFR_CBT_002_CombatKillVictimFilterReadsTheDefendersStats(t *testing.T) {
	// Covers: FR-CBT-002
	cases := []struct {
		name  string
		power int
		want  int
	}{
		{"power 2 matches power at most 2", 2, 1},
		{"power 3 does not match power at most 2", 3, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			att := s.Put(0, ZoneMainTheater, Striker("Slayer", 3, 9, ability.Keywords{},
				victimTrigger(&ability.Filter{Kinds: ability.KindUnit, Stat: ability.StatPower, AtMost: 2}, 0)))
			def := s.Put(1, ZoneMainTheater, Unit("Victim", tc.power, 3, ability.Keywords{}))
			s.Do(s.Attack(att, def))
			if s.Alive(def) {
				t.Fatalf("precondition: the defender is destroyed by the combat damage")
			}
			s.WantScratches(0, tc.want, "the victim filter judges the killed defender's power against the bound (FR-CBT-002 Step 3)")
		})
	}
}

func TestFR_CBT_002_CombatKillVictimAllegianceIsRelativeToTheTriggersController(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Slayer", 3, 9, ability.Keywords{},
		victimTrigger(&ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, 0)))
	def := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the combat damage")
	}
	s.WantScratches(0, 0, "an opposing unit is not allied to the trigger's controller, so an allied-only victim filter does not match (FR-CBT-002 Step 3)")
}

func TestFR_TRN_001_CombatKillVictimMismatchDoesNotCountTowardMaxPerTurn(t *testing.T) {
	// Covers: FR-TRN-001, FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Slayer", 3, 9, ability.Keywords{},
		victimTrigger(&ability.Filter{Kinds: ability.KindUnit}, 1)))
	bunker := s.Put(1, ZoneMainTheater, Structure("Bunker", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, bunker))
	if s.Alive(bunker) {
		t.Fatalf("precondition: the structure is destroyed by the combat damage")
	}
	s.WantScratches(0, 0, "the structure kill does not match the victim filter, so the trigger does not fire")
	att.Exhausted = false
	def := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the unit is destroyed by the combat damage")
	}
	s.WantScratches(0, 1, "a kill that did not match fired nothing, so it used none of the trigger's one firing this turn (FR-TRN-001)")
}

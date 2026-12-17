package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for a destruction replacement applying at most once per sweep (T-0106,
// board directive #81): FR-REP-003 and SVY-R24 (a replacement applies at most
// once to a given asset per kill step or per death sweep), FR-REP-001 (death
// sweep passes, SVY-R23 controller choice) and FR-LAY-002 (the death sweep).
//
// Cards are synthetic. A "damage-instead" source is a structure printing: if
// another allied unit would be destroyed, deal 1 damage to this instead. The
// unit then stays on the battlefield, so it stays lethal if it was lethal.

func damageInsteadReplacement() ability.Replacement {
	return ability.Replacement{
		Event:  ability.WouldBeDestroyed,
		Filter: OtherAlliedUnits,
		Steps: []ability.Step{
			{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectSelf},
		},
	}
}

// damageInsteadStructure has enough Health to take every point the tests deal it.
func damageInsteadStructure() *Card {
	c := Structure("Damage Instead", 1, 10, ability.Keywords{})
	c.Ability = &ability.Def{Replacements: []ability.Replacement{damageInsteadReplacement()}}
	return c
}

func wantInvariants(t *testing.T, s *Scene) {
	t.Helper()
	if err := s.G.CheckInvariants(); err != nil {
		t.Errorf("invariants after the sweep: %v, want none: no lethal asset survives the death sweep (FR-LAY-002, SVY-R24)", err)
	}
}

func TestFR_REP_003_ReplacementAppliesOncePerSweep(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, damageInsteadStructure())
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Sweep(0, OtherAlliedUnits)
	WantReplaced(t, s, u)
	if s.Alive(u) || !InDiscardPile(s.G.Players[0], u.Inst) {
		t.Errorf("the replacement does not apply to the unit again, so the sweep's next pass destroys it (FR-REP-003, SVY-R24)")
	}
	s.WantDamage(src, 1)
	wantInvariants(t, s)
}

func TestFR_REP_003_NextPassAppliesAnotherReplacement(t *testing.T) {
	// SVY-R24, SVY-R23: the controller is asked in the first pass, where both
	// apply. In the second pass only the other one applies, so nothing is asked.
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, damageInsteadStructure())
	b := s.Put(0, ZoneMainTheater, damageInsteadStructure())
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{1}})
	s.Sweep(0, OtherAlliedUnits)
	asks := ReplacementAsks(s, 0)
	if len(asks) != 1 {
		t.Fatalf("player 0 was asked %d replacement questions, want 1: only the first pass has two applicable replacements (SVY-R23, SVY-R24)", len(asks))
	}
	WantOffered(t, asks[0], a.ID, b.ID)
	WantReplaced(t, s, u, u)
	if got := ReplaceSources(s); len(got) != 2 || got[0] != b.ID || got[1] != a.ID {
		t.Errorf("replace events' sources = %v, want [%d %d]: the chosen B first, then A in the next pass (SVY-R23, SVY-R24)", got, b.ID, a.ID)
	}
	if s.Alive(u) || !InDiscardPile(s.G.Players[0], u.Inst) {
		t.Errorf("both replacements have applied, so the third pass destroys the unit (FR-REP-003, SVY-R24)")
	}
	s.WantDamage(a, 1)
	s.WantDamage(b, 1)
	wantInvariants(t, s)
}

func TestFR_REP_003_ReplacementThatHealsSaves(t *testing.T) {
	s := NewScene(t)
	src := Structure("Healing Guardian", 1, 10, ability.Keywords{})
	src.Ability = &ability.Def{Replacements: []ability.Replacement{{
		Event:  ability.WouldBeDestroyed,
		Filter: OtherAlliedUnits,
		Steps: []ability.Step{
			{Op: ability.OpHeal, Amount: ability.Value{N: 5}, Subject: ability.SubjectReplaced},
		},
	}}}
	s.Put(0, ZoneMainTheater, src)
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Sweep(0, OtherAlliedUnits)
	WantReplaced(t, s, u)
	if !s.Alive(u) {
		t.Fatalf("a replacement that clears the unit's damage saves it: it stays on the battlefield (FR-REP-001, FR-REP-003)")
	}
	s.WantDamage(u, 0)
	if n := EventSeq(s, "destroy", u.ID); n != 0 {
		t.Errorf("the unit is not lethal afterwards, so it is not destroyed, got destroy at seq %d (FR-REP-001)", n)
	}
	wantInvariants(t, s)
}

func TestFR_REP_003_KillThenSweepAppliesAgain(t *testing.T) {
	// SVY-R24: each kill step is its own window. One item damages the unit to
	// 0 Current Health and kills it; the replacement applies to the kill, then
	// once more at the sweep after the item, then the next pass destroys it.
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, damageInsteadStructure())
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Killer(0, AllDamage(1, OtherAlliedUnits), KillStep(OtherAlliedUnits))
	WantReplaced(t, s, u, u)
	if s.Alive(u) || !InDiscardPile(s.G.Players[0], u.Inst) {
		t.Errorf("the unit is destroyed in the sweep's next pass after both applications (FR-REP-003, SVY-R24)")
	}
	s.WantDamage(src, 2)
	wantInvariants(t, s)
}

func TestFR_REP_003_ReplacementSavesFromAKill(t *testing.T) {
	// SVY-R24 / FR-REP-001: a killed unit with Health left is not lethal after
	// the replacement, so it is saved.
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, damageInsteadStructure())
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 3, ability.Keywords{}))
	s.Killer(0, KillStep(OtherAlliedUnits))
	WantReplaced(t, s, u)
	if !s.Alive(u) {
		t.Fatalf("a kill replaced by damage to the source leaves a unit with Health left on the battlefield (FR-REP-001)")
	}
	s.WantDamage(u, 0)
	s.WantDamage(src, 1)
	wantInvariants(t, s)
}

package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// alliedHorrorSame is "allied Horror units in the same zone".
var alliedHorrorSame = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Subtypes: []string{"Horror"}, ZoneRef: ability.ZoneRefSame}

// resistAuraHorror is a Horror unit printing "allied Horror units in the same
// zone have Resistant n" (the filter includes the source).
func resistAuraHorror(name string, power, health, n int) *Card {
	c := HorrorUnit(name, power, health, 0)
	c.Ability = &ability.Def{Statics: []ability.Static{{Kind: ability.StaticAura, Filter: alliedHorrorSame, Keywords: ability.Keywords{Resistant: n}}}}
	return c
}

// Covers: SVY-R44
func TestFR_LAY_001_AuraGrantsResistantToMatchesInSameZone(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, resistAuraHorror("Source", 0, 5, 1))
	other := s.Put(0, ZoneReserves, HorrorUnit("Other Horror", 2, 5, 0))
	plain := s.Put(0, ZoneReserves, Unit("Plain", 2, 5, ability.Keywords{}))
	main := s.Put(0, ZoneMainTheater, HorrorUnit("Main Horror", 2, 5, 0))
	foe := s.Put(1, ZoneReserves, HorrorUnit("Foe Horror", 2, 5, 0))
	s.WantResistant(src, 1, "without other the source is in its own filter")
	s.WantResistant(other, 1, "another allied Horror unit in the zone has the grant")
	s.WantResistant(plain, 0, "a non-Horror unit does not match")
	s.WantResistant(main, 0, "a Horror unit in another zone does not match")
	s.WantResistant(foe, 0, "an opposing Horror unit does not match an allied aura")
	s.WantPower(src, 0, "a keyword grant adds no power")
	s.WantPower(other, 2, "a keyword grant adds no power")
	s.WantPower(plain, 2, "a keyword grant adds no power")
	s.WantPower(main, 2, "a keyword grant adds no power")
	s.WantPower(foe, 2, "a keyword grant adds no power")
}

func TestFR_LAY_001_AuraResistantAddsToPrintedAndStacks(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, resistAuraHorror("Source", 0, 5, 1))
	tough := s.Put(0, ZoneReserves, HorrorUnit("Tough Horror", 2, 5, 2))
	s.WantResistant(tough, 3, "the grant adds to printed Resistant 2")
	src2 := s.Put(0, ZoneReserves, resistAuraHorror("Source 2", 0, 5, 1))
	s.WantResistant(src, 2, "each source includes itself and the other")
	s.WantResistant(src2, 2, "each source includes itself and the other")
	s.WantResistant(tough, 4, "two grants and printed Resistant 2 sum")
}

func TestFR_LAY_001_AuraResistantFollowsSourcesZone(t *testing.T) {
	// SVY-R44, last sentence: a continuous ability uses its source's current zone.
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, resistAuraHorror("Source", 0, 5, 1))
	a := s.Put(0, ZoneReserves, HorrorUnit("A", 2, 5, 0))
	b := s.Put(0, ZoneMainTheater, HorrorUnit("B", 2, 5, 0))
	s.WantResistant(a, 1, "source in Reserves grants A")
	s.WantResistant(b, 0, "source in Reserves does not grant the Main Theater")
	s.MoveTo(src, ZoneMainTheater)
	s.WantResistant(a, 0, "source in the Main Theater no longer grants Reserves")
	s.WantResistant(b, 1, "source in the Main Theater grants B")
	src.Damage = 5
	s.G.DeathSweep()
	if s.Alive(src) {
		t.Fatalf("setup: the lethally damaged source should be dead")
	}
	s.WantResistant(b, 0, "the grant ends when its source leaves the battlefield")
}

func TestFR_LAY_001_FaceDownSourceGrantsNoKeyword(t *testing.T) {
	s := NewScene(t)
	down := s.PutScratch(0)
	down.Inst.Card = resistAuraHorror("Hidden Aura", 0, 5, 1)
	s.MoveTo(down, ZoneReserves)
	ally := s.Put(0, ZoneReserves, HorrorUnit("Ally", 2, 5, 0))
	s.WantResistant(ally, 0, "a face-down asset has no abilities, so its printed aura grants nothing")
}

// Covers: FR-KWD-002b
func TestFR_REP_004_AuraResistantReducesDamage(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, resistAuraHorror("Source", 0, 5, 1))
	d := s.Put(1, ZoneMainTheater, HorrorUnit("D", 0, 5, 0))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 3, 5, ability.Keywords{}))
	s.Do(s.Attack(att, d))
	s.WantDamage(d, 2)
	if e := DamageEvent(t, s, d); e.Resistant != 1 || e.Amount != 2 {
		t.Errorf("damage event = %+v, want Resistant 1 and amount 2 (Stage 2 subtracts total Resistant)", e)
	}
}

func TestFR_ZON_004_SweepRecordsAuraResistantBeforeAnyLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneReserves, resistAuraHorror("Source", 0, 2, 1))
	a := s.Put(0, ZoneReserves, HorrorUnit("A", 2, 2, 0))
	src.Damage, a.Damage = 2, 2
	s.G.DeathSweep()
	if s.Alive(src) || s.Alive(a) {
		t.Fatalf("setup: both lethally damaged assets should be dead")
	}
	lk := s.G.LastKnownEffective(a.ID)
	if lk == nil || lk.Keywords.Resistant != 1 {
		t.Errorf("last-known Resistant of A = %v, want 1: the sweep records every dying asset before any leaves (FR-ZON-004)", lk)
	}
}

// Covers: FR-LAY-001
func TestFR_LAY_001_AuraGrantsAnyKeywordSet(t *testing.T) {
	s := NewScene(t)
	srcCard := Unit("Source", 0, 5, ability.Keywords{})
	srcCard.Ability = &ability.Def{Statics: []ability.Static{{
		Kind:     ability.StaticAura,
		Filter:   ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame},
		Keywords: ability.Keywords{Ward: true, Resistant: 1},
	}}}
	s.Put(0, ZoneReserves, srcCard)
	printed := s.Put(0, ZoneReserves, Unit("Printed", 2, 5, ability.Keywords{Resistant: 1}))
	away := s.Put(0, ZoneMainTheater, Unit("Away", 2, 5, ability.Keywords{}))
	if kw := s.G.Keywords(printed); !kw.Ward || kw.Resistant != 2 {
		t.Errorf("same-zone unit: Ward %v Resistant %d, want Ward and Resistant 2", kw.Ward, kw.Resistant)
	}
	if kw := s.G.Keywords(away); kw.Ward || kw.Resistant != 0 {
		t.Errorf("other-zone unit: Ward %v Resistant %d, want neither", kw.Ward, kw.Resistant)
	}
}

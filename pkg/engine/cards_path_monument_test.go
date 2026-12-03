package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Card tests for Ancestral Monument (T-0263), written from the CSV rules text in
// data/cards/units-and-structures-path.csv:22: Path Structure (Tower),
// Requisition 4, Tactics 0, Main Theater, power 0, Health 9,
// "Other allied assets in the same zone have Cornered: Resistant 1."
// Rules: FR-KWD-002e (Cornered, SVY-R18), FR-LAY-001 (continuous, dynamic),
// FR-LAY-003 (the lock), FR-KWD-002b and FR-REP-004 Stage 2 (Resistant),
// SVY-R44 (a continuous ability uses its source's current zone).

// Covers: FR-KWD-002e, FR-LAY-001, SVY-R18
func TestCard_AncestralMonument_OtherAlliedAssetsInItsZoneWhileCornered(t *testing.T) {
	s := NewScene(t)
	mon := s.Put(0, ZoneMainTheater, s.Card("Ancestral Monument"))
	u := s.Put(0, ZoneMainTheater, Unit("U", 2, 5, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("St", 0, 5, ability.Keywords{}))
	r := s.Put(0, ZoneReserves, Unit("R", 2, 5, ability.Keywords{}))
	foes := s.Foes(3)

	s.WantResistant(u, 0, "3 against 3 is not Cornered, so the grant is not active")
	s.WantResistant(st, 0, "3 against 3 is not Cornered, so the grant is not active")

	extra := s.Put(1, ZoneMainTheater, Unit("Extra Foe", 0, 5, ability.Keywords{}))
	s.WantResistant(u, 1, "3 against 4: Cornered, an other allied unit in the zone has Resistant 1")
	s.WantResistant(st, 1, "3 against 4: Cornered, an other allied structure in the zone has Resistant 1")
	s.WantResistant(r, 0, "an allied unit in another zone is not matched")
	s.WantResistant(mon, 0, "Other: the Monument does not grant itself")
	for _, f := range append(foes, extra) {
		s.WantResistant(f, 0, "a foe is not allied")
	}
	s.WantPower(mon, 0, "the grant adds no power to the Monument")
	s.WantPower(u, 2, "the grant adds no power")

	s.MoveTo(extra, ZoneReserves)
	s.WantResistant(u, 0, "3 against 3: no longer Cornered, so the grant ends")
	s.WantResistant(st, 0, "3 against 3: no longer Cornered, so the grant ends")
	s.WantPower(mon, 0, "the grant adds no power")
	s.WantPower(u, 2, "the grant adds no power")
}

// Covers: FR-REP-004, FR-KWD-002b, FR-KWD-002e
func TestCard_AncestralMonument_AddsToPrintedResistant(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, s.Card("Ancestral Monument"))
	a := s.Put(0, ZoneMainTheater, Unit("Armored", 2, 5, ability.Keywords{Resistant: 2}))
	s.Foes(3)
	s.WantResistant(a, 3, "Cornered (2 against 3): printed Resistant 2 plus the granted 1")
}

// Covers: SVY-R44
func TestCard_AncestralMonument_FollowsItsZone(t *testing.T) {
	s := NewScene(t)
	mon := s.Put(0, ZoneMainTheater, s.Card("Ancestral Monument"))
	u := s.Put(0, ZoneMainTheater, Unit("U", 2, 5, ability.Keywords{}))
	r := s.Put(0, ZoneReserves, Unit("R", 2, 5, ability.Keywords{}))
	s.Foes(3)
	s.WantResistant(u, 1, "Cornered (2 against 3), same zone as the Monument")
	s.WantResistant(r, 0, "Reserves is not the Monument's zone")
	s.MoveTo(mon, ZoneReserves)
	s.WantResistant(r, 1, "still Cornered (1 against 3); the Monument is now in Reserves, so R matches")
	s.WantResistant(u, 0, "the Monument left the Main Theater, so U no longer matches")
}

// Covers: FR-KWD-002b, FR-REP-004, FR-LAY-003, FR-KWD-002e
func TestCard_AncestralMonument_CorneredUnitTakesOneLess(t *testing.T) {
	run := func(t *testing.T, extraAttackers int, want int) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, s.Card("Ancestral Monument"))
		d := s.Put(1, ZoneMainTheater, Unit("D", 0, 5, ability.Keywords{}))
		att := s.Put(0, ZoneMainTheater, Unit("Attacker", 3, 5, ability.Keywords{}))
		for i := 0; i < extraAttackers; i++ {
			s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
		}
		s.Do(s.Attack(att, d))
		s.WantDamage(d, want)
	}
	t.Run("cornered", func(t *testing.T) {
		run(t, 2, 2) // 3 against 2: player 1 Cornered, Resistant 1 reduces 3 to 2
	})
	t.Run("not cornered", func(t *testing.T) {
		run(t, 1, 3) // 2 against 2: not Cornered, full 3
	})
}

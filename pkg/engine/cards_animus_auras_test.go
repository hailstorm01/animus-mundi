package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0259 (Hulking Incongruity) and T-0257, the same-zone power auras Animoceps Stalk, Animoceps Node
// and Melodic Pummeler (FR-LAY-001, FR-TGT-001 SVY-R44, FR-ZON-001). Player 0
// is the active player. Expected power is printed power plus the aura.

// auraSub is a unit with the given subtypes.
func auraSub(name string, power int, subs ...string) *Card {
	c := Unit(name, power, 5, ability.Keywords{})
	c.Subtypes = subs
	return c
}

func TestCard_AnimocepsStalk_OtherAlliedAssetsInItsZone(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	stalk := s.Put(0, ZoneMainTheater, s.Card("Animoceps Stalk"))
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Reserve Ally", 2, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	s.WantPower(u, 3, "an allied unit in the Stalk's zone has +1 power")
	s.WantPower(st, 1, "an allied structure in the Stalk's zone has +1 power (any asset)")
	s.WantPower(stalk, 1, "the Stalk says other, so it does not buff itself")
	s.WantPower(res, 2, "an allied unit in Reserves is not in the Stalk's zone")
	s.WantPower(foe, 2, "an opposing unit is not allied")
}

func TestCard_AnimocepsStalk_TwoStalksBuffEachOther(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, s.Card("Animoceps Stalk"))
	b := s.Put(0, ZoneMainTheater, s.Card("Animoceps Stalk"))
	s.WantPower(a, 2, "the other Stalk buffs this one")
	s.WantPower(b, 2, "the other Stalk buffs this one")
}

func TestCard_AnimocepsStalk_FollowsItsZone(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-001 (SVY-R44, last sentence)
	s := NewScene(t)
	stalk := s.Put(0, ZoneMainTheater, s.Card("Animoceps Stalk"))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("B", 2, 5, ability.Keywords{}))
	s.MoveTo(stalk, ZoneReserves)
	foe := s.Put(1, ZoneReserves, Unit("Foe", 2, 5, ability.Keywords{}))
	s.WantPower(a, 2, "the Stalk left the Main Theater")
	s.WantPower(b, 3, "the Stalk is now in player 0's Reserves")
	s.WantPower(foe, 2, "player 1's Reserves are not player 0's Reserves")
}

func TestCard_AnimocepsNode_AlliedUnitsInItsZone(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	node := s.Put(0, ZoneMainTheater, s.Card("Animoceps Node"))
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	scratch := s.PutScratch(0)
	s.MoveTo(scratch, ZoneMainTheater)
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 1, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Reserve Ally", 2, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	s.WantPower(u, 3, "an allied unit in the Node's zone has +1 power")
	s.WantPower(scratch, 2, "a face-down Scratch Company (power 1) is a unit")
	s.WantPower(node, 3, "the Node is a structure, so it does not buff itself")
	s.WantPower(st, 1, "an allied structure is not a unit")
	s.WantPower(res, 2, "an allied unit in Reserves is not in the Node's zone")
	s.WantPower(foe, 2, "an opposing unit is not allied")
}

func TestCard_AnimocepsNode_FollowsItsZone(t *testing.T) {
	// Covers: FR-TGT-001 (SVY-R44)
	s := NewScene(t)
	node := s.Put(0, ZoneMainTheater, s.Card("Animoceps Node"))
	main := s.Put(0, ZoneMainTheater, Unit("Main", 2, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Res", 2, 5, ability.Keywords{}))
	s.MoveTo(node, ZoneReserves)
	s.WantPower(res, 3, "the Node is now in Reserves")
	s.WantPower(main, 2, "the Node left the Main Theater")
}

func TestCard_MelodicPummeler_AlliedHorrorUnitsInItsZone(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	pum := s.Put(0, ZoneReserves, s.Card("Melodic Pummeler"))
	h := s.Put(0, ZoneReserves, auraSub("Horror", 3, "Horror"))
	multi := s.Put(0, ZoneReserves, auraSub("Treefolk Horror", 3, "Treefolk", "Horror"))
	plain := s.Put(0, ZoneReserves, auraSub("Plain", 3, "Treefolk"))
	hs := Structure("Horror Wall", 3, 5, ability.Keywords{})
	hs.Subtypes = []string{"Horror"}
	hstruct := s.Put(0, ZoneReserves, hs)
	mainH := s.Put(0, ZoneMainTheater, auraSub("Main Horror", 3, "Horror"))
	foeH := s.Put(1, ZoneReserves, auraSub("Foe Horror", 3, "Horror"))
	s.WantPower(pum, 5, "the Pummeler is a Horror unit in its own zone, so it buffs itself")
	s.WantPower(h, 4, "an allied Horror unit in the zone has +1 power")
	s.WantPower(multi, 4, "any one matching subtype is enough")
	s.WantPower(plain, 3, "a non-Horror unit gains nothing")
	s.WantPower(hstruct, 3, "a Horror structure is not a unit")
	s.WantPower(mainH, 3, "a Horror unit in another zone gains nothing")
	s.WantPower(foeH, 3, "an opposing Horror unit gains nothing")
}

func TestCard_MelodicPummeler_FollowsItsZone(t *testing.T) {
	// Covers: FR-TGT-001 (SVY-R44)
	s := NewScene(t)
	pum := s.Put(0, ZoneReserves, s.Card("Melodic Pummeler"))
	mainH := s.Put(0, ZoneMainTheater, auraSub("Main Horror", 3, "Horror"))
	resH := s.Put(0, ZoneReserves, auraSub("Res Horror", 3, "Horror"))
	s.MoveTo(pum, ZoneMainTheater)
	s.WantPower(mainH, 4, "the Pummeler is now in the Main Theater")
	s.WantPower(resH, 3, "the Pummeler left Reserves")
	s.WantPower(pum, 5, "the Pummeler still buffs itself")
}

func TestCard_HulkingIncongruity_AlliedHorrorUnitsInItsZone(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	inc := s.Put(0, ZoneReserves, s.Card("Hulking Incongruity"))
	h := s.Put(0, ZoneReserves, auraSub("Horror", 3, "Horror"))
	multi := s.Put(0, ZoneReserves, auraSub("Treefolk Horror", 3, "Treefolk", "Horror"))
	plain := s.Put(0, ZoneReserves, auraSub("Plain", 3, "Treefolk"))
	hs := Structure("Horror Wall", 3, 5, ability.Keywords{})
	hs.Subtypes = []string{"Horror"}
	hstruct := s.Put(0, ZoneReserves, hs)
	mainH := s.Put(0, ZoneMainTheater, auraSub("Main Horror", 3, "Horror"))
	foeH := s.Put(1, ZoneReserves, auraSub("Foe Horror", 3, "Horror"))
	s.WantResistant(inc, 1, "the Incongruity is a Horror unit in its own zone, so it covers itself")
	s.WantResistant(h, 1, "an allied Horror unit in the zone has Resistant 1")
	s.WantResistant(multi, 1, "any one matching subtype is enough")
	s.WantResistant(plain, 0, "a non-Horror unit gains nothing")
	s.WantResistant(hstruct, 0, "a Horror structure is not a unit")
	s.WantResistant(mainH, 0, "a Horror unit in another zone gains nothing")
	s.WantResistant(foeH, 0, "an opposing Horror unit gains nothing")
	s.WantPower(inc, 2, "the Incongruity keeps its printed power 2")
	s.WantPower(h, 3, "the grant adds Resistant, not power")
}

func TestCard_HulkingIncongruity_AddsToPrintedResistant(t *testing.T) {
	// Covers: FR-REP-004
	s := NewScene(t)
	s.Put(0, ZoneReserves, s.Card("Hulking Incongruity"))
	h := s.Put(0, ZoneReserves, HorrorUnit("Armoured Horror", 3, 5, 2))
	s.WantResistant(h, 3, "printed Resistant 2 plus the aura's 1 is the total subtracted in Stage 2")
}

func TestCard_HulkingIncongruity_FollowsItsZone(t *testing.T) {
	// Covers: FR-TGT-001 (SVY-R44)
	s := NewScene(t)
	inc := s.Put(0, ZoneReserves, s.Card("Hulking Incongruity"))
	mainH := s.Put(0, ZoneMainTheater, auraSub("Main Horror", 3, "Horror"))
	resH := s.Put(0, ZoneReserves, auraSub("Res Horror", 3, "Horror"))
	s.MoveTo(inc, ZoneMainTheater)
	s.WantResistant(mainH, 1, "the Incongruity is now in the Main Theater")
	s.WantResistant(resH, 0, "the Incongruity left Reserves")
	s.WantResistant(inc, 1, "the Incongruity still covers itself")
}

func TestCard_HulkingIncongruity_CoveredUnitTakesOneLess(t *testing.T) {
	// Covers: FR-KWD-002b, FR-REP-004
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, s.Card("Hulking Incongruity"))
	d := s.Put(1, ZoneMainTheater, HorrorUnit("D", 0, 5, 0))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 3, 5, ability.Keywords{}))
	s.Do(s.Attack(att, d))
	s.WantDamage(d, 2)
}

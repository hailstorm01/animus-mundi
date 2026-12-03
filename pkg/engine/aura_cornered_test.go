package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for an aura's Cornered grant (T-0262, FR-KWD-002e, SVY-R18): "Other
// allied assets in the same zone have Cornered: Resistant 1." Every asset the
// aura's Filter matches has the aura's WhileCornered only while that asset's
// controller is Cornered; its keywords are a Layer 3 grant and its power Layer 4
// (FR-LAY-001). Cards are synthetic.
//
// This file does not compile until ability.Static has a Cornered field.

// corneredAura is a unit printing the aura "assets matching f have Cornered: c".
func corneredAura(name string, power, health int, f ability.Filter, c ability.WhileCornered) *Card {
	card := Unit(name, power, health, ability.Keywords{})
	card.Ability = &ability.Def{Statics: []ability.Static{{Kind: ability.StaticAura, Filter: f, Cornered: c}}}
	return card
}

// monument is "other allied assets in the same zone have Cornered: Resistant 1".
func monument(name string) *Card {
	return corneredAura(name, 0, 9, OtherAlliedSame, ability.WhileCornered{Keywords: ability.Keywords{Resistant: 1}})
}

func TestFR_KWD_002e_AuraCorneredGrantOnlyWhileCornered(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, monument("Source"))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{}))
	s.Foes(1)
	s.WantResistant(a, 0, "2 against 1 in the Main Theater: player 0 is not Cornered, so the grant is not active")
	more := s.Foes(2)
	s.WantResistant(a, 1, "2 against 3: player 0 is Cornered, so the matched asset has the aura's Cornered Resistant 1")
	s.MoveTo(more[0], ZoneReserves)
	s.WantResistant(a, 0, "2 against 2: no longer Cornered, so the grant ends")
	s.WantResistant(src, 0, "Other: the source is not matched by its own aura")
	s.WantPower(a, 2, "a Cornered keyword grant adds no power")
	s.WantPower(src, 0, "a Cornered keyword grant adds no power")
}

func TestFR_LAY_001_AuraCorneredGrantMatchesFilter(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, monument("Source"))
	unitMT := s.Put(0, ZoneMainTheater, Unit("Unit", 2, 5, ability.Keywords{}))
	structMT := s.Put(0, ZoneMainTheater, Structure("Struct", 0, 5, ability.Keywords{}))
	unitRes := s.Put(0, ZoneReserves, Unit("Reserve Unit", 2, 5, ability.Keywords{}))
	foes := s.Foes(4)
	s.WantResistant(unitMT, 1, "3 against 4: Cornered, allied unit in the source's zone matches")
	s.WantResistant(structMT, 1, "zero Kinds matches an allied structure too")
	s.WantResistant(unitRes, 0, "an allied unit in another zone does not match (SVY-R44)")
	s.WantResistant(foes[0], 0, "an opposing unit is not allied")

	// Player 1's own source: player 1 is not Cornered (4 against 3, then more).
	s.Put(1, ZoneMainTheater, monument("Foe Source"))
	s.WantResistant(foes[0], 0, "player 1 has 5 against 3 and is not Cornered, even though player 0 is")
	s.WantResistant(unitMT, 1, "player 0's own grant is unaffected by player 1's source")
}

func TestFR_LAY_001_AuraCorneredGrantAddsToOwnCornered(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, monument("Source"))
	own := CorneredCard("Own", 2, 9, ability.WhileCornered{Keywords: ability.Keywords{Resistant: 1}})
	own.Keywords.Resistant = 1
	u := s.Put(0, ZoneMainTheater, own)
	s.Foes(3)
	s.WantResistant(u, 3, "printed 1, its own Cornered 1 and the aura's Cornered 1 sum")
	s.Put(0, ZoneMainTheater, monument("Second Source"))
	s.Foes(1) // keep player 0 Cornered: 3 against 4
	s.WantResistant(u, 4, "two Cornered grants add to printed and own")

	t.Run("power", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, corneredAura("Source", 0, 9, OtherAlliedSame, ability.WhileCornered{Power: 2}))
		u := s.Put(0, ZoneMainTheater, Unit("U", 2, 9, ability.Keywords{}))
		foes := s.Foes(3)
		s.WantPower(u, 4, "Cornered: printed 2 plus the aura's Cornered power 2 (Layer 4)")
		s.MoveTo(foes[0], ZoneReserves)
		s.WantPower(u, 2, "2 against 2: not Cornered, so printed power only")
	})
}

func TestFR_ZON_005_AuraCorneredGrantFaceDown(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	s.Put(0, ZoneReserves, monument("Source"))
	down := s.PutScratch(0)
	s.WantResistant(down, 1, "player 0 is Cornered (0 against 1); a face-down asset receives the grant though its face has no Ability")

	t.Run("face-down source", func(t *testing.T) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
		hidden := s.PutScratch(0)
		hidden.Inst.Card = monument("Hidden Aura")
		ally := s.Put(0, ZoneReserves, Unit("Ally", 2, 5, ability.Keywords{}))
		s.WantResistant(ally, 0, "a face-down source has no abilities, so its printed aura grants nothing")
	})
}

func TestFR_LAY_003_AuraCorneredResistantLockedForCombat(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, monument("Source"))
	d := s.Put(1, ZoneMainTheater, Unit("D", 5, 5, ability.Keywords{}))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 3, 1, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("P1", 0, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("P2", 0, 5, ability.Keywords{}))
	s.WantResistant(d, 1, "3 against 2: player 1 is Cornered, so D has the aura's Resistant 1")
	s.Do(s.Attack(att, d))
	if s.Alive(att) {
		t.Fatalf("precondition: the attacker takes 5 and dies")
	}
	s.WantDamage(d, 2)
	if e := DamageEvent(t, s, d); e.Resistant != 1 || e.Amount != 2 {
		t.Errorf("damage event = %+v, want Resistant 1 and amount 2: Cornered is locked for the simultaneous damage step (FR-LAY-003)", e)
	}
	s.WantResistant(d, 0, "after the sweep it is 2 against 2, so the grant has ended")
}

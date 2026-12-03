package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

func TestFR_LAY_001_AuraBuffsOtherAlliedInSameZone(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Reserve Ally", 2, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	s.WantPower(u, 3, "an allied unit in the source zone gains the aura")
	s.WantPower(st, 1, "an allied structure in the source zone gains the aura")
	s.WantPower(res, 2, "an allied unit in another zone gains nothing")
	s.WantPower(foe, 2, "an opposing asset gains nothing from an allied aura")
	s.WantPower(src, 1, "an aura that says other excludes its source")
	s.WantPower(s.G.Players[0].HQ, 3, "the Headquarters Zone is not the source zone")
}

func TestFR_LAY_001_AuraIncludesSourceWithoutOther(t *testing.T) {
	s := NewScene(t)
	horror := func(name string, power int) *Card {
		c := Unit(name, power, 5, ability.Keywords{})
		c.Subtypes = []string{"Horror"}
		return c
	}
	f := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Subtypes: []string{"Horror"}, ZoneRef: ability.ZoneRefSame}
	srcCard := horror("Horror Source", 4)
	srcCard.Ability = &ability.Def{Statics: []ability.Static{AuraStatic(f, 1)}}
	src := s.Put(0, ZoneReserves, srcCard)
	other := s.Put(0, ZoneReserves, horror("Other Horror", 2))
	plain := s.Put(0, ZoneReserves, Unit("Plain", 2, 5, ability.Keywords{}))
	wall := s.Put(0, ZoneReserves, Structure("Wall", 0, 5, ability.Keywords{}))
	s.WantPower(src, 5, "without other the source is in its own filter")
	s.WantPower(other, 3, "another allied Horror unit in the zone gains the aura")
	s.WantPower(plain, 2, "a non-Horror unit does not match the subtype")
	s.WantPower(wall, 0, "a structure does not match the unit kind")
}

func TestFR_LAY_001_AuraFollowsSourcesCurrentZone(t *testing.T) {
	// SVY-R44, last sentence (FR-TGT-001): a continuous ability uses its source current zone.
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("B", 2, 5, ability.Keywords{}))
	s.WantPower(a, 3, "source in Main Theater buffs A")
	s.WantPower(b, 2, "source in Main Theater does not buff Reserves")
	s.MoveTo(src, ZoneReserves)
	s.WantPower(a, 2, "source in Reserves no longer buffs the Main Theater")
	s.WantPower(b, 3, "source in Reserves buffs B")
	s.MoveTo(src, ZoneMainTheater)
	s.WantPower(a, 3, "source back in Main Theater buffs A again")
	s.WantPower(b, 2, "source back in Main Theater no longer buffs B")
}

func TestFR_LAY_001_AuraAppliesToLaterArrivals(t *testing.T) {
	// FR-LAY-001: auras evaluate dynamically across board state changes.
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	late := s.Put(0, ZoneMainTheater, Unit("Late", 2, 5, ability.Keywords{}))
	s.WantPower(late, 3, "an asset entering the zone afterwards has the aura at once")
	mover := s.Put(0, ZoneReserves, Unit("Mover", 2, 5, ability.Keywords{}))
	s.WantPower(mover, 2, "in Reserves the mover has no aura")
	s.MoveTo(mover, ZoneMainTheater)
	s.WantPower(mover, 3, "moving into the zone gains the aura on arrival")
	s.MoveTo(mover, ZoneReserves)
	s.WantPower(mover, 2, "moving out of the zone loses the aura")
}

func TestFR_LAY_001_AuraEndsWhenSourceLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 2, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{}))
	s.WantPower(a, 3, "the aura applies while its source is on the battlefield")
	src.Damage = 2
	s.G.DeathSweep()
	if s.Alive(src) {
		t.Fatalf("setup: the lethally damaged source should be dead")
	}
	s.WantPower(a, 2, "the aura stops when its source leaves the battlefield")
}

func TestFR_ZON_001_AuraSameZoneReservesAreOwn(t *testing.T) {
	s := NewScene(t)
	f := ability.Filter{Other: true, ZoneRef: ability.ZoneRefSame}
	src := s.Put(0, ZoneReserves, AuraUnit("Aura", 1, 5, f, 1))
	mine := s.Put(0, ZoneReserves, Unit("Mine", 2, 5, ability.Keywords{}))
	theirs := s.Put(1, ZoneReserves, Unit("Theirs", 2, 5, ability.Keywords{}))
	s.WantPower(mine, 3, "the source own Reserves is its zone")
	s.WantPower(theirs, 2, "the opponent Reserves is a different zone (FR-ZON-001)")
	s.MoveTo(src, ZoneMainTheater)
	shared := s.Put(1, ZoneMainTheater, Unit("Shared", 2, 5, ability.Keywords{}))
	s.WantPower(shared, 3, "the Main Theater is shared, so an opposing unit there is in the same zone")
}

func TestFR_LAY_001_FaceDownSourceHasNoAura(t *testing.T) {
	s := NewScene(t)
	down := s.PutScratch(0)
	down.Inst.Card = AuraUnit("Hidden Aura", 1, 5, OtherAlliedSame, 1)
	s.MoveTo(down, ZoneMainTheater)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	s.WantPower(ally, 2, "a face-down asset has no abilities, so its printed aura does nothing")

	s2 := NewScene(t)
	s2.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	sc := s2.PutScratch(0)
	s2.MoveTo(sc, ZoneMainTheater)
	s2.WantPower(sc, 2, "a face-down Scratch Company still receives a face-up source aura")
}

func TestFR_LAY_001_AurasStackAndClampAfterLayer5(t *testing.T) {
	s := NewScene(t)
	s1 := s.Put(0, ZoneMainTheater, AuraUnit("Aura 1", 1, 5, OtherAlliedSame, 1))
	s2 := s.Put(0, ZoneMainTheater, AuraUnit("Aura 2", 1, 5, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	s.WantPower(a, 3, "two auras add")
	s.WantPower(s1, 2, "each source gains the other aura")
	s.WantPower(s2, 2, "each source gains the other aura")
	a.Modifiers = []Modifier{{Layer: 5, Power: -3}}
	s.WantPower(a, 0, "Layer 1 + Layer 4 + Layer 5 = 0")
	a.Modifiers = []Modifier{{Layer: 5, Power: -5}}
	s.WantPower(a, 0, "Layer 6 clamps the sum of Layers 1, 4 and 5 at 0, not each layer")
}

func TestFR_LAY_001_AuraFollowsSourcesController(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	mine := s.Put(0, ZoneMainTheater, Unit("Mine", 2, 5, ability.Keywords{}))
	u := s.Put(1, ZoneMainTheater, Unit("U", 2, 5, ability.Keywords{}))
	s.WantPower(u, 2, "an opposing unit gets no allied aura")
	s.WantPower(mine, 3, "setup: the controller unit has the aura")
	src.Controller = 1
	s.WantPower(u, 3, "allied is relative to the source current controller")
	s.WantPower(mine, 2, "the former controller unit loses the aura")
}

func TestFR_CBT_002_AuraPowerDealsCombatDamage(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 5, OtherAlliedSame, 1))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 5, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 0, 10, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 3)
}

func TestFR_ZON_004_SweepRecordsAuraPowerBeforeAnyLeaves(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, AuraUnit("Aura", 1, 2, OtherAlliedSame, 1))
	a := s.Put(0, ZoneMainTheater, Unit("A", 2, 2, ability.Keywords{}))
	src.Damage, a.Damage = 2, 2
	s.G.DeathSweep()
	if s.Alive(src) || s.Alive(a) {
		t.Fatalf("setup: both lethally damaged assets should be dead")
	}
	lk := s.G.LastKnownEffective(a.ID)
	if lk == nil || lk.Power != 3 {
		t.Errorf("last-known power of A = %v, want 3: the sweep records every dying asset before any leaves (FR-ZON-004)", lk)
	}
}

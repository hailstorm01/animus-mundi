package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0302 (FR-MNV-001, FR-TGT-002, FR-REP-004, FR-LAY-002): the
// Concordia Maneuver Seismic Instability, loaded from data/cards. Player 0
// enacts; player 1 is the opponent.
//
// Seismic Instability: "Deal 3 damage to all assets in the Main Theater." /
// "Deal 4 damage to all structures in the Main Theater."

func TestCard_SeismicInstability_ThreeToEveryUnitInTheMainTheater(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	enemy := s.Put(1, ZoneMainTheater, Unit("E1", 1, 9, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	for _, a := range []*Asset{enemy, ally} {
		s.WantDamage(a, 3)
		if n := DamageEventsOn(s, a); n != 1 {
			t.Errorf("a unit is hit by the first line only: %d damage events, want 1 (FR-MNV-001)", n)
		}
	}
}

func TestCard_SeismicInstability_StructuresTakeBothInstances(t *testing.T) {
	// Covers: FR-REP-004
	s := NewScene(t)
	enemy := s.Put(1, ZoneMainTheater, Structure("EWall", 0, 20, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 20, ability.Keywords{}))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	for _, a := range []*Asset{enemy, ally} {
		s.WantDamage(a, 7)
		if n := DamageEventsOn(s, a); n != 2 {
			t.Errorf("a structure takes 3 and then 4 as two instances: %d damage events, want 2 (FR-REP-004)", n)
		}
		var raws []int
		for _, e := range DamageEvents(s.G.Log) {
			if e.Target == a.ID {
				raws = append(raws, e.Raw)
			}
		}
		if len(raws) != 2 || raws[0] != 3 || raws[1] != 4 {
			t.Errorf("a structure takes the 3 instance and then the 4 instance, in log order: raw damage %v, want [3 4] (FR-REP-004)", raws)
		}
	}
}

func TestCard_SeismicInstability_ReservesAndHeadquartersUntouched(t *testing.T) {
	// Covers: FR-TGT-002
	s := NewScene(t)
	var untouched []*Asset
	for p := PlayerID(0); p < 2; p++ {
		untouched = append(untouched,
			s.Put(p, ZoneReserves, Unit("RUnit", 1, 9, ability.Keywords{})),
			s.Put(p, ZoneReserves, Structure("RWall", 0, 9, ability.Keywords{})),
			s.PutScratch(p),
			s.G.Players[p].HQ)
	}
	s.Put(1, ZoneMainTheater, Unit("E1", 1, 9, ability.Keywords{}))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	for _, a := range untouched {
		s.WantDamage(a, 0)
		if n := DamageEventsOn(s, a); n != 0 {
			t.Errorf("%s is in Reserves or a Headquarters, not the Main Theater: %d damage events, want 0 (FR-MNV-001)", a, n)
		}
	}
}

func TestCard_SeismicInstability_ScratchCompanyInTheMainTheaterIsAUnit(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	sc := s.PutScratch(1)
	sc.Inst.Card = Structure("Hidden Wall", 0, 9, ability.Keywords{})
	s.MoveTo(sc, ZoneMainTheater)
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	if n := DamageEventsOn(s, sc); n != 1 {
		t.Errorf("a face-down Scratch Company is a unit whatever its hidden card: %d damage events, want 1 (FR-ZON-005)", n)
	}
	if s.Alive(sc) {
		t.Errorf("a 1-health Scratch Company takes 3 and dies in the sweep")
	}
}

func TestCard_SeismicInstability_ResistantAppliesToEachInstance(t *testing.T) {
	// Covers: FR-KWD-002b
	s := NewScene(t)
	wall := s.Put(1, ZoneMainTheater, Structure("Resistant Wall", 0, 20, ability.Keywords{Resistant: 1}))
	soft := s.Put(1, ZoneMainTheater, Unit("Soft", 1, 20, ability.Keywords{Resistant: -1}))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	s.WantDamage(wall, 5) // 3-1 and 4-1
	s.WantDamage(soft, 4) // 3+1
}

func TestCard_SeismicInstability_ArmorAbsorbsAcrossBothInstances(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	wall := s.Put(1, ZoneMainTheater, Structure("Armored Wall", 0, 20, ability.Keywords{Armor: 5}))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	if wall.Armor != 0 {
		t.Errorf("Armor 5 absorbs the first 3 and 2 of the second 4: Armor %d, want 0 (FR-KWD-002k)", wall.Armor)
	}
	s.WantDamage(wall, 2)
}

func TestCard_SeismicInstability_LethalStructureStillTakesTheSecondInstance(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	wall := s.Put(1, ZoneMainTheater, Structure("Frail Wall", 0, 3, ability.Keywords{}))
	dies := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 3, ability.Keywords{}))
	lives := s.Put(1, ZoneMainTheater, Unit("Sturdy", 1, 4, ability.Keywords{}))
	inst := EnactFor(s, "Seismic Instability")
	s.Do(EnactAction(inst))
	if n := DamageEventsOn(s, wall); n != 2 {
		t.Errorf("death is swept only after the Maneuver finishes, so the structure takes both instances: %d damage events, want 2 (FR-LAY-002)", n)
	}
	if s.Alive(wall) || s.Alive(dies) {
		t.Errorf("a 3-health structure and a 3-health unit die in the sweep after it resolves")
	}
	if !s.Alive(lives) {
		t.Errorf("a 4-health unit survives 3 damage")
	}
	opp := s.G.Players[1]
	if !InDiscardPile(opp, wall.Inst) || !InDiscardPile(opp, dies.Inst) {
		t.Errorf("dead assets go to their owner's discard pile")
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the resolved Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_SeismicInstability_UnbowedStructureTriggersTwice(t *testing.T) {
	// Covers: FR-KWD-002a
	s := NewScene(t)
	wallCard := Structure("Bowed Wall", 0, 20, ability.Keywords{})
	wallCard.Ability = &ability.Def{Triggers: []ability.Trigger{Unbowed(nil, ScratchN(1))}}
	s.Put(1, ZoneMainTheater, wallCard)
	s.Put(0, ZoneMainTheater, Striker("Bowed Unit", 1, 20, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	s.WantScratches(1, 2, "the structure takes two damage instances, so its Unbowed triggers twice (FR-KWD-002a)")
	s.WantScratches(0, 1, "the unit takes one damage instance, so its Unbowed triggers once (FR-KWD-002a)")
}

func TestCard_SeismicInstability_AsksNothing(t *testing.T) {
	// Covers: FR-TGT-002, FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 9, ability.Keywords{Ward: true}))
	s.Script(0)
	s.Script(1)
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	for p := PlayerID(0); p < 2; p++ {
		if got := s.Asked(p); len(got) != 0 {
			t.Errorf("\"all\" is not targeted: player %d was asked %d decisions, want none (FR-TGT-002)", p, len(got))
		}
	}
	s.WantDamage(ward, 3)
}

func TestCard_SeismicInstability_EnactableWithAnEmptyMainTheater(t *testing.T) {
	// Covers: SVY-R29
	s := NewScene(t)
	res := s.Put(1, ZoneReserves, Unit("RUnit", 1, 9, ability.Keywords{}))
	inst := EnactFor(s, "Seismic Instability")
	if !OffersEnact(s.G, inst) {
		t.Fatalf("a Maneuver with no target slot is a legal Enact with no asset in the Main Theater (SVY-R29)")
	}
	s.Do(EnactAction(inst))
	s.WantDamage(res, 0)
	if n := len(DamageEvents(s.G.Log)); n != 0 {
		t.Errorf("nothing matched, so nothing is damaged: %d damage events, want 0", n)
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver goes to its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_SeismicInstability_PaysFourTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	s.Do(EnactAction(EnactFor(s, "Seismic Instability")))
	p := s.G.Players[0]
	if p.Tac != 1 || p.Req != 3 {
		t.Errorf("enacting costs 4 Tactics and no Requisition: pool R%d T%d, want R3 T1 (FR-MNV-001)", p.Req, p.Tac)
	}
	s2 := NewScene(t)
	inst := EnactFor(s2, "Seismic Instability")
	s2.G.Players[0].Req, s2.G.Players[0].Tac = 5, 3
	if OffersEnact(s2.G, inst) {
		t.Errorf("with 3 Tactics the Maneuver costing 4 is not offered (FR-MNV-001)")
	}
}

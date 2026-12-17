package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Tests for T-0253: the Path Maneuver Poisoned Rations, loaded from
// data/cards: "Chosen unit gets -3 max health until end of turn." Player 0
// enacts in their Main Phase with R0 T3; player 1 is the opponent.

// poisonedRations gives player 0 the real card and exactly R0 T3.
func poisonedRations(s *Scene) *Instance {
	inst := s.Give(0, s.Card("Poisoned Rations"))
	s.SetPool(0, 0, 3)
	return inst
}

func TestCard_PoisonedRations_KillsHealthThreeWithoutDamage(t *testing.T) {
	// Covers: FR-LAY-002, FR-MNV-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 3, ability.Keywords{}))
	inst := poisonedRations(s)
	from := len(s.G.Log)
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if s.Alive(foe) {
		t.Errorf("a Health 3 unit at -3 Maximum Health (0) is destroyed at the sweep (FR-LAY-002)")
	}
	if !slices.Contains(s.G.Players[1].Discard, foe.Inst) {
		t.Errorf("the destroyed unit's card is in its owner's discard pile (FR-LAY-002)")
	}
	if n := CountEventsTargeting(s, from, EventDamage, foe); n != 0 {
		t.Errorf("%d damage events name the unit, want none: Maximum Health 0 is lethal with no damage (FR-LAY-002)", n)
	}
}

func TestCard_PoisonedRations_KillsDamagedUnit(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	foe.Damage = 2
	inst := poisonedRations(s)
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if s.Alive(foe) {
		t.Errorf("a Health 5 unit with 2 damage at Maximum Health 2 has Current Health 0 and is destroyed (FR-LAY-002)")
	}
}

func TestCard_PoisonedRations_SurvivorRestoredAtEndOfTurn(t *testing.T) {
	// Covers: FR-LAY-002, FR-LAY-003, FR-TRN-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	inst := poisonedRations(s)
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if !s.Alive(foe) {
		t.Fatalf("a Health 5 unit survives -3 Maximum Health (FR-LAY-002)")
	}
	WantHealth(t, s, foe, 2, 2, 0, "after Poisoned Rations")
	s.EndTurn()
	WantHealth(t, s, foe, 5, 5, 0, "after the end of the turn (Sub-Phase 4c)")

	s2 := NewScene(t)
	hurt := s2.Put(1, ZoneMainTheater, Unit("Hurt", 2, 6, ability.Keywords{}))
	hurt.Damage = 1
	inst2 := poisonedRations(s2)
	ChooseAsset(s2, hurt)
	s2.Do(EnactAction(inst2))
	if !s2.Alive(hurt) {
		t.Fatalf("a Health 6 unit with 1 damage survives -3 Maximum Health (FR-LAY-002)")
	}
	WantHealth(t, s2, hurt, 3, 2, 1, "damaged unit after Poisoned Rations")
	s2.EndTurn()
	WantHealth(t, s2, hurt, 6, 5, 1, "damaged unit after the end of the turn (damage unchanged by expiry)")
}

func TestCard_PoisonedRations_AlliedUnitIsATarget(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	inst := poisonedRations(s)
	ChooseAsset(s, ally)
	s.Do(EnactAction(inst))
	got := TargetOffers(s)
	if !got[ally.ID] || !got[foe.ID] {
		t.Errorf("\"chosen unit\" offers both the allied and the enemy unit, got refs %v (FR-TGT-001)", got)
	}
	WantHealth(t, s, ally, 2, 2, 0, "the chosen allied unit")
	WantHealth(t, s, foe, 5, 5, 0, "the unchosen enemy unit")
}

func TestCard_PoisonedRations_NotEnactableWithoutUnit(t *testing.T) {
	// Covers: FR-MNV-001
	cases := []struct {
		name  string
		setup func(s *Scene)
		want  bool
	}{
		{"no unit at all", func(s *Scene) {}, false},
		{"only structures", func(s *Scene) {
			s.Put(0, ZoneMainTheater, Structure("AWall", 0, 3, ability.Keywords{}))
			s.Put(1, ZoneMainTheater, Structure("FWall", 0, 3, ability.Keywords{}))
		}, false},
		{"one opposing unit in Reserves", func(s *Scene) {
			s.Put(1, ZoneReserves, Unit("Foe", 1, 3, ability.Keywords{}))
		}, true},
		{"one allied unit in Reserves", func(s *Scene) {
			s.Put(0, ZoneReserves, Unit("Ally", 1, 3, ability.Keywords{}))
		}, true},
	}
	for _, c := range cases {
		s := NewScene(t)
		c.setup(s)
		inst := poisonedRations(s)
		if got := OffersEnact(s.G, inst); got != c.want {
			t.Errorf("%s: Enact offered = %v, want %v (FR-MNV-001)", c.name, got, c.want)
		}
		if !c.want {
			s.Reject(EnactAction(inst))
			if !InHand(s.G.Players[0], inst) {
				t.Errorf("%s: the card stays in hand (FR-MNV-001)", c.name)
			}
		}
	}
}

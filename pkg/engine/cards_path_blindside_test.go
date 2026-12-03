package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0250: the Path Maneuver Blindside, loaded from data/cards.
// Player 0 enacts in their Main Phase; player 1 is the opponent.
//
// Blindside: "Chosen opposing unit gets -3 power until the end of your
// opponent's turn." Cost 2 Tactics (R0 T2).

// blindside gives player 0 the real card with exactly R0 T2.
func blindside(s *Scene) *Instance {
	inst := s.Give(0, s.Card("Blindside"))
	s.SetPool(0, 0, 2)
	return inst
}

func TestCard_Blindside_LastsThroughOpponentsTurn(t *testing.T) {
	// Covers: FR-LAY-003, FR-TRN-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 4, 9, ability.Keywords{}))
	s.Do(EnactAction(blindside(s)))
	WantPower(t, s, foe, 1, "right after Blindside resolves (printed 4 -3)")
	s.EndTurn()
	if s.G.Active != 1 || s.G.Phase != PhaseMain {
		t.Fatalf("precondition: player 1's Main Phase, got active %d phase %v", s.G.Active, s.G.Phase)
	}
	WantPower(t, s, foe, 1, "through the opponent's turn (it does not expire in player 0's Sub-Phase 4c)")
	s.EndTurn()
	WantPower(t, s, foe, 4, "after the opponent's turn ended (expires in its Sub-Phase 4c)")
	s.EndTurn()
	WantPower(t, s, foe, 4, "after player 0's following turn ended")
}

func TestCard_Blindside_ReducedPowerInOpponentsAttack(t *testing.T) {
	// Covers: FR-LAY-003, FR-LAY-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 4, 9, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	s.Do(EnactAction(blindside(s)))
	s.EndTurn()
	s.Do(s.Attack(foe, ally))
	s.WantDamage(ally, 1)
}

func TestCard_Blindside_ClampsAtZero(t *testing.T) {
	// Covers: FR-LAY-001, FR-LAY-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 9, ability.Keywords{}))
	s.Do(EnactAction(blindside(s)))
	WantPower(t, s, foe, 0, "printed 2 -3 is clamped at 0 (FR-LAY-001 Layer 6), not negative")
	s.EndTurn()
	WantPower(t, s, foe, 0, "through the opponent's turn")
	s.EndTurn()
	WantPower(t, s, foe, 2, "after the opponent's turn ended")
}

func TestCard_Blindside_AlliedUnitIsNotATarget(t *testing.T) {
	// Covers: FR-TGT-001, FR-MNV-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 3, 9, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 4, 9, ability.Keywords{}))
	ChooseAsset(s, foe)
	s.Do(EnactAction(blindside(s)))
	for _, d := range s.Asked(0) {
		if d.Kind != DecideTarget {
			continue
		}
		for _, o := range d.Options {
			if o.Ref == ally.ID {
				t.Errorf("an allied unit must not be offered as a target (FR-TGT-001)")
			}
		}
	}
	WantPower(t, s, foe, 1, "the opposing unit gets -3")
	if got := s.G.Power(ally); got != 3 {
		t.Errorf("the allied unit is unchanged: power %d, want 3 (FR-TGT-001)", got)
	}
}

func TestCard_Blindside_NotEnactableWithoutOpposingUnit(t *testing.T) {
	// Covers: FR-MNV-001
	cases := []struct {
		name  string
		setup func(s *Scene)
		want  bool
	}{
		{"no unit at all", func(s *Scene) {}, false},
		{"only an opposing structure and allied units", func(s *Scene) {
			s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 3, ability.Keywords{}))
			s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
		}, false},
		{"one opposing unit in Reserves", func(s *Scene) {
			s.Put(1, ZoneReserves, Unit("Foe", 1, 3, ability.Keywords{}))
		}, true},
	}
	for _, c := range cases {
		s := NewScene(t)
		c.setup(s)
		inst := blindside(s)
		if got := OffersEnact(s.G, inst); got != c.want {
			t.Errorf("%s: Enact offered = %v, want %v (FR-MNV-001)", c.name, got, c.want)
		}
		if !c.want {
			s.Reject(EnactAction(inst))
			if !InHand(s.G.Players[0], inst) {
				t.Errorf("%s: the refused Maneuver stays in hand (FR-MNV-001)", c.name)
			}
		}
	}
}

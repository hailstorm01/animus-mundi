package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0305: Swirling Dustdevil, "This unit costs R1 less to deploy for each
// maneuver card in your discard pile." (FR-CST-001). The real cards are loaded from
// data/cards. Printed cost is R8 T0. Player 0 is the active player. It reuses
// AmalgamDeployLegal (helpers_test.go).

// dustScene is a scene with a Swirling Dustdevil in player 0's hand.
func dustScene(t *testing.T) (*Scene, *Instance) {
	t.Helper()
	s := NewScene(t)
	return s, s.Give(0, s.Card("Swirling Dustdevil"))
}

// dustManeuvers returns n Maneuver cards of mixed factions for a discard pile.
func dustManeuvers(s *Scene, n int) []*Card {
	names := []string{"Steel Rain", "Fortify", "Growing Legion", "Forced Mutation"}
	cs := make([]*Card, n)
	for i := range cs {
		cs[i] = s.Card(names[i%len(names)])
	}
	return cs
}

// dustAssetOf returns the asset in player 0's Reserves whose card is inst.
func dustAssetOf(s *Scene, inst *Instance) *Asset {
	for _, a := range s.G.Players[0].Reserves {
		if a.Inst == inst {
			return a
		}
	}
	return nil
}

func TestCard_SwirlingDustdevil_PrintedCostWithNoManeuverCards(t *testing.T) {
	s, inst := dustScene(t)
	WantRequisitionCost(t, s, inst, 8, "an empty discard pile")
	s.InDiscard(0, s.Card("Saboteur"), s.Card("Hammerhand Bivouac"), s.Card("Swirling Dustdevil"))
	WantRequisitionCost(t, s, inst, 8, "only unit and structure cards in the pile, a second Swirling Dustdevil included")
}

func TestCard_SwirlingDustdevil_OneLessPerManeuverCard(t *testing.T) {
	s, inst := dustScene(t)
	s.InDiscard(0, dustManeuvers(s, 3)...)
	s.InDiscard(0, s.Card("Saboteur"), s.Card("Hammerhand Bivouac"))
	WantRequisitionCost(t, s, inst, 5, "3 Maneuver cards of different factions in the pile")
	s.InDiscard(0, s.Card("Fortify"))
	WantRequisitionCost(t, s, inst, 4, "a fourth Maneuver card put in the pile afterwards")
	s.InDiscard(0, s.Card("Fortify"), s.Card("Fortify"))
	WantRequisitionCost(t, s, inst, 2, "copies of one name count each")
}

func TestCard_SwirlingDustdevil_OpponentsPileNotCounted(t *testing.T) {
	s, inst := dustScene(t)
	s.InDiscard(1, dustManeuvers(s, 3)...)
	WantRequisitionCost(t, s, inst, 8, "Maneuver cards only in the opposing pile")
	s.InDiscard(0, dustManeuvers(s, 2)...)
	s.InDiscard(1, dustManeuvers(s, 2)...)
	WantRequisitionCost(t, s, inst, 6, "2 Maneuver cards in each pile count only player 0's")
}

func TestCard_SwirlingDustdevil_ManeuverCardsElsewhereNotCounted(t *testing.T) {
	s, inst := dustScene(t)
	for _, c := range dustManeuvers(s, 2) {
		s.Give(0, c)
	}
	s.OnTop(0, dustManeuvers(s, 2)...)
	fd := s.PutScratch(0)
	fd.Inst.Card = s.Card("Steel Rain")
	WantRequisitionCost(t, s, inst, 8, "Maneuver cards in hand, in the deck and as a face-down Scratch Company are not in the discard pile")
}

func TestCard_SwirlingDustdevil_KilledScratchCompanyManeuverCounts(t *testing.T) {
	// Covers: FR-ZON-005
	s, inst := dustScene(t)
	down := s.PutScratch(0)
	down.Inst.Card = s.Card("Steel Rain")
	s.MoveTo(down, ZoneMainTheater)
	s.EndTurn()
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	s.Do(s.Attack(hitter, down))
	if s.Alive(down) {
		t.Fatalf("precondition: the face-down Scratch Company is destroyed by the attack")
	}
	p := s.G.Players[0]
	if !InDiscardPile(p, down.Inst) || down.Inst.Card.Type != TypeManeuver || down.Inst.Card.Name != "Steel Rain" {
		t.Fatalf("a destroyed Scratch Company's card goes to the pile with its printed characteristics, a Maneuver (FR-ZON-005)")
	}
	WantRequisitionCost(t, s, inst, 7, "the destroyed Scratch Company's Maneuver card is in the pile")
}

func TestCard_SwirlingDustdevil_EnactedManeuverCounts(t *testing.T) {
	// Covers: FR-MNV-001
	s, inst := dustScene(t)
	WantRequisitionCost(t, s, inst, 8, "before enacting")
	m := s.Give(0, s.Card("Growing Legion"))
	s.SetPool(0, 0, 1)
	s.Do(EnactAction(m))
	if len(s.G.Stack) != 0 || !InDiscardPile(s.G.Players[0], m) {
		t.Fatalf("the resolved Maneuver is in its owner's discard pile (FR-MNV-001)")
	}
	WantRequisitionCost(t, s, inst, 7, "an enacted Growing Legion, once resolved, is a Maneuver card in the pile")
}

func TestCard_SwirlingDustdevil_CostRisesWhenAManeuverLeavesThePile(t *testing.T) {
	s, inst := dustScene(t)
	scav := s.Put(0, ZoneMainTheater, s.Card("Boneyard Scavenger"))
	s.SetPool(0, 0, 1)
	s.InDiscard(0, dustManeuvers(s, 3)...)
	WantRequisitionCost(t, s, inst, 5, "3 Maneuver cards in the pile")
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(Activate(scav, 0))
	WantRequisitionCost(t, s, inst, 6, "one Maneuver card returned to hand leaves 2 in the pile")
}

func TestCard_SwirlingDustdevil_CostClampsAtZero(t *testing.T) {
	for _, n := range []int{8, 10} {
		s, inst := dustScene(t)
		s.InDiscard(0, dustManeuvers(s, n)...)
		WantRequisitionCost(t, s, inst, 0, "Maneuver cards in the pile, never negative")
		s.SetPool(0, 0, 0)
		if !AmalgamDeployLegal(s, inst) {
			t.Fatalf("%d Maneuver cards: a Deploy costing R0 is legal with an empty pool (FR-CST-001)", n)
		}
		s.Do(DeployToReservesAction(inst))
		if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
			t.Errorf("%d Maneuver cards: the pool stays R0 T0, got R%d T%d (FR-CST-001)", n, p.Req, p.Tac)
		}
	}
}

func TestCard_SwirlingDustdevil_DeployPaysTheLowerCost(t *testing.T) {
	// Covers: FR-TRN-003
	t.Run("pool of R5 pays R5", func(t *testing.T) {
		s, inst := dustScene(t)
		s.InDiscard(0, dustManeuvers(s, 3)...)
		s.SetPool(0, 5, 0)
		if !AmalgamDeployLegal(s, inst) {
			t.Fatalf("a Deploy costing R5 is offered with R5 (FR-CST-001)")
		}
		s.Do(DeployToReservesAction(inst))
		if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
			t.Errorf("the lower cost R5 is paid: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
		}
	})
	t.Run("pool of R8 leaves R3", func(t *testing.T) {
		s, inst := dustScene(t)
		s.InDiscard(0, dustManeuvers(s, 3)...)
		s.SetPool(0, 8, 0)
		s.Do(DeployToReservesAction(inst))
		if p := s.G.Players[0]; p.Req != 3 || p.Tac != 0 {
			t.Errorf("only R5 is paid from R8: pool R%d T%d, want R3 T0 (FR-TRN-003)", p.Req, p.Tac)
		}
	})
	t.Run("pool of R4 T4 is short", func(t *testing.T) {
		s, inst := dustScene(t)
		s.InDiscard(0, dustManeuvers(s, 3)...)
		s.SetPool(0, 4, 4)
		if AmalgamDeployLegal(s, inst) {
			t.Errorf("a Deploy costing R5 is not offered with R4 T4: Tactics cannot pay Requisition (FR-TRN-003)")
		}
		pile := len(s.G.Players[0].Discard)
		s.Reject(DeployToReservesAction(inst))
		p := s.G.Players[0]
		if !InHand(p, inst) || p.Req != 4 || p.Tac != 4 || len(p.Discard) != pile || dustAssetOf(s, inst) != nil {
			t.Errorf("a rejected Deploy leaves the card in hand and the pool at R4 T4: R%d T%d (FR-TRN-003)", p.Req, p.Tac)
		}
	})
}

func TestCard_SwirlingDustdevil_EntersReservesAsSixFive(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s, inst := dustScene(t)
	s.InDiscard(0, dustManeuvers(s, 3)...)
	s.SetPool(0, 5, 0)
	s.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	s.Do(DeployToReservesAction(inst))
	a := dustAssetOf(s, inst)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("the deployed Dustdevil is an asset in player 0's Reserves (FR-TRN-003)")
	}
	if a.Exhausted {
		t.Errorf("it enters Readied (FR-SET-004)")
	}
	if pw, h := s.G.Power(a), s.G.MaxHealth(a); pw != 6 || h != 5 {
		t.Errorf("it is a %d/%d unit, want 6/5", pw, h)
	}
	if c := a.Printed(); c.ReqYield != 2 || c.TacYield != 2 {
		t.Errorf("yields R%d T%d, want R2 T2", c.ReqYield, c.TacYield)
	}
	if n := len(s.G.Players[0].Discard); n != 3 {
		t.Errorf("the pile still holds its 3 Maneuver cards, has %d (FR-CST-001)", n)
	}
}

func TestCard_SwirlingDustdevil_ReducesOnlyItself(t *testing.T) {
	check := func(t *testing.T, s *Scene, why string) {
		t.Helper()
		other := s.Give(0, s.Card("Saboteur"))
		man := s.Give(0, s.Card("Steel Rain"))
		for _, i := range []*Instance{other, man} {
			req, tac := s.G.EffectiveCost(i)
			if req != i.Card.ReqCost || tac != i.Card.TacCost {
				t.Errorf("%s: %s costs R%d T%d, want its printed R%d T%d (FR-CST-001)", why, i.Card.Name, req, tac, i.Card.ReqCost, i.Card.TacCost)
			}
		}
	}
	s, _ := dustScene(t)
	s.InDiscard(0, dustManeuvers(s, 3)...)
	second := s.Give(0, s.Card("Swirling Dustdevil"))
	WantRequisitionCost(t, s, second, 5, "a second Dustdevil in hand reads its own text")
	check(t, s, "a Dustdevil in hand")
	s2 := NewScene(t)
	s2.Put(0, ZoneMainTheater, s2.Card("Swirling Dustdevil"))
	s2.InDiscard(0, dustManeuvers(s2, 3)...)
	check(t, s2, "a Dustdevil on the battlefield")
}

func TestCard_SwirlingDustdevil_PrintedCostInTheDiscardPile(t *testing.T) {
	// Covers: FR-CST-001
	s := NewScene(t)
	insts := s.InDiscard(0, s.Card("Swirling Dustdevil"))
	s.InDiscard(0, dustManeuvers(s, 3)...)
	WantRequisitionCost(t, s, insts[0], 8, "a Dustdevil in the discard pile reads its printed cost, the reduction is hand-active")
}

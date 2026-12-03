package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Card tests for Allshan's Battle Trance (T-0220), written from the CSV text:
// Path Maneuver, R0 T4, "Deploy chosen unit card from your discard pile to the
// Main Theater. Until end of turn, it gains Stalwart and gets +2 power."
// Player 0 enacts. Synthetic pile units are Reserves-only (RrUnit), so the
// explicit zone is the only thing that puts them in the Main Theater.

// btScene gives player 0 Battle Trance with exactly R0 T4.
func btScene(t *testing.T) (*Scene, *Instance) {
	t.Helper()
	s := NewScene(t)
	inst := s.Give(0, s.Card("Allshan's Battle Trance"))
	s.SetPool(0, 0, 4)
	return s, inst
}

func btZoneAsks(s *Scene) int {
	n := 0
	for _, d := range s.Asked(0) {
		if d.Kind == DecideZone {
			n++
		}
	}
	return n
}

func TestCard_AllshansBattleTrance_DeploysToTheMainTheater(t *testing.T) {
	// Covers: FR-TRN-003a, FR-CST-001, FR-LAY-001, FR-LAY-003
	s, bt := btScene(t)
	c := RrUnit("Costly", 3)
	c.ReqCost, c.TacCost = 2, 1
	pile := s.InDiscard(0, c)[0]
	s.Script(0)
	s.Do(EnactAction(bt))
	p := s.G.Players[0]
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("the chosen unit card is on the battlefield after resolution (FR-TRN-003a)")
	}
	if a.Controller != 0 || a.Zone != ZoneMainTheater {
		t.Errorf("it enters the Main Theater under player 0's control: controller %d zone %v (FR-TRN-003a 2)", a.Controller, a.Zone)
	}
	if InDiscardPile(p, pile) {
		t.Errorf("the deployed card left the discard pile (FR-TRN-003a)")
	}
	if n := btZoneAsks(s); n != 0 {
		t.Errorf("an explicit zone is asked of nobody: %d DecideZone (FR-TRN-003a 2)", n)
	}
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("only the Maneuver's own T4 is paid, the deploy is free: pool R%d T%d, want R0 T0 (FR-CST-001)", p.Req, p.Tac)
	}
	if !s.G.Keywords(a).Stalwart {
		t.Errorf("the deployed unit has Stalwart until end of turn (FR-LAY-001)")
	}
	if got := s.G.Power(a); got != 5 {
		t.Errorf("power %d, want printed 3 plus 2 (FR-LAY-001)", got)
	}
	if a.Printed().Keywords.Stalwart {
		t.Errorf("the printed keywords are unchanged (FR-LAY-001)")
	}
	if !InDiscardPile(p, bt) {
		t.Errorf("the resolved Allshan's Battle Trance is in its controller's discard pile")
	}
}

func TestCard_AllshansBattleTrance_ExpiresInSubPhase4c(t *testing.T) {
	// Covers: FR-LAY-003, FR-TRN-001
	s, bt := btScene(t)
	c := RrUnit("Rider", 3)
	s.InDiscard(0, c)
	s.Script(0)
	s.Do(EnactAction(bt))
	s.EndTurn()
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the unit stays in the Main Theater after the turn ends: %v", a)
	}
	if s.G.Keywords(a).Stalwart {
		t.Errorf("Stalwart expires with the turn, one duration for both effects (FR-LAY-003, FR-TRN-001 4c)")
	}
	if got := s.G.Power(a); got != 3 {
		t.Errorf("power %d after the turn ends, want printed 3 (FR-LAY-003, FR-TRN-001 4c)", got)
	}
}

func TestCard_AllshansBattleTrance_StalwartTakesOneCombatDamage(t *testing.T) {
	// Covers: FR-KWD-002c
	s, bt := btScene(t)
	c := Unit("Rider", 2, 9, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	s.InDiscard(0, c)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 3, 20, ability.Keywords{}))
	s.Script(0)
	s.Do(EnactAction(bt))
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("the unit is deployed")
	}
	s.Do(s.Attack(a, foe))
	s.WantDamage(a, 1) // 3 combat damage capped to 1 by Stalwart (FR-KWD-002c)
}

func TestCard_AllshansBattleTrance_GuerrillasDeployTriggerFires(t *testing.T) {
	// Covers: FR-TRN-003a, FR-LAY-001
	s, bt := btScene(t)
	g := s.Card("Devilhorn Guerrillas")
	s.InDiscard(0, g)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	s.Script(0)
	s.Do(EnactAction(bt))
	if n := btZoneAsks(s); n != 0 {
		t.Errorf("the explicit zone overrides the printed ones, no DecideZone: %d (FR-TRN-003a 2)", n)
	}
	a := AssetOf(s.G, g)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the Guerrillas enter the Main Theater (FR-TRN-003a 2): %v", a)
	}
	s.WantDamage(foe, 2)
	if got := s.G.Power(a); got != 5 {
		t.Errorf("power %d, want printed 3 plus 2 (FR-LAY-001)", got)
	}
	if !s.G.Keywords(a).Stalwart {
		t.Errorf("the Guerrillas have Stalwart (FR-LAY-001)")
	}
}

func TestCard_AllshansBattleTrance_VeilRenderPaysNoKill(t *testing.T) {
	// Covers: FR-TRN-003a, SVY-R46
	s, bt := btScene(t)
	vr := s.Card("Veil Render")
	s.InDiscard(0, vr)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
	s.Script(0)
	s.Do(EnactAction(bt))
	a := AssetOf(s.G, vr)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("Veil Render enters the Main Theater (FR-TRN-003a 2): %v", a)
	}
	if !s.Alive(ally) {
		t.Errorf("the allied unit is alive, Veil Render's kill cost is not paid by another permission (SVY-R46)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no decision is asked of player 0: %v (FR-TRN-003a, SVY-R46)", KindsOf(s.Asked(0)))
	}
}

func TestCard_AllshansBattleTrance_NotEnactableWithoutAUnitCard(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	notOffered := func(t *testing.T, s *Scene, bt *Instance, why string) {
		t.Helper()
		if OffersEnact(s.G, bt) {
			t.Errorf("Enact is not offered with %s (FR-MNV-001)", why)
		}
		s.Reject(EnactAction(bt))
		if !slices.Contains(s.G.Players[0].Hand, bt) {
			t.Errorf("a rejected Enact leaves Allshan's Battle Trance in hand (FR-MNV-001)")
		}
	}
	t.Run("empty pile", func(t *testing.T) {
		s, bt := btScene(t)
		notOffered(t, s, bt, "an empty discard pile")
	})
	t.Run("only a Maneuver and a Structure card", func(t *testing.T) {
		s, bt := btScene(t)
		s.InDiscard(0, Maneuver("Spell", 0, 0, Steps()), Structure("Wall1", 1, 3, ability.Keywords{}))
		notOffered(t, s, bt, "only a Maneuver card and a Structure card in the pile")
	})
	t.Run("only the opponent's pile", func(t *testing.T) {
		s, bt := btScene(t)
		s.InDiscard(1, RrUnit("Theirs1", 1))
		notOffered(t, s, bt, "a unit card only in the opposing pile")
	})
	t.Run("offered with a power-5 unit card", func(t *testing.T) {
		s, bt := btScene(t)
		s.InDiscard(0, RrUnit("P5", 5))
		if !OffersEnact(s.G, bt) {
			t.Errorf("Enact is offered with a power-5 unit card in the pile, no power limit (FR-MNV-001)")
		}
	})
}

func TestCard_AllshansBattleTrance_TargetLeftThePile(t *testing.T) {
	// Covers: FR-TGT-003, FR-TRN-003a
	s, bt := btScene(t)
	bystander := s.Put(0, ZoneMainTheater, Unit("Bystander", 2, 5, ability.Keywords{}))
	c := RrUnit("Leaves", 3)
	inst := s.InDiscard(0, c)[0]
	s.Script(0)
	moved := false
	s.AtPlace(nil, func() {
		moved = true
		if s.Fx.TakeCard(inst) {
			s.Fx.PutCard(inst, ZoneHand, false)
		}
	})
	from := len(s.G.Log)
	s.Do(EnactAction(bt))
	if !moved {
		t.Fatalf("the Maneuver was placed on the stack")
	}
	if AssetOf(s.G, c) != nil {
		t.Errorf("a card that left the pile is not deployed (FR-TGT-003)")
	}
	if s.G.Keywords(bystander).Stalwart || s.G.Power(bystander) != 2 {
		t.Errorf("the allied unit gained nothing: Stalwart %v, power %d (FR-TGT-003)", s.G.Keywords(bystander).Stalwart, s.G.Power(bystander))
	}
	if ev := EffectEvents(s.G, from, EventKeyword); len(ev) != 0 {
		t.Errorf("no keyword event is logged, got %+v (FR-TGT-003)", ev)
	}
	if !InDiscardPile(s.G.Players[0], bt) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

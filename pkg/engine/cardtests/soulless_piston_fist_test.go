package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0352: Piston Fist Prototype (Soulless unit, Mechanized, R3 T3,
// 1/9, Reserves only), loaded from data/cards: "Aggressive 9" and "After this
// unit attacks, move this unit to your Reserves." Player 0 controls it and is
// the active player unless a case says otherwise. Rulings: SVY-R65.

const pistonName = "Piston Fist Prototype"

// pistonInMain puts a Readied real Prototype into player 0's Main Theater.
func pistonInMain(s *Scene) *Asset {
	return s.Put(0, ZoneMainTheater, s.Card(pistonName))
}

// pistonMoves returns the move events that name the asset.
func pistonMoves(s *Scene, a *Asset) []Event {
	var out []Event
	for _, e := range EventsOfKind(s.G.Log, EventMove) {
		if e.Source == a.ID || e.Target == a.ID {
			out = append(out, e)
		}
	}
	return out
}

func TestCard_PistonFistPrototype_DeploysToReservesAsOneNine(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004, FR-KWD-002f
	s := NewScene(t)
	c := s.Card(pistonName)
	DeployPaid(s, 0, c, ZoneReserves, 3, 3)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 || !slices.Contains(s.G.Players[0].Reserves, a) {
		t.Fatalf("the Prototype is in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 1 || p.Health != 9 || p.Type != TypeUnit {
		t.Errorf("the Prototype is a 1/9 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if got := s.G.Keywords(a).Aggressive; got != 9 {
		t.Errorf("the Prototype has Aggressive 9: got %d (FR-KWD-002f)", got)
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R3 T3: R%d T%d (FR-TRN-003)", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card(pistonName)
	inst2 := GivePaid(s2, 0, c2, 3, 3)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Prototype to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_PistonFistPrototype_CannotAttackFromReserves(t *testing.T) {
	// Covers: FR-CBT-001, FR-CAP-001
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, s.Card(pistonName))
	enemyHQ := s.G.Players[1].HQ
	s.Reject(s.Attack(a, enemyHQ))
	if a.Zone != ZoneReserves || a.Exhausted || !slices.Contains(s.G.Players[0].Reserves, a) {
		t.Errorf("the Prototype stays Readied in Reserves after a rejected attack (FR-CBT-001)")
	}
	s.WantDamage(enemyHQ, 0)
}

func TestCard_PistonFistPrototype_AttacksAtTenThenMovesToReserves(t *testing.T) {
	// Covers: FR-KWD-002f, FR-CBT-002, FR-ZON-002, FR-ZON-004
	s := NewScene(t)
	a := pistonInMain(s)
	allyMain := s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	allyRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 0, 20, ability.Keywords{}))
	s.Do(s.Attack(a, def))
	s.WantDamage(def, 10)
	if !s.Alive(a) || a.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, a) || slices.Contains(s.G.Theater, a) {
		t.Fatalf("the Prototype is in player 0's Reserves after its Attack (FR-ZON-002)")
	}
	if !a.Exhausted {
		t.Errorf("the Prototype is still Exhausted: it exhausted to attack and the move keeps readiness (FR-ZON-004)")
	}
	if got := s.G.Power(a); got != 10 {
		t.Errorf("the Prototype has power 10 until end of turn: got %d (FR-KWD-002f)", got)
	}
	moves := pistonMoves(s, a)
	if len(moves) != 1 {
		t.Fatalf("exactly one move event names the Prototype: got %d", len(moves))
	}
	combats := EventsOfKind(s.G.Log, EventCombat)
	if len(combats) == 0 || moves[0].Seq < combats[len(combats)-1].Seq {
		t.Errorf("the move comes after the combat (FR-CBT-002 Step 3)")
	}
	if allyMain.Zone != ZoneMainTheater || allyRes.Zone != ZoneReserves {
		t.Errorf("only the Prototype moves: main ally in %v, reserve ally in %v", allyMain.Zone, allyRes.Zone)
	}
	s.EndTurn()
	if got := s.G.Power(a); got != 1 {
		t.Errorf("the +9 power ends with the turn: got %d, want 1 (FR-KWD-002f)", got)
	}
}

func TestCard_PistonFistPrototype_MovesWhetherOrNotTheDefenderDies(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	a := pistonInMain(s)
	def := s.Put(1, ZoneMainTheater, Unit("Weak", 0, 5, ability.Keywords{}))
	s.Do(s.Attack(a, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed")
	}
	if a.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, a) {
		t.Errorf("the Prototype moves to player 0's Reserves after killing its defender (FR-CBT-002 Step 3)")
	}

	s2 := NewScene(t)
	b := pistonInMain(s2)
	hq1 := s2.G.Players[1].HQ
	s2.Do(s2.Attack(b, hq1))
	s2.WantDamage(hq1, 10)
	if b.Zone != ZoneReserves || !slices.Contains(s2.G.Players[0].Reserves, b) {
		t.Errorf("the Prototype moves to player 0's Reserves after attacking a Headquarters (FR-CBT-002 Step 3)")
	}
}

func TestCard_PistonFistPrototype_DestroyedInItsAttackDoesNotMove(t *testing.T) {
	// Covers: FR-CBT-002, FR-ZON-004
	s := NewScene(t)
	c := s.Card(pistonName)
	a := s.Put(0, ZoneMainTheater, c)
	inst := a.Inst
	def := s.Put(1, ZoneMainTheater, Unit("Brute", 9, 20, ability.Keywords{}))
	s.Do(s.Attack(a, def))
	s.WantDamage(def, 10)
	if s.Alive(a) {
		t.Fatalf("the Prototype took 9 damage and is destroyed (FR-CBT-002)")
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the destroyed Prototype's card is in player 0's discard pile")
	}
	if slices.Contains(s.G.Players[0].Reserves, a) || slices.Contains(s.G.Players[1].Reserves, a) || slices.Contains(s.G.Theater, a) {
		t.Errorf("the destroyed Prototype is on no battlefield zone")
	}
	if n := len(pistonMoves(s, a)); n != 0 {
		t.Errorf("no move is logged: its source is gone, so the clause does nothing (FR-ZON-004), got %d", n)
	}
	if n := len(EventsOfKind(s.G.Log, EventMove)); n != 0 {
		t.Errorf("no move event at all is logged, got %d (FR-ZON-004)", n)
	}
}

func TestCard_PistonFistPrototype_ControlledUnitGoesToItsControllersReserves(t *testing.T) {
	// Covers: SVY-R65, FR-ZON-002
	s := NewScene(t)
	a := pistonInMain(s)
	s.EndTurn()
	if s.G.Active != 1 {
		t.Fatalf("setup: player 1 is the active player")
	}
	hollow := s.Put(1, ZoneMainTheater, s.Card("Rhapsody's Hollow"))
	s.SetPool(1, 0, 3)
	s.Script(1, Answer{Picks: []int{0}})
	s.Do(Activate(hollow, 0))
	if a.Controller != 1 || a.Zone != ZoneMainTheater || a.Exhausted {
		t.Fatalf("setup: player 1 controls the Readied Prototype in the Main Theater: controller %d zone %v exhausted %v", a.Controller, a.Zone, a.Exhausted)
	}
	hq0 := s.G.Players[0].HQ
	s.Do(s.Attack(a, hq0))
	s.WantDamage(hq0, 10)
	if !slices.Contains(s.G.Players[1].Reserves, a) || slices.Contains(s.G.Players[0].Reserves, a) {
		t.Errorf("it goes to its controller's (player 1's) Reserves, not its owner's (SVY-R65)")
	}
	if a.Inst.Owner != 0 || a.Controller != 1 {
		t.Errorf("owner %d controller %d, want owner 0 and controller 1 (SVY-R65)", a.Inst.Owner, a.Controller)
	}
}

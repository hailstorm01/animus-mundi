package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0308: Echoing Nightmare (unit, Spirit, Dread, R5 T0, 6/2, Reserves):
// "When this unit deploys, return chosen opposing unit in the Main Theater to its
// owner's hand. If a unit is returned this way, move this unit to the Main
// Theater." The real card is loaded from data/cards. Player 0 deploys it from
// hand to Reserves with R5 and is the active player unless a case says otherwise.

func ecnEvents(s *Scene, kind string, id int) []Event {
	var out []Event
	for _, e := range EventsOfKind(s.G.Log, kind) {
		if e.Target == id {
			out = append(out, e)
		}
	}
	return out
}

// ecnStays fails unless the Nightmare is still in player 0's Reserves.
func ecnStays(t *testing.T, s *Scene, c *Card, why string) {
	t.Helper()
	nm := AssetOf(s.G, c)
	if nm == nil || nm.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, nm) || slices.Contains(s.G.Theater, nm) {
		t.Errorf("the Nightmare stays in player 0's Reserves: %s (SVY-R14)", why)
	}
}

func TestCard_EchoingNightmare_EntersReservesAsSixTwo(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || !slices.Contains(s.G.Players[0].Reserves, a) {
		t.Fatalf("the Nightmare is in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 2 || p.Type != TypeUnit {
		t.Errorf("the Nightmare is a 6/2 unit: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("the Nightmare costs 5 Requisition: %d left", s.G.Players[0].Req)
	}
	if len(s.G.Stack) != 0 || len(s.Asked(0)) != 0 {
		t.Errorf("with no opposing unit nothing is placed or asked: stack %d, asked %d (FR-TGT-003)", len(s.G.Stack), len(s.Asked(0)))
	}

	s2 := NewScene(t)
	c2 := s2.Card("Echoing Nightmare")
	inst2 := s2.Give(0, c2)
	s2.SetPool(0, 5, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Nightmare to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Echoing Nightmare")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 4, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 4 Requisition the Nightmare (cost 5) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_EchoingNightmare_ReturnsTheUnitAndMoves(t *testing.T) {
	// Covers: FR-ZON-002, SVY-R14
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 6, ability.Keywords{}))
	foe.Damage, foe.Exhausted = 3, true
	foe.Modifiers = []Modifier{{Layer: 5, Power: 1}}
	inst := foe.Inst
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if s.Alive(foe) || slices.Contains(s.G.Theater, foe) {
		t.Errorf("the returned unit is off the battlefield (FR-ZON-002)")
	}
	if !InHand(s.G.Players[1], inst) || InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("the unit's card is in player 1's hand, not a discard pile (FR-ZON-002)")
	}
	nm := AssetOf(s.G, c)
	if nm == nil || nm.Zone != ZoneMainTheater || !slices.Contains(s.G.Theater, nm) || slices.Contains(s.G.Players[0].Reserves, nm) {
		t.Fatalf("the Nightmare is in the Main Theater after the unit is returned (SVY-R14)")
	}
	if nm.Controller != 0 {
		t.Errorf("player 0 still controls the Nightmare: %d", nm.Controller)
	}
	if nm.Exhausted {
		t.Errorf("a moved unit keeps its state: the Nightmare is still Readied (SVY-R1)")
	}
	leaves, moves := ecnEvents(s, EventLeave, foe.ID), ecnEvents(s, EventMove, nm.ID)
	if len(leaves) != 1 || len(moves) != 1 {
		t.Fatalf("one leave event naming the unit and one move event naming the Nightmare: got %d and %d (FR-ZON-002)", len(leaves), len(moves))
	}
	if leaves[0].Seq >= moves[0].Seq {
		t.Errorf("the return happens before the move: leave seq %d, move seq %d (SVY-R14)", leaves[0].Seq, moves[0].Seq)
	}
}

func TestCard_EchoingNightmare_MovedNightmareMayAttack(t *testing.T) {
	// Covers: FR-SET-004
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	nm := AssetOf(s.G, c)
	if nm == nil || nm.Zone != ZoneMainTheater {
		t.Fatalf("setup: the Nightmare moved to the Main Theater")
	}
	s.Do(s.Attack(nm, s.G.Players[1].HQ))
	s.WantDamage(s.G.Players[1].HQ, 6)
}

func TestCard_EchoingNightmare_OnlyOpposingMainTheaterUnitsOffered(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	foeA := s.Put(1, ZoneMainTheater, Unit("FoeA", 1, 5, ability.Keywords{}))
	foeB := s.Put(1, ZoneMainTheater, Unit("FoeB", 1, 5, ability.Keywords{}))
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foeB })
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for player 0: %+v", d)
	}
	WantOptions(t, d, "exactly the two opposing units in the Main Theater", foeA, foeB)
	if !InHand(s.G.Players[1], foeB.Inst) || s.Alive(foeB) {
		t.Errorf("the chosen unit returns to player 1's hand (FR-ZON-002)")
	}
	if !s.Alive(foeA) || foeA.Zone != ZoneMainTheater || foeRes.Zone != ZoneReserves || !s.Alive(wall) || !s.Alive(ally) {
		t.Errorf("no other asset is returned (FR-TGT-001)")
	}
	if nm := AssetOf(s.G, c); nm == nil || nm.Zone != ZoneMainTheater {
		t.Errorf("the Nightmare moves to the Main Theater (SVY-R14)")
	}
}

func TestCard_EchoingNightmare_NoTargetStaysInReserves(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	ecnStays(t, s, c, "no opposing unit is in the Main Theater (FR-TGT-003, Deployment Triggers Without Legal Targets)")
	if !s.Alive(foeRes) || foeRes.Zone != ZoneReserves || !s.Alive(ally) || ally.Zone != ZoneMainTheater {
		t.Errorf("nothing returns or moves (FR-TGT-003)")
	}
	if len(s.G.Stack) != 0 || len(s.Asked(0)) != 0 {
		t.Errorf("no trigger is placed and nothing is asked: stack %d, asked %d (FR-TGT-003)", len(s.G.Stack), len(s.Asked(0)))
	}
}

func TestCard_EchoingNightmare_WardedUnitNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if !s.Alive(ward) || ward.Zone != ZoneMainTheater {
		t.Errorf("a Ward unit cannot be chosen by an opposing effect and stays on the battlefield (FR-KWD-002h)")
	}
	ecnStays(t, s, c, "the only opposing unit has Ward (FR-KWD-002h)")

	s2 := NewScene(t)
	ward2 := s2.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	plain := s2.Put(1, ZoneMainTheater, Unit("FoePlain", 1, 5, ability.Keywords{}))
	s2.Script(0)
	c2 := s2.Card("Echoing Nightmare")
	DeployPaid(s2, 0, c2, ZoneReserves, 5, 0)
	if s2.Alive(plain) || !InHand(s2.G.Players[1], plain.Inst) {
		t.Errorf("the unit without Ward is the only legal target and returns (FR-KWD-002h)")
	}
	if !s2.Alive(ward2) || ward2.Zone != ZoneMainTheater {
		t.Errorf("the Ward unit stays (FR-KWD-002h)")
	}
	if nm := AssetOf(s2.G, c2); nm == nil || nm.Zone != ZoneMainTheater {
		t.Errorf("the Nightmare moves to the Main Theater (SVY-R14)")
	}
}

func TestCard_EchoingNightmare_TargetGoneNoMove(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R14
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			StormKill(s, foe)
		}
	})
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if s.Alive(foe) {
		t.Fatalf("setup: the chosen unit should have died before resolution")
	}
	if !InDiscardPile(s.G.Players[1], foe.Inst) || InHand(s.G.Players[1], foe.Inst) {
		t.Errorf("the dead unit is in its owner's discard pile, not returned to hand (FR-TGT-003)")
	}
	if !s.Alive(other) || other.Zone != ZoneMainTheater || InHand(s.G.Players[1], other.Inst) {
		t.Errorf("the other opposing unit is not returned and stays in the Main Theater (FR-TGT-003)")
	}
	ecnStays(t, s, c, "the return did nothing, so the If-done move does not apply (SVY-R14)")
}

func TestCard_EchoingNightmare_TargetLeftTheMainTheaterNoMove(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	s.OnAbilityPlaced(func(int, StackItem) {
		if foe.Zone == ZoneMainTheater {
			s.MoveTo(foe, ZoneReserves)
		}
	})
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if foe.Zone != ZoneReserves {
		t.Fatalf("setup: the chosen unit should have moved to Reserves before resolution")
	}
	if !s.Alive(foe) || !slices.Contains(s.G.Players[1].Reserves, foe) || InHand(s.G.Players[1], foe.Inst) {
		t.Errorf("the unit is no longer in the Main Theater, so it is illegal at the second check and stays in player 1's Reserves (FR-TGT-003)")
	}
	ecnStays(t, s, c, "the return did nothing (SVY-R14)")
}

func TestCard_EchoingNightmare_SourceGoneStillReturns(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	s.OnAbilityPlaced(func(int, StackItem) {
		if nm := AssetOf(s.G, c); nm != nil {
			StormKill(s, nm)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: the Nightmare should have left before resolution")
	}
	if s.Alive(foe) || !InHand(s.G.Players[1], foe.Inst) {
		t.Errorf("the chosen unit still returns to player 1's hand when the source is gone (FR-ZON-004, FR-TGT-003)")
	}
	if !InDiscardPile(s.G.Players[0], inst) || InHand(s.G.Players[0], inst) {
		t.Errorf("the Nightmare's card is in player 0's discard pile and nothing moves it (FR-ZON-004)")
	}
}

func TestCard_EchoingNightmare_ControlledUnitGoesToItsOwnersHand(t *testing.T) {
	// Covers: FR-ZON-002, FR-ZON-003
	s := NewScene(t)
	mine := s.Put(0, ZoneMainTheater, Unit("Mine", 2, 5, ability.Keywords{}))
	s.EndTurn()
	if s.G.Active != 1 {
		t.Fatalf("setup: player 1 is the active player")
	}
	hollow := s.Put(1, ZoneMainTheater, s.Card("Rhapsody's Hollow"))
	s.SetPool(1, 0, 3)
	s.Script(1, Answer{Picks: []int{0}})
	s.Do(Activate(hollow, 0))
	if mine.Controller != 1 || mine.Zone != ZoneMainTheater {
		t.Fatalf("setup: Rhapsody's Hollow gave player 1 control of the unit in the Main Theater: controller %d zone %v", mine.Controller, mine.Zone)
	}
	s.EndTurn()
	if s.G.Active != 0 {
		t.Fatalf("setup: player 0 is the active player again")
	}
	s.Script(0)
	c := s.Card("Echoing Nightmare")
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	if s.Alive(mine) {
		t.Fatalf("the controlled unit is a legal target and leaves the battlefield (FR-TGT-001)")
	}
	if !InHand(s.G.Players[0], mine.Inst) {
		t.Errorf("it goes to its owner's (player 0's) hand (FR-ZON-002, FR-ZON-003)")
	}
	if InHand(s.G.Players[1], mine.Inst) {
		t.Errorf("it does not go to its controller's (player 1's) hand (FR-ZON-003)")
	}
	if nm := AssetOf(s.G, c); nm == nil || nm.Zone != ZoneMainTheater {
		t.Errorf("the Nightmare moves to the Main Theater (SVY-R14)")
	}
}

func TestCard_EchoingNightmare_MoveFiresMovesHooks(t *testing.T) {
	// Covers: SVY-R1, FR-ZON-002
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := CardWithTrigger(s, "Echoing Nightmare", ability.Trigger{Hook: ability.HookMoves, Effect: Steps(ArmorSelf(1))})
	DeployPaid(s, 0, c, ZoneReserves, 5, 0)
	nm := AssetOf(s.G, c)
	if nm == nil || nm.Zone != ZoneMainTheater {
		t.Fatalf("setup: the Nightmare moved to the Main Theater")
	}
	if nm.Armor != 1 {
		t.Errorf("Armor %d, want 1: the move fired its Moves trigger once and the deploy did not (SVY-R1)", nm.Armor)
	}

	s2 := NewScene(t)
	s2.Script(0)
	c2 := CardWithTrigger(s2, "Echoing Nightmare", ability.Trigger{Hook: ability.HookMoves, Effect: Steps(ArmorSelf(1))})
	DeployPaid(s2, 0, c2, ZoneReserves, 5, 0)
	if nm := AssetOf(s2.G, c2); nm == nil || nm.Zone != ZoneReserves || nm.Armor != 0 {
		t.Errorf("with no target the Nightmare does not move and gains no Armor (SVY-R1)")
	}
}

func TestCard_EchoingNightmare_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	top := s.OnTop(0, s.Card("Echoing Nightmare"))
	s.Script(0)
	inst := GivePaid(s, 0, s.Card("Growing Legion"), 0, 1)
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if !Scratched(p, top[0]) || FaceDownCount(p) != 1 {
		t.Fatalf("setup: the Nightmare became a face-down Scratch Company in player 0's Reserves")
	}
	if !s.Alive(foe) || foe.Zone != ZoneMainTheater || InHand(s.G.Players[1], foe.Inst) {
		t.Errorf("a face-down Scratch Company has no deploy trigger, so the opposing unit stays (FR-ZON-005)")
	}
	for _, a := range s.G.Assets() {
		if a.Controller == 0 && a.Zone == ZoneMainTheater {
			t.Errorf("nothing moves to player 0's Main Theater: %s (FR-ZON-005)", a)
		}
	}
	if len(s.Asked(0)) != 0 {
		t.Errorf("nothing is asked (FR-ZON-005)")
	}
}

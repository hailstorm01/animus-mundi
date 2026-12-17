package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0309: Will Breaker (unit, R4 T0, 5/4, Reserves): "When this unit
// deploys, kill chosen opposing unit with Requisition cost 3 or less." The real
// card is loaded from data/cards. Player 0 deploys it from hand to Reserves with
// a pool of R4 and is the active player, unless a case says otherwise. Every
// other card is synthetic and carries the printed Requisition cost the case needs.

// wbUnit is a synthetic unit with the given printed Requisition cost.
func wbUnit(name string, cost int, kw ability.Keywords) *Card {
	c := Unit(name, 1, 5, kw)
	c.ReqCost = cost
	return c
}

// wbStructure is a synthetic structure with the given printed Requisition cost.
func wbStructure(name string, cost int) *Card {
	c := Structure(name, 0, 5, ability.Keywords{})
	c.ReqCost = cost
	return c
}

// wbDeploy deploys a fresh real Will Breaker and returns its card.
func wbDeploy(s *Scene) *Card {
	s.T.Helper()
	c := s.Card("Will Breaker")
	DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	return c
}

// wbDestroys counts the destroy events that name a.
func wbDestroys(s *Scene, a *Asset) int {
	n := 0
	for _, e := range EffectEvents(s.G, 0, "destroy") {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

func TestCard_WillBreaker_EntersReservesAsFiveFour(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.Script(0)
	c := wbDeploy(s)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("Will Breaker is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 5 || p.Health != 4 {
		t.Errorf("Will Breaker is a 5/4: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Will Breaker costs 4 Requisition: %d left", s.G.Players[0].Req)
	}
	if n := len(s.Asked(0)); n != 0 || len(s.G.Stack) != 0 {
		t.Errorf("with no opposing unit nothing is asked or placed: asked %d, stack %d (FR-TGT-003)", n, len(s.G.Stack))
	}

	s2 := NewScene(t)
	c2 := s2.Card("Will Breaker")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 4, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying Will Breaker to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Will Breaker")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 3, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 3 Requisition Will Breaker (cost 4) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_WillBreaker_KillsTheChosenUnit(t *testing.T) {
	// Covers: FR-LAY-002, FR-ZON-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, wbUnit("Foe", 3, ability.Keywords{}))
	inst := foe.Inst
	s.Script(0)
	wbDeploy(s)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("one legal target is chosen without a question: asked %d times (FR-MOD-001)", n)
	}
	if s.Alive(foe) {
		t.Fatalf("the cost 3 opposing unit is killed and leaves the battlefield (FR-LAY-002)")
	}
	if !InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("a killed unit's card is in its owner's discard pile (FR-ZON-002)")
	}
	if n := wbDestroys(s, foe); n != 1 {
		t.Errorf("one destroy event names the killed unit, got %d (FR-LAY-002)", n)
	}
}

func TestCard_WillBreaker_OnlyCostThreeOrLessOffered(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	two := s.Put(1, ZoneMainTheater, wbUnit("Cost2", 2, ability.Keywords{}))
	three := s.Put(1, ZoneReserves, wbUnit("Cost3", 3, ability.Keywords{}))
	four := s.Put(1, ZoneMainTheater, wbUnit("Cost4", 4, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, wbUnit("AllyCost1", 1, ability.Keywords{}))
	foeStruct := s.Put(1, ZoneMainTheater, wbStructure("FoeStructure", 1))
	StormChoose(s, func() *Asset { return two })
	wbDeploy(s)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("two legal targets are one question, asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	WantOptions(t, d, "exactly the opposing units of Requisition cost 3 or less (FR-TGT-001)", two, three)
	if s.Alive(two) {
		t.Errorf("the chosen cost 2 unit is killed")
	}
	for _, a := range []*Asset{three, four, ally, foeStruct} {
		if !s.Alive(a) {
			t.Errorf("only the chosen unit is killed: %s is gone", a)
		}
	}
}

func TestCard_WillBreaker_MayChooseAScratchCompany(t *testing.T) {
	// Covers: SVY-R59, FR-ZON-005
	s := NewScene(t)
	sc := s.PutScratch(1)
	sc.Inst.Card.ReqCost = 5
	three := s.Put(1, ZoneMainTheater, wbUnit("Cost3", 3, ability.Keywords{}))
	StormChoose(s, func() *Asset { return sc })
	wbDeploy(s)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("two legal targets are one question, asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "a face-down Scratch Company costs 0, so it is offered beside the cost 3 unit (SVY-R59)", sc, three)
	if s.Alive(sc) {
		t.Errorf("the chosen Scratch Company is killed (SVY-R59)")
	}
	if !s.Alive(three) {
		t.Errorf("the unchosen unit stays")
	}
}

func TestCard_WillBreaker_MustChooseTheOnlyScratchCompany(t *testing.T) {
	// Covers: SVY-R59, FR-TGT-003
	s := NewScene(t)
	sc := s.PutScratch(1)
	sc.Inst.Card.ReqCost = 5
	s.Script(0)
	wbDeploy(s)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the only legal target is chosen without a question: asked %d times (FR-MOD-001)", n)
	}
	if s.Alive(sc) {
		t.Errorf("the only opposing unit, a face-down Scratch Company costing 0, is killed (SVY-R59)")
	}
}

func TestCard_WillBreaker_MayChooseAUnitTurnedFaceDown(t *testing.T) {
	// Covers: SVY-R59, FR-ENT-103
	s := NewScene(t)
	down := s.Put(1, ZoneMainTheater, wbUnit("Costly", 5, ability.Keywords{}))
	s.Script(0)
	MorphEnact(s, MorphManeuver())
	if !down.FaceDown {
		t.Fatalf("setup: the cost 5 unit is turned face down (FR-ENT-103)")
	}
	up := s.Put(1, ZoneMainTheater, wbUnit("CostlyUp", 5, ability.Keywords{}))
	s.Script(0)
	wbDeploy(s)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the face-down unit is the only legal target and is chosen without a question: asked %d times (SVY-R59)", n)
	}
	if s.Alive(down) {
		t.Errorf("a unit turned face down costs 0 and is killed (SVY-R59, FR-ENT-103)")
	}
	if !s.Alive(up) {
		t.Errorf("the face-up cost 5 unit is not a legal target and stays (FR-TGT-001)")
	}
}

func TestCard_WillBreaker_NoTargetDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	four := s.Put(1, ZoneMainTheater, wbUnit("Cost4", 4, ability.Keywords{}))
	nine := s.Put(1, ZoneReserves, wbUnit("Cost9", 9, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, wbUnit("AllyCost1", 1, ability.Keywords{}))
	s.Script(0)
	c := wbDeploy(s)
	if a := AssetOf(s.G, c); a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Errorf("Will Breaker enters player 0's Reserves normally (FR-TGT-003)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked: %d decisions", n)
	}
	if n := len(s.G.Stack); n != 0 {
		t.Errorf("the stack is empty once play returns: %d items (FR-TGT-003)", n)
	}
	if ev := EffectEvents(s.G, 0, "destroy"); len(ev) != 0 {
		t.Errorf("no destroy event is logged: %d (FR-TGT-003)", len(ev))
	}
	for _, a := range []*Asset{four, nine, ally, AssetOf(s.G, c)} {
		if a == nil || !s.Alive(a) {
			t.Errorf("every unit stays on the battlefield (FR-TGT-003)")
		}
	}
}

func TestCard_WillBreaker_WardedUnitNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, wbUnit("Warded", 2, ability.Keywords{Ward: true}))
	s.Script(0)
	wbDeploy(s)
	if !s.Alive(ward) || len(s.Asked(0)) != 0 {
		t.Errorf("an opposing Warded unit is not a legal target, so it stays and nothing is asked (FR-KWD-002h)")
	}

	s2 := NewScene(t)
	ward2 := s2.Put(1, ZoneMainTheater, wbUnit("Warded", 2, ability.Keywords{Ward: true}))
	plain2 := s2.Put(1, ZoneMainTheater, wbUnit("Plain2", 2, ability.Keywords{}))
	plain3 := s2.Put(1, ZoneReserves, wbUnit("Plain3", 3, ability.Keywords{}))
	StormChoose(s2, func() *Asset { return plain2 })
	wbDeploy(s2)
	asked := s2.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("two legal targets are one question, asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "the Warded unit is not offered beside plain units (FR-KWD-002h)", plain2, plain3)
	if !s2.Alive(ward2) || s2.Alive(plain2) {
		t.Errorf("only the chosen plain unit is killed (FR-KWD-002h)")
	}
}

func TestCard_WillBreaker_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, wbUnit("Fleeting", 2, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, wbUnit("Other", 5, ability.Keywords{}))
	s.Script(0)
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			StormKill(s, foe)
		}
	})
	c := wbDeploy(s)
	if !s.Alive(other) || AssetOf(s.G, c) == nil {
		t.Errorf("a target that left before resolution is skipped and nothing else is killed (FR-TGT-003)")
	}
	if n := wbDestroys(s, other); n != 0 {
		t.Errorf("no destroy event names any other unit: %d", n)
	}
}

func TestCard_WillBreaker_TargetChangedControllerDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003, FR-ZON-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, wbUnit("Turncoat", 2, ability.Keywords{}))
	s.Script(0)
	s.OnAbilityPlaced(func(int, StackItem) { foe.Controller = 0 })
	wbDeploy(s)
	if !s.Alive(foe) {
		t.Errorf("a chosen unit that came under player 0's control is no longer an opposing unit, so it is not killed (FR-TGT-003)")
	}
	if InDiscardPile(s.G.Players[1], foe.Inst) || InDiscardPile(s.G.Players[0], foe.Inst) {
		t.Errorf("its card is not in a discard pile (FR-ZON-002)")
	}
}

func TestCard_WillBreaker_SourceGoneStillKills(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, wbUnit("Foe", 3, ability.Keywords{}))
	s.Script(0)
	c := s.Card("Will Breaker")
	s.OnAbilityPlaced(func(int, StackItem) {
		if wb := AssetOf(s.G, c); wb != nil {
			StormKill(s, wb)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: Will Breaker should have left before resolution")
	}
	if s.Alive(foe) {
		t.Errorf("the trigger still resolves from last-known information and kills the chosen unit (FR-ZON-004)")
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Will Breaker's card is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_WillBreaker_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	top := s.OnTop(0, s.Card("Will Breaker"))
	foe := s.Put(1, ZoneMainTheater, wbUnit("Foe", 1, ability.Keywords{}))
	s.Script(0)
	s.Do(EnactAction(GivePaid(s, 0, s.Card("Growing Legion"), 0, 1)))
	p := s.G.Players[0]
	if !Scratched(p, top[0]) || FaceDownCount(p) != 1 {
		t.Fatalf("setup: Will Breaker enters Reserves as a face-down Scratch Company (FR-ZON-005)")
	}
	if !s.Alive(foe) {
		t.Errorf("a Scratch Company has no printed deploy trigger, so the opposing unit stays (FR-ZON-005)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked: %d decisions", n)
	}
}

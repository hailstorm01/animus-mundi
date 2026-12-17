package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0311: Conscript Rifles (unit, R2 T0, 2/2, Reserves): "When this
// unit deploys, deal 1 damage to chosen non-Scratch Company unit." The real card
// is loaded from data/cards. Player 0 deploys it from hand to Reserves with a
// pool of R2 and is the active player, unless a case says otherwise. The card
// is always a legal target of its own trigger, so a case with no other legal
// unit asks nothing (the Single-Option Fast-Path, FR-TGT-003).

func TestCard_ConscriptRifles_EntersReservesAsTwoTwo(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.Script(0)
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("Conscript Rifles is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 2 || p.Health != 2 {
		t.Errorf("Conscript Rifles is a 2/2: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Conscript Rifles costs 2 Requisition: %d left", s.G.Players[0].Req)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Conscript Rifles")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 2, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying Conscript Rifles to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Conscript Rifles")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 1, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 1 Requisition Conscript Rifles (cost 2) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_ConscriptRifles_AloneDealsOneToItself(t *testing.T) {
	// Covers: FR-TGT-001, FR-TGT-003
	s := NewScene(t)
	s.Script(0)
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the only legal unit is Conscript Rifles itself, so nothing is asked: asked %d times (Single-Option Fast-Path)", n)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the trigger has resolved and the stack is empty: %d items", len(s.G.Stack))
	}
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("Conscript Rifles survives 1 damage (Health 2)")
	}
	s.WantDamage(a, 1)
	if got := s.G.MaxHealth(a) - a.Damage; got != 1 {
		t.Errorf("Conscript Rifles has Current Health 1: got %d (FR-TGT-001)", got)
	}
	s.WantDamage(s.G.Players[0].HQ, 0)
	s.WantDamage(s.G.Players[1].HQ, 0)
}

func TestCard_ConscriptRifles_DealsOneToTheChosenUnit(t *testing.T) {
	// Covers: FR-TGT-001, FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	d := CrOneQuestion(t, s)
	WantOptions(t, d, "the opposing unit and Conscript Rifles itself (FR-TGT-001)", foe, AssetOf(s.G, c))
	s.WantDamage(foe, 1)
	s.WantDamage(AssetOf(s.G, c), 0)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("exactly 1 damage is dealt in total: %d (FR-LAY-002)", got)
	}
}

func TestCard_ConscriptRifles_OffersEveryNonScratchUnit(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-005
	s := NewScene(t)
	allyMain := s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	allyRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	foeMain := s.Put(1, ZoneMainTheater, Unit("FoeMain", 1, 5, ability.Keywords{}))
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Structure("AllyStructure", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Structure("FoeStructure", 0, 5, ability.Keywords{}))
	s.PutScratch(0)
	s.PutScratch(1)
	StormChoose(s, func() *Asset { return foeMain })
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	d := CrOneQuestion(t, s)
	WantOptions(t, d, "the four units and Conscript Rifles; no structure, Headquarters or Scratch Company (FR-TGT-001, FR-ZON-005)",
		allyMain, allyRes, foeMain, foeRes, AssetOf(s.G, c))
}

func TestCard_ConscriptRifles_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, FR-TGT-001
	s := NewScene(t)
	morphed := s.Put(1, ZoneMainTheater, Unit("Morphed", 1, 5, ability.Keywords{}))
	MorphEnact(s, MorphManeuver())
	if !morphed.FaceDown {
		t.Fatalf("setup: the opposing unit should be face down")
	}
	foe := s.Put(1, ZoneReserves, Unit("FaceUp", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	d := CrOneQuestion(t, s)
	WantOptions(t, d, "a unit turned face down is a Scratch Company and is not offered; the face-up unit and Conscript Rifles are (FR-ENT-103, FR-TGT-001)",
		foe, AssetOf(s.G, c))
	s.WantDamage(morphed, 0)
	s.WantDamage(foe, 1)
}

func TestCard_ConscriptRifles_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002, FR-ZON-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 1, ability.Keywords{}))
	inst := foe.Inst
	StormChoose(s, func() *Asset { return foe })
	DeployPaid(s, 0, s.Card("Conscript Rifles"), ZoneReserves, 2, 0)
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("a Health 1 unit taking 1 dies and its card is in its owner's discard pile (FR-LAY-002, FR-ZON-002)")
	}
}

func TestCard_ConscriptRifles_ResistantAndArmorApply(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	res := s.Put(1, ZoneMainTheater, Unit("Resistant", 1, 5, ability.Keywords{Resistant: 1}))
	StormChoose(s, func() *Asset { return res })
	DeployPaid(s, 0, s.Card("Conscript Rifles"), ZoneReserves, 2, 0)
	s.WantDamage(res, 0)

	s2 := NewScene(t)
	arm := s2.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	StormChoose(s2, func() *Asset { return arm })
	DeployPaid(s2, 0, s2.Card("Conscript Rifles"), ZoneReserves, 2, 0)
	s2.WantDamage(arm, 0)
	if arm.Armor != 0 {
		t.Errorf("the 1 Armor absorbs the 1 damage and is spent: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
}

func TestCard_ConscriptRifles_WardedOpposingUnitNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("an opposing Warded unit is not offered, so Conscript Rifles is the only option and nothing is asked: asked %d (FR-KWD-002h)", n)
	}
	s.WantDamage(foeWard, 0)
	s.WantDamage(AssetOf(s.G, c), 1)

	s2 := NewScene(t)
	allyWard := s2.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	s2.Put(1, ZoneMainTheater, Unit("FoeWard2", 1, 5, ability.Keywords{Ward: true}))
	StormChoose(s2, func() *Asset { return allyWard })
	c2 := s2.Card("Conscript Rifles")
	DeployPaid(s2, 0, c2, ZoneReserves, 2, 0)
	d := CrOneQuestion(t, s2)
	WantOptions(t, d, "an allied Warded unit is offered, the opposing one is not (FR-KWD-002h)", allyWard, AssetOf(s2.G, c2))
	s2.WantDamage(allyWard, 1)
}

func TestCard_ConscriptRifles_TargetGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R25
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			StormKill(s, foe)
		}
	})
	c := s.Card("Conscript Rifles")
	DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if n := len(DamageEvents(s.G.Log)); n != 0 {
		t.Errorf("a target that left before resolution is skipped and no damage event is logged: %d (FR-TGT-003, SVY-R25)", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing takes damage, Conscript Rifles included: total %d (FR-TGT-003)", got)
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("Conscript Rifles stays on the battlefield")
	}
}

func TestCard_ConscriptRifles_SourceGoneStillDeals(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	c := s.Card("Conscript Rifles")
	s.OnAbilityPlaced(func(int, StackItem) {
		if cr := AssetOf(s.G, c); cr != nil {
			StormKill(s, cr)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 2, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: Conscript Rifles should have left before resolution")
	}
	s.WantDamage(foe, 1)
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the card of Conscript Rifles is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_ConscriptRifles_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.OnTop(0, s.Card("Conscript Rifles"))
	inst := s.Give(0, s.Card("Growing Legion"))
	s.SetPool(0, 0, 1)
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if n := FaceDownCount(p); n != 1 {
		t.Fatalf("Scratch 1 makes one Scratch Company in player 0's Reserves: %d face-down units (FR-ZON-005)", n)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no abilities, so no target is asked: asked %d (FR-ZON-005)", n)
	}
	s.WantDamage(foe, 0)
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no unit is dealt damage: total %d (FR-ZON-005)", got)
	}
}

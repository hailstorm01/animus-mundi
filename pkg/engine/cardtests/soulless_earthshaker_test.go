package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0316 (FR-TRN-003, FR-SET-004, FR-TGT-001, FR-TGT-003, FR-MOD-001,
// FR-CBT-001, FR-CBT-002, FR-CBT-003, FR-LAY-002, FR-REP-004, FR-KWD-002h,
// FR-KWD-002k, FR-ZON-004, FR-ZON-005, FR-ENT-103): Earthshaker Colossus
// (Soulless unit, Mechanized and Giant, R6 T0, Reserves, 6/7), loaded from
// data/cards: "Whenever this unit deploys or attacks, deal 2 damage to chosen
// non-Scratch asset." Player 0 controls it and is the active player.

// ecBoard puts the board used by the offers cases (the Colossus excluded):
// units in Reserves and the Main Theater for both sides, a structure each, a
// Scratch Company each, and a Warded unit each. It returns the assets that must
// be offered, with FoeMain (the only opposing unit in the Main Theater) at
// index 5; the opposing Warded unit and the Scratch Companies are not offered.
func ecBoard(s *Scene) []*Asset {
	aRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	aMain := s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	fRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	fMain := s.Put(1, ZoneMainTheater, Unit("FoeMain", 1, 20, ability.Keywords{}))
	aWall := s.Put(0, ZoneMainTheater, Structure("AllyWall", 0, 5, ability.Keywords{}))
	fWall := s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 5, ability.Keywords{}))
	aWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	s.Put(1, ZoneReserves, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	s.PutScratch(0)
	s.PutScratch(1)
	return []*Asset{s.G.Players[0].HQ, s.G.Players[1].HQ, aRes, aMain, fRes, fMain, aWall, fWall, aWard}
}

// ecAttacker is a deployed Colossus in player 0's Main Theater, Readied, whose
// deploy trigger was answered with player 1's Headquarters (so it has 2 damage).
// pick is the asset every later target question is answered with.
type ecAttacker struct {
	s    *Scene
	col  *Asset
	hq1  *Asset
	pick *Asset
}

func ecAttackScene(t *testing.T) *ecAttacker {
	t.Helper()
	s := NewScene(t)
	e := &ecAttacker{s: s, hq1: s.G.Players[1].HQ}
	e.pick = e.hq1
	StormChoose(s, func() *Asset { return e.pick })
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	e.col = AssetOf(s.G, c)
	if e.col == nil {
		t.Fatalf("precondition: the Colossus is on the battlefield")
	}
	s.WantDamage(e.hq1, 2)
	ColossusCycle(s, e.col)
	return e
}

func TestCard_EarthshakerColossus_EntersReservesAsSixSeven(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}})
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Colossus is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 7 {
		t.Errorf("the Colossus is a 6/7: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Colossus costs R6: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Earthshaker Colossus")
	inst2 := s2.Give(0, c2)
	s2.SetPool(0, 6, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Colossus to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Earthshaker Colossus")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 5, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with R5 the Colossus (cost R6) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_EarthshakerColossus_DeployDealsTwoToTheChosenAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-LAY-002
	s := NewScene(t)
	hit := s.Put(1, ZoneMainTheater, Unit("Hit", 1, 5, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	ChooseAsset(s, hit)
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	col := AssetOf(s.G, c)
	s.WantDamage(hit, 2)
	evs := DamageTo(s.G.Log, hit)
	if len(evs) != 1 {
		t.Fatalf("one non-combat damage event against the chosen unit, got %d (FR-LAY-002)", len(evs))
	}
	if e := evs[0]; e.Source != col.ID || e.Amount != 2 || e.Combat {
		t.Errorf("2 non-combat damage whose Source is the Colossus: %+v (Colossus asset %d)", e, col.ID)
	}
	s.WantDamage(other, 0)
	s.WantDamage(ally, 0)
	s.WantDamage(col, 0)
	if got := TotalDamage(s.G); got != 2 {
		t.Errorf("only the chosen unit is damaged: total %d, want 2", got)
	}
}

func TestCard_EarthshakerColossus_DeployOffersEveryNonScratchAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-005, FR-KWD-002h, SVY-R59
	s := NewScene(t)
	offered := ecBoard(s)
	ChooseAsset(s, s.G.Players[1].HQ)
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	d := TargetAsk(t, s)
	if d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single target decision for player 0: %+v", d)
	}
	WantOptions(t, d, "both Headquarters, the four units, both structures, the allied Warded unit and the Colossus; no Scratch Company and no opposing Warded unit",
		append(offered, AssetOf(s.G, c))...)
}

func TestCard_EarthshakerColossus_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, SVY-R59
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	MorphEnact(s, MorphManeuver())
	if a := s.G.Asset(foe.ID); a == nil || !a.FaceDown {
		t.Fatalf("setup: the opposing unit should be face down (FR-ENT-103)")
	}
	up := s.Put(1, ZoneMainTheater, Unit("FaceUp", 1, 5, ability.Keywords{}))
	ChooseAsset(s, up)
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	WantOptions(t, TargetAsk(t, s), "a face-down unit is a Scratch Company and not offered; the face-up unit, both Headquarters and the Colossus are",
		up, s.G.Players[0].HQ, s.G.Players[1].HQ, AssetOf(s.G, c))
}

func TestCard_EarthshakerColossus_AloneStillAsks(t *testing.T) {
	// Covers: FR-TGT-001, FR-MOD-001
	s := NewScene(t)
	c := s.Card("Earthshaker Colossus")
	StormChoose(s, func() *Asset { return AssetOf(s.G, c) })
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	col := AssetOf(s.G, c)
	WantOptions(t, TargetAsk(t, s), "both Headquarters are always legal, so the target is asked: the two Headquarters and the Colossus",
		s.G.Players[0].HQ, s.G.Players[1].HQ, col)
	if !s.Alive(col) {
		t.Fatalf("a 6/7 Colossus survives 2 damage")
	}
	s.WantDamage(col, 2)
}

func TestCard_EarthshakerColossus_DeployDamagesTheOpposingHeadquarters(t *testing.T) {
	// Covers: FR-CBT-003
	s := NewScene(t)
	hq1 := s.G.Players[1].HQ
	before := s.G.CurrentHealth(hq1)
	ChooseAsset(s, hq1)
	DeployPaid(s, 0, s.Card("Earthshaker Colossus"), ZoneReserves, 6, 0)
	if got := s.G.CurrentHealth(hq1); got != before-2 {
		t.Errorf("the opposing Headquarters remaining Health drops by 2: got %d, want %d (FR-CBT-003)", got, before-2)
	}
	if s.G.Outcome.Over {
		t.Errorf("the match is not over (FR-CBT-003)")
	}
}

func TestCard_EarthshakerColossus_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := NewScene(t)
	s.TargetBoard()
	s.Script(0, Answer{Timeout: true})
	DeployPaid(s, 0, s.Card("Earthshaker Colossus"), ZoneReserves, 6, 0)
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("asked %d times, want 1", n)
	}
	s.WantDamage(s.G.Players[0].HQ, 2)
	if got := TotalDamage(s.G); got != 2 {
		t.Errorf("a timeout deals exactly 2 to exactly one target, the first in fixed order, the choosing player's own Headquarters (FR-MOD-001 sec. 6, SVY-R16): total %d", got)
	}
}

func TestCard_EarthshakerColossus_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 2, ability.Keywords{}))
	ChooseAsset(s, foe)
	DeployPaid(s, 0, s.Card("Earthshaker Colossus"), ZoneReserves, 6, 0)
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("a Health 2 unit taking 2 dies and its card is in its owner's discard pile (FR-LAY-002)")
	}
}

func TestCard_EarthshakerColossus_ArmorAbsorbs(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	arm := s.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	ChooseAsset(s, arm)
	DeployPaid(s, 0, s.Card("Earthshaker Colossus"), ZoneReserves, 6, 0)
	if arm.Armor != 0 {
		t.Errorf("the first point of damage removes the 1 Armor: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
	s.WantDamage(arm, 1)
}

func TestCard_EarthshakerColossus_TargetGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R25
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			StormKill(s, foe)
		}
	})
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	if s.Alive(foe) {
		t.Fatalf("setup: the target should have left before the trigger resolves")
	}
	if n := len(DamageEvents(s.G.Log)); n != 0 {
		t.Errorf("a target that left before resolution is skipped and no damage event is logged: %d (FR-TGT-003, SVY-R25)", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no asset is dealt damage: total %d (FR-TGT-003)", got)
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("the Colossus stays on the battlefield")
	}
}

func TestCard_EarthshakerColossus_SourceGoneStillDeals(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	c := s.Card("Earthshaker Colossus")
	s.OnAbilityPlaced(func(int, StackItem) {
		if col := AssetOf(s.G, c); col != nil {
			StormKill(s, col)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: the Colossus should have left before the trigger resolves")
	}
	s.WantDamage(foe, 2)
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the Colossus card is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_EarthshakerColossus_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.OnTop(0, s.Card("Earthshaker Colossus"))
	inst := s.Give(0, s.Card("Growing Legion"))
	s.SetPool(0, 0, 1)
	s.Do(EnactAction(inst))
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Fatalf("Scratch 1 makes one Scratch Company in player 0's Reserves: %d face-down units (FR-ZON-005)", n)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no abilities, so no target is asked: asked %d (FR-ZON-005)", n)
	}
	s.WantDamage(foe, 0)
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no asset is dealt damage: total %d (FR-ZON-005)", got)
	}
}

// --- Attacking ---

func TestCard_EarthshakerColossus_AttackDealsTwoToTheChosenAsset(t *testing.T) {
	// Covers: FR-CBT-001, FR-CBT-002, SVY-R3
	e := ecAttackScene(t)
	s := e.s
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 1, 20, ability.Keywords{}))
	s.Do(s.Attack(e.col, def))
	s.WantDamage(e.hq1, 4)
	s.WantDamage(def, 6)
	s.WantDamage(e.col, 1)
	if n := len(s.Asked(0)); n != 2 {
		t.Errorf("one target question for the deploy and one for the attack: asked %d times, want 2", n)
	}
}

func TestCard_EarthshakerColossus_AttackOffersEveryNonScratchAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-005, FR-KWD-002h
	e := ecAttackScene(t)
	s := e.s
	offered := ecBoard(s)
	s.Do(s.Attack(e.col, offered[5]))
	asks := s.Asked(0)
	if len(asks) != 2 {
		t.Fatalf("one question for the deploy and one for the attack: asked %d times", len(asks))
	}
	WantOptions(t, asks[1], "both Headquarters, the four units (the defender and the units in Reserves included), both structures, the allied Warded unit and the Colossus; no Scratch Company and no opposing Warded unit",
		append(offered, e.col)...)
}

func TestCard_EarthshakerColossus_AttackTriggerResolvesBeforeCombat(t *testing.T) {
	// Covers: FR-CBT-002, FR-LAY-002
	e := ecAttackScene(t)
	s := e.s
	def := s.Put(1, ZoneMainTheater, Unit("Brittle", 5, 2, ability.Keywords{}))
	e.pick = def
	s.Do(s.Attack(e.col, def))
	if s.Alive(def) || !InDiscardPile(s.G.Players[1], def.Inst) {
		t.Errorf("the defender takes 2 from the attack trigger and is destroyed at the death sweep, its card in its owner's discard pile (FR-LAY-002)")
	}
	s.WantDamage(e.col, 0)
	s.WantDamage(e.hq1, 2)
}

func TestCard_EarthshakerColossus_EachAttackTriggersAgain(t *testing.T) {
	// Covers: FR-CBT-002
	e := ecAttackScene(t)
	s := e.s
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	chosen := s.Put(1, ZoneReserves, Unit("Chosen", 1, 5, ability.Keywords{}))
	s.Do(s.Attack(e.col, dummy))
	s.WantDamage(e.hq1, 4)
	s.EndTurn()
	s.EndTurn()
	e.pick = chosen
	s.Do(s.Attack(e.col, dummy))
	s.WantDamage(chosen, 2)
	s.WantDamage(e.hq1, 4)
	if n := len(s.Asked(0)); n != 3 {
		t.Errorf("one target question for the deploy and one for each attack: asked %d times, want 3", n)
	}
}

func TestCard_EarthshakerColossus_DefendingDoesNotTrigger(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	hq1 := s.G.Players[1].HQ
	ChooseAsset(s, hq1)
	c := s.Card("Earthshaker Colossus")
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	col := AssetOf(s.G, c)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: col.ID})
	s.EndTurn()
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 30, ability.Keywords{}))
	before := len(s.Asked(0))
	s.Do(s.Attack(hitter, col))
	if n := len(s.Asked(0)); n != before {
		t.Errorf("only attacking triggers the Colossus: asked %d more times while defending", n-before)
	}
	if n := len(NonCombatDamage(s.G.Log)); n != 1 {
		t.Errorf("only the deploy trigger dealt non-combat damage: %d events", n)
	}
	s.WantDamage(col, 1)
	s.WantDamage(hq1, 2)
}

package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0313: Culverin Brigade (unit, R4 T0, 5/4, Reserves): "When this
// unit deploys, deal 1 damage to each of up to 2 chosen opposing assets." The
// real card is loaded from data/cards. Player 0 deploys it from hand to Reserves
// with a pool of exactly R4 T0 and is the active player, unless a case says
// otherwise. The other cards are synthetic. Every opposing asset a case does not
// mean to kill has enough health to survive 1 damage.

// cbOneQuestion returns the one "up to" DecideTarget question put to player 0.
func cbOneQuestion(t *testing.T, s *Scene, max int) Decision {
	t.Helper()
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one up-to-2 slot is one question: asked %d times (FR-TGT-002)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 0 || d.Max != max {
		t.Errorf("the question is a DecideTarget for the deploying player with Min 0, Max %d: %+v", max, d)
	}
	return d
}

func cbFoe(s *Scene, name string, zone Zone, health int) *Asset {
	return s.Put(1, zone, Unit(name, 1, health, ability.Keywords{}))
}

func TestCard_CulverinBrigade_EntersReservesAsFiveFour(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.ScriptPlan(0, nil, nil, Pick())
	c := s.Card("Culverin Brigade")
	DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("Culverin Brigade is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 5 || p.Health != 4 {
		t.Errorf("Culverin Brigade is a 5/4: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("Culverin Brigade costs R4 T0, leaving an empty pool: R%d T%d", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Culverin Brigade")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 4, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying Culverin Brigade to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_CulverinBrigade_DealsOneToEachOfTwoChosen(t *testing.T) {
	// Covers: FR-TGT-002, FR-LAY-002, SVY-R11
	s := NewScene(t)
	f1 := cbFoe(s, "Foe1", ZoneMainTheater, 5)
	f2 := cbFoe(s, "Foe2", ZoneReserves, 5)
	f3 := cbFoe(s, "Foe3", ZoneMainTheater, 5)
	s.ScriptPlan(0, nil, nil, Pick(f1, f2))
	c := s.Card("Culverin Brigade")
	DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	cbOneQuestion(t, s, 2)
	s.WantDamage(f1, 1)
	s.WantDamage(f2, 1)
	s.WantDamage(f3, 0)
	ev := NonCombatDamage(s.G.Log)
	if len(ev) != 2 {
		t.Errorf("two chosen assets are two non-combat damage instances: %d (FR-LAY-002)", len(ev))
	}
	for _, e := range ev {
		if e.Source != AssetOf(s.G, c).ID {
			t.Errorf("the damage comes from Culverin Brigade: source %d, want %d", e.Source, AssetOf(s.G, c).ID)
		}
	}
}

func TestCard_CulverinBrigade_OffersEveryOpposingAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h, FR-ZON-005
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	foeMain := cbFoe(s, "FoeMain", ZoneMainTheater, 5)
	foeRes := cbFoe(s, "FoeRes", ZoneReserves, 5)
	s.Put(0, ZoneMainTheater, Structure("AllyStructure", 0, 5, ability.Keywords{}))
	foeStruct := s.Put(1, ZoneMainTheater, Structure("FoeStructure", 0, 5, ability.Keywords{}))
	s.PutScratch(0)
	foeScratch := s.PutScratch(1)
	s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptPlan(0, nil, nil, Pick())
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	d := cbOneQuestion(t, s, 2)
	WantOptions(t, d, "player 1's Headquarters, the two opposing units, the opposing structure and the opposing Scratch Company; no allied asset, Culverin Brigade or Warded unit (FR-TGT-001, FR-KWD-002h, FR-ZON-005)",
		s.G.Players[1].HQ, foeMain, foeRes, foeStruct, foeScratch)
}

func TestCard_CulverinBrigade_MayChooseOne(t *testing.T) {
	// Covers: SVY-R11
	s := NewScene(t)
	f1 := cbFoe(s, "Foe1", ZoneMainTheater, 5)
	f2 := cbFoe(s, "Foe2", ZoneMainTheater, 5)
	s.ScriptPlan(0, nil, nil, Pick(f1))
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	WantDealt(t, s.G, f1, 1, 1, "the one chosen unit takes 1 damage")
	WantDealt(t, s.G, f2, 0, 0, "the unchosen unit takes none")
	if n := len(NonCombatDamage(s.G.Log)); n != 1 {
		t.Errorf("one chosen asset is one damage instance in all: %d", n)
	}
}

func TestCard_CulverinBrigade_MayChooseNone(t *testing.T) {
	// Covers: FR-TGT-002
	s := NewScene(t)
	cbFoe(s, "Foe1", ZoneMainTheater, 5)
	s.ScriptPlan(0, nil, nil, Pick())
	c := s.Card("Culverin Brigade")
	DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	cbOneQuestion(t, s, 2)
	WantNoNonCombatDamage(t, s.G, "up to 2 allows choosing none")
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing takes damage: total %d (FR-TGT-002)", got)
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("Culverin Brigade stays on the battlefield")
	}
}

func TestCard_CulverinBrigade_TimeoutChoosesNone(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	cbFoe(s, "Foe1", ZoneMainTheater, 5)
	cbFoe(s, "Foe2", ZoneReserves, 5)
	s.ScriptPlan(0, nil, nil, TimeoutPick)
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	cbOneQuestion(t, s, 2)
	WantNoNonCombatDamage(t, s.G, "an up-to-N selection that times out chooses none (FR-MOD-001 section 6)")
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing takes damage: total %d (FR-MOD-001 section 6)", got)
	}
}

func TestCard_CulverinBrigade_OnlyTheHeadquartersStillAsks(t *testing.T) {
	// Covers: FR-MOD-001, FR-CBT-003
	s := NewScene(t)
	hq1 := s.G.Players[1].HQ
	s.ScriptPlan(0, nil, nil, Pick(hq1))
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	d := cbOneQuestion(t, s, 1)
	WantOptions(t, d, "only player 1's Headquarters is legal", hq1)
	s.WantDamage(hq1, 1)
	if s.G.Outcome.Over {
		t.Errorf("1 damage to a Headquarters does not end the match (FR-CBT-003): %+v", s.G.Outcome)
	}
}

func TestCard_CulverinBrigade_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	frail := cbFoe(s, "Frail", ZoneMainTheater, 1)
	inst := frail.Inst
	other := cbFoe(s, "Sturdy", ZoneReserves, 5)
	s.ScriptPlan(0, nil, nil, Pick(frail, other))
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	if s.Alive(frail) || !InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("a Health 1 unit taking 1 dies and its card is in its owner's discard pile (FR-LAY-002)")
	}
	s.WantDamage(other, 1)
}

func TestCard_CulverinBrigade_ArmorAbsorbs(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	arm := s.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	s.ScriptPlan(0, nil, nil, Pick(arm))
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	s.WantDamage(arm, 0)
	if arm.Armor != 0 {
		t.Errorf("the 1 Armor absorbs the 1 damage and is spent: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
}

func TestCard_CulverinBrigade_OneTargetGoneTheOtherStillTakesOne(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R25
	s := NewScene(t)
	gone := cbFoe(s, "Fleeting", ZoneMainTheater, 5)
	stay := cbFoe(s, "Staying", ZoneReserves, 5)
	s.ScriptPlan(0, nil, nil, Pick(gone, stay))
	done := false
	s.OnAbilityPlaced(func(int, StackItem) {
		if !done && s.Alive(gone) {
			done = true
			StormKill(s, gone)
		}
	})
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	if !done {
		t.Fatalf("setup: the trigger should have been placed")
	}
	s.WantDamage(stay, 1)
	if n := len(NonCombatDamage(s.G.Log)); n != 1 {
		t.Errorf("only the remaining target takes damage, one instance: %d (FR-TGT-003, SVY-R25)", n)
	}
}

func TestCard_CulverinBrigade_TargetGainsWardDealsNothingToIt(t *testing.T) {
	// Covers: FR-TGT-003, FR-KWD-002h
	s := NewScene(t)
	warded := cbFoe(s, "Soon Warded", ZoneMainTheater, 5)
	other := cbFoe(s, "Other", ZoneReserves, 5)
	s.ScriptPlan(0, nil, nil, Pick(warded, other))
	done := false
	s.OnAbilityPlaced(func(int, StackItem) {
		if !done {
			done = true
			warded.Inst.Card.Keywords.Ward = true
		}
	})
	DeployPaid(s, 0, s.Card("Culverin Brigade"), ZoneReserves, 4, 0)
	if !done {
		t.Fatalf("setup: the trigger should have been placed")
	}
	s.WantDamage(warded, 0)
	s.WantDamage(other, 1)
}

func TestCard_CulverinBrigade_SourceGoneStillDeals(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	foe := cbFoe(s, "Foe", ZoneMainTheater, 5)
	s.ScriptPlan(0, nil, nil, Pick(foe))
	c := s.Card("Culverin Brigade")
	s.OnAbilityPlaced(func(int, StackItem) {
		if cb := AssetOf(s.G, c); cb != nil {
			StormKill(s, cb)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 4, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: Culverin Brigade should have left before resolution")
	}
	s.WantDamage(foe, 1)
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the card of Culverin Brigade is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_CulverinBrigade_OnlyItsOwnDeployTriggers(t *testing.T) {
	// Covers: FR-TRN-003, FR-ZON-005
	s := NewScene(t)
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	brigade := s.Put(0, ZoneMainTheater, s.Card("Culverin Brigade"))
	s.ScriptPlan(0, nil, nil)
	s.Do(s.Attack(brigade, dummy))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("attacking is not deploying, so no target is asked: asked %d (FR-TRN-003)", n)
	}
	WantNoNonCombatDamage(t, s.G, "Culverin Brigade has only a deploy trigger")

	s2 := NewScene(t)
	foe := cbFoe(s2, "Foe", ZoneMainTheater, 5)
	s2.ScriptPlan(0, nil, nil)
	s2.OnTop(0, s2.Card("Culverin Brigade"))
	inst := s2.Give(0, s2.Card("Growing Legion"))
	s2.SetPool(0, 0, 1)
	s2.Do(EnactAction(inst))
	if n := FaceDownCount(s2.G.Players[0]); n != 1 {
		t.Fatalf("Scratch 1 makes one Scratch Company in player 0's Reserves: %d face-down units (FR-ZON-005)", n)
	}
	if n := len(s2.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no abilities, so nothing is asked: asked %d (FR-ZON-005)", n)
	}
	s2.WantDamage(foe, 0)
	if got := TotalDamage(s2.G); got != 0 {
		t.Errorf("no asset is dealt damage: total %d (FR-ZON-005)", got)
	}
}

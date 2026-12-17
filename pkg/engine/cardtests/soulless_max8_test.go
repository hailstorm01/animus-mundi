package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0320 (FR-TRN-003, FR-SET-004, FR-TGT-001, FR-TGT-003, FR-MOD-001,
// FR-LAY-002, FR-KWD-002d, FR-KWD-002h, FR-KWD-002k, FR-ZON-004, FR-ZON-005,
// FR-REP-004): MAX-8 Autonomous Warsuit (Soulless unit, Cybernetic and
// Mechanized, R6 T0, Reserves, 4/7), loaded from data/cards: "When this unit
// deploys, deal 2 damage to chosen asset. Chosen asset heals 2." Each chosen
// asset is its own slot (SVY-R35): the first is dealt 2 damage, the second is
// healed 2, and the two may be the same asset. Player 0 controls the Warsuit
// and is the active player, deploying it from hand to Reserves with exactly R6 T0.

const mxName = "MAX-8 Autonomous Warsuit"

// mxChoose makes seat 0 answer its successive target questions with the asset
// each pick function returns when asked (so the Warsuit itself can be picked).
// It records every decision in s.Asked(0).
func mxChoose(s *Scene, picks ...func() *Asset) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	next := 0
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if next >= len(picks) {
			s.T.Errorf("seat 0 asked past its script: %q", d.Prompt)
			return Answer{Timeout: true}
		}
		want := picks[next]()
		next++
		for i, o := range d.Options {
			if want != nil && o.Ref == want.ID {
				return Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("the chosen asset is not among the options %v", Refs(d))
		return Answer{Timeout: true}
	})
}

func mxFixed(a *Asset) func() *Asset { return func() *Asset { return a } }

func mxSelf(s *Scene, c *Card) func() *Asset { return func() *Asset { return AssetOf(s.G, c) } }

func mxHeals(log []Event, a *Asset) []Event {
	var out []Event
	for _, e := range EventsOfKind(log, EventHeal) {
		if e.Target == a.ID {
			out = append(out, e)
		}
	}
	return out
}

func TestCard_MAX8AutonomousWarsuit_EntersReservesAsFourSeven(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	mxChoose(s, mxFixed(s.G.Players[0].HQ), mxFixed(s.G.Players[0].HQ))
	c := s.Card(mxName)
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("the Warsuit is on the battlefield in player 0's Reserves after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 4 || p.Health != 7 {
		t.Errorf("the Warsuit is a 4/7: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed unit enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Warsuit costs R6: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card(mxName)
	inst2 := s2.Give(0, c2)
	s2.SetPool(0, 6, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneMainTheater})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Warsuit to the Main Theater is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card(mxName)
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 5, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneReserves})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with R5 the Warsuit (cost R6) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_MAX8AutonomousWarsuit_AsksTwoSlotsDamageFirst(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R35, SVY-R3
	s := NewScene(t)
	b := s.TargetBoard()
	s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	b.U0.Damage = 2
	mxChoose(s, mxFixed(b.U1), mxFixed(b.U0))
	askedAtPlace := -1
	s.OnAbilityPlaced(func(n int, _ StackItem) {
		if askedAtPlace < 0 {
			askedAtPlace = n
		}
	})
	c := s.Card(mxName)
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	war := AssetOf(s.G, c)
	if war == nil {
		t.Fatalf("the Warsuit is on the battlefield")
	}
	asks := AskedKind(s, 0, DecideTarget)
	if len(asks) != 2 {
		t.Fatalf("two target questions, one per chosen-asset slot: asked %d (FR-TGT-001, SVY-R35)", len(asks))
	}
	if askedAtPlace != 2 {
		t.Errorf("both targets are chosen on placement, before the trigger resolves: %d asked at placement (SVY-R3)", askedAtPlace)
	}
	for i, d := range asks {
		if d.Player != 0 {
			t.Errorf("question %d is put to player 0: %+v", i, d)
		}
		WantOptions(t, d, "both Headquarters, the six board assets and the Warsuit; no opposing Warded unit",
			s.G.Players[0].HQ, s.G.Players[1].HQ, b.U0, b.S0, b.C0, b.U1, b.S1, b.C1, war)
	}
	s.WantDamage(b.U1, 2)
	s.WantDamage(b.U0, 0)
	if evs := DamageTo(s.G.Log, b.U1); len(evs) != 1 || evs[0].Amount != 2 || evs[0].Source != war.ID {
		t.Errorf("the first answer takes one non-combat 2 damage instance from the Warsuit: %+v", evs)
	}
	if got := TotalDamage(s.G); got != 2 {
		t.Errorf("no other asset's damage changes: total %d, want 2", got)
	}
}

func TestCard_MAX8AutonomousWarsuit_AlliedWardedUnitIsOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	allyWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	hq := s.G.Players[0].HQ
	mxChoose(s, mxFixed(hq), mxFixed(hq))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	asks := AskedKind(s, 0, DecideTarget)
	if len(asks) != 2 {
		t.Fatalf("two target questions: asked %d", len(asks))
	}
	for i, d := range asks {
		var gotAlly, gotFoe bool
		for _, o := range d.Options {
			gotAlly = gotAlly || o.Ref == allyWard.ID
			gotFoe = gotFoe || o.Ref == foeWard.ID
		}
		if !gotAlly {
			t.Errorf("question %d offers the allied Warded unit (FR-KWD-002h)", i)
		}
		if gotFoe {
			t.Errorf("question %d does not offer the opposing Warded unit (FR-KWD-002h)", i)
		}
	}
}

func TestCard_MAX8AutonomousWarsuit_SameAssetForBothTakesTwoThenHealsTwo(t *testing.T) {
	// Covers: SVY-R35, FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 2, ability.Keywords{}))
	mxChoose(s, mxFixed(foe), mxFixed(foe))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if !s.Alive(foe) {
		t.Fatalf("the death sweep runs only after the whole trigger, so the unit healed back to 0 damage survives (FR-LAY-002, SVY-R35)")
	}
	s.WantDamage(foe, 0)
	dmg, heal := DamageTo(s.G.Log, foe), mxHeals(s.G.Log, foe)
	if len(dmg) != 1 || dmg[0].Amount != 2 || len(heal) != 1 || heal[0].Amount != 2 {
		t.Fatalf("it took 2 damage and then healed 2: damage %+v, heal %+v", dmg, heal)
	}
	if dmg[0].Seq >= heal[0].Seq {
		t.Errorf("the damage step precedes the heal step (SVY-R35)")
	}
}

func TestCard_MAX8AutonomousWarsuit_HealsAnotherAssetLethallyDamagedOneDies(t *testing.T) {
	// Covers: FR-LAY-002, FR-KWD-002d
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 2, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Hurt", 1, 9, ability.Keywords{}))
	ally.Damage = 3
	mxChoose(s, mxFixed(foe), mxFixed(ally))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("a Health 2 unit taking 2 dies at the sweep and its card is in its owner's discard pile (FR-LAY-002)")
	}
	s.WantDamage(ally, 1)
}

func TestCard_MAX8AutonomousWarsuit_HealNeverGoesBelowZero(t *testing.T) {
	// Covers: FR-KWD-002d
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Hurt", 1, 9, ability.Keywords{}))
	ally.Damage = 1
	mxChoose(s, mxFixed(s.G.Players[1].HQ), mxFixed(ally))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	s.WantDamage(ally, 0)

	s2 := NewScene(t)
	whole := s2.Put(0, ZoneMainTheater, Unit("Whole", 1, 9, ability.Keywords{}))
	mxChoose(s2, mxFixed(s2.G.Players[1].HQ), mxFixed(whole))
	DeployPaid(s2, 0, s2.Card(mxName), ZoneReserves, 6, 0)
	s2.WantDamage(whole, 0)
	if h := mxHeals(s2.G.Log, whole); len(h) != 1 || h[0].Amount != 0 {
		t.Errorf("healing an undamaged asset logs a heal of 0 and changes nothing: %+v", h)
	}
}

func TestCard_MAX8AutonomousWarsuit_CanHealAHeadquarters(t *testing.T) {
	// Covers: FR-KWD-002d, FR-CBT-003
	s := NewScene(t)
	hq0, hq1 := s.G.Players[0].HQ, s.G.Players[1].HQ
	hq0.Damage = 3
	before := s.G.CurrentHealth(hq1)
	mxChoose(s, mxFixed(hq1), mxFixed(hq0))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	s.WantDamage(hq0, 1)
	if got := s.G.CurrentHealth(hq1); got != before-2 {
		t.Errorf("the opposing Headquarters remaining Health drops by 2: got %d, want %d", got, before-2)
	}
	if s.G.Outcome.Over {
		t.Errorf("the match is not over")
	}
}

func TestCard_MAX8AutonomousWarsuit_CanDamageItself(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	c := s.Card(mxName)
	mxChoose(s, mxSelf(s, c), mxFixed(ally))
	DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	war := AssetOf(s.G, c)
	if war == nil {
		t.Fatalf("a 4/7 Warsuit survives 2 damage")
	}
	s.WantDamage(war, 2)
}

func TestCard_MAX8AutonomousWarsuit_ScratchCompanyCanBeKilled(t *testing.T) {
	// Covers: FR-ZON-005, FR-LAY-002
	s := NewScene(t)
	sc := s.PutScratch(1)
	hq := s.G.Players[0].HQ
	mxChoose(s, mxFixed(sc), mxFixed(hq))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if s.Alive(sc) {
		t.Errorf("a Scratch Company (1/1) taking 2 damage is destroyed at the sweep (FR-ZON-005, FR-LAY-002)")
	}
}

func TestCard_MAX8AutonomousWarsuit_ArmorAbsorbsAndHealLeavesArmor(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	arm := s.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	mxChoose(s, mxFixed(arm), mxFixed(s.G.Players[0].HQ))
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if arm.Armor != 0 {
		t.Errorf("the first point of damage removes the 1 Armor: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
	s.WantDamage(arm, 1)

	s2 := NewScene(t)
	arm2 := s2.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	arm2.Damage = 1
	mxChoose(s2, mxFixed(arm2), mxFixed(arm2))
	DeployPaid(s2, 0, s2.Card(mxName), ZoneReserves, 6, 0)
	s2.WantDamage(arm2, 0)
	if arm2.Armor != 0 {
		t.Errorf("heal leaves Armor alone and never restores it: Armor %d, want 0 (FR-KWD-002d)", arm2.Armor)
	}
}

func TestCard_MAX8AutonomousWarsuit_TimeoutTakesTheFirstOptionForEach(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := NewScene(t)
	s.TargetBoard()
	hq0 := s.G.Players[0].HQ
	hq0.Damage = 1
	s.Script(0, Answer{Timeout: true}, Answer{Timeout: true})
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if n := len(s.Asked(0)); n != 2 {
		t.Fatalf("asked %d times, want 2", n)
	}
	s.WantDamage(hq0, 1)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("each timeout takes the first option in fixed order, the choosing player's own Headquarters: it took 2 and healed 2 (FR-MOD-001 sec. 6, SVY-R16): total %d, want 1", got)
	}
}

func TestCard_MAX8AutonomousWarsuit_DamageTargetGoneStillHeals(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R25
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Hurt", 1, 9, ability.Keywords{}))
	ally.Damage = 2
	mxChoose(s, mxFixed(foe), mxFixed(ally))
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			StormKill(s, foe)
		}
	})
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if s.Alive(foe) {
		t.Fatalf("setup: the damage target should have left before the trigger resolves")
	}
	if n := len(NonCombatDamage(s.G.Log)); n != 0 {
		t.Errorf("no damage is dealt to a target that left: %d events (FR-TGT-003, SVY-R25)", n)
	}
	s.WantDamage(ally, 0)
}

func TestCard_MAX8AutonomousWarsuit_HealTargetGoneStillDamages(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Fleeting", 1, 9, ability.Keywords{}))
	ally.Damage = 2
	mxChoose(s, mxFixed(foe), mxFixed(ally))
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(ally) {
			StormKill(s, ally)
		}
	})
	DeployPaid(s, 0, s.Card(mxName), ZoneReserves, 6, 0)
	if s.Alive(ally) {
		t.Fatalf("setup: the heal target should have left before the trigger resolves")
	}
	s.WantDamage(foe, 2)
}

func TestCard_MAX8AutonomousWarsuit_SourceGoneStillResolves(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Hurt", 1, 9, ability.Keywords{}))
	ally.Damage = 2
	mxChoose(s, mxFixed(foe), mxFixed(ally))
	c := s.Card(mxName)
	s.OnAbilityPlaced(func(int, StackItem) {
		if war := AssetOf(s.G, c); war != nil {
			StormKill(s, war)
		}
	})
	inst := DeployPaid(s, 0, c, ZoneReserves, 6, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: the Warsuit should have left before the trigger resolves")
	}
	s.WantDamage(foe, 2)
	s.WantDamage(ally, 0)
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the Warsuit card is in its owner's discard pile (FR-ZON-004)")
	}
}

func TestCard_MAX8AutonomousWarsuit_FaceDownScratchDoesNothing(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.OnTop(0, s.Card(mxName))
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
		t.Errorf("no asset's damage changes: total %d (FR-ZON-005)", got)
	}
}

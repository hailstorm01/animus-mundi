// Tests for T-0310 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-REP-004, FR-LAY-002,
// FR-KWD-002h, FR-KWD-002k, FR-ZON-005, FR-ENT-103, FR-CBT-003): the Soulless
// Maneuver Bring It Down, loaded from data/cards. Player 0 enacts; player 1 is
// the opponent.
//
// Bring It Down: "Deal 2 damage to chosen non-Scratch asset." Cost 1 Tactics.
package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

func TestCard_BringItDown_DealsTwoToTheChosenAsset(t *testing.T) {
	// Covers: FR-MNV-001, FR-LAY-002
	s := NewScene(t)
	hit := s.Put(1, ZoneMainTheater, Unit("Hit", 1, 5, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	ChooseAsset(s, hit)
	s.Do(EnactAction(inst))
	s.WantDamage(hit, 2)
	if got := s.G.CurrentHealth(hit); got != 3 {
		t.Errorf("a health 5 unit with 2 damage has health 3, got %d (FR-LAY-002)", got)
	}
	s.WantDamage(other, 0)
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the 1 Tactics is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Bring It Down ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_BringItDown_OffersEveryNonScratchAsset(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R29
	s := NewScene(t)
	aRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	aMain := s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 5, ability.Keywords{}))
	fRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	fMain := s.Put(1, ZoneMainTheater, Unit("FoeMain", 1, 5, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Structure("FWall", 0, 5, ability.Keywords{}))
	s.PutScratch(0)
	s.PutScratch(1)
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	WantOptions(t, d, "the four units, the structure and both Headquarters (Scratch Companies excluded)",
		aRes, aMain, fRes, fMain, wall, s.G.Players[0].HQ, s.G.Players[1].HQ)
}

func TestCard_BringItDown_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, FR-TGT-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	MorphEnact(s, MorphManeuver())
	if a := s.G.Asset(foe.ID); a == nil || !a.FaceDown {
		t.Fatalf("setup: the opposing unit should be face down (FR-ENT-103)")
	}
	up := s.Put(1, ZoneMainTheater, Unit("FaceUp", 1, 5, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	WantOptions(t, d, "a face-down unit is a Scratch Company and not offered; the face-up unit and both Headquarters are",
		up, s.G.Players[0].HQ, s.G.Players[1].HQ)
}

func TestCard_BringItDown_EnactableWithOnlyHeadquarters(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.PutScratch(0)
	s.PutScratch(1)
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("a Headquarters is a legal non-Scratch asset, so the Enact is offered (SVY-R29)")
	}
	own := s.G.Players[0].HQ
	ChooseAsset(s, own)
	s.Do(EnactAction(inst))
	WantOptions(t, TargetAsk(t, s), "only the two Headquarters", s.G.Players[0].HQ, s.G.Players[1].HQ)
	s.WantDamage(own, 2)
}

func TestCard_BringItDown_DamagesTheOpposingHeadquarters(t *testing.T) {
	// Covers: FR-CBT-003
	s := NewScene(t)
	hq1 := s.G.Players[1].HQ
	before := s.G.CurrentHealth(hq1)
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	ChooseAsset(s, hq1)
	s.Do(EnactAction(inst))
	if got := s.G.CurrentHealth(hq1); got != before-2 {
		t.Errorf("the opposing Headquarters remaining Health drops by 2: got %d, want %d (FR-CBT-003)", got, before-2)
	}
	if s.G.Outcome.Over {
		t.Errorf("the match is not over (FR-CBT-003)")
	}
}

func TestCard_BringItDown_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 2, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if s.Alive(foe) {
		t.Errorf("a unit with health 2 takes 2 damage and is destroyed (FR-LAY-002)")
	}
	if !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("the destroyed unit's card is in its owner's discard pile (FR-LAY-002)")
	}
}

func TestCard_BringItDown_ResistantAndArmorApply(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	res := s.Put(1, ZoneMainTheater, Unit("Resistant", 1, 5, ability.Keywords{Resistant: 1}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	ChooseAsset(s, res)
	s.Do(EnactAction(inst))
	s.WantDamage(res, 1)

	s2 := NewScene(t)
	arm := s2.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	inst2 := GivePaid(s2, 0, s2.Card("Bring It Down"), 0, 1)
	ChooseAsset(s2, arm)
	s2.Do(EnactAction(inst2))
	if arm.Armor != 0 {
		t.Errorf("the first point of damage removes the 1 Armor: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
	s2.WantDamage(arm, 1)
}

func TestCard_BringItDown_WardedOpposingAssetNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	allyWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	d := EnactAsk(t, s, inst, Answer{Picks: []int{0}})
	var foeOffered, allyOffered bool
	for _, o := range d.Options {
		foeOffered = foeOffered || o.Ref == foeWard.ID
		allyOffered = allyOffered || o.Ref == allyWard.ID
	}
	if foeOffered {
		t.Errorf("an opposing Warded unit cannot be chosen (FR-KWD-002h)")
	}
	if !allyOffered {
		t.Errorf("an allied Warded unit can be chosen: Ward stops only opponents (FR-KWD-002h)")
	}
}

func TestCard_BringItDown_TargetGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Bring It Down"), 0, 1)
	ChooseAsset(s, foe)
	s.AtPlace(func(e Event) bool { return e.Card == "Bring It Down" }, func() { StormKill(s, foe) })
	s.Do(EnactAction(inst))
	if s.Alive(foe) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("the target is gone, so nothing is dealt damage: total %d (FR-TGT-003)", got)
	}
	s.WantDamage(other, 0)
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Bring It Down still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_BringItDown_PaysOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	inst := s.Give(0, s.Card("Bring It Down"))
	s.SetPool(0, 0, 0)
	if OffersEnact(s.G, inst) {
		t.Errorf("with R0 T0 the Enact is not offered (FR-MNV-001)")
	}
	s.SetPool(0, 0, 1)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with R0 T1 the Enact is offered (FR-MNV-001)")
	}
	ChooseAsset(s, s.G.Players[1].HQ)
	s.Do(EnactAction(inst))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

// --- Armored Charge (T-0331) ---
//
// Armored Charge: "Regroup chosen allied Mechanized unit. It heals 5 and gains 2
// armor." Cost 3 Tactics. Loaded from data/cards. Player 0 enacts.

// acMech is a synthetic Mechanized unit: health 8, with the Mechanized subtype.
func acMech(name string) *Card {
	c := Unit(name, 2, 8, ability.Keywords{})
	c.Subtypes = []string{"Mechanized"}
	return c
}

func TestCard_ArmoredCharge_RegroupsHealsAndArmorsTheChosenUnit(t *testing.T) {
	// Covers: FR-KWD-002n, FR-KWD-002d, FR-KWD-002k, FR-MNV-001
	s := NewScene(t)
	chosen := s.Put(0, ZoneMainTheater, acMech("Chosen"))
	other := s.Put(0, ZoneMainTheater, acMech("Other"))
	chosen.Exhausted, chosen.Damage = true, 6
	other.Exhausted, other.Damage = true, 3
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	ChooseAsset(s, chosen)
	from := len(s.G.Log)
	s.Do(EnactAction(inst))
	if chosen.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
	s.WantDamage(chosen, 1)
	if chosen.Armor != 2 {
		t.Errorf("chosen Armor %d, want 2 (FR-KWD-002k)", chosen.Armor)
	}
	if !other.Exhausted || other.Damage != 3 || other.Armor != 0 {
		t.Errorf("the other unit changed: Exhausted %v, damage %d, Armor %d; want Exhausted, 3, 0", other.Exhausted, other.Damage, other.Armor)
	}
	evs := EffectEvents(s.G, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("ready events %+v, want exactly one, naming the chosen unit (FR-KWD-002n)", evs)
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the 3 Tactics is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Armored Charge ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_ArmoredCharge_ReadiedUnitMayBeChosenAndStillHealsAndArmors(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n
	s := NewScene(t)
	ready := s.Put(0, ZoneMainTheater, acMech("Fresh"))
	tired := s.Put(0, ZoneMainTheater, acMech("Tired"))
	ready.Damage = 3
	tired.Exhausted = true
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	ChooseAsset(s, ready)
	from := len(s.G.Log)
	s.Do(EnactAction(inst))
	WantOptions(t, TargetAsk(t, s), "a Readied unit is a legal choice (SVY-R57)", ready, tired)
	if ready.Exhausted {
		t.Errorf("the Readied unit is Exhausted, want it to stay Readied (SVY-R57)")
	}
	s.WantDamage(ready, 0)
	if ready.Armor != 2 {
		t.Errorf("Armor %d, want 2 (FR-TGT-001: the rest of the effect still applies)", ready.Armor)
	}
	if n := len(EffectEvents(s.G, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (nothing changed)", n)
	}
	if !tired.Exhausted {
		t.Errorf("the unchosen Exhausted unit was readied")
	}
}

func TestCard_ArmoredCharge_OffersOnlyAlliedMechanizedUnits(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-005
	s := NewScene(t)
	mRes := s.Put(0, ZoneReserves, acMech("MechRes"))
	mMain := s.Put(0, ZoneMainTheater, acMech("MechMain"))
	s.Put(0, ZoneMainTheater, Unit("Plain", 2, 8, ability.Keywords{}))
	wall := Structure("MechWall", 0, 8, ability.Keywords{})
	wall.Subtypes = []string{"Mechanized"}
	s.Put(0, ZoneMainTheater, wall)
	s.Put(1, ZoneMainTheater, acMech("FoeMech"))
	s.PutScratch(0)
	s.PutScratch(1)
	d := EnactAsk(t, s, GivePaid(s, 0, s.Card("Armored Charge"), 0, 3), Answer{Picks: []int{0}})
	WantOptions(t, d, "only the two allied Mechanized units", mRes, mMain)
}

func TestCard_ArmoredCharge_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, FR-TGT-001
	s := NewScene(t)
	victim := s.Put(0, ZoneMainTheater, acMech("Victim"))
	up1 := s.Put(0, ZoneMainTheater, acMech("Up1"))
	up2 := s.Put(0, ZoneReserves, acMech("Up2"))
	morph := Maneuver("Mutate Ally", 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
		Steps:   []ability.Step{{Op: ability.OpMorphScratch, Subject: ability.SubjectTarget}},
	})
	ChooseAsset(s, victim)
	s.Do(EnactAction(s.Give(0, morph)))
	if a := s.G.Asset(victim.ID); a == nil || !a.FaceDown {
		t.Fatalf("setup: the allied unit should be face down (FR-ENT-103)")
	}
	d := EnactAsk(t, s, GivePaid(s, 0, s.Card("Armored Charge"), 0, 3), Answer{Picks: []int{0}})
	WantOptions(t, d, "a face-down unit is a Scratch Company, not Mechanized; the two face-up units are offered", up1, up2)
}

func TestCard_ArmoredCharge_NeedsAnAlliedMechanizedUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Plain", 2, 8, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, acMech("FoeMech"))
	s.PutScratch(0)
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	if OffersEnact(s.G, inst) {
		t.Fatalf("with no allied Mechanized unit the Enact is not offered (SVY-R29)")
	}
	s.Put(0, ZoneReserves, acMech("Mech"))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with an allied Mechanized unit the Enact is offered (SVY-R29)")
	}
}

func TestCard_ArmoredCharge_OneLegalUnitIsTakenUnasked(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, acMech("Only"))
	u.Exhausted, u.Damage = true, 2
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	s.Script(0)
	s.Do(EnactAction(inst))
	if n := len(AskedKind(s, 0, DecideTarget)); n != 0 {
		t.Errorf("%d target questions asked, want 0 (FR-MOD-001 section 1: a single legal option is taken)", n)
	}
	if u.Exhausted || u.Damage != 0 || u.Armor != 2 {
		t.Errorf("unit Exhausted %v, damage %d, Armor %d; want Readied, 0, 2", u.Exhausted, u.Damage, u.Armor)
	}
}

func TestCard_ArmoredCharge_AlliedWardedUnitIsOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	wc := acMech("Warded")
	wc.Keywords.Ward = true
	warded := s.Put(0, ZoneMainTheater, wc)
	plain := s.Put(0, ZoneMainTheater, acMech("Plain"))
	d := EnactAsk(t, s, GivePaid(s, 0, s.Card("Armored Charge"), 0, 3), Answer{Picks: []int{0}})
	WantOptions(t, d, "Ward stops only opponents, so an allied Warded unit is offered", warded, plain)
}

func TestCard_ArmoredCharge_HealNeverGoesBelowZero(t *testing.T) {
	// Covers: FR-KWD-002d
	s := NewScene(t)
	hurt := s.Put(0, ZoneMainTheater, acMech("Hurt"))
	whole := s.Put(0, ZoneMainTheater, acMech("Whole"))
	hurt.Damage = 2
	ChooseAsset(s, hurt)
	s.Do(EnactAction(GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)))
	s.WantDamage(hurt, 0)

	ChooseAsset(s, whole)
	s.Do(EnactAction(GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)))
	s.WantDamage(whole, 0)
	if whole.Armor != 2 {
		t.Errorf("an undamaged unit still gains Armor 2: got %d (FR-KWD-002d)", whole.Armor)
	}
}

func TestCard_ArmoredCharge_ArmorAddsToPrintedArmorAndLasts(t *testing.T) {
	// Covers: FR-KWD-002k, FR-LAY-002
	s := NewScene(t)
	core := s.Put(0, ZoneReserves, s.Card("Sentinel Warsuit Core"))
	s.Put(0, ZoneMainTheater, acMech("Other"))
	ChooseAsset(s, core)
	s.Do(EnactAction(GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)))
	if core.Armor != 4 {
		t.Fatalf("printed Armor 2 plus 2 is Armor 4, got %d (FR-KWD-002k)", core.Armor)
	}
	s.EndTurn()
	if core.Armor != 4 {
		t.Errorf("Armor never expires at end of turn: got %d, want 4 (FR-KWD-002k)", core.Armor)
	}
}

func TestCard_ArmoredCharge_RegroupedUnitMayAttack(t *testing.T) {
	// Covers: FR-KWD-002n
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, acMech("Attacker"))
	u.Exhausted = true
	canAttack := func() bool {
		for _, a := range s.G.LegalActions() {
			if a.Kind == ActAttack && a.Asset == u.ID {
				return true
			}
		}
		return false
	}
	if canAttack() {
		t.Fatalf("precondition: an Exhausted unit is offered an attack")
	}
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	s.Script(0)
	s.Do(EnactAction(inst))
	if !canAttack() {
		t.Errorf("the regrouped unit is not offered an attack (FR-KWD-002n: it may act again)")
	}
}

func TestCard_ArmoredCharge_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	gone := s.Put(0, ZoneMainTheater, acMech("Fleeting"))
	other := s.Put(0, ZoneMainTheater, acMech("Other"))
	other.Exhausted, other.Damage = true, 2
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	ChooseAsset(s, gone)
	s.AtPlace(func(e Event) bool { return e.Card == "Armored Charge" }, func() { StormKill(s, gone) })
	s.Do(EnactAction(inst))
	if s.Alive(gone) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if !other.Exhausted || other.Damage != 2 || other.Armor != 0 {
		t.Errorf("the other unit changed: Exhausted %v, damage %d, Armor %d; want Exhausted, 2, 0 (FR-TGT-003)", other.Exhausted, other.Damage, other.Armor)
	}
	placed := -1
	for i, e := range s.G.Log {
		if e.Kind == "place" && e.Card == "Armored Charge" {
			placed = i
		}
	}
	if placed < 0 {
		t.Fatalf("setup: no place event for Armored Charge")
	}
	for _, k := range []string{EventReady, EventHeal, EventArmor} {
		if n := len(EffectEvents(s.G, placed, k)); n != 0 {
			t.Errorf("%d %s events after the placement, want 0 (FR-TGT-003)", n, k)
		}
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Armored Charge still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_ArmoredCharge_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, acMech("A"))
	b := s.Put(0, ZoneMainTheater, acMech("B"))
	a.Damage, b.Damage = 2, 2
	inst := GivePaid(s, 0, s.Card("Armored Charge"), 0, 3)
	s.Script(0, Answer{Timeout: true})
	s.Do(EnactAction(inst))
	d := TargetAsk(t, s)
	first := d.Options[0].Ref
	for _, u := range []*Asset{a, b} {
		if u.ID == first {
			s.WantDamage(u, 0)
			if u.Armor != 2 {
				t.Errorf("the first option has Armor %d, want 2 (SVY-R16: a timeout takes the first option)", u.Armor)
			}
		} else {
			s.WantDamage(u, 2)
			if u.Armor != 0 {
				t.Errorf("the other unit has Armor %d, want 0 (SVY-R16)", u.Armor)
			}
		}
	}
}

func TestCard_ArmoredCharge_PaysThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, acMech("A"))
	inst := s.Give(0, s.Card("Armored Charge"))
	s.SetPool(0, 5, 2)
	if OffersEnact(s.G, inst) {
		t.Errorf("with R5 T2 the Enact is not offered: Requisition does not pay a Tactics cost (FR-MNV-001)")
	}
	s.SetPool(0, 0, 3)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with R0 T3 the Enact is offered (FR-MNV-001)")
	}
	s.Script(0)
	s.Do(EnactAction(inst))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

// --- Visionary's Insight (T-0334) ---
//
// Visionary's Insight: "Regroup up to one chosen exhausted allied asset." Cost 1
// Requisition, 1 Tactics. Loaded from data/cards. Player 0 enacts.

func TestCard_VisionarysInsight_ReadiesTheChosenExhaustedAsset(t *testing.T) {
	// Covers: FR-KWD-002n, FR-MNV-001
	s := NewScene(t)
	chosen := Exhausted(s.Put(0, ZoneMainTheater, Unit("Chosen", 2, 5, ability.Keywords{})))
	other := Exhausted(s.Put(0, ZoneMainTheater, Unit("Other", 2, 5, ability.Keywords{})))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	ChooseAsset(s, chosen)
	from := len(s.G.Log)
	s.Do(EnactAction(inst))
	if chosen.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was Readied, want it still Exhausted (FR-KWD-002n)")
	}
	evs := EffectEvents(s.G, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("ready events %+v, want exactly one, naming the chosen unit (FR-KWD-002n)", evs)
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the R1 T1 is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_OffersOnlyExhaustedAlliedAssets(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-ZON-003
	s := NewScene(t)
	res := Exhausted(s.Put(0, ZoneReserves, Unit("AllyRes", 2, 5, ability.Keywords{})))
	main := Exhausted(s.Put(0, ZoneMainTheater, Unit("AllyMain", 2, 5, ability.Keywords{})))
	wall := Exhausted(s.Put(0, ZoneMainTheater, Structure("AllyWall", 0, 5, ability.Keywords{})))
	scratch := Exhausted(s.PutScratch(0))
	hq := Exhausted(s.G.Players[0].HQ)
	s.Put(0, ZoneMainTheater, Unit("FreshUnit", 2, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Structure("FreshWall", 0, 5, ability.Keywords{}))
	Exhausted(s.Put(1, ZoneMainTheater, Unit("FoeUnit", 2, 5, ability.Keywords{})))
	Exhausted(s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 5, ability.Keywords{})))
	Exhausted(s.G.Players[1].HQ)
	d := EnactAsk(t, s, GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1), Answer{})
	WantOptions(t, d, "exactly player 0's five Exhausted assets (SVY-R57)", res, main, wall, scratch, hq)
	if d.Min != 0 || d.Max != 1 {
		t.Errorf("Min %d, Max %d, want Min 0, Max 1: \"up to one\" (FR-TGT-002, SVY-R11)", d.Min, d.Max)
	}
}

func TestCard_VisionarysInsight_ReadiesAnExhaustedStructureOrHeadquarters(t *testing.T) {
	// Covers: FR-KWD-002n, FR-TGT-001
	s := NewScene(t)
	wall := Exhausted(s.Put(0, ZoneMainTheater, Structure("AllyWall", 0, 5, ability.Keywords{})))
	hq := Exhausted(s.G.Players[0].HQ)
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	ChooseAsset(s, wall)
	s.Do(EnactAction(inst))
	if wall.Exhausted {
		t.Errorf("the chosen structure is Exhausted, want Readied (FR-KWD-002n)")
	}
	if !hq.Exhausted {
		t.Errorf("the unchosen Headquarters was Readied")
	}
	inst2 := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	ChooseAsset(s, hq)
	s.Do(EnactAction(inst2))
	if hq.Exhausted {
		t.Errorf("the chosen Headquarters is Exhausted, want Readied (FR-KWD-002n, FR-TGT-001)")
	}
}

func TestCard_VisionarysInsight_OneOptionIsStillAsked(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R11
	s := NewScene(t)
	only := Exhausted(s.Put(0, ZoneMainTheater, Unit("Only", 2, 5, ability.Keywords{})))
	s.Put(0, ZoneMainTheater, Unit("Fresh", 2, 5, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	d := TargetAsk(t, s)
	WantOptions(t, d, "only the one Exhausted allied unit", only)
	if d.Min != 0 || d.Max != 1 {
		t.Errorf("Min %d, Max %d, want Min 0, Max 1: an up-to decision never takes the single-option fast path (FR-MOD-001 section 1, SVY-R11)", d.Min, d.Max)
	}
	if only.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
}

func TestCard_VisionarysInsight_ChoosingNoneReadiesNothing(t *testing.T) {
	// Covers: FR-TGT-002, SVY-R11
	s := NewScene(t)
	a := Exhausted(s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{})))
	b := Exhausted(s.Put(0, ZoneMainTheater, Unit("B", 2, 5, ability.Keywords{})))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	s.Script(0, Answer{})
	from := len(s.G.Log)
	s.Do(EnactAction(inst))
	if !a.Exhausted || !b.Exhausted {
		t.Errorf("choosing none Readied a unit: A Exhausted %v, B Exhausted %v; want both Exhausted (SVY-R11)", a.Exhausted, b.Exhausted)
	}
	if n := len(EffectEvents(s.G, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (FR-TGT-002: up to one may pick none)", n)
	}
	if n := len(EffectEvents(s.G, from, EventInvalidAnswer)); n != 0 {
		t.Errorf("%d invalid-answer events, want 0: choosing none is a valid answer (SVY-R11)", n)
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the R1 T1 is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_EnactableWithNoExhaustedAllyAndAsksNothing(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Fresh", 2, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Structure("FreshWall", 0, 5, ability.Keywords{}))
	s.G.Players[0].HQ.Exhausted = false
	foe := Exhausted(s.Put(1, ZoneMainTheater, Unit("FoeUnit", 2, 5, ability.Keywords{})))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("an up-to slot never stops the Enact, even with no Exhausted allied asset (SVY-R29)")
	}
	s.Script(0)
	s.Do(EnactAction(inst))
	if n := len(AskedKind(s, 0, DecideTarget)); n != 0 {
		t.Errorf("%d target questions asked, want 0 when no option is legal (SVY-R11)", n)
	}
	if !foe.Exhausted {
		t.Errorf("the opposing unit was Readied, want it still Exhausted (FR-TGT-001)")
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_TimeoutPicksNone(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R11
	s := NewScene(t)
	a := Exhausted(s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{})))
	b := Exhausted(s.Put(0, ZoneMainTheater, Unit("B", 2, 5, ability.Keywords{})))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	s.Script(0, Answer{Timeout: true})
	s.Do(EnactAction(inst))
	TargetAsk(t, s)
	if !a.Exhausted || !b.Exhausted {
		t.Errorf("a timeout Readied a unit: A Exhausted %v, B Exhausted %v; want both Exhausted (FR-MOD-001 section 6: an up-to timeout picks none)", a.Exhausted, b.Exhausted)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	gone := Exhausted(s.Put(0, ZoneMainTheater, Unit("Fleeting", 2, 5, ability.Keywords{})))
	other := Exhausted(s.Put(0, ZoneMainTheater, Unit("Other", 2, 5, ability.Keywords{})))
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	ChooseAsset(s, gone)
	s.AtPlace(func(e Event) bool { return e.Card == "Visionary's Insight" }, func() { StormKill(s, gone) })
	s.Do(EnactAction(inst))
	if s.Alive(gone) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was Readied, want it still Exhausted (FR-TGT-003)")
	}
	placed := -1
	for i, e := range s.G.Log {
		if e.Kind == "place" && e.Card == "Visionary's Insight" {
			placed = i
		}
	}
	if placed < 0 {
		t.Fatalf("setup: no place event for Visionary's Insight")
	}
	if n := len(EffectEvents(s.G, placed, EventReady)); n != 0 {
		t.Errorf("%d ready events after the placement, want 0 (FR-TGT-003)", n)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Visionary's Insight still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_VisionarysInsight_RegroupedUnitMayAttack(t *testing.T) {
	// Covers: FR-KWD-002n
	s := NewScene(t)
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 5, ability.Keywords{})))
	canAttack := func() bool {
		for _, a := range s.G.LegalActions() {
			if a.Kind == ActAttack && a.Asset == u.ID {
				return true
			}
		}
		return false
	}
	if canAttack() {
		t.Fatalf("precondition: an Exhausted unit is offered an attack")
	}
	inst := GivePaid(s, 0, s.Card("Visionary's Insight"), 1, 1)
	ChooseAsset(s, u)
	s.Do(EnactAction(inst))
	if !canAttack() {
		t.Errorf("the regrouped unit is not offered an attack (FR-KWD-002n: it may act again)")
	}
}

func TestCard_VisionarysInsight_PaysOneRequisitionAndOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	Exhausted(s.Put(0, ZoneMainTheater, Unit("A", 2, 5, ability.Keywords{})))
	inst := s.Give(0, s.Card("Visionary's Insight"))
	s.SetPool(0, 0, 5)
	if OffersEnact(s.G, inst) {
		t.Errorf("with R0 T5 the Enact is not offered: Tactics does not pay a Requisition cost (FR-MNV-001)")
	}
	s.SetPool(0, 5, 0)
	if OffersEnact(s.G, inst) {
		t.Errorf("with R5 T0 the Enact is not offered: Requisition does not pay a Tactics cost (FR-MNV-001)")
	}
	s.SetPool(0, 1, 1)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with R1 T1 the Enact is offered (FR-MNV-001)")
	}
	s.Script(0, Answer{})
	s.Do(EnactAction(inst))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

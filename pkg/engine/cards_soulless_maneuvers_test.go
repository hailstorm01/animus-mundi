// Tests for T-0310 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-REP-004, FR-LAY-002,
// FR-KWD-002h, FR-KWD-002k, FR-ZON-005, FR-ENT-103, FR-CBT-003): the Soulless
// Maneuver Bring It Down, loaded from data/cards. Player 0 enacts; player 1 is
// the opponent.
//
// Bring It Down: "Deal 2 damage to chosen non-Scratch asset." Cost 1 Tactics.
package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// bidEnact gives player 0 Bring It Down with exactly R0 T1.
func bidEnact(s *scene) *Instance {
	s.t.Helper()
	inst := s.give(0, s.card("Bring It Down"))
	s.setPool(0, 0, 1)
	return inst
}

// bidAsk enacts Bring It Down, picking the first option, and returns the one
// target question put to seat 0.
func bidAsk(t *testing.T, s *scene, inst *Instance) Decision {
	t.Helper()
	s.script(0, Answer{Picks: []int{0}})
	s.do(enactAction(inst))
	return targetAsk(t, s)
}

func TestCard_BringItDown_DealsTwoToTheChosenAsset(t *testing.T) {
	// Covers: FR-MNV-001, FR-LAY-002
	s := newScene(t)
	hit := s.put(1, ZoneMainTheater, unit("Hit", 1, 5, ability.Keywords{}))
	other := s.put(1, ZoneMainTheater, unit("Other", 1, 5, ability.Keywords{}))
	inst := bidEnact(s)
	chooseAsset(s, hit)
	s.do(enactAction(inst))
	s.wantDamage(hit, 2)
	if got := s.g.CurrentHealth(hit); got != 3 {
		t.Errorf("a health 5 unit with 2 damage has health 3, got %d (FR-LAY-002)", got)
	}
	s.wantDamage(other, 0)
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the 1 Tactics is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Bring It Down ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_BringItDown_OffersEveryNonScratchAsset(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R29
	s := newScene(t)
	aRes := s.put(0, ZoneReserves, unit("AllyRes", 1, 5, ability.Keywords{}))
	aMain := s.put(0, ZoneMainTheater, unit("AllyMain", 1, 5, ability.Keywords{}))
	fRes := s.put(1, ZoneReserves, unit("FoeRes", 1, 5, ability.Keywords{}))
	fMain := s.put(1, ZoneMainTheater, unit("FoeMain", 1, 5, ability.Keywords{}))
	wall := s.put(1, ZoneMainTheater, structure("FWall", 0, 5, ability.Keywords{}))
	s.putScratch(0)
	s.putScratch(1)
	inst := bidEnact(s)
	d := bidAsk(t, s, inst)
	wantOptions(t, d, "the four units, the structure and both Headquarters (Scratch Companies excluded)",
		aRes, aMain, fRes, fMain, wall, s.g.Players[0].HQ, s.g.Players[1].HQ)
}

func TestCard_BringItDown_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, FR-TGT-001
	s := newScene(t)
	foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	morphEnact(s, morphManeuver())
	if a := s.g.Asset(foe.ID); a == nil || !a.FaceDown {
		t.Fatalf("setup: the opposing unit should be face down (FR-ENT-103)")
	}
	up := s.put(1, ZoneMainTheater, unit("FaceUp", 1, 5, ability.Keywords{}))
	inst := bidEnact(s)
	d := bidAsk(t, s, inst)
	wantOptions(t, d, "a face-down unit is a Scratch Company and not offered; the face-up unit and both Headquarters are",
		up, s.g.Players[0].HQ, s.g.Players[1].HQ)
}

func TestCard_BringItDown_EnactableWithOnlyHeadquarters(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := newScene(t)
	s.putScratch(0)
	s.putScratch(1)
	inst := bidEnact(s)
	if !offersEnact(s.g, inst) {
		t.Fatalf("a Headquarters is a legal non-Scratch asset, so the Enact is offered (SVY-R29)")
	}
	own := s.g.Players[0].HQ
	chooseAsset(s, own)
	s.do(enactAction(inst))
	wantOptions(t, targetAsk(t, s), "only the two Headquarters", s.g.Players[0].HQ, s.g.Players[1].HQ)
	s.wantDamage(own, 2)
}

func TestCard_BringItDown_DamagesTheOpposingHeadquarters(t *testing.T) {
	// Covers: FR-CBT-003
	s := newScene(t)
	hq1 := s.g.Players[1].HQ
	before := s.g.CurrentHealth(hq1)
	inst := bidEnact(s)
	chooseAsset(s, hq1)
	s.do(enactAction(inst))
	if got := s.g.CurrentHealth(hq1); got != before-2 {
		t.Errorf("the opposing Headquarters remaining Health drops by 2: got %d, want %d (FR-CBT-003)", got, before-2)
	}
	if s.g.Outcome.Over {
		t.Errorf("the match is not over (FR-CBT-003)")
	}
}

func TestCard_BringItDown_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := newScene(t)
	foe := s.put(1, ZoneMainTheater, unit("Frail", 1, 2, ability.Keywords{}))
	inst := bidEnact(s)
	chooseAsset(s, foe)
	s.do(enactAction(inst))
	if s.alive(foe) {
		t.Errorf("a unit with health 2 takes 2 damage and is destroyed (FR-LAY-002)")
	}
	if !inDiscardPile(s.g.Players[1], foe.Inst) {
		t.Errorf("the destroyed unit's card is in its owner's discard pile (FR-LAY-002)")
	}
}

func TestCard_BringItDown_ResistantAndArmorApply(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := newScene(t)
	res := s.put(1, ZoneMainTheater, unit("Resistant", 1, 5, ability.Keywords{Resistant: 1}))
	inst := bidEnact(s)
	chooseAsset(s, res)
	s.do(enactAction(inst))
	s.wantDamage(res, 1)

	s2 := newScene(t)
	arm := s2.put(1, ZoneMainTheater, unit("Armored", 1, 5, ability.Keywords{Armor: 1}))
	inst2 := bidEnact(s2)
	chooseAsset(s2, arm)
	s2.do(enactAction(inst2))
	if arm.Armor != 0 {
		t.Errorf("the first point of damage removes the 1 Armor: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
	s2.wantDamage(arm, 1)
}

func TestCard_BringItDown_WardedOpposingAssetNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := newScene(t)
	foeWard := s.put(1, ZoneMainTheater, unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	allyWard := s.put(0, ZoneMainTheater, unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	inst := bidEnact(s)
	d := bidAsk(t, s, inst)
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
	s := newScene(t)
	foe := s.put(1, ZoneMainTheater, unit("Fleeting", 1, 5, ability.Keywords{}))
	other := s.put(1, ZoneMainTheater, unit("Other", 1, 5, ability.Keywords{}))
	inst := bidEnact(s)
	chooseAsset(s, foe)
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Bring It Down" && s.alive(foe) {
			stormKill(s, foe)
		}
	}
	s.g.obs = r
	s.do(enactAction(inst))
	if s.alive(foe) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if got := totalDamage(s.g); got != 0 {
		t.Errorf("the target is gone, so nothing is dealt damage: total %d (FR-TGT-003)", got)
	}
	s.wantDamage(other, 0)
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Bring It Down still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_BringItDown_PaysOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := newScene(t)
	inst := s.give(0, s.card("Bring It Down"))
	s.setPool(0, 0, 0)
	if offersEnact(s.g, inst) {
		t.Errorf("with R0 T0 the Enact is not offered (FR-MNV-001)")
	}
	s.setPool(0, 0, 1)
	if !offersEnact(s.g, inst) {
		t.Fatalf("with R0 T1 the Enact is offered (FR-MNV-001)")
	}
	chooseAsset(s, s.g.Players[1].HQ)
	s.do(enactAction(inst))
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

// --- Armored Charge (T-0331) ---
//
// Armored Charge: "Regroup chosen allied Mechanized unit. It heals 5 and gains 2
// armor." Cost 3 Tactics. Loaded from data/cards. Player 0 enacts.

// acMech is a synthetic Mechanized unit: health 8, with the Mechanized subtype.
func acMech(name string) *Card {
	c := unit(name, 2, 8, ability.Keywords{})
	c.Subtypes = []string{"Mechanized"}
	return c
}

// acEnact gives player 0 Armored Charge with exactly R0 T3.
func acEnact(s *scene) *Instance {
	s.t.Helper()
	inst := s.give(0, s.card("Armored Charge"))
	s.setPool(0, 0, 3)
	return inst
}

// acAsk enacts Armored Charge, picking the first option, and returns the one
// target question put to seat 0.
func acAsk(t *testing.T, s *scene, inst *Instance) Decision {
	t.Helper()
	s.script(0, Answer{Picks: []int{0}})
	s.do(enactAction(inst))
	return targetAsk(t, s)
}

func TestCard_ArmoredCharge_RegroupsHealsAndArmorsTheChosenUnit(t *testing.T) {
	// Covers: FR-KWD-002n, FR-KWD-002d, FR-KWD-002k, FR-MNV-001
	s := newScene(t)
	chosen := s.put(0, ZoneMainTheater, acMech("Chosen"))
	other := s.put(0, ZoneMainTheater, acMech("Other"))
	chosen.Exhausted, chosen.Damage = true, 6
	other.Exhausted, other.Damage = true, 3
	inst := acEnact(s)
	chooseAsset(s, chosen)
	from := len(s.g.Log)
	s.do(enactAction(inst))
	if chosen.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
	s.wantDamage(chosen, 1)
	if chosen.Armor != 2 {
		t.Errorf("chosen Armor %d, want 2 (FR-KWD-002k)", chosen.Armor)
	}
	if !other.Exhausted || other.Damage != 3 || other.Armor != 0 {
		t.Errorf("the other unit changed: Exhausted %v, damage %d, Armor %d; want Exhausted, 3, 0", other.Exhausted, other.Damage, other.Armor)
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("ready events %+v, want exactly one, naming the chosen unit (FR-KWD-002n)", evs)
	}
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the 3 Tactics is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Armored Charge ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_ArmoredCharge_ReadiedUnitMayBeChosenAndStillHealsAndArmors(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n
	s := newScene(t)
	ready := s.put(0, ZoneMainTheater, acMech("Fresh"))
	tired := s.put(0, ZoneMainTheater, acMech("Tired"))
	ready.Damage = 3
	tired.Exhausted = true
	inst := acEnact(s)
	chooseAsset(s, ready)
	from := len(s.g.Log)
	s.do(enactAction(inst))
	wantOptions(t, targetAsk(t, s), "a Readied unit is a legal choice (SVY-R57)", ready, tired)
	if ready.Exhausted {
		t.Errorf("the Readied unit is Exhausted, want it to stay Readied (SVY-R57)")
	}
	s.wantDamage(ready, 0)
	if ready.Armor != 2 {
		t.Errorf("Armor %d, want 2 (FR-TGT-001: the rest of the effect still applies)", ready.Armor)
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (nothing changed)", n)
	}
	if !tired.Exhausted {
		t.Errorf("the unchosen Exhausted unit was readied")
	}
}

func TestCard_ArmoredCharge_OffersOnlyAlliedMechanizedUnits(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-005
	s := newScene(t)
	mRes := s.put(0, ZoneReserves, acMech("MechRes"))
	mMain := s.put(0, ZoneMainTheater, acMech("MechMain"))
	s.put(0, ZoneMainTheater, unit("Plain", 2, 8, ability.Keywords{}))
	wall := structure("MechWall", 0, 8, ability.Keywords{})
	wall.Subtypes = []string{"Mechanized"}
	s.put(0, ZoneMainTheater, wall)
	s.put(1, ZoneMainTheater, acMech("FoeMech"))
	s.putScratch(0)
	s.putScratch(1)
	d := acAsk(t, s, acEnact(s))
	wantOptions(t, d, "only the two allied Mechanized units", mRes, mMain)
}

func TestCard_ArmoredCharge_UnitTurnedFaceDownNotOffered(t *testing.T) {
	// Covers: FR-ENT-103, FR-TGT-001
	s := newScene(t)
	victim := s.put(0, ZoneMainTheater, acMech("Victim"))
	up1 := s.put(0, ZoneMainTheater, acMech("Up1"))
	up2 := s.put(0, ZoneReserves, acMech("Up2"))
	morph := maneuver("Mutate Ally", 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
		Steps:   []ability.Step{{Op: ability.OpMorphScratch, Subject: ability.SubjectTarget}},
	})
	chooseAsset(s, victim)
	s.do(enactAction(s.give(0, morph)))
	if a := s.g.Asset(victim.ID); a == nil || !a.FaceDown {
		t.Fatalf("setup: the allied unit should be face down (FR-ENT-103)")
	}
	d := acAsk(t, s, acEnact(s))
	wantOptions(t, d, "a face-down unit is a Scratch Company, not Mechanized; the two face-up units are offered", up1, up2)
}

func TestCard_ArmoredCharge_NeedsAnAlliedMechanizedUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := newScene(t)
	s.put(0, ZoneMainTheater, unit("Plain", 2, 8, ability.Keywords{}))
	s.put(1, ZoneMainTheater, acMech("FoeMech"))
	s.putScratch(0)
	inst := acEnact(s)
	if offersEnact(s.g, inst) {
		t.Fatalf("with no allied Mechanized unit the Enact is not offered (SVY-R29)")
	}
	s.put(0, ZoneReserves, acMech("Mech"))
	if !offersEnact(s.g, inst) {
		t.Errorf("with an allied Mechanized unit the Enact is offered (SVY-R29)")
	}
}

func TestCard_ArmoredCharge_OneLegalUnitIsTakenUnasked(t *testing.T) {
	// Covers: FR-MOD-001
	s := newScene(t)
	u := s.put(0, ZoneMainTheater, acMech("Only"))
	u.Exhausted, u.Damage = true, 2
	inst := acEnact(s)
	s.script(0)
	s.do(enactAction(inst))
	if n := len(targetAsks(s.asked(0))); n != 0 {
		t.Errorf("%d target questions asked, want 0 (FR-MOD-001 section 1: a single legal option is taken)", n)
	}
	if u.Exhausted || u.Damage != 0 || u.Armor != 2 {
		t.Errorf("unit Exhausted %v, damage %d, Armor %d; want Readied, 0, 2", u.Exhausted, u.Damage, u.Armor)
	}
}

func TestCard_ArmoredCharge_AlliedWardedUnitIsOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := newScene(t)
	wc := acMech("Warded")
	wc.Keywords.Ward = true
	warded := s.put(0, ZoneMainTheater, wc)
	plain := s.put(0, ZoneMainTheater, acMech("Plain"))
	d := acAsk(t, s, acEnact(s))
	wantOptions(t, d, "Ward stops only opponents, so an allied Warded unit is offered", warded, plain)
}

func TestCard_ArmoredCharge_HealNeverGoesBelowZero(t *testing.T) {
	// Covers: FR-KWD-002d
	s := newScene(t)
	hurt := s.put(0, ZoneMainTheater, acMech("Hurt"))
	whole := s.put(0, ZoneMainTheater, acMech("Whole"))
	hurt.Damage = 2
	chooseAsset(s, hurt)
	s.do(enactAction(acEnact(s)))
	s.wantDamage(hurt, 0)

	chooseAsset(s, whole)
	s.do(enactAction(acEnact(s)))
	s.wantDamage(whole, 0)
	if whole.Armor != 2 {
		t.Errorf("an undamaged unit still gains Armor 2: got %d (FR-KWD-002d)", whole.Armor)
	}
}

func TestCard_ArmoredCharge_ArmorAddsToPrintedArmorAndLasts(t *testing.T) {
	// Covers: FR-KWD-002k, FR-LAY-002
	s := newScene(t)
	core := s.put(0, ZoneReserves, s.card("Sentinel Warsuit Core"))
	s.put(0, ZoneMainTheater, acMech("Other"))
	chooseAsset(s, core)
	s.do(enactAction(acEnact(s)))
	if core.Armor != 4 {
		t.Fatalf("printed Armor 2 plus 2 is Armor 4, got %d (FR-KWD-002k)", core.Armor)
	}
	s.endTurn()
	if core.Armor != 4 {
		t.Errorf("Armor never expires at end of turn: got %d, want 4 (FR-KWD-002k)", core.Armor)
	}
}

func TestCard_ArmoredCharge_RegroupedUnitMayAttack(t *testing.T) {
	// Covers: FR-KWD-002n
	s := newScene(t)
	u := s.put(0, ZoneMainTheater, acMech("Attacker"))
	u.Exhausted = true
	canAttack := func() bool {
		for _, a := range s.g.LegalActions() {
			if a.Kind == ActAttack && a.Asset == u.ID {
				return true
			}
		}
		return false
	}
	if canAttack() {
		t.Fatalf("precondition: an Exhausted unit is offered an attack")
	}
	inst := acEnact(s)
	s.script(0)
	s.do(enactAction(inst))
	if !canAttack() {
		t.Errorf("the regrouped unit is not offered an attack (FR-KWD-002n: it may act again)")
	}
}

func TestCard_ArmoredCharge_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := newScene(t)
	gone := s.put(0, ZoneMainTheater, acMech("Fleeting"))
	other := s.put(0, ZoneMainTheater, acMech("Other"))
	other.Exhausted, other.Damage = true, 2
	inst := acEnact(s)
	chooseAsset(s, gone)
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Armored Charge" && s.alive(gone) {
			stormKill(s, gone)
		}
	}
	s.g.obs = r
	s.do(enactAction(inst))
	if s.alive(gone) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if !other.Exhausted || other.Damage != 2 || other.Armor != 0 {
		t.Errorf("the other unit changed: Exhausted %v, damage %d, Armor %d; want Exhausted, 2, 0 (FR-TGT-003)", other.Exhausted, other.Damage, other.Armor)
	}
	placed := -1
	for i, e := range s.g.Log {
		if e.Kind == "place" && e.Card == "Armored Charge" {
			placed = i
		}
	}
	if placed < 0 {
		t.Fatalf("setup: no place event for Armored Charge")
	}
	for _, k := range []string{EventReady, EventHeal, EventArmor} {
		if n := len(effectEvents(s.g, placed, k)); n != 0 {
			t.Errorf("%d %s events after the placement, want 0 (FR-TGT-003)", n, k)
		}
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Armored Charge still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_ArmoredCharge_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, acMech("A"))
	b := s.put(0, ZoneMainTheater, acMech("B"))
	a.Damage, b.Damage = 2, 2
	inst := acEnact(s)
	s.script(0, Answer{Timeout: true})
	s.do(enactAction(inst))
	d := targetAsk(t, s)
	first := d.Options[0].Ref
	for _, u := range []*Asset{a, b} {
		if u.ID == first {
			s.wantDamage(u, 0)
			if u.Armor != 2 {
				t.Errorf("the first option has Armor %d, want 2 (SVY-R16: a timeout takes the first option)", u.Armor)
			}
		} else {
			s.wantDamage(u, 2)
			if u.Armor != 0 {
				t.Errorf("the other unit has Armor %d, want 0 (SVY-R16)", u.Armor)
			}
		}
	}
}

func TestCard_ArmoredCharge_PaysThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := newScene(t)
	s.put(0, ZoneMainTheater, acMech("A"))
	inst := s.give(0, s.card("Armored Charge"))
	s.setPool(0, 5, 2)
	if offersEnact(s.g, inst) {
		t.Errorf("with R5 T2 the Enact is not offered: Requisition does not pay a Tactics cost (FR-MNV-001)")
	}
	s.setPool(0, 0, 3)
	if !offersEnact(s.g, inst) {
		t.Fatalf("with R0 T3 the Enact is offered (FR-MNV-001)")
	}
	s.script(0)
	s.do(enactAction(inst))
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

// --- Visionary's Insight (T-0334) ---
//
// Visionary's Insight: "Regroup up to one chosen exhausted allied asset." Cost 1
// Requisition, 1 Tactics. Loaded from data/cards. Player 0 enacts.

// viEnact gives player 0 Visionary's Insight with exactly R1 T1.
func viEnact(s *scene) *Instance {
	s.t.Helper()
	inst := s.give(0, s.card("Visionary's Insight"))
	s.setPool(0, 1, 1)
	return inst
}

// viAsk enacts Visionary's Insight, choosing none, and returns the one target
// question put to seat 0.
func viAsk(t *testing.T, s *scene, inst *Instance) Decision {
	t.Helper()
	s.script(0, Answer{})
	s.do(enactAction(inst))
	return targetAsk(t, s)
}

func TestCard_VisionarysInsight_ReadiesTheChosenExhaustedAsset(t *testing.T) {
	// Covers: FR-KWD-002n, FR-MNV-001
	s := newScene(t)
	chosen := exhausted(s.put(0, ZoneMainTheater, unit("Chosen", 2, 5, ability.Keywords{})))
	other := exhausted(s.put(0, ZoneMainTheater, unit("Other", 2, 5, ability.Keywords{})))
	inst := viEnact(s)
	chooseAsset(s, chosen)
	from := len(s.g.Log)
	s.do(enactAction(inst))
	if chosen.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was Readied, want it still Exhausted (FR-KWD-002n)")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("ready events %+v, want exactly one, naming the chosen unit (FR-KWD-002n)", evs)
	}
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the R1 T1 is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_OffersOnlyExhaustedAlliedAssets(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-ZON-003
	s := newScene(t)
	res := exhausted(s.put(0, ZoneReserves, unit("AllyRes", 2, 5, ability.Keywords{})))
	main := exhausted(s.put(0, ZoneMainTheater, unit("AllyMain", 2, 5, ability.Keywords{})))
	wall := exhausted(s.put(0, ZoneMainTheater, structure("AllyWall", 0, 5, ability.Keywords{})))
	scratch := exhausted(s.putScratch(0))
	hq := exhausted(s.g.Players[0].HQ)
	s.put(0, ZoneMainTheater, unit("FreshUnit", 2, 5, ability.Keywords{}))
	s.put(0, ZoneMainTheater, structure("FreshWall", 0, 5, ability.Keywords{}))
	exhausted(s.put(1, ZoneMainTheater, unit("FoeUnit", 2, 5, ability.Keywords{})))
	exhausted(s.put(1, ZoneMainTheater, structure("FoeWall", 0, 5, ability.Keywords{})))
	exhausted(s.g.Players[1].HQ)
	d := viAsk(t, s, viEnact(s))
	wantOptions(t, d, "exactly player 0's five Exhausted assets (SVY-R57)", res, main, wall, scratch, hq)
	if d.Min != 0 || d.Max != 1 {
		t.Errorf("Min %d, Max %d, want Min 0, Max 1: \"up to one\" (FR-TGT-002, SVY-R11)", d.Min, d.Max)
	}
}

func TestCard_VisionarysInsight_ReadiesAnExhaustedStructureOrHeadquarters(t *testing.T) {
	// Covers: FR-KWD-002n, FR-TGT-001
	s := newScene(t)
	wall := exhausted(s.put(0, ZoneMainTheater, structure("AllyWall", 0, 5, ability.Keywords{})))
	hq := exhausted(s.g.Players[0].HQ)
	inst := viEnact(s)
	chooseAsset(s, wall)
	s.do(enactAction(inst))
	if wall.Exhausted {
		t.Errorf("the chosen structure is Exhausted, want Readied (FR-KWD-002n)")
	}
	if !hq.Exhausted {
		t.Errorf("the unchosen Headquarters was Readied")
	}
	inst2 := viEnact(s)
	chooseAsset(s, hq)
	s.do(enactAction(inst2))
	if hq.Exhausted {
		t.Errorf("the chosen Headquarters is Exhausted, want Readied (FR-KWD-002n, FR-TGT-001)")
	}
}

func TestCard_VisionarysInsight_OneOptionIsStillAsked(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R11
	s := newScene(t)
	only := exhausted(s.put(0, ZoneMainTheater, unit("Only", 2, 5, ability.Keywords{})))
	s.put(0, ZoneMainTheater, unit("Fresh", 2, 5, ability.Keywords{}))
	inst := viEnact(s)
	s.script(0, Answer{Picks: []int{0}})
	s.do(enactAction(inst))
	d := targetAsk(t, s)
	wantOptions(t, d, "only the one Exhausted allied unit", only)
	if d.Min != 0 || d.Max != 1 {
		t.Errorf("Min %d, Max %d, want Min 0, Max 1: an up-to decision never takes the single-option fast path (FR-MOD-001 section 1, SVY-R11)", d.Min, d.Max)
	}
	if only.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
}

func TestCard_VisionarysInsight_ChoosingNoneReadiesNothing(t *testing.T) {
	// Covers: FR-TGT-002, SVY-R11
	s := newScene(t)
	a := exhausted(s.put(0, ZoneMainTheater, unit("A", 2, 5, ability.Keywords{})))
	b := exhausted(s.put(0, ZoneMainTheater, unit("B", 2, 5, ability.Keywords{})))
	inst := viEnact(s)
	s.script(0, Answer{})
	from := len(s.g.Log)
	s.do(enactAction(inst))
	if !a.Exhausted || !b.Exhausted {
		t.Errorf("choosing none Readied a unit: A Exhausted %v, B Exhausted %v; want both Exhausted (SVY-R11)", a.Exhausted, b.Exhausted)
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (FR-TGT-002: up to one may pick none)", n)
	}
	if n := len(effectEvents(s.g, from, EventInvalidAnswer)); n != 0 {
		t.Errorf("%d invalid-answer events, want 0: choosing none is a valid answer (SVY-R11)", n)
	}
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the R1 T1 is paid: pool R%d T%d, want R0 T0 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_EnactableWithNoExhaustedAllyAndAsksNothing(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := newScene(t)
	s.put(0, ZoneMainTheater, unit("Fresh", 2, 5, ability.Keywords{}))
	s.put(0, ZoneMainTheater, structure("FreshWall", 0, 5, ability.Keywords{}))
	s.g.Players[0].HQ.Exhausted = false
	foe := exhausted(s.put(1, ZoneMainTheater, unit("FoeUnit", 2, 5, ability.Keywords{})))
	inst := viEnact(s)
	if !offersEnact(s.g, inst) {
		t.Fatalf("an up-to slot never stops the Enact, even with no Exhausted allied asset (SVY-R29)")
	}
	s.script(0)
	s.do(enactAction(inst))
	if n := len(targetAsks(s.asked(0))); n != 0 {
		t.Errorf("%d target questions asked, want 0 when no option is legal (SVY-R11)", n)
	}
	if !foe.Exhausted {
		t.Errorf("the opposing unit was Readied, want it still Exhausted (FR-TGT-001)")
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_TimeoutPicksNone(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R11
	s := newScene(t)
	a := exhausted(s.put(0, ZoneMainTheater, unit("A", 2, 5, ability.Keywords{})))
	b := exhausted(s.put(0, ZoneMainTheater, unit("B", 2, 5, ability.Keywords{})))
	inst := viEnact(s)
	s.script(0, Answer{Timeout: true})
	s.do(enactAction(inst))
	targetAsk(t, s)
	if !a.Exhausted || !b.Exhausted {
		t.Errorf("a timeout Readied a unit: A Exhausted %v, B Exhausted %v; want both Exhausted (FR-MOD-001 section 6: an up-to timeout picks none)", a.Exhausted, b.Exhausted)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Visionary's Insight ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_VisionarysInsight_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := newScene(t)
	gone := exhausted(s.put(0, ZoneMainTheater, unit("Fleeting", 2, 5, ability.Keywords{})))
	other := exhausted(s.put(0, ZoneMainTheater, unit("Other", 2, 5, ability.Keywords{})))
	inst := viEnact(s)
	chooseAsset(s, gone)
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Visionary's Insight" && s.alive(gone) {
			stormKill(s, gone)
		}
	}
	s.g.obs = r
	s.do(enactAction(inst))
	if s.alive(gone) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was Readied, want it still Exhausted (FR-TGT-003)")
	}
	placed := -1
	for i, e := range s.g.Log {
		if e.Kind == "place" && e.Card == "Visionary's Insight" {
			placed = i
		}
	}
	if placed < 0 {
		t.Fatalf("setup: no place event for Visionary's Insight")
	}
	if n := len(effectEvents(s.g, placed, EventReady)); n != 0 {
		t.Errorf("%d ready events after the placement, want 0 (FR-TGT-003)", n)
	}
	if !inDiscardPile(s.g.Players[0], inst) {
		t.Errorf("Visionary's Insight still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_VisionarysInsight_RegroupedUnitMayAttack(t *testing.T) {
	// Covers: FR-KWD-002n
	s := newScene(t)
	u := exhausted(s.put(0, ZoneMainTheater, unit("Attacker", 2, 5, ability.Keywords{})))
	canAttack := func() bool {
		for _, a := range s.g.LegalActions() {
			if a.Kind == ActAttack && a.Asset == u.ID {
				return true
			}
		}
		return false
	}
	if canAttack() {
		t.Fatalf("precondition: an Exhausted unit is offered an attack")
	}
	inst := viEnact(s)
	chooseAsset(s, u)
	s.do(enactAction(inst))
	if !canAttack() {
		t.Errorf("the regrouped unit is not offered an attack (FR-KWD-002n: it may act again)")
	}
}

func TestCard_VisionarysInsight_PaysOneRequisitionAndOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := newScene(t)
	exhausted(s.put(0, ZoneMainTheater, unit("A", 2, 5, ability.Keywords{})))
	inst := s.give(0, s.card("Visionary's Insight"))
	s.setPool(0, 0, 5)
	if offersEnact(s.g, inst) {
		t.Errorf("with R0 T5 the Enact is not offered: Tactics does not pay a Requisition cost (FR-MNV-001)")
	}
	s.setPool(0, 5, 0)
	if offersEnact(s.g, inst) {
		t.Errorf("with R5 T0 the Enact is not offered: Requisition does not pay a Tactics cost (FR-MNV-001)")
	}
	s.setPool(0, 1, 1)
	if !offersEnact(s.g, inst) {
		t.Fatalf("with R1 T1 the Enact is offered (FR-MNV-001)")
	}
	s.script(0, Answer{})
	s.do(enactAction(inst))
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

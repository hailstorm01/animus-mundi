// Tests for T-0317 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-MOD-001, FR-LAY-001,
// FR-LAY-003, FR-REP-004, FR-KWD-002b, FR-KWD-002h, FR-KWD-002k, FR-LAY-002,
// FR-CBT-002, FR-ZON-005): the Soulless Maneuver Fire for Effect, loaded from
// data/cards. Player 0 enacts with R0 T4 and is the active player; player 1 is
// the opponent.
//
// Fire for Effect: "Opposing assets in the Main Theater gain Resistant -1 until
// end of turn." / "Deal 1 damage to chosen asset in the Main Theater."
package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// ffeResolve enacts Fire for Effect choosing target.
func ffeResolve(s *Scene, target *Asset) *Instance {
	s.T.Helper()
	inst := GivePaid(s, 0, s.Card("Fire for Effect"), 0, 4)
	ChooseAsset(s, target)
	s.Do(EnactAction(inst))
	return inst
}

// ffeBoard is the full mixed board of the targeting and grant cases.
type ffeBoard struct {
	allyRes, foeRes       *Asset // units in the Reserves
	allyUnit, foeUnit     *Asset // units in the Main Theater
	allyWall, foeWall     *Asset // structures in the Main Theater
	allyScratch, foeScrat *Asset // face-down Scratch Companies in the Main Theater
	allyWard, foeWard     *Asset // Warded units in the Main Theater
}

func ffeBoardOf(s *Scene) ffeBoard {
	var b ffeBoard
	b.allyRes = s.Put(0, ZoneReserves, Unit("AllyRes", 1, 9, ability.Keywords{}))
	b.foeRes = s.Put(1, ZoneReserves, Unit("FoeRes", 1, 9, ability.Keywords{}))
	b.allyUnit = s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 9, ability.Keywords{}))
	b.foeUnit = s.Put(1, ZoneMainTheater, Unit("FoeMain", 1, 9, ability.Keywords{}))
	b.allyWall = s.Put(0, ZoneMainTheater, Structure("AllyWall", 0, 9, ability.Keywords{}))
	b.foeWall = s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 9, ability.Keywords{}))
	b.allyScratch = s.PutScratch(0)
	s.MoveTo(b.allyScratch, ZoneMainTheater)
	b.foeScrat = s.PutScratch(1)
	s.MoveTo(b.foeScrat, ZoneMainTheater)
	b.allyWard = s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 9, ability.Keywords{Ward: true}))
	b.foeWard = s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 9, ability.Keywords{Ward: true}))
	return b
}

func TestCard_FireForEffect_ChosenOpposingAssetTakesTwo(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002b, FR-LAY-001
	s := NewScene(t)
	hit := s.Put(1, ZoneMainTheater, Unit("Hit", 1, 9, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 9, ability.Keywords{}))
	ffeResolve(s, hit)
	s.WantDamage(hit, 2)
	if n := DamageEventsOn(s, hit); n != 1 {
		t.Errorf("the chosen unit takes one damage instance: %d events, want 1 (FR-REP-004)", n)
	}
	for _, e := range DamageEvents(s.G.Log) {
		if e.Target == hit.ID && (e.Combat || e.Raw != 1 || e.Resistant != -1) {
			t.Errorf("the instance is non-combat, raw 1, against Resistant -1 (the grant resolves first): %+v (FR-REP-004 Stage 2)", e)
		}
	}
	s.WantDamage(other, 0)
	s.WantResistant(hit, -1, "Fire for Effect grants Resistant -1 to opposing Main Theater assets")
	s.WantResistant(other, -1, "Fire for Effect grants Resistant -1 to opposing Main Theater assets")
}

func TestCard_FireForEffect_ChosenAlliedAssetTakesOne(t *testing.T) {
	// Covers: FR-TGT-001, FR-LAY-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	ffeResolve(s, ally)
	s.WantDamage(ally, 1)
	s.WantResistant(ally, 0, "the grant reaches only opposing assets")
	s.WantResistant(foe, -1, "the opposing unit gains Resistant -1")
	s.WantDamage(foe, 0)
}

func TestCard_FireForEffect_OffersEveryMainTheaterAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h, FR-ZON-005, SVY-R59
	s := NewScene(t)
	b := ffeBoardOf(s)
	ffeResolve(s, b.allyUnit)
	var asks []Decision
	for _, d := range s.Asked(0) {
		if d.Kind == DecideTarget {
			asks = append(asks, d)
		}
	}
	if len(asks) != 1 {
		t.Fatalf("one target slot, so exactly one target question: asked %d (FR-MNV-001)", len(asks))
	}
	WantOptions(t, asks[0], "the Main Theater units, structures, Scratch Companies and the allied Warded unit",
		b.allyUnit, b.foeUnit, b.allyWall, b.foeWall, b.allyScratch, b.foeScrat, b.allyWard)
}

func TestCard_FireForEffect_GrantReachesOnlyOpposingMainTheaterAssets(t *testing.T) {
	// Covers: FR-LAY-001, FR-ZON-005
	s := NewScene(t)
	b := ffeBoardOf(s)
	ffeResolve(s, b.allyUnit)
	for _, a := range []*Asset{b.foeUnit, b.foeWall, b.foeScrat, b.foeWard} {
		s.WantResistant(a, -1, "an opposing Main Theater asset gains Resistant -1 (the grant is not a target, so Ward does not stop it)")
	}
	for _, a := range []*Asset{b.foeRes, s.G.Players[1].HQ, s.G.Players[0].HQ, b.allyRes,
		b.allyUnit, b.allyWall, b.allyScratch, b.allyWard} {
		s.WantResistant(a, 0, "only opposing Main Theater assets gain the grant")
	}
}

func TestCard_FireForEffect_AddsToPrintedResistant(t *testing.T) {
	// Covers: FR-KWD-002b, FR-REP-004
	s := NewScene(t)
	one := s.Put(1, ZoneMainTheater, Unit("One", 1, 9, ability.Keywords{Resistant: 1}))
	ffeResolve(s, one)
	s.WantResistant(one, 0, "printed Resistant 1 plus the grant of -1")
	s.WantDamage(one, 1)

	s2 := NewScene(t)
	two := s2.Put(1, ZoneMainTheater, Unit("Two", 1, 9, ability.Keywords{Resistant: 2}))
	ffeResolve(s2, two)
	s2.WantResistant(two, 1, "printed Resistant 2 plus the grant of -1")
	s2.WantDamage(two, 0)
}

func TestCard_FireForEffect_ArmorAbsorbs(t *testing.T) {
	// Covers: FR-REP-004, FR-KWD-002k
	s := NewScene(t)
	arm := s.Put(1, ZoneMainTheater, Unit("Armored", 1, 9, ability.Keywords{Armor: 1}))
	ffeResolve(s, arm)
	if arm.Armor != 0 {
		t.Errorf("the amplified 2 damage removes the 1 Armor: Armor %d, want 0 (FR-KWD-002k)", arm.Armor)
	}
	s.WantDamage(arm, 1)
}

func TestCard_FireForEffect_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 2, ability.Keywords{}))
	ffeResolve(s, foe)
	if s.Alive(foe) {
		t.Errorf("a unit with health 2 takes 2 damage and is destroyed (FR-LAY-002)")
	}
	if !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("the destroyed unit's card is in its owner's discard pile (FR-LAY-002)")
	}
}

func TestCard_FireForEffect_LaterDamageThisTurnIsAmplified(t *testing.T) {
	// Covers: FR-KWD-002b, FR-REP-004, FR-CBT-002
	s := NewScene(t)
	chosen := s.Put(1, ZoneMainTheater, Unit("Chosen", 1, 20, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 1, 20, ability.Keywords{}))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 3, 20, ability.Keywords{}))
	ping := s.Put(0, ZoneMainTheater, ActivatedUnit("Pinger", nil, ActivatedAbility(nil, ability.Step{
		Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Zone: ability.ZoneMainTheater}})))
	ffeResolve(s, chosen)
	s.Do(s.Attack(att, def))
	var combat *Event
	for _, e := range DamageEvents(s.G.Log) {
		if e.Target == def.ID && e.Combat {
			e := e
			combat = &e
		}
	}
	if combat == nil || combat.Amount != 4 {
		t.Errorf("3 combat damage against Resistant -1 deals 4: got %+v (FR-KWD-002b, FR-CBT-002)", combat)
	}
	before := def.Damage
	s.Do(Activate(ping, 0))
	if got := def.Damage - before; got != 2 {
		t.Errorf("a later non-combat 1 damage this turn deals 2 against Resistant -1: got %d (FR-REP-004 Stage 2)", got)
	}
}

func TestCard_FireForEffect_GrantEndsAtEndOfTurn(t *testing.T) {
	// Covers: FR-LAY-003
	s := NewScene(t)
	plain := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 9, ability.Keywords{}))
	res := s.Put(1, ZoneMainTheater, Unit("Res", 1, 9, ability.Keywords{Resistant: 1}))
	ffeResolve(s, plain)
	s.WantResistant(plain, -1, "setup: the grant is active this turn")
	s.EndTurn()
	s.WantResistant(plain, 0, "the grant ends at end of turn")
	s.WantResistant(res, 1, "the printed Resistant 1 is back at end of turn")
}

func TestCard_FireForEffect_SnapshotLocksTheGrant(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	fresh := s.Put(1, ZoneReserves, Unit("Fresh", 1, 9, ability.Keywords{}))
	left := s.Put(1, ZoneMainTheater, Unit("Leaver", 1, 9, ability.Keywords{}))
	chosen := s.Put(1, ZoneMainTheater, Unit("Chosen", 1, 9, ability.Keywords{}))
	ffeResolve(s, chosen)
	s.MoveTo(fresh, ZoneMainTheater)
	s.MoveTo(left, ZoneReserves)
	s.WantResistant(fresh, 0, "a unit entering the Main Theater after resolution is not granted (snapshot locking)")
	s.WantResistant(left, -1, "a unit that had the grant keeps it after leaving the Main Theater until end of turn")
}

func TestCard_FireForEffect_OneLegalTargetAsksNothing(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Only", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Fire for Effect"), 0, 4)
	s.Script(0)
	s.Do(EnactAction(inst))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("one legal target is taken without asking: asked %d times (Single-Option Fast-Path)", n)
	}
	s.WantDamage(foe, 2)
}

func TestCard_FireForEffect_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Fire for Effect"), 0, 4)
	s.Script(0, Answer{Timeout: true})
	s.Do(EnactAction(inst))
	s.WantDamage(ally, 1)
	s.WantDamage(foe, 0)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("a timed-out target decision takes the first option in fixed order (the allied unit): total damage %d, want 1 (SVY-R16)", got)
	}
}

func TestCard_FireForEffect_NotEnactableWithAnEmptyMainTheater(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.Put(0, ZoneReserves, Unit("AllyRes", 1, 9, ability.Keywords{}))
	s.Put(1, ZoneReserves, Unit("FoeRes", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Fire for Effect"), 0, 4)
	if OffersEnact(s.G, inst) {
		t.Errorf("with no asset in the Main Theater there is no legal target, so the Enact is not offered (SVY-R29)")
	}
	s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 9, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("a single allied Main Theater unit is a legal target, so the Enact is offered (FR-MNV-001)")
	}
}

func TestCard_FireForEffect_TargetGoneStillGrants(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R25
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 9, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 9, ability.Keywords{}))
	inst := GivePaid(s, 0, s.Card("Fire for Effect"), 0, 4)
	ChooseAsset(s, foe)
	s.AtPlace(func(e Event) bool { return e.Card == "Fire for Effect" }, func() { StormKill(s, foe) })
	s.Do(EnactAction(inst))
	if s.Alive(foe) {
		t.Fatalf("setup: the chosen unit should have left before resolution")
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("the target is gone, so nothing is dealt damage: total %d (FR-TGT-003)", got)
	}
	s.WantResistant(other, -1, "the untargeted grant still applies when the target is gone (FR-TGT-003)")
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("Fire for Effect still ends in its owner's discard pile (FR-TGT-003)")
	}
}

func TestCard_FireForEffect_PaysFourTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	inst := s.Give(0, s.Card("Fire for Effect"))
	s.SetPool(0, 0, 3)
	if OffersEnact(s.G, inst) {
		t.Errorf("with R0 T3 the Enact is not offered (FR-MNV-001)")
	}
	s.SetPool(0, 0, 4)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with R0 T4 the Enact is offered (FR-MNV-001)")
	}
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after it resolves: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the Zone criterion of a Filter (T-0052, FR-TGT-001 "in the Main
// Theater", FR-TGT-003 second-stage verification). Cards are synthetic: a unit
// deploys from hand into Reserves and its deploy trigger targets or hits assets
// "in the Main Theater". The tests do not compile until ability.Filter has a
// Zone field (lead decision 1 of T-0052).
//
// Scene.MoveTo(a, z) is a requested helper (see the task's Helpers Needed).

// zoneBoard is a mixed board: some assets in the Main Theater (mt*), some in
// Reserves (rs*), for both players.
type zoneBoard struct {
	mtUnit0, mtStruct0, mtUnit1, mtStruct1 *Asset
	rsUnit0, rsUnit1, rsScratch1           *Asset
}

func newZoneBoard(s *Scene) zoneBoard {
	return zoneBoard{
		mtUnit0:    s.Put(0, ZoneMainTheater, Unit("Ally MT Unit", 1, 5, ability.Keywords{})),
		mtStruct0:  s.Put(0, ZoneMainTheater, Structure("Ally MT Structure", 0, 5, ability.Keywords{})),
		mtUnit1:    s.Put(1, ZoneMainTheater, Unit("Enemy MT Unit", 1, 5, ability.Keywords{})),
		mtStruct1:  s.Put(1, ZoneMainTheater, Structure("Enemy MT Structure", 0, 5, ability.Keywords{})),
		rsUnit0:    s.Put(0, ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{})),
		rsUnit1:    s.Put(1, ZoneReserves, Unit("Enemy Reserves Unit", 1, 5, ability.Keywords{})),
		rsScratch1: s.PutScratch(1),
	}
}

// --- FR-TGT-001: the Zone criterion ---

func TestFR_TGT_001_MainTheaterZoneOffersOnlyMainTheaterAssetsOfEitherSide(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	s.ScriptRefs(0, nil, b.mtUnit1)
	s.DeployTargeter(0, []ability.Target{TgtZone(ability.AllegianceAny, 0, false, ability.ZoneMainTheater)}, DmgTo(2, 0))
	asked := s.Asked(0)
	if len(asked) != 1 || asked[0].Kind != DecideTarget {
		t.Fatalf("one target question is asked of the controller: %+v", asked)
	}
	WantOptions(t, asked[0], "an asset \"in the Main Theater\" excludes Reserves assets and both Headquarters (FR-TGT-001, FR-ZON-001)",
		b.mtUnit0, b.mtStruct0, b.mtUnit1, b.mtStruct1)
	s.WantDamage(b.mtUnit1, 2)
	if got := TotalDamage(s.G); got != 2 {
		t.Errorf("only the chosen asset takes the damage: total %d, want 2", got)
	}
}

func TestFR_TGT_001_ZoneCombinesWithAllegianceAndKindsAsAConjunction(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	extra := s.Put(1, ZoneMainTheater, Unit("Second Enemy MT Unit", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, extra)
	s.DeployTargeter(0, []ability.Target{TgtZone(ability.AllegianceOpposing, ability.KindUnit, true, ability.ZoneMainTheater)}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question is asked: %+v", asked)
	}
	WantOptions(t, asked[0], "opposing non-Scratch unit in the Main Theater is the conjunction of all three criteria (FR-TGT-001)",
		b.mtUnit1, extra)
	s.WantDamage(extra, 1)
}

func TestFR_TGT_001_ReservesZoneOffersOnlyReservesAssets(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	s.ScriptRefs(0, nil, b.rsUnit0)
	s.DeployTargeter(0, []ability.Target{{Filter: ability.Filter{Zone: ability.ZoneReserves, Other: true}}}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question is asked: %+v", asked)
	}
	WantOptions(t, asked[0], "an other asset in Reserves excludes the Main Theater, the Headquarters and the source (FR-TGT-001)",
		b.rsUnit0, b.rsUnit1, b.rsScratch1)
}

// An unset Zone means any battlefield zone: existing definitions are unchanged.
func TestFR_TGT_001_NoZoneCriterionStillMeansAnyBattlefieldZone(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	s.ScriptRefs(0, nil, b.rsUnit1)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question is asked: %+v", asked)
	}
	WantOptions(t, asked[0], "with no zone stated every opposing unit on the battlefield is an option (FR-TGT-001)",
		b.mtUnit1, b.rsUnit1, b.rsScratch1)
}

// --- FR-TGT-001 / FR-TGT-003: no legal target ---

func TestFR_TGT_003_NoAssetInTheMainTheaterAsksNothingAndOtherClausesRun(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneReserves, Unit("Enemy Reserves Unit", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{}))
	cards := s.OnTop(0, Vanilla("A")...)
	s.Script(0)
	c := TrigUnit("Source", TargetTrigger([]ability.Target{TgtZone(ability.AllegianceAny, 0, false, ability.ZoneMainTheater)}, DmgTo(2, 0), DrawN(1)))
	s.DeployFromHand(0, c)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no asset in the Main Theater means no legal target and no question: asked %d times (FR-TGT-003)", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("the targeted clause does nothing: total damage %d (FR-TGT-003)", got)
	}
	if !InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the non-targeted Draw clause of the same effect still resolves (FR-TGT-003)")
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("the deployed unit stays on the battlefield (FR-TGT-003)")
	}
}

// --- FR-TGT-003: second-stage verification ---

// A chosen target "in the Main Theater" that leaves the Main Theater before the
// ability resolves is illegal. Hero's printed attack triggers are [hit, MayDraw];
// hit is placed first so it resolves last, after MayDraw's answer moves the target.
func TestFR_TGT_003_TargetThatLeavesTheMainTheaterBeforeResolutionIsIllegal(t *testing.T) {
	s := NewScene(t)
	hit := AttackTrig(false, []ability.Target{TgtZone(ability.AllegianceOpposing, ability.KindUnit, false, ability.ZoneMainTheater)}, DmgTo(3, 0))
	hero := s.Put(0, ZoneMainTheater, Striker("Hero", 0, 9, ability.Keywords{}, hit, MayDraw()))
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 9, ability.Keywords{}))
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 9, ability.Keywords{}))
	s.MidStack(func() { s.MoveTo(victim, ZoneReserves) }, victim)
	s.Do(s.Attack(hero, dummy))
	if victim.Zone != ZoneReserves {
		t.Fatalf("precondition: the victim moved to Reserves before the hit resolved")
	}
	s.WantDamage(victim, 0)
	s.WantDamage(dummy, 0)
}

// A target that is destroyed before resolution is illegal too, and the damage
// is not redirected to another asset in the Main Theater.
func TestFR_TGT_003_TargetDestroyedBeforeResolutionTakesNoDamageAndNothingIsRedirected(t *testing.T) {
	s := NewScene(t)
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 1, ability.Keywords{}))
	bystander := s.Put(1, ZoneMainTheater, Unit("Bystander", 1, 9, ability.Keywords{}))
	inMT := []ability.Target{TgtZone(ability.AllegianceOpposing, ability.KindUnit, true, ability.ZoneMainTheater)}
	hit := TargetTrigger(inMT, DmgTo(3, 0))
	killer := TargetTrigger(inMT, DmgTo(1, 0))
	// Printed [hit, killer]: killer is placed last, so it resolves first and
	// destroys the victim that hit had chosen.
	s.ScriptRefs(0, []int{0, 1}, victim, victim)
	s.DeployFromHand(0, TrigUnit("Source", hit, killer))
	if s.Alive(victim) {
		t.Fatalf("precondition: the killer trigger destroyed the victim first")
	}
	s.WantDamage(bystander, 0)
	if len(s.G.Stack) != 0 {
		t.Errorf("both triggers resolved: %d items left", len(s.G.Stack))
	}
}

// --- FR-TGT-001: untargeted "all assets in the Main Theater" ---

func TestFR_TGT_001_AllAssetsInTheMainTheaterHitsExactlyThoseAssets(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	src := TrigUnit("Cataclysm", TargetTrigger(nil, AllDamage(1, ability.Filter{Zone: ability.ZoneMainTheater})))
	s.DeployFromHand(0, src)
	for _, a := range []*Asset{b.mtUnit0, b.mtStruct0, b.mtUnit1, b.mtStruct1} {
		s.WantDamage(a, 1)
	}
	for _, a := range []*Asset{b.rsUnit0, b.rsUnit1, b.rsScratch1, AssetOf(s.G, src), s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if a.Damage != 0 {
			t.Errorf("%s is not in the Main Theater and takes no damage (FR-TGT-001, FR-ZON-001): damage %d", a, a.Damage)
		}
	}
}

func TestFR_TGT_001_AllOpposingAssetsInTheMainTheaterCombinesZoneWithAllegiance(t *testing.T) {
	s := NewScene(t)
	b := newZoneBoard(s)
	f := ability.Filter{Allegiance: ability.AllegianceOpposing, Zone: ability.ZoneMainTheater}
	s.DeployFromHand(0, TrigUnit("Cataclysm", TargetTrigger(nil, AllDamage(1, f))))
	s.WantDamage(b.mtUnit1, 1)
	s.WantDamage(b.mtStruct1, 1)
	if got := TotalDamage(s.G); got != 2 {
		t.Errorf("only the opposing Main Theater assets take damage: total %d, want 2 (FR-TGT-001)", got)
	}
}

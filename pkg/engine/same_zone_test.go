package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the "in the same zone" filter criterion (T-0246; SVY-R44, FRD 01
// FR-TGT-001 "In the Same Zone" Is Locked on Placement, FR-TGT-003, FR-ZON-004,
// FR-ACT-001, SVY-R36). A stack item whose effect reads
// ability.Filter{ZoneRef: ability.ZoneRefSame} locks the zone its source was
// in when the item was placed (the source's last-known zone if it had already
// left the battlefield), and reads that zone at both target checks and in
// untargeted steps.
//
// This file does not compile until ability has ZoneRefSame; that is expected
// until T-0246 is implemented.

var (
	sameUnits   = ability.Filter{Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame}
	sameAllies  = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame}
	sameAlliesO = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame, Other: true}
)

// szDeploy deploys c for player p into zone z and returns its asset.
func szDeploy(s *Scene, p PlayerID, z Zone, c *Card) *Asset {
	s.T.Helper()
	inst := &Instance{ID: s.Fx.NewID(), Card: c, Owner: p}
	s.G.DeployCard(inst, p, z)
	return AssetOf(s.G, c)
}

// szTargetDeployer is a unit whose deploy trigger is "chosen unit in the same
// zone gains 1 armor".
func szTargetDeployer() *Card {
	return Striker("Deployer", 1, 5, ability.Keywords{}, ability.Trigger{
		Hook: ability.HookDeploy,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: sameUnits}},
			Steps:   []ability.Step{ArmorStep(1, 0)},
		},
	})
}

func TestFR_TGT_001_SameZoneAllStepReadsSourceZone(t *testing.T) {
	// Covers: SVY-R44, FR-ZON-001, SVY-R3
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S)
	card := Structure("Beacon", 1, 5, ability.Keywords{})
	card.Ability = &ability.Def{Triggers: []ability.Trigger{DeployTrigger(AllStep(ability.OpAddArmor, 1, sameUnits))}}
	szDeploy(f.S, 0, ZoneMainTheater, card)
	f.S.G.FlushTriggers()
	f.S.G.ResolveStack()
	why := "\"each unit in the same zone\" acts on every unit, either player's, in the zone the source was in on placement (the Main Theater) and nothing else (SVY-R44)"
	WantArmor(t, f.Main0, 1, why)
	WantArmor(t, f.Main1, 1, why)
	WantArmor(t, f.Res0, 0, why)
	WantArmor(t, f.Res1, 0, why)
}

func TestFR_TGT_001_SameZoneLocksOwnReserves(t *testing.T) {
	// Covers: SVY-R44, FR-ZON-001
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S)
	card := Striker("Deployer", 1, 5, ability.Keywords{}, DeployTrigger(AllStep(ability.OpAddArmor, 1, sameUnits)))
	card.DeployZones = []Zone{ZoneReserves, ZoneMainTheater}
	szDeploy(f.S, 0, ZoneReserves, card)
	items := flushedItems(f.S)
	if len(items) != 1 {
		t.Fatalf("expected the deploy trigger placed once, got %d items", len(items))
	}
	WantLocked(t, items[0], ZoneReserves, 0, "a source in player 0's Reserves locks that player's own Reserves (SVY-R44, FR-ZON-001)")
	f.S.G.ResolveStack()
	why := "\"in the same zone\" from player 0's Reserves reaches player 0's Reserves units only (FR-ZON-001, SVY-R44)"
	WantArmor(t, f.Res0, 1, why)
	WantArmor(t, f.Res1, 0, why)
	WantArmor(t, f.Main0, 0, why)
	WantArmor(t, f.Main1, 0, why)
}

func TestFR_TGT_001_SameZoneLockedOnPlacement(t *testing.T) {
	// Covers: SVY-R44
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S)
	card := Striker("Mover", 1, 5, ability.Keywords{}, DeployTrigger(
		ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectSelf, To: ability.ZoneReserves},
		AllStep(ability.OpAddArmor, 1, sameUnits)))
	src := szDeploy(f.S, 0, ZoneMainTheater, card)
	f.S.G.FlushTriggers()
	f.S.G.ResolveStack()
	if src == nil || src.Zone != ZoneReserves {
		t.Fatalf("precondition: the source moved itself to Reserves before the armor step")
	}
	why := "the zone is the one the source was in when the item was placed (the Main Theater), not where it is when the step resolves (SVY-R44)"
	WantArmor(t, f.Main0, 1, why)
	WantArmor(t, f.Main1, 1, why)
	WantArmor(t, f.Res0, 0, why)
	WantArmor(t, f.Res1, 0, why)
}

func TestFR_ZON_004_SameZoneLastKnownZone(t *testing.T) {
	// Covers: SVY-R44, FR-TGT-001
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	victim := f.S.Put(0, ZoneReserves, Striker("Martyr", 1, 5, ability.Keywords{}, KilledTrigger(AllStep(ability.OpAddArmor, 1, sameAllies))))
	killer := Striker("Killer", 1, 5, ability.Keywords{}, ability.Trigger{
		Hook: ability.HookDeploy,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneReserves, Other: true}}},
			Steps:   []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}},
		},
	})
	ScriptTargetIDs(f.S, victim.ID)
	szDeploy(f.S, 0, ZoneMainTheater, killer)
	for i := 0; i < 3; i++ {
		f.S.G.FlushTriggers()
		f.S.G.ResolveStack()
	}
	if f.S.Alive(victim) {
		t.Fatalf("precondition: the Martyr in Reserves was killed")
	}
	why := "a death trigger is placed after its source left the battlefield and locks the source's last-known zone, player 0's Reserves (SVY-R44, FR-ZON-004)"
	WantArmor(t, f.Res0, 1, why)
	WantArmor(t, f.Main0, 0, why)
	WantArmor(t, f.Res1, 0, why)
	WantArmor(t, f.Main1, 0, why)
}

func TestFR_TGT_001_SameZoneTargetOffersSourceZoneOnly(t *testing.T) {
	// Covers: SVY-R44, FR-ZON-001
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S, f.Main0.ID)
	src := szDeploy(f.S, 0, ZoneMainTheater, szTargetDeployer())
	f.S.G.FlushTriggers()
	WantOfferedAssets(t, f.S, DecideTarget, "a targeted \"chosen unit in the same zone\" offers only the units in the source's zone, both players', and none in Reserves (SVY-R44, FR-TGT-001)",
		src, f.Main0, f.Main1)
}

func TestFR_TGT_003_SameZoneTargetOutlivesSource(t *testing.T) {
	// Covers: SVY-R44, FR-ZON-004
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S, f.Main1.ID)
	src := szDeploy(f.S, 0, ZoneMainTheater, szTargetDeployer())
	f.S.G.FlushTriggers()
	f.S.G.LeaveBattlefield(src, f.S.G.EffectiveState(src))
	f.S.G.ResolveStack()
	WantArmor(t, f.Main1, 1, "the second check reads the zone locked on placement, so a target in it stays legal after the source left (FR-TGT-003, SVY-R44)")
}

func TestFR_TGT_003_SameZoneTargetLeftZoneIsIllegal(t *testing.T) {
	// Covers: SVY-R44
	f := NewZoneBoard(t, Unit("Idle", 1, 5, ability.Keywords{}), ZoneReserves)
	ScriptTargetIDs(f.S, f.Main1.ID)
	szDeploy(f.S, 0, ZoneMainTheater, szTargetDeployer())
	f.S.G.FlushTriggers()
	f.S.MoveTo(f.Main1, ZoneReserves)
	f.S.G.ResolveStack()
	WantArmor(t, f.Main1, 0, "a target that left the locked zone is illegal at the second check and takes no effect (FR-TGT-003, SVY-R44)")
}

func TestFR_ACT_001_SameZoneActivatedAbility(t *testing.T) {
	// Covers: SVY-R44, SVY-R36, FR-TGT-001
	armorAlly := func(f ability.Filter) *Card {
		c := Unit("Tender", 1, 5, ability.Keywords{})
		c.Ability = &ability.Def{Activated: []ability.Activated{{
			Costs: []ability.Cost{ExhaustSelfCost},
			Effect: ability.Effect{
				Targets: []ability.Target{{Filter: f}},
				Steps:   []ability.Step{ArmorStep(1, 0)},
			},
		}}}
		return c
	}
	t.Run("offers the source's zone only", func(t *testing.T) {
		f := NewZoneBoard(t, armorAlly(sameAllies), ZoneReserves)
		ScriptTargetIDs(f.S, f.Res0.ID)
		if !OffersActivate(f.S.G, f.W, 0) {
			t.Fatalf("the ability has a legal target in its zone and is offered (FR-ACT-001, SVY-R36)")
		}
		f.S.Do(Activate(f.W, 0))
		WantOfferedAssets(t, f.S, DecideTarget, "activating from Reserves offers player 0's Reserves allies, the source included, and no Main Theater ally (SVY-R44, FR-ZON-001)",
			f.W, f.Res0)
	})
	t.Run("the source itself qualifies", func(t *testing.T) {
		s := NewScene(t)
		src := s.Put(0, ZoneMainTheater, armorAlly(sameAllies))
		res := s.Put(0, ZoneReserves, Unit("Res0", 1, 5, ability.Keywords{}))
		s.Put(1, ZoneMainTheater, Unit("Main1", 1, 5, ability.Keywords{}))
		ScriptTargetIDs(s, src.ID)
		if !OffersActivate(s.G, src, 0) {
			t.Fatalf("without \"other\" the source is its own legal target in its zone, so the ability is offered (SVY-R36)")
		}
		s.Do(Activate(src, 0))
		s.G.ResolveStack()
		WantArmor(t, src, 1, "the source in its own zone is a legal \"allied unit in the same zone\" (SVY-R44)")
		WantArmor(t, res, 0, "the Reserves ally is not in the source's zone (SVY-R44)")
	})
	t.Run("other with no ally in the zone", func(t *testing.T) {
		s := NewScene(t)
		src := s.Put(0, ZoneMainTheater, armorAlly(sameAlliesO))
		s.Put(0, ZoneReserves, Unit("Res0", 1, 5, ability.Keywords{}))
		s.Put(1, ZoneMainTheater, Unit("Main1", 1, 5, ability.Keywords{}))
		if OffersActivate(s.G, src, 0) {
			t.Errorf("no other allied unit shares the source's zone, so a required target has no legal entity and the ability can't be activated (SVY-R36, SVY-R44)")
		}
	})
}

func TestFR_TGT_001_SameZoneWithoutSourceMatchesNothing(t *testing.T) {
	// Covers: SVY-R44
	s := NewScene(t)
	main0 := s.Put(0, ZoneMainTheater, Unit("Main0", 1, 5, ability.Keywords{}))
	res0 := s.Put(0, ZoneReserves, Unit("Res0", 1, 5, ability.Keywords{}))
	main1 := s.Put(1, ZoneMainTheater, Unit("Main1", 1, 5, ability.Keywords{}))
	pile := Unit("Remnant", 1, 1, ability.Keywords{})
	pile.Ability = &ability.Def{Triggers: []ability.Trigger{PileTrigger(false, DrawN(1), AllStep(ability.OpAddArmor, 1, sameUnits))}}
	s.EnactWith([]*Card{pile}, DiscardN(1))
	s.G.ResolveStack()
	if got := len(s.G.Players[0].Hand); got != 1 {
		t.Fatalf("precondition: the pile trigger resolved and its first step drew 1 card, so player 0's hand is 1, got %d", got)
	}
	why := "a trigger from a card in a discard pile has no battlefield source, locks nothing, and \"in the same zone\" matches nothing (SVY-R44)"
	WantArmor(t, main0, 0, why)
	WantArmor(t, res0, 0, why)
	WantArmor(t, main1, 0, why)
}

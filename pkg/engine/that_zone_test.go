package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the "in that zone" filter criterion (T-0206; SVY-R45, FRD 01
// FR-TGT-001 "That Zone" After a Move, FR-TGT-003). A move trigger whose
// effect uses ability.Filter{ZoneRef: ability.ZoneRefThat} reads the zone its
// stack item locked (the move's destination), at both target checks and in
// untargeted steps.
//
// This file does not compile until ability has ZoneRef, ZoneRefThat and
// Filter.ZoneRef; that is expected until T-0206 is implemented.

var thatZone = ability.Filter{ZoneRef: ability.ZoneRefThat}

// tzTargetWatcher prints "whenever this moves, target an asset in that zone;
// it gains 1 armor".
func tzTargetWatcher() *Card {
	return Striker("Watcher", 1, 5, ability.Keywords{}, ability.Trigger{
		Hook:   ability.HookMoves,
		ToZone: ability.ZoneAny,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: thatZone}},
			Steps:   []ability.Step{ArmorStep(1, 0)},
		},
	})
}

func tzAllWatcher() *Card {
	return Striker("Watcher", 1, 5, ability.Keywords{}, MoveTrigger(ability.ZoneAny, AllStep(ability.OpAddArmor, 1, thatZone)))
}

func tzPickWatcher() *Card {
	return Striker("Watcher", 1, 5, ability.Keywords{}, MoveTrigger(ability.ZoneAny,
		ability.Step{Op: ability.OpKill, Subject: ability.SubjectPick, Filter: thatZone, UpTo: 1}))
}

func TestFR_TGT_001_ThatZoneOffersLockedZoneOnly(t *testing.T) {
	// Covers: SVY-R45, FR-ZON-001
	t.Run("Main Theater lock", func(t *testing.T) {
		f := NewZoneBoard(t, tzTargetWatcher(), ZoneReserves)
		ScriptTargetIDs(f.S, f.Main0.ID)
		f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
		f.S.G.FlushTriggers()
		WantOfferedAssets(t, f.S, DecideTarget, "a move to the Main Theater locks it; \"in that zone\" offers the Main Theater units, both players', and no Reserves unit (SVY-R45, FR-ZON-001)",
			f.W, f.Main0, f.Main1)
	})
	t.Run("Reserves lock", func(t *testing.T) {
		f := NewZoneBoard(t, tzTargetWatcher(), ZoneMainTheater)
		ScriptTargetIDs(f.S, f.Res0.ID)
		f.S.G.MoveOnBattlefield(f.W, ZoneReserves)
		f.S.G.FlushTriggers()
		WantOfferedAssets(t, f.S, DecideTarget, "a move to Reserves locks that player's own Reserves; \"in that zone\" offers it, not the other player's Reserves nor the Main Theater (SVY-R45, FR-ZON-001)",
			f.W, f.Res0)
	})
}

func TestFR_TGT_003_ThatZoneTargetLeftZoneIsIllegal(t *testing.T) {
	// Covers: SVY-R45
	f := NewZoneBoard(t, tzTargetWatcher(), ZoneReserves)
	ScriptTargetIDs(f.S, f.Main1.ID)
	f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
	f.S.G.FlushTriggers()
	f.S.MoveTo(f.Main1, ZoneReserves)
	f.S.G.ResolveStack()
	WantArmor(t, f.Main1, 0, "a target that left the locked zone is illegal at the second check and takes no effect (FR-TGT-003, SVY-R45)")
}

func TestFR_TGT_003_ThatZoneTargetOutlivesSource(t *testing.T) {
	// Covers: SVY-R45, FR-ZON-004
	t.Run("source moves back to Reserves", func(t *testing.T) {
		f := NewZoneBoard(t, tzTargetWatcher(), ZoneReserves)
		ScriptTargetIDs(f.S, f.Main1.ID)
		f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
		f.S.G.FlushTriggers()
		f.S.MoveTo(f.W, ZoneReserves)
		f.S.G.ResolveStack()
		WantArmor(t, f.Main1, 1, "the second check reads the locked zone, not the source's current zone (FR-TGT-003, SVY-R45)")
	})
	t.Run("source leaves the battlefield", func(t *testing.T) {
		f := NewZoneBoard(t, tzTargetWatcher(), ZoneReserves)
		ScriptTargetIDs(f.S, f.Main1.ID)
		f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
		f.S.G.FlushTriggers()
		f.S.G.LeaveBattlefield(f.W, f.S.G.EffectiveState(f.W))
		f.S.G.ResolveStack()
		WantArmor(t, f.Main1, 1, "the locked zone outlives the departed source (FR-ZON-004, SVY-R45)")
	})
}

func TestFR_TGT_001_ThatZoneAllStepActsOnLockedZone(t *testing.T) {
	// Covers: SVY-R45, FR-ZON-001, SVY-R3
	t.Run("Main Theater lock", func(t *testing.T) {
		f := NewZoneBoard(t, tzAllWatcher(), ZoneReserves)
		ScriptTargetIDs(f.S)
		f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
		f.S.G.FlushTriggers()
		f.S.G.ResolveStack()
		why := "an untargeted step with \"in that zone\" acts on every asset in the locked Main Theater and nothing else (SVY-R45)"
		WantArmor(t, f.W, 1, why)
		WantArmor(t, f.Main0, 1, why)
		WantArmor(t, f.Main1, 1, why)
		WantArmor(t, f.Res0, 0, why)
		WantArmor(t, f.Res1, 0, why)
	})
	t.Run("Reserves lock", func(t *testing.T) {
		f := NewZoneBoard(t, tzAllWatcher(), ZoneMainTheater)
		ScriptTargetIDs(f.S)
		f.S.G.MoveOnBattlefield(f.W, ZoneReserves)
		f.S.G.FlushTriggers()
		f.S.G.ResolveStack()
		why := "an untargeted step with \"in that zone\" acts on the locked player's own Reserves only (SVY-R45, FR-ZON-001)"
		WantArmor(t, f.W, 1, why)
		WantArmor(t, f.Res0, 1, why)
		WantArmor(t, f.Res1, 0, why)
		WantArmor(t, f.Main0, 0, why)
		WantArmor(t, f.Main1, 0, why)
	})
}

func TestFR_TGT_001_ThatZonePickOffersLockedZone(t *testing.T) {
	// Covers: SVY-R45, SVY-R14
	f := NewZoneBoard(t, tzPickWatcher(), ZoneReserves)
	ScriptTargetIDs(f.S)
	f.S.G.MoveOnBattlefield(f.W, ZoneMainTheater)
	f.S.G.FlushTriggers()
	f.S.MoveTo(f.Res1, ZoneMainTheater) // enters the locked zone after the flush
	f.S.MoveTo(f.Main0, ZoneReserves)   // leaves the locked zone after the flush
	f.S.G.ResolveStack()
	WantOfferedAssets(t, f.S, DecidePick, "an untargeted pick reads the locked zone when it resolves: it offers the assets then in the Main Theater and not those in Reserves (SVY-R45, SVY-R14)",
		f.W, f.Main1, f.Res1)
}

func TestFR_TGT_001_ThatZoneWithoutLockMatchesNothing(t *testing.T) {
	// Covers: SVY-R45
	s := NewScene(t)
	main0 := s.Put(0, ZoneMainTheater, Unit("Main0", 1, 5, ability.Keywords{}))
	res0 := s.Put(0, ZoneReserves, Unit("Res0", 1, 5, ability.Keywords{}))
	main1 := s.Put(1, ZoneMainTheater, Unit("Main1", 1, 5, ability.Keywords{}))
	ScriptTargetIDs(s, main0.ID, res0.ID, main1.ID)
	c := Striker("Deployer", 1, 5, ability.Keywords{}, ability.Trigger{
		Hook: ability.HookDeploy,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: thatZone}},
			Steps:   []ability.Step{ArmorStep(1, 0), AllStep(ability.OpAddArmor, 1, thatZone)},
		},
	})
	inst := &Instance{ID: s.Fx.NewID(), Card: c, Owner: 0}
	s.G.DeployCard(inst, 0, ZoneMainTheater)
	s.G.FlushTriggers()
	s.G.ResolveStack()
	if ids, ok := OfferedIDs(s, DecideTarget); ok && len(ids) > 0 {
		t.Errorf("a filter with \"in that zone\" and no locked zone matches nothing, but the target question offered %v (#141 (1))", ids)
	}
	why := "an item with no locked zone: \"in that zone\" matches nothing (#141 (1))"
	WantArmor(t, main0, 0, why)
	WantArmor(t, res0, 0, why)
	WantArmor(t, main1, 0, why)
	if a := AssetOf(s.G, c); a != nil {
		WantArmor(t, a, 0, why)
	}
}

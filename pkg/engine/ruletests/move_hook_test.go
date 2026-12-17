package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the moves-zone hook (T-0203): a printed trigger that fires when its
// own unit moves to a new battlefield zone, by March or by a step that moves
// it (OpMoveZone). FR-ZON-002 and SVY-R1 (FRD 01, "What Counts as Moving"):
// entering the battlefield, by any deploy, is not moving. FR-TRG-002 makes it a
// self hook. A trigger fired while an item resolves is placed after that item's
// sweep (FR-TRG-003), and a unit moved by a resolving move trigger fires its
// own (FR-TRG-004).
//
// Cards are synthetic: a move trigger that Scratches 1, observed with
// WantScratches and by the order of events in the game log.
//
// This file does not compile until ability has a HookMoves constant; that is
// expected until T-0203 is implemented.

// selfDamage is "this deals 1 damage to itself", a step observed through the
// "damage" log event, so the order of a trigger's resolution can be told apart
// from a Scratch.
func selfDamage() ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Subject: ability.SubjectSelf, Amount: ability.Value{N: 1}}
}

// moveTargetFree has player 0 enact a free Maneuver that moves the allied unit
// w to zone z, then runs the extra steps.
func moveTargetFree(s *Scene, w *Asset, z ability.Zone, extra ...ability.Step) {
	s.T.Helper()
	s.ChoosesAssets(0, w.ID)
	steps := append([]ability.Step{MoveStep(ability.SubjectTarget, 0, ability.Filter{}, z)}, extra...)
	s.EnactFree(ability.Effect{
		Targets: []ability.Target{{Filter: AlliedUnitFilter}},
		Steps:   steps,
	})
}

func TestFR_ZON_002_MarchFiresMoveTrigger(t *testing.T) {
	// Covers: FR-CAP-001
	s := NewScene(t)
	w := s.Put(0, ZoneReserves, MoveWatcher("Watcher"))
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: w.ID})
	if got := s.G.Asset(w.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the March moves the watcher to the Main Theater, got %v", got)
	}
	s.WantScratches(0, 1, "a March moves the unit to a new zone, which fires its move trigger once (FR-ZON-002)")
	mv, sc := LogIndex(s.G, "march"), LogIndex(s.G, "scratch")
	if mv < 0 || sc < 0 {
		t.Fatalf("expected a march event and a scratch event in the log, got march at %d, scratch at %d", mv, sc)
	}
	if sc < mv {
		t.Errorf("the unit moves when the March resolves, so its move trigger resolves after the March (FR-ZON-002, FR-CAP-001): scratch event %d came before march event %d", sc, mv)
	}
	s.WantSettled("a March with a move trigger")

	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: w.ID})
	if got := s.G.Asset(w.ID); got == nil || got.Zone != ZoneReserves {
		t.Fatalf("precondition: the second March moves the watcher back to Reserves, got %v", got)
	}
	s.WantScratches(0, 2, "marching back to Reserves is a move to a new zone and fires the trigger again (FR-ZON-002)")
	s.WantSettled("a March back with a move trigger")
}

func TestFR_ZON_002_MoveStepFiresMoveTrigger(t *testing.T) {
	s := NewScene(t)
	w := s.Put(0, ZoneReserves, Striker("Watcher", 1, 5, ability.Keywords{}, MoveTrigger(ability.ZoneAny, selfDamage())))
	moveTargetFree(s, w, ability.ZoneMainTheater, ScratchN(1))
	if got := s.G.Asset(w.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the move step moves the watcher to the Main Theater, got %v", got)
	}
	s.WantDamage(w, 1)
	sc, dm := LogIndex(s.G, "scratch"), LogIndex(s.G, "damage")
	if sc < 0 || dm < 0 {
		t.Fatalf("expected a scratch event (the Maneuver's last step) and a damage event (the trigger) in the log, got scratch at %d, damage at %d", sc, dm)
	}
	if dm < sc {
		t.Errorf("a move trigger fired during resolution is placed after the item's sweep, so it resolves after the Maneuver's later steps (FR-ZON-002, FR-TRG-003): damage event %d came before scratch event %d", dm, sc)
	}
	s.WantSettled("a move step with a move trigger")
}

func TestFR_ZON_002_DeployIsNotMoving(t *testing.T) {
	// Covers: SVY-R1
	s := NewScene(t)
	s.DeployFromHand(0, MoveWatcher("Reserve Recruit"))
	s.WantScratches(0, 0, "deploying to Reserves is entering the battlefield, not moving, so no move trigger fires (SVY-R1, FR-ZON-002)")

	inst := s.Give(0, MoveWatcher("Front Recruit"))
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	s.WantScratches(0, 0, "deploying to the Main Theater is entering the battlefield, not moving, so no move trigger fires (SVY-R1, FR-ZON-002)")
	s.WantSettled("two deploys of units with move triggers")
}

func TestFR_ZON_002_MovesToZoneGate(t *testing.T) {
	// Covers: SVY-R1
	s := NewScene(t)
	w := s.Put(0, ZoneReserves, Striker("Watcher", 1, 5, ability.Keywords{}, MoveTrigger(ability.ZoneMainTheater, ScratchN(1))))
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: w.ID})
	s.WantScratches(0, 1, "a trigger that watches for moving to the Main Theater fires when its unit marches into it (FR-ZON-002)")

	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: w.ID})
	if got := s.G.Asset(w.ID); got == nil || got.Zone != ZoneReserves {
		t.Fatalf("precondition: the second March moves the watcher back to Reserves, got %v", got)
	}
	s.WantScratches(0, 1, "marching to Reserves is not moving to the Main Theater, so the gated trigger does not fire (FR-ZON-002)")
	s.WantSettled("a gated move trigger over two Marches")
}

func TestFR_ZON_002_NoMoveNoTrigger(t *testing.T) {
	s := NewScene(t)
	front := s.Put(0, ZoneMainTheater, MoveWatcher("Front Watcher"))
	moveTargetFree(s, front, ability.ZoneMainTheater)
	s.WantScratches(0, 0, "a move step to the zone the unit is already in moves nothing, so it fires no move trigger (FR-ZON-002)")

	back := s.Put(0, ZoneReserves, MoveWatcher("Back Watcher"))
	moveTargetFree(s, back, ability.ZoneReserves)
	s.WantScratches(0, 0, "a move step to Reserves for a unit already in Reserves fires no move trigger (FR-ZON-002)")
	s.WantSettled("two move steps that move nothing")
}

func TestFR_ZON_002_OnlyTheMovedUnitFires(t *testing.T) {
	// Covers: FR-TRG-002
	s := NewScene(t)
	mover := s.Put(0, ZoneReserves, MoveWatcher("Mover"))
	s.Put(0, ZoneReserves, MoveWatcher("Bystander"))
	s.Put(1, ZoneReserves, MoveWatcher("Opposing Bystander"))
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: mover.ID})
	s.WantScratches(0, 1, "the move hook is a self hook: only the unit that moved fires its trigger, not another watcher in the same zone (FR-TRG-002)")
	s.WantScratches(1, 0, "an opposing watcher does not fire when another player's unit moves (FR-TRG-002)")
}

func TestFR_TRG_004_MoveTriggerCascades(t *testing.T) {
	// Covers: FR-ZON-002, FR-TRG-003
	s := NewScene(t)
	b := s.Put(0, ZoneReserves, MoveWatcher("Second"))
	reserveUnits := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneReserves}
	a := s.Put(0, ZoneReserves, Striker("First", 1, 5, ability.Keywords{}, ability.Trigger{
		Hook:   ability.HookMoves,
		ToZone: ability.ZoneMainTheater,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: reserveUnits}},
			Steps:   []ability.Step{MoveStep(ability.SubjectTarget, 0, ability.Filter{}, ability.ZoneMainTheater), selfDamage()},
		},
	}))
	s.ChoosesAssets(0, b.ID)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	if got := s.G.Asset(b.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the first unit's move trigger moves the second to the Main Theater, got %v", got)
	}
	s.WantScratches(0, 1, "the unit moved by a resolving move trigger fires its own move trigger (FR-TRG-004)")
	dm, sc := LogIndex(s.G, "damage"), LogIndex(s.G, "scratch")
	if dm < 0 || sc < 0 {
		t.Fatalf("expected a damage event (first trigger's last step) and a scratch event (second trigger) in the log, got damage at %d, scratch at %d", dm, sc)
	}
	if sc < dm {
		t.Errorf("the second unit's trigger is placed after the first trigger's sweep, so it resolves after the first trigger finishes (FR-TRG-003, FR-TRG-004): scratch event %d came before damage event %d", sc, dm)
	}
	s.WantSettled("a cascade of two move triggers")
}

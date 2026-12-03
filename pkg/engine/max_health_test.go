package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for Maximum Health modifiers in Layer 5 (FR-LAY-001, FR-LAY-002) and
// the state-based death sweep after Sub-Phase 4c (FR-TRN-001, board directive
// #15 (3)). No step makes a max-health modifier yet, so the tests give it
// directly on the asset.

func addMaxHealth(a *Asset, n int) {
	a.Modifiers = append(a.Modifiers, Modifier{Layer: 5, MaxHealth: n})
}

// sweepNow makes a stack item resolve, and so a death sweep run, by deploying
// a free unit from player 0's hand.
func sweepNow(s *Scene) {
	s.T.Helper()
	c := Unit("Sweep Trigger", 1, 1, ability.Keywords{})
	c.ReqYield, c.TacYield = 0, 0
	c.DeployZones = []Zone{ZoneReserves}
	inst := s.Give(0, c)
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
}

// firstEventAfter returns the index in log of the first event of kind at or
// after from, or -1.
func firstEventAfter(log []Event, from int, kind string) int {
	for i := from; i < len(log); i++ {
		if log[i].Kind == kind {
			return i
		}
	}
	return -1
}

func destroyIndexFor(log []Event, from int, a *Asset) int {
	for i := from; i < len(log); i++ {
		e := log[i]
		if e.Kind == EventDestroy && (e.Source == a.ID || e.Target == a.ID || e.Card == a.Inst.Card.Name) {
			return i
		}
	}
	return -1
}

func TestFR_LAY_002_MaxHealthModifierChangesEffectiveMaxHealth(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Subject", 4, 5, ability.Keywords{}))
	addMaxHealth(a, -3)
	if got := s.G.MaxHealth(a); got != 2 {
		t.Errorf("a -3 Maximum Health modifier on printed Health 5 gives Maximum Health 2 (FR-LAY-002), got %d", got)
	}
	if got := s.G.CurrentHealth(a); got != 2 {
		t.Errorf("Current Health is Maximum Health minus damage: 2 (FR-LAY-002), got %d", got)
	}
	s.WantDamage(a, 0)
	a.Damage = 1
	if got := s.G.CurrentHealth(a); got != 1 {
		t.Errorf("with 1 damage Current Health is 1 (FR-LAY-002), got %d", got)
	}
	a.Damage = 0
	addMaxHealth(a, 1)
	if got := s.G.MaxHealth(a); got != 3 {
		t.Errorf("Maximum Health modifiers add: 5 - 3 + 1 = 3 (FR-LAY-002), got %d", got)
	}
	if got := s.G.Power(a); got != 4 {
		t.Errorf("a Maximum Health modifier changes no other stat: power 4 (FR-LAY-002), got %d", got)
	}
	var found bool
	for _, as := range s.G.Snapshot().Theater {
		if as.ID == a.ID {
			found = true
			if as.MaxHealth != 3 {
				t.Errorf("the snapshot reports effective Maximum Health 3 (FR-LAY-002), got %d", as.MaxHealth)
			}
		}
	}
	if !found {
		t.Fatal("precondition: the asset is in the snapshot's Main Theater")
	}
}

func TestFR_LAY_001_MaxHealthDoesNotClamp(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Subject", 1, 2, ability.Keywords{}))
	addMaxHealth(a, -3)
	if got := s.G.MaxHealth(a); got != -1 {
		t.Errorf("Maximum Health does not clamp (FR-LAY-001): want -1, got %d", got)
	}
	if got := s.G.CurrentHealth(a); got != -1 {
		t.Errorf("Current Health does not clamp (FR-LAY-001): want -1, got %d", got)
	}
}

func TestFR_LAY_002_MaxHealthAtZeroIsLethalWithoutDamage(t *testing.T) {
	s := NewScene(t)
	dead := s.Put(0, ZoneMainTheater, Unit("Doomed", 1, 3, ability.Keywords{}))
	addMaxHealth(dead, -3)
	spared := s.Put(1, ZoneMainTheater, Unit("Spared", 1, 3, ability.Keywords{}))
	addMaxHealth(spared, -2)
	if !s.G.IsLethal(dead) {
		t.Errorf("Maximum Health 0 is lethal with no damage (FR-LAY-002)")
	}
	if s.G.IsLethal(spared) {
		t.Errorf("Maximum Health 1 with no damage is not lethal (FR-LAY-002)")
	}
	sweepNow(s)
	if s.Alive(dead) {
		t.Errorf("a lethal asset is destroyed in the next death sweep (FR-LAY-002)")
	}
	if !s.Alive(spared) {
		t.Errorf("an asset at Maximum Health 1 with no damage survives the sweep (FR-LAY-002)")
	}
}

func TestFR_LAY_002_MaxHealthReductionExpiresAndRestores(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Subject", 1, 5, ability.Keywords{}))
	a.Damage = 2
	addMaxHealth(a, -2)
	if got := s.G.CurrentHealth(a); got != 1 {
		t.Fatalf("precondition: Current Health 5 - 2 - 2 = 1, got %d", got)
	}
	sweepNow(s)
	if !s.Alive(a) {
		t.Fatal("an asset with Current Health 1 survives a sweep (FR-LAY-002)")
	}
	s.EndTurn()
	if !s.Alive(a) {
		t.Fatal("the reduction expires in Sub-Phase 4c and the asset survives (FR-LAY-002)")
	}
	if got := s.G.MaxHealth(a); got != 5 {
		t.Errorf("expiry restores Maximum Health to 5 (FR-LAY-002), got %d", got)
	}
	if got := s.G.CurrentHealth(a); got != 3 {
		t.Errorf("expiry restores Current Health to 3 (FR-LAY-002), got %d", got)
	}
	s.WantDamage(a, 2)
}

func testExpiryAtFourC(t *testing.T, p PlayerID) {
	s := NewScene(t)
	a := s.Put(p, ZoneMainTheater, Unit("Bonus Holder", 1, 2, ability.Keywords{}))
	addMaxHealth(a, 2)
	a.Damage = 3
	if !s.Alive(a) || s.G.CurrentHealth(a) != 1 {
		t.Fatalf("precondition: alive with Current Health 1, got alive=%v health=%d", s.Alive(a), s.G.CurrentHealth(a))
	}
	from := len(s.G.Log)
	s.EndTurn()
	if s.Alive(a) {
		t.Fatalf("the bonus expires in Sub-Phase 4c, leaving 3 damage on Health 2: destroyed in the End Phase sweep (FR-LAY-002, FR-TRN-001)")
	}
	d := destroyIndexFor(s.G.Log, from, a)
	ts := firstEventAfter(s.G.Log, from, EventTurnStart)
	if d < 0 {
		t.Fatalf("the destruction is logged as a destroy event (FR-LAY-002)")
	}
	if ts < 0 {
		t.Fatalf("the next turn begins after the End Phase, so a turn-start event is logged (FR-TRN-001)")
	}
	if d > ts {
		t.Errorf("the destroy event comes before the next turn's turn-start (FR-TRN-001 4c before 4d)")
	}
}

func TestFR_TRN_001_ExpiryAtFourCDestroysInTheEndPhase(t *testing.T) {
	// Covers: FR-LAY-002, FR-LAY-003
	t.Run("active player's unit", func(t *testing.T) { testExpiryAtFourC(t, 0) })
	t.Run("opponent's unit", func(t *testing.T) { testExpiryAtFourC(t, 1) })
}

func TestFR_TRN_001_FourCDeathTriggersResolveBeforeHandover(t *testing.T) {
	// Covers: FR-LAY-002, FR-TRG-004
	// The trigger is "Scratch 1": a successful draw is secret and logs no
	// event, but a Scratch logs an event and puts a face-down Scratch Company
	// on the battlefield.
	s := NewScene(t)
	s.OnTop(0, Vanilla("Top A", "Top B")...)
	a := s.Put(0, ZoneMainTheater, Mortal("Mortal Holder", 1, 2, KilledTrigger(ScratchN(1))))
	addMaxHealth(a, 2)
	a.Damage = 3
	faceDown := FaceDownCount(s.G.Players[0])
	from := len(s.G.Log)
	s.EndTurn()
	if s.Alive(a) {
		t.Fatalf("precondition: the unit is destroyed at 4c")
	}
	if got := FaceDownCount(s.G.Players[0]); got != faceDown+1 {
		t.Errorf("its death trigger (Scratch 1) resolves in the End Phase: face-down Scratch Companies %d -> %d, want %d (FR-LAY-002, FR-TRN-001)", faceDown, got, faceDown+1)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after the End Phase (FR-TRN-001), has %d", len(s.G.Stack))
	}
	ts := firstEventAfter(s.G.Log, from, EventTurnStart)
	if ts < 0 {
		t.Fatalf("the next turn begins after the End Phase, so a turn-start event is logged (FR-TRN-001)")
	}
	scratch := -1
	for i := from; i < len(s.G.Log); i++ {
		if s.G.Log[i].Kind == EventScratch && s.G.Log[i].Player == 0 {
			scratch = i
			break
		}
	}
	if scratch < 0 {
		t.Fatalf("the death trigger's Scratch is logged for player 0")
	}
	if scratch > ts {
		t.Errorf("the trigger resolves before the next turn's turn-start (FR-TRN-001 4c before 4d)")
	}
}

func TestFR_TRN_001_FourCSweepLossEndsTheMatch(t *testing.T) {
	// Covers: FR-LAY-002, FR-CBT-003
	s := NewScene(t)
	h := s.G.Players[1].HQ
	addMaxHealth(h, 2)
	h.Damage = h.Printed().Health
	if s.G.Outcome.Over || !s.Alive(h) {
		t.Fatalf("precondition: the match is on and the HQ is alive")
	}
	turn := s.G.Turn
	from := len(s.G.Log)
	s.EndTurn()
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("player 1's HQ is lethal after the bonus expires at 4c: player 0 wins (FR-LAY-002), outcome %+v", s.G.Outcome)
	}
	if firstEventAfter(s.G.Log, from, EventTurnStart) >= 0 || s.G.Turn != turn {
		t.Errorf("a loss found by the 4c sweep ends the match before Sub-Phase 4d: no next turn begins (FR-TRN-001)")
	}
}

func TestFR_TRN_001_NoFourCDeathWithoutExpiry(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Scarred", 1, 4, ability.Keywords{}))
	a.Damage = 3
	s.EndTurn()
	if !s.Alive(a) {
		t.Errorf("a damaged, non-lethal asset with no modifier survives the End Phase (FR-LAY-002)")
	}
	s.WantDamage(a, 3)
}

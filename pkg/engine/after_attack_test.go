package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the after-attack hook (T-0345): a printed trigger that fires when
// its own asset, as the declared attacker, has exchanged combat damage in its
// Attack, at the end of combat Step 3 and before the death sweep (FR-CBT-002
// Step 3, "Post-Attack & Combat-Kill Triggers"). A fizzled Attack deals no
// combat damage and fires nothing (FR-CBT-002 Step 3, "Combatant Target
// Check"). Like every trigger it is placed after the sweep, in APNAP order
// (FR-TRG-003, FR-TRG-004).
//
// Cards are synthetic.
//
// This file does not compile until ability has a HookAfterAttack constant; that
// is expected until T-0345 is implemented.

// afterAttackTrigger is one "After this attacks, <steps>" ability.
func afterAttackTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookAfterAttack, Effect: ability.Effect{Steps: steps}}
}

// moveSelfToReserves is "move this to your Reserves".
var moveSelfToReserves = ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectSelf, To: ability.ZoneReserves}

func TestFR_CBT_002_AfterAttackTriggerResolvesAfterCombatDamage(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Piston", 3, 9, ability.Keywords{}, afterAttackTrigger(moveSelfToReserves)))
	def := s.Put(1, ZoneMainTheater, Unit("Wall", 1, 5, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 3)
	s.WantDamage(att, 1)
	if att.Zone != ZoneReserves || att.Controller != 0 {
		t.Errorf("the attacker is in zone %v under player %d, want player 0's Reserves: its after-attack trigger resolves after combat damage (FR-CBT-002 Step 3)", att.Zone, att.Controller)
	}
}

func TestFR_CBT_002_AfterAttackTriggerFiresWhetherOrNotTheDefenderDies(t *testing.T) {
	// Covers: FR-CBT-002
	for _, tc := range []struct {
		name   string
		health int
		dies   bool
	}{
		{"defender destroyed", 3, true},
		{"defender survives", 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			att := s.Put(0, ZoneMainTheater, Striker("Piston", 3, 9, ability.Keywords{}, afterAttackTrigger(ScratchN(1))))
			def := s.Put(1, ZoneMainTheater, Unit("Target", 0, tc.health, ability.Keywords{}))
			s.Do(s.Attack(att, def))
			if s.Alive(def) == tc.dies {
				t.Fatalf("precondition: defender destroyed = %v, want %v", !s.Alive(def), tc.dies)
			}
			s.WantScratches(0, 1, "an Attack that exchanged combat damage fires the attacker's after-attack trigger, kill or not (FR-CBT-002 Step 3)")
			s.WantScratches(1, 0, "the trigger belongs to the attacker's controller (FR-TRG-001)")
		})
	}
}

func TestFR_CBT_002_AfterAttackTriggerDoesNotFireWhenTheAttackFizzles(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	opposing := AllDamage(99, ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit})
	att := s.Put(0, ZoneMainTheater, Striker("Sniper", 3, 9, ability.Keywords{}, AttackTrigger(opposing), afterAttackTrigger(ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 3, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the attack trigger before the Attack resolves")
	}
	if !s.Alive(att) {
		t.Fatalf("precondition: the attacker is still on the battlefield")
	}
	s.WantScratches(0, 0, "a fizzled Attack deals no combat damage, so it fires no after-attack trigger (FR-CBT-002 Step 3, Combatant Target Check)")
}

func TestFR_CBT_002_AfterAttackTriggerDoesNotFireForTheDefender(t *testing.T) {
	// Covers: FR-CBT-002
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 1, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Defender", 0, 9, ability.Keywords{}, afterAttackTrigger(ScratchN(1))))
	s.Do(s.Attack(att, def))
	if !s.Alive(att) || !s.Alive(def) {
		t.Fatalf("precondition: both survive the exchange (attacker alive=%v, defender alive=%v)", s.Alive(att), s.Alive(def))
	}
	s.WantScratches(1, 0, "the defender was attacked, it did not attack, so its after-attack trigger does not fire (FR-CBT-002 Step 3)")
	s.WantScratches(0, 0, "the attacker has no after-attack trigger")
}

func TestFR_CBT_002_AfterAttackTriggerFiresWhenTheAttackerDiesInTheExchange(t *testing.T) {
	// Covers: FR-CBT-002, FR-ZON-004
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Fragile", 1, 1, ability.Keywords{}, afterAttackTrigger(moveSelfToReserves, ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Unit("Brute", 3, 9, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	if s.Alive(att) {
		t.Fatalf("the attacker should be destroyed by the defender's retaliation")
	}
	if !InDiscardPile(s.G.Players[0], att.Inst) {
		t.Errorf("the attacker's card should be in player 0's discard pile: the clause that moves it does nothing once it has left (FR-ZON-004)")
	}
	s.WantScratches(0, 1, "the trigger fired before the sweep, and its other clause resolves though the attacker is gone (FR-CBT-002 Step 3, FR-ZON-004)")
}

func TestFR_TRG_003_AfterAttackTriggerAndTheDefendersDeathTriggerAreAPNAP(t *testing.T) {
	// Covers: FR-TRG-003, FR-TRG-004
	// Both decks are empty and both triggers are Draw 1, so whichever resolves
	// first loses at its own sweep. The active player's after-attack trigger is
	// placed first, the non-active player's death trigger above it, so player 1
	// resolves first and loses.
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	s.G.Players[1].Deck = nil
	att := s.Put(0, ZoneMainTheater, Striker("Piston", 3, 9, ability.Keywords{}, afterAttackTrigger(DrawN(1))))
	def := s.Put(1, ZoneMainTheater, Mortal("Victim", 0, 3, KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the combat damage")
	}
	WantPlaced(t, s, "the active player's after-attack trigger is placed before the non-active player's death trigger (APNAP)",
		[]*Asset{att, def}, att, def)
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 0 {
		t.Errorf("the non-active player's death trigger resolves first (FR-TRG-003): player 1 draws from an empty deck and loses, outcome %+v", o)
	}
}

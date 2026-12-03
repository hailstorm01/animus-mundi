package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0053: an Attack's combatants are re-verified when it resolves
// (SVY-R8, FRD 01 v3.8: FR-CBT-002 Step 3 "Combatant Target Check", FR-TGT-003).
//
// No starter card changes control, so these scenes use a synthetic attacker with
// an optional "whenever this attacks, you may draw a card" trigger. Its "you may"
// question is put to the attacker's controller at Step 2, after the attack is
// declared and before it resolves, and the scene's chooser changes the board
// (a side or Ward) as it is asked. The question is always answered yes.

// sides is the board of the side-change scenes: player 0's attacker (power 3)
// attacks Defender (power 2).
type sides struct {
	s        *Scene
	att, def *Asset
}

func newSides(t *testing.T) *sides {
	t.Helper()
	s := NewScene(t)
	b := &sides{s: s}
	b.att = s.Put(0, ZoneMainTheater, Striker("Attacker", 3, 9, ability.Keywords{}, MayDraw()))
	b.def = s.Put(1, ZoneMainTheater, Unit("Defender", 2, 9, ability.Keywords{}))
	return b
}

func (b *sides) attack() { b.s.Do(b.s.Attack(b.att, b.def)) }

func (b *sides) wantFizzle() {
	b.s.T.Helper()
	if !b.s.Alive(b.att) || !b.s.Alive(b.def) {
		b.s.T.Fatalf("no combatant should have been destroyed")
	}
	if b.att.Damage != 0 {
		b.s.T.Errorf("the attack fizzles, so there is no retaliation damage to the attacker (FR-CBT-002 SVY-R8): attacker damage %d", b.att.Damage)
	}
	if b.def.Damage != 0 {
		b.s.T.Errorf("the attack fizzles, so there is no combat damage to the defender (FR-CBT-002 SVY-R8): defender damage %d", b.def.Damage)
	}
}

// Covers: FR-TGT-003
func TestFR_CBT_002_DefenderChangesSidesFizzles(t *testing.T) {
	b := newSides(t)
	b.s.MidStack(func() { b.def.Controller = 0 }, nil)
	b.attack()
	b.wantFizzle()
}

// Covers: FR-TGT-003
func TestFR_CBT_002_AttackerChangesSidesFizzles(t *testing.T) {
	b := newSides(t)
	b.s.MidStack(func() { b.att.Controller = 1 }, nil)
	b.attack()
	b.wantFizzle()
}

// An opposing target of a chosen-target trigger that gains Ward before the
// trigger resolves is no longer legal, so that clause does nothing to it.
func TestFR_TGT_003_TargetThatGainsWardBeforeResolutionIsIllegal(t *testing.T) {
	// Hero has two Step 2 triggers: "deal 3 damage to chosen opposing unit"
	// (target chosen as it is placed) and a "you may" whose answer grants Ward.
	// Covers: FR-KWD-002h
	s := NewScene(t)
	hit := AttackTrig(false, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
	hero := s.Put(0, ZoneMainTheater, Striker("Hero", 0, 9, ability.Keywords{}, hit, MayDraw()))
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 9, ability.Keywords{}))
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 9, ability.Keywords{}))
	picked := false
	grantAfterPick := func() {
		if !picked {
			t.Fatalf("test setup: Ward must be granted after the target was chosen")
		}
		victim.Inst.Card.Keywords.Ward = true
	}
	s.MidStack(grantAfterPick, victim)
	inner := s.Fx.Chooser(0)
	s.Fx.SetChooser(0, func(g *Game, d Decision) Answer {
		if d.Kind == DecideTarget {
			picked = true
		}
		return inner(g, d)
	})
	s.Do(s.Attack(hero, dummy))
	s.WantDamage(victim, 0)
}

// Both combatants change sides: they are still opposing assets, so the defender
// check passes and the attack resolves for the attacker's current controller.
// Covers: FR-TGT-003
func TestFR_CBT_002_CombatantsSwapSidesStillResolves(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Hero", 3, 9, ability.Keywords{}, MayDraw()))
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 2, 9, ability.Keywords{}))
	s.MidStack(func() { att.Controller, def.Controller = 1, 0 }, nil)
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 3) // the defender is still an opposing asset of the attacker's current controller
	s.WantDamage(att, 2)
}

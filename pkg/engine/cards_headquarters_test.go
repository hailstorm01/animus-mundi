package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Card tests for Headquarters abilities (T-0055), from the card text in
// data/cards/units-and-structures-HQ.csv.
//
// Animoceps Rager: "Whenever this Headquarters is dealt damage, Scratch 1.
// This ability triggers only once each turn." Headquarters, 3/20.
//
// The damage-taken moment is FR-REP-004 Stage 5; the once-each-turn limit
// resets at the start of every turn, either player's (FR-TRN-001). The Rager
// has no Unbowed, so these tests do not cite FR-KWD-002a. Armor and Resistant
// reducing the damage to zero are not tested: the starter set gives no
// Headquarters either keyword and the threshold is an unruled default
// (survey section 4). Lethal damage is not tested: the match ends at the
// sweep, so the trigger's resolution cannot be observed.

// --- firing ---

// Covers: FR-REP-004
func TestCard_AnimocepsRager_CombatDamageScratchesOneForItsController(t *testing.T) {
	s := HqScene(t, watchman, rager)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	r := s.G.Players[1].HQ
	s.Do(s.Attack(att, r))
	s.WantDamage(r, 2)
	s.WantScratches(1, 1, "combat damage to the Rager Scratches 1 for its controller, the defender, on the opponent's turn (FR-REP-004 Stage 5)")
	s.WantScratches(0, 0, "the attacker's controller gets no Scratch")
	s.WantSettled("the Scratch resolved through the stack")
}

// Covers: FR-REP-004, FR-TGT-001
func TestCard_AnimocepsRager_EffectDamageScratchesOne(t *testing.T) {
	s := HqScene(t, watchman, rager)
	r := s.G.Players[1].HQ
	s.ScriptRefs(0, nil, r)
	deploySappers(s)
	s.WantDamage(r, 1)
	s.WantScratches(1, 1, "effect damage (Chainbreaker Sappers) to the Rager Scratches 1 for its controller (FR-REP-004 Stage 5)")
	s.WantScratches(0, 0, "the Sappers' controller gets no Scratch")
	s.WantSettled("the Scratch resolved through the stack")
}

// Covers: FR-REP-004, FR-CAP-001
func TestCard_AnimocepsRager_RetaliationDamageScratchesOneOnItsOwnTurn(t *testing.T) {
	s := HqScene(t, rager, watchman)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 9, ability.Keywords{}))
	r := s.G.Players[0].HQ
	s.Do(s.Attack(r, foe))
	s.WantDamage(r, 2)
	if !r.Exhausted {
		t.Errorf("a Headquarters that attacks is Exhausted (FR-CAP-001)")
	}
	s.WantScratches(0, 1, "retaliation damage to the attacking Rager Scratches 1 for its controller; the Scratch does not need it Readied (FR-REP-004 Stage 5)")
	s.WantScratches(1, 0, "the defender's controller gets no Scratch")
	s.WantSettled("the Scratch resolved through the stack")
}

// --- once each turn ---

// Covers: FR-REP-004
func TestCard_AnimocepsRager_TwoAttacksInOneTurnScratchOnlyOnce(t *testing.T) {
	s := HqScene(t, watchman, rager)
	h := s.Hitters(2)
	r := s.G.Players[1].HQ
	s.Do(s.Attack(h[0], r))
	s.WantScratches(1, 1, "the first damage instance fires the Rager")
	s.Do(s.Attack(h[1], r))
	s.WantDamage(r, 2)
	s.WantScratches(1, 1, "the second damage instance in the same turn does not fire it: it triggers only once each turn (FR-TRN-001)")
	s.WantSettled("two attacks")
}

// Covers: FR-REP-004
func TestCard_AnimocepsRager_AttackThenSappersInOneTurnScratchOnlyOnce(t *testing.T) {
	s := HqScene(t, watchman, rager)
	h := s.Hitters(1)
	r := s.G.Players[1].HQ
	s.Do(s.Attack(h[0], r))
	s.ScriptRefs(0, nil, r)
	deploySappers(s)
	s.WantDamage(r, 2)
	s.WantScratches(1, 1, "combat damage then effect damage in one turn Scratch only once (FR-TRN-001)")
	s.WantSettled("attack then Sappers")
}

// Covers: FR-REP-004
func TestCard_AnimocepsRager_LimitResetsAtTheStartOfEveryTurn(t *testing.T) {
	s := HqScene(t, watchman, rager)
	h := s.Hitters(2)
	foe := s.Put(0, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	r := s.G.Players[1].HQ
	s.Do(s.Attack(h[0], r)) // turn 1, the opponent's turn
	s.WantScratches(1, 1, "damaged on turn 1 Scratches")
	s.EndTurn()
	s.Do(s.Attack(r, foe)) // turn 2, its own turn: retaliation damage
	s.WantScratches(1, 2, "damaged again on the next turn, the limit has reset (FR-TRN-001)")
	s.EndTurn()
	s.Do(s.Attack(h[1], r)) // turn 3, the opponent's turn again
	s.WantScratches(1, 3, "the limit resets at the start of the opponent's turn too (FR-TRN-001)")
	s.WantSettled("three turns")
}

// --- not firing ---

// Covers: FR-REP-004
func TestCard_AnimocepsRager_DamageToAnotherAssetDoesNotScratch(t *testing.T) {
	s := HqScene(t, rager, rager)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Bystander", 1, 9, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 2)
	s.WantScratches(0, 0, "damage to another unit does not fire the Rager (card text: this Headquarters)")
	s.WantScratches(1, 0, "damage to another unit does not fire the other player's Rager")
}

// Covers: FR-REP-004
func TestCard_AnimocepsRager_DamageToTheOtherHeadquartersDoesNotScratchForIt(t *testing.T) {
	s := HqScene(t, rager, watchman)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(att, s.G.Players[1].HQ))
	s.WantDamage(s.G.Players[1].HQ, 2)
	s.WantScratches(0, 0, "damage to the opposing Headquarters does not fire the Rager (card text: this Headquarters)")
	s.WantScratches(1, 0, "the Eternal Watchman has no damage trigger")
}

// Covers: FR-REP-004
func TestCard_AnimocepsRager_DamageToOpposingRagerDoesNotScratchForTheAttacker(t *testing.T) {
	s := HqScene(t, rager, rager)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(att, s.G.Players[1].HQ))
	s.WantScratches(1, 1, "the damaged Rager's controller Scratches 1")
	s.WantScratches(0, 0, "the undamaged Rager does not fire")
}

// Covers: FR-REP-004
func TestCard_EternalWatchman_DamageDoesNotScratchForAnyone(t *testing.T) {
	s := HqScene(t, rager, watchman)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(att, s.G.Players[1].HQ))
	s.WantDamage(s.G.Players[1].HQ, 2)
	s.WantScratches(1, 0, "the Eternal Watchman has no damage trigger")
	s.WantScratches(0, 0, "no Scratch for the attacker's controller either")
}

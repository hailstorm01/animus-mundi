package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the damage-taken hook behind Unbowed (T-0050): an asset's trigger
// fires when it takes damage, that is when armorAbsorbed + healthCommitted > 0
// at FR-REP-004 Stage 5. Cards are synthetic: no Unbowed card is executable
// yet. Outcomes are observed through face-down Scratch Companies, Damage,
// Armor, zones and the recorded Decisions.
//
// Deliberately not pinned: the order of a dying asset's Unbowed trigger
// relative to death triggers from the same sweep (the FR-KWD-002a "before the
// asset is destroyed" versus FR-TRG-004 placement question is open).

// --- FR-KWD-002a / FR-REP-004 Stage 5: when the hook fires ---

func TestFR_KWD_002a_UnbowedFiresWhenHealthDamageIsCommitted(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Bowed", 1, 5, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 2)
	s.WantScratches(1, 1, "damage committed to Health fires Unbowed once for the instance, not once per point (FR-KWD-002a)")
	s.WantScratches(0, 0, "the Unbowed trigger belongs to its asset's controller (FR-TRG-001)")
}

// Covers: FR-KWD-002a, FR-KWD-002k
func TestFR_REP_004_UnbowedFiresWhenArmorAbsorbsAllTheDamage(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Armored", 1, 5, ability.Keywords{Armor: 3}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	if def.Armor != 1 {
		t.Fatalf("precondition: Armor absorbs 2 of 3, leaving %d, want 1", def.Armor)
	}
	s.WantScratches(1, 1, "damage absorbed by Armor counts as taken even with 0 committed to Health (FR-REP-004 Stage 5)")
}

// Covers: FR-KWD-002a, FR-KWD-002b
func TestFR_REP_004_UnbowedDoesNotFireWhenResistantReducesDamageToZero(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Resister", 1, 5, ability.Keywords{Resistant: 2}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	s.WantScratches(1, 0, "damage reduced to 0 at Stage 2 means no damage-taken trigger (FR-REP-004 Stage 5, FR-KWD-002a)")
}

// Covers: FR-KWD-002a, FR-KWD-002b
func TestFR_REP_004_UnbowedStillFiresWhenResistantLeavesSomeDamage(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Resister", 1, 5, ability.Keywords{Resistant: 2}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 1)
	s.WantScratches(1, 1, "3 damage less Resistant 2 leaves 1, which is taken (FR-REP-004 Stage 5)")
}

// Covers: FR-KWD-002a, FR-KWD-002c
func TestFR_REP_004_UnbowedFiresWhenStalwartCapsDamageToOne(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Stalwart", 1, 5, ability.Keywords{Stalwart: true}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 1)
	s.WantScratches(1, 1, "damage capped to 1 is still taken, so Unbowed fires once (Unb x Stw, FR-REP-004 Stage 5)")
}

func TestFR_REP_004_UnbowedDoesNotFireOnAZeroPowerAttack(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Pacifist", 0, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Bowed", 0, 5, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	s.WantScratches(1, 0, "0 raw damage commits and absorbs nothing, so nothing is taken (FR-REP-004 Stage 5)")
}

// Covers: FR-KWD-002a, FR-KWD-002b
func TestFR_REP_004_UnbowedFiresWhenNegativeResistantAmplifiesZeroToOne(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Pacifist", 0, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Brittle", 0, 5, ability.Keywords{Resistant: -1}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 1)
	s.WantScratches(1, 1, "Resistant -1 amplifies 0 to 1 at Stage 2, and that 1 is taken (FR-REP-004 Stage 2 and 5)")
}

func TestFR_KWD_002a_OnlyTheAssetThatTookDamageFires(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Striker("Bystander", 1, 5, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	s.WantScratches(1, 0, "Unbowed fires for damage to its own asset only (FR-KWD-002a)")
}

// --- combat: both combatants ---

// Covers: FR-REP-004, FR-CBT-002
func TestFR_KWD_002a_BothCombatantsFireTheirOwnUnbowed(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Attacker", 2, 9, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Striker("Defender", 2, 9, ability.Keywords{}, Unbowed(nil, ScratchN(2))))
	s.Do(s.Attack(att, def))
	s.WantScratches(0, 1, "the attacker took retaliation damage, so its Unbowed fires (FR-REP-004 Stage 5)")
	s.WantScratches(1, 2, "the defender took combat damage, so its Unbowed fires (FR-REP-004 Stage 5)")
}

// Covers: FR-REP-004, FR-CBT-002
func TestFR_KWD_002a_RetaliationOnTheAttackerFiresItsUnbowed(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Striker("Attacker", 2, 9, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Unit("Wall", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(att, def))
	s.WantDamage(att, 2)
	s.WantScratches(0, 1, "retaliation damage to the attacker fires the attacker's Unbowed (FR-REP-004)")
}

// --- non-combat damage and separate instances ---

func TestFR_KWD_002a_NonCombatDamageFiresUnbowedOnce(t *testing.T) {
	s := NewScene(t)
	def := s.Put(1, ZoneMainTheater, Striker("Bowed", 1, 9, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	src := TrigUnit("Source", TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(3, 0)))
	s.DeployFromHand(0, src)
	s.WantDamage(def, 3)
	s.WantScratches(1, 1, "damage from an ability fires Unbowed once per instance, not once per point (FR-REP-004 Stage 5)")
}

// Covers: FR-KWD-002b
func TestFR_REP_004_NonCombatDamageReducedToZeroDoesNotFireUnbowed(t *testing.T) {
	s := NewScene(t)
	def := s.Put(1, ZoneMainTheater, Striker("Resister", 1, 9, ability.Keywords{Resistant: 5}, Unbowed(nil, ScratchN(1))))
	src := TrigUnit("Source", TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(3, 0)))
	s.DeployFromHand(0, src)
	s.WantDamage(def, 0)
	s.WantScratches(1, 0, "non-combat damage reduced to 0 at Stage 2 is not taken (FR-REP-004 Stage 5)")
}

func TestFR_KWD_002a_TwoSeparateDamageInstancesFireTwice(t *testing.T) {
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("Hitter One", 1, 9, ability.Keywords{}))
	a2 := s.Put(0, ZoneMainTheater, Unit("Hitter Two", 1, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Bowed", 0, 9, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(a1, def))
	s.WantScratches(1, 1, "the first damage instance fires Unbowed once (FR-KWD-002a)")
	s.Do(s.Attack(a2, def))
	s.WantScratches(1, 2, "a second, separate damage instance fires Unbowed again (FR-KWD-002a)")
}

// --- survivor resolution ---

func TestFR_KWD_002a_SurvivorHealsItselfAfterTheDamageIsCommitted(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Dancer", 0, 5, ability.Keywords{}, Unbowed(nil, HealSelf(2))))
	s.Do(s.Attack(att, def))
	if !s.Alive(def) {
		t.Fatalf("precondition: the defender survives 3 damage on 5 Health")
	}
	s.WantDamage(def, 1) // 3 taken, then Unbowed: Heal 2
}

func TestFR_KWD_002a_SurvivorGainsArmorFromItsOwnUnbowed(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Revenant", 0, 5, ability.Keywords{}, Unbowed(nil, ArmorSelf(2))))
	s.Do(s.Attack(att, def))
	if def.Armor != 2 {
		t.Errorf("a surviving asset's Unbowed: gains 2 armor leaves Armor %d, want 2 (FR-KWD-002a)", def.Armor)
	}
}

// --- lethal damage: the trigger resolves from discard ---

// Covers: FR-ZON-004
func TestFR_KWD_002a_LethalDamageStillFiresAndANonSelfStepResolves(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Martyr", 1, 1, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed by 3 damage on 1 Health")
	}
	s.WantScratches(1, 1, "Unbowed: Scratch 1 does not touch the dead asset, so it resolves in full (Unb x Scr, FR-KWD-002a)")
}

// Covers: FR-ZON-004, FR-TGT-003
func TestFR_KWD_002a_LethalDamageSelfHealFizzlesButSiblingStepsResolve(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Dancer", 1, 1, ability.Keywords{}, Unbowed(nil, HealSelf(2), ScratchN(1))))
	inst := def.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed")
	}
	if !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("a heal aimed at the destroyed asset fizzles: the card stays in its owner's discard pile (Unb x Heal, FR-TGT-003)")
	}
	s.WantScratches(1, 1, "only the clause aimed at the dead asset fizzles; the next step resolves (FR-KWD-002a)")
	if err := s.G.CheckInvariants(); err != nil {
		t.Errorf("state after the fizzled step: %v", err)
	}
}

// Covers: FR-ZON-004, FR-TGT-003
func TestFR_KWD_002a_LethalDamageSelfArmorFizzlesButSiblingStepsResolve(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Revenant", 1, 1, ability.Keywords{}, Unbowed(nil, ArmorSelf(2), ScratchN(1))))
	inst := def.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the defender is destroyed")
	}
	if !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("a destroyed asset gains no armor and does not return to the battlefield (Unb x Arm, FR-TGT-003)")
	}
	s.WantScratches(1, 1, "only the armor clause fizzles; the next step resolves (FR-KWD-002a)")
}

// Covers: FR-ZON-004, FR-TGT-001
func TestFR_KWD_002a_LethalDamageChosenTargetStepResolvesFromDiscard(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	other := s.Put(0, ZoneMainTheater, Unit("Other Ally", 1, 5, ability.Keywords{}))
	captain := s.Put(1, ZoneMainTheater, Striker("Captain", 1, 1, ability.Keywords{},
		Unbowed([]ability.Target{Tgt(ability.AllegianceAny, ability.KindUnit|ability.KindStructure, false)}, DmgTo(1, 0))))
	s.ScriptRefs(1, nil, other)
	s.Script(0)
	s.Do(s.Attack(att, captain))
	if s.Alive(captain) {
		t.Fatalf("precondition: the captain is destroyed")
	}
	s.WantDamage(other, 1)
	asked := s.Asked(1)
	if len(asked) == 0 || asked[0].Kind != DecideTarget || asked[0].Player != 1 {
		t.Errorf("the dead asset's controller chooses the target (FR-ZON-004 last-known controller): %+v", asked)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the opponent is not asked about the trigger's target: asked %d times", n)
	}
}

// Covers: FR-ZON-004
func TestFR_KWD_002a_LethalDamageTriggerBelongsToTheLastKnownController(t *testing.T) {
	s := NewScene(t)
	s.EndTurn() // player 1 is active
	att := s.Put(1, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	// Owned by player 1 and controlled by player 0.
	def := s.PutControlled(1, 0, Striker("Captured", 1, 1, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		t.Fatalf("precondition: the captured asset is destroyed")
	}
	s.WantScratches(0, 1, "the trigger resolves for the asset's last-known controller, player 0 (FR-ZON-004)")
	s.WantScratches(1, 0, "the card's owner is not the trigger's controller (FR-ZON-004)")
}

// --- FR-TRG-003 / FR-TRG-004: placement ---

// Covers: FR-REP-004
func TestFR_TRG_003_UnbowedTriggersFollowApnapNonActivePlayerResolvesFirst(t *testing.T) {
	// Both combatants take damage and survive. Both decks are empty and both
	// triggers are Draw 1, so whichever resolves first loses. The non-active
	// player's trigger resolves first, so player 1 loses and 0 wins.
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	s.G.Players[1].Deck = nil
	att := s.Put(0, ZoneMainTheater, Striker("Attacker", 1, 9, ability.Keywords{}, Unbowed(nil, DrawN(1))))
	def := s.Put(1, ZoneMainTheater, Striker("Defender", 1, 9, ability.Keywords{}, Unbowed(nil, DrawN(1))))
	s.Do(s.Attack(att, def))
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("the non-active player's damage-taken trigger resolves first (FR-TRG-003): player 1 draws from an empty deck and loses, outcome %+v", s.G.Outcome)
	}
}

func TestFR_TRG_004_UnbowedTriggerResolvesAfterTheDamageIsCommitted(t *testing.T) {
	// Heal 5 resolving after Stage 5 removes the 3 committed damage. If the
	// trigger resolved before the damage was committed, the heal would find
	// nothing to remove and 3 damage would remain.
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Striker("Dancer", 0, 5, ability.Keywords{}, Unbowed(nil, HealSelf(5))))
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the trigger resolves: %d items (FR-TRG-004)", len(s.G.Stack))
	}
}

// Covers: FR-TGT-001
func TestFR_TRG_004_UnbowedDamageCascadesIntoAnotherUnbowed(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	b := s.Put(0, ZoneMainTheater, Striker("Other Bowed", 1, 5, ability.Keywords{}, Unbowed(nil, ScratchN(1))))
	def := s.Put(1, ZoneMainTheater, Striker("Captain", 1, 5, ability.Keywords{},
		Unbowed([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(1, 0))))
	s.ScriptRefs(1, nil, b)
	s.Script(0)
	s.Do(s.Attack(att, def))
	s.WantDamage(b, 1)
	s.WantScratches(0, 1, "damage dealt by an Unbowed trigger fires the damaged asset's own Unbowed (FR-TRG-004 cascade)")
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the cascade resolves: %d items", len(s.G.Stack))
	}
}

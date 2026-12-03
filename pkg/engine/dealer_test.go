package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0118 (FR-TGT-003, SVY-R27, FR-MOD-001 §5, SVY-R31, board
// directive #88 part 3): a damage step can name one of its effect's chosen
// slots as the dealer ("Chosen unit deals damage equal to its power to another
// chosen unit"). The chosen asset deals the damage, attributed to it, equal to
// its current effective power as the step resolves. If it is gone, the step
// deals nothing and emits no damage event, and its last-known power is not
// used. Cards are synthetic Maneuvers enacted by player 0. Distinctness between
// two slots is not pinned: the scripts choose distinct units.
//
// Units on every board: X (power 4) is the dealer, Y (power 1) is dealt to, and
// Z (power 2) is the third unit. All have health 30 and belong to player 1.

func deckTopMode() ability.Effect {
	return Mode([]ability.Target{AnyUnit()}, ability.Step{Op: ability.OpPutOnDeck, Subject: ability.SubjectTarget})
}

func TestFR_TGT_003_RemovedDealerDealsNothing(t *testing.T) {
	// Covers: SVY-R27, SVY-R25, FR-MOD-001, FR-MNV-001
	b := NewDealerBoard(t)
	xInst := b.X.Inst
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{Modes: []ability.Effect{ReturnMode(), DealerMode()}, ChooseN: 2}))
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.X), Pick(b.X), Pick(b.Y))
	b.S.Do(EnactAction(inst))
	if b.S.Alive(b.X) || !InHand(b.S.G.Players[1], xInst) {
		t.Fatalf("precondition: the first mode returned X to its owner's hand")
	}
	if len(NonCombatDamage(b.S.G.Log)) != 0 {
		t.Errorf("a dealer removed by an earlier mode deals nothing and emits no damage event: got %+v (SVY-R27)", NonCombatDamage(b.S.G.Log))
	}
	b.S.WantDamage(b.Y, 0)
	if LastDiscard(b.S.G.Players[0]) != inst {
		t.Errorf("the Maneuver still ends in its owner's discard pile (FR-MNV-001)")
	}
	NoFormatErrors(t, b.S.G)
}

func TestFR_MOD_001_ChosenModesResolveInPrintedOrder(t *testing.T) {
	// Covers: SVY-R31, SVY-R27, FR-TGT-003
	b := NewDealerBoard(t)
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{Modes: []ability.Effect{DealerMode(), deckTopMode()}, ChooseN: 2}))
	// Picked in the reverse order; targets are asked in printed order.
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(1, 0)}, Pick(b.X), Pick(b.Y), Pick(b.X))
	b.S.Do(EnactAction(inst))
	WantDamageFrom(t, b.S.G, b.Y, b.X, 4, "the first printed mode resolves first, while X is still on the battlefield")
	owner := b.S.G.Players[1]
	if len(owner.Deck) == 0 || owner.Deck[0] != b.X.Inst {
		t.Errorf("the second printed mode then puts X on top of its owner's deck (SVY-R31)")
	}
	if b.S.Alive(b.X) {
		t.Errorf("X is no longer on the battlefield after being put on its owner's deck")
	}
	NoFormatErrors(t, b.S.G)
}

func TestFR_TGT_003_DealerInALaterModeIsItsOwnSlot(t *testing.T) {
	// Covers: SVY-R27, FR-MOD-001
	b := NewDealerBoard(t)
	zInst := b.Z.Inst
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{Modes: []ability.Effect{ReturnMode(), DealerMode()}, ChooseN: 2}))
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.Z), Pick(b.X), Pick(b.Y))
	b.S.Do(EnactAction(inst))
	if b.S.Alive(b.Z) || !InHand(b.S.G.Players[1], zInst) {
		t.Fatalf("precondition: the first mode returned Z to its owner's hand")
	}
	WantDamageFrom(t, b.S.G, b.Y, b.X, 4, "the dealer mode's own dealer slot names X, not the earlier mode's Z")
	if got := len(NonCombatDamage(b.S.G.Log)); got != 1 {
		t.Errorf("exactly one damage event, got %d", got)
	}
	NoFormatErrors(t, b.S.G)
}

func TestFR_TGT_003_DealerDealsItsCurrentPower(t *testing.T) {
	// Covers: SVY-R27, FR-LAY-001
	b := NewDealerBoard(t)
	inst := b.S.Give(0, Maneuver("Rally Strike", 0, 0, ability.Effect{
		Targets: []ability.Target{AnyUnit(), AnyUnit()},
		Steps: []ability.Step{
			{Op: ability.OpModifyStat, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0},
			DealerStep(1, 1),
		},
	}))
	b.S.ScriptModal(0, nil, nil, nil, Pick(b.X), Pick(b.Y))
	b.S.Do(EnactAction(inst))
	WantDamageFrom(t, b.S.G, b.Y, b.X, 6, "the dealer's power as the step resolves is its printed 4 plus the +2 from the earlier step")
	NoFormatErrors(t, b.S.G)
}

func TestFR_TGT_003_DealerGoneBeforeResolutionDealsNothing(t *testing.T) {
	// Covers: SVY-R27, SVY-R14, SVY-R10, FR-ZON-004
	b := NewDealerBoard(t)
	if b.S.G.Power(b.X) <= 0 {
		t.Fatalf("precondition: X has power above 0 when it leaves, so a last-known power would show")
	}
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{
		Targets: []ability.Target{AnyUnit(), AnyUnit()},
		Steps:   []ability.Step{DealerStep(1, 1), {Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfDone: true}},
	}))
	b.S.ScriptModal(0, nil, nil, nil, Pick(b.X), Pick(b.Y))
	// After the Maneuver is placed and before it resolves, X leaves.
	b.S.AtPlace(func(e Event) bool { return e.Card == "Ambush" }, func() { b.S.Fx.Remove(b.X) })
	b.S.OnTop(0, Vanilla("Top")...)
	p := b.S.G.Players[0]
	hand, deck := len(p.Hand), len(p.Deck)
	b.S.Do(EnactAction(inst))
	if b.S.Alive(b.X) {
		t.Fatalf("precondition: X left the battlefield while the Maneuver waited on the stack")
	}
	if got := len(NonCombatDamage(b.S.G.Log)); got != 0 {
		t.Errorf("a dealer that is gone at resolution deals nothing, with no last-known power: %d damage events, want 0 (SVY-R27)", got)
	}
	b.S.WantDamage(b.Y, 0)
	if len(p.Hand) != hand-1 || len(p.Deck) != deck {
		t.Errorf("the \"if you do\" draw does not apply after a step that did nothing: hand %d -> %d (the Maneuver left), deck %d -> %d (SVY-R14)", hand, len(p.Hand), deck, len(p.Deck))
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver still ends in its owner's discard pile (FR-MNV-001)")
	}
}

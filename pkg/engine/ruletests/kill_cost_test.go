package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0128 (FR-TRN-003a, FR-TRN-003, FR-MNV-001, FR-TGT-001,
// FR-MOD-001, FR-REP-001; SVY-R2, SVY-R15, SVY-R16, SVY-R29): a Maneuver whose
// additional cost is "kill an allied unit". The cost is paid on declaration,
// its triggers go on the stack above the Maneuver, a replaced kill still pays
// it, and a Maneuver whose cost cannot be paid cannot be enacted. Maneuvers are
// synthetic, except in the last two tests, which enact the real cards. Player 0
// is the active player and enacts.

// killCostManeuver is maneuver(...) with the printed cost "As an additional
// cost to enact this maneuver, kill an allied unit."
func killCostManeuver(name string, req, tac int, e ability.Effect) *Card {
	c := Maneuver(name, req, tac, e)
	c.Ability.ExtraCosts = []ability.Cost{{Kind: ability.CostKill, Filter: AlliedUnitFilter}}
	return c
}

func TestFR_TRN_003a_KillCostPaidOnDeclaration(t *testing.T) {
	// Covers: FR-TRN-003, FR-MNV-001
	s := NewScene(t)
	u1 := s.Put(0, ZoneMainTheater, Unit("First", 1, 5, ability.Keywords{}))
	u2 := s.Put(0, ZoneMainTheater, Unit("Second", 1, 5, ability.Keywords{}))
	inst := s.Give(0, killCostManeuver("Sacrifice", 0, 0, Steps(DrawN(1))))
	p := s.G.Players[0]
	deck := len(p.Deck)
	s.ScriptRefs(0, nil, u2)
	s.Do(EnactAction(inst))
	if s.Alive(u2) || !InDiscardPile(p, u2.Inst) {
		t.Errorf("the allied unit the controller chose is killed as the cost, into its owner's discard pile (FR-TRN-003a)")
	}
	if !s.Alive(u1) {
		t.Errorf("only the chosen allied unit is killed; the other stays on the battlefield (FR-TRN-003a)")
	}
	if got := deck - len(p.Deck); got != 1 {
		t.Errorf("the Maneuver's step still ran after the cost: drew %d, want 1 (FR-TRN-003a)", got)
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver goes to its owner's discard pile once resolved (FR-MNV-001)")
	}
}

func TestFR_TRN_003a_KillCostMustBePayable(t *testing.T) {
	// Covers: SVY-R29, FR-TRN-003
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Structure("Allied Wall", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	inst := s.Give(0, killCostManeuver("Sacrifice", 1, 1, Steps(DrawN(1))))
	p := s.G.Players[0]
	p.Req, p.Tac = 1, 1
	if OffersEnact(s.G, inst) {
		t.Errorf("a Maneuver whose kill cost has no allied unit to pay it is not offered (SVY-R29, FR-TRN-003a)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(p, inst) || p.Req != 1 || p.Tac != 1 {
		t.Errorf("a rejected Enact changes nothing: in hand %v, Req %d, Tac %d, want true, 1, 1 (SVY-R29)", InHand(p, inst), p.Req, p.Tac)
	}
	s.Put(0, ZoneReserves, Unit("Ally", 1, 1, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with an allied unit to kill, the Maneuver is offered (FR-TRN-003a)")
	}
}

func TestFR_TRN_003a_CostTriggersResolveBeforeTheManeuver(t *testing.T) {
	// Covers: FR-TRN-003, FR-MNV-001
	s := NewScene(t)
	martyr := s.Put(0, ZoneMainTheater, Mortal("Martyr", 1, 1, KilledTrigger(DamageOpposingHQ(2))))
	inst := s.Give(0, killCostManeuver("Sacrifice", 0, 0, Steps(DamageOpposingHQ(1))))
	s.Do(EnactAction(inst))
	if s.Alive(martyr) {
		t.Fatalf("precondition: the only allied unit was killed as the cost")
	}
	var sacPlace, trigPlace, trigDmg, sacDmg, discard int
	for _, e := range s.G.Log {
		switch {
		case e.Kind == "place" && e.Card == "Sacrifice":
			sacPlace = e.Seq
			if e.Amount != 1 {
				t.Errorf("the Maneuver is placed at stack depth 1, got %d (FR-TRN-003)", e.Amount)
			}
		case e.Kind == "place" && e.Card == "Martyr":
			trigPlace = e.Seq
			if e.Amount != 2 {
				t.Errorf("the cost's trigger is placed on top of the Maneuver, depth 2, got %d (FR-TRN-003a)", e.Amount)
			}
		case e.Kind == "damage" && e.Target == s.G.Players[1].HQ.ID && e.Amount == 2 && sacPlace != 0 && trigDmg == 0:
			trigDmg = e.Seq
		case e.Kind == "damage" && e.Target == s.G.Players[1].HQ.ID && e.Amount == 1 && sacPlace != 0 && sacDmg == 0:
			sacDmg = e.Seq
		case e.Kind == "discard" && e.Inst == inst.ID:
			discard = e.Seq
		}
	}
	if sacPlace == 0 || trigPlace == 0 || trigDmg == 0 || sacDmg == 0 {
		t.Fatalf("missing events: Maneuver place %d, trigger place %d, trigger 2 damage %d, Maneuver 1 damage %d", sacPlace, trigPlace, trigDmg, sacDmg)
	}
	if trigPlace < sacPlace {
		t.Errorf("the trigger goes onto the stack after the Maneuver was declared, above it (seq %d vs %d) (FR-TRN-003a)", trigPlace, sacPlace)
	}
	if trigDmg > sacDmg {
		t.Errorf("the cost's trigger resolves (2 damage, seq %d) before the Maneuver's step (1 damage, seq %d) (FR-TRN-003a)", trigDmg, sacDmg)
	}
	if discard != 0 && trigDmg > discard {
		t.Errorf("the cost's trigger resolves before the Maneuver goes to the discard pile (FR-TRN-003a)")
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver still resolves and is discarded (FR-TRN-003a)")
	}
}

func TestFR_TRN_003a_ReplacedKillCostStaysPaid(t *testing.T) {
	// Covers: SVY-R15, FR-REP-001
	s := NewScene(t)
	si := s.Put(0, ZoneReserves, s.Card("Shifting Impossibility"))
	sc := s.PutScratch(0)
	inst := s.Give(0, killCostManeuver("Sacrifice", 0, 0, Steps(DrawN(1))))
	p := s.G.Players[0]
	deck := len(p.Deck)
	s.ScriptRefs(0, nil, sc)
	s.Do(EnactAction(inst))
	if s.Alive(sc) || !InHand(p, sc.Inst) || InDiscardPile(p, sc.Inst) {
		t.Errorf("the Scratch Company killed to pay the cost is returned to its owner's hand instead (FR-REP-001)")
	}
	s.WantDamage(si, 1)
	if got := deck - len(p.Deck); got != 1 {
		t.Errorf("the replaced kill still pays the cost, so the Maneuver resolves: drew %d, want 1 (SVY-R15)", got)
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver is in its owner's discard pile (SVY-R15)")
	}
}

func TestFR_TRN_003a_CostPaidAfterTargetsAreChosen(t *testing.T) {
	// Covers: SVY-R2, FR-TGT-001
	pileSlot := ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}
	card := func() *Card {
		return killCostManeuver("Recall", 0, 0, ability.Effect{
			Targets: []ability.Target{pileSlot},
			Steps:   []ability.Step{TargetStep(ability.OpReturnToHand, 0)},
		})
	}
	t.Run("the card the cost would put in the pile does not count", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
		inst := s.Give(0, card())
		if OffersEnact(s.G, inst) {
			t.Errorf("with no unit card in the discard pile yet, the Maneuver is not offered: the card the cost puts there is not a target (SVY-R2)")
		}
		s.Reject(EnactAction(inst))
		if !InHand(s.G.Players[0], inst) {
			t.Errorf("a rejected Enact leaves the card in hand (SVY-R29)")
		}
	})
	t.Run("targets are judged before the cost kills", func(t *testing.T) {
		s := NewScene(t)
		u1 := s.Put(0, ZoneMainTheater, Unit("Ally One", 1, 5, ability.Keywords{}))
		u2 := s.Put(0, ZoneMainTheater, Unit("Ally Two", 1, 5, ability.Keywords{}))
		piled := s.InDiscard(0, Unit("C", 1, 1, ability.Keywords{}), Unit("D", 1, 1, ability.Keywords{}))
		inst := s.Give(0, card())
		if !OffersEnact(s.G, inst) {
			t.Fatalf("with a unit card in the discard pile and an allied unit to kill, the Maneuver is offered")
		}
		ScriptTargetAndPayer(s, piled[0], u2)
		s.Do(EnactAction(inst))
		asks := s.Asked(0)
		if len(asks) != 2 || asks[0].Kind != DecideTarget || asks[1].Kind != DecidePick {
			t.Fatalf("the target decision is asked before the cost's: got %d decisions %v (SVY-R2)", len(asks), KindsOf(asks))
		}
		got, want := Refs(asks[0]), InstIDs(piled[0], piled[1])
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("the target options are the unit cards already in the pile, not the unit the cost then kills: got %v, want %v (SVY-R2)", got, want)
		}
		p := s.G.Players[0]
		if !InHand(p, piled[0]) {
			t.Errorf("the chosen card C is returned to hand (SVY-R2)")
		}
		if s.Alive(u2) || !s.Alive(u1) || !InDiscardPile(p, u2.Inst) {
			t.Errorf("the cost killed the chosen unit and only it (FR-TRN-003a)")
		}
	})
}

func TestFR_MOD_001_KillCostTimeoutPicksFixedOrder(t *testing.T) {
	// Covers: SVY-R16, FR-TRN-003a
	s := NewScene(t)
	mt := s.Put(0, ZoneMainTheater, Unit("Theater Unit", 1, 5, ability.Keywords{})) // deployed first
	rs := s.Put(0, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))   // deployed later
	inst := s.Give(0, killCostManeuver("Sacrifice", 0, 0, Steps(DrawN(1))))
	s.Script(0, Answer{Timeout: true})
	s.Do(EnactAction(inst))
	if n := len(s.Asked(0)); n != 1 {
		t.Errorf("two options for the cost are asked once, got %d decisions", n)
	}
	if s.Alive(rs) || !s.Alive(mt) {
		t.Errorf("a timed-out cost choice kills the first allied unit in fixed order, the Reserves unit before the Main Theater unit (FR-MOD-001 sec. 6, SVY-R16)")
	}
}

func TestFR_MOD_001_KillCostSingleOptionNotAsked(t *testing.T) {
	// Covers: FR-TRN-003a
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Only Ally", 1, 5, ability.Keywords{}))
	inst := s.Give(0, killCostManeuver("Sacrifice", 0, 0, Steps(DrawN(1))))
	s.Script(0) // any decision asked is an error
	s.Do(EnactAction(inst))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single legal option is taken without a decision, got %d decisions (FR-MOD-001 sec. 1)", n)
	}
	if s.Alive(u) || !InDiscardPile(s.G.Players[0], u.Inst) {
		t.Errorf("the only allied unit is killed as the cost (FR-TRN-003a)")
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver resolves and is discarded (FR-TRN-003a)")
	}
}

// Rhapsody's Embrace (T-0128): "As an additional cost to enact this maneuver,
// kill an allied unit." / "Kill chosen opposing unit." Costs 0 Requisition, 3
// Tactics. Feed the Despoiler: the same cost / "Draw 2 cards." Costs 1 Tactics.

func TestFR_TRN_003a_RhapsodysEmbrace(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-001
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally One", 1, 5, ability.Keywords{}))
	a2 := s.Put(0, ZoneMainTheater, Unit("Ally Two", 1, 5, ability.Keywords{}))
	f1 := s.Put(1, ZoneMainTheater, Unit("Foe One", 1, 5, ability.Keywords{}))
	f2 := s.Put(1, ZoneMainTheater, Unit("Foe Two", 1, 5, ability.Keywords{}))
	inst := EnactFor(s, "Rhapsody's Embrace")
	ScriptTargetAndPayer(s, f2, a2)
	s.Do(EnactAction(inst))
	p0, p1 := s.G.Players[0], s.G.Players[1]
	if s.Alive(a2) || !InDiscardPile(p0, a2.Inst) || !s.Alive(a1) {
		t.Errorf("the chosen allied unit is killed as the cost and no other (FR-TRN-003a)")
	}
	if s.Alive(f2) || !InDiscardPile(p1, f2.Inst) || !s.Alive(f1) {
		t.Errorf("the chosen opposing unit is killed and no other (printed effect)")
	}
	if LastDiscard(p0) != inst {
		t.Errorf("the Maneuver is in its owner's discard pile")
	}
	if p0.Req != 3 || p0.Tac != 2 {
		t.Errorf("it costs 3 Tactics and no Requisition: pool R%d T%d, want R3 T2", p0.Req, p0.Tac)
	}

	t.Run("no opposing unit", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
		inst := EnactFor(s, "Rhapsody's Embrace")
		if OffersEnact(s.G, inst) {
			t.Errorf("without an opposing unit to kill the Maneuver is not offered, though an allied unit could pay (SVY-R29)")
		}
		s.Reject(EnactAction(inst))
		if !InHand(s.G.Players[0], inst) {
			t.Errorf("the card stays in hand (SVY-R29)")
		}
	})
	t.Run("no allied unit", func(t *testing.T) {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
		inst := EnactFor(s, "Rhapsody's Embrace")
		if OffersEnact(s.G, inst) {
			t.Errorf("without an allied unit to kill the Maneuver is not offered (SVY-R29, FR-TRN-003a)")
		}
		s.Reject(EnactAction(inst))
		if !InHand(s.G.Players[0], inst) {
			t.Errorf("the card stays in hand (SVY-R29)")
		}
	})
}

func TestFR_TRN_003a_FeedTheDespoiler(t *testing.T) {
	// Covers: SVY-R29
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally One", 1, 5, ability.Keywords{}))
	a2 := s.Put(0, ZoneReserves, Unit("Ally Two", 1, 5, ability.Keywords{}))
	inst := EnactFor(s, "Feed the Despoiler")
	p := s.G.Players[0]
	hand, deck := len(p.Hand), len(p.Deck)
	ScriptTargetAndPayer(s, nil, a1)
	s.Do(EnactAction(inst))
	if s.Alive(a1) || !InDiscardPile(p, a1.Inst) || !s.Alive(a2) {
		t.Errorf("the chosen allied unit is killed as the cost and no other (FR-TRN-003a)")
	}
	if got := len(p.Hand) - (hand - 1); got != 2 {
		t.Errorf("its controller draws 2 cards: hand grew by %d beyond the Maneuver leaving, want 2", got)
	}
	if got := deck - len(p.Deck); got != 2 {
		t.Errorf("2 cards left the deck, got %d", got)
	}
	if p.Req != 3 || p.Tac != 4 {
		t.Errorf("it costs 1 Tactics: pool R%d T%d, want R3 T4", p.Req, p.Tac)
	}

	t.Run("a Scratch Company can pay", func(t *testing.T) {
		s := NewScene(t)
		sc := s.PutScratch(0)
		inst := EnactFor(s, "Feed the Despoiler")
		if !OffersEnact(s.G, inst) {
			t.Fatalf("a face-down Scratch Company is an allied unit, so the cost is payable (FR-TRN-003a)")
		}
		s.Do(EnactAction(inst))
		if s.Alive(sc) || !InDiscardPile(s.G.Players[0], sc.Inst) {
			t.Errorf("the Scratch Company is killed as the cost (FR-TRN-003a)")
		}
	})
	t.Run("no allied unit", func(t *testing.T) {
		s := NewScene(t)
		inst := EnactFor(s, "Feed the Despoiler")
		if OffersEnact(s.G, inst) {
			t.Errorf("without an allied unit to kill the Maneuver is not offered (SVY-R29)")
		}
	})
}

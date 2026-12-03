package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0338 (ValueSourceDone, ValueSourceHandSize; SVY-R58, FR-MOD-001):
// a step's number can be what an earlier step of the same resolution did, and
// a discard can take the whole hand. Cards are synthetic. Player 0 is the
// active player and enacts a free Maneuver; while it resolves the Maneuver is
// on the stack, not in the hand.

// dvDiscardHand is "discard your hand".
func dvDiscardHand() ability.Step {
	return ability.Step{Op: ability.OpDiscard, Amount: ability.Value{From: ability.ValueSourceHandSize}}
}

// dvBack is a Value reading what the step k steps before did.
func dvBack(k int) ability.Value {
	return ability.Value{From: ability.ValueSourceDone, Back: k}
}

// dvPlusDone is "chosen allied asset gets +X power until end of turn", X read back k steps.
func dvPlusDone(k int) ability.Step {
	return ability.Step{Op: ability.OpModifyStat, Amount: dvBack(k), Subject: ability.SubjectTarget, Target: 0}
}

func dvScratchDone(k int) ability.Step {
	return ability.Step{Op: ability.OpScratch, Amount: dvBack(k)}
}

func dvAlliedSlot() []ability.Target {
	return []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied}}}
}

// dvScratchCompanies counts p's face-down, Exhausted Scratch Companies in Reserves.
func dvScratchCompanies(p *Player) int {
	n := 0
	for _, a := range p.Reserves {
		if a.FaceDown && a.Exhausted {
			n++
		}
	}
	return n
}

// dvEnact gives player 0 a free Maneuver with e and enacts it.
func dvEnact(s *Scene, e ability.Effect) *Instance {
	m := s.Give(0, Maneuver("Total War", 0, 0, e))
	s.Do(EnactAction(m))
	return m
}

func TestFR_MOD_001_DiscardHandSizeDiscardsTheWholeHandUnasked(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	hand := s.HandOf(0, 3)
	foeHand := len(s.G.Players[1].Hand)
	s.Script(0)
	s.Script(1)
	dvEnact(s, Steps(dvDiscardHand()))
	p := s.G.Players[0]
	if len(p.Hand) != 0 {
		t.Errorf("discarding the hand empties it: %d cards left (FR-MOD-001)", len(p.Hand))
	}
	for i, c := range hand {
		if !InDiscardPile(p, c) {
			t.Errorf("hand card %d is in its owner's discard pile (FR-MOD-001)", i)
		}
	}
	if n := len(AskedKind(s, 0, DecideHand)); n != 0 {
		t.Errorf("a hand of exactly the number asked is discarded without asking: %d hand decisions (FR-MOD-001)", n)
	}
	if len(s.G.Players[1].Hand) != foeHand {
		t.Errorf("the opponent's hand is unchanged: %d -> %d (FR-MOD-001)", foeHand, len(s.G.Players[1].Hand))
	}
}

func TestFR_MOD_001_DiscardHandSizeWithAnEmptyHandDiscardsNothing(t *testing.T) {
	// Covers: FR-MOD-001, FR-MNV-001
	s := NewScene(t)
	s.HandOf(0, 0)
	p := s.G.Players[0]
	deck := len(p.Deck)
	m := dvEnact(s, Steps(dvDiscardHand(), ability.Step{Op: ability.OpDraw, Amount: dvBack(1)}))
	if len(p.Hand) != 0 || len(p.Deck) != deck {
		t.Errorf("an empty hand discards nothing, so nothing is drawn: hand %d (want 0), deck %d -> %d (FR-MOD-001)", len(p.Hand), deck, len(p.Deck))
	}
	if len(p.Discard) != 1 || !InDiscardPile(p, m) {
		t.Errorf("only the resolved Maneuver is in the discard pile: %v (FR-MNV-001)", DiscardNames(p))
	}
}

func TestFR_LAY_001_DoneValueAddsThatMuchPower(t *testing.T) {
	// Covers: FR-LAY-001, FR-LAY-003, SVY-R58
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
	s.HandOf(0, 3)
	ChooseAsset(s, u)
	dvEnact(s, ability.Effect{Targets: dvAlliedSlot(), Steps: []ability.Step{dvDiscardHand(), dvPlusDone(1)}})
	s.WantPower(u, 5, "the three cards discarded are added to its power 2, not set")
	s.EndTurn()
	s.WantPower(u, 2, "until end of turn expires in Sub-Phase 4c (FR-LAY-003)")
}

func TestFR_KWD_002m_DoneValueReadsTheStepItNamesBack(t *testing.T) {
	// Covers: FR-KWD-002m, FR-ZON-005
	for _, c := range []struct{ back, want int }{{2, 2}, {1, 1}} {
		s := NewScene(t)
		u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
		s.HandOf(0, 2)
		tops := s.OnTop(0, Vanilla("Top 1", "Top 2", "Top 3")...)
		p := s.G.Players[0]
		deck, before := len(p.Deck), dvScratchCompanies(p)
		ChooseAsset(s, u)
		dvEnact(s, ability.Effect{Targets: dvAlliedSlot(), Steps: []ability.Step{dvDiscardHand(), dvPlusDone(1), dvScratchDone(c.back)}})
		if got := dvScratchCompanies(p) - before; got != c.want {
			t.Errorf("Back %d: %d new face-down Exhausted Scratch Companies, want %d (the step Back names did that many) (FR-KWD-002m, FR-ZON-005)", c.back, got, c.want)
		}
		if got := deck - len(p.Deck); got != c.want {
			t.Errorf("Back %d: the deck lost %d cards, want %d (FR-KWD-002m)", c.back, got, c.want)
		}
		for i := 0; i < c.want; i++ {
			if !Scratched(p, tops[i]) {
				t.Errorf("Back %d: top card %d became a Scratch Company (FR-KWD-002m)", c.back, i)
			}
		}
	}
}

func TestFR_MNV_001_DoneValueOfASkippedStepIsZero(t *testing.T) {
	// Covers: FR-MNV-001
	draw := ability.Step{Op: ability.OpDraw, Amount: ability.Value{N: 2}, IfHandEmpty: true}
	e := Steps(draw, dvScratchDone(1))

	s := NewScene(t)
	s.HandOf(0, 1)
	p := s.G.Players[0]
	before := dvScratchCompanies(p)
	dvEnact(s, e)
	if len(p.Hand) != 1 || dvScratchCompanies(p) != before {
		t.Errorf("the draw is skipped with a card in hand, so it did nothing and nothing is scratched: hand %d (want 1), new Scratch Companies %d (want 0) (FR-MNV-001)", len(p.Hand), dvScratchCompanies(p)-before)
	}

	s = NewScene(t)
	s.HandOf(0, 0)
	p = s.G.Players[0]
	before = dvScratchCompanies(p)
	dvEnact(s, e)
	if len(p.Hand) != 2 || dvScratchCompanies(p)-before != 2 {
		t.Errorf("with an empty hand the draw draws two and the scratch reads 2: hand %d (want 2), new Scratch Companies %d (want 2) (FR-MNV-001)", len(p.Hand), dvScratchCompanies(p)-before)
	}
}

func TestFR_TGT_003_DoneValueStillCountsWhenTheTargetIsGone(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
	hand := s.HandOf(0, 2)
	s.AtPlace(func(e Event) bool { return e.Card == "Total War" }, func() { s.Fx.Remove(u) })
	p := s.G.Players[0]
	before := dvScratchCompanies(p)
	ChooseAsset(s, u)
	m := dvEnact(s, ability.Effect{Targets: dvAlliedSlot(), Steps: []ability.Step{dvDiscardHand(), dvPlusDone(1), dvScratchDone(2)}})
	if s.Alive(u) {
		t.Fatalf("setup: the target should have left the battlefield at the Maneuver's placement")
	}
	if len(p.Hand) != 0 || !InDiscardPile(p, hand[0]) || !InDiscardPile(p, hand[1]) {
		t.Errorf("the other clauses still resolve: the hand is discarded (FR-TGT-003)")
	}
	if got := dvScratchCompanies(p) - before; got != 2 {
		t.Errorf("%d new Scratch Companies, want 2: the discard count still stands (FR-TGT-003)", got)
	}
	if n := len(EffectEvents(s.G, 0, EventPower)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d power events, want 0 (FR-TGT-003)", n)
	}
	if !InDiscardPile(p, m) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

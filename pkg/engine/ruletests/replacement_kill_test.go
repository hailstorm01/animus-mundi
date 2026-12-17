package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for kill steps going through destruction replacement (T-0097, board
// directive #73 part 2; T-0101, directive #74): FR-REP-001 (inline
// substitution, SVY-R15 a replaced action still counts as done, SVY-R20 to
// SVY-R22 fixed order), FR-LAY-002 (nothing is swept while an item resolves)
// and SVY-R21: a replacement sees every death of one kill step, and a source
// left lethal is destroyed at the sweep after the item.
//
// Cards are synthetic and reuse replacement_test.go's guardians. A "killer"
// unit's deploy trigger runs the given steps.

func TestFR_REP_001_ReplacedKillReturnsTheUnitToItsOwnersHand(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, GuardianStructure(3))
	deathDraw := Mortal("Martyr", 1, 1, KilledTrigger(DrawN(1)))
	u := s.Put(0, ZoneReserves, deathDraw)
	deck := len(s.G.Players[0].Deck)
	s.Killer(0, KillStep(OtherAlliedUnits))
	if s.Alive(u) {
		t.Errorf("the replaced unit should have left the battlefield (FR-REP-001)")
	}
	if !InHand(s.G.Players[0], u.Inst) {
		t.Errorf("a unit whose kill is replaced is returned to its owner's hand (FR-REP-001)")
	}
	if InDiscardPile(s.G.Players[0], u.Inst) {
		t.Errorf("a replaced kill does not put the unit into the discard pile (FR-REP-001)")
	}
	s.WantDamage(src, 1)
	WantReplaced(t, s, u)
	if EventSeq(s, "leave", u.ID) == 0 {
		t.Errorf("returning the unit to hand logs a leave event for it (FR-REP-001)")
	}
	if n := EventSeq(s, "destroy", u.ID); n != 0 {
		t.Errorf("the replaced destruction never occurs, so no destroy event for the unit (FR-REP-001), got seq %d", n)
	}
	if got := len(s.G.Players[0].Deck); got != deck {
		t.Errorf("the replaced event never occurs, so the unit's death trigger does not fire (no draw): deck %d -> %d (FR-REP-001)", deck, got)
	}
}

func TestFR_REP_001_ReplacedKillStillCountsAsDone(t *testing.T) {
	// Covers: SVY-R15. The Infested Apostle example: the kill is replaced, but
	// the player carried it out, so "if you do" runs.
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, GuardianStructure(3))
	u := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	deck := len(s.G.Players[0].Deck)
	draw := DrawN(1)
	draw.IfDone = true
	s.Killer(0, KillStep(OtherAlliedUnits), draw)
	if s.Alive(u) || !InHand(s.G.Players[0], u.Inst) {
		t.Fatalf("precondition: the unit's kill is replaced and it is in its owner's hand")
	}
	if got := len(s.G.Players[0].Deck); got != deck-1 {
		t.Errorf("a replaced kill still counts as done, so the \"if you do\" draw runs: deck %d -> %d, want %d (SVY-R15, FR-REP-001)", deck, got, deck-1)
	}
}

func TestFR_REP_001_OneKillStepsDeathsAreAllReplaced(t *testing.T) {
	// SVY-R21. The source has 1 Health: the first byproduct leaves
	// it lethal, but nothing is swept while the item resolves, so it still
	// replaces the second kill, and is destroyed at the sweep after the item.
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, GuardianStructure(1))
	a := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Killer(0, KillStep(OtherAlliedUnits))
	WantReplaced(t, s, a, b)
	for _, u := range []*Asset{a, b} {
		if s.Alive(u) || !InHand(s.G.Players[0], u.Inst) || InDiscardPile(s.G.Players[0], u.Inst) {
			t.Errorf("%s is replaced and returns to hand although the source is lethal after the first kill (SVY-R21)", u)
		}
	}
	if s.Alive(src) || !InDiscardPile(s.G.Players[0], src.Inst) {
		t.Errorf("the lethal source is destroyed at the sweep after the item (SVY-R21, FR-LAY-002)")
	}
	last := max(EventSeq(s, "leave", a.ID), EventSeq(s, "leave", b.ID))
	if d := EventSeq(s, "destroy", src.ID); d == 0 || d < last {
		t.Errorf("the source is destroyed (seq %d) only after both replaced kills (last leave seq %d) (SVY-R21)", d, last)
	}
}

func TestFR_REP_001_KillStepDestroysWhatNoReplacementAppliesTo(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, GuardianStructure(3))
	ally := s.Put(0, ZoneReserves, Unit("Ally", 1, 1, ability.Keywords{}))
	foe := s.Put(1, ZoneReserves, Mortal("Foe", 1, 1, KilledTrigger(DrawN(1))))
	foeDeck := len(s.G.Players[1].Deck)
	s.Killer(0, KillStep(ability.Filter{Kinds: ability.KindUnit, Other: true}))
	if s.Alive(ally) || !InHand(s.G.Players[0], ally.Inst) {
		t.Errorf("the allied unit's kill is replaced and it returns to hand (FR-REP-001)")
	}
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("an opposing unit is outside the allied filter, so the kill destroys it into the discard pile (FR-REP-001)")
	}
	WantReplaced(t, s, ally)
	if got := len(s.G.Players[1].Deck); got != foeDeck-1 {
		t.Errorf("the destroyed opposing unit's death trigger fires (draw 1): deck %d -> %d (FR-REP-001)", foeDeck, got)
	}
}

func TestFR_REP_001_SourceKilledByTheSameStepReplacesTheOthersFirst(t *testing.T) {
	// SVY-R21: the source is killed in the same moment as the
	// units it protects, yet it replaces their deaths, then is destroyed.
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, GuardianUnit(3))
	a := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Killer(0, KillStep(ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}))
	WantReplaced(t, s, a, b)
	for _, u := range []*Asset{a, b} {
		if s.Alive(u) || !InHand(s.G.Players[0], u.Inst) {
			t.Errorf("%s is replaced and returns to hand though the source is killed by the same step (SVY-R21)", u)
		}
	}
	if s.Alive(src) || !InDiscardPile(s.G.Players[0], src.Inst) {
		t.Errorf("the source, killed by the same step, is destroyed (FR-REP-001)")
	}
	last := max(EventSeq(s, "leave", a.ID), EventSeq(s, "leave", b.ID))
	if d := EventSeq(s, "destroy", src.ID); d == 0 || d < last {
		t.Errorf("the source is destroyed (seq %d) after both replaced kills (last leave seq %d) (SVY-R21)", d, last)
	}
}

func TestFR_REP_001_ReplacedKillsAreNotOrderedByThePlayer(t *testing.T) {
	// SVY-R20, SVY-R21. Player 0's scripted order answer would reverse the kills;
	// it is never asked for, and both kills are replaced oldest first.
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, GuardianStructure(3))
	a := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{1, 0}})
	s.Killer(0, KillStep(OtherAlliedUnits))
	WantReplaced(t, s, a, b)
	NoOrderAsked(t, s, 0)
}

func TestFR_REP_001_KillStepAsksForEachKill(t *testing.T) {
	// SVY-R21, SVY-R23: a kill step's replaced deaths are each a choice.
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, GuardianStructure(4))
	b := s.Put(0, ZoneMainTheater, GuardianStructure(4))
	u1 := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	u2 := s.Put(0, ZoneReserves, Unit("Victim", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}}, Answer{Picks: []int{1}})
	s.Killer(0, KillStep(OtherAlliedUnits))
	asks := ReplacementAsks(s, 0)
	if len(asks) != 2 {
		t.Fatalf("player 0 was asked %d replacement questions, want 2, one per kill (SVY-R21, SVY-R23)", len(asks))
	}
	for _, d := range asks {
		WantOffered(t, d, a.ID, b.ID)
	}
	WantReplaced(t, s, u1, u2)
	for _, u := range []*Asset{u1, u2} {
		if s.Alive(u) || !InHand(s.G.Players[0], u.Inst) || InDiscardPile(s.G.Players[0], u.Inst) {
			t.Errorf("%s's kill is replaced and it returns to hand (FR-REP-001)", u)
		}
	}
}

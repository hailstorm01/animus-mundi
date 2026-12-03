package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0244: Drifting Concept (FR-MOD-001 §1, §3, §6; SVY-R16, SVY-R50;
// board directive #156; FR-KWD-002g).

// dcScene gives player 1 a hand of the named vanilla cards (the last is the
// most recently added) and empties player 0's hand. Player 0 has the pool to
// deploy Drifting Concept.
func dcScene(t *testing.T, names ...string) (*Scene, []*Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	s.G.Players[1].Hand = nil
	s.SetPool(0, 5, 5)
	var insts []*Instance
	for _, c := range Vanilla(names...) {
		insts = append(insts, s.Give(1, c))
	}
	return s, insts
}

// dcDeploy has player 0 deploy the real Drifting Concept from hand.
func dcDeploy(s *Scene) {
	s.T.Helper()
	s.DeployFromHand(0, s.Card("Drifting Concept"))
}

// dcWantDiscarded checks that want, and only want, left player 1's hand for the
// top of player 1's discard pile, and that player 0's discard pile is unchanged.
func dcWantDiscarded(t *testing.T, s *Scene, all []*Instance, want *Instance, why string) {
	t.Helper()
	p1 := s.G.Players[1]
	if n := len(p1.Discard); n != 1 || p1.Discard[n-1] != want {
		t.Errorf("%s: the card is on top of player 1's discard pile, got %v", why, DiscardNames(p1))
	}
	if InHand(p1, want) {
		t.Errorf("%s: the card has left player 1's hand", why)
	}
	if len(p1.Hand) != len(all)-1 {
		t.Errorf("%s: player 1's hand has %d cards, want %d", why, len(p1.Hand), len(all)-1)
	}
	if len(s.G.Players[0].Discard) != 0 {
		t.Errorf("%s: player 0's discard pile is unchanged, got %v", why, DiscardNames(s.G.Players[0]))
	}
	if len(s.G.Players[0].Hand) != 0 {
		t.Errorf("%s: player 0's hand is unchanged (empty), got %d cards", why, len(s.G.Players[0].Hand))
	}
}

func TestCard_DriftingConcept_ControllerChoosesFromOpponentsHand(t *testing.T) {
	// Covers: FR-MOD-001
	s, insts := dcScene(t, "A", "B", "C")
	s.Script(0, Answer{Picks: []int{1}})
	s.Script(1)
	dcDeploy(s)
	if len(s.Asked(1)) != 0 {
		t.Errorf("the hand's owner is asked nothing: the controller chooses, got %d decisions (FR-MOD-001 §3)", len(s.Asked(1)))
	}
	hands := AskedKind(s, 0, DecideHand)
	if len(s.Asked(0)) != 1 || len(hands) != 1 {
		t.Fatalf("player 0 is asked exactly one Hand decision, got %d decisions, %d Hand (FR-MOD-001 §3)", len(s.Asked(0)), len(hands))
	}
	d := hands[0]
	if !d.Hidden {
		t.Errorf("choosing from an opponent's hand is an inspection: Hidden must be true (FR-MOD-001 §1, §3)")
	}
	if len(d.Options) != 3 {
		t.Fatalf("options are exactly player 1's 3 cards, got %d", len(d.Options))
	}
	for i, o := range d.Options {
		if o.Ref != insts[i].ID {
			t.Errorf("option %d refers to instance %d, want player 1's card %d", i, o.Ref, insts[i].ID)
		}
	}
	dcWantDiscarded(t, s, insts, insts[1], "the picked middle card B")
}

func TestCard_DriftingConcept_TimeoutDiscardsMostRecentlyAdded(t *testing.T) {
	// Covers: FR-MOD-001
	s, insts := dcScene(t, "A", "B", "C")
	s.Script(0, Answer{Timeout: true})
	s.Script(1)
	dcDeploy(s)
	dcWantDiscarded(t, s, insts, insts[2], "a timeout takes the card most recently added to the opponent's hand, C (FR-MOD-001 §6, SVY-R50)")
}

func TestCard_DriftingConcept_OneCardIsStillAsked(t *testing.T) {
	// Covers: FR-MOD-001
	s, insts := dcScene(t, "A")
	s.Script(0, Answer{Picks: []int{0}})
	s.Script(1)
	dcDeploy(s)
	hands := AskedKind(s, 0, DecideHand)
	if len(hands) != 1 {
		t.Fatalf("an inspection of a one-card opponent hand is still asked, got %d Hand decisions (FR-MOD-001 §1, §3)", len(hands))
	}
	if len(hands[0].Options) != 1 {
		t.Errorf("the decision has one option, got %d (FR-MOD-001 §1)", len(hands[0].Options))
	}
	dcWantDiscarded(t, s, insts, insts[0], "the only card")
}

func TestCard_DriftingConcept_EmptyHandAsksNothing(t *testing.T) {
	// Covers: FR-MOD-001
	s, _ := dcScene(t)
	s.Script(0)
	s.Script(1)
	dcDeploy(s)
	if n := len(AskedKind(s, 0, DecideHand)) + len(AskedKind(s, 1, DecideHand)); n != 0 {
		t.Errorf("an empty hand asks no one a Hand decision, got %d (FR-MOD-001)", n)
	}
	if len(s.G.Players[1].Discard) != 0 || len(s.G.Players[0].Discard) != 0 {
		t.Errorf("no discard pile changes, got %v and %v", DiscardNames(s.G.Players[0]), DiscardNames(s.G.Players[1]))
	}
}

func TestCard_DriftingConcept_IsEthereal(t *testing.T) {
	// Covers: FR-KWD-002g
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 2, ability.Keywords{}))
	ghost := s.Put(1, ZoneMainTheater, s.Card("Drifting Concept"))
	s.Reject(s.Attack(att, ghost))
	s.Do(s.Attack(att, s.G.Players[1].HQ))
}

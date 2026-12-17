package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0335 (FR-TRN-003a, FR-ACT-001, FR-ACT-002, FR-MOD-001, FR-TRN-003;
// SVY-R4, SVY-R16, SVY-R36): the mandatory discard cost "Discard a card"
// (CostDiscard with UpTo 0). It discards exactly one card of the payer's choice
// from their own hand, can't be declined, and an empty hand can't pay it.
// Cards are synthetic. Player 0 is the active player.

var mandDiscard = []ability.Cost{{Kind: ability.CostDiscard}}

// mandScene is a scene with an Engine in player 0's Main Theater whose only
// ability costs "Discard a card" and deals 1 damage to the opposing
// Headquarters, and player 0's hand holding n vanilla cards A, B, ... in order.
func mandScene(t *testing.T, n int) (*Scene, *Asset, []*Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	a := s.Put(0, ZoneMainTheater, ActivatedUnit("Engine", nil, ActivatedAbility(mandDiscard, DamageOpposingHQ(1))))
	var hand []*Instance
	for i := 0; i < n; i++ {
		hand = append(hand, s.Give(0, Unit(string(rune('A'+i)), 1, 1, ability.Keywords{})))
	}
	return s, a, hand
}

func handDiscardSeq(s *Scene, inst *Instance) int {
	for _, e := range s.G.Log {
		if e.Kind == EventDiscard && e.Inst == inst.ID {
			return e.Seq
		}
	}
	return 0
}

func TestFR_TRN_003a_MandatoryDiscardCostDiscardsOneChosenCard(t *testing.T) {
	s, a, h := mandScene(t, 3)
	p := s.G.Players[0]
	s.Script(0, Answer{Picks: []int{1}})
	s.Do(Activate(a, 0))
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideHand {
		t.Fatalf("a mandatory discard cost asks one hand decision, got %d decisions (FR-TRN-003a)", len(asks))
	}
	d := asks[0]
	if d.Min != 1 || d.Max != 1 || len(d.Options) != 3 {
		t.Errorf("the decision picks exactly one of the three cards: Min %d Max %d options %d (FR-TRN-003a)", d.Min, d.Max, len(d.Options))
	}
	for i, o := range d.Options {
		if i < len(h) && o.Ref != h[i].ID {
			t.Errorf("option %d is not hand card %d (FR-MOD-001)", i, i)
		}
	}
	if !InDiscardPile(p, h[1]) || !InHand(p, h[0]) || !InHand(p, h[2]) {
		t.Errorf("the chosen second card is discarded and the other two stay in hand (FR-TRN-003a)")
	}
	if got := PingCount(s); got != 1 {
		t.Fatalf("the ability resolved: %d damage events, want 1 (FR-ACT-001)", got)
	}
	var dmg int
	for _, e := range s.G.Log {
		if e.Kind == EventDamage && e.Target == s.G.Players[1].HQ.ID && e.Amount == 1 {
			dmg = e.Seq
		}
	}
	if ds := handDiscardSeq(s, h[1]); ds == 0 || ds > dmg {
		t.Errorf("a discard event (seq %d) is logged before the ability's damage (seq %d) (FR-TRN-003a)", ds, dmg)
	}
}

func TestFR_ACT_001_MandatoryDiscardCostNeedsACardInHand(t *testing.T) {
	// Covers: FR-ACT-002, SVY-R36
	s, a, _ := mandScene(t, 0)
	p := s.G.Players[0]
	if OffersActivate(s.G, a, 0) {
		t.Errorf("with an empty hand the ability is not offered: it can't pay its discard (FR-ACT-002)")
	}
	if _, _, ok := s.G.ActivatedCost(a, 0); ok {
		t.Errorf("ActivatedCost reports ok with an empty hand, want false (FR-ACT-001)")
	}
	logLen := len(s.G.Log)
	s.Reject(Activate(a, 0))
	if len(p.Hand) != 0 || len(p.Discard) != 0 || len(s.G.Log) != logLen || PingCount(s) != 0 || len(s.G.Stack) != 0 {
		t.Errorf("a refused activation changes nothing (SVY-R36)")
	}
	s.Give(0, Unit("A", 1, 1, ability.Keywords{}))
	if !OffersActivate(s.G, a, 0) {
		t.Errorf("with a card in hand the ability is offered (FR-ACT-002)")
	}
	if _, _, ok := s.G.ActivatedCost(a, 0); !ok {
		t.Errorf("ActivatedCost reports ok false with a card in hand, want true (FR-ACT-001)")
	}
}

func TestFR_MOD_001_MandatoryDiscardCostTakesTheOnlyCardUnasked(t *testing.T) {
	// Covers: SVY-R16
	s, a, h := mandScene(t, 1)
	p := s.G.Players[0]
	s.Script(0)
	s.Do(Activate(a, 0))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("choosing from a hand of one card asks nothing, asked %d (FR-MOD-001, SVY-R16)", n)
	}
	if !InDiscardPile(p, h[0]) || len(p.Hand) != 0 {
		t.Errorf("the only card is discarded (FR-TRN-003a)")
	}
}

func TestFR_MOD_001_MandatoryDiscardCostTimeoutDiscardsTheNewestCard(t *testing.T) {
	// Covers: SVY-R16
	s, a, h := mandScene(t, 2)
	p := s.G.Players[0]
	s.Script(0, Answer{Timeout: true})
	s.Do(Activate(a, 0))
	if !InDiscardPile(p, h[1]) {
		t.Errorf("a timed-out hand choice discards the card most recently added, B (FR-MOD-001 sec. 6, SVY-R16)")
	}
	if !InHand(p, h[0]) {
		t.Errorf("the older card A stays in hand; a mandatory discard doesn't take none on a timeout (FR-MOD-001 sec. 6)")
	}
}

func TestFR_TRN_003a_MandatoryDiscardCostIsChosenBeforeTheTargets(t *testing.T) {
	// Covers: SVY-R4
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	act := ability.Activated{
		Costs: mandDiscard,
		Effect: ability.Effect{
			Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
			Steps:   []ability.Step{{Op: ability.OpAddArmor, Amount: ability.Value{N: 1}, Subject: ability.SubjectTarget, Target: 0}},
		},
	}
	a := s.Put(0, ZoneMainTheater, ActivatedUnit("Engine", nil, act))
	s.Put(0, ZoneMainTheater, Unit("Other", 1, 5, ability.Keywords{}))
	s.Give(0, Unit("A", 1, 1, ability.Keywords{}))
	s.Give(0, Unit("B", 1, 1, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}}, Answer{Picks: []int{0}})
	s.Do(Activate(a, 0))
	asks := s.Asked(0)
	if len(asks) != 2 || asks[0].Kind != DecideHand || asks[1].Kind != DecideTarget {
		t.Fatalf("the discard is chosen before the targets: want [hand, target], got %d decisions (FR-TRN-003a, SVY-R4)", len(asks))
	}
}

func TestFR_TRN_003_ManeuverCantPayItsOwnMandatoryDiscard(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	p.Hand = nil
	c := Maneuver("Tithe", 0, 0, Steps(DamageOpposingHQ(1)))
	c.Ability.ExtraCosts = mandDiscard
	m := s.Give(0, c)
	if OffersEnact(s.G, m) {
		t.Errorf("a Maneuver alone in hand is not offered: it is on the stack when its discard is paid, so it can't discard itself (FR-TRN-003)")
	}
	other := s.Give(0, Unit("A", 1, 1, ability.Keywords{}))
	if !OffersEnact(s.G, m) {
		t.Fatalf("with one other card in hand the Maneuver is offered (FR-TRN-003a)")
	}
	s.Script(0)
	s.Do(EnactAction(m))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the only other card is discarded unasked, asked %d (SVY-R16)", n)
	}
	if !InDiscardPile(p, other) {
		t.Errorf("the other card is discarded as the cost (FR-TRN-003a)")
	}
	if got := PingCount(s); got != 1 {
		t.Errorf("the Maneuver resolved: %d damage events, want 1 (FR-TRN-003a)", got)
	}
}

func TestFR_TRN_003a_UpToDiscardCostStillPaysWithNone(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	a := s.Put(0, ZoneMainTheater, ActivatedUnit("Engine", nil,
		ActivatedAbility([]ability.Cost{{Kind: ability.CostDiscard, UpTo: 1}}, DamageOpposingHQ(1))))
	if !OffersActivate(s.G, a, 0) {
		t.Fatalf("an up-to-1 discard cost is payable with an empty hand (FR-TRN-003a, SVY-R36)")
	}
	if _, _, ok := s.G.ActivatedCost(a, 0); !ok {
		t.Errorf("ActivatedCost reports ok false for an up-to discard cost, want true (FR-ACT-001)")
	}
	s.Script(0)
	s.Do(Activate(a, 0))
	if got := PingCount(s); got != 1 {
		t.Errorf("the ability resolved with nothing discarded: %d damage events, want 1 (FR-TRN-003a)", got)
	}
}

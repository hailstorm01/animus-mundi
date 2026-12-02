package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for Enclave (T-0335), from data/cards/units-and-structures-HQ.csv.
//
// Enclave: "Discard a card, exhaust: Regroup up to 2 chosen allied units."
// Headquarters, Concordia. Player 0 is the active player and owns Enclave.

// enclaveScene is a scene with Enclave as player 0's Headquarters (Readied),
// an empty hand for player 0, and a real Headquarters for player 1.
func enclaveScene(t *testing.T) (*scene, *Asset) {
	t.Helper()
	s := hqScene(t, "Enclave", rager)
	s.g.Players[0].Hand = nil
	return s, s.g.Players[0].HQ
}

func enclaveCard(s *scene, name string) *Instance {
	return s.give(0, unit(name, 1, 1, ability.Keywords{}))
}

// pickAllTargets answers a hand question with the first option and a target
// question with every option.
func pickAllTargets(s *scene) {
	s.byKind(0, func(d Decision) Answer {
		switch d.Kind {
		case DecideHand:
			return Answer{Picks: []int{0}}
		case DecideTarget:
			var all []int
			for i := range d.Options {
				all = append(all, i)
			}
			return Answer{Picks: all}
		}
		return Answer{Timeout: true}
	})
}

func TestCard_Enclave_DiscardsExhaustsAndRegroupsTwoChosenAlliedUnits(t *testing.T) {
	// Covers: FR-KWD-002n, FR-TRN-003a
	s, e := enclaveScene(t)
	p := s.g.Players[0]
	a := exhausted(s.put(0, ZoneReserves, unit("A", 1, 5, ability.Keywords{})))
	b := exhausted(s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{})))
	c1 := enclaveCard(s, "C1")
	c2 := enclaveCard(s, "C2")
	s.script(0, Answer{Picks: []int{1}}, Answer{Picks: []int{0, 1}})
	from := len(s.g.Log)
	s.do(activate(e, 0))
	asks := s.asked(0)
	if len(asks) != 2 || asks[0].Kind != DecideHand || asks[1].Kind != DecideTarget {
		t.Fatalf("Enclave asks the hand decision before the target decision, got %d decisions (FR-TRN-003a)", len(asks))
	}
	if a.Exhausted || b.Exhausted {
		t.Errorf("both chosen units are Readied (FR-KWD-002n)")
	}
	if !e.Exhausted {
		t.Errorf("Enclave is Exhausted by its cost (FR-ACT-001)")
	}
	if !inDiscard(p, c2) || !inHand(p, c1) {
		t.Errorf("the chosen card C2 is discarded and C1 stays in hand (FR-TRN-003a)")
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 2 {
		t.Errorf("two ready events, got %d (FR-KWD-002n)", n)
	}
}

func TestCard_Enclave_CantBeActivatedWithAnEmptyHand(t *testing.T) {
	// Covers: FR-ACT-002
	s, e := enclaveScene(t)
	exhausted(s.put(0, ZoneMainTheater, unit("A", 1, 5, ability.Keywords{})))
	if offersActivate(s.g, e, 0) {
		t.Errorf("Enclave is not offered with no card in hand: its discard can't be paid (FR-ACT-002)")
	}
}

func TestCard_Enclave_CantBeActivatedWhileExhausted(t *testing.T) {
	// Covers: FR-ACT-002
	s, e := enclaveScene(t)
	e.Exhausted = true
	enclaveCard(s, "C1")
	if offersActivate(s.g, e, 0) {
		t.Errorf("an Exhausted Enclave is not offered: its exhaust cost can't be paid (FR-ACT-002)")
	}
}

func TestCard_Enclave_MayBeActivatedWithNoUnitToChoose(t *testing.T) {
	// Covers: SVY-R36, SVY-R11
	s, e := enclaveScene(t)
	p := s.g.Players[0]
	c := enclaveCard(s, "C1")
	if !offersActivate(s.g, e, 0) {
		t.Fatalf("Enclave is offered with no allied unit: an up-to slot never stops an ability (SVY-R36)")
	}
	s.script(0)
	from := len(s.g.Log)
	s.do(activate(e, 0))
	if !inDiscard(p, c) || !e.Exhausted {
		t.Errorf("the costs are paid: the card is discarded and Enclave is Exhausted (FR-ACT-001)")
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("nothing is readied, got %d ready events (SVY-R11)", n)
	}
}

func TestCard_Enclave_OffersOnlyAlliedUnits(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R57
	s, e := enclaveScene(t)
	enclaveCard(s, "C1")
	u1 := exhausted(s.put(0, ZoneMainTheater, unit("Tired", 1, 5, ability.Keywords{})))
	u2 := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	u3 := exhausted(s.put(0, ZoneReserves, unit("ResTired", 1, 5, ability.Keywords{})))
	u4 := s.put(0, ZoneReserves, unit("ResFresh", 1, 5, ability.Keywords{}))
	sc := s.putScratch(0)
	s.put(0, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	s.put(1, ZoneReserves, unit("FoeRes", 1, 5, ability.Keywords{}))
	s.script(0, Answer{Picks: []int{}})
	s.do(activate(e, 0))
	wantOptions(t, targetAsk(t, s), "Enclave's targets: every allied unit in both zones, Readied or not, and no structure, HQ or opposing unit", u1, u2, u3, u4, sc)
}

func TestCard_Enclave_ChosenReadiedUnitStaysReadied(t *testing.T) {
	// Covers: SVY-R57
	s, e := enclaveScene(t)
	enclaveCard(s, "C1")
	ready := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	tired := exhausted(s.put(0, ZoneMainTheater, unit("Tired", 1, 5, ability.Keywords{})))
	pickAllTargets(s)
	from := len(s.g.Log)
	s.do(activate(e, 0))
	if ready.Exhausted || tired.Exhausted {
		t.Errorf("the Readied unit stays Readied and the Exhausted one is Readied (FR-KWD-002n, SVY-R57)")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 || evs[0].Target != tired.ID {
		t.Errorf("only the Exhausted unit logs a ready event, got %+v (SVY-R57)", evs)
	}
}

func TestCard_Enclave_UpToTwoMeansTwoDistinctUnits(t *testing.T) {
	// Covers: SVY-R11
	s, e := enclaveScene(t)
	enclaveCard(s, "C1")
	exhausted(s.put(0, ZoneMainTheater, unit("A", 1, 5, ability.Keywords{})))
	exhausted(s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{})))
	exhausted(s.put(0, ZoneReserves, unit("C", 1, 5, ability.Keywords{})))
	s.script(0, Answer{Picks: []int{}})
	s.do(activate(e, 0))
	d := targetAsk(t, s)
	if d.Min != 0 || d.Max != 2 {
		t.Errorf("the target decision picks up to 2: Min %d Max %d, want 0 and 2 (SVY-R11)", d.Min, d.Max)
	}
}

func TestCard_Enclave_CostDiscardTriggerResolvesBeforeTheRegroup(t *testing.T) {
	// Covers: FR-TRN-003a, FR-TRG-002
	s, e := enclaveScene(t)
	rem := s.give(0, s.card("Eerie Remnant"))
	u := exhausted(s.put(0, ZoneMainTheater, unit("Tired", 1, 5, ability.Keywords{})))
	remnantChooser(s, 0, nil, yes, u)
	s.script(1)
	from := len(s.g.Log)
	s.do(activate(e, 0))
	if !remnantExhaustedInReserves(s, 0, rem) {
		t.Fatalf("Remnant discarded to Enclave's cost fires its trigger and is deployed Exhausted (FR-TRN-003a, FR-ZON-004)")
	}
	if u.Exhausted {
		t.Fatalf("Enclave readied its chosen unit (FR-KWD-002n)")
	}
	var deploy, ready int
	for _, ev := range s.g.Log[from:] {
		switch {
		case ev.Kind == EventDeploy && ev.Inst == rem.ID && deploy == 0:
			deploy = ev.Seq
		case ev.Kind == EventReady && ev.Target == u.ID && ready == 0:
			ready = ev.Seq
		}
	}
	if deploy == 0 || ready == 0 || deploy > ready {
		t.Errorf("the discard trigger's deploy (seq %d) is logged before Enclave's ready (seq %d): triggers paid for go above the ability (FR-TRN-003a)", deploy, ready)
	}
}

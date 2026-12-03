package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0123 (FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-KWD-002h,
// FR-REP-001): the Path Maneuver Devilhorn Sanction, loaded from data/cards.
// Player 0 enacts; player 1 is the opponent.
//
// Devilhorn Sanction: "Kill chosen opposing unit." Cost 3 Tactics.

func TestCard_DevilhornSanction_KillsChosenOpposingUnit(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	other := s.Put(1, ZoneMainTheater, Unit("Other", 1, 3, ability.Keywords{}))
	inst := EnactFor(s, "Devilhorn Sanction")
	ChooseAsset(s, foe)
	s.Do(EnactAction(inst))
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], foe.Inst) {
		t.Errorf("the chosen opposing unit is killed and goes to its owner's discard pile (FR-MNV-001)")
	}
	if !s.Alive(other) {
		t.Errorf("the unchosen opposing unit survives (FR-TGT-001)")
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_DevilhornSanction_KillsInReservesAndFaceDown(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	res := s.Put(1, ZoneReserves, Unit("Reserve", 1, 3, ability.Keywords{}))
	ChooseAsset(s, res)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	if s.Alive(res) || !InDiscardPile(s.G.Players[1], res.Inst) {
		t.Errorf("an opposing unit in Reserves can be chosen and is killed (FR-TGT-001)")
	}

	s = NewScene(t)
	sc := s.PutScratch(1)
	ChooseAsset(s, sc)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	if s.Alive(sc) || !InDiscardPile(s.G.Players[1], sc.Inst) {
		t.Errorf("an opposing face-down Scratch Company is a unit: it is killed and goes to its owner's discard pile (FR-TGT-001, FR-ZON-005)")
	}
}

func TestCard_DevilhornSanction_IgnoresHealthAndArmor(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	tank := s.Put(1, ZoneMainTheater, Unit("Tank", 1, 30, ability.Keywords{Armor: 9}))
	ChooseAsset(s, tank)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	if s.Alive(tank) {
		t.Errorf("a kill destroys the unit at once whatever its Health and Armor (FR-MNV-001)")
	}
	if n := DamageEventsOn(s, tank); n != 0 {
		t.Errorf("a kill is not damage: %d damage events on the target, want 0", n)
	}
}

func TestCard_DevilhornSanction_OnlyOpposingUnitsAreOffered(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
	st := s.Put(1, ZoneMainTheater, Structure("EWall", 0, 3, ability.Keywords{}))
	u1 := s.Put(1, ZoneMainTheater, Unit("E1", 1, 3, ability.Keywords{}))
	u2 := s.Put(1, ZoneReserves, Unit("E2", 1, 3, ability.Keywords{}))
	ChooseAsset(s, u1)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	got := TargetOffers(s)
	if len(got) != 2 || !got[u1.ID] || !got[u2.ID] {
		t.Errorf("exactly the two opposing units are offered, got refs %v (FR-TGT-001)", got)
	}
	for _, a := range []*Asset{ally, st, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if got[a.ID] {
			t.Errorf("%s is not an opposing unit and must not be offered (FR-TGT-001)", a)
		}
	}
}

func TestCard_DevilhornSanction_WardUnitCannotBeChosen(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 3, ability.Keywords{Ward: true}))
	plain := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 3, ability.Keywords{}))
	plain2 := s.Put(1, ZoneMainTheater, Unit("Plain2", 1, 3, ability.Keywords{}))
	ChooseAsset(s, plain)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	got := TargetOffers(s)
	if got[ward.ID] || len(got) != 2 || !got[plain.ID] || !got[plain2.ID] {
		t.Errorf("an opposing Ward unit is not offered, only the two plain ones are, got refs %v (FR-KWD-002h)", got)
	}
	if !s.Alive(ward) {
		t.Errorf("the Ward unit survives (FR-KWD-002h)")
	}
}

func TestCard_DevilhornSanction_NotEnactableWithoutLegalTarget(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	cases := []struct {
		name  string
		setup func(s *Scene)
		want  bool
	}{
		{"no opposing unit", func(s *Scene) {}, false},
		{"only an opposing Ward unit", func(s *Scene) {
			s.Put(1, ZoneMainTheater, Unit("Warded", 1, 3, ability.Keywords{Ward: true}))
		}, false},
		{"only allied units and opposing structures", func(s *Scene) {
			s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
			s.Put(1, ZoneMainTheater, Structure("EWall", 0, 3, ability.Keywords{}))
		}, false},
		{"one plain opposing unit", func(s *Scene) {
			s.Put(1, ZoneReserves, Unit("Foe", 1, 3, ability.Keywords{}))
		}, true},
	}
	for _, c := range cases {
		s := NewScene(t)
		c.setup(s)
		inst := EnactFor(s, "Devilhorn Sanction")
		if got := OffersEnact(s.G, inst); got != c.want {
			t.Errorf("%s: Enact offered = %v, want %v (SVY-R29)", c.name, got, c.want)
		}
		if !c.want {
			s.Reject(EnactAction(inst))
			if !InHand(s.G.Players[0], inst) {
				t.Errorf("%s: the card stays in hand (SVY-R29)", c.name)
			}
		}
	}
}

func TestCard_DevilhornSanction_ShiftingImpossibilityReplacesTheKill(t *testing.T) {
	// Covers: FR-REP-001, SVY-R21
	s := NewScene(t)
	si := s.Put(1, ZoneReserves, s.Card("Shifting Impossibility"))
	sc := s.PutScratch(1)
	inst := EnactFor(s, "Devilhorn Sanction")
	ChooseAsset(s, sc)
	s.Do(EnactAction(inst))
	if s.Alive(sc) || !InHand(s.G.Players[1], sc.Inst) || InDiscardPile(s.G.Players[1], sc.Inst) {
		t.Errorf("the kill of the Scratch Company is replaced: it returns to its owner's hand, not the discard pile (FR-REP-001)")
	}
	s.WantDamage(si, 1)
	WantReplaced(t, s, sc)
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver still ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_DevilhornSanction_PaysThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	ChooseAsset(s, foe)
	s.Do(EnactAction(EnactFor(s, "Devilhorn Sanction")))
	if p := s.G.Players[0]; p.Tac != 2 || p.Req != 3 {
		t.Errorf("enacting costs 3 Tactics and no Requisition: pool R%d T%d, want R3 T2 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0125 (FR-MNV-001, FR-MOD-001, FR-WIN-001): the Path Maneuver
// Improvised Orders, loaded from data/cards. Player 0 enacts; player 1 is the
// opponent.
//
// Improvised Orders: "Draw 3 cards, then discard a card." Cost 2 Tactics.

// improvisedScene gives player 0 the named vanilla hand cards (the last is
// most recently added), puts the named vanilla cards on top of player 0's
// deck (the first on top) and gives player 0 the real Improvised Orders. Seat 0
// starts with an empty hand and the given deck only; the deck below the named
// cards is emptied when emptyDeck is set. It returns the scene, the Maneuver
// and the hand and deck instances.
func improvisedScene(t *testing.T, hand, deck []string, emptyDeck bool) (*Scene, *Instance, []*Instance, []*Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	if emptyDeck {
		s.G.Players[0].Deck = nil
	}
	hs := make([]*Instance, len(hand))
	for i, c := range Vanilla(hand...) {
		hs[i] = s.Give(0, c)
	}
	ds := s.OnTop(0, Vanilla(deck...)...)
	return s, EnactFor(s, "Improvised Orders"), hs, ds
}

func TestCard_ImprovisedOrders_DrawsThreeThenDiscardsTheCardPicked(t *testing.T) {
	// Covers: FR-MNV-001, FR-MOD-001
	s, inst, hand, deck := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	s.Script(0, Answer{Picks: []int{0}})
	s.Script(1)
	topBefore := s.G.Players[0].Deck[3]
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideHand {
		t.Fatalf("the controller is asked once, a Hand decision, for the discard: got %d decisions (FR-MOD-001)", len(asks))
	}
	if len(asks[0].Options) != 4 {
		t.Fatalf("the discard is chosen from all 4 cards in hand, the three drawn included: got %d options (FR-MOD-001)", len(asks[0].Options))
	}
	want := []*Instance{hand[0], deck[0], deck[1], deck[2]}
	for i, w := range want {
		if asks[0].Options[i].Ref != w.ID {
			t.Errorf("option %d should be hand card %d (earlier card, then the 3 drawn in order), got ref %d", i, w.ID, asks[0].Options[i].Ref)
		}
	}
	if !InDiscardPile(p, hand[0]) {
		t.Errorf("the picked card is in its owner's discard pile (FR-MNV-001)")
	}
	if len(p.Hand) != 3 || p.Hand[0] != deck[0] || p.Hand[1] != deck[1] || p.Hand[2] != deck[2] {
		t.Errorf("the three drawn cards stay in hand, got %d cards", len(p.Hand))
	}
	if len(p.Deck) == 0 || p.Deck[0] != topBefore {
		t.Errorf("exactly the top 3 cards were drawn (FR-MNV-001)")
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_ImprovisedOrders_MayDiscardACardJustDrawn(t *testing.T) {
	// Covers: FR-MOD-001
	s, inst, hand, deck := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	s.Script(0, Answer{Picks: []int{2}})
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if !InDiscardPile(p, deck[1]) {
		t.Errorf("a card just drawn is a legal discard: the picked D2 is discarded (FR-MOD-001)")
	}
	if len(p.Hand) != 3 || p.Hand[0] != hand[0] || p.Hand[1] != deck[0] || p.Hand[2] != deck[2] {
		t.Errorf("the earlier hand card stays, with D1 and D3, got %d cards", len(p.Hand))
	}
}

func TestCard_ImprovisedOrders_TimeoutDiscardsTheLastCardDrawn(t *testing.T) {
	// Covers: FR-MOD-001
	s, inst, hand, deck := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	s.Script(0, Answer{Timeout: true})
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if !InDiscardPile(p, deck[2]) {
		t.Errorf("a timeout discards the card most recently added to the hand, the third card drawn (FR-MOD-001 §6, SVY-R16)")
	}
	if len(p.Hand) != 3 || p.Hand[0] != hand[0] || p.Hand[1] != deck[0] || p.Hand[2] != deck[1] {
		t.Errorf("hand is the earlier card, D1 and D2 after the timeout discard, got %d cards", len(p.Hand))
	}
}

func TestCard_ImprovisedOrders_ItselfIsNeverOffered(t *testing.T) {
	// Covers: FR-MNV-001
	s, inst, _, _ := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	for _, d := range s.Asked(0) {
		for _, o := range d.Options {
			if o.Ref == inst.ID {
				t.Errorf("the Maneuver is on the Resolution Stack, not in Hand, so it is never offered for the discard (FR-MNV-001)")
			}
		}
	}
	for _, id := range HandDiscards(s) {
		if id == inst.ID {
			t.Errorf("the Maneuver is not the discarded card: its own discard is the end of its resolution (FR-MNV-001)")
		}
	}
	if len(HandDiscards(s)) != 1 {
		t.Errorf("exactly one card is discarded from hand, got %d", len(HandDiscards(s)))
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_ImprovisedOrders_ShortDeckDrawsWhatIsThereThenLoses(t *testing.T) {
	// Covers: FR-WIN-001, FR-MOD-001
	s, inst, _, deck := improvisedScene(t, nil, []string{"D1"}, true)
	s.Script(0)
	s.Script(1)
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the one drawn card is the only card in hand, so it is discarded without asking: asked %d times (FR-MOD-001 §1, SVY-R16)", n)
	}
	if !InDiscardPile(p, deck[0]) || len(p.Hand) != 0 || len(p.Deck) != 0 {
		t.Errorf("the one card in the deck is drawn and then discarded, leaving hand and deck empty (FR-WIN-001)")
	}
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 1 {
		t.Fatalf("player 0 drew from an empty deck and loses at the death sweep after resolving, outcome %+v (FR-WIN-001)", o)
	}
	disc, end := -1, -1
	for _, e := range s.G.Log {
		if e.Kind == EventDiscard && e.Inst == deck[0].ID {
			disc = e.Seq
		}
		if e.Kind == EventMatchEnd {
			end = e.Seq
		}
	}
	if disc < 0 || end < 0 || disc > end {
		t.Errorf("the discard happens before the loss: discard seq %d, match-end seq %d (FR-WIN-001)", disc, end)
	}
}

func TestCard_ImprovisedOrders_OnlyTheControllersHandAndDeckAreUsed(t *testing.T) {
	// Covers: FR-MNV-001
	s, inst, _, _ := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	foe := s.G.Players[1]
	hand, deck, disc := len(foe.Hand), len(foe.Deck), len(foe.Discard)
	s.Script(0, Answer{Picks: []int{0}})
	s.Script(1)
	s.Do(EnactAction(inst))
	if len(foe.Hand) != hand || len(foe.Deck) != deck || len(foe.Discard) != disc {
		t.Errorf("the opponent's hand, deck and discard are unchanged: hand %d->%d deck %d->%d discard %d->%d (FR-MNV-001)",
			hand, len(foe.Hand), deck, len(foe.Deck), disc, len(foe.Discard))
	}
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("the opponent is never asked: asked %d times", n)
	}
}

func TestCard_ImprovisedOrders_PaysTwoTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, inst, _, _ := improvisedScene(t, []string{"A"}, []string{"D1", "D2", "D3"}, false)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with an empty battlefield it is offered: it has no target slot (SVY-R29, FR-MNV-001)")
	}
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if p.Tac != 3 || p.Req != 3 {
		t.Errorf("enacting costs 2 Tactics and no Requisition: pool R%d T%d, want R3 T3 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0133 (FR-MNV-001, FR-TGT-001, FR-TGT-002, FR-KWD-002h,
// FR-ZON-004, FR-ZON-005): the Path Maneuver Tactical Withdrawal, loaded from
// data/cards. Player 0 enacts; player 1 is the opponent.
//
// Tactical Withdrawal: "Return up to one chosen allied unit to its owner's
// hand. Draw a card." Cost 1 Tactics.

func TestCard_TacticalWithdrawal_ReturnsChosenAlliedUnitThenDraws(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001, FR-ZON-004
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
	other := s.Put(0, ZoneMainTheater, Unit("Other", 1, 3, ability.Keywords{}))
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
	inst := EnactFor(s, "Tactical Withdrawal")
	ChooseAsset(s, ally)
	s.Do(EnactAction(inst))
	p := s.G.Players[0]
	if s.Alive(ally) || !InHand(p, ally.Inst) {
		t.Errorf("the chosen allied unit leaves the battlefield and is in its owner's hand (FR-MNV-001, FR-ZON-004)")
	}
	if !s.Alive(other) {
		t.Errorf("the unchosen allied unit stays on the battlefield (FR-TGT-001)")
	}
	if !InHand(p, top) {
		t.Errorf("the top card of the deck is drawn (FR-MNV-001)")
	}
	if n := len(p.Hand); n < 2 || p.Hand[n-2] != ally.Inst || p.Hand[n-1] != top {
		t.Errorf("the unit is returned before the card is drawn: hand %v, want the unit then the drawn card last (FR-MNV-001)", p.Hand)
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_TacticalWithdrawal_ChoosingNoneStillDraws(t *testing.T) {
	// Covers: FR-TGT-002, SVY-R11
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
	s.Script(0, Answer{Picks: []int{}})
	s.Do(EnactAction(EnactFor(s, "Tactical Withdrawal")))
	p := s.G.Players[0]
	if !s.Alive(ally) || InHand(p, ally.Inst) {
		t.Errorf("choosing no unit returns nothing (FR-TGT-002)")
	}
	if !InHand(p, top) {
		t.Errorf("the card is still drawn when no unit is chosen (FR-MNV-001)")
	}
}

func TestCard_TacticalWithdrawal_EnactableWithNoAlliedUnit(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	wall := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 3, ability.Keywords{}))
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))[0]
	inst := EnactFor(s, "Tactical Withdrawal")
	if !OffersEnact(s.G, inst) {
		t.Fatalf("an \"up to\" slot never stops an Enact, even with no allied unit (SVY-R29)")
	}
	s.Script(0)
	s.Do(EnactAction(inst))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal target, so no decision is asked: asked %d times (FR-TGT-002)", n)
	}
	if !s.Alive(foe) || !s.Alive(wall) {
		t.Errorf("nothing leaves the battlefield")
	}
	if !InHand(s.G.Players[0], top) {
		t.Errorf("the card is still drawn (FR-MNV-001)")
	}
}

func TestCard_TacticalWithdrawal_OnlyAlliedUnitsAreOffered(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	u1 := s.Put(0, ZoneReserves, Unit("A1", 1, 3, ability.Keywords{}))
	u2 := s.Put(0, ZoneMainTheater, Unit("A2", 1, 3, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 3, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	ChooseAsset(s, u1)
	s.Do(EnactAction(EnactFor(s, "Tactical Withdrawal")))
	got := TargetOffers(s)
	if len(got) != 2 || !got[u1.ID] || !got[u2.ID] {
		t.Errorf("exactly the two allied units are offered, got refs %v (FR-TGT-001)", got)
	}
	for _, a := range []*Asset{st, foe, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if got[a.ID] {
			t.Errorf("%s is not an allied unit and must not be offered (FR-TGT-001)", a)
		}
	}
}

func TestCard_TacticalWithdrawal_AlliedWardUnitCanBeChosen(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(0, ZoneMainTheater, Unit("Warded", 1, 3, ability.Keywords{Ward: true}))
	ChooseAsset(s, ward)
	s.Do(EnactAction(EnactFor(s, "Tactical Withdrawal")))
	if !TargetOffers(s)[ward.ID] {
		t.Errorf("an allied Ward unit is offered: Ward stops only opponents (FR-KWD-002h)")
	}
	if s.Alive(ward) || !InHand(s.G.Players[0], ward.Inst) {
		t.Errorf("the chosen allied Ward unit is returned to its owner's hand (FR-KWD-002h)")
	}
}

func TestCard_TacticalWithdrawal_FaceDownScratchCompanyReturnsAsItsCard(t *testing.T) {
	// Covers: FR-ZON-004, FR-ZON-005, FR-TGT-001
	s := NewScene(t)
	sc := s.PutScratch(0)
	ChooseAsset(s, sc)
	s.Do(EnactAction(EnactFor(s, "Tactical Withdrawal")))
	if s.Alive(sc) || !InHand(s.G.Players[0], sc.Inst) {
		t.Errorf("an allied face-down Scratch Company is a unit: it is chosen and its printed card goes to its owner's hand (FR-ZON-004, FR-ZON-005)")
	}
}

func TestCard_TacticalWithdrawal_PaysOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	s.Script(0)
	s.Do(EnactAction(EnactFor(s, "Tactical Withdrawal")))
	if p := s.G.Players[0]; p.Tac != 4 || p.Req != 3 {
		t.Errorf("enacting costs 1 Tactics and no Requisition: pool R%d T%d, want R3 T4 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0135 (FR-MNV-001, FR-TGT-001, FR-KWD-002h, FR-KWD-002k,
// FR-LAY-001, FR-LAY-002, FR-LAY-003, FR-REP-004, FR-ZON-005): the Path
// Maneuvers Chainbreaker's Tenacity and Fortify, loaded from data/cards.
// Player 0 enacts; player 1 is the opponent.
//
// Chainbreaker's Tenacity: "Chosen allied unit gets +1 power until end of turn.
// It gains 2 armor." Cost 1 Tactics.
// Fortify: "Chosen allied unit gains 3 armor." Cost 1 Tactics.

// armorPair puts two plain allied units (printed power 2, Health 5) in the Main Theater.
func armorPair(s *Scene) (*Asset, *Asset) {
	a := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	b := s.Put(0, ZoneMainTheater, Unit("Other", 2, 5, ability.Keywords{}))
	return a, b
}

// armorOffers enacts the named Maneuver with two allied units, an allied
// structure, an opposing unit and both Headquarters on the battlefield, and
// checks that exactly the two allied units are offered.
func armorOffers(t *testing.T, name string) {
	t.Helper()
	s := NewScene(t)
	u1 := s.Put(0, ZoneReserves, Unit("A1", 1, 3, ability.Keywords{}))
	u2 := s.Put(0, ZoneMainTheater, Unit("A2", 1, 3, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 3, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
	ChooseAsset(s, u1)
	s.Do(EnactAction(EnactFor(s, name)))
	got := TargetOffers(s)
	if len(got) != 2 || !got[u1.ID] || !got[u2.ID] {
		t.Errorf("exactly the two allied units are offered, got refs %v (FR-TGT-001)", got)
	}
	for _, a := range []*Asset{st, foe, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if got[a.ID] {
			t.Errorf("%s is not an allied unit and must not be offered (FR-TGT-001)", a)
		}
	}
}

// armorNotEnactable checks SVY-R29 for the named Maneuver.
func armorNotEnactable(t *testing.T, name string) {
	t.Helper()
	cases := []struct {
		name  string
		setup func(s *Scene)
		want  bool
	}{
		{"no unit at all", func(s *Scene) {}, false},
		{"only an allied structure and opposing units", func(s *Scene) {
			s.Put(0, ZoneMainTheater, Structure("AWall", 0, 3, ability.Keywords{}))
			s.Put(1, ZoneMainTheater, Unit("Foe", 1, 3, ability.Keywords{}))
		}, false},
		{"one allied unit", func(s *Scene) {
			s.Put(0, ZoneReserves, Unit("Ally", 1, 3, ability.Keywords{}))
		}, true},
	}
	for _, c := range cases {
		s := NewScene(t)
		c.setup(s)
		inst := EnactFor(s, name)
		if got := OffersEnact(s.G, inst); got != c.want {
			t.Errorf("%s: Enact offered = %v, want %v (SVY-R29)", c.name, got, c.want)
		}
		if !c.want {
			s.Reject(EnactAction(inst))
			if !InHand(s.G.Players[0], inst) {
				t.Errorf("%s: the card stays in hand (SVY-R29)", c.name)
			}
		}
	}
}

func TestCard_ChainbreakersTenacity_ChosenAllyGetsPlusOnePowerAndTwoArmor(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001, FR-LAY-001, FR-KWD-002k
	s := NewScene(t)
	ally, other := armorPair(s)
	inst := EnactFor(s, "Chainbreaker's Tenacity")
	ChooseAsset(s, ally)
	s.Do(EnactAction(inst))
	if got := s.G.Power(ally); got != 3 {
		t.Errorf("the chosen unit has printed power 2 +1: power %d, want 3 (FR-LAY-001)", got)
	}
	if ally.Armor != 2 {
		t.Errorf("the chosen unit gains 2 armor: Armor %d, want 2 (FR-KWD-002k)", ally.Armor)
	}
	if got := s.G.Power(other); got != 2 || other.Armor != 0 {
		t.Errorf("the unchosen unit is unchanged: power %d Armor %d, want 2 and 0 (FR-TGT-001)", got, other.Armor)
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_ChainbreakersTenacity_PowerExpiresAtEndOfTurnArmorStays(t *testing.T) {
	// Covers: FR-LAY-003, FR-KWD-002k
	s := NewScene(t)
	ally, _ := armorPair(s)
	ChooseAsset(s, ally)
	s.Do(EnactAction(EnactFor(s, "Chainbreaker's Tenacity")))
	s.EndTurn()
	if got := s.G.Power(ally); got != 2 {
		t.Errorf("the +1 power expires at the end of the turn: power %d, want 2 (FR-LAY-003)", got)
	}
	if ally.Armor != 2 {
		t.Errorf("armor never expires at end of turn: Armor %d, want 2 (FR-KWD-002k)", ally.Armor)
	}
}

func TestCard_ChainbreakersTenacity_OnlyAlliedUnitsAreOffered(t *testing.T) {
	// Covers: FR-TGT-001
	armorOffers(t, "Chainbreaker's Tenacity")
}

func TestCard_ChainbreakersTenacity_AlliedWardUnitCanBeChosen(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	ward := s.Put(0, ZoneMainTheater, Unit("Warded", 2, 5, ability.Keywords{Ward: true}))
	plain := s.Put(0, ZoneMainTheater, Unit("Plain", 2, 5, ability.Keywords{}))
	ChooseAsset(s, ward)
	s.Do(EnactAction(EnactFor(s, "Chainbreaker's Tenacity")))
	got := TargetOffers(s)
	if !got[ward.ID] || !got[plain.ID] {
		t.Errorf("an allied Ward unit is offered beside the plain one: Ward stops only opponents, got refs %v (FR-KWD-002h)", got)
	}
	if p := s.G.Power(ward); p != 3 || ward.Armor != 2 {
		t.Errorf("the chosen Ward unit gets +1 power and 2 armor: power %d Armor %d, want 3 and 2 (FR-KWD-002h)", p, ward.Armor)
	}
}

func TestCard_ChainbreakersTenacity_NotEnactableWithoutAlliedUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	armorNotEnactable(t, "Chainbreaker's Tenacity")
}

func TestCard_ChainbreakersTenacity_FaceDownScratchCompanyCanBeChosen(t *testing.T) {
	// Covers: FR-ZON-005, FR-TGT-001
	s := NewScene(t)
	sc := s.PutScratch(0)
	s.Put(0, ZoneMainTheater, Unit("Other", 2, 5, ability.Keywords{}))
	ChooseAsset(s, sc)
	s.Do(EnactAction(EnactFor(s, "Chainbreaker's Tenacity")))
	if got := s.G.Power(sc); got != 2 || sc.Armor != 2 {
		t.Errorf("an allied face-down Scratch Company is a unit: power %d Armor %d, want 2 and 2 (FR-ZON-005)", got, sc.Armor)
	}
}

func TestCard_ChainbreakersTenacity_PaysOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	ally, _ := armorPair(s)
	ChooseAsset(s, ally)
	s.Do(EnactAction(EnactFor(s, "Chainbreaker's Tenacity")))
	if p := s.G.Players[0]; p.Tac != 4 || p.Req != 3 {
		t.Errorf("enacting costs 1 Tactics and no Requisition: pool R%d T%d, want R3 T4 (FR-MNV-001)", p.Req, p.Tac)
	}
}

func TestCard_Fortify_ChosenAllyGainsThreeArmor(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001, FR-KWD-002k
	s := NewScene(t)
	ally, other := armorPair(s)
	inst := EnactFor(s, "Fortify")
	ChooseAsset(s, ally)
	s.Do(EnactAction(inst))
	if ally.Armor != 3 {
		t.Errorf("the chosen unit gains 3 armor: Armor %d, want 3 (FR-KWD-002k)", ally.Armor)
	}
	if got := s.G.Power(ally); got != 2 {
		t.Errorf("Fortify does not change power: %d, want 2", got)
	}
	if got := s.G.Power(other); got != 2 || other.Armor != 0 {
		t.Errorf("the unchosen unit is unchanged: power %d Armor %d, want 2 and 0 (FR-TGT-001)", got, other.Armor)
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_Fortify_ArmorStacksAndOutlastsTheTurn(t *testing.T) {
	// Covers: FR-LAY-002, FR-KWD-002k
	s := NewScene(t)
	armored := s.Put(0, ZoneMainTheater, Unit("Armored", 2, 5, ability.Keywords{Armor: 2}))
	s.Put(0, ZoneMainTheater, Unit("Other", 2, 5, ability.Keywords{}))
	ChooseAsset(s, armored)
	s.Do(EnactAction(EnactFor(s, "Fortify")))
	if armored.Armor != 5 {
		t.Errorf("granted armor adds to armor the unit already has: Armor %d, want 5 (FR-LAY-002)", armored.Armor)
	}
	s.EndTurn()
	if armored.Armor != 5 {
		t.Errorf("armor does not expire at end of turn: Armor %d, want 5 (FR-KWD-002k)", armored.Armor)
	}
}

func TestCard_Fortify_ArmorAbsorbsLaterDamage(t *testing.T) {
	// Covers: FR-REP-004, FR-LAY-002
	s := NewScene(t)
	ally, _ := armorPair(s)
	ChooseAsset(s, ally)
	s.Do(EnactAction(EnactFor(s, "Fortify")))
	zap := s.Give(0, Maneuver("Zap", 0, 0, ability.Effect{
		Targets: []ability.Target{Tgt(ability.AllegianceAllied, ability.KindUnit, false)},
		Steps:   []ability.Step{DmgTo(2, 0)},
	}))
	s.Do(EnactAction(zap))
	if ally.Armor != 1 {
		t.Errorf("2 damage removes 2 of the 3 armor 1-for-1: Armor %d, want 1 (FR-REP-004)", ally.Armor)
	}
	s.WantDamage(ally, 0)
}

func TestCard_Fortify_OnlyAlliedUnitsAreOffered(t *testing.T) {
	// Covers: FR-TGT-001
	armorOffers(t, "Fortify")
}

func TestCard_Fortify_NotEnactableWithoutAlliedUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	armorNotEnactable(t, "Fortify")
}

func TestCard_Fortify_PaysOneTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	ally, _ := armorPair(s)
	ChooseAsset(s, ally)
	s.Do(EnactAction(EnactFor(s, "Fortify")))
	if p := s.G.Players[0]; p.Tac != 4 || p.Req != 3 {
		t.Errorf("enacting costs 1 Tactics and no Requisition: pool R%d T%d, want R3 T4 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0139 (FR-TRN-003a, FR-MNV-001, FR-TGT-001, FR-MOD-001; SVY-R3,
// SVY-R4, SVY-R16, SVY-R32): the Path Maneuver Steel Rain, loaded from
// data/cards. Player 0 enacts; player 1 is the opponent.
//
// Steel Rain: "As an additional cost to enact this maneuver, discard up to 3
// cards. For each card discarded this way, deal 2 damage to chosen asset. Then,
// if you have no cards in hand, draw 2 cards." Cost 4 Tactics.

// steelRainScene gives player 0 an empty hand, then the real Steel Rain and n
// vanilla cards (in that hand order), and enough resources to enact. It
// returns the scene, the Maneuver and the other hand cards.
func steelRainScene(t *testing.T, n int) (*Scene, *Instance, []*Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Hand = nil
	inst := EnactFor(s, "Steel Rain")
	var others []*Instance
	for i := 0; i < n; i++ {
		others = append(others, s.Give(0, Unit(string(rune('A'+i)), 1, 1, ability.Keywords{})))
	}
	return s, inst, others
}

func TestCard_SteelRain_DealsTwoToAChosenAssetPerDiscard(t *testing.T) {
	// Covers: FR-TRN-003a, FR-MNV-001, FR-TGT-001, SVY-R4
	s, inst, others := steelRainScene(t, 4)
	a := s.Put(1, ZoneMainTheater, Unit("Victim A", 1, 9, ability.Keywords{}))
	b := s.Put(1, ZoneMainTheater, Unit("Victim B", 1, 9, ability.Keywords{}))
	PdScript(s, 2, false, a, b)
	s.Do(EnactAction(inst))
	s.WantDamage(a, 2)
	s.WantDamage(b, 2)
	amounts, targets := ManeuverDamage(s)
	if !reflect.DeepEqual(amounts, []int{2, 2}) || !reflect.DeepEqual(targets, []int{a.ID, b.ID}) {
		t.Errorf("two separate 2-damage events in pick order A, B (SVY-R4): got amounts %v on %v", amounts, targets)
	}
	p := s.G.Players[0]
	if !InDiscard(p, others[0]) || !InDiscard(p, others[1]) {
		t.Errorf("the two discarded cards are in the discard pile (FR-TRN-003a)")
	}
	if LastDiscard(p) != inst {
		t.Errorf("the Maneuver goes to the discard pile after the discarded cards (FR-MNV-001)")
	}
	if len(p.Hand) != 2 || p.Hand[0] != others[2] || p.Hand[1] != others[3] {
		t.Errorf("two cards stay in hand and nothing is drawn (hand not empty): got %d cards", len(p.Hand))
	}
}

func TestCard_SteelRain_SameAssetForEveryDiscard(t *testing.T) {
	// Covers: SVY-R4, FR-REP-004
	s, inst, _ := steelRainScene(t, 3)
	u1 := s.Put(1, ZoneMainTheater, Unit("Victim One", 1, 9, ability.Keywords{}))
	u2 := s.Put(1, ZoneMainTheater, Unit("Victim Two", 1, 9, ability.Keywords{}))
	PdScript(s, 3, false, u1, u1, u1)
	s.Do(EnactAction(inst))
	s.WantDamage(u1, 6)
	s.WantDamage(u2, 0)
	amounts, targets := ManeuverDamage(s)
	if !reflect.DeepEqual(amounts, []int{2, 2, 2}) || !reflect.DeepEqual(targets, []int{u1.ID, u1.ID, u1.ID}) {
		t.Errorf("each repetition is its own 2-damage instance on the one unit (FR-REP-004): got amounts %v on %v", amounts, targets)
	}
}

func TestCard_SteelRain_ChosenAssetIsAnyAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h
	s, inst, _ := steelRainScene(t, 2)
	own, opp := s.G.Players[0].HQ, s.G.Players[1].HQ
	allyUnit := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	allyStruct := s.Put(0, ZoneMainTheater, Structure("Ally Wall", 0, 9, ability.Keywords{}))
	allyWard := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 9, ability.Keywords{Ward: true}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	foeWard := s.Put(1, ZoneMainTheater, Unit("Warded Foe", 1, 9, ability.Keywords{Ward: true}))
	PdScript(s, 2, false, foe, foe)
	s.Do(EnactAction(inst))
	var d *Decision
	for _, x := range s.Asked(0) {
		if x.Kind == DecideTarget {
			x := x
			d = &x
		}
	}
	if d == nil {
		t.Fatalf("a target decision is asked after the discard (SVY-R3)")
	}
	got := map[int]bool{}
	for _, o := range d.Options {
		got[o.Ref] = true
	}
	for name, a := range map[string]*Asset{"own Headquarters": own, "opposing Headquarters": opp, "allied unit": allyUnit, "allied structure": allyStruct, "allied Ward unit": allyWard, "opposing unit": foe} {
		if !got[a.ID] {
			t.Errorf("%s is a legal chosen asset (FR-TGT-001)", name)
		}
	}
	if got[foeWard.ID] {
		t.Errorf("an opponent's Ward unit is never a legal target (FR-KWD-002h)")
	}
}

func TestCard_SteelRain_DiscardingNoneDealsNothing(t *testing.T) {
	// Covers: SVY-R4, FR-TRN-003a
	s, inst, others := steelRainScene(t, 2)
	s.Put(1, ZoneMainTheater, Unit("Victim One", 1, 9, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Victim Two", 1, 9, ability.Keywords{}))
	PdScript(s, 0, false)
	s.Do(EnactAction(inst))
	for _, d := range s.Asked(0) {
		if d.Kind == DecideTarget {
			t.Errorf("discarding none asks no target (SVY-R4)")
		}
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("discarding none deals no damage, got %d (SVY-R4)", got)
	}
	if p := s.G.Players[0]; len(p.Hand) != 2 || p.Hand[0] != others[0] || p.Hand[1] != others[1] {
		t.Errorf("both cards stay in hand and nothing is drawn (the hand is not empty): got %d cards", len(p.Hand))
	}
}

func TestCard_SteelRain_EmptyHandAfterTheDiscardDrawsTwo(t *testing.T) {
	// Covers: FR-MNV-001, FR-TRN-003a
	for _, tc := range []struct {
		discards int
		draws    bool
	}{{3, true}, {2, false}} {
		s, inst, _ := steelRainScene(t, 3)
		s.Put(1, ZoneMainTheater, Unit("Victim", 1, 9, ability.Keywords{}))
		top := s.OnTop(0, Vanilla("D1", "D2", "D3")...)
		foeHQ := s.G.Players[1].HQ
		PdScript(s, tc.discards, false, foeHQ, foeHQ, foeHQ)
		s.Do(EnactAction(inst))
		p := s.G.Players[0]
		if tc.draws {
			if len(p.Hand) != 2 || p.Hand[0] != top[0] || p.Hand[1] != top[1] {
				t.Errorf("discarding all three empties the hand, so the top two cards of the deck are drawn: got %d cards in hand (FR-MNV-001)", len(p.Hand))
			}
		} else if len(p.Hand) != 1 {
			t.Errorf("discarding two of three leaves a card in hand, so nothing is drawn: got %d cards in hand (FR-MNV-001)", len(p.Hand))
		}
	}
}

func TestCard_SteelRain_AloneInHandDrawsTwo(t *testing.T) {
	// Covers: FR-MNV-001, FR-TRN-003a, SVY-R16
	s, inst, _ := steelRainScene(t, 0)
	s.Put(1, ZoneMainTheater, Unit("Victim", 1, 9, ability.Keywords{}))
	top := s.OnTop(0, Vanilla("D1", "D2", "D3")...)
	if !OffersEnact(s.G, inst) {
		t.Fatalf("Steel Rain alone in hand is offered: it may discard up to 3 cards, i.e. none")
	}
	PdScript(s, 3, false)
	s.Do(EnactAction(inst))
	if asks := s.Asked(0); len(asks) != 0 {
		t.Errorf("with no other card there is nothing to discard and no target to choose: asked %v", KindsOf(asks))
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no damage is dealt, got %d", got)
	}
	if p := s.G.Players[0]; len(p.Hand) != 2 || p.Hand[0] != top[0] || p.Hand[1] != top[1] {
		t.Errorf("the Maneuver left the hand when enacted, so the hand is empty as the draw resolves and 2 cards are drawn: got %d in hand (FR-MNV-001)", len(p.Hand))
	}
}

func TestCard_SteelRain_TimeoutConcentratesOnTheFirstLegalAsset(t *testing.T) {
	// Covers: SVY-R32, FR-MOD-001
	s, inst, _ := steelRainScene(t, 3)
	u1 := s.Put(1, ZoneMainTheater, Unit("Victim One", 1, 9, ability.Keywords{}))
	u2 := s.Put(1, ZoneMainTheater, Unit("Victim Two", 1, 9, ability.Keywords{}))
	PdScript(s, 3, true)
	s.Do(EnactAction(inst))
	s.WantDamage(s.G.Players[0].HQ, 6)
	s.WantDamage(s.G.Players[1].HQ, 0)
	s.WantDamage(u1, 0)
	s.WantDamage(u2, 0)
}

func TestCard_SteelRain_PaysFourTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, inst, _ := steelRainScene(t, 1)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	p := s.G.Players[0]
	p.Tac = 3
	if OffersEnact(s.G, inst) {
		t.Errorf("with 3 Tactics Steel Rain is not offered (FR-MNV-001)")
	}
	s.Reject(EnactAction(inst))
	p.Tac = 5
	if !OffersEnact(s.G, inst) {
		t.Fatalf("with enough Tactics Steel Rain is offered (FR-MNV-001)")
	}
	PdScript(s, 1, false, foe)
	s.Do(EnactAction(inst))
	if p.Tac != 1 || p.Req != 3 {
		t.Errorf("enacting costs 4 Tactics and no Requisition: pool R%d T%d, want R3 T1 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0141 (FR-MNV-001, FR-MOD-001, FR-TGT-002, FR-TGT-003, FR-ZON-004):
// the Path Maneuver Ambush Tactics, loaded from data/cards. Player 0 enacts;
// player 1 is the opponent.
//
// Ambush Tactics: "Choose two: - Kill chosen unit. - Return chosen unit to its
// owner's hand. - Chosen unit deals damage equal to its power to another chosen
// unit. - Put chosen unit on top of its owner's deck." Cost 4 Tactics.
//
// Mode indexes in the tests below are the printed order (0 kill, 1 return,
// 2 deal, 3 deck); every test that uses them has at least two units on the
// battlefield, so all four modes are offered and index equals printed position.

// atBoard is four opposing units: A (power 2), B (3), C (4) and D (5), all
// health 30, in the Main Theater in that order.
type atBoard struct {
	s          *Scene
	a, b, c, d *Asset
}

func newATBoard(t *testing.T) *atBoard {
	t.Helper()
	s := NewScene(t)
	return &atBoard{
		s: s,
		a: s.Put(1, ZoneMainTheater, Unit("A", 2, 30, ability.Keywords{})),
		b: s.Put(1, ZoneMainTheater, Unit("B", 3, 30, ability.Keywords{})),
		c: s.Put(1, ZoneMainTheater, Unit("C", 4, 30, ability.Keywords{})),
		d: s.Put(1, ZoneMainTheater, Unit("D", 5, 30, ability.Keywords{})),
	}
}

// atModeAsks are the DecideMode decisions seat 0 was asked.
func atModeAsks(s *Scene) []Decision {
	var out []Decision
	for _, d := range s.Asks[0] {
		if d.Kind == DecideMode {
			out = append(out, d)
		}
	}
	return out
}

// atTargetAsks are the DecideTarget decisions seat 0 was asked, in order.
func atTargetAsks(s *Scene) []Decision {
	var out []Decision
	for _, d := range s.Asks[0] {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	return out
}

func atOffers(d Decision, a *Asset) bool {
	for _, o := range d.Options {
		if o.Ref == a.ID {
			return true
		}
	}
	return false
}

func atDeckTop(p *Player) *Instance {
	if len(p.Deck) == 0 {
		return nil
	}
	return p.Deck[0]
}

func TestCard_AmbushTactics_KillsOneUnitAndReturnsAnother(t *testing.T) {
	// Covers: FR-MOD-001, FR-MNV-001, FR-ZON-004
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.a), Pick(b.b))
	b.s.Do(EnactAction(inst))
	if b.s.Alive(b.a) || !InDiscardPile(b.s.G.Players[1], b.a.Inst) {
		t.Errorf("the kill mode kills unit A and its card goes to its owner's discard pile (FR-MOD-001 sec. 5)")
	}
	if b.s.Alive(b.b) || !InHand(b.s.G.Players[1], b.b.Inst) {
		t.Errorf("the return mode returns unit B to its owner's hand (FR-ZON-004)")
	}
	if LastDiscard(b.s.G.Players[0]) != inst {
		t.Errorf("Ambush Tactics ends on top of its owner's discard pile (FR-MNV-001)")
	}
	if p := b.s.G.Players[0]; p.Tac != 1 || p.Req != 3 {
		t.Errorf("enacting costs 4 Tactics and no Requisition: pool R%d T%d, want R3 T1 (FR-MNV-001)", p.Req, p.Tac)
	}
	if !b.s.Alive(b.c) || !b.s.Alive(b.d) {
		t.Errorf("units not chosen are untouched")
	}
}

func TestCard_AmbushTactics_ChosenUnitDealsItsPowerToAnother(t *testing.T) {
	// Covers: SVY-R27, FR-TGT-003, FR-TGT-002, FR-MOD-001
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(2, 3)}, Pick(b.b), Pick(b.a), Pick(b.c))
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.a, b.b, 3, "B (power 3) deals its power to A")
	if got := len(NonCombatDamage(b.s.G.Log)); got != 1 {
		t.Errorf("exactly one damage event, got %d (SVY-R27)", got)
	}
	b.s.WantDamage(b.b, 0)
	if b.s.Alive(b.c) || atDeckTop(b.s.G.Players[1]) != b.c.Inst {
		t.Errorf("the deck mode puts C on top of its owner's deck, off the battlefield (FR-MOD-001 sec. 5)")
	}
	NoFormatErrors(t, b.s.G)
}

func TestCard_AmbushTactics_DealerUsesItsCurrentPower(t *testing.T) {
	// Covers: SVY-R27, FR-TGT-003, FR-LAY-001
	b := newATBoard(t)
	x := b.s.Put(0, ZoneMainTheater, Unit("X", 3, 30, ability.Keywords{}))
	boost := EnactFor(b.s, "Chainbreaker's Tenacity")
	ChooseAsset(b.s, x)
	b.s.Do(EnactAction(boost))
	if got := b.s.G.Power(x); got != 4 {
		t.Fatalf("precondition: Chainbreaker's Tenacity gives X power 3 +1 = 4, got %d", got)
	}
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 2)}, Pick(b.d), Pick(x), Pick(b.a))
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.a, x, 4, "X deals its current power, printed 3 plus 1, not its printed power")
}

func TestCard_AmbushTactics_ModesResolveInPrintedOrder(t *testing.T) {
	// Covers: SVY-R31, SVY-R27, FR-MOD-001
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	// Picked in reverse; targets are asked in printed order: mode 3 (dealer, dealt to), then mode 4.
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(3, 2)}, Pick(b.b), Pick(b.a), Pick(b.b))
	b.s.Do(EnactAction(inst))
	WantDamageFrom(t, b.s.G, b.a, b.b, 3, "the dealing mode resolves first, while B is still on the battlefield")
	if b.s.Alive(b.b) || atDeckTop(b.s.G.Players[1]) != b.b.Inst {
		t.Errorf("B is then put on top of its owner's deck (SVY-R31)")
	}
}

func TestCard_AmbushTactics_ReturnedDealerDealsNothing(t *testing.T) {
	// Covers: SVY-R25, SVY-R27, FR-TGT-003
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(1, 2)}, Pick(b.b), Pick(b.b), Pick(b.a))
	b.s.Do(EnactAction(inst))
	if b.s.Alive(b.b) || !InHand(b.s.G.Players[1], b.b.Inst) {
		t.Fatalf("precondition: the return mode returned B to its owner's hand")
	}
	if got := NonCombatDamage(b.s.G.Log); len(got) != 0 {
		t.Errorf("a dealer returned by an earlier mode deals nothing and emits no damage event: got %+v (SVY-R27)", got)
	}
	b.s.WantDamage(b.a, 0)
}

func TestCard_AmbushTactics_SameUnitInTwoModes(t *testing.T) {
	// Covers: SVY-R35, SVY-R25
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	deck := append([]*Instance{}, b.s.G.Players[1].Deck...)
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 3)}, Pick(b.a), Pick(b.a))
	b.s.Do(EnactAction(inst))
	if b.s.Alive(b.a) || !InDiscardPile(b.s.G.Players[1], b.a.Inst) {
		t.Errorf("A is killed and in its owner's discard pile (SVY-R35)")
	}
	if !reflect.DeepEqual(b.s.G.Players[1].Deck, deck) {
		t.Errorf("the deck step does nothing to a unit the kill mode already removed: the deck is unchanged (SVY-R25)")
	}
}

func TestCard_AmbushTactics_TwoDifferentModes(t *testing.T) {
	// Covers: SVY-R6, FR-MOD-001
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.a), Pick(b.b))
	b.s.Do(EnactAction(inst))
	asks := atModeAsks(b.s)
	if len(asks) != 1 {
		t.Fatalf("one mode decision is asked, got %d", len(asks))
	}
	d := asks[0]
	if len(d.Options) != 4 || d.Min != 2 || d.Max != 2 || d.Repeats {
		t.Errorf("the mode decision offers 4 options and asks for exactly 2 without repeats: got %d options, Min %d, Max %d, Repeats %v (SVY-R6)",
			len(d.Options), d.Min, d.Max, d.Repeats)
	}
}

func TestCard_AmbushTactics_AnotherUnitIsADifferentUnit(t *testing.T) {
	// Covers: SVY-R34, FR-TGT-002
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(2, 3)}, Pick(b.b), Pick(b.a), Pick(b.c))
	b.s.Do(EnactAction(inst))
	asks := atTargetAsks(b.s)
	if len(asks) < 2 {
		t.Fatalf("the dealer and dealt-to slots are both asked, got %d target decisions", len(asks))
	}
	if !atOffers(asks[0], b.b) {
		t.Errorf("the dealer slot offers every unit, including B (FR-TGT-002)")
	}
	second := asks[1]
	if atOffers(second, b.b) {
		t.Errorf("the dealt-to slot does not offer the unit chosen as the dealer: options %v (SVY-R34)", Labels(second))
	}
	if !atOffers(second, b.a) || !atOffers(second, b.c) || !atOffers(second, b.d) {
		t.Errorf("the dealt-to slot offers every other unit: options %v (SVY-R34)", Labels(second))
	}
}

func TestCard_AmbushTactics_ChosenUnitIsAnyUnit(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h
	s := NewScene(t)
	alliedMT := s.Put(0, ZoneMainTheater, Unit("AlliedMT", 2, 30, ability.Keywords{}))
	alliedRes := s.Put(0, ZoneReserves, Unit("AlliedRes", 2, 30, ability.Keywords{}))
	alliedWard := s.Put(0, ZoneMainTheater, Unit("AlliedWard", 2, 30, ability.Keywords{Ward: true}))
	foeMT := s.Put(1, ZoneMainTheater, Unit("FoeMT", 2, 30, ability.Keywords{}))
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 2, 30, ability.Keywords{}))
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 2, 30, ability.Keywords{Ward: true}))
	sc := s.PutScratch(0)
	foeStruct := s.Put(1, ZoneMainTheater, Structure("FoeStruct", 0, 30, ability.Keywords{}))
	allyStruct := s.Put(0, ZoneMainTheater, Structure("AllyStruct", 0, 30, ability.Keywords{}))
	inst := EnactFor(s, "Ambush Tactics")
	s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(foeMT), Pick(foeRes))
	s.Do(EnactAction(inst))
	asks := atTargetAsks(s)
	if len(asks) == 0 {
		t.Fatalf("no target decision was asked")
	}
	d := asks[0]
	for name, a := range map[string]*Asset{"allied Main Theater unit": alliedMT, "allied Reserves unit": alliedRes,
		"allied Ward unit": alliedWard, "opposing Main Theater unit": foeMT, "opposing Reserves unit": foeRes,
		"face-down Scratch Company unit": sc} {
		if !atOffers(d, a) {
			t.Errorf("the %s is a legal \"chosen unit\" (FR-TGT-001, FR-KWD-002h)", name)
		}
	}
	for name, a := range map[string]*Asset{"opposing Ward unit": foeWard, "opposing structure": foeStruct,
		"allied structure": allyStruct} {
		if atOffers(d, a) {
			t.Errorf("the %s is not a legal \"chosen unit\" (FR-TGT-001, FR-KWD-002h)", name)
		}
	}
	for _, o := range d.Options {
		if a := s.G.Asset(o.Ref); a != nil && a.Inst.Card.Type == TypeHeadquarters {
			t.Errorf("a Headquarters is not a legal \"chosen unit\": option %q (FR-TGT-001)", o.Label)
		}
	}
}

func TestCard_AmbushTactics_LegalityNeedsUnits(t *testing.T) {
	// Covers: SVY-R29, SVY-R34, FR-MNV-001
	for _, units := range []int{0, 1, 2} {
		s := NewScene(t)
		var first *Asset
		for i := 0; i < units; i++ {
			a := s.Put(1, ZoneMainTheater, Unit(string(rune('A'+i)), 2+i, 30, ability.Keywords{}))
			if first == nil {
				first = a
			}
		}
		inst := EnactFor(s, "Ambush Tactics")
		if units == 0 {
			if OffersEnact(s.G, inst) {
				t.Errorf("with no unit no mode is legal, so Ambush Tactics is not offered (SVY-R29)")
			}
			s.Reject(EnactAction(inst))
			if !InHand(s.G.Players[0], inst) {
				t.Errorf("the rejected Maneuver stays in hand (FR-MNV-001)")
			}
			continue
		}
		if !OffersEnact(s.G, inst) {
			t.Errorf("with %d unit(s) at least two modes are legal, so Ambush Tactics is offered (SVY-R29)", units)
			continue
		}
		s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(first), Pick(first))
		s.Do(EnactAction(inst))
		asks := atModeAsks(s)
		want := 3
		if units == 2 {
			want = 4
		}
		if len(asks) != 1 || len(asks[0].Options) != want {
			t.Errorf("with %d unit(s) the mode decision offers %d options (mode 3 needs two different units): got %+v (SVY-R34, SVY-R29)", units, want, asks)
		}
	}
}

func TestCard_AmbushTactics_ModeTimeoutTakesTheFirstTwoListed(t *testing.T) {
	// Covers: FR-MOD-001
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.ScriptModal(0, nil, nil, []Answer{{Timeout: true}}, Pick(b.a), Pick(b.b))
	b.s.Do(EnactAction(inst))
	if got := len(atTargetAsks(b.s)); got != 2 {
		t.Errorf("kill and return, one slot each, are the first two listed modes: %d target decisions, want 2 (FR-MOD-001 sec. 6)", got)
	}
	if b.s.Alive(b.a) || !InDiscardPile(b.s.G.Players[1], b.a.Inst) {
		t.Errorf("the first chosen mode, kill, killed A (FR-MOD-001 sec. 6)")
	}
	if b.s.Alive(b.b) || !InHand(b.s.G.Players[1], b.b.Inst) {
		t.Errorf("the second chosen mode, return, returned B (FR-MOD-001 sec. 6)")
	}
	if len(NonCombatDamage(b.s.G.Log)) != 0 {
		t.Errorf("the dealing mode was not chosen (FR-MOD-001 sec. 6)")
	}
}

func TestCard_AmbushTactics_TargetTimeoutsTakeFixedOrder(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R34, FR-TGT-002
	s := NewScene(t)
	p := s.Put(0, ZoneMainTheater, Unit("P", 2, 30, ability.Keywords{}))
	q := s.Put(1, ZoneMainTheater, Unit("Q", 3, 30, ability.Keywords{}))
	r := s.Put(1, ZoneMainTheater, Unit("R", 4, 30, ability.Keywords{}))
	inst := EnactFor(s, "Ambush Tactics")
	s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(2, 3)}, TimeoutPick, TimeoutPick, TimeoutPick)
	s.Do(EnactAction(inst))
	WantDamageFrom(t, s.G, q, p, 2, "P, first in fixed order, deals its power to Q, the first legal unit after P")
	s.WantDamage(r, 0)
	if s.Alive(p) || atDeckTop(s.G.Players[0]) != p.Inst {
		t.Errorf("the deck slot times out to P, which goes on top of player 0's deck (FR-MOD-001 sec. 6)")
	}
}

func TestCard_AmbushTactics_FaceDownScratchCompanyGoesBackAsItsCard(t *testing.T) {
	// Covers: FR-ZON-005, FR-ZON-004
	s := NewScene(t)
	sc := s.PutScratch(0)
	other := s.Put(1, ZoneMainTheater, Unit("Other", 2, 30, ability.Keywords{}))
	inst := EnactFor(s, "Ambush Tactics")
	s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 3)}, Pick(other), Pick(sc))
	s.Do(EnactAction(inst))
	if s.Alive(sc) || atDeckTop(s.G.Players[0]) != sc.Inst {
		t.Errorf("a face-down Scratch Company unit put on its owner's deck goes there as its printed card, on top (FR-ZON-005)")
	}
}

func TestCard_AmbushTactics_PaysFourTactics(t *testing.T) {
	// Covers: FR-MNV-001
	b := newATBoard(t)
	inst := EnactFor(b.s, "Ambush Tactics")
	b.s.G.Players[0].Tac = 3
	if OffersEnact(b.s.G, inst) {
		t.Errorf("with 3 Tactics, Ambush Tactics costing 4 is not offered (FR-MNV-001)")
	}
	b.s.Reject(EnactAction(inst))
	b.s.G.Players[0].Tac = 5
	b.s.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.a), Pick(b.b))
	b.s.Do(EnactAction(inst))
	if p := b.s.G.Players[0]; p.Tac != 1 || p.Req != 3 {
		t.Errorf("enacting costs 4 Tactics and no Requisition: pool R%d T%d, want R3 T1 (FR-MNV-001)", p.Req, p.Tac)
	}
}

// Tests for T-0143 (FR-MNV-001, FR-TGT-001, FR-TGT-002, FR-TGT-003, FR-MOD-001,
// FR-REP-004, FR-KWD-002h, FR-KWD-002a): the Path Maneuver Pincer Tactics,
// loaded from data/cards. Player 0 enacts; player 1 is the opponent.
//
// Pincer Tactics: "Deal 1 damage to each of up to 2 chosen allied units. Deal 2
// damage to chosen non-Scratch asset." Cost 3 Tactics. Slot 0 is the up-to
// allied units, slot 1 the non-Scratch asset.

// pincerChoose installs a chooser for seat 0 that answers the up-to slot (the
// DecideTarget with Min 0) with first, and the other DecideTarget with second.
// A nil slot answer is a timeout. It records the decisions asked, in order.
func pincerChoose(s *Scene, first []*Asset, second *Asset) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	idx := func(d Decision, a *Asset) (int, bool) {
		for i, o := range d.Options {
			if o.Ref == a.ID {
				return i, true
			}
		}
		return 0, false
	}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind != DecideTarget {
			s.T.Errorf("unexpected %v decision %q", d.Kind, d.Prompt)
			return Answer{Timeout: true}
		}
		if d.Min == 0 {
			if first == nil {
				return Answer{Timeout: true}
			}
			picks := []int{}
			for _, a := range first {
				i, ok := idx(d, a)
				if !ok {
					s.T.Errorf("allied unit %s is not offered by the up-to slot: %v", a, d.Options)
					return Answer{Timeout: true}
				}
				picks = append(picks, i)
			}
			return Answer{Picks: picks}
		}
		if second == nil {
			return Answer{Timeout: true}
		}
		i, ok := idx(d, second)
		if !ok {
			s.T.Errorf("asset %s is not offered by the non-Scratch slot: %v", second, d.Options)
			return Answer{Timeout: true}
		}
		return Answer{Picks: []int{i}}
	})
}

// pincerOffers returns the Ref sets of the two target decisions asked of seat 0.
func pincerOffers(s *Scene) (slot0, slot1 map[int]bool) {
	s.T.Helper()
	for _, d := range s.Asked(0) {
		if d.Kind != DecideTarget {
			continue
		}
		m := map[int]bool{}
		for _, o := range d.Options {
			m[o.Ref] = true
		}
		if d.Min == 0 {
			slot0 = m
		} else {
			slot1 = m
		}
	}
	if slot0 == nil || slot1 == nil {
		s.T.Fatalf("expected both target questions to be asked of seat 0, got %d decisions", len(s.Asked(0)))
	}
	return slot0, slot1
}

func TestCard_PincerTactics_DamagesTwoAlliesAndAnAsset(t *testing.T) {
	// Covers: FR-MNV-001, FR-REP-004
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("B", 1, 5, ability.Keywords{}))
	c := s.Put(1, ZoneMainTheater, Unit("C", 1, 5, ability.Keywords{}))
	inst := EnactFor(s, "Pincer Tactics")
	pincerChoose(s, []*Asset{a, b}, c)
	s.Do(EnactAction(inst))
	s.WantDamage(a, 1)
	s.WantDamage(b, 1)
	s.WantDamage(c, 2)
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("Pincer Tactics ends on top of its owner's discard pile (FR-MNV-001)")
	}
	if p := s.G.Players[0]; p.Tac != 2 {
		t.Errorf("3 Tactics are spent: %d left of 5, want 2 (FR-MNV-001)", p.Tac)
	}
}

func TestCard_PincerTactics_SameUnitTakesOneAndTwo(t *testing.T) {
	// Covers: SVY-R35, FR-TGT-002, FR-TGT-003
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 6, ability.Keywords{}))
	pincerChoose(s, []*Asset{a}, a)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	s.WantDamage(a, 3)
	if !s.Alive(a) {
		t.Errorf("a 6-health unit taking 1 and 2 survives (SVY-R35)")
	}
	WantDealt(t, s.G, a, 2, 3, "the two clauses are independent slots: the same unit takes 1, then 2 (SVY-R35)")
}

func TestCard_PincerTactics_SameUnitDiesInTheSweepAfterBothSteps(t *testing.T) {
	// Covers: SVY-R35, FR-TGT-003
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 3, ability.Keywords{}))
	a.Damage = 2 // one health left
	pincerChoose(s, []*Asset{a}, a)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	WantDealt(t, s.G, a, 2, 3, "lethal damage is applied in the sweep, so the unit is still there for the 2 (FR-TGT-003)")
	if s.Alive(a) {
		t.Errorf("the unit dies in the state-based sweep after the effect (FR-TGT-003)")
	}
}

func TestCard_PincerTactics_UpToTwoMayBeNoneOrOne(t *testing.T) {
	// Covers: FR-TGT-002, SVY-R11
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	b := s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	c := s.Put(1, ZoneMainTheater, Unit("C", 1, 5, ability.Keywords{}))
	pincerChoose(s, []*Asset{}, c)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	s.WantDamage(a, 0)
	s.WantDamage(b, 0)
	s.WantDamage(c, 2)

	s2 := NewScene(t)
	a2 := s2.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	b2 := s2.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	c2 := s2.Put(1, ZoneMainTheater, Unit("C", 1, 5, ability.Keywords{}))
	pincerChoose(s2, []*Asset{a2}, c2)
	s2.Do(EnactAction(EnactFor(s2, "Pincer Tactics")))
	s2.WantDamage(a2, 1)
	s2.WantDamage(b2, 0)
	s2.WantDamage(c2, 2)
}

func TestCard_PincerTactics_AlliedUnitsAreDistinct(t *testing.T) {
	// Covers: SVY-R11, FR-TGT-002
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	c := s.Put(1, ZoneMainTheater, Unit("C", 1, 5, ability.Keywords{}))
	pincerChoose(s, []*Asset{a, a}, c)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	for _, d := range s.Asked(0) {
		if d.Min == 0 && d.Repeats {
			t.Errorf("the up-to slot may not pick one unit twice (SVY-R11)")
		}
	}
	if n, sum := Dealt(s.G, a); sum > 1 || n > 1 {
		t.Errorf("a unit named twice never takes the 1 twice: %d events totalling %d (SVY-R11)", n, sum)
	}
	s.WantDamage(c, 2)

	s2 := NewScene(t)
	a2 := s2.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	c2 := s2.Put(1, ZoneMainTheater, Unit("C", 1, 5, ability.Keywords{}))
	pincerChoose(s2, []*Asset{a2}, c2)
	s2.Do(EnactAction(EnactFor(s2, "Pincer Tactics")))
	s2.WantDamage(a2, 1)
}

func TestCard_PincerTactics_FirstSlotOffersAlliedUnitsOnly(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h
	s := NewScene(t)
	main := s.Put(0, ZoneMainTheater, Unit("Main", 1, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Res", 1, 5, ability.Keywords{}))
	ward := s.Put(0, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	sc := s.PutScratch(0)
	wall := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	foeSc := s.PutScratch(1)
	foeWall := s.Put(1, ZoneMainTheater, Structure("FWall", 0, 5, ability.Keywords{}))
	pincerChoose(s, []*Asset{main}, foe)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	got, _ := pincerOffers(s)
	for _, a := range []*Asset{main, res, ward, sc} {
		if !got[a.ID] {
			t.Errorf("allied %s must be offered (FR-TGT-001, FR-KWD-002h)", a)
		}
	}
	for _, a := range []*Asset{foe, foeSc, wall, foeWall, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if got[a.ID] {
			t.Errorf("%s is not an allied unit and must not be offered (FR-TGT-001)", a)
		}
	}
}

func TestCard_PincerTactics_SecondSlotIsAnyNonScratchAsset(t *testing.T) {
	// Covers: FR-TGT-001, FR-KWD-002h
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	allyRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	allyWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	wall := s.Put(0, ZoneMainTheater, Structure("AWall", 0, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	foeWall := s.Put(1, ZoneMainTheater, Structure("FWall", 0, 5, ability.Keywords{}))
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	sc := s.PutScratch(0)
	foeSc := s.PutScratch(1)
	pincerChoose(s, []*Asset{ally}, foe)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	_, got := pincerOffers(s)
	for _, a := range []*Asset{ally, allyRes, allyWard, wall, foe, foeRes, foeWall, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if !got[a.ID] {
			t.Errorf("%s must be offered to the non-Scratch slot (FR-TGT-001, FR-KWD-002h)", a)
		}
	}
	for _, a := range []*Asset{sc, foeSc, foeWard} {
		if got[a.ID] {
			t.Errorf("%s must not be offered: Scratch Company or opposing Ward (FR-TGT-001, FR-KWD-002h)", a)
		}
	}
}

func TestCard_PincerTactics_EnactableWithNoUnits(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Structure("AWall", 0, 5, ability.Keywords{}))
	inst := EnactFor(s, "Pincer Tactics")
	if !OffersEnact(s.G, inst) {
		t.Fatalf("an up-to slot never stops an Enact, and a Headquarters is a legal non-Scratch asset (SVY-R29)")
	}
	foeHQ := s.G.Players[1].HQ
	pincerChoose(s, []*Asset{}, foeHQ)
	s.Do(EnactAction(inst))
	s.WantDamage(foeHQ, 2)
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("Pincer Tactics ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_PincerTactics_ArmorAbsorbsTheDamage(t *testing.T) {
	// Covers: FR-REP-004
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{Armor: 1}))
	foeHQ := s.G.Players[1].HQ
	pincerChoose(s, []*Asset{a}, foeHQ)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	if a.Armor != 0 {
		t.Errorf("the 1 damage removes the 1 Armor first: Armor %d, want 0 (FR-REP-004)", a.Armor)
	}
	s.WantDamage(a, 0)
}

func TestCard_PincerTactics_DamageTriggersUnbowed(t *testing.T) {
	// Covers: FR-KWD-002a
	// Allshan, Chainbreaker Revenant: Unbowed gains it 2 armor.
	s := NewScene(t)
	al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	pincerChoose(s, []*Asset{al}, s.G.Players[1].HQ)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	s.WantDamage(al, 1)
	if al.Armor != 2 {
		t.Errorf("Unbowed triggers once when the unit survives the 1 damage: Armor %d, want 2 (FR-KWD-002a)", al.Armor)
	}
}

func TestCard_PincerTactics_TargetTimeoutsTakeFixedOrder(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{}))
	b := s.Put(1, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	pincerChoose(s, nil, nil)
	s.Do(EnactAction(EnactFor(s, "Pincer Tactics")))
	s.WantDamage(a, 0)
	s.WantDamage(b, 0)
	s.WantDamage(s.G.Players[0].HQ, 2)
	s.WantDamage(s.G.Players[1].HQ, 0)
}

func TestCard_PincerTactics_PaysThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s := NewScene(t)
	inst := EnactFor(s, "Pincer Tactics")
	s.G.Players[0].Tac = 2
	if OffersEnact(s.G, inst) {
		t.Errorf("with 2 Tactics, Pincer Tactics costing 3 is not offered (FR-MNV-001)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("a rejected Enact leaves the card in hand (FR-MNV-001)")
	}
	s.G.Players[0].Tac = 4
	pincerChoose(s, []*Asset{}, s.G.Players[1].HQ)
	s.Do(EnactAction(inst))
	if p := s.G.Players[0]; p.Tac != 1 || p.Req != 3 {
		t.Errorf("enacting costs 3 Tactics and no Requisition: pool R%d T%d, want R3 T1 (FR-MNV-001)", p.Req, p.Tac)
	}
}

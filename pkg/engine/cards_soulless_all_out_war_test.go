package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0340: All-Out War (Soulless Maneuver, R3 T3): "Discard your
// hand. Then: - Chosen allied asset gets +X power until end of turn, where X
// is the number of cards discarded this way. - Scratch X. - Regroup all
// Scratch Company units in your Reserves." The real card is loaded from
// data/cards. Player 0 enacts it and is the active player. While it resolves
// the Maneuver is on the stack, not in the hand.

const aowName = "All-Out War"

// aowScene gives player 0 a hand of n known cards, then the real Maneuver, and
// sets the pool at R3 T3. It returns the n known cards.
func aowScene(t *testing.T, n int) (s *Scene, m *Instance, hand []*Instance) {
	t.Helper()
	s = NewScene(t)
	hand = s.HandOf(0, n)
	m = s.GivePaid(0, s.Card(aowName), 3, 3)
	return s, m, hand
}

func aowNoHandAsk(t *testing.T, s *Scene) {
	t.Helper()
	if n := len(AskedKind(s, 0, DecideHand)); n != 0 {
		t.Errorf("a hand of exactly the number discarded is discarded without asking: %d hand decisions (FR-MOD-001)", n)
	}
}

// aowFaceDown is the set of p's face-down Reserves assets.
func aowFaceDown(p *Player) map[*Asset]bool {
	m := map[*Asset]bool{}
	for _, a := range p.Reserves {
		if a.FaceDown {
			m[a] = true
		}
	}
	return m
}

// aowNewScratch returns p's face-down Reserves assets not in before.
func aowNewScratch(p *Player, before map[*Asset]bool) []*Asset {
	var out []*Asset
	for _, a := range p.Reserves {
		if a.FaceDown && !before[a] {
			out = append(out, a)
		}
	}
	return out
}

func TestCard_AllOutWar_DiscardsTheHandAndAddsThatMuchPower(t *testing.T) {
	// Covers: SVY-R58, FR-LAY-001, FR-LAY-003, FR-MOD-001, FR-MNV-001
	s, m, hand := aowScene(t, 3)
	u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
	ChooseAsset(s, u)
	s.Do(EnactAction(m))
	p := s.G.Players[0]
	if len(p.Hand) != 0 {
		t.Errorf("the hand is empty after discarding it: %d cards left (FR-MOD-001)", len(p.Hand))
	}
	for i, c := range hand {
		if !InDiscardPile(p, c) {
			t.Errorf("hand card %d is in its owner's discard pile (FR-MOD-001)", i)
		}
	}
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("All-Out War goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
	aowNoHandAsk(t, s)
	s.WantPower(u, 5, "X is the 3 cards discarded, added to power 2; the Maneuver itself is not counted (SVY-R58)")
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Maneuver costs R3 T3, leaving an empty pool: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
	s.EndTurn()
	s.WantPower(u, 2, "until end of turn expires in Sub-Phase 4c (FR-LAY-003)")
}

func TestCard_AllOutWar_ScratchesXAndRegroupsThem(t *testing.T) {
	// Covers: FR-KWD-002m, FR-ZON-005, FR-KWD-002n, SVY-R3
	s, m, _ := aowScene(t, 2)
	tops := s.OnTop(0, Vanilla("Top 1", "Top 2", "Top 3")...)
	p := s.G.Players[0]
	deck, from := len(p.Deck), len(s.G.Log)
	before := aowFaceDown(p)
	ChooseAsset(s, p.HQ)
	s.Do(EnactAction(m))
	news := aowNewScratch(p, before)
	if len(news) != 2 {
		t.Fatalf("Scratch X with X = 2 makes two new face-down Scratch Companies in Reserves: %d (FR-KWD-002m, FR-ZON-005)", len(news))
	}
	for i := 0; i < 2; i++ {
		if !Scratched(p, tops[i]) {
			t.Errorf("top card %d became a Scratch Company (FR-KWD-002m)", i)
		}
	}
	if Scratched(p, tops[2]) {
		t.Errorf("only two cards are scratched; the third stays on the deck (FR-KWD-002m)")
	}
	if got := deck - len(p.Deck); got != 2 {
		t.Errorf("the deck lost %d cards, want 2 (FR-KWD-002m)", got)
	}
	if len(p.Deck) == 0 || p.Deck[0] != tops[2] {
		t.Errorf("the third known card is now on top of the deck (FR-KWD-002m)")
	}
	ready := map[int]int{}
	for _, e := range EffectEvents(s.G, from, EventReady) {
		ready[e.Target]++
	}
	for i, a := range news {
		if a.Exhausted {
			t.Errorf("new Scratch Company %d is Readied by the Regroup clause, which finds it itself (FR-KWD-002n, SVY-R3)", i)
		}
		if ready[a.ID] != 1 {
			t.Errorf("new Scratch Company %d: %d ready events, want 1 (FR-KWD-002n)", i, ready[a.ID])
		}
	}
	if n := len(EffectEvents(s.G, from, EventReady)); n != 2 {
		t.Errorf("%d ready events, want 2 (FR-KWD-002n)", n)
	}
}

func TestCard_AllOutWar_RegroupsOnlyAlliedScratchCompaniesInReserves(t *testing.T) {
	// Covers: FR-KWD-002n, SVY-R57, FR-TGT-001
	s, m, _ := aowScene(t, 0)
	p := s.G.Players[0]
	r1, r2 := s.PutScratch(0), s.PutScratch(0)
	ready := s.PutScratch(0)
	ready.Exhausted = false
	main := s.PutScratch(0)
	s.MoveTo(main, ZoneMainTheater)
	main.Exhausted = true
	faceUp := Exhausted(s.Put(0, ZoneReserves, Unit("Face Up", 1, 1, ability.Keywords{})))
	foe := s.PutScratch(1)
	ChooseAsset(s, p.HQ)
	from := len(s.G.Log)
	s.Do(EnactAction(m))
	if r1.Exhausted || r2.Exhausted {
		t.Errorf("both Exhausted Scratch Companies in the caster's Reserves are Readied (FR-KWD-002n)")
	}
	evs := EffectEvents(s.G, from, EventReady)
	if len(evs) != 2 {
		t.Errorf("%d ready events, want exactly 2 (FR-KWD-002n)", len(evs))
	}
	for _, e := range evs {
		if e.Target == ready.ID {
			t.Errorf("a Readied Scratch Company stays Readied and logs nothing (SVY-R57)")
		}
	}
	if ready.Exhausted {
		t.Errorf("the already Readied Scratch Company stays Readied (SVY-R57)")
	}
	if !main.Exhausted {
		t.Errorf("a Scratch Company in the Main Theater is not in Reserves, so stays Exhausted (FR-TGT-001)")
	}
	if !faceUp.Exhausted {
		t.Errorf("a face-up unit is not a Scratch Company, so stays Exhausted (FR-TGT-001)")
	}
	if !foe.Exhausted {
		t.Errorf("an opponent's Scratch Company is not allied, so stays Exhausted (FR-TGT-001)")
	}
}

func TestCard_AllOutWar_EmptyHandAddsNothingAndScratchesNothing(t *testing.T) {
	// Covers: FR-MOD-001, FR-MNV-001, SVY-R58
	s, m, _ := aowScene(t, 0)
	u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
	p := s.G.Players[0]
	deck, res := len(p.Deck), len(p.Reserves)
	if !OffersEnact(s.G, m) {
		t.Fatalf("an empty hand besides the Maneuver does not stop the Enact (FR-MNV-001)")
	}
	ChooseAsset(s, u)
	s.Do(EnactAction(m))
	s.WantPower(u, 2, "X is 0, so nothing is added (SVY-R58)")
	if len(p.Deck) != deck || len(p.Reserves) != res {
		t.Errorf("Scratch 0 changes neither deck nor Reserves: deck %d -> %d, Reserves %d -> %d (FR-KWD-002m)", deck, len(p.Deck), res, len(p.Reserves))
	}
	if len(p.Discard) != 1 || !InDiscardPile(p, m) {
		t.Errorf("only All-Out War is in the discard pile: %v (FR-MNV-001)", DiscardNames(p))
	}
	aowNoHandAsk(t, s)
}

func TestCard_AllOutWar_OffersEveryAlliedAssetAndAHeadquartersMayBeChosen(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R58
	s, m, _ := aowScene(t, 2)
	var want []*Asset
	for pl := PlayerID(0); pl <= 1; pl++ {
		main := s.Put(pl, ZoneMainTheater, Unit("Main", 1, 5, ability.Keywords{}))
		res := Exhausted(s.Put(pl, ZoneReserves, Unit("Reserve", 1, 5, ability.Keywords{})))
		wall := s.Put(pl, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
		sc := Exhausted(s.PutScratch(pl))
		if pl == 0 {
			want = append(want, s.G.Players[0].HQ, main, res, wall, sc)
		}
	}
	hq0 := s.G.Players[0].HQ
	ChooseAsset(s, hq0)
	s.Do(EnactAction(m))
	d := TargetAsk(t, s)
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("an exactly-one slot is a mandatory single pick: Min %d Max %d (FR-TGT-001)", d.Min, d.Max)
	}
	WantOptions(t, d, "exactly player 0's Headquarters, unit, reserve unit, structure and Scratch Company (FR-TGT-001)", want...)
	s.WantPower(hq0, 5, "a Headquarters may be chosen: 3 + 2 discarded (SVY-R58)")
}

func TestCard_AllOutWar_TargetGoneSkipsOnlyThePowerClause(t *testing.T) {
	// Covers: FR-TGT-003
	s, m, hand := aowScene(t, 2)
	u := s.Put(0, ZoneMainTheater, Unit("Warrior", 2, 9, ability.Keywords{}))
	s.OnTop(0, Vanilla("Top 1", "Top 2", "Top 3")...)
	p := s.G.Players[0]
	before := aowFaceDown(p)
	ChooseAsset(s, u)
	s.AtPlace(func(e Event) bool { return e.Card == aowName }, func() { StormKill(s, u) })
	from := len(s.G.Log)
	s.Do(EnactAction(m))
	if s.Alive(u) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the Maneuver's placement")
	}
	if n := len(EffectEvents(s.G, from, EventPower)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d power events, want 0 (FR-TGT-003)", n)
	}
	for i, c := range hand {
		if !InDiscardPile(p, c) {
			t.Errorf("hand card %d is discarded: the other clauses resolve (FR-TGT-003)", i)
		}
	}
	news := aowNewScratch(p, before)
	if len(news) != 2 {
		t.Fatalf("Scratch 2 still resolves: %d new Scratch Companies, want 2 (FR-TGT-003)", len(news))
	}
	for i, a := range news {
		if a.Exhausted {
			t.Errorf("new Scratch Company %d is Readied by the Regroup clause (FR-TGT-003)", i)
		}
	}
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("All-Out War goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_AllOutWar_PaysThreeRequisitionAndThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, m, _ := aowScene(t, 0)
	s.SetPool(0, 2, 3)
	if OffersEnact(s.G, m) {
		t.Errorf("the Maneuver costs 3 Requisition: with R2 T3 the Enact is not offered (FR-MNV-001)")
	}
	s.SetPool(0, 3, 2)
	if OffersEnact(s.G, m) {
		t.Errorf("the Maneuver costs 3 Tactics: with R3 T2 the Enact is not offered (FR-MNV-001)")
	}
	s.SetPool(0, 3, 3)
	if !OffersEnact(s.G, m) {
		t.Fatalf("with R3 T3 the Enact is offered (FR-MNV-001)")
	}
	s.Do(EnactAction(m))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R3 T3: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

package engine

import (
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
func aowScene(t *testing.T, n int) (s *scene, m *Instance, hand []*Instance) {
	t.Helper()
	s = newScene(t)
	hand = s.handOf(0, n)
	m = s.givePaid(0, s.card(aowName), 3, 3)
	return s, m, hand
}

func aowNoHandAsk(t *testing.T, s *scene) {
	t.Helper()
	if n := len(askedKind(s, 0, DecideHand)); n != 0 {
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
	u := s.put(0, ZoneMainTheater, unit("Warrior", 2, 9, ability.Keywords{}))
	chooseAsset(s, u)
	s.do(enactAction(m))
	p := s.g.Players[0]
	if len(p.Hand) != 0 {
		t.Errorf("the hand is empty after discarding it: %d cards left (FR-MOD-001)", len(p.Hand))
	}
	for i, c := range hand {
		if !inDiscardPile(p, c) {
			t.Errorf("hand card %d is in its owner's discard pile (FR-MOD-001)", i)
		}
	}
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("All-Out War goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
	aowNoHandAsk(t, s)
	s.wantPower(u, 5, "X is the 3 cards discarded, added to power 2; the Maneuver itself is not counted (SVY-R58)")
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Maneuver costs R3 T3, leaving an empty pool: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
	s.endTurn()
	s.wantPower(u, 2, "until end of turn expires in Sub-Phase 4c (FR-LAY-003)")
}

func TestCard_AllOutWar_ScratchesXAndRegroupsThem(t *testing.T) {
	// Covers: FR-KWD-002m, FR-ZON-005, FR-KWD-002n, SVY-R3
	s, m, _ := aowScene(t, 2)
	tops := s.onTop(0, vanilla("Top 1", "Top 2", "Top 3")...)
	p := s.g.Players[0]
	deck, from := len(p.Deck), len(s.g.Log)
	before := aowFaceDown(p)
	chooseAsset(s, p.HQ)
	s.do(enactAction(m))
	news := aowNewScratch(p, before)
	if len(news) != 2 {
		t.Fatalf("Scratch X with X = 2 makes two new face-down Scratch Companies in Reserves: %d (FR-KWD-002m, FR-ZON-005)", len(news))
	}
	for i := 0; i < 2; i++ {
		if !scratched(p, tops[i]) {
			t.Errorf("top card %d became a Scratch Company (FR-KWD-002m)", i)
		}
	}
	if scratched(p, tops[2]) {
		t.Errorf("only two cards are scratched; the third stays on the deck (FR-KWD-002m)")
	}
	if got := deck - len(p.Deck); got != 2 {
		t.Errorf("the deck lost %d cards, want 2 (FR-KWD-002m)", got)
	}
	if len(p.Deck) == 0 || p.Deck[0] != tops[2] {
		t.Errorf("the third known card is now on top of the deck (FR-KWD-002m)")
	}
	ready := map[int]int{}
	for _, e := range effectEvents(s.g, from, EventReady) {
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
	if n := len(effectEvents(s.g, from, EventReady)); n != 2 {
		t.Errorf("%d ready events, want 2 (FR-KWD-002n)", n)
	}
}

func TestCard_AllOutWar_RegroupsOnlyAlliedScratchCompaniesInReserves(t *testing.T) {
	// Covers: FR-KWD-002n, SVY-R57, FR-TGT-001
	s, m, _ := aowScene(t, 0)
	p := s.g.Players[0]
	r1, r2 := s.putScratch(0), s.putScratch(0)
	ready := s.putScratch(0)
	ready.Exhausted = false
	main := s.putScratch(0)
	s.moveTo(main, ZoneMainTheater)
	main.Exhausted = true
	faceUp := exhausted(s.put(0, ZoneReserves, unit("Face Up", 1, 1, ability.Keywords{})))
	foe := s.putScratch(1)
	chooseAsset(s, p.HQ)
	from := len(s.g.Log)
	s.do(enactAction(m))
	if r1.Exhausted || r2.Exhausted {
		t.Errorf("both Exhausted Scratch Companies in the caster's Reserves are Readied (FR-KWD-002n)")
	}
	evs := effectEvents(s.g, from, EventReady)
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
	u := s.put(0, ZoneMainTheater, unit("Warrior", 2, 9, ability.Keywords{}))
	p := s.g.Players[0]
	deck, res := len(p.Deck), len(p.Reserves)
	if !offersEnact(s.g, m) {
		t.Fatalf("an empty hand besides the Maneuver does not stop the Enact (FR-MNV-001)")
	}
	chooseAsset(s, u)
	s.do(enactAction(m))
	s.wantPower(u, 2, "X is 0, so nothing is added (SVY-R58)")
	if len(p.Deck) != deck || len(p.Reserves) != res {
		t.Errorf("Scratch 0 changes neither deck nor Reserves: deck %d -> %d, Reserves %d -> %d (FR-KWD-002m)", deck, len(p.Deck), res, len(p.Reserves))
	}
	if len(p.Discard) != 1 || !inDiscardPile(p, m) {
		t.Errorf("only All-Out War is in the discard pile: %v (FR-MNV-001)", discardNames(p))
	}
	aowNoHandAsk(t, s)
}

func TestCard_AllOutWar_OffersEveryAlliedAssetAndAHeadquartersMayBeChosen(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R58
	s, m, _ := aowScene(t, 2)
	var want []*Asset
	for pl := PlayerID(0); pl <= 1; pl++ {
		main := s.put(pl, ZoneMainTheater, unit("Main", 1, 5, ability.Keywords{}))
		res := exhausted(s.put(pl, ZoneReserves, unit("Reserve", 1, 5, ability.Keywords{})))
		wall := s.put(pl, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{}))
		sc := exhausted(s.putScratch(pl))
		if pl == 0 {
			want = append(want, s.g.Players[0].HQ, main, res, wall, sc)
		}
	}
	hq0 := s.g.Players[0].HQ
	chooseAsset(s, hq0)
	s.do(enactAction(m))
	d := targetAsk(t, s)
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("an exactly-one slot is a mandatory single pick: Min %d Max %d (FR-TGT-001)", d.Min, d.Max)
	}
	wantOptions(t, d, "exactly player 0's Headquarters, unit, reserve unit, structure and Scratch Company (FR-TGT-001)", want...)
	s.wantPower(hq0, 5, "a Headquarters may be chosen: 3 + 2 discarded (SVY-R58)")
}

func TestCard_AllOutWar_TargetGoneSkipsOnlyThePowerClause(t *testing.T) {
	// Covers: FR-TGT-003
	s, m, hand := aowScene(t, 2)
	u := s.put(0, ZoneMainTheater, unit("Warrior", 2, 9, ability.Keywords{}))
	s.onTop(0, vanilla("Top 1", "Top 2", "Top 3")...)
	p := s.g.Players[0]
	before := aowFaceDown(p)
	chooseAsset(s, u)
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == EventPlace && e.Card == aowName && s.alive(u) {
			stormKill(s, u)
		}
	}
	s.g.obs = r
	from := len(s.g.Log)
	s.do(enactAction(m))
	if s.alive(u) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the Maneuver's placement")
	}
	if n := len(effectEvents(s.g, from, EventPower)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d power events, want 0 (FR-TGT-003)", n)
	}
	for i, c := range hand {
		if !inDiscardPile(p, c) {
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
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("All-Out War goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_AllOutWar_PaysThreeRequisitionAndThreeTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, m, _ := aowScene(t, 0)
	s.setPool(0, 2, 3)
	if offersEnact(s.g, m) {
		t.Errorf("the Maneuver costs 3 Requisition: with R2 T3 the Enact is not offered (FR-MNV-001)")
	}
	s.setPool(0, 3, 2)
	if offersEnact(s.g, m) {
		t.Errorf("the Maneuver costs 3 Tactics: with R3 T2 the Enact is not offered (FR-MNV-001)")
	}
	s.setPool(0, 3, 3)
	if !offersEnact(s.g, m) {
		t.Fatalf("with R3 T3 the Enact is offered (FR-MNV-001)")
	}
	s.do(enactAction(m))
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R3 T3: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

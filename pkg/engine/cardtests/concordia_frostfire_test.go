package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0337: Frostfire Breath (Concordia Maneuver, R0 T2): "Deal 2
// damage to chosen exhausted non-Scratch unit. If the chosen unit is killed
// this way, draw a card." The real card is loaded from data/cards. Player 0
// enacts it and is the active player.

const fbName = "Frostfire Breath"

// fbScene is a scene with the real Maneuver in player 0's hand, the pool at R0
// T2 and a known card on top of player 0's deck.
func fbScene(t *testing.T) (s *Scene, m, top *Instance) {
	t.Helper()
	s = NewScene(t)
	top = s.OnTop(0, Unit("Top Card", 1, 1, ability.Keywords{}))[0]
	m = GivePaid(s, 0, s.Card(fbName), 0, 2)
	return s, m, top
}

// fbEnact enacts m as player 0 and returns the hand and deck sizes of
// player 0 before the enactment (the Maneuver in hand included) and the log
// length before it.
func fbEnact(s *Scene, m *Instance) (hand, deck, logFrom int) {
	p := s.G.Players[0]
	hand, deck, logFrom = len(p.Hand), len(p.Deck), len(s.G.Log)
	s.Do(EnactAction(m))
	return hand, deck, logFrom
}

func fbDestroyEvent(s *Scene, from int, a *Asset) (Event, bool) {
	for _, e := range s.G.Log[from:] {
		if e.Kind == EventDestroy && (e.Source == a.ID || e.Target == a.ID || e.Card == a.Inst.Card.Name) {
			return e, true
		}
	}
	return Event{}, false
}

func TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws(t *testing.T) {
	// Covers: FR-LAY-002, FR-MNV-001
	s, m, top := fbScene(t)
	victim := Exhausted(s.Put(1, ZoneMainTheater, Unit("Victim", 1, 2, ability.Keywords{})))
	other := Exhausted(s.Put(1, ZoneReserves, Unit("Bystander", 1, 5, ability.Keywords{})))
	ChooseAsset(s, victim)
	var seen, topInHandAtDestroy bool
	r := &Recorder{}
	r.OnEvent = func(e Event) {
		if e.Kind == EventDestroy && (e.Source == victim.ID || e.Target == victim.ID || e.Card == victim.Inst.Card.Name) {
			seen = true
			topInHandAtDestroy = InHand(s.G.Players[0], top)
		}
	}
	s.Fx.SetObserver(r)
	hand, deck, from := fbEnact(s, m)
	if len(AskedKind(s, 0, DecideTarget)) != 1 {
		t.Errorf("two legal units, so the target is asked once (FR-MOD-001)")
	}
	WantDrew(t, s, top, hand, deck, true)
	if s.Alive(victim) || !InDiscardPile(s.G.Players[1], victim.Inst) {
		t.Errorf("the unit took 2 damage with Maximum Health 2: destroyed after resolution, into its owner's discard pile (FR-LAY-002)")
	}
	s.WantDamage(other, 0)
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Maneuver costs R0 T2, leaving an empty pool: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
	if _, ok := fbDestroyEvent(s, from, victim); !ok || !seen {
		t.Fatalf("the unit's destroy event is logged: log %v, observed %v", ok, seen)
	}
	if !topInHandAtDestroy {
		t.Errorf("the clause reads lethality before the post-resolution death sweep, so the top card is already in hand when the unit's destroy is logged (FR-LAY-002)")
	}
}

func TestCard_FrostfireBreath_KillsAnExhaustedAlliedUnitAndDraws(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001
	s, m, top := fbScene(t)
	mine := Exhausted(s.Put(0, ZoneMainTheater, Unit("Mine", 1, 2, ability.Keywords{})))
	hand, deck, _ := fbEnact(s, m)
	WantDrew(t, s, top, hand, deck, true)
	if s.Alive(mine) || !InDiscardPile(s.G.Players[0], mine.Inst) {
		t.Errorf("no allegiance is printed, so the caster's own Exhausted unit may be chosen and is destroyed into its owner's discard pile (SVY-R57)")
	}
}

func TestCard_FrostfireBreath_OffersOnlyExhaustedNonScratchUnits(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001
	s, m, _ := fbScene(t)
	var want []*Asset
	for p := PlayerID(0); p <= 1; p++ {
		want = append(want,
			Exhausted(s.Put(p, ZoneMainTheater, Unit("Main", 1, 5, ability.Keywords{}))),
			Exhausted(s.Put(p, ZoneReserves, Unit("Reserve", 1, 5, ability.Keywords{}))))
		s.Put(p, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
		Exhausted(s.PutScratch(p))
		Exhausted(s.Put(p, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{})))
		Exhausted(s.G.Players[p].HQ)
	}
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(m))
	d := TargetAsk(t, s)
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("an exactly-one slot is a mandatory single pick: Min %d Max %d (FR-TGT-001)", d.Min, d.Max)
	}
	WantOptions(t, d, "exactly the Exhausted non-Scratch units of both players; not Readied units, Scratch Companies, structures or Headquarters (SVY-R57, FR-TGT-001)", want...)
}

func TestCard_FrostfireBreath_NotEnactableWithoutAnExhaustedNonScratchUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s, m, _ := fbScene(t)
	var foe *Asset
	for p := PlayerID(0); p <= 1; p++ {
		u := s.Put(p, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
		if p == 1 {
			foe = u
		}
		Exhausted(s.PutScratch(p))
		Exhausted(s.Put(p, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{})))
		Exhausted(s.G.Players[p].HQ)
	}
	if OffersEnact(s.G, m) {
		t.Errorf("an exactly-one slot needs a legal entity: with no Exhausted non-Scratch unit the Enact is not offered (SVY-R29)")
	}
	foe.Exhausted = true
	if !OffersEnact(s.G, m) {
		t.Errorf("with an Exhausted enemy unit the slot has a legal entity, so the Enact is offered (SVY-R29)")
	}
}

func TestCard_FrostfireBreath_SurvivorDrawsNothing(t *testing.T) {
	// Covers: FR-LAY-002
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Sturdy", 1, 3, ability.Keywords{})))
	hand, deck, _ := fbEnact(s, m)
	if !s.Alive(u) {
		t.Errorf("a unit with Health 3 survives 2 damage (FR-ZON-002)")
	}
	s.WantDamage(u, 2)
	WantDrew(t, s, top, hand, deck, false)
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_EarlierDamageCountsTowardTheKill(t *testing.T) {
	// Covers: FR-LAY-002
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Wounded", 1, 3, ability.Keywords{})))
	u.Damage = 1
	hand, deck, _ := fbEnact(s, m)
	if s.Alive(u) || !InDiscardPile(s.G.Players[1], u.Inst) {
		t.Errorf("1 earlier damage plus 2 meets Health 3: the unit is destroyed after resolution (FR-LAY-002)")
	}
	WantDrew(t, s, top, hand, deck, true)
}

func TestCard_FrostfireBreath_ArmorAbsorbsSoNothingIsDrawn(t *testing.T) {
	// Covers: FR-REP-004, FR-LAY-002
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Armored", 1, 2, ability.Keywords{})))
	u.Armor = 1
	hand, deck, _ := fbEnact(s, m)
	if !s.Alive(u) {
		t.Errorf("Armor absorbs one of the 2 damage, so a Health 2 unit survives (FR-REP-004 Stage 4)")
	}
	s.WantDamage(u, 1)
	if u.Armor != 0 {
		t.Errorf("the Armor is used up absorbing the damage: %d left (FR-REP-004 Stage 4)", u.Armor)
	}
	WantDrew(t, s, top, hand, deck, false)
}

func TestCard_FrostfireBreath_RedirectedDamageDrawsNothing(t *testing.T) {
	// Covers: FR-REP-004, FR-LAY-002
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Chosen", 1, 1, ability.Keywords{})))
	red := s.Put(1, ZoneMainTheater, Redirector("Cloud", 2, ability.Keywords{}))
	hand, deck, _ := fbEnact(s, m)
	s.WantDamage(u, 0)
	if !s.Alive(u) {
		t.Errorf("the chosen unit takes no damage, so it survives (FR-REP-004 Stage 1)")
	}
	if s.Alive(red) {
		t.Errorf("the redirector took the lethal 2 damage and is destroyed after resolution (FR-REP-004 Stage 1)")
	}
	WantDrew(t, s, top, hand, deck, false)
}

func TestCard_FrostfireBreath_TargetReadiedBeforeResolutionIsSkipped(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R57
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Chosen", 1, 2, ability.Keywords{})))
	r := &Recorder{}
	r.OnEvent = func(e Event) {
		if e.Kind == EventPlace && e.Card == fbName {
			u.Exhausted = false
		}
	}
	s.Fx.SetObserver(r)
	hand, deck, from := fbEnact(s, m)
	if u.Exhausted {
		t.Fatalf("setup: the chosen unit should have been readied at the Maneuver's placement")
	}
	s.WantDamage(u, 0)
	if n := len(EffectEvents(s.G, from, EventDamage)); n != 0 {
		t.Errorf("a target that no longer meets the criterion is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	WantDrew(t, s, top, hand, deck, false)
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s, m, top := fbScene(t)
	u := Exhausted(s.Put(1, ZoneMainTheater, Unit("Chosen", 1, 2, ability.Keywords{})))
	s.AtPlace(func(e Event) bool { return e.Card == fbName }, func() { StormKill(s, u) })
	hand, deck, from := fbEnact(s, m)
	if s.Alive(u) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the Maneuver's placement")
	}
	if n := len(EffectEvents(s.G, from, EventDamage)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	WantDrew(t, s, top, hand, deck, false)
	if !InDiscardPile(s.G.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_PaysZeroRequisitionAndTwoTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, m, _ := fbScene(t)
	Exhausted(s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{})))
	s.SetPool(0, 5, 1)
	if OffersEnact(s.G, m) {
		t.Errorf("the Maneuver costs 2 Tactics: with R5 T1 the Enact is not offered (FR-MNV-001)")
	}
	s.SetPool(0, 0, 2)
	if !OffersEnact(s.G, m) {
		t.Fatalf("with R0 T2 the Enact is offered (FR-MNV-001)")
	}
	s.Do(EnactAction(m))
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R0 T2: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

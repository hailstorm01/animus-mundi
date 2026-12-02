package engine

import (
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
func fbScene(t *testing.T) (s *scene, m, top *Instance) {
	t.Helper()
	s = newScene(t)
	top = s.onTop(0, unit("Top Card", 1, 1, ability.Keywords{}))[0]
	m = s.givePaid(0, s.card(fbName), 0, 2)
	return s, m, top
}

// fbEnact enacts m as player 0 and returns the hand and deck sizes of
// player 0 before the enactment (the Maneuver in hand included) and the log
// length before it.
func fbEnact(s *scene, m *Instance) (hand, deck, logFrom int) {
	p := s.g.Players[0]
	hand, deck, logFrom = len(p.Hand), len(p.Deck), len(s.g.Log)
	s.do(enactAction(m))
	return hand, deck, logFrom
}

func fbDestroyEvent(s *scene, from int, a *Asset) (Event, bool) {
	for _, e := range s.g.Log[from:] {
		if e.Kind == EventDestroy && (e.Source == a.ID || e.Target == a.ID || e.Card == a.Inst.Card.Name) {
			return e, true
		}
	}
	return Event{}, false
}

func TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws(t *testing.T) {
	// Covers: FR-LAY-002, FR-MNV-001
	s, m, top := fbScene(t)
	victim := exhausted(s.put(1, ZoneMainTheater, unit("Victim", 1, 2, ability.Keywords{})))
	other := exhausted(s.put(1, ZoneReserves, unit("Bystander", 1, 5, ability.Keywords{})))
	chooseAsset(s, victim)
	var seen, topInHandAtDestroy bool
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == EventDestroy && (e.Source == victim.ID || e.Target == victim.ID || e.Card == victim.Inst.Card.Name) {
			seen = true
			topInHandAtDestroy = inHand(s.g.Players[0], top)
		}
	}
	s.g.obs = r
	hand, deck, from := fbEnact(s, m)
	if len(targetAsks(s.asked(0))) != 1 {
		t.Errorf("two legal units, so the target is asked once (FR-MOD-001)")
	}
	wantDrew(t, s, top, hand, deck, true)
	if s.alive(victim) || !inDiscardPile(s.g.Players[1], victim.Inst) {
		t.Errorf("the unit took 2 damage with Maximum Health 2: destroyed after resolution, into its owner's discard pile (FR-LAY-002)")
	}
	s.wantDamage(other, 0)
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Maneuver costs R0 T2, leaving an empty pool: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
	if !inDiscardPile(s.g.Players[0], m) {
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
	mine := exhausted(s.put(0, ZoneMainTheater, unit("Mine", 1, 2, ability.Keywords{})))
	hand, deck, _ := fbEnact(s, m)
	wantDrew(t, s, top, hand, deck, true)
	if s.alive(mine) || !inDiscardPile(s.g.Players[0], mine.Inst) {
		t.Errorf("no allegiance is printed, so the caster's own Exhausted unit may be chosen and is destroyed into its owner's discard pile (SVY-R57)")
	}
}

func TestCard_FrostfireBreath_OffersOnlyExhaustedNonScratchUnits(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001
	s, m, _ := fbScene(t)
	var want []*Asset
	for p := PlayerID(0); p <= 1; p++ {
		want = append(want,
			exhausted(s.put(p, ZoneMainTheater, unit("Main", 1, 5, ability.Keywords{}))),
			exhausted(s.put(p, ZoneReserves, unit("Reserve", 1, 5, ability.Keywords{}))))
		s.put(p, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
		exhausted(s.putScratch(p))
		exhausted(s.put(p, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{})))
		exhausted(s.g.Players[p].HQ)
	}
	s.script(0, Answer{Picks: []int{0}})
	s.do(enactAction(m))
	d := targetAsk(t, s)
	if d.Min != 1 || d.Max != 1 {
		t.Errorf("an exactly-one slot is a mandatory single pick: Min %d Max %d (FR-TGT-001)", d.Min, d.Max)
	}
	wantOptions(t, d, "exactly the Exhausted non-Scratch units of both players; not Readied units, Scratch Companies, structures or Headquarters (SVY-R57, FR-TGT-001)", want...)
}

func TestCard_FrostfireBreath_NotEnactableWithoutAnExhaustedNonScratchUnit(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s, m, _ := fbScene(t)
	var foe *Asset
	for p := PlayerID(0); p <= 1; p++ {
		u := s.put(p, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
		if p == 1 {
			foe = u
		}
		exhausted(s.putScratch(p))
		exhausted(s.put(p, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{})))
		exhausted(s.g.Players[p].HQ)
	}
	if offersEnact(s.g, m) {
		t.Errorf("an exactly-one slot needs a legal entity: with no Exhausted non-Scratch unit the Enact is not offered (SVY-R29)")
	}
	foe.Exhausted = true
	if !offersEnact(s.g, m) {
		t.Errorf("with an Exhausted enemy unit the slot has a legal entity, so the Enact is offered (SVY-R29)")
	}
}

func TestCard_FrostfireBreath_SurvivorDrawsNothing(t *testing.T) {
	// Covers: FR-LAY-002
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Sturdy", 1, 3, ability.Keywords{})))
	hand, deck, _ := fbEnact(s, m)
	if !s.alive(u) {
		t.Errorf("a unit with Health 3 survives 2 damage (FR-ZON-002)")
	}
	s.wantDamage(u, 2)
	wantDrew(t, s, top, hand, deck, false)
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_EarlierDamageCountsTowardTheKill(t *testing.T) {
	// Covers: FR-LAY-002
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Wounded", 1, 3, ability.Keywords{})))
	u.Damage = 1
	hand, deck, _ := fbEnact(s, m)
	if s.alive(u) || !inDiscardPile(s.g.Players[1], u.Inst) {
		t.Errorf("1 earlier damage plus 2 meets Health 3: the unit is destroyed after resolution (FR-LAY-002)")
	}
	wantDrew(t, s, top, hand, deck, true)
}

func TestCard_FrostfireBreath_ArmorAbsorbsSoNothingIsDrawn(t *testing.T) {
	// Covers: FR-REP-004, FR-LAY-002
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Armored", 1, 2, ability.Keywords{})))
	u.Armor = 1
	hand, deck, _ := fbEnact(s, m)
	if !s.alive(u) {
		t.Errorf("Armor absorbs one of the 2 damage, so a Health 2 unit survives (FR-REP-004 Stage 4)")
	}
	s.wantDamage(u, 1)
	if u.Armor != 0 {
		t.Errorf("the Armor is used up absorbing the damage: %d left (FR-REP-004 Stage 4)", u.Armor)
	}
	wantDrew(t, s, top, hand, deck, false)
}

func TestCard_FrostfireBreath_RedirectedDamageDrawsNothing(t *testing.T) {
	// Covers: FR-REP-004, FR-LAY-002
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Chosen", 1, 1, ability.Keywords{})))
	red := s.put(1, ZoneMainTheater, redirector("Cloud", 2, ability.Keywords{}))
	hand, deck, _ := fbEnact(s, m)
	s.wantDamage(u, 0)
	if !s.alive(u) {
		t.Errorf("the chosen unit takes no damage, so it survives (FR-REP-004 Stage 1)")
	}
	if s.alive(red) {
		t.Errorf("the redirector took the lethal 2 damage and is destroyed after resolution (FR-REP-004 Stage 1)")
	}
	wantDrew(t, s, top, hand, deck, false)
}

func TestCard_FrostfireBreath_TargetReadiedBeforeResolutionIsSkipped(t *testing.T) {
	// Covers: FR-TGT-003, SVY-R57
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Chosen", 1, 2, ability.Keywords{})))
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == EventPlace && e.Card == fbName {
			u.Exhausted = false
		}
	}
	s.g.obs = r
	hand, deck, from := fbEnact(s, m)
	if u.Exhausted {
		t.Fatalf("setup: the chosen unit should have been readied at the Maneuver's placement")
	}
	s.wantDamage(u, 0)
	if n := len(effectEvents(s.g, from, EventDamage)); n != 0 {
		t.Errorf("a target that no longer meets the criterion is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	wantDrew(t, s, top, hand, deck, false)
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_TargetGoneDoesNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s, m, top := fbScene(t)
	u := exhausted(s.put(1, ZoneMainTheater, unit("Chosen", 1, 2, ability.Keywords{})))
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == EventPlace && e.Card == fbName && s.alive(u) {
			stormKill(s, u)
		}
	}
	s.g.obs = r
	hand, deck, from := fbEnact(s, m)
	if s.alive(u) {
		t.Fatalf("setup: the chosen unit should have left the battlefield at the Maneuver's placement")
	}
	if n := len(effectEvents(s.g, from, EventDamage)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	wantDrew(t, s, top, hand, deck, false)
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
	}
}

func TestCard_FrostfireBreath_PaysZeroRequisitionAndTwoTactics(t *testing.T) {
	// Covers: FR-MNV-001
	s, m, _ := fbScene(t)
	exhausted(s.put(1, ZoneMainTheater, unit("Victim", 1, 5, ability.Keywords{})))
	s.setPool(0, 5, 1)
	if offersEnact(s.g, m) {
		t.Errorf("the Maneuver costs 2 Tactics: with R5 T1 the Enact is not offered (FR-MNV-001)")
	}
	s.setPool(0, 0, 2)
	if !offersEnact(s.g, m) {
		t.Fatalf("with R0 T2 the Enact is offered (FR-MNV-001)")
	}
	s.do(enactAction(m))
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the pool is empty after paying R0 T2: R%d T%d (FR-MNV-001)", p.Req, p.Tac)
	}
}

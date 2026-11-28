package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0336 (FR-LAY-002, "killed this way"): Step.IfKilled runs only if
// the damage step just before it made an asset lethal, read as the step
// resolves, before the death sweep. Cards are synthetic. Player 0 is the
// active player and enacts a free Maneuver: a damage step, then "draw 1" with
// IfKilled.

func killedDraw() ability.Step {
	return ability.Step{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}
}

func anyUnitSlot() []ability.Target {
	return []ability.Target{tgt(ability.AllegianceAny, ability.KindUnit, false)}
}

// ikRun enacts, as player 0, a free Maneuver with one any-unit slot that
// picks chosen and runs st. It puts a known card on top of player 0's deck.
// It returns the Maneuver, the top card and player 0's hand and deck sizes
// before the enactment (the Maneuver in hand included).
func ikRun(s *scene, chosen *Asset, st ...ability.Step) (m, top *Instance, hand, deck int) {
	top = s.onTop(0, unit("Top Card", 1, 1, ability.Keywords{}))[0]
	m = s.give(0, maneuver("Killing Blow", 0, 0, ability.Effect{Targets: anyUnitSlot(), Steps: st}))
	chooseAsset(s, chosen)
	p := s.g.Players[0]
	hand, deck = len(p.Hand), len(p.Deck)
	s.do(enactAction(m))
	return m, top, hand, deck
}

func wantDrew(t *testing.T, s *scene, top *Instance, hand, deck int, drew bool) {
	t.Helper()
	p := s.g.Players[0]
	if drew {
		if !inHand(p, top) || len(p.Hand) != hand || len(p.Deck) != deck-1 {
			t.Errorf("the IfKilled draw runs: the top card is in hand, hand %d -> %d (Maneuver left, one drawn), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
		}
		return
	}
	if inHand(p, top) || len(p.Hand) != hand-1 || len(p.Deck) != deck {
		t.Errorf("the IfKilled draw is skipped: hand %d -> %d (only the Maneuver left), deck %d -> %d (FR-LAY-002)", hand, len(p.Hand), deck, len(p.Deck))
	}
}

func TestFR_LAY_002_IfKilledRunsWhenTheDamageIsLethal(t *testing.T) {
	// Covers: FR-LAY-002
	s := newScene(t)
	u := s.put(1, ZoneMainTheater, unit("Victim", 1, 2, ability.Keywords{}))
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	wantDrew(t, s, top, hand, deck, true)
	if s.alive(u) || !inDiscardPile(s.g.Players[1], u.Inst) {
		t.Errorf("the lethal unit is destroyed after resolution and goes to its owner's discard pile (FR-LAY-002, FR-ZON-002)")
	}
}

func TestFR_LAY_002_IfKilledSkipsWhenTheUnitSurvives(t *testing.T) {
	// Covers: FR-LAY-002
	s := newScene(t)
	u := s.put(1, ZoneMainTheater, unit("Survivor", 1, 3, ability.Keywords{}))
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	wantDrew(t, s, top, hand, deck, false)
	if !s.alive(u) {
		t.Errorf("a unit with Health 3 survives 2 damage (FR-ZON-002)")
	}
	s.wantDamage(u, 2)
}

func TestFR_LAY_002_IfKilledCountsEarlierDamage(t *testing.T) {
	// Covers: FR-LAY-002
	s := newScene(t)
	u := s.put(1, ZoneMainTheater, unit("Wounded", 1, 4, ability.Keywords{}))
	u.Damage = 2
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	wantDrew(t, s, top, hand, deck, true)
}

func TestFR_LAY_002_IfKilledSkipsWhenArmorAbsorbsTheKill(t *testing.T) {
	// Covers: FR-LAY-002, FR-REP-004
	s := newScene(t)
	u := s.put(1, ZoneMainTheater, unit("Armored", 1, 2, ability.Keywords{}))
	u.Armor = 1
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	wantDrew(t, s, top, hand, deck, false)
	if !s.alive(u) {
		t.Errorf("Armor absorbs one of the 2 damage, so a Health 2 unit survives (FR-REP-004 Stage 4)")
	}
	s.wantDamage(u, 1)
}

func TestFR_LAY_002_IfKilledRunsEvenWhenAReplacementSavesTheUnit(t *testing.T) {
	// Covers: FR-LAY-002, FR-REP-001
	s := newScene(t)
	saver := structure("Rescuer", 0, 5, ability.Keywords{})
	saver.Ability = &ability.Def{Replacements: []ability.Replacement{{
		Event:  ability.WouldBeDestroyed,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit},
		Steps:  []ability.Step{{Op: ability.OpReturnToHand, Subject: ability.SubjectReplaced}},
	}}}
	s.put(1, ZoneMainTheater, saver)
	u := s.put(1, ZoneMainTheater, unit("Victim", 1, 2, ability.Keywords{}))
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	wantDrew(t, s, top, hand, deck, true)
	if s.alive(u) || !inHand(s.g.Players[1], u.Inst) || inDiscardPile(s.g.Players[1], u.Inst) {
		t.Errorf("the destruction replacement returns the unit to player 1's hand, not the discard pile (FR-REP-001)")
	}
}

func TestFR_LAY_002_IfKilledSkipsWhenTheDamageIsRedirected(t *testing.T) {
	// Covers: FR-LAY-002, FR-REP-004
	s := newScene(t)
	u := s.put(0, ZoneMainTheater, unit("Chosen", 1, 1, ability.Keywords{}))
	red := s.put(0, ZoneMainTheater, redirector("Cloud", 2, ability.Keywords{}))
	_, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	s.wantDamage(u, 0)
	if !s.alive(u) {
		t.Errorf("the chosen unit takes no damage, so it survives (FR-REP-004 Stage 1)")
	}
	if s.alive(red) {
		t.Errorf("the redirector took the lethal 2 damage and is destroyed after resolution (FR-REP-004 Stage 1)")
	}
	wantDrew(t, s, top, hand, deck, false)
}

func TestFR_LAY_002_IfKilledRunsOnceWhenOneOfSeveralIsLethal(t *testing.T) {
	// Covers: FR-LAY-002
	opp := ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	run := func(h1, h2, h3 int) (s *scene, us []*Asset, top, second *Instance) {
		s = newScene(t)
		us = []*Asset{
			s.put(1, ZoneMainTheater, unit("A", 1, h1, ability.Keywords{})),
			s.put(1, ZoneMainTheater, unit("B", 1, h2, ability.Keywords{})),
			s.put(1, ZoneReserves, unit("C", 1, h3, ability.Keywords{})),
		}
		ins := s.onTop(0, unit("Top One", 1, 1, ability.Keywords{}), unit("Top Two", 1, 1, ability.Keywords{}))
		s.enactWith(nil, allDamage(2, opp), killedDraw())
		return s, us, ins[0], ins[1]
	}
	s, us, top, second := run(2, 2, 5)
	p := s.g.Players[0]
	if len(p.Hand) != 1 || !inHand(p, top) || inHand(p, second) {
		t.Errorf("the draw's Amount is 1 however many died: want exactly the top card in hand, got hand size %d (FR-LAY-002)", len(p.Hand))
	}
	if s.alive(us[0]) || s.alive(us[1]) || !s.alive(us[2]) {
		t.Errorf("the two Health 2 units are destroyed and the Health 5 unit is not (FR-ZON-002)")
	}
	s, _, top, _ = run(5, 5, 5)
	p = s.g.Players[0]
	if len(p.Hand) != 0 || inHand(p, top) {
		t.Errorf("no unit is made lethal, so the IfKilled draw is skipped: hand size %d (FR-LAY-002)", len(p.Hand))
	}
}

func TestFR_LAY_002_IfKilledNeedsTheStepJustBeforeToMakeItLethal(t *testing.T) {
	// Covers: FR-LAY-002
	cases := []struct {
		name         string
		health       int
		first, later int
		drew         bool
	}{
		{"the second step makes it lethal", 3, 1, 2, true},
		{"the first step made it lethal, the second did not", 2, 2, 1, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newScene(t)
			u := s.put(1, ZoneMainTheater, unit("Victim", 1, c.health, ability.Keywords{}))
			_, top, hand, deck := ikRun(s, u, dmgTo(c.first, 0), dmgTo(c.later, 0), killedDraw())
			wantDrew(t, s, top, hand, deck, c.drew)
			if s.alive(u) || !inDiscardPile(s.g.Players[1], u.Inst) {
				t.Errorf("the unit is destroyed after resolution (FR-ZON-002)")
			}
		})
	}
}

func TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone(t *testing.T) {
	// Covers: FR-LAY-002, FR-TGT-003
	s := newScene(t)
	u := s.put(1, ZoneMainTheater, unit("Victim", 1, 2, ability.Keywords{}))
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && e.Card == "Killing Blow" && s.alive(u) {
			s.g.removeFromBattlefield(u)
		}
	}
	s.g.obs = r
	m, top, hand, deck := ikRun(s, u, dmgTo(2, 0), killedDraw())
	if s.alive(u) {
		t.Fatalf("setup: the target should have left the battlefield at the Maneuver's placement")
	}
	if n := len(effectEvents(s.g, 0, EventDamage)); n != 0 {
		t.Errorf("a target that is gone is skipped: %d damage events, want 0 (FR-TGT-003)", n)
	}
	wantDrew(t, s, top, hand, deck, false)
	if !inDiscardPile(s.g.Players[0], m) {
		t.Errorf("the Maneuver still goes to its owner's discard pile (FR-TGT-003)")
	}
}

package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// The other tests of this file are in ruletests/rules_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

// ---- Rulings KIM-J01, S03, S04 (2026-10-19) ----

func TestFR_CBT_002_CommittedAttackIgnoresLaterGuardianAndEthereal(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Target", 0, 9, ability.Keywords{}))
	declareThen(s, s.Attack(att, def), func() {
		s.Put(1, ZoneMainTheater, Unit("Late Bodyguard", 0, 9, ability.Keywords{Guardian: true}))
		def.Inst.Card.Keywords.Ethereal = true
	})
	s.WantDamage(def, 3)
}

// Covers: FR-LAY-002
func TestFR_WIN_001_EmptyDeckLossWaitsForTheDeathSweep(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneReserves, Unit("Walker", 1, 1, ability.Keywords{}))
	s.G.Players[1].Deck = nil
	s.G.Draw(1, 1) // as if an effect made the opponent draw mid-resolution
	if s.G.Outcome.Over {
		t.Fatal("empty-deck draw ended the match before a death sweep")
	}
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: u.ID})
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 0 {
		t.Fatalf("outcome = %+v, want player 0 wins", o)
	}
}

func TestFR_CBT_003_HeadquartersDefeatAndEmptyDeckAtOneSweepIsMatchDraw(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneReserves, Unit("Walker", 1, 1, ability.Keywords{}))
	s.G.Players[0].HQ.Damage = 20
	s.G.Players[1].Deck = nil
	s.G.Draw(1, 1)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: u.ID})
	if o := s.G.Outcome; !o.Over || !o.Draw {
		t.Fatalf("outcome = %+v, want Match Draw", o)
	}
}

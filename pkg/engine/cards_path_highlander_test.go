package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// Card tests for Brigand Highlander (T-0261), written from the CSV rules text in
// data/cards/units-and-structures-path.csv: Path Unit (Officer, Hammerhand),
// Requisition 1, Tactics 1, Main Theater, 2/3, "Cornered: This unit has +2 power."
// Rules: FR-KWD-002e (Cornered, locked for a simultaneous step), FR-LAY-001
// (a static power bonus is Layer 4), FR-LAY-003 (the lock), FR-CBT-002.

// highlanderCombat puts player 0's Highlander in the Main Theater facing a
// player 1 defender (power 0, Health 20). If cornered, player 1 controls a
// second Main Theater unit, so player 0 has 1 against 2 (FR-KWD-002e);
// otherwise 1 against 1.
func highlanderCombat(t *testing.T, cornered bool) (s *Scene, hl, def *Asset) {
	t.Helper()
	s = NewScene(t)
	hl = s.Put(0, ZoneMainTheater, s.Card("Brigand Highlander"))
	def = s.Put(1, ZoneMainTheater, Unit("Defender", 0, 20, ability.Keywords{}))
	if cornered {
		s.Put(1, ZoneMainTheater, Unit("Second Foe", 0, 5, ability.Keywords{}))
	}
	return s, hl, def
}

// Covers: FR-KWD-002e, FR-LAY-001
func TestCard_BrigandHighlander_PlusTwoPowerOnlyWhileCornered(t *testing.T) {
	s := NewScene(t)
	hl := s.Put(0, ZoneMainTheater, s.Card("Brigand Highlander"))
	s.Put(1, ZoneMainTheater, Unit("Foe", 0, 5, ability.Keywords{}))
	s.WantPower(hl, 2, "1 against 1 is not Cornered, so printed power only")
	second := s.Put(1, ZoneMainTheater, Unit("Second Foe", 0, 5, ability.Keywords{}))
	s.WantPower(hl, 4, "Cornered (1 against 2): printed 2 plus the Cornered +2")
	if got, want := s.G.Keywords(hl), hl.Printed().Keywords; !reflect.DeepEqual(got, want) {
		t.Errorf("the Cornered line grants power only, no keywords, while Cornered: got %+v, want printed %+v", got, want)
	}
	s.MoveTo(second, ZoneReserves)
	s.WantPower(hl, 2, "no longer Cornered once an enemy leaves the Main Theater")
	if got, want := s.G.Keywords(hl), hl.Printed().Keywords; !reflect.DeepEqual(got, want) {
		t.Errorf("the Cornered line grants power only, no keywords, while not Cornered: got %+v, want printed %+v", got, want)
	}
}

// Covers: FR-KWD-002e, FR-LAY-003, FR-CBT-002
func TestCard_BrigandHighlander_CorneredAttackDealsFour(t *testing.T) {
	s, hl, def := highlanderCombat(t, true)
	s.Do(s.Attack(hl, def))
	s.WantDamage(def, 4) // printed 2 plus Cornered +2
}

// Covers: FR-KWD-002e
func TestCard_BrigandHighlander_NotCorneredAttackDealsTwo(t *testing.T) {
	s, hl, def := highlanderCombat(t, false)
	s.Do(s.Attack(hl, def))
	s.WantDamage(def, 2) // printed power only at 1 against 1
}

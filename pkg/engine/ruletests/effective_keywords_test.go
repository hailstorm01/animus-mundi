package ruletests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Tests for T-0178: snapshots and damage events report the target's effective
// keywords, which a rule monitor can read. Each TestEffectiveKeywords_Case<N>
// is Acceptance Case N.

// Case 1: a face-up asset's snapshot and damage events report its keywords, and
// an asset with no keywords reports none.
func TestEffectiveKeywords_Case1_FaceUp(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Att", 3, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Tough Wall", 2, 9, ability.Keywords{Resistant: 1, Stalwart: true}))
	snap := s.G.Snapshot()
	if got, want := SnapOf(t, snap, def.ID).Keywords, (ability.Keywords{Resistant: 1, Stalwart: true}); got != want {
		t.Errorf("defender's snapshot keywords = %+v, want %+v", got, want)
	}
	if got := SnapOf(t, snap, att.ID).Keywords; got != (ability.Keywords{}) {
		t.Errorf("attacker's snapshot keywords = %+v, want none", got)
	}
	s.Do(s.Attack(att, def))
	dmg := DamageEvents(s.G.Log)
	if len(dmg) != 2 {
		t.Fatalf("got %d damage events, want 2", len(dmg))
	}
	if d := dmg[0]; d.Target != def.ID || d.Resistant != 1 || !d.Stalwart {
		t.Errorf("damage to the defender = %+v, want Resistant 1 and Stalwart", d)
	}
	if d := dmg[1]; d.Target != att.ID || d.Resistant != 0 || d.Stalwart {
		t.Errorf("damage to the attacker = %+v, want no Resistant and no Stalwart", d)
	}
}

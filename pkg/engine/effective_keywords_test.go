package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"encoding/json"
	"strings"
	"testing"
)

// The other tests of this file are in ruletests/effective_keywords_test.go.
// The tests below call
// export_test.go names, directly or through harness_whitebox_test.go, so they
// are white-box and stay in pkg/engine (ADR 0011).

// Case 2: effective keywords differ from the card's printed ones when the asset
// is face-down, and the event reports them as the damage lands, not as the last
// snapshot saw them.
func TestEffectiveKeywords_Case2_FaceDownDiffersFromTheCard(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, Unit("Src", 1, 9, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Unit("Tough Wall", 2, 9, ability.Keywords{Resistant: 1, Stalwart: true}))
	if got := SnapOf(t, s.G.Snapshot(), wall.ID).Keywords.Resistant; got != 1 {
		t.Fatalf("face-up snapshot Resistant = %d, want 1", got)
	}
	wall.FaceDown = true
	s.G.DealDamage(src, wall, 3, true)
	dmg := DamageEvents(s.G.Log)
	if len(dmg) != 1 {
		t.Fatalf("got %d damage events, want 1", len(dmg))
	}
	if d := dmg[0]; d.Resistant != 0 || d.Stalwart || d.Amount != 3 {
		t.Errorf("damage to the face-down wall = %+v, want no Resistant, no Stalwart, amount 3", d)
	}
	a := SnapOf(t, s.G.Snapshot(), wall.ID)
	if a.Card != "Tough Wall" {
		t.Errorf("snapshot Card = %q, want the real name", a.Card)
	}
	if want := ScratchFace().Keywords; a.Keywords != want {
		t.Errorf("face-down snapshot keywords = %+v, want the Scratch Company face's %+v", a.Keywords, want)
	}
}

// Case 3: the JSON names, so written logs keep them. A negative Resistant is
// written, and a target with neither keyword writes neither field.
func TestEffectiveKeywords_Case3_JSON(t *testing.T) {
	s := NewScene(t)
	src := s.Put(0, ZoneMainTheater, Unit("Src", 1, 9, ability.Keywords{}))
	frail := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 9, ability.Keywords{Resistant: -1, Stalwart: true}))
	s.G.DealDamage(src, frail, 1, false)
	s.G.DealDamage(frail, src, 1, false)
	dmg := DamageEvents(s.G.Log)
	if len(dmg) != 2 {
		t.Fatalf("got %d damage events, want 2", len(dmg))
	}
	to, err := json.Marshal(dmg[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"resistant":-1`, `"stalwart":true`} {
		if !strings.Contains(string(to), want) {
			t.Errorf("damage to Frail lacks %s: %s", want, to)
		}
	}
	from, err := json.Marshal(dmg[1])
	if err != nil {
		t.Fatal(err)
	}
	for _, not := range []string{"resistant", "stalwart"} {
		if strings.Contains(string(from), not) {
			t.Errorf("damage to Src writes %s: %s", not, from)
		}
	}
	snap, err := json.Marshal(s.G.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if want := `"keywords":{"resistant":-1,"stalwart":true}`; !strings.Contains(string(snap), want) {
		t.Errorf("snapshot lacks %s: %s", want, snap)
	}
	var back Snapshot
	if err := json.Unmarshal(snap, &back); err != nil {
		t.Fatal(err)
	}
	if got, want := SnapOf(t, back, frail.ID).Keywords, (ability.Keywords{Resistant: -1, Stalwart: true}); got != want {
		t.Errorf("snapshot keywords after a round trip = %+v, want %+v", got, want)
	}
}

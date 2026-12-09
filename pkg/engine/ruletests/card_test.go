package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"strings"
	"testing"
)

// 20. RealCard returns the CSV card.
func TestRealCard_ReturnsCSVCard(t *testing.T) {
	c, err := RealCard("Chainbreaker Sneak")
	if err != nil {
		t.Fatal(err)
	}
	if c.Type != TypeUnit || c.Faction != "PATH" || !c.Supported() {
		t.Fatalf("unexpected card: %+v", c)
	}
}

// 21. Each call returns an independent shallow copy.
func TestRealCard_ShallowCopy(t *testing.T) {
	a, err := RealCard("Chainbreaker Sneak")
	if err != nil {
		t.Fatal(err)
	}
	b, err := RealCard("Chainbreaker Sneak")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("RealCard returned the same pointer twice")
	}
	orig := b.Power
	a.Power += 10
	if b.Power != orig {
		t.Fatal("changing one copy changed the other")
	}
}

// 22. Unknown names error, naming the card.
func TestRealCard_UnknownName(t *testing.T) {
	c, err := RealCard("No Such Card")
	if err == nil || c != nil {
		t.Fatalf("got card=%v err=%v, want error", c, err)
	}
	if !strings.Contains(err.Error(), "No Such Card") {
		t.Fatalf("error %q should name the card", err)
	}
}

// 22 (cont.). s.Card returns the real card.
func TestScene_CardHelper(t *testing.T) {
	s := NewScene(t)
	if c := s.Card("Chainbreaker Sneak"); c.Name != "Chainbreaker Sneak" {
		t.Fatalf("got %q", c.Name)
	}
}

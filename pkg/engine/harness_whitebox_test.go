package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"strings"
	"testing"
)

// The helpers in this file call the names export_test.go exposes, so a test
// that uses one is white-box: it stays in pkg/engine (ADR 0011).

func mustLoad(t *testing.T, defs map[string]*ability.Def) map[string]*Card {
	t.Helper()
	cs, err := LoadCardsWithDefs(FixtureDir(t), defs)
	if err != nil {
		t.Fatalf("loadCards: %v", err)
	}
	return cs
}

func wantLoadError(t *testing.T, defs map[string]*ability.Def, mustName ...string) {
	t.Helper()
	cs, err := LoadCardsWithDefs(FixtureDir(t), defs)
	if err == nil {
		t.Fatal("expected an error")
	}
	if cs != nil {
		t.Fatalf("expected nil map, got %d cards", len(cs))
	}
	for _, s := range mustName {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("error %q should mention %q", err, s)
		}
	}
}

// flushedItems flushes the trigger buffer and returns the items it placed.
func flushedItems(s *Scene) []*StackItem {
	s.T.Helper()
	before := len(s.G.Stack)
	s.G.FlushTriggers()
	return append([]*StackItem(nil), s.G.Stack[before:]...)
}

// declareThen declares a, runs between (standing in for Step 2 triggers), then
// resolves the stack.
func declareThen(s *Scene, a Action, between func()) {
	s.T.Helper()
	if err := s.G.Check(a); err != nil {
		s.T.Fatal(err)
	}
	s.G.DeclareAttack(a)
	between()
	s.G.ResolveStack()
}

package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0162: a Filter that asks for any of several printed subtypes, and
// for a Maneuver card in a pile (FR-TGT-001). Cards are synthetic. Pile scenes
// follow pile_target_test.go: player 0 deploys a unit "Source" whose deploy
// trigger has the slot under test, and player 1 is the opponent. Every
// exactly-one slot below has a legal entity on declaration, except the trigger
// clause of TestFR_TGT_001_ManeuverKindMatchesNoAsset, so no test pins the open
// questions of board directive #104.

// fsPileSlot is one target slot over allied cards in a discard pile.
func fsPileSlot(kinds ability.Kinds, subs ...string) ability.Target {
	return ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: kinds, Subtypes: subs, Zone: ability.ZoneDiscard}}
}

// fsFieldSlot is one target slot over opposing assets on the battlefield.
func fsFieldSlot(kinds ability.Kinds, sc ability.ScratchCompany, subs ...string) ability.Target {
	return ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: kinds, Scratch: sc, Subtypes: subs}}
}

// fsAsk runs the deploy trigger "return chosen <slot> to hand", the seat
// answering pick, and returns the single target question's option refs.
func fsAsk(s *Scene, slot ability.Target, pick int) []int {
	s.T.Helper()
	s.Script(0, Answer{Picks: []int{pick}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{slot}, TargetStep(ability.OpReturnToHand, 0)))
	asks := s.Asked(0)
	if len(asks) != 1 {
		s.T.Fatalf("one target question, got %d decisions", len(asks))
	}
	return Refs(asks[0])
}

// fsKillAsk runs the deploy trigger "destroy chosen <slot>", the seat taking
// the first option, and returns the single target question's option refs.
func fsKillAsk(s *Scene, slot ability.Target) []int {
	s.T.Helper()
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{slot}, ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}))
	asks := s.Asked(0)
	if len(asks) != 1 {
		s.T.Fatalf("one target question, got %d decisions", len(asks))
	}
	return Refs(asks[0])
}

func fsWantRefs(t *testing.T, got, want []int, why string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: options got %v, want %v", why, got, want)
	}
}

func fsSorted(xs ...int) []int {
	slices.Sort(xs)
	return xs
}

// fsFivePile is the pile of the first two tests, bottom first: a Fungus card, a
// Plant card, a "Plant, Fungus" card, a card of another subtype and a card with none.
func fsFivePile(s *Scene) []*Instance {
	return s.InDiscard(0,
		WithSubtypes(Unit("Fungus", 1, 1, ability.Keywords{}), "Fungus"),
		WithSubtypes(Unit("Plant", 1, 1, ability.Keywords{}), "Plant"),
		WithSubtypes(Unit("Both", 1, 1, ability.Keywords{}), "Plant", "Fungus"),
		WithSubtypes(Unit("Other", 1, 1, ability.Keywords{}), "Insect"),
		Unit("Bare", 1, 1, ability.Keywords{}))
}

func TestFR_TGT_001_SubtypesMatchAnyOfTheList(t *testing.T) {
	s := NewScene(t)
	p := fsFivePile(s)
	got := fsAsk(s, fsPileSlot(0, "Fungus", "Plant"), 2)
	fsWantRefs(t, got, InstIDs(p[0], p[1], p[2]), "a card carrying at least one listed subtype is listed, any other is not (FR-TGT-001)")
	pl := s.G.Players[0]
	if !InHand(pl, p[2]) || InDiscardPile(pl, p[2]) {
		t.Errorf("the chosen card goes to hand")
	}
	for _, i := range []int{0, 1, 3, 4} {
		if InHand(pl, p[i]) || !InDiscardPile(pl, p[i]) {
			t.Errorf("card %d was not chosen and stays in the discard pile", i)
		}
	}
}

func TestFR_TGT_001_EmptySubtypesIsNoCriterion(t *testing.T) {
	s := NewScene(t)
	p := fsFivePile(s)
	got := fsAsk(s, fsPileSlot(0), 0)
	fsWantRefs(t, got, InstIDs(p...), "with no subtype listed every card matches (FR-TGT-001)")
}

func TestFR_TGT_001_SubtypesAndKindsAreAConjunction(t *testing.T) {
	s := NewScene(t)
	p := s.InDiscard(0,
		WithSubtypes(Unit("Fungus Unit", 1, 1, ability.Keywords{}), "Fungus"),
		WithSubtypes(Structure("Fungus Wall", 0, 3, ability.Keywords{}), "Fungus"),
		WithSubtypes(Unit("Fungus Unit 2", 1, 1, ability.Keywords{}), "Fungus"))
	got := fsAsk(s, fsPileSlot(ability.KindUnit, "Fungus"), 0)
	fsWantRefs(t, got, InstIDs(p[0], p[2]), "a Fungus structure fails the unit criterion, a Fungus unit passes both (FR-TGT-001)")
}

func TestFR_TGT_001_SubtypesAndAllegianceAreAConjunction(t *testing.T) {
	s := NewScene(t)
	mine := s.InDiscard(0, WithSubtypes(Unit("Mine 1", 1, 1, ability.Keywords{}), "Fungus"), WithSubtypes(Unit("Mine 2", 1, 1, ability.Keywords{}), "Fungus"))
	s.InDiscard(1, WithSubtypes(Unit("Theirs", 1, 1, ability.Keywords{}), "Fungus"))
	got := fsAsk(s, fsPileSlot(0, "Fungus"), 0)
	fsWantRefs(t, got, InstIDs(mine...), "a Fungus card in the opponent's pile fails the allied criterion (FR-TGT-001)")
}

func TestFR_TGT_001_SubtypesAndScratchAreAConjunction(t *testing.T) {
	const sc = "Scratch Company"
	tests := []struct {
		name    string
		sc      ability.ScratchCompany
		sub     string
		matches []*Card
		refused []*Card
	}{
		{"infantry and not Scratch", ability.ScratchExcluded, "Infantry",
			[]*Card{WithSubtypes(Unit("Inf A", 1, 1, ability.Keywords{}), "Infantry"), WithSubtypes(Unit("Inf B", 1, 1, ability.Keywords{}), "Infantry")},
			[]*Card{WithSubtypes(Unit("Scratch Inf", 1, 1, ability.Keywords{}), "Infantry", sc), WithSubtypes(Unit("Not Inf", 1, 1, ability.Keywords{}), "Fungus")}},
		{"fungus and Scratch", ability.ScratchOnly, "Fungus",
			[]*Card{WithSubtypes(Unit("Scratch Fungus A", 1, 1, ability.Keywords{}), sc, "Fungus"), WithSubtypes(Unit("Scratch Fungus B", 1, 1, ability.Keywords{}), sc, "Fungus")},
			[]*Card{WithSubtypes(Unit("Scratch Bare", 1, 1, ability.Keywords{}), sc), WithSubtypes(Unit("Fungus", 1, 1, ability.Keywords{}), "Fungus")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			var want []int
			for _, c := range tc.matches {
				want = append(want, s.Put(1, ZoneReserves, c).ID)
			}
			for _, c := range tc.refused {
				s.Put(1, ZoneReserves, c)
			}
			got := fsKillAsk(s, fsFieldSlot(ability.KindUnit, tc.sc, tc.sub))
			fsWantRefs(t, fsSorted(got...), fsSorted(want...), "a unit must pass both the subtype list and the Scratch criterion (FR-TGT-001)")
		})
	}
}

func TestFR_TGT_001_SubtypesReadABattlefieldAsset(t *testing.T) {
	s := NewScene(t)
	a := s.Put(1, ZoneMainTheater, WithSubtypes(Unit("Fungus A", 1, 1, ability.Keywords{}), "Fungus"))
	b := s.Put(1, ZoneReserves, WithSubtypes(Unit("Fungus B", 1, 1, ability.Keywords{}), "Fungus"))
	s.Put(1, ZoneMainTheater, WithSubtypes(Unit("Other", 1, 1, ability.Keywords{}), "Insect"))
	got := fsKillAsk(s, fsFieldSlot(ability.KindUnit, ability.ScratchAny, "Fungus"))
	fsWantRefs(t, fsSorted(got...), fsSorted(a.ID, b.ID), "a battlefield slot lists the units carrying the subtype and no other (FR-TGT-001)")
}

func TestFR_TGT_001_SubtypesReadAFaceDownAssetsFace(t *testing.T) {
	// Covers: FR-ZON-005
	s := NewScene(t)
	a := s.Put(1, ZoneMainTheater, WithSubtypes(Unit("Fungus A", 1, 1, ability.Keywords{}), "Fungus"))
	b := s.Put(1, ZoneMainTheater, WithSubtypes(Unit("Fungus B", 1, 1, ability.Keywords{}), "Fungus"))
	down := s.Put(1, ZoneReserves, WithSubtypes(Unit("Hidden Fungus", 1, 1, ability.Keywords{}), "Fungus"))
	down.FaceDown = true
	down.Exhausted = true
	got := fsKillAsk(s, fsFieldSlot(ability.KindUnit, ability.ScratchAny, "Fungus"))
	fsWantRefs(t, fsSorted(got...), fsSorted(a.ID, b.ID), "a face-down asset has only the Scratch Company face, so its card's Fungus subtype is not read (FR-ZON-005)")
}

func TestFR_TGT_001_PilePickReadsSubtypes(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	p := fsFivePile(s)
	s.ScriptPicks(Answer{Picks: []int{1}})
	pick := PickStep(ability.OpReturnToHand, ability.Filter{Allegiance: ability.AllegianceAllied, Subtypes: []string{"Fungus"}, Zone: ability.ZoneDiscard}, 0)
	s.DeploySource(DeployTriggerWith(false, nil, pick))
	asks := AskedKind(s, 0, DecidePick)
	if len(asks) != 1 {
		t.Fatalf("one pick question, got %d", len(asks))
	}
	fsWantRefs(t, Refs(asks[0]), InstIDs(p[0], p[2]), "the pick offers the cards carrying Fungus only (FR-TGT-001, SVY-R3)")
	pl := s.G.Players[0]
	if !InHand(pl, p[2]) {
		t.Errorf("the card picked returns to hand")
	}
	if InHand(pl, p[0]) || !InDiscardPile(pl, p[0]) {
		t.Errorf("the card not picked stays in the discard pile")
	}
}

// fsManeuverPile is a pile, bottom first: a unit, a Maneuver, a structure, a unit.
func fsManeuverPile(s *Scene) []*Instance {
	return s.InDiscard(0,
		Unit("Unit", 1, 1, ability.Keywords{}),
		Maneuver("Move", 0, 0, Steps()),
		Structure("Wall", 0, 3, ability.Keywords{}),
		Unit("Unit 2", 1, 1, ability.Keywords{}))
}

func TestFR_TGT_001_ManeuverKindListsOnlyManeuverCards(t *testing.T) {
	s := NewScene(t)
	p := fsManeuverPile(s)
	// The Maneuver is the only legal card, so nothing is asked and it is chosen.
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, []ability.Target{fsPileSlot(ability.KindManeuver)}, TargetStep(ability.OpReturnToHand, 0)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("only the Maneuver is a legal card, so nothing is asked: %d decisions (FR-MOD-001 sec. 1)", n)
	}
	pl := s.G.Players[0]
	if !InHand(pl, p[1]) || InDiscardPile(pl, p[1]) {
		t.Errorf("the Maneuver card goes to hand (FR-TGT-001)")
	}
	for _, i := range []int{0, 2, 3} {
		if InHand(pl, p[i]) || !InDiscardPile(pl, p[i]) {
			t.Errorf("card %d is not a Maneuver card and stays in the pile", i)
		}
	}
}

func TestFR_TGT_001_OtherKindsStillRefuseManeuvers(t *testing.T) {
	tests := []struct {
		name  string
		kinds ability.Kinds
		want  []int // indexes into the pile
	}{
		{"unit", ability.KindUnit, []int{0, 3}},
		{"unit or structure", ability.KindUnit | ability.KindStructure, []int{0, 2, 3}},
		{"any", 0, []int{0, 1, 2, 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			p := fsManeuverPile(s)
			var want []int
			for _, i := range tc.want {
				want = append(want, p[i].ID)
			}
			got := fsAsk(s, fsPileSlot(tc.kinds), 0)
			fsWantRefs(t, got, want, "a Maneuver is listed only when Kinds is empty (FR-TGT-001)")
		})
	}
}

func TestFR_TGT_001_ManeuverKindMatchesNoAsset(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	mine := s.Put(0, ZoneMainTheater, Unit("Mine", 1, 1, ability.Keywords{}))
	theirs := s.Put(1, ZoneMainTheater, Unit("Theirs", 1, 1, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Structure("Wall", 0, 3, ability.Keywords{}))
	s.Script(0)
	slot := ability.Target{Filter: ability.Filter{Kinds: ability.KindManeuver}}
	kill := ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}
	s.DeploySource(DeployTriggerWith(false, []ability.Target{slot}, kill, ScratchN(1)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no asset is a Maneuver, so the slot has no legal entity and nothing is asked: %d decisions", n)
	}
	s.WantAlive("a Maneuver slot matches no asset, so its clause does nothing (FR-TGT-003)", mine, theirs, wall)
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Errorf("the rest of the ability still resolves, so Scratch happens: %d Scratch Companies, want 1", n)
	}
}

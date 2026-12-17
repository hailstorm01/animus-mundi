package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0359 (FR-MOD-001 4, FR-ZON-004, SVY-R60): a look lists its
// destinations in printed order (Step.Look), the last taking the rest, and with
// too few cards the earlier destinations fill first. Cards are synthetic.

// lpScene makes the deck exactly cards (cards[0] on top) and has player 0
// enact a costless Maneuver whose one step is a look at amount cards with the
// given parts. It returns the scene, the deck's instances and the size of
// player 0's hand just before the enact.
func lpScene(t *testing.T, amount int, parts []ability.LookPart, cards []*Card, answers ...Answer) (*Scene, []*Instance, int) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, cards...)
	look := ability.Step{Op: ability.OpLookTop, Amount: ability.Value{N: amount}, Look: parts}
	man := s.Give(0, Maneuver("Look Parts", 0, 0, ability.Effect{Steps: []ability.Step{look}}))
	s.Script(0, answers...)
	before := len(s.G.Players[0].Hand)
	s.Do(EnactAction(man))
	return s, insts, before
}

func TestFR_MOD_001_LookPartsListedInPrintedOrder(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R41, SVY-R42
	parts := []ability.LookPart{DeployOnePart, HandOnePart, BottomPart}
	deck := func() []*Card {
		return []*Card{Cost3Unit("A"), BlankManeuver("B"), BlankManeuver("C"), BlankManeuver("D")}
	}
	wantParts := []Part{{Label: "Deploy for free", Min: 0, Max: 1}, {Label: "Into your hand", Min: 1, Max: 1}, {Label: "Bottom of your deck", Min: 1, Max: 2}}
	check := func(t *testing.T, s *Scene) {
		d := WantLookParts(t, s, wantParts)
		if d.Min != 3 || d.Max != 3 {
			t.Errorf("the look takes one pick per looked card, Min = Max = 3: %+v (FR-MOD-001 4)", d)
		}
		wantLabels := []string{
			"Card 1, A: deploy to Reserves", "Card 1, A: deploy to Main Theater", "Card 1, A: into your hand", "Card 1, A: bottom of your deck",
			"Card 2, B: into your hand", "Card 2, B: bottom of your deck",
			"Card 3, C: into your hand", "Card 3, C: bottom of your deck",
		}
		wantPart := []int{0, 0, 1, 2, 1, 2, 1, 2}
		if len(d.Options) != len(wantLabels) {
			t.Fatalf("%d options, want %d: %+v (FR-MOD-001 4)", len(d.Options), len(wantLabels), d.Options)
		}
		for i, o := range d.Options {
			if o.Label != wantLabels[i] || o.Part != wantPart[i] {
				t.Errorf("option %d = {%q part %d}, want {%q part %d} (parts in printed order)", i, o.Label, o.Part, wantLabels[i], wantPart[i])
			}
		}
	}
	t.Run("Answered", func(t *testing.T) {
		// A to the Main Theater (1), B into hand (4), C on the bottom (7).
		s, insts, _ := lpScene(t, 3, parts, deck(), Answer{Picks: []int{1, 4, 7}})
		check(t, s)
		if a := OnField(s.G, insts[0]); a == nil || a.Zone != ZoneMainTheater || a.Controller != 0 || a.FaceDown {
			t.Errorf("A is deployed for free into the Main Theater: %v (FR-TRN-003a 1)", a)
		}
		if !InHand(s.G.Players[0], insts[1]) {
			t.Errorf("B is put into player 0's hand (FR-MOD-001 4)")
		}
		WantDeckOrder(t, s, insts, "C went on the bottom, so the deck is D, C", 3, 2)
	})
	t.Run("TimedOut", func(t *testing.T) {
		s, insts, _ := lpScene(t, 3, parts, deck(), Answer{Timeout: true})
		check(t, s)
		if a := OnField(s.G, insts[0]); a != nil {
			t.Errorf("an optional deploy takes none on a timeout, but A is on the battlefield (SVY-R41)")
		}
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("a timed-out required hand pick takes the top card it may, A (SVY-R41)")
		}
		WantDeckOrder(t, s, insts, "the rest go to the bottom in the order seen, so the deck is D, B, C (SVY-R42)", 3, 1, 2)
	})
}

func TestFR_ZON_004_LookPutsACardIntoTheDiscardPile(t *testing.T) {
	// Covers: FR-ZON-004, FR-MOD-001
	parts := []ability.LookPart{HandOnePart, DiscardOnePart}
	// B hand (0), B discard (1), A hand (2), A discard (3): B into hand, A into the discard pile.
	s, insts, _ := lpScene(t, 2, parts, []*Card{BlankManeuver("B"), DrawOnDiscardUnit("A"), BlankManeuver("D")}, Answer{Picks: []int{0, 3}})
	WantLookParts(t, s, []Part{{Label: "Into your hand", Min: 1, Max: 1}, {Label: "Into your discard pile", Min: 1, Max: 1}})
	if !InHand(s.G.Players[0], insts[0]) {
		t.Errorf("B is put into player 0's hand (FR-MOD-001 4)")
	}
	if !InDiscardPile(s.G.Players[0], insts[1]) {
		t.Errorf("A is put into player 0's discard pile (FR-MOD-001 4)")
	}
	if !InHand(s.G.Players[0], insts[2]) {
		t.Errorf("A's enter-discard trigger fires when the look puts it into the discard pile, drawing D (FR-ZON-004)")
	}
	WantDeckOrder(t, s, insts, "D was drawn, so the deck is empty (FR-ZON-004)")
}

func TestFR_MOD_001_LookTooFewCardsFillsPartsInPrintedOrder(t *testing.T) {
	// Covers: SVY-R60, SVY-R41
	hand := Part{Label: "Into your hand", Min: 1, Max: 1}
	bottom := Part{Label: "Bottom of your deck", Min: 0, Max: 0}
	disc := Part{Label: "Into your discard pile", Min: 0, Max: 0}
	t.Run("Answered", func(t *testing.T) {
		s, insts, _ := lpScene(t, 2, []ability.LookPart{HandOnePart, BottomPart}, []*Card{BlankManeuver("A")}, Answer{Picks: []int{0}})
		d := WantLookParts(t, s, []Part{hand, bottom})
		if len(d.Options) != 1 || d.Options[0].Label != "Card 1, A: into your hand" {
			t.Errorf("exactly one option, Card 1, A: into your hand: %+v (SVY-R60)", d.Options)
		}
		if rec := LookRecord(s); rec == nil || rec.How != "answer" {
			t.Errorf("a deck inspection takes no fast path even with one option: want How answer, got %v (FR-MOD-001 1)", rec)
		}
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("A is put into hand, the first destination (SVY-R60)")
		}
	})
	t.Run("TimedOut", func(t *testing.T) {
		s, insts, _ := lpScene(t, 2, []ability.LookPart{HandOnePart, BottomPart}, []*Card{BlankManeuver("A")}, Answer{Timeout: true})
		WantLookParts(t, s, []Part{hand, bottom})
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("a timeout puts A into hand, the first destination (SVY-R60, SVY-R41)")
		}
	})
	t.Run("HandBeforeDiscardNoTrigger", func(t *testing.T) {
		s, insts, before := lpScene(t, 2, []ability.LookPart{HandOnePart, DiscardOnePart}, []*Card{DrawOnDiscardUnit("A")}, Answer{Timeout: true})
		WantLookParts(t, s, []Part{hand, disc})
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("A is put into hand, the first destination (SVY-R60)")
		}
		if InDiscardPile(s.G.Players[0], insts[0]) {
			t.Errorf("no looked card entered the discard pile (SVY-R60)")
		}
		if got := len(s.G.Players[0].Hand) - before; got != 0 {
			t.Errorf("hand changed by %d, want 0 (-1 enacted, +1 A): A's enter-discard trigger must not fire, drawing nothing (FR-ZON-004)", got)
		}
	})
	t.Run("ThreePartsTwoCards", func(t *testing.T) {
		s, insts, _ := lpScene(t, 2, []ability.LookPart{HandOnePart, DiscardOnePart, BottomPart}, []*Card{BlankManeuver("A"), BlankManeuver("B")}, Answer{Timeout: true})
		WantLookParts(t, s, []Part{hand, {Label: "Into your discard pile", Min: 1, Max: 1}, bottom})
		if !InHand(s.G.Players[0], insts[0]) || !InDiscardPile(s.G.Players[0], insts[1]) {
			t.Errorf("A is in hand and B in the discard pile (SVY-R60, SVY-R41)")
		}
	})
	t.Run("ThreePartsOneCard", func(t *testing.T) {
		s, insts, _ := lpScene(t, 2, []ability.LookPart{HandOnePart, DiscardOnePart, BottomPart}, []*Card{BlankManeuver("A")}, Answer{Timeout: true})
		WantLookParts(t, s, []Part{hand, disc, bottom})
		if !InHand(s.G.Players[0], insts[0]) {
			t.Errorf("A is in hand, the first destination (SVY-R60)")
		}
	})
}

func TestFR_MOD_001_LookOptionalPartsTimeOutTakingNone(t *testing.T) {
	// Covers: SVY-R41, SVY-R42
	parts := []ability.LookPart{
		{To: ability.LookDeploy, UpTo: 2, Filter: UnitUpToCost3},
		{To: ability.LookHand, UpTo: 1},
		BottomPart,
	}
	deck := func() []*Card { return []*Card{Cost3Unit("A"), Cost3Unit("B"), BlankManeuver("C"), BlankManeuver("D")} }
	wantParts := []Part{{Label: "Deploy for free", Min: 0, Max: 2}, {Label: "Into your hand", Min: 0, Max: 1}, {Label: "Bottom of your deck", Min: 0, Max: 3}}
	t.Run("TimedOut", func(t *testing.T) {
		s, insts, before := lpScene(t, 3, parts, deck(), Answer{Timeout: true})
		d := WantLookParts(t, s, wantParts)
		if len(d.Options) != 10 {
			t.Errorf("10 options (A and B: two zones, hand, bottom; C: hand, bottom), got %d (FR-MOD-001 4)", len(d.Options))
		}
		for i := 0; i < 3; i++ {
			if OnField(s.G, insts[i]) != nil || InHand(s.G.Players[0], insts[i]) {
				t.Errorf("a timeout takes none of the optional picks, but card %d left the deck (SVY-R41)", i)
			}
		}
		if got := len(s.G.Players[0].Hand) - before; got != -1 {
			t.Errorf("hand changed by %d, want -1 (only the enacted card) (SVY-R41)", got)
		}
		WantDeckOrder(t, s, insts, "all three go to the bottom in the order seen, D first (SVY-R42)", 3, 0, 1, 2)
	})
	t.Run("Answered", func(t *testing.T) {
		// A: Reserves 0, Main Theater 1, hand 2, bottom 3; B: 4-7; C: hand 8, bottom 9.
		s, insts, _ := lpScene(t, 3, parts, deck(), Answer{Picks: []int{0, 5, 8}})
		WantLookParts(t, s, wantParts)
		if a := OnField(s.G, insts[0]); a == nil || a.Zone != ZoneReserves {
			t.Errorf("A is an asset in Reserves: %v", a)
		}
		if a := OnField(s.G, insts[1]); a == nil || a.Zone != ZoneMainTheater {
			t.Errorf("B is an asset in the Main Theater: %v", a)
		}
		if !InHand(s.G.Players[0], insts[2]) {
			t.Errorf("C is put into hand")
		}
		WantDeckOrder(t, s, insts, "only D is left in the deck", 3)
	})
}

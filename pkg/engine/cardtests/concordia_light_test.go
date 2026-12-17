package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"slices"
	"testing"
)

// Tests for T-0364: Light of the World Soul (Concordia Maneuver, R0 T5): "Look
// at the top 7 cards of your deck. You may deploy up to 2 unit cards from among
// them for free, and put up to 1 of the other cards into your hand. Put the
// rest on the bottom of your deck in any order." (FR-MOD-001 1, 4 and 6,
// FR-TRN-003a, FR-ACT-001, FR-ZON-004, SVY-R41 to SVY-R43, SVY-R60, SVY-R61,
// ADR 0010). The real card is loaded from data/cards. Player 0 is the active
// player. U1..U3 are units printing both zones, M1..M5 are Maneuvers.

// lwHand is the DecideLook option label that puts card k (1-based from the top) into hand.
func lwHand(k int, name string) string {
	return fmt.Sprintf("Card %d, %s: into your hand", k, name)
}

type lwGame struct {
	s            *Scene
	insts        []*Instance
	man          *Instance
	handBefore   int
	assetsBefore int
}

func lwAssets0(s *Scene) int {
	n := 0
	for _, a := range s.G.Assets() {
		if a.Controller == 0 {
			n++
		}
	}
	return n
}

// lwScript scripts seat 0: the n-th DecideLook is answered with the options
// labelled looks[n] in the order given (a timeout when that list is empty or
// there is none); any other decision picks its first option.
func lwScript(s *Scene, looks ...[]string) {
	if s.Asks == nil {
		s.Asks = map[PlayerID][]Decision{}
	}
	s.Asks[0] = nil
	n := 0
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind != DecideLook {
			return Answer{Picks: []int{0}}
		}
		var want []string
		if n < len(looks) {
			want = looks[n]
		}
		n++
		if len(want) == 0 {
			return Answer{Timeout: true}
		}
		var picks []int
		for _, l := range want {
			found := false
			for i, o := range d.Options {
				if o.Label == l {
					picks = append(picks, i)
					found = true
					break
				}
			}
			if !found {
				s.T.Errorf("no DecideLook option is labelled %q; options: %v", l, Labels(d))
				return Answer{Timeout: true}
			}
		}
		return Answer{Picks: picks}
	})
}

// lwPlay sets player 0's deck to exactly cards (first on top), gives player 0
// Light with exactly R0 T5, scripts the looks and enacts it.
func lwPlay(t *testing.T, cards []*Card, looks ...[]string) *lwGame {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, cards...)
	g := &lwGame{s: s, insts: insts, handBefore: len(s.G.Players[0].Hand), assetsBefore: lwAssets0(s)}
	g.man = s.Give(0, s.Card("Light of the World Soul"))
	s.SetPool(0, 0, 5)
	lwScript(s, looks...)
	s.Do(EnactAction(g.man))
	return g
}

// lwStd is the standard deck: U1, M1, U2, M2, U3, M3, M4, M5.
func lwStd() []*Card {
	return []*Card{Cost3Unit("U1"), BlankManeuver("M1"), Cost3Unit("U2"), BlankManeuver("M2"), Cost3Unit("U3"), BlankManeuver("M3"), BlankManeuver("M4"), BlankManeuver("M5")}
}

var lwStdNames = []string{"U1", "M1", "U2", "M2", "U3", "M3", "M4", "M5"}

// lwStdIdx: indexes into the standard deck.
const (
	lwU1 = iota
	lwM1
	lwU2
	lwM2
	lwU3
	lwM3
	lwM4
	lwM5
)

func lwWantPool(t *testing.T, s *Scene, why string) {
	t.Helper()
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("%s: pool is R0 T0, got R%d T%d", why, p.Req, p.Tac)
	}
}

func lwWantAsset(t *testing.T, g *lwGame, idx int, zone Zone, why string) {
	t.Helper()
	a := OnField(g.s.G, g.insts[idx])
	if a == nil || a.Controller != 0 || a.Zone != zone {
		t.Errorf("%s: want an asset controlled by player 0 in %v (FR-TRN-003a), got %v", why, zone, a)
	}
}

func lwWantNothingTaken(t *testing.T, g *lwGame, wantDeck []int, why string) {
	t.Helper()
	if n := lwAssets0(g.s); n != g.assetsBefore {
		t.Errorf("%s: nothing is deployed, but player 0 has %d assets (was %d)", why, n, g.assetsBefore)
	}
	if n := len(g.s.G.Players[0].Hand); n != g.handBefore {
		t.Errorf("%s: nothing goes into hand, but the hand has %d cards (was %d, Light aside)", why, n, g.handBefore)
	}
	WantDeckOrder(t, g.s, g.insts, why, wantDeck...)
}

func TestCard_LightOfTheWorldSoul_CostsFiveTactics(t *testing.T) {
	// Covers: FR-ACT-001, FR-ZON-004
	g := lwPlay(t, lwStd())
	lwWantPool(t, g.s, "Light costs T5")
	if !InDiscardPile(g.s.G.Players[0], g.man) {
		t.Errorf("a resolved Maneuver is in its owner's discard pile (FR-ZON-004)")
	}

	s := NewScene(t)
	man := s.Give(0, s.Card("Light of the World Soul"))
	s.SetPool(0, 5, 4)
	s.Reject(EnactAction(man))
	if !InHand(s.G.Players[0], man) {
		t.Errorf("with R5 T4 Light cannot be paid, and it stays in hand (FR-ACT-001)")
	}
}

func TestCard_LightOfTheWorldSoul_OneLookOfSevenInThreeParts(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R43
	g := lwPlay(t, lwStd())
	d := WantLookParts(t, g.s, []Part{{Label: "Deploy for free", Min: 0, Max: 2}, {Label: "Into your hand", Min: 0, Max: 1}, {Label: "Bottom of your deck", Min: 4, Max: 7}})
	if d.Player != 0 || d.Min != 7 || d.Max != 7 {
		t.Errorf("one pick per looked card, Min = Max = 7, asked of player 0: %+v (FR-MOD-001 4)", d)
	}
	var want []string
	var wantPart []int
	for k := 1; k <= 7; k++ {
		n := lwStdNames[k-1]
		if n[0] == 'U' {
			want = append(want, SctDeploy(k, n, ZoneReserves), SctDeploy(k, n, ZoneMainTheater))
			wantPart = append(wantPart, 0, 0)
		}
		want = append(want, lwHand(k, n), SctBottom(k, n))
		wantPart = append(wantPart, 1, 2)
	}
	if len(d.Options) != len(want) {
		t.Fatalf("exactly %d options (the 7 looked cards; M5 is not offered), got %v", len(want), Labels(d))
	}
	for i, o := range d.Options {
		if o.Label != want[i] || o.Part != wantPart[i] {
			t.Errorf("option %d = {%q part %d}, want {%q part %d}", i, o.Label, o.Part, want[i], wantPart[i])
		}
	}
	SctNoZoneAsked(t, g.s)
}

func TestCard_LightOfTheWorldSoul_DeploysTwoForFreeOneIntoHandRestInTheOrderNamed(t *testing.T) {
	// Covers: FR-MOD-001, FR-TRN-003a
	g := lwPlay(t, lwStd(), []string{
		SctDeploy(1, "U1", ZoneReserves), SctDeploy(3, "U2", ZoneMainTheater), lwHand(4, "M2"),
		SctBottom(7, "M4"), SctBottom(5, "U3"), SctBottom(2, "M1"), SctBottom(6, "M3"),
	})
	lwWantAsset(t, g, lwU1, ZoneReserves, "U1")
	lwWantAsset(t, g, lwU2, ZoneMainTheater, "U2")
	if !InHand(g.s.G.Players[0], g.insts[lwM2]) {
		t.Errorf("M2 is in player 0's hand")
	}
	WantDeckOrder(t, g.s, g.insts, "M5 stays on top, then the bottom in the order named (first named ends highest)", lwM5, lwM4, lwU3, lwM1, lwM3)
	lwWantPool(t, g.s, "the deploys cost nothing")
	if !InDiscardPile(g.s.G.Players[0], g.man) {
		t.Errorf("Light is in player 0's discard pile")
	}
}

func TestCard_LightOfTheWorldSoul_HandTakesAnyCardNotDeployed(t *testing.T) {
	// Covers: SVY-R61, FR-MOD-001
	t.Run("EveryLookedCardHasAHandOption", func(t *testing.T) {
		g := lwPlay(t, lwStd())
		looks := AskedKind(g.s, 0, DecideLook)
		if len(looks) != 1 {
			t.Fatalf("one DecideLook, got %d", len(looks))
		}
		for k := 1; k <= 7; k++ {
			found := false
			for _, o := range looks[0].Options {
				if o.Label == lwHand(k, lwStdNames[k-1]) {
					found = true
				}
			}
			if !found {
				t.Errorf("card %d (%s) has no into-your-hand option (SVY-R61)", k, lwStdNames[k-1])
			}
		}
	})
	t.Run("UnitAfterTwoDeployed", func(t *testing.T) {
		g := lwPlay(t, lwStd(), []string{
			SctDeploy(1, "U1", ZoneReserves), SctDeploy(3, "U2", ZoneReserves), lwHand(5, "U3"),
			SctBottom(2, "M1"), SctBottom(4, "M2"), SctBottom(6, "M3"), SctBottom(7, "M4"),
		})
		if !InHand(g.s.G.Players[0], g.insts[lwU3]) || OnField(g.s.G, g.insts[lwU3]) != nil {
			t.Errorf("U3 is in hand and not an asset (SVY-R61)")
		}
		lwWantAsset(t, g, lwU1, ZoneReserves, "U1")
		lwWantAsset(t, g, lwU2, ZoneReserves, "U2")
	})
	t.Run("UnitWithNoDeploy", func(t *testing.T) {
		g := lwPlay(t, lwStd(), []string{
			lwHand(1, "U1"), SctBottom(2, "M1"), SctBottom(3, "U2"), SctBottom(4, "M2"),
			SctBottom(5, "U3"), SctBottom(6, "M3"), SctBottom(7, "M4"),
		})
		if !InHand(g.s.G.Players[0], g.insts[lwU1]) {
			t.Errorf("U1 is in hand (SVY-R61)")
		}
		if n := lwAssets0(g.s); n != g.assetsBefore {
			t.Errorf("nothing is deployed, but player 0 has %d assets (was %d)", n, g.assetsBefore)
		}
	})
}

func TestCard_LightOfTheWorldSoul_OnlyUnitCardsDeploy(t *testing.T) {
	// Covers: FR-MOD-001, FR-TRN-003a
	var samsara *Card
	s := NewScene(t)
	samsara = s.Card("Samsara, Living Tempest")
	cards := []*Card{Cost3Unit("U1"), Structure("S", 1, 3, ability.Keywords{}), BlankManeuver("M1"), samsara, BlankManeuver("M2"), BlankManeuver("M3"), BlankManeuver("M4")}
	names := []string{"U1", "S", "M1", "Samsara, Living Tempest", "M2", "M3", "M4"}
	g := lwPlay(t, cards, []string{
		SctDeploy(4, "Samsara, Living Tempest", ZoneMainTheater),
		SctBottom(1, "U1"), SctBottom(2, "S"), SctBottom(3, "M1"), SctBottom(5, "M2"), SctBottom(6, "M3"), SctBottom(7, "M4"),
	})
	d := AskedKind(g.s, 0, DecideLook)
	if len(d) != 1 {
		t.Fatalf("one DecideLook, got %d", len(d))
	}
	for _, o := range d[0].Options {
		if o.Part != 0 {
			continue
		}
		for k, n := range names {
			if k == 3 || k == 0 {
				continue
			}
			if o.Label == SctDeploy(k+1, n, ZoneReserves) || o.Label == SctDeploy(k+1, n, ZoneMainTheater) {
				t.Errorf("option %q deploys a card that is not a unit (FR-MOD-001 4)", o.Label)
			}
		}
	}
	samsaraDeploys := 0
	for _, o := range d[0].Options {
		if o.Part == 0 && (o.Label == SctDeploy(4, "Samsara, Living Tempest", ZoneReserves) || o.Label == SctDeploy(4, "Samsara, Living Tempest", ZoneMainTheater)) {
			samsaraDeploys++
			if o.Label != SctDeploy(4, "Samsara, Living Tempest", ZoneMainTheater) {
				t.Errorf("Samsara prints only the Main Theater, yet option %q", o.Label)
			}
		}
	}
	if samsaraDeploys != 1 {
		t.Errorf("Samsara has exactly one deploy option, got %d", samsaraDeploys)
	}
	lwWantAsset(t, g, 3, ZoneMainTheater, "Samsara")
	lwWantPool(t, g.s, "Samsara's R6 is not paid")
}

func TestCard_LightOfTheWorldSoul_TimeoutDeploysNothingKeepsOrderSeen(t *testing.T) {
	// Covers: SVY-R41, SVY-R42, FR-MOD-001
	g := lwPlay(t, lwStd())
	lwWantNothingTaken(t, g, []int{lwM5, lwU1, lwM1, lwU2, lwM2, lwU3, lwM3, lwM4}, "a timed-out look takes nothing and the rest go to the bottom in the order seen")
}

func TestCard_LightOfTheWorldSoul_OverItsLimitsFallsBack(t *testing.T) {
	// Covers: FR-MOD-001
	seen := []int{lwM5, lwU1, lwM1, lwU2, lwM2, lwU3, lwM3, lwM4}
	t.Run("ThreeDeploys", func(t *testing.T) {
		g := lwPlay(t, lwStd(), []string{
			SctDeploy(1, "U1", ZoneReserves), SctDeploy(3, "U2", ZoneReserves), SctDeploy(5, "U3", ZoneReserves),
			SctBottom(2, "M1"), SctBottom(4, "M2"), SctBottom(6, "M3"), SctBottom(7, "M4"),
		})
		lwWantNothingTaken(t, g, seen, "three deploys exceed up to 2, so the answer is invalid")
	})
	t.Run("TwoIntoHand", func(t *testing.T) {
		g := lwPlay(t, lwStd(), []string{
			lwHand(2, "M1"), lwHand(4, "M2"),
			SctBottom(1, "U1"), SctBottom(3, "U2"), SctBottom(5, "U3"), SctBottom(6, "M3"), SctBottom(7, "M4"),
		})
		lwWantNothingTaken(t, g, seen, "two into hand exceed up to 1, so the answer is invalid")
	})
}

func TestCard_LightOfTheWorldSoul_FewerThanSevenCards(t *testing.T) {
	// Covers: SVY-R60, FR-MOD-001
	g := lwPlay(t, []*Card{Cost3Unit("U1"), BlankManeuver("M1")}, []string{SctDeploy(1, "U1", ZoneMainTheater), lwHand(2, "M1")})
	d := WantLookParts(t, g.s, []Part{{Label: "Deploy for free", Min: 0, Max: 1}, {Label: "Into your hand", Min: 0, Max: 1}, {Label: "Bottom of your deck", Min: 0, Max: 2}})
	if d.Min != 2 || d.Max != 2 {
		t.Errorf("Min = Max = 2 for the two cards there: %+v", d)
	}
	want := []string{
		SctDeploy(1, "U1", ZoneReserves), SctDeploy(1, "U1", ZoneMainTheater), lwHand(1, "U1"), SctBottom(1, "U1"),
		lwHand(2, "M1"), SctBottom(2, "M1"),
	}
	if got := Labels(d); !slices.Equal(got, want) {
		t.Errorf("options = %v, want %v", got, want)
	}
	lwWantAsset(t, g, 0, ZoneMainTheater, "U1")
	if !InHand(g.s.G.Players[0], g.insts[1]) {
		t.Errorf("M1 is in hand")
	}
	if len(g.s.G.Players[0].Deck) != 0 {
		t.Errorf("the deck is empty, got %d cards", len(g.s.G.Players[0].Deck))
	}
	if g.s.G.Outcome.Over {
		t.Errorf("a look that empties the deck does not end the game: %+v", g.s.G.Outcome)
	}
}

func TestCard_LightOfTheWorldSoul_EmptyDeckAsksNothing(t *testing.T) {
	// Covers: FR-MOD-001
	g := lwPlay(t, nil)
	if n := len(AskedKind(g.s, 0, DecideLook)); n != 0 {
		t.Errorf("an empty deck asks no DecideLook, got %d", n)
	}
	if !InDiscardPile(g.s.G.Players[0], g.man) {
		t.Errorf("Light resolves into player 0's discard pile")
	}
	if g.s.G.Outcome.Over {
		t.Errorf("the game is not over: %+v", g.s.G.Outcome)
	}
}

func TestCard_LightOfTheWorldSoul_DeployTriggerFires(t *testing.T) {
	// Covers: SVY-R1, FR-TRN-003a
	s0 := NewScene(t)
	cards := []*Card{s0.Card("Hourglass Diviner"), BlankManeuver("M1"), BlankManeuver("M2"), BlankManeuver("M3"), BlankManeuver("M4"), BlankManeuver("M5"), BlankManeuver("M6"), BlankManeuver("A"), BlankManeuver("B")}
	g := lwPlay(t, cards,
		[]string{SctDeploy(1, "Hourglass Diviner", ZoneReserves), SctBottom(2, "M1"), SctBottom(3, "M2"), SctBottom(4, "M3"), SctBottom(5, "M4"), SctBottom(6, "M5"), SctBottom(7, "M6")},
		[]string{lwHand(1, "A"), SctBottom(2, "B")})
	if n := len(AskedKind(g.s, 0, DecideLook)); n != 2 {
		t.Fatalf("Light's look and the Diviner's deploy trigger look: want 2 DecideLooks, got %d (SVY-R1)", n)
	}
	lwWantAsset(t, g, 0, ZoneReserves, "the Diviner")
	if !InHand(g.s.G.Players[0], g.insts[7]) {
		t.Errorf("A is in hand")
	}
	WantDeckOrder(t, g.s, g.insts, "M1 to M6 as chosen, then B on the bottom", 1, 2, 3, 4, 5, 6, 8)
}

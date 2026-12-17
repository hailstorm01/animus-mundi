package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Card tests for Reaver's Rush (T-0210), written from the CSV text: Path
// Maneuver, R0 T3, "Deploy chosen unit card with power 3 or less from your
// discard pile for free." Player 0 enacts. Pile cards other than the real
// Devilhorn Guerrillas and Chainbreaker Phalanx are synthetic, Reserves-only
// unless a test says otherwise, so no deploy trigger asks anything.

func TestCard_ReaversRush_DeploysChosenUnitCardForFree(t *testing.T) {
	// Covers: FR-TRN-003a, FR-CST-001
	s, rush := CardInHandScene(t, "Reaver's Rush")
	c := RrUnit("Costly", 3)
	c.ReqCost, c.TacCost = 2, 1
	pile := s.InDiscard(0, c)[0]
	s.Script(0)
	s.Do(EnactAction(rush))
	p := s.G.Players[0]
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("the chosen unit card is on the battlefield after resolution (FR-TRN-003a)")
	}
	if a.Controller != 0 || a.Zone != ZoneReserves || !slices.Contains(p.Reserves, a) {
		t.Errorf("it enters player 0's Reserves under player 0's control: controller %d zone %v (FR-TRN-003a)", a.Controller, a.Zone)
	}
	if InDiscardPile(p, pile) {
		t.Errorf("the deployed card left the discard pile (FR-TRN-003a)")
	}
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("only the Maneuver's own T3 is paid, the deploy is free: pool R%d T%d, want R0 T0 (FR-CST-001)", p.Req, p.Tac)
	}
	if n := len(AskedKind(s, 0, DecideZone)); n != 0 {
		t.Errorf("a single printed zone is asked of nobody: %d DecideZone (FR-TRN-003a 1)", n)
	}
	if !InDiscardPile(p, rush) {
		t.Errorf("the resolved Reaver's Rush is in its controller's discard pile")
	}
}

func TestCard_ReaversRush_OffersOnlyUnitCardsPowerThreeOrLess(t *testing.T) {
	// Covers: FR-TGT-001, FR-ZON-004
	s, rush := CardInHandScene(t, "Reaver's Rush")
	mine := s.InDiscard(0, RrUnit("P3", 3), RrUnit("P2", 2), RrUnit("P4", 4),
		Structure("Wall1", 1, 3, ability.Keywords{}), Maneuver("Spell", 0, 0, Steps()))
	s.InDiscard(1, RrUnit("Theirs1", 1))
	// Pick the power-2 card by its position among the offers, whatever the order.
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if o.Ref == mine[1].ID {
				return Answer{Picks: []int{i}}
			}
		}
		return Answer{Timeout: true}
	})
	s.Asks = map[PlayerID][]Decision{}
	s.Do(EnactAction(rush))
	d := TargetAsk(t, s)
	want := InstIDs(mine[0], mine[1])
	if got := Refs(d); !slices.Equal(SortedCopy(got), SortedCopy(want)) {
		t.Errorf("offers exactly the power-3 and power-2 unit cards of its controller's pile: got %v, want %v (FR-TGT-001, FR-ZON-004)", got, want)
	}
	p := s.G.Players[0]
	if AssetOf(s.G, mine[1].Card) == nil || InDiscardPile(p, mine[1]) {
		t.Errorf("choosing the power-2 card deploys it (FR-TRN-003a)")
	}
	if AssetOf(s.G, mine[0].Card) != nil || !InDiscardPile(p, mine[0]) {
		t.Errorf("the power-3 card, not chosen, stays in the pile (FR-TRN-003a)")
	}
}

func TestCard_ReaversRush_NotEnactableWithoutLegalCard(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	notOffered := func(t *testing.T, s *Scene, rush *Instance, why string) {
		t.Helper()
		if OffersEnact(s.G, rush) {
			t.Errorf("Enact is not offered with %s (FR-MNV-001)", why)
		}
		s.Reject(EnactAction(rush))
		if !slices.Contains(s.G.Players[0].Hand, rush) {
			t.Errorf("a rejected Enact leaves Reaver's Rush in hand (FR-MNV-001)")
		}
	}
	t.Run("empty pile", func(t *testing.T) {
		s, rush := CardInHandScene(t, "Reaver's Rush")
		notOffered(t, s, rush, "an empty discard pile")
	})
	t.Run("only power 4", func(t *testing.T) {
		s, rush := CardInHandScene(t, "Reaver's Rush")
		s.InDiscard(0, s.Card("Chainbreaker Phalanx"))
		notOffered(t, s, rush, "only a power-4 unit card in the pile")
	})
	t.Run("only a Maneuver card", func(t *testing.T) {
		s, rush := CardInHandScene(t, "Reaver's Rush")
		s.InDiscard(0, Maneuver("Spell", 0, 0, Steps()))
		notOffered(t, s, rush, "only a Maneuver card in the pile")
	})
	t.Run("only the opponent's pile", func(t *testing.T) {
		s, rush := CardInHandScene(t, "Reaver's Rush")
		s.InDiscard(1, RrUnit("Theirs1", 1))
		notOffered(t, s, rush, "a legal card only in the opposing pile")
	})
	t.Run("offered with a power-3 unit card", func(t *testing.T) {
		s, rush := CardInHandScene(t, "Reaver's Rush")
		s.InDiscard(0, RrUnit("P3", 3))
		if !OffersEnact(s.G, rush) {
			t.Errorf("Enact is offered with a power-3 unit card in the pile (FR-MNV-001)")
		}
	})
}

func TestCard_ReaversRush_GuerrillasZoneTimeoutEntersReserves(t *testing.T) {
	// Covers: SVY-R43, FR-MOD-001
	s, g, foe := DeployFromPileScene(t, "Reaver's Rush", "Devilhorn Guerrillas", Answer{Timeout: true})
	a := AssetOf(s.G, g)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("a timed-out free-deploy zone choice enters player 0's Reserves (SVY-R43): %v", a)
	}
	s.WantDamage(foe, 0)
}

func TestCard_ReaversRush_GuerrillasMainTheaterFiresDeployTrigger(t *testing.T) {
	// Covers: FR-TRN-003a
	s, g, foe := DeployFromPileScene(t, "Reaver's Rush", "Devilhorn Guerrillas", Answer{Picks: []int{1}})
	a := AssetOf(s.G, g)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("answering the second option deploys into the Main Theater (FR-TRN-003a 1): %v", a)
	}
	s.WantDamage(foe, 2)
}

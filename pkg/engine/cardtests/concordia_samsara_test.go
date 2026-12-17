package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for T-0363: Samsara, Living Tempest (Concordia unit, R6 T0, 6/7,
// Main Theater only), from the card text in data/cards:
// "Whenever this unit attacks, look at the top 2 cards of your deck. Put one
// into your hand and the other into your discard pile. If the card put into
// your discard pile this way was a maneuver card, deal 2 damage to chosen
// asset." The real card is loaded; the deck is synthetic. Player 0 is the
// active player; Samsara is Readied in player 0's Main Theater and attacks
// player 1's Headquarters; X is a bystander unit of player 1 (power 1, Health
// 5), the asset the tests choose.

type smScene struct {
	*Scene
	sam *Asset
	x   *Asset
}

// smSetup makes player 0's deck exactly cards (first on top) and scripts player
// 0: every DecideTarget picks the option referring to target (nil: X), every
// DecideLook is answered with look. It does not attack.
func smSetup(t *testing.T, target func(*smScene) *Asset, look Answer, cards ...*Card) (*smScene, []*Instance) {
	t.Helper()
	s := NewScene(t)
	sm := &smScene{Scene: s}
	sm.sam = s.Put(0, ZoneMainTheater, s.Card("Samsara, Living Tempest"))
	sm.x = s.Put(1, ZoneMainTheater, Unit("X", 1, 5, ability.Keywords{}))
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, cards...)
	want := sm.x
	if target != nil {
		want = target(sm)
	}
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch d.Kind {
		case DecideTarget:
			for i, o := range d.Options {
				if o.Ref == want.ID {
					return Answer{Picks: []int{i}}
				}
			}
			t.Errorf("the chosen asset is not among the target options: %v", d.Options)
			return Answer{Timeout: true}
		case DecideLook:
			return look
		}
		t.Errorf("unexpected decision %v: %q", d.Kind, d.Prompt)
		return Answer{Timeout: true}
	})
	return sm, insts
}

func (sm *smScene) attack() { sm.Do(sm.Scene.Attack(sm.sam, sm.G.Players[1].HQ)) }

func smHQ(i PlayerID) func(*smScene) *Asset {
	return func(sm *smScene) *Asset { return sm.G.Players[i].HQ }
}

func smWantWent(sm *smScene) {
	sm.T.Helper()
	sm.WantDamage(sm.G.Players[1].HQ, 6)
}

func TestCard_Samsara_DeploysToTheMainTheaterAsSixSeven(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	c := s.Card("Samsara, Living Tempest")
	DeployPaid(s, 0, c, ZoneMainTheater, 6, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater || a.Controller != 0 {
		t.Fatalf("Samsara is on the battlefield in player 0's Main Theater after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 7 {
		t.Errorf("Samsara is a 6/7: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 || s.G.Players[0].Tac != 0 {
		t.Errorf("the pool is empty after paying R6 T0: Req %d Tac %d", s.G.Players[0].Req, s.G.Players[0].Tac)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no deploy trigger, so no decision is asked: %d", n)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Samsara, Living Tempest")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 6, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying Samsara to Reserves is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Samsara, Living Tempest")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 5, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneMainTheater})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 5 Requisition Samsara (cost 6) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_Samsara_AttackAsksTheTargetOnPlacementThenTheLook(t *testing.T) {
	// Covers: FR-TGT-001, FR-CBT-002, SVY-R57, FR-MOD-001
	sm, insts := smSetup(t, nil, Answer{Picks: []int{1, 2}}, BlankManeuver("A"), VanillaUnit("B"), BlankManeuver("C"))
	oppDeck := slices.Clone(sm.G.Players[1].Deck)
	sm.attack()
	asks := sm.Asked(0)
	if len(asks) != 2 || asks[0].Kind != DecideTarget || asks[1].Kind != DecideLook {
		t.Fatalf("player 0 is asked a target, then a look: got %+v (FR-TGT-001 chosen on placement)", asks)
	}
	WantOptions(t, asks[0], "any asset: Samsara, X and both Headquarters (SVY-R57)", sm.sam, sm.x, sm.G.Players[0].HQ, sm.G.Players[1].HQ)
	d := asks[1]
	if !d.Hidden || d.Min != 2 || d.Max != 2 {
		t.Errorf("the look is hidden with one pick per looked card, Min = Max = 2: %+v (FR-MOD-001 4)", d)
	}
	if want := []Part{{Label: "Into your hand", Min: 1, Max: 1}, {Label: "Into your discard pile", Min: 1, Max: 1}}; !slices.Equal(d.Parts, want) {
		t.Errorf("Parts = %+v, want %+v (FR-MOD-001 4)", d.Parts, want)
	}
	wantLabels := []string{
		"Card 1, A: into your hand", "Card 1, A: into your discard pile",
		"Card 2, B: into your hand", "Card 2, B: into your discard pile",
	}
	if len(d.Options) != len(wantLabels) {
		t.Fatalf("exactly %d options (C is not offered), got %+v", len(wantLabels), d.Options)
	}
	for i, o := range d.Options {
		if o.Label != wantLabels[i] {
			t.Errorf("option %d = %q, want %q", i, o.Label, wantLabels[i])
		}
	}
	if !InHand(sm.Scene.G.Players[0], insts[1]) {
		t.Errorf("B is in player 0's hand (FR-MOD-001 4)")
	}
	if !InDiscardPile(sm.Scene.G.Players[0], insts[0]) {
		t.Errorf("A is in player 0's discard pile (FR-MOD-001 4)")
	}
	WantDeckOrder(t, sm.Scene, insts, "C is left on top", 2)
	sm.WantDamage(sm.x, 2)
	smWantWent(sm)
	if !slices.Equal(sm.G.Players[1].Deck, oppDeck) {
		t.Errorf("player 1's deck is unchanged")
	}
	sm.WantSettled("Samsara's trigger resolved")
}

func TestCard_Samsara_OnlyADiscardedManeuverDealsDamage(t *testing.T) {
	// Covers: FR-TGT-001, FR-MOD-001, SVY-R57
	t.Run("UnitDiscarded", func(t *testing.T) {
		sm, insts := smSetup(t, nil, Answer{Picks: []int{0, 3}}, BlankManeuver("A"), VanillaUnit("B"), BlankManeuver("C"))
		sm.attack()
		if !InHand(sm.Scene.G.Players[0], insts[0]) || !InDiscardPile(sm.Scene.G.Players[0], insts[1]) {
			t.Errorf("A (maneuver) is in hand and B (unit) in the discard pile")
		}
		sm.WantDamage(sm.x, 0)
		if n := len(sm.Asked(0)); n != 2 {
			t.Errorf("the target was still chosen on placement: %d decisions asked, want 2", n)
		}
	})
	t.Run("AlliedTarget", func(t *testing.T) {
		sm, insts := smSetup(t, smHQ(0), Answer{Picks: []int{1, 2}}, BlankManeuver("A"), VanillaUnit("B"), BlankManeuver("C"))
		sm.attack()
		if !InDiscardPile(sm.Scene.G.Players[0], insts[0]) || !InHand(sm.Scene.G.Players[0], insts[1]) {
			t.Errorf("A (maneuver) is in the discard pile and B in hand")
		}
		sm.WantDamage(sm.G.Players[0].HQ, 2)
		sm.WantDamage(sm.x, 0)
	})
}

func TestCard_Samsara_TimeoutPutsTheTopCardIntoHand(t *testing.T) {
	// Covers: SVY-R41, FR-MOD-001
	t.Run("ManeuverOnTop", func(t *testing.T) {
		sm, insts := smSetup(t, nil, Answer{Timeout: true}, BlankManeuver("A"), VanillaUnit("B"))
		sm.attack()
		if !InHand(sm.Scene.G.Players[0], insts[0]) || !InDiscardPile(sm.Scene.G.Players[0], insts[1]) {
			t.Errorf("a timeout puts the top card A into hand and B into the discard pile (SVY-R41)")
		}
		sm.WantDamage(sm.x, 0)
	})
	t.Run("UnitOnTop", func(t *testing.T) {
		sm, insts := smSetup(t, nil, Answer{Timeout: true}, VanillaUnit("B"), BlankManeuver("A"))
		sm.attack()
		if !InHand(sm.Scene.G.Players[0], insts[0]) || !InDiscardPile(sm.Scene.G.Players[0], insts[1]) {
			t.Errorf("a timeout puts the top card B into hand and A into the discard pile (SVY-R41)")
		}
		sm.WantDamage(sm.x, 2)
	})
}

func TestCard_Samsara_OneCardLeftGoesIntoHandAndDealsNothing(t *testing.T) {
	// Covers: SVY-R60, FR-MOD-001
	check := func(t *testing.T, ans Answer, wantHow string) {
		sm, insts := smSetup(t, nil, ans, BlankManeuver("A"))
		discBefore := slices.Clone(sm.G.Players[0].Discard)
		sm.attack()
		looks := AskedKind(sm.Scene, 0, DecideLook)
		if len(looks) != 1 {
			t.Fatalf("player 0 is asked one DecideLook, got %d (FR-MOD-001 1)", len(looks))
		}
		d := looks[0]
		if want := []Part{{Label: "Into your hand", Min: 1, Max: 1}, {Label: "Into your discard pile", Min: 0, Max: 0}}; !slices.Equal(d.Parts, want) {
			t.Errorf("Parts = %+v, want %+v (SVY-R60)", d.Parts, want)
		}
		if len(d.Options) != 1 || d.Options[0].Label != "Card 1, A: into your hand" {
			t.Errorf("exactly one option, Card 1, A: into your hand: %+v (SVY-R60)", d.Options)
		}
		if wantHow != "" {
			if rec := LookRecord(sm.Scene); rec == nil || rec.How != wantHow {
				t.Errorf("a deck inspection takes no fast path even with one option: want How %q, got %v (FR-MOD-001 1)", wantHow, rec)
			}
		}
		if !InHand(sm.Scene.G.Players[0], insts[0]) {
			t.Errorf("with one card left it goes into hand (SVY-R60)")
		}
		WantDeckOrder(t, sm.Scene, insts, "the deck is empty")
		if !slices.Equal(sm.G.Players[0].Discard, discBefore) {
			t.Errorf("no card is put into the discard pile (SVY-R60)")
		}
		sm.WantDamage(sm.x, 0)
	}
	t.Run("Answered", func(t *testing.T) { check(t, Answer{Picks: []int{0}}, "answer") })
	t.Run("TimedOut", func(t *testing.T) { check(t, Answer{Timeout: true}, "") })
}

func TestCard_Samsara_EmptyDeckAsksNoLookAndDealsNothing(t *testing.T) {
	// Covers: FR-MOD-001, FR-TGT-001
	sm, _ := smSetup(t, nil, Answer{Timeout: true})
	handBefore := slices.Clone(sm.G.Players[0].Hand)
	discBefore := slices.Clone(sm.G.Players[0].Discard)
	sm.attack()
	asks := sm.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideTarget {
		t.Fatalf("player 0 is asked only the target (still chosen on placement), no look: got %+v (FR-MOD-001 4)", asks)
	}
	sm.WantDamage(sm.x, 0)
	if !slices.Equal(sm.G.Players[0].Hand, handBefore) || !slices.Equal(sm.G.Players[0].Discard, discBefore) {
		t.Errorf("player 0's hand and discard pile are unchanged")
	}
	smWantWent(sm)
}

func TestCard_Samsara_DiscardedCardFiresItsEnterDiscardTrigger(t *testing.T) {
	// Covers: FR-ZON-004
	sm, insts := smSetup(t, nil, Answer{Picks: []int{0, 3}}, BlankManeuver("B"), DrawOnDiscardUnit("A"), BlankManeuver("D"))
	sm.attack()
	if !InHand(sm.Scene.G.Players[0], insts[0]) || !InDiscardPile(sm.Scene.G.Players[0], insts[1]) {
		t.Errorf("B is in hand and A in the discard pile")
	}
	if !InHand(sm.Scene.G.Players[0], insts[2]) {
		t.Errorf("A's enter-discard trigger fires and draws D (FR-ZON-004)")
	}
	WantDeckOrder(t, sm.Scene, insts, "D was drawn, so the deck is empty")
	sm.WantDamage(sm.x, 0)
}

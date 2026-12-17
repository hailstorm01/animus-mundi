package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0225: a triggered ability that works from its card's discard
// pile (survey G1, Trigger.ActiveZone), here "When this card is put into your
// discard pile from your hand, ..." (FR-ZON-004 Enter-Discard Triggers and
// Self-Relocating Trigger Tracking, FR-TRG-002, FR-TRG-003, FR-MOD-001; SVY-R7,
// SVY-R9; board directive #136). Cards are synthetic. Player 0 is the active
// player and enacts a Maneuver that discards from a hand holding only the
// card(s) under test, so the discard itself is not asked (SVY-R16).

func deploySelf() ability.Step {
	return ability.Step{Op: ability.OpDeployFree, Subject: ability.SubjectSelf}
}

// remnant is a unit costing 1 that prints only Reserves and the optional
// "deploy it" pile trigger.
func remnant(name string) *Card {
	c := Unit(name, 1, 1, ability.Keywords{})
	c.ReqCost = 1
	c.DeployZones = []Zone{ZoneReserves}
	c.Ability = &ability.Def{Triggers: []ability.Trigger{PileTrigger(true, deploySelf())}}
	return c
}

func TestFR_ZON_004_DiscardedFromHandTriggerDeploysItself(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}})
	s.Script(1)
	inst := s.EnactWith([]*Card{remnant("Remnant")}, DiscardN(1))[0]
	p := s.G.Players[0]
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Fatalf("player 0 is asked one optional question for Remnant's trigger, got %d (FR-ZON-004, FR-MOD-001)", len(got))
	}
	a := OnField(s.G, inst)
	if a == nil || a.Controller != 0 {
		t.Fatalf("the accepted trigger deploys Remnant under player 0 (FR-ZON-004)")
	}
	if !slices.Contains(units(p.Reserves), inst) {
		t.Errorf("Remnant enters Reserves, the only zone it prints (FR-ZON-004)")
	}
	if slices.Contains(p.Discard, inst) {
		t.Errorf("Remnant has left the discard pile (FR-ZON-004)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the trigger resolves: %d items (FR-TRG-002)", len(s.G.Stack))
	}
	found := false
	for _, e := range s.G.Log {
		if e.Kind == "place" && e.Card == "Remnant" && e.Inst == inst.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("the trigger is placed on the stack naming the card Remnant and its instance (FR-TRG-002)")
	}
}

// units lists the instances of a slice of assets.
func units(as []*Asset) []*Instance {
	out := make([]*Instance, len(as))
	for i, a := range as {
		out[i] = a.Inst
	}
	return out
}

func TestFR_MOD_001_DiscardedFromHandTriggerDeclinedLeavesTheCard(t *testing.T) {
	// Covers: FR-ZON-004; SVY-R9
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	s.Script(1)
	inst := s.EnactWith([]*Card{remnant("Remnant")}, DiscardN(1))[0]
	if got := AskedKind(s, 0, DecideOptional); len(got) != 1 {
		t.Fatalf("player 0 is asked one optional question, got %d (FR-MOD-001)", len(got))
	}
	if OnField(s.G, inst) != nil {
		t.Errorf("an optional trigger that times out is declined: Remnant is not deployed (FR-MOD-001 sec. 6, SVY-R9)")
	}
	if !slices.Contains(s.G.Players[0].Discard, inst) {
		t.Errorf("Remnant stays in player 0's discard pile (FR-ZON-004)")
	}
}

func TestFR_TRG_002_DiscardCostFiresTheTriggerAboveTheItem(t *testing.T) {
	// Covers: FR-TRN-003a, FR-ZON-004
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}}, Answer{Picks: []int{0}}) // the cost's hand pick, then accept
	s.Script(1)
	s.G.Players[0].Hand = nil
	rem := s.Give(0, remnant("Remnant"))
	m := s.Give(0, DiscardCostManeuver("Steel Rain", 0, 0, 1, Steps(DamageOpposingHQ(1))))
	s.Do(EnactAction(m))
	if OnField(s.G, rem) == nil {
		t.Fatalf("Remnant discarded as a cost fires its trigger and is deployed (FR-TRN-003a, FR-ZON-004)")
	}
	var deploy, dmg int
	for _, e := range s.G.Log {
		switch {
		case e.Kind == "deploy" && e.Inst == rem.ID && deploy == 0:
			deploy = e.Seq
		case e.Kind == "damage" && e.Target == s.G.Players[1].HQ.ID && e.Amount == 1 && dmg == 0:
			dmg = e.Seq
		}
	}
	if deploy == 0 || dmg == 0 {
		t.Fatalf("missing events: Remnant deploy %d, Maneuver damage %d", deploy, dmg)
	}
	if deploy > dmg {
		t.Errorf("the cost's trigger is placed above the Maneuver and resolves first: deploy seq %d, Maneuver damage seq %d (FR-TRG-002)", deploy, dmg)
	}
}

func TestFR_TRG_003_OpponentsDiscardFiresTheOwnersTrigger(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	s.Script(1, Answer{Picks: []int{0}})
	s.G.Players[1].Hand = nil
	inst := s.Give(1, remnant("Remnant"))
	s.EnactWith(nil, ability.Step{Op: ability.OpDiscard, Subject: ability.SubjectOpponents, Amount: ability.Value{N: 1}})
	if len(s.Asked(0)) != 0 {
		t.Errorf("player 0 is never asked: got %d decisions (FR-TRG-003)", len(s.Asked(0)))
	}
	if got := AskedKind(s, 1, DecideOptional); len(got) != 1 {
		t.Fatalf("the card's owner, player 1, is asked the optional question, got %d (FR-TRG-003)", len(got))
	}
	a := OnField(s.G, inst)
	if a == nil || a.Controller != 1 || !slices.Contains(units(s.G.Players[1].Reserves), inst) {
		t.Errorf("Remnant enters player 1's Reserves under player 1 (FR-ZON-004, FR-TRG-003)")
	}
}

func TestFR_TRG_003_PileTriggerRanksAfterBattlefieldTriggers(t *testing.T) {
	// Covers: FR-TRG-002; SVY-R7, board directive #136
	s := NewScene(t)
	s.ByKind(0, YesAndTimeouts)
	s.Script(1)
	watcher := Mortal("Watcher", 1, 5, ability.Trigger{Hook: ability.HookDamaged,
		Effect: ability.Effect{Steps: []ability.Step{DrawN(1)}}})
	w := s.Put(0, ZoneMainTheater, watcher)
	s.G.Players[0].Hand = nil
	rem := s.Give(0, remnant("Remnant"))
	m := Maneuver("Purge", 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}},
		Steps: []ability.Step{
			{Op: ability.OpDealDamage, Subject: ability.SubjectTarget, Target: 0, Amount: ability.Value{N: 1}},
			DiscardN(1),
		}})
	s.Do(EnactAction(s.Give(0, m)))
	orders := AskedKind(s, 0, DecideOrder)
	if len(orders) != 1 {
		t.Fatalf("player 0 orders the two triggers with one decision, got %d (FR-TRG-003)", len(orders))
	}
	o := orders[0].Options
	if len(o) != 2 || o[0].Ref != w.ID || o[1].Ref != 0 {
		t.Fatalf("options list Watcher's trigger (its asset) first, then Remnant's (Ref 0): %+v (SVY-R7, #136)", o)
	}
	ws, rs := PlaceSeq(s, "Watcher", 0), PlaceSeq(s, "Remnant", 0)
	if ws == 0 || rs == 0 {
		t.Fatalf("both triggers are placed: Watcher %d, Remnant %d", ws, rs)
	}
	if ws > rs {
		t.Errorf("an unanswered order goes by source position, a pile ranking after the battlefield: Watcher placed first (seq %d), Remnant (seq %d) resolves first (SVY-R7, #136)", ws, rs)
	}
	if OnField(s.G, rem) == nil {
		t.Errorf("Remnant, accepted, is deployed (FR-ZON-004)")
	}
}

func TestFR_TRG_003_PileTriggersFollowTheDiscardOrder(t *testing.T) {
	// Covers: SVY-R7
	s := NewScene(t)
	s.ByKind(0, func(d Decision) Answer {
		if d.Kind == DecideHand {
			return Answer{Picks: []int{1, 0}} // B, then A
		}
		return YesAndTimeouts(d)
	})
	s.Script(1)
	s.EnactWith([]*Card{remnant("Remnant A"), remnant("Remnant B"), Unit("Filler", 1, 1, ability.Keywords{})}, DiscardN(2))
	if got := AskedKind(s, 0, DecideHand); len(got) != 1 {
		t.Fatalf("the discard of 2 from 3 cards is asked once, got %d (SVY-R16)", len(got))
	}
	orders := AskedKind(s, 0, DecideOrder)
	if len(orders) != 1 || len(orders[0].Options) != 2 {
		t.Fatalf("player 0 orders the two pile triggers: %+v (FR-TRG-003)", orders)
	}
	o := orders[0].Options
	if !strings.Contains(o[0].Label, "Remnant B") || !strings.Contains(o[1].Label, "Remnant A") {
		t.Errorf("among one player's pile sources the order is the order the cards entered the pile, B then A: %q, %q (SVY-R7)", o[0].Label, o[1].Label)
	}
	b, a := PlaceSeq(s, "Remnant B", 0), PlaceSeq(s, "Remnant A", 0)
	if b == 0 || a == 0 || b > a {
		t.Errorf("by default B's trigger is placed first, A's second: B seq %d, A seq %d (SVY-R7)", b, a)
	}
}

func TestFR_ZON_004_PileTriggerFizzlesIfItsCardLeftThePile(t *testing.T) {
	// FRD 01 line 251: a trigger that moves "it" tracks the card in the pile
	// and does nothing once it has left.
	s := NewScene(t)
	s.ByKind(0, func(d Decision) Answer {
		if d.Kind == DecideOrder {
			return Answer{Picks: []int{1, 0}} // the first pick is placed first and resolves last
		}
		return Answer{Timeout: true}
	})
	s.Script(1)
	c := Unit("Wanderer", 1, 1, ability.Keywords{})
	c.DeployZones = []Zone{ZoneReserves}
	c.Ability = &ability.Def{Triggers: []ability.Trigger{
		PileTrigger(false, ReturnSelf()),
		PileTrigger(false, deploySelf()),
	}}
	inst := s.EnactWith([]*Card{c}, DiscardN(1))[0]
	if got := AskedKind(s, 0, DecideOrder); len(got) != 1 || len(got[0].Options) != 2 {
		t.Fatalf("player 0 orders Wanderer's two triggers: %+v (FR-TRG-003)", got)
	}
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the return trigger resolves first and puts Wanderer in its owner's hand (FR-ZON-004)")
	}
	if OnField(s.G, inst) != nil || slices.Contains(s.G.Players[0].Discard, inst) {
		t.Errorf("the deploy trigger finds Wanderer out of the pile and does nothing (FR-ZON-004)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("both triggers resolved: %d items on the stack", len(s.G.Stack))
	}
}

func TestFR_ZON_004_PileTriggerMovesOnlyItsOwnInstance(t *testing.T) {
	// FR-TRG-006: tracking is by card instance, not by name.
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}})
	s.Script(1)
	c := remnant("Remnant")
	other := s.InDiscard(0, c)[0]
	inst := s.EnactWith([]*Card{c}, DiscardN(1))[0]
	if OnField(s.G, inst) == nil {
		t.Fatalf("the discarded copy is deployed (FR-ZON-004)")
	}
	if OnField(s.G, other) != nil || !slices.Contains(s.G.Players[0].Discard, other) {
		t.Errorf("the other copy of the same card stays in the discard pile (FR-ZON-004, FR-TRG-006)")
	}
}

func TestFR_ZON_004_OnlyADiscardFromHandFiresIt(t *testing.T) {
	// A unit destroyed on the battlefield goes to the discard pile, but not
	// from the hand.
	s := NewScene(t)
	s.Script(0)
	s.Script(1)
	inst := KillOnP1(s, remnant("Remnant"))
	if len(s.Asked(1)) != 0 || len(s.Asked(0)) != 0 {
		t.Errorf("a card put into the discard pile from the battlefield fires no discarded-from-hand trigger: asked %d, %d (FR-ZON-004)", len(s.Asked(0)), len(s.Asked(1)))
	}
	if PileLogPlaces(s, "Remnant") != 0 {
		t.Errorf("nothing is placed for Remnant (FR-ZON-004)")
	}
	if !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("the destroyed Remnant stays in its owner's discard pile (FR-ZON-004)")
	}

	// A Maneuver card carrying the same trigger goes to the pile on resolution.
	s = NewScene(t)
	s.Script(0)
	s.Script(1)
	mc := Maneuver("Remnant Maneuver", 0, 0, Steps(DrawN(1)))
	mc.Ability.Triggers = []ability.Trigger{PileTrigger(true, deploySelf())}
	s.G.Players[0].Hand = nil
	mi := s.Give(0, mc)
	s.Do(EnactAction(mi))
	if len(s.Asked(0)) != 0 {
		t.Errorf("a Maneuver going to the discard pile on resolution fires nothing: asked %d (FR-ZON-004)", len(s.Asked(0)))
	}
	if got := PileLogPlaces(s, "Remnant Maneuver"); got != 1 {
		t.Errorf("only the Maneuver's own placement is on the log, got %d place events (FR-ZON-004)", got)
	}
	if !slices.Contains(s.G.Players[0].Discard, mi) {
		t.Errorf("the Maneuver card is in its owner's discard pile (FR-MNV-001)")
	}
}

func TestFR_ZON_004_ActiveZoneGatesTheSource(t *testing.T) {
	// A battlefield trigger (no ActiveZone) on the discarded-from-hand hook
	// does not fire from the discard pile.
	s := NewScene(t)
	s.Script(0)
	s.Script(1)
	bf := Unit("Battlefield Hook", 1, 1, ability.Keywords{})
	bf.DeployZones = []Zone{ZoneReserves}
	bf.Ability = &ability.Def{Triggers: []ability.Trigger{{Hook: ability.HookDiscardedFromHand, Optional: true,
		Effect: ability.Effect{Steps: []ability.Step{deploySelf()}}}}}
	inst := s.EnactWith([]*Card{bf}, DiscardN(1))[0]
	if len(s.Asked(0)) != 0 || PileLogPlaces(s, "Battlefield Hook") != 0 {
		t.Errorf("a trigger with no ActiveZone works from the battlefield only, so a card in the discard pile fires nothing (G1)")
	}
	if OnField(s.G, inst) != nil || !slices.Contains(s.G.Players[0].Discard, inst) {
		t.Errorf("the card stays in the discard pile (G1)")
	}

	// A discard-pile trigger on another hook does not fire from the battlefield.
	s = NewScene(t)
	s.Script(0)
	s.Script(1)
	dp := TrigUnit("Pile Deploy", ability.Trigger{Hook: ability.HookDeploy, ActiveZone: ability.ZoneDiscard, Optional: true,
		Effect: ability.Effect{Steps: []ability.Step{DrawN(1)}}})
	s.DeployFromHand(0, dp)
	onBoard := false
	for _, a := range s.G.Players[0].Reserves {
		if a.Inst.Card == dp {
			onBoard = true
		}
	}
	if !onBoard {
		t.Fatalf("precondition: the unit is deployed onto the battlefield")
	}
	if len(s.Asked(0)) != 0 || PileLogPlaces(s, "Pile Deploy") != 1 {
		t.Errorf("a discard-pile trigger does not fire for a card on the battlefield: no question and only the deploy's own place event, got %d asked, %d place events (G1)", len(s.Asked(0)), PileLogPlaces(s, "Pile Deploy"))
	}
}

package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0116 (FR-MNV-001, FR-TRN-003, board directive #88 part 1):
// enacting a Maneuver from hand. Its costs are paid and the card goes on the
// Resolution Stack as it is declared, its modes and targets are chosen then,
// its steps resolve under two-stage verification, and the card then goes to
// its owner's discard pile, even when every target fizzled. Cards are
// synthetic Maneuvers. The legality of a declaration (SVY-R29) is the next
// task's and is deliberately not pinned here: every Maneuver below has a legal
// entity for each exactly-one slot, and the modal one has enough legal modes.
// Player 0 is the active player and the enacting player.

func TestFR_MNV_001_EnactedManeuverResolvesThenGoesToDiscard(t *testing.T) {
	// Covers: FR-TRN-003, FR-ZON-001
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Study", 1, 1, Steps(DrawN(2))))
	p := s.G.Players[0]
	p.Req, p.Tac = 1, 1
	deck := len(p.Deck)
	s.Do(EnactAction(inst))
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("enacting pays the Maneuver's cost R1 T1: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
	}
	if got := deck - len(p.Deck); got != 2 {
		t.Errorf("its effect \"draw 2 cards\" resolved: drew %d, want 2 (FR-MNV-001)", got)
	}
	if InHand(p, inst) {
		t.Errorf("the enacted card is no longer in hand (FR-TRN-003)")
	}
	if LastDiscard(p) != inst {
		t.Errorf("once resolved the Maneuver is the last card of its owner's discard pile (FR-MNV-001)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after resolution: %d items (FR-QUE-001)", len(s.G.Stack))
	}
}

func TestFR_MNV_001_EnactIsALegalActionOnlyWhenPayable(t *testing.T) {
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Study", 1, 1, Steps(DrawN(1))))
	p := s.G.Players[0]
	p.Req, p.Tac = 1, 1
	if !OffersEnact(s.G, inst) {
		t.Errorf("a supported Maneuver in hand whose cost the player can pay is a legal Enact (FR-MNV-001)")
	}
	p.Req, p.Tac = 1, 0
	if OffersEnact(s.G, inst) {
		t.Errorf("Enact is not offered when the player cannot pay Tactics 1 (FR-TRN-003)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(p, inst) || p.Req != 1 {
		t.Errorf("a rejected Enact changes nothing: card in hand %v, Req %d", InHand(p, inst), p.Req)
	}
	p.Req, p.Tac = 0, 1
	if OffersEnact(s.G, inst) {
		t.Errorf("Enact is not offered when the player cannot pay Requisition 1 (FR-TRN-003)")
	}
}

func TestFR_MNV_001_UnsupportedOrNonManeuverCannotBeEnacted(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	p.Req, p.Tac = 5, 5
	noEffect := s.Give(0, &Card{Name: "Empty", Type: TypeManeuver, Ability: &ability.Def{}})
	asUnit := s.Give(0, Unit("Soldier", 1, 1, ability.Keywords{}))
	inOpp := s.Give(1, Maneuver("Theirs", 0, 0, Steps(DrawN(1))))
	good := s.Give(0, Maneuver("Study", 0, 0, Steps(DrawN(1))))
	for _, c := range []struct {
		name string
		inst *Instance
	}{{"a Maneuver with no effect", noEffect}, {"a Unit", asUnit}, {"a card in the opponent's hand", inOpp}} {
		if OffersEnact(s.G, c.inst) {
			t.Errorf("Enact is not offered for %s (FR-MNV-001)", c.name)
		}
		s.Reject(EnactAction(c.inst))
		if !InHand(s.G.Players[c.inst.Owner], c.inst) {
			t.Errorf("rejected Enact of %s leaves it in hand", c.name)
		}
	}
	s.Reject(Action{Kind: ActDeploy, Player: 0, Card: good.ID, Zone: ZoneReserves})
	if !InHand(p, good) {
		t.Errorf("a Maneuver cannot be deployed and stays in hand (FR-MNV-001)")
	}
}

func TestFR_MNV_001_OnlyTheActivePlayerEnacts(t *testing.T) {
	// Covers: FR-TRN-002
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Study", 0, 0, Steps(DrawN(1))))
	s.EndTurn()
	if s.G.Active != 1 {
		t.Fatalf("precondition: player 1 is now active")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the non-active player cannot enact; the card stays in hand (FR-TRN-002)")
	}
}

func TestFR_TGT_001_ManeuverTargetChosenOnDeclaration(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-003
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("E1", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("E2", 1, 5, ability.Keywords{}))
	inst := s.Give(0, Maneuver("Execute", 0, 0, ability.Effect{
		Targets: []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
		Steps:   []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget}},
	}))
	s.Script(0, Answer{Picks: []int{1}})
	s.Do(EnactAction(inst))
	var targets []Decision
	for _, d := range s.Asked(0) {
		if d.Kind == DecideTarget {
			targets = append(targets, d)
		}
	}
	if len(targets) != 1 {
		t.Fatalf("the enacting player is asked one target decision, got %d (FR-TGT-001)", len(targets))
	}
	seen := map[int]bool{}
	for _, o := range targets[0].Options {
		seen[o.Ref] = true
	}
	if len(targets[0].Options) != 2 || !seen[e1.ID] || !seen[e2.ID] {
		t.Fatalf("the decision lists both opposing units: %v", targets[0].Options)
	}
	chosen, other := e2, e1
	if targets[0].Options[1].Ref != e2.ID {
		chosen, other = e1, e2
	}
	if s.Alive(chosen) {
		t.Errorf("the chosen (second listed) unit is destroyed (FR-MNV-001)")
	}
	if !s.Alive(other) {
		t.Errorf("the unchosen unit survives (FR-TGT-001)")
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestFR_QUE_001_ManeuverIsPlacedOnTheStack(t *testing.T) {
	// Covers: FR-MNV-001, FR-TRN-003
	s := NewScene(t)
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	inst := s.Give(0, Maneuver("Execute", 0, 0, ability.Effect{
		Targets: []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
		Steps:   []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget}},
	}))
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	places := EventsOfKind(s.G.Log, "place")
	if len(places) != 1 {
		t.Fatalf("enacting emits one place event, got %d (FR-QUE-001)", len(places))
	}
	pe := places[0]
	if pe.Card != "Execute" || pe.Inst != inst.ID {
		t.Errorf("the place event names the card: Card %q Inst %d, want Execute %d", pe.Card, pe.Inst, inst.ID)
	}
	if pe.Amount != 1 {
		t.Errorf("the Maneuver is placed at stack depth 1, got %d (FR-QUE-001)", pe.Amount)
	}
	destroys := EventsOfKind(s.G.Log, "destroy")
	if len(destroys) != 1 || s.Alive(victim) {
		t.Fatalf("precondition: the effect destroyed the chosen unit with one destroy event, got %+v", destroys)
	}
	if destroys[0].Seq < pe.Seq {
		t.Errorf("the effect's destroy (seq %d) happens after the Maneuver is placed (seq %d) (FR-QUE-001)", destroys[0].Seq, pe.Seq)
	}
}

func TestFR_MOD_001_ModalManeuverResolvesOnlyItsChosenMode(t *testing.T) {
	// Covers: FR-MNV-001, FR-TGT-001
	s := NewScene(t)
	u := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	uInst := u.Inst
	drawMode := Mode(nil, DrawN(1))
	backMode := Mode([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
		ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget})
	inst := s.Give(0, Maneuver("Either", 0, 0, ability.Effect{Modes: []ability.Effect{drawMode, backMode}, ChooseN: 1}))
	deck := len(s.G.Players[0].Deck)
	s.ScriptModal(0, nil, nil, []Answer{{Picks: []int{1}}}, Pick(u))
	s.Do(EnactAction(inst))
	if s.Alive(u) || !InHand(s.G.Players[1], uInst) {
		t.Errorf("mode 2 returned the chosen unit's card to its owner's hand (FR-MOD-001 §5)")
	}
	if got := len(s.G.Players[0].Deck); got != deck {
		t.Errorf("mode 1 was not chosen, so no card was drawn: deck %d -> %d (FR-MOD-001 §5)", deck, got)
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver is in its owner's discard pile (FR-MNV-001)")
	}
}

func TestFR_MNV_001_FizzledManeuverStillGoesToDiscard(t *testing.T) {
	// Covers: SVY-R25, FR-TGT-003
	s := NewScene(t)
	u := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	uInst := u.Inst
	inst := s.Give(0, Maneuver("Bounce", 0, 0, ability.Effect{
		Targets: []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
		Steps: []ability.Step{
			{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget},
			{Op: ability.OpKill, Subject: ability.SubjectTarget},
		},
	}))
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(EnactAction(inst))
	if !InHand(s.G.Players[1], uInst) {
		t.Errorf("the unit's card was returned to its owner's hand")
	}
	if n := len(EventsOfKind(s.G.Log, "destroy")); n != 0 {
		t.Errorf("the kill step finds the unit gone and destroys nothing: %d destroy events (SVY-R25)", n)
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("a Maneuver whose targets are gone still goes to its owner's discard pile (FR-MNV-001)")
	}
}

func TestCard_SupportedManeuverNeedsAnEffect(t *testing.T) {
	// Covers: FR-MNV-001
	eff := Steps(DrawN(1))
	modal := ability.Effect{Modes: []ability.Effect{Mode(nil, DrawN(1))}, ChooseN: 1}
	cases := []struct {
		name string
		c    *Card
		want bool
	}{
		{"steps", &Card{Type: TypeManeuver, Ability: &ability.Def{Effect: eff}}, true},
		{"modes", &Card{Type: TypeManeuver, Ability: &ability.Def{Effect: modal}}, true},
		{"nil Ability", &Card{Type: TypeManeuver}, false},
		{"empty Effect", &Card{Type: TypeManeuver, Ability: &ability.Def{}}, false},
		{"unsupported line", &Card{Type: TypeManeuver, Unsupported: []string{"Do something."}, Ability: &ability.Def{Effect: eff}}, false},
	}
	for _, tc := range cases {
		if got := tc.c.Supported(); got != tc.want {
			t.Errorf("Maneuver with %s: Supported() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Tests for T-0117 (FR-MNV-001, FR-MOD-001 §5, SVY-R29): a Maneuver can be
// enacted only if each exactly-one target slot has a legal entity when it is
// declared, and a "Choose N" one only with at least N legal modes. An "up to N"
// slot never stops it. A Maneuver that cannot be enacted stays in hand.

func TestFR_MNV_001_CannotEnactWithoutRequiredTarget(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-001
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Execute", 1, 0, KillChosenUnit(ability.AllegianceAny)))
	p := s.G.Players[0]
	p.Req, p.Tac = 2, 0
	if OffersEnact(s.G, inst) {
		t.Errorf("with no unit on the battlefield, \"kill chosen unit\" has no legal target and is not a legal action (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(p, inst) || p.Req != 2 {
		t.Errorf("a Maneuver that cannot be enacted stays in hand and costs nothing: in hand %v, Req %d, want true, 2 (FR-MNV-001)", InHand(p, inst), p.Req)
	}
	s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with one unit on the battlefield, the Maneuver is a legal action (FR-MNV-001)")
	}
}

func TestFR_MOD_001_ChooseTwoNeedsTwoLegalModes(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	build := func(upTo int) (*Scene, *Instance) {
		s := NewScene(t)
		kill := Mode([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
			ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget})
		kill.Targets[0].UpTo = upTo
		inst := s.Give(0, Maneuver("Both", 0, 0, ability.Effect{
			Modes: []ability.Effect{Mode(nil, DrawN(1)), kill}, ChooseN: 2}))
		return s, inst
	}
	s, inst := build(0)
	if OffersEnact(s.G, inst) {
		t.Errorf("\"Choose two\" with only one legal mode (no opposing unit for mode 2) is not a legal action (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the rejected Maneuver stays in hand (SVY-R29)")
	}
	s2, inst2 := build(1)
	if !OffersEnact(s2.G, inst2) {
		t.Errorf("when mode 2's slot is \"up to 1\" both modes are legal and the Maneuver is a legal action (FR-MOD-001 §5)")
	}
}

func TestFR_MOD_001_ChooseOneNeedsOneLegalMode(t *testing.T) {
	// Covers: SVY-R29, FR-MNV-001
	s := NewScene(t)
	hit := func(op ability.Op) ability.Effect {
		return Mode([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)},
			ability.Step{Op: op, Subject: ability.SubjectTarget})
	}
	inst := s.Give(0, Maneuver("Either", 0, 0, ability.Effect{
		Modes: []ability.Effect{hit(ability.OpKill), hit(ability.OpReturnToHand)}, ChooseN: 1}))
	if OffersEnact(s.G, inst) {
		t.Errorf("\"Choose one\" whose modes each need an opposing unit is not a legal action with none (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the rejected Maneuver stays in hand (SVY-R29)")
	}
	s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with an opposing unit both modes are legal and the Maneuver is a legal action (FR-MOD-001 §5)")
	}
}

func TestFR_MNV_001_UpToSlotNeverStopsEnact(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-001
	s := NewScene(t)
	slot := Tgt(ability.AllegianceAny, ability.KindUnit, false)
	slot.UpTo = 1
	inst := s.Give(0, Maneuver("Recall", 0, 0, ability.Effect{
		Targets: []ability.Target{slot},
		Steps:   []ability.Step{{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget}},
	}))
	if !OffersEnact(s.G, inst) {
		t.Fatalf("an \"up to 1\" slot never stops a Maneuver: with no unit it is still a legal action (SVY-R29)")
	}
	s.Do(EnactAction(inst))
	for _, d := range s.Asked(0) {
		if d.Kind == DecideTarget {
			t.Errorf("no legal entity, so no target decision is asked: %+v (FR-TGT-001)", d)
		}
	}
	if LastDiscard(s.G.Players[0]) != inst {
		t.Errorf("the Maneuver ends in its owner's discard pile (FR-MNV-001)")
	}
}

func TestFR_MNV_001_PileTargetNeededToEnact(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-001
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Reclaim", 0, 0, ability.Effect{
		Targets: []ability.Target{UnitInDiscardTarget(0)},
		Steps:   []ability.Step{TargetStep(ability.OpReturnToHand, 0)},
	}))
	if OffersEnact(s.G, inst) {
		t.Errorf("with an empty discard pile, \"a unit card in your discard pile\" has no legal entity (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	s.InDiscard(1, Unit("Theirs", 1, 1, ability.Keywords{}))
	if OffersEnact(s.G, inst) {
		t.Errorf("only the opponent's unit cards in discard: still no legal entity for an allied pile slot (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the rejected Maneuver stays in hand (SVY-R29)")
	}
	s.InDiscard(0, Unit("Mine", 1, 1, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with one of the player's own unit cards in their discard pile, the Maneuver is a legal action (SVY-R29)")
	}
}

func TestFR_MNV_001_SecondRequiredSlotAlsoNeeded(t *testing.T) {
	// Covers: SVY-R29, FR-TGT-001
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Swap", 0, 0, ability.Effect{
		Targets: []ability.Target{
			Tgt(ability.AllegianceAllied, ability.KindUnit, false),
			Tgt(ability.AllegianceOpposing, ability.KindUnit, false),
		},
		Steps: []ability.Step{
			{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget, Target: 0},
			{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget, Target: 1},
		},
	}))
	s.Put(0, ZoneMainTheater, Unit("Mine", 1, 5, ability.Keywords{}))
	if OffersEnact(s.G, inst) {
		t.Errorf("with an allied unit but no opposing unit the second exactly-one slot is empty: not a legal action (SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the rejected Maneuver stays in hand (SVY-R29)")
	}
	s.Put(1, ZoneMainTheater, Unit("Theirs", 1, 5, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with one allied and one opposing unit both slots are fillable: a legal action (SVY-R29)")
	}
}

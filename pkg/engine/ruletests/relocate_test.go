package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0102: OpReturnToHand and OpPutOnDeck move every battlefield asset
// their step acts on, whatever the subject (FR-ZON-004, FR-TGT-003, SVY-R3).
// Cards are synthetic. Every scene deploys a unit "Source" from player 0's
// hand (see DeploySource); its deploy trigger runs the steps under test. Player 1
// is the opponent.

func rlLeaveTo(s *Scene, id int, zone string) (Event, bool) {
	for _, e := range EventsOfKind(s.G.Log, "leave") {
		if e.Target == id && e.Zone == zone {
			return e, true
		}
	}
	return Event{}, false
}

func TestFR_ZON_004_ReturnedTargetLeavesWithItsLastKnownState(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 2, 6, ability.Keywords{}))
	e.Damage = 3
	e.Modifiers = []Modifier{{Layer: 5, Power: 2}}
	inst := e.Inst
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, OneOpposingUnit, SubjectStep(ability.OpReturnToHand, ability.SubjectTarget, false)))
	if s.Alive(e) {
		t.Fatalf("the returned unit leaves the battlefield (FR-ZON-004)")
	}
	if !InHand(s.G.Players[1], inst) {
		t.Errorf("the returned unit's card is in its owner's hand")
	}
	if _, ok := rlLeaveTo(s, e.ID, ZoneHand.String()); !ok {
		t.Errorf("a leave event names the unit with zone hand")
	}
	lk := s.G.LastKnownEffective(e.ID)
	if lk == nil {
		t.Fatalf("last-known effective state is kept for an asset that left (FR-ZON-004)")
	}
	if lk.Power != 4 {
		t.Errorf("last-known power includes the temporary modifier: got %d, want 4", lk.Power)
	}
	if inst.Card.Power != 2 || inst.Card.Health != 6 {
		t.Errorf("in hand the card has its printed characteristics: %d/%d", inst.Card.Power, inst.Card.Health)
	}
	// Deploying it again gives a new asset with no damage and printed power.
	s.EndTurn()
	s.Do(Action{Kind: ActDeploy, Player: 1, Card: inst.ID, Zone: ZoneMainTheater})
	n := AssetOf(s.G, inst.Card)
	if n == nil {
		t.Fatalf("the card can be deployed again")
	}
	if n.ID == e.ID || n.Damage != 0 || n.TempPower() != 0 {
		t.Errorf("a redeployed card is a new asset with no damage or modifier: id %d (old %d), damage %d, temp power %d", n.ID, e.ID, n.Damage, n.TempPower())
	}
}

func rlPutOnDeck(t *testing.T, bottom bool, subject ability.Subject) (*Scene, *Asset, []*Instance) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 4, ability.Keywords{}))
	top := s.OnTop(0, Unit("Top", 1, 1, ability.Keywords{}))
	step := SubjectStep(ability.OpPutOnDeck, subject, bottom)
	var trig ability.Trigger
	if subject == ability.SubjectPick {
		step.Filter = OtherAlliedUnits
		step.UpTo = 1
		s.ScriptPicks(Answer{Picks: []int{0}})
		trig = DeployTriggerWith(false, nil, step)
	} else {
		s.Script(0, Answer{Picks: []int{0}})
		trig = DeployTriggerWith(false, []ability.Target{{Filter: OtherAlliedUnits}}, step)
	}
	s.DeploySource(trig)
	return s, ally, top
}

func TestFR_ZON_004_PickedUnitGoesOnTheBottomOfItsOwnersDeck(t *testing.T) {
	// Covers: SVY-R3
	s, ally, top := rlPutOnDeck(t, true, ability.SubjectPick)
	if s.Alive(ally) {
		t.Fatalf("the picked unit leaves the battlefield")
	}
	d := s.G.Players[0].Deck
	if n := len(d); n == 0 || d[n-1] != ally.Inst {
		t.Errorf("the picked unit's card is the last card of its owner's deck")
	}
	if d[0] != top[0] {
		t.Errorf("the top card of the deck is unchanged")
	}
	if _, ok := rlLeaveTo(s, ally.ID, ZoneDeck.String()); !ok {
		t.Errorf("a leave event names the unit with zone deck")
	}
}

func TestFR_ZON_004_PutOnDeckGoesOnTopWithoutBottom(t *testing.T) {
	s, ally, _ := rlPutOnDeck(t, false, ability.SubjectTarget)
	if s.Alive(ally) {
		t.Fatalf("the chosen unit leaves the battlefield")
	}
	if d := s.G.Players[0].Deck; len(d) == 0 || d[0] != ally.Inst {
		t.Errorf("without Bottom the unit's card is the first card of its owner's deck")
	}
}

func TestFR_TGT_003_TargetKilledByAnEarlierStepIsNotMoved(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 2, 6, ability.Keywords{}))
	inst := e.Inst
	kill := ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget}
	// The kill step destroys the chosen unit first; the return step then acts on
	// the same slot, whose unit is no longer on the battlefield.
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, OneOpposingUnit, kill,
		SubjectStep(ability.OpReturnToHand, ability.SubjectTarget, false),
		IfYouDo(ScratchN(1))))
	if s.Alive(e) {
		t.Fatalf("the kill step destroyed the chosen unit")
	}
	p := s.G.Players[1]
	if !InDiscardPile(p, inst) {
		t.Errorf("the unit that left before the step stays in the discard pile (FR-TGT-003)")
	}
	if InHand(p, inst) {
		t.Errorf("a target that is no longer on the battlefield is not returned to hand")
	}
	if _, ok := rlLeaveTo(s, e.ID, ZoneHand.String()); ok {
		t.Errorf("no leave event to hand is logged for it")
	}
	if n := FaceDownCount(s.G.Players[0]); n != 0 {
		t.Errorf("the return step counts 0, so the IfDone step does not run: %d Scratch Companies", n)
	}
}

func TestFR_ZON_004_FaceDownAssetReturnsAsItsCard(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	c := s.PutScratch(1)
	inst := c.Inst
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}}},
		SubjectStep(ability.OpReturnToHand, ability.SubjectTarget, false)))
	if s.Alive(c) {
		t.Fatalf("the face-down unit leaves the battlefield")
	}
	if !InHand(s.G.Players[1], inst) {
		t.Errorf("it goes to its owner's hand as its own printed card instance")
	}
	e, ok := rlLeaveTo(s, c.ID, ZoneHand.String())
	if !ok {
		t.Fatalf("a leave event to hand is logged")
	}
	if e.Card != "" {
		t.Errorf("a face-down asset's card is private in a hand, so the leave event names no card: %q", e.Card)
	}
}

func TestFR_ZON_004_SourceStillOnTheBattlefieldReturnsItself(t *testing.T) {
	s := NewScene(t)
	c := s.DeploySource(DeployTriggerWith(false, nil, SubjectStep(ability.OpReturnToHand, ability.SubjectSelf, false)))
	var inst *Instance
	for _, h := range s.G.Players[0].Hand {
		if h.Card == c {
			inst = h
		}
	}
	if AssetOf(s.G, c) != nil {
		t.Errorf("the source leaves the battlefield")
	}
	if inst == nil {
		t.Errorf("the source's card is in its owner's hand")
	}
}

func TestFR_ZON_004_ReturnAllMatchingUnits(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("E1", 1, 3, ability.Keywords{}))
	e2 := s.Put(1, ZoneReserves, Unit("E2", 1, 3, ability.Keywords{}))
	al := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 3, ability.Keywords{}))
	ret := ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectAll, Filter: OpposingUnit}
	s.DeploySource(DeployTriggerWith(false, nil, ret, IfYouDo(ScratchN(1))))
	for _, e := range []*Asset{e1, e2} {
		if s.Alive(e) {
			t.Errorf("%s leaves the battlefield", e)
		}
		if !InHand(s.G.Players[1], e.Inst) {
			t.Errorf("%s's card is in its owner's hand", e)
		}
	}
	if !s.Alive(al) {
		t.Errorf("an allied unit is not returned")
	}
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Errorf("the step counts what it moved, so the IfDone step runs: %d Scratch Companies, want 1", n)
	}
}

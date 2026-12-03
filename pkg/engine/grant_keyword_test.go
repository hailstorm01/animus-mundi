package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0219 (FR-LAY-001, FR-LAY-003, FR-TRN-003a, FR-ENT-103, wave F):
// OpGrantKeyword gives its Subject a keyword until end of turn (a Layer 3
// modifier that expires in Sub-Phase 4c with the Layer 5 power modifiers,
// SVY-R39), and a later step of one resolution acts on the asset a pile slot's
// card became when an earlier step deployed it. Cards are synthetic. Player 0
// is the active player and enacts a free Maneuver.

var gkAlliedUnit = ability.Target{Filter: ability.Filter{
	Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}

var gkPile = ability.Target{Filter: ability.Filter{
	Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}

var gkDeploy = ability.Step{Op: ability.OpDeployFree, Subject: ability.SubjectTarget, To: ability.ZoneMainTheater}

// grantStep is "<subject slot> gains kw until end of turn".
func grantStep(slot int, kw ability.Keywords) ability.Step {
	return ability.Step{Op: ability.OpGrantKeyword, Subject: ability.SubjectTarget, Target: slot, Keywords: kw}
}

// grantAlliedManeuver is a free Maneuver whose one target is an allied unit,
// with the given steps.
func grantAlliedManeuver(ss ...ability.Step) *Card {
	return Maneuver("Grant", 0, 0, ability.Effect{Targets: []ability.Target{gkAlliedUnit}, Steps: ss})
}

func gkEnact(s *Scene, c *Card) {
	s.T.Helper()
	s.Do(EnactAction(s.Give(0, c)))
}

// gkLater is a free Maneuver whose one target is a unit card in the
// controller's discard pile, with the given steps.
func gkLater(ss ...ability.Step) *Card {
	return Maneuver("Trance", 0, 0, ability.Effect{Targets: []ability.Target{gkPile}, Steps: ss})
}

// gkLaterSteps is first, then Stalwart and +2 power on the same pile slot.
func gkLaterSteps(first ability.Step) []ability.Step {
	return []ability.Step{first, grantStep(0, ability.Keywords{Stalwart: true}), ModifyTarget(2, 0)}
}

func TestFR_LAY_001_GrantedKeywordIsEffective(t *testing.T) {
	// Covers: FR-KWD-002c
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Rider", 1, 9, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 3, 20, ability.Keywords{}))
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true})))
	if !s.G.Keywords(u).Stalwart {
		t.Errorf("the granted unit effectively has Stalwart (FR-LAY-001 Layer 3)")
	}
	if u.Printed().Keywords.Stalwart {
		t.Errorf("a grant changes no printed keyword (FR-LAY-001)")
	}
	s.Do(s.Attack(u, foe))
	s.WantDamage(u, 1)
}

func TestFR_LAY_001_GrantedKeywordAddsToCornered(t *testing.T) {
	s := NewScene(t)
	card := Unit("Dancer", 2, 6, ability.Keywords{})
	card.Ability = &ability.Def{Cornered: ability.WhileCornered{Keywords: ability.Keywords{Resistant: 1}}}
	u := s.Put(0, ZoneMainTheater, card)
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Second Foe", 1, 5, ability.Keywords{}))
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true})))
	if got, want := s.G.Keywords(u), (ability.Keywords{Resistant: 1, Stalwart: true}); got != want {
		t.Errorf("a Cornered unit granted Stalwart has its Cornered keyword and Stalwart: %+v, want %+v (FR-LAY-001 Layer 3)", got, want)
	}
}

func TestFR_LAY_003_GrantedKeywordExpiresInSubPhase4c(t *testing.T) {
	// Covers: FR-TRN-001, SVY-R39
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Rider", 2, 9, ability.Keywords{}))
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true}), ModifyTarget(2, 0)))
	if !s.G.Keywords(u).Stalwart || s.G.Power(u) != 4 {
		t.Fatalf("until the turn ends the unit has Stalwart and power 4: Stalwart %v, power %d (SVY-R39)", s.G.Keywords(u).Stalwart, s.G.Power(u))
	}
	s.EndTurn()
	if !s.Alive(u) || u.Zone != ZoneMainTheater {
		t.Fatalf("the unit is still in the Main Theater after the turn ends: %v", u)
	}
	if s.G.Keywords(u).Stalwart {
		t.Errorf("the granted Stalwart expires in Sub-Phase 4c (FR-LAY-003, FR-TRN-001)")
	}
	if got := s.G.Power(u); got != 2 {
		t.Errorf("the +2 power expires with it: power %d, want printed 2 (SVY-R39)", got)
	}
}

func TestFR_LAY_001_GrantedKeywordKeptThroughMove(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneReserves, Unit("Rider", 2, 9, ability.Keywords{}))
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true}),
		MoveStep(ability.SubjectTarget, 0, ability.Filter{}, ability.ZoneMainTheater)))
	if a := s.G.Asset(u.ID); a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the unit moved to the Main Theater: %v", a)
	}
	if !s.G.Keywords(u).Stalwart {
		t.Errorf("a granted keyword is kept through a move between battlefield zones (FR-LAY-001)")
	}
}

func TestFR_ENT_103_FaceDownUnitKeepsGrantedKeyword(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Rider", 2, 9, ability.Keywords{}))
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true}),
		ability.Step{Op: ability.OpMorphScratch, Subject: ability.SubjectTarget}))
	if !u.FaceDown {
		t.Fatalf("the unit is face down")
	}
	if got, want := s.G.Keywords(u), (ability.Keywords{DeploysExhausted: true, Stalwart: true}); got != want {
		t.Errorf("a face-down unit keeps its temporary turn modifiers, so it has Stalwart besides its Scratch face's Deploys Exhausted: %+v, want %+v (FR-ENT-103)", got, want)
	}
}

func TestFR_LAY_001_EmptyGrantGrantsNothing(t *testing.T) {
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Rider", 2, 9, ability.Keywords{}))
	from := len(s.G.Log)
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{})))
	if got, want := s.G.Keywords(u), u.Printed().Keywords; got != want {
		t.Errorf("an empty grant gives no keyword: %+v, want the printed %+v (FR-LAY-001)", got, want)
	}
	if len(u.Modifiers) != 0 {
		t.Errorf("an empty grant adds no modifier: %+v", u.Modifiers)
	}
	if ev := EffectEvents(s.G, from, EventKeyword); len(ev) != 0 {
		t.Errorf("%d keyword events for a grant that granted nothing, want 0: %+v", len(ev), ev)
	}
}

func TestFR_LAY_001_GrantedKeywordSetIsEffective(t *testing.T) {
	// Covers: FR-KWD-002, FR-LAY-003
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Rider", 1, 9, ability.Keywords{Resistant: 1}))
	from := len(s.G.Log)
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Ward: true, Resistant: 2})))
	if got, want := s.G.Keywords(u), (ability.Keywords{Ward: true, Resistant: 3}); got != want {
		t.Errorf("the granted set adds to the printed one: %+v, want %+v (FR-LAY-001 Layer 3)", got, want)
	}
	ev := EffectEvents(s.G, from, EventKeyword)
	if wantDetail := fmt.Sprintf("%s gains Resistant 2, Ward until end of turn", u); len(ev) != 1 || ev[0].Target != u.ID || ev[0].Detail != wantDetail {
		t.Errorf("one keyword event naming the set, want detail %q: %+v", wantDetail, ev)
	}
	s.EndTurn()
	if got, want := s.G.Keywords(u), (ability.Keywords{Resistant: 1}); got != want {
		t.Errorf("the granted set expires in Sub-Phase 4c: %+v, want %+v (FR-LAY-003)", got, want)
	}
}

func TestEffectEvents_KeywordGrant(t *testing.T) {
	// ADR-0005: one event per asset acted on, in order.
	s := NewScene(t)
	rider := s.Put(0, ZoneMainTheater, Unit("Rider", 2, 9, ability.Keywords{}))
	sentry := s.Put(0, ZoneReserves, Unit("Sentry", 2, 3, ability.Keywords{}))
	want := []*Asset{rider, sentry} // a simultaneous step acts oldest first
	all := Maneuver("Mass Grant", 0, 0, Steps(ability.Step{Op: ability.OpGrantKeyword, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, Keywords: ability.Keywords{Stalwart: true}}))
	from := len(s.G.Log)
	gkEnact(s, all)
	ev := EffectEvents(s.G, from, EventKeyword)
	if len(ev) != len(want) || len(want) != 2 {
		t.Fatalf("one keyword event per unit granted, in order: %d events for %d units: %+v", len(ev), len(want), ev)
	}
	for i, a := range want {
		wantDetail := fmt.Sprintf("%s gains Stalwart until end of turn", a)
		if ev[i].Target != a.ID || ev[i].Player != -1 || ev[i].Card != "" || ev[i].Detail != wantDetail {
			t.Errorf("event %d = %+v, want Target %d, Player -1, empty Card, detail %q", i, ev[i], a.ID, wantDetail)
		}
	}
}

func TestEffectEvents_KeywordGrantFaceDownStaysHidden(t *testing.T) {
	s := NewScene(t)
	fd := s.PutScratch(0)
	from := len(s.G.Log)
	gkEnact(s, grantAlliedManeuver(grantStep(0, ability.Keywords{Stalwart: true})))
	ev := EffectEvents(s.G, from, EventKeyword)
	if len(ev) != 1 {
		t.Fatalf("one keyword event for the face-down unit, got %d", len(ev))
	}
	if want := fmt.Sprintf("%s gains Stalwart until end of turn", fd); ev[0].Detail != want || ev[0].Card != "" || ev[0].Target != fd.ID {
		t.Errorf("the event names the Scratch Company, not the hidden card: %+v, want detail %q", ev[0], want)
	}
}

func TestFR_TRN_003a_LaterStepActsOnTheDeployedCard(t *testing.T) {
	// Covers: FR-LAY-001
	s := NewScene(t)
	c := DfUnit("Rider", ZoneReserves)
	s.InDiscard(0, c)
	s.Script(0)
	from := len(s.G.Log)
	gkEnact(s, gkLater(gkLaterSteps(gkDeploy)...))
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the card is deployed into the Main Theater (FR-TRN-003a): %v", a)
	}
	if !s.G.Keywords(a).Stalwart {
		t.Errorf("the later step grants Stalwart to the asset the card became (FR-TRN-003a)")
	}
	if got := s.G.Power(a); got != 4 {
		t.Errorf("power %d, want printed 2 plus 2", got)
	}
	for _, kind := range []string{EventKeyword, EventPower} {
		ev := EffectEvents(s.G, from, kind)
		if len(ev) != 1 || ev[0].Target != a.ID {
			t.Errorf("one %s event naming the deployed asset %d, got %+v", kind, a.ID, ev)
		}
	}
}

func TestFR_TGT_003_LaterStepWithoutTheDeployDoesNothing(t *testing.T) {
	// Covers: FR-TRN-003a
	check := func(t *testing.T, s *Scene, from int) {
		t.Helper()
		for _, a := range s.G.Assets() {
			if a.Printed().Type != TypeUnit {
				continue
			}
			if s.G.Keywords(a).Stalwart || s.G.Power(a) != a.Printed().Power {
				t.Errorf("%s gained something: Stalwart %v, power %d", a, s.G.Keywords(a).Stalwart, s.G.Power(a))
			}
		}
		if ev := EffectEvents(s.G, from, EventKeyword); len(ev) != 0 {
			t.Errorf("no keyword event, got %+v", ev)
		}
	}
	t.Run("CardLeftThePile", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Bystander", 2, 5, ability.Keywords{}))
		c := DfUnit("Leaves", ZoneReserves)
		inst := s.InDiscard(0, c)[0]
		man := s.Give(0, gkLater(gkLaterSteps(gkDeploy)...))
		s.Script(0)
		moved := false
		s.AtPlace(nil, func() {
			moved = true
			if s.Fx.TakeCard(inst) {
				s.Fx.PutCard(inst, ZoneHand, false)
			}
		})
		from := len(s.G.Log)
		s.Do(EnactAction(man))
		if !moved {
			t.Fatalf("the Maneuver was placed on the stack")
		}
		if AssetOf(s.G, c) != nil {
			t.Errorf("a card that left the pile is not deployed (FR-TGT-003)")
		}
		check(t, s, from)
	})
	t.Run("DeploySkippedUnsupported", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Bystander", 2, 5, ability.Keywords{}))
		c := DfUnit("Odd", ZoneReserves)
		c.Unsupported = []string{"Some rule the kernel cannot run."}
		s.InDiscard(0, c)
		s.Script(0)
		from := len(s.G.Log)
		gkEnact(s, gkLater(gkLaterSteps(gkDeploy)...))
		if AssetOf(s.G, c) != nil {
			t.Errorf("an unsupported card is never deployed")
		}
		check(t, s, from)
	})
	t.Run("NotADeploy", func(t *testing.T) {
		s := NewScene(t)
		s.Put(0, ZoneMainTheater, Unit("Bystander", 2, 5, ability.Keywords{}))
		c := DfUnit("Rider", ZoneReserves)
		inst := s.InDiscard(0, c)[0]
		s.Script(0)
		from := len(s.G.Log)
		gkEnact(s, gkLater(gkLaterSteps(ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget})...))
		if !InHand(s.G.Players[0], inst) {
			t.Errorf("the card is in hand")
		}
		if AssetOf(s.G, c) != nil {
			t.Errorf("a card returned to hand is no asset")
		}
		check(t, s, from)
	})
}

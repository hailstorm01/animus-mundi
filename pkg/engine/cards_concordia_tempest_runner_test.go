package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0332: Tempest Runner (unit, Cavalry Tempest, R3 T0, 3/2, Main Theater
// or Reserves): "Exhaust: Regroup another chosen allied unit in the same zone."
// The real card is loaded from data/cards. Player 0 controls the Runner and is the
// active player unless a case says otherwise.

// trunScene is a scene with a Readied Runner in player 0's Main Theater.
func trunScene(t *testing.T) (*scene, *Asset) {
	t.Helper()
	s := newScene(t)
	r := s.put(0, ZoneMainTheater, s.card("Tempest Runner"))
	return s, r
}

func TestCard_TempestRunner_DeploysToEitherZone(t *testing.T) {
	// Covers: FR-TRN-003
	for _, z := range []Zone{ZoneMainTheater, ZoneReserves} {
		s := newScene(t)
		c := s.card("Tempest Runner")
		s.deployPaid(0, c, z, 3, 0)
		a := assetOf(s.g, c)
		if a == nil || a.Zone != z {
			t.Fatalf("the Runner is on the battlefield in %v after deploying there (FR-TRN-003)", z)
		}
		if p := a.Printed(); p.Power != 3 || p.Health != 2 || p.Type != TypeUnit {
			t.Errorf("zone %v: the Runner is a 3/2 unit: got %d/%d type %v", z, p.Power, p.Health, p.Type)
		}
		if a.Exhausted {
			t.Errorf("zone %v: a newly deployed unit enters Readied (FR-SET-004)", z)
		}
		if s.g.Players[0].Req != 0 {
			t.Errorf("zone %v: the Runner costs 3 Requisition: %d left", z, s.g.Players[0].Req)
		}
	}
}

func TestCard_TempestRunner_RegroupsAnotherAlliedUnitInTheSameZone(t *testing.T) {
	// Covers: FR-KWD-002n, FR-ACT-001
	s, r := trunScene(t)
	a := exhausted(s.put(0, ZoneMainTheater, unit("A", 1, 5, ability.Keywords{})))
	b := exhausted(s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{})))
	s.setPool(0, 2, 1)
	s.script(0, Answer{Picks: []int{0}})
	from := len(s.g.Log)
	s.do(activate(r, 0))
	d := targetAsk(t, s)
	chosen := s.g.Asset(d.Options[0].Ref)
	if chosen != a && chosen != b {
		t.Fatalf("the first option is not one of the two allied units")
	}
	other := a
	if chosen == a {
		other = b
	}
	if chosen.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied (FR-KWD-002n)")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was readied; only the chosen one is (FR-KWD-002n)")
	}
	if !r.Exhausted {
		t.Errorf("the Runner is Readied, want Exhausted (its exhaust cost, FR-ACT-001)")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("want one ready event naming the chosen unit, got %+v", evs)
	}
	if p := s.g.Players[0]; p.Req != 2 || p.Tac != 1 {
		t.Errorf("pool R%d T%d, want R2 T1 (the ability costs no resources, FR-ACT-001)", p.Req, p.Tac)
	}
}

func TestCard_TempestRunner_OffersOnlyOtherAlliedUnitsInItsZone(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R44, SVY-R34, FR-ZON-005
	s, r := trunScene(t)
	u1 := exhausted(s.put(0, ZoneMainTheater, unit("Tired", 1, 5, ability.Keywords{})))
	u2 := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	sc := s.putScratch(0)
	s.moveTo(sc, ZoneMainTheater)
	s.put(0, ZoneMainTheater, structure("Wall", 0, 5, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	exhausted(s.put(0, ZoneReserves, unit("Reserve", 1, 5, ability.Keywords{})))
	s.script(0, Answer{Picks: []int{0}})
	s.do(activate(r, 0))
	wantOptions(t, targetAsk(t, s), "the Runner's targets: the three allied units in the Main Theater, not itself", u1, u2, sc)

	t.Run("Reserves", func(t *testing.T) {
		s := newScene(t)
		r := s.put(0, ZoneReserves, s.card("Tempest Runner"))
		a := exhausted(s.put(0, ZoneReserves, unit("A", 1, 5, ability.Keywords{})))
		b := exhausted(s.put(0, ZoneReserves, unit("B", 1, 5, ability.Keywords{})))
		exhausted(s.put(0, ZoneMainTheater, unit("Theater", 1, 5, ability.Keywords{})))
		s.put(1, ZoneReserves, unit("FoeRes", 1, 5, ability.Keywords{}))
		s.script(0, Answer{Picks: []int{0}})
		s.do(activate(r, 0))
		wantOptions(t, targetAsk(t, s), "the Runner in Reserves offers the allied units in player 0's Reserves", a, b)
	})
}

func TestCard_TempestRunner_ReadiedUnitMayBeChosen(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n
	s, r := trunScene(t)
	fresh := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	tired := exhausted(s.put(0, ZoneMainTheater, unit("Tired", 1, 5, ability.Keywords{})))
	var asked []Decision
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		asked = append(asked, d)
		for i, o := range d.Options {
			if o.Ref == fresh.ID {
				return Answer{Picks: []int{i}}
			}
		}
		t.Errorf("the Readied unit was not offered (SVY-R57)")
		return Answer{Timeout: true}
	})
	from := len(s.g.Log)
	s.do(activate(r, 0))
	if len(asked) != 1 {
		t.Fatalf("%d target questions, want 1", len(asked))
	}
	wantOptions(t, asked[0], "a Readied unit is a legal choice (SVY-R57)", fresh, tired)
	if fresh.Exhausted {
		t.Errorf("the chosen Readied unit is Exhausted, want it to stay Readied")
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (nothing changed)", n)
	}
	if !r.Exhausted {
		t.Errorf("the Runner is still Readied; its cost is paid regardless")
	}
	if !tired.Exhausted {
		t.Errorf("the unchosen Exhausted unit was readied")
	}
}

func TestCard_TempestRunner_AlliedWardedUnitIsOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s, r := trunScene(t)
	w := s.put(0, ZoneMainTheater, unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	w.Exhausted = true
	u := exhausted(s.put(0, ZoneMainTheater, unit("Plain", 1, 5, ability.Keywords{})))
	s.script(0, Answer{Picks: []int{0}})
	s.do(activate(r, 0))
	wantOptions(t, targetAsk(t, s), "Ward stops only opponents, so an allied Warded unit is offered", w, u)
}

func TestCard_TempestRunner_NeedsAnotherAlliedUnitInItsZone(t *testing.T) {
	// Covers: SVY-R36, FR-ACT-001
	s, r := trunScene(t)
	exhausted(s.put(0, ZoneReserves, unit("Reserve", 1, 5, ability.Keywords{})))
	s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	if offersActivate(s.g, r, 0) {
		t.Errorf("Activate is offered with no other allied unit in the Runner's zone (SVY-R36)")
	}
	s.reject(activate(r, 0))
	if r.Exhausted {
		t.Errorf("a rejected Activate exhausted the Runner")
	}
	exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	if !offersActivate(s.g, r, 0) {
		t.Errorf("Activate is not offered with another allied unit in the Main Theater")
	}
}

func TestCard_TempestRunner_NotOfferedWhileExhausted(t *testing.T) {
	// Covers: FR-ACT-002
	s, r := trunScene(t)
	r.Exhausted = true
	u := exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	if offersActivate(s.g, r, 0) {
		t.Errorf("Activate is offered while the Runner is Exhausted (FR-ACT-002)")
	}
	s.reject(activate(r, 0))
	if !u.Exhausted {
		t.Errorf("a rejected Activate readied a unit")
	}
}

func TestCard_TempestRunner_MayActivateTheTurnItDeploys(t *testing.T) {
	// Covers: FR-SET-004
	s := newScene(t)
	exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	c := s.card("Tempest Runner")
	s.deployPaid(0, c, ZoneMainTheater, 3, 0)
	r := assetOf(s.g, c)
	if r == nil {
		t.Fatalf("the Runner did not deploy")
	}
	if !offersActivate(s.g, r, 0) {
		t.Errorf("the Runner is not offered Activate the turn it deploys (FR-SET-004: no summoning sickness)")
	}
}

func TestCard_TempestRunner_OneLegalUnitIsTakenUnasked(t *testing.T) {
	// Covers: FR-MOD-001
	s, r := trunScene(t)
	u := exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	s.script(0)
	s.do(activate(r, 0))
	for _, d := range s.asked(0) {
		if d.Kind == DecideTarget {
			t.Errorf("a target question was asked with one legal unit (FR-MOD-001 §1 Single-Option Fast-Path)")
		}
	}
	if u.Exhausted {
		t.Errorf("the only legal unit is Exhausted, want Readied")
	}
}

func TestCard_TempestRunner_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R16
	s, r := trunScene(t)
	a := exhausted(s.put(0, ZoneMainTheater, unit("A", 1, 5, ability.Keywords{})))
	b := exhausted(s.put(0, ZoneMainTheater, unit("B", 1, 5, ability.Keywords{})))
	s.script(0, Answer{Timeout: true})
	s.do(activate(r, 0))
	d := targetAsk(t, s)
	first := s.g.Asset(d.Options[0].Ref)
	if first != a && first != b {
		t.Fatalf("the first option is neither allied unit")
	}
	other := a
	if first == a {
		other = b
	}
	if first.Exhausted {
		t.Errorf("a timeout takes the first option in fixed order, which is readied (FR-MOD-001 §6, SVY-R16)")
	}
	if !other.Exhausted {
		t.Errorf("the other unit was readied on a timeout")
	}
}

func TestCard_TempestRunner_TwoRunnersReadyEachOther(t *testing.T) {
	// Covers: FR-KWD-002n, FR-ACT-002
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, s.card("Tempest Runner"))
	b := s.put(0, ZoneMainTheater, s.card("Tempest Runner"))
	b.Exhausted = true
	s.script(0)
	from := len(s.g.Log)
	s.do(activate(a, 0))
	if b.Exhausted || !a.Exhausted {
		t.Fatalf("after A activates: A exhausted %v, B exhausted %v; want A Exhausted, B Readied", a.Exhausted, b.Exhausted)
	}
	s.do(activate(b, 0))
	if a.Exhausted || !b.Exhausted {
		t.Fatalf("after B activates: A exhausted %v, B exhausted %v; want A Readied, B Exhausted", a.Exhausted, b.Exhausted)
	}
	if !offersActivate(s.g, a, 0) {
		t.Errorf("A is not offered Activate again (FR-ACT-002: it is Readied)")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 2 || evs[0].Target != b.ID || evs[1].Target != a.ID {
		t.Errorf("want two ready events naming B then A, got %+v", evs)
	}
}

func TestCard_TempestRunner_ZoneLockedWhenTheRunnerMoves(t *testing.T) {
	// Covers: SVY-R44, FR-TGT-003
	s := newScene(t)
	c := s.cardWithTrigger("Tempest Runner", exhaustTrigger(
		ability.Step{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectSelf}))
	r := s.put(0, ZoneMainTheater, c)
	u := exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	s.script(0)
	s.do(activate(r, 0))
	if r.Zone != ZoneReserves {
		t.Fatalf("setup: the Runner is in %v, want Reserves (its move trigger resolves first)", r.Zone)
	}
	if u.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied: the zone was locked on placement (SVY-R44)")
	}
}

func TestCard_TempestRunner_TargetThatLeftTheZoneIsNotReadied(t *testing.T) {
	// Covers: SVY-R44, FR-TGT-003
	s := newScene(t)
	c := s.cardWithTrigger("Tempest Runner", exhaustTrigger(ability.Step{Op: ability.OpMoveZone,
		To: ability.ZoneReserves, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}}))
	r := s.put(0, ZoneMainTheater, c)
	u := exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	s.script(0)
	from := len(s.g.Log)
	s.do(activate(r, 0))
	if u.Zone != ZoneReserves {
		t.Fatalf("setup: the ally is in %v, want Reserves", u.Zone)
	}
	if !u.Exhausted {
		t.Errorf("the chosen unit left the locked zone, so it stays Exhausted (SVY-R44, FR-TGT-003)")
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0", n)
	}
}

func TestCard_TempestRunner_SourceGoneStillRegroups(t *testing.T) {
	// Covers: FR-TGT-003, FR-ZON-004, SVY-R44
	s := newScene(t)
	c := s.cardWithTrigger("Tempest Runner", exhaustTrigger(
		ability.Step{Op: ability.OpKill, Subject: ability.SubjectSelf}))
	r := s.put(0, ZoneMainTheater, c)
	u := exhausted(s.put(0, ZoneMainTheater, unit("Ally", 1, 5, ability.Keywords{})))
	s.script(0)
	s.do(activate(r, 0))
	if s.alive(r) {
		t.Fatalf("setup: the Runner is still on the battlefield, want it dead before the ability resolves")
	}
	if u.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied: the ability resolves from last-known information (FR-ZON-004)")
	}
}

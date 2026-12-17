package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0332: Tempest Runner (unit, Cavalry Tempest, R3 T0, 3/2, Main Theater
// or Reserves): "Exhaust: Regroup another chosen allied unit in the same zone."
// The real card is loaded from data/cards. Player 0 controls the Runner and is the
// active player unless a case says otherwise.

// trunScene is a scene with a Readied Runner in player 0's Main Theater.
func trunScene(t *testing.T) (*Scene, *Asset) {
	t.Helper()
	s := NewScene(t)
	r := s.Put(0, ZoneMainTheater, s.Card("Tempest Runner"))
	return s, r
}

func TestCard_TempestRunner_DeploysToEitherZone(t *testing.T) {
	// Covers: FR-TRN-003
	for _, z := range []Zone{ZoneMainTheater, ZoneReserves} {
		s := NewScene(t)
		c := s.Card("Tempest Runner")
		DeployPaid(s, 0, c, z, 3, 0)
		a := AssetOf(s.G, c)
		if a == nil || a.Zone != z {
			t.Fatalf("the Runner is on the battlefield in %v after deploying there (FR-TRN-003)", z)
		}
		if p := a.Printed(); p.Power != 3 || p.Health != 2 || p.Type != TypeUnit {
			t.Errorf("zone %v: the Runner is a 3/2 unit: got %d/%d type %v", z, p.Power, p.Health, p.Type)
		}
		if a.Exhausted {
			t.Errorf("zone %v: a newly deployed unit enters Readied (FR-SET-004)", z)
		}
		if s.G.Players[0].Req != 0 {
			t.Errorf("zone %v: the Runner costs 3 Requisition: %d left", z, s.G.Players[0].Req)
		}
	}
}

func TestCard_TempestRunner_RegroupsAnotherAlliedUnitInTheSameZone(t *testing.T) {
	// Covers: FR-KWD-002n, FR-ACT-001
	s, r := trunScene(t)
	a := Exhausted(s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{})))
	b := Exhausted(s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{})))
	s.SetPool(0, 2, 1)
	s.Script(0, Answer{Picks: []int{0}})
	from := len(s.G.Log)
	s.Do(Activate(r, 0))
	d := TargetAsk(t, s)
	chosen := s.G.Asset(d.Options[0].Ref)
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
	evs := EffectEvents(s.G, from, EventReady)
	if len(evs) != 1 || evs[0].Target != chosen.ID {
		t.Errorf("want one ready event naming the chosen unit, got %+v", evs)
	}
	if p := s.G.Players[0]; p.Req != 2 || p.Tac != 1 {
		t.Errorf("pool R%d T%d, want R2 T1 (the ability costs no resources, FR-ACT-001)", p.Req, p.Tac)
	}
}

func TestCard_TempestRunner_OffersOnlyOtherAlliedUnitsInItsZone(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R44, SVY-R34, FR-ZON-005
	s, r := trunScene(t)
	u1 := Exhausted(s.Put(0, ZoneMainTheater, Unit("Tired", 1, 5, ability.Keywords{})))
	u2 := s.Put(0, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
	sc := s.PutScratch(0)
	s.MoveTo(sc, ZoneMainTheater)
	s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	Exhausted(s.Put(0, ZoneReserves, Unit("Reserve", 1, 5, ability.Keywords{})))
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(Activate(r, 0))
	WantOptions(t, TargetAsk(t, s), "the Runner's targets: the three allied units in the Main Theater, not itself", u1, u2, sc)

	t.Run("Reserves", func(t *testing.T) {
		s := NewScene(t)
		r := s.Put(0, ZoneReserves, s.Card("Tempest Runner"))
		a := Exhausted(s.Put(0, ZoneReserves, Unit("A", 1, 5, ability.Keywords{})))
		b := Exhausted(s.Put(0, ZoneReserves, Unit("B", 1, 5, ability.Keywords{})))
		Exhausted(s.Put(0, ZoneMainTheater, Unit("Theater", 1, 5, ability.Keywords{})))
		s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
		s.Script(0, Answer{Picks: []int{0}})
		s.Do(Activate(r, 0))
		WantOptions(t, TargetAsk(t, s), "the Runner in Reserves offers the allied units in player 0's Reserves", a, b)
	})
}

func TestCard_TempestRunner_ReadiedUnitMayBeChosen(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n
	s, r := trunScene(t)
	fresh := s.Put(0, ZoneMainTheater, Unit("Fresh", 1, 5, ability.Keywords{}))
	tired := Exhausted(s.Put(0, ZoneMainTheater, Unit("Tired", 1, 5, ability.Keywords{})))
	var asked []Decision
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		asked = append(asked, d)
		for i, o := range d.Options {
			if o.Ref == fresh.ID {
				return Answer{Picks: []int{i}}
			}
		}
		t.Errorf("the Readied unit was not offered (SVY-R57)")
		return Answer{Timeout: true}
	})
	from := len(s.G.Log)
	s.Do(Activate(r, 0))
	if len(asked) != 1 {
		t.Fatalf("%d target questions, want 1", len(asked))
	}
	WantOptions(t, asked[0], "a Readied unit is a legal choice (SVY-R57)", fresh, tired)
	if fresh.Exhausted {
		t.Errorf("the chosen Readied unit is Exhausted, want it to stay Readied")
	}
	if n := len(EffectEvents(s.G, from, EventReady)); n != 0 {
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
	w := s.Put(0, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	w.Exhausted = true
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Plain", 1, 5, ability.Keywords{})))
	s.Script(0, Answer{Picks: []int{0}})
	s.Do(Activate(r, 0))
	WantOptions(t, TargetAsk(t, s), "Ward stops only opponents, so an allied Warded unit is offered", w, u)
}

func TestCard_TempestRunner_NeedsAnotherAlliedUnitInItsZone(t *testing.T) {
	// Covers: SVY-R36, FR-ACT-001
	s, r := trunScene(t)
	Exhausted(s.Put(0, ZoneReserves, Unit("Reserve", 1, 5, ability.Keywords{})))
	s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	if OffersActivate(s.G, r, 0) {
		t.Errorf("Activate is offered with no other allied unit in the Runner's zone (SVY-R36)")
	}
	s.Reject(Activate(r, 0))
	if r.Exhausted {
		t.Errorf("a rejected Activate exhausted the Runner")
	}
	Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	if !OffersActivate(s.G, r, 0) {
		t.Errorf("Activate is not offered with another allied unit in the Main Theater")
	}
}

func TestCard_TempestRunner_NotOfferedWhileExhausted(t *testing.T) {
	// Covers: FR-ACT-002
	s, r := trunScene(t)
	r.Exhausted = true
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	if OffersActivate(s.G, r, 0) {
		t.Errorf("Activate is offered while the Runner is Exhausted (FR-ACT-002)")
	}
	s.Reject(Activate(r, 0))
	if !u.Exhausted {
		t.Errorf("a rejected Activate readied a unit")
	}
}

func TestCard_TempestRunner_MayActivateTheTurnItDeploys(t *testing.T) {
	// Covers: FR-SET-004
	s := NewScene(t)
	Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	c := s.Card("Tempest Runner")
	DeployPaid(s, 0, c, ZoneMainTheater, 3, 0)
	r := AssetOf(s.G, c)
	if r == nil {
		t.Fatalf("the Runner did not deploy")
	}
	if !OffersActivate(s.G, r, 0) {
		t.Errorf("the Runner is not offered Activate the turn it deploys (FR-SET-004: no summoning sickness)")
	}
}

func TestCard_TempestRunner_OneLegalUnitIsTakenUnasked(t *testing.T) {
	// Covers: FR-MOD-001
	s, r := trunScene(t)
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	s.Script(0)
	s.Do(Activate(r, 0))
	for _, d := range s.Asked(0) {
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
	a := Exhausted(s.Put(0, ZoneMainTheater, Unit("A", 1, 5, ability.Keywords{})))
	b := Exhausted(s.Put(0, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{})))
	s.Script(0, Answer{Timeout: true})
	s.Do(Activate(r, 0))
	d := TargetAsk(t, s)
	first := s.G.Asset(d.Options[0].Ref)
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
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, s.Card("Tempest Runner"))
	b := s.Put(0, ZoneMainTheater, s.Card("Tempest Runner"))
	b.Exhausted = true
	s.Script(0)
	from := len(s.G.Log)
	s.Do(Activate(a, 0))
	if b.Exhausted || !a.Exhausted {
		t.Fatalf("after A activates: A exhausted %v, B exhausted %v; want A Exhausted, B Readied", a.Exhausted, b.Exhausted)
	}
	s.Do(Activate(b, 0))
	if a.Exhausted || !b.Exhausted {
		t.Fatalf("after B activates: A exhausted %v, B exhausted %v; want A Readied, B Exhausted", a.Exhausted, b.Exhausted)
	}
	if !OffersActivate(s.G, a, 0) {
		t.Errorf("A is not offered Activate again (FR-ACT-002: it is Readied)")
	}
	evs := EffectEvents(s.G, from, EventReady)
	if len(evs) != 2 || evs[0].Target != b.ID || evs[1].Target != a.ID {
		t.Errorf("want two ready events naming B then A, got %+v", evs)
	}
}

func TestCard_TempestRunner_ZoneLockedWhenTheRunnerMoves(t *testing.T) {
	// Covers: SVY-R44, FR-TGT-003
	s := NewScene(t)
	c := CardWithTrigger(s, "Tempest Runner", ExhaustTrigger(
		ability.Step{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectSelf}))

	r := s.Put(0, ZoneMainTheater, c)
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	s.Script(0)
	s.Do(Activate(r, 0))
	if r.Zone != ZoneReserves {
		t.Fatalf("setup: the Runner is in %v, want Reserves (its move trigger resolves first)", r.Zone)
	}
	if u.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied: the zone was locked on placement (SVY-R44)")
	}
}

func TestCard_TempestRunner_TargetThatLeftTheZoneIsNotReadied(t *testing.T) {
	// Covers: SVY-R44, FR-TGT-003
	s := NewScene(t)
	c := CardWithTrigger(s, "Tempest Runner", ExhaustTrigger(ability.Step{Op: ability.OpMoveZone,
		To: ability.ZoneReserves, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}}))

	r := s.Put(0, ZoneMainTheater, c)
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	s.Script(0)
	from := len(s.G.Log)
	s.Do(Activate(r, 0))
	if u.Zone != ZoneReserves {
		t.Fatalf("setup: the ally is in %v, want Reserves", u.Zone)
	}
	if !u.Exhausted {
		t.Errorf("the chosen unit left the locked zone, so it stays Exhausted (SVY-R44, FR-TGT-003)")
	}
	if n := len(EffectEvents(s.G, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0", n)
	}
}

func TestCard_TempestRunner_SourceGoneStillRegroups(t *testing.T) {
	// Covers: FR-TGT-003, FR-ZON-004, SVY-R44
	s := NewScene(t)
	c := CardWithTrigger(s, "Tempest Runner", ExhaustTrigger(
		ability.Step{Op: ability.OpKill, Subject: ability.SubjectSelf}))

	r := s.Put(0, ZoneMainTheater, c)
	u := Exhausted(s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{})))
	s.Script(0)
	s.Do(Activate(r, 0))
	if s.Alive(r) {
		t.Fatalf("setup: the Runner is still on the battlefield, want it dead before the ability resolves")
	}
	if u.Exhausted {
		t.Errorf("the chosen unit is Exhausted, want Readied: the ability resolves from last-known information (FR-ZON-004)")
	}
}

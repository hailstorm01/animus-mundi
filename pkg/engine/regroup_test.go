package engine

import (
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0330: OpReady readies each Subject asset that is Exhausted
// (Regroup, FR-KWD-002n) and logs a ready event for each. A Readied asset may be
// chosen, stays Readied and does not count (SVY-R57). Cards are synthetic.
// Player 0 is the active player.

var readyStep = ability.Step{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}

var readyAllAllied = ability.Step{Op: ability.OpReady, Subject: ability.SubjectAll,
	Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}

func TestFR_KWD_002n_RegroupReadiesAnExhaustedAsset(t *testing.T) {
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, unit("Tired", 2, 5, ability.Keywords{Armor: 1}))
	a.Exhausted = true
	a.Damage = 2
	enactOn(s, ability.AllegianceAllied, readyStep)
	if s.g.Asset(a.ID) != a {
		t.Fatalf("the unit is not the same asset (FR-KWD-002n: it changes state, nothing else)")
	}
	if a.Exhausted {
		t.Errorf("unit is Exhausted, want Readied (FR-KWD-002n: Exhausted to Readied)")
	}
	if a.Zone != ZoneMainTheater || !inAssets(s.g.Theater, a) {
		t.Errorf("unit left the Main Theater (a regroup does not move it)")
	}
	if a.Damage != 2 || a.Armor != 1 {
		t.Errorf("damage %d, Armor %d, want 2 and 1 (state is kept)", a.Damage, a.Armor)
	}
}

func TestFR_KWD_002n_ReadiedAssetMayBeChosenAndStaysReadied(t *testing.T) {
	// Covers: SVY-R57, FR-TGT-001
	s := newScene(t)
	ready := s.put(0, ZoneMainTheater, unit("Fresh", 2, 5, ability.Keywords{}))
	ready.Damage = 3
	tired := s.put(0, ZoneMainTheater, unit("Tired", 2, 5, ability.Keywords{}))
	tired.Exhausted = true
	var asked []Decision
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		asked = append(asked, d)
		for i, o := range d.Options {
			if o.Ref == ready.ID {
				return Answer{Picks: []int{i}}
			}
		}
		t.Errorf("the Readied unit was not offered: %v", refs(d))
		return Answer{Timeout: true}
	})
	inst := s.give(0, maneuver("Regroup and Mend", 0, 0, ability.Effect{
		Targets: []ability.Target{tgt(ability.AllegianceAllied, ability.KindUnit, false)},
		Steps: []ability.Step{readyStep,
			{Op: ability.OpHeal, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0}},
	}))
	from := len(s.g.Log)
	s.do(enactAction(inst))
	if len(asked) != 1 {
		t.Fatalf("%d target decisions, want 1", len(asked))
	}
	wantOptions(t, asked[0], "targets (SVY-R57: a Readied asset is a legal choice)", ready, tired)
	if ready.Exhausted {
		t.Errorf("the Readied unit is Exhausted, want it to stay Readied (SVY-R57)")
	}
	if ready.Damage != 1 {
		t.Errorf("damage %d, want 1 (the rest of the effect still applies, FR-TGT-001)", ready.Damage)
	}
	if n := len(effectEvents(s.g, from, EventReady)); n != 0 {
		t.Errorf("%d ready events, want 0 (nothing changed)", n)
	}
	if !tired.Exhausted {
		t.Errorf("the unchosen Exhausted unit was readied")
	}
}

func TestFR_KWD_002n_RegroupAllReadiesEachExhaustedMatch(t *testing.T) {
	s := newScene(t)
	src := s.effectSource(readyAllAllied)
	inMT := s.put(0, ZoneMainTheater, unit("Tired A", 1, 5, ability.Keywords{}))
	inRes := s.put(0, ZoneReserves, unit("Tired B", 1, 5, ability.Keywords{}))
	fresh := s.put(0, ZoneMainTheater, unit("Fresh", 1, 5, ability.Keywords{}))
	wall := s.put(0, ZoneMainTheater, structure("Wall", 0, 9, ability.Keywords{}))
	foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	for _, a := range []*Asset{inMT, inRes, wall, foe} {
		a.Exhausted = true
	}
	from := len(s.g.Log)
	s.do(activate(src, 0))
	if inMT.Exhausted || inRes.Exhausted {
		t.Errorf("Main Theater unit Exhausted %v, Reserves unit Exhausted %v; want both Readied", inMT.Exhausted, inRes.Exhausted)
	}
	if fresh.Exhausted {
		t.Errorf("the Readied unit became Exhausted")
	}
	if !wall.Exhausted || !foe.Exhausted {
		t.Errorf("the allied structure or the opposing unit was readied; the filter leaves them alone")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 2 {
		t.Fatalf("%d ready events, want 2 (one per asset readied): %+v", len(evs), evs)
	}
	if evs[0].Target != inMT.ID || evs[1].Target != inRes.ID {
		t.Errorf("event targets %d, %d; want %d, %d (oldest first)", evs[0].Target, evs[1].Target, inMT.ID, inRes.ID)
	}
}

func TestFR_KWD_002n_RegroupSelfReadiesTheSource(t *testing.T) {
	s := newScene(t)
	src := s.put(0, ZoneMainTheater, actUnit("Runner", nil,
		actAbility([]ability.Cost{actExhaust}, ability.Step{Op: ability.OpReady, Subject: ability.SubjectSelf})))
	from := len(s.g.Log)
	s.do(activate(src, 0))
	if src.Exhausted {
		t.Errorf("source is Exhausted, want Readied (the cost exhausted it, the step readied it)")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 || evs[0].Target != src.ID {
		t.Errorf("ready events %+v, want exactly one naming the source (%d)", evs, src.ID)
	}
}

func TestFR_KWD_002n_RegroupStepCountsForIfDone(t *testing.T) {
	for _, c := range []struct {
		name      string
		exhausted bool
		drawn     int
	}{
		{"an Exhausted unit", true, 1},
		{"every unit Readied", false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newScene(t)
			s.onTop(0, filler(3)...)
			src := s.put(0, ZoneMainTheater, actUnit("Engine", nil, actAbility(nil, readyAllAllied,
				ability.Step{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfDone: true})))
			u := s.put(0, ZoneMainTheater, unit("Unit", 1, 5, ability.Keywords{}))
			u.Exhausted = c.exhausted
			before := len(s.g.Players[0].Hand)
			s.do(activate(src, 0))
			if got := len(s.g.Players[0].Hand) - before; got != c.drawn {
				t.Errorf("hand grew by %d, want %d (the step counts the assets it readied)", got, c.drawn)
			}
		})
	}
}

func TestFR_KWD_002n_RegroupedUnitMayAttackAgain(t *testing.T) {
	s := newScene(t)
	u := s.put(0, ZoneMainTheater, unit("Attacker", 2, 5, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Foe", 1, 5, ability.Keywords{}))
	u.Exhausted = true
	canAttack := func() bool {
		for _, a := range s.g.LegalActions() {
			if a.Kind == ActAttack && a.Asset == u.ID {
				return true
			}
		}
		return false
	}
	if canAttack() {
		t.Fatalf("precondition: an Exhausted unit is offered an attack")
	}
	enactOn(s, ability.AllegianceAllied, readyStep)
	if !canAttack() {
		t.Errorf("the regrouped unit is not offered an attack (FR-KWD-002n: it may act again)")
	}
}

func TestFR_ZON_005_RegroupReadiesAScratchCompany(t *testing.T) {
	s := newScene(t)
	sc := s.putScratch(0)
	if !sc.Exhausted {
		t.Fatalf("precondition: a Scratch Company enters Exhausted")
	}
	src := s.effectSource(readyAllAllied)
	s.do(activate(src, 0))
	if sc.Exhausted {
		t.Errorf("the Scratch Company is Exhausted, want Readied (FR-ZON-005: an effect readies it)")
	}
}

func TestEffectEvents_ReadyLogsTheChange(t *testing.T) {
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, unit("Tired", 2, 5, ability.Keywords{}))
	a.Exhausted = true
	from := len(s.g.Log)
	enactOn(s, ability.AllegianceAllied, readyStep)
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 {
		t.Fatalf("%d ready events, want 1: %+v", len(evs), evs)
	}
	e := evs[0]
	if e.Player != -1 || e.Target != a.ID || e.Amount != 0 || e.Card != "" {
		t.Errorf("player %d, target %d, amount %d, card %q; want -1, %d, 0, no card", e.Player, e.Target, e.Amount, e.Card, a.ID)
	}
	if want := a.String() + " readies"; e.Detail != want {
		t.Errorf("detail %q, want %q", e.Detail, want)
	}
}

func TestEffectEvents_ReadyFaceDownAssetStaysHidden(t *testing.T) {
	s := newScene(t)
	fd := s.putScratch(0)
	from := len(s.g.Log)
	enactOn(s, ability.AllegianceAllied, readyStep)
	if fd.Exhausted {
		t.Fatalf("precondition: the Scratch Company is readied")
	}
	evs := effectEvents(s.g, from, EventReady)
	if len(evs) != 1 {
		t.Fatalf("%d ready events, want 1", len(evs))
	}
	e := evs[0]
	if e.Card != "" || strings.Contains(e.Detail, "Filler") || !strings.Contains(e.Detail, fd.String()) {
		t.Errorf("the event names the hidden card: card %q, detail %q", e.Card, e.Detail)
	}
}

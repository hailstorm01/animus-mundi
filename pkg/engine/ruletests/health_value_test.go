package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0342 (SVY-R10, FR-LAY-001, FR-LAY-002, FR-ZON-004, FR-ACT-001):
// a step's number can be its source's Current Health (ability.ValueSourceHealth).
// Cards are synthetic. Player 0 is the active player and controls "Test Cathedral"
// (power 0, Health 7), whose activated ability deals damage equal to its Current
// Health to a chosen unit. Player 1 controls the only unit.

// healthDamageStep deals damage equal to the source's Current Health to the chosen unit.
var healthDamageStep = ability.Step{
	Op:      ability.OpDealDamage,
	Amount:  ability.Value{From: ability.ValueSourceHealth},
	Subject: ability.SubjectTarget,
	Target:  0,
}

// healthScene is a scene with the cathedral and the victim unit (power 1, the given Health).
// The cathedral's ability runs the given steps, or just the damage step when there are none.
func healthScene(t *testing.T, victimHealth int, steps ...ability.Step) (s *Scene, cathedral, victim *Asset) {
	t.Helper()
	if len(steps) == 0 {
		steps = []ability.Step{healthDamageStep}
	}
	s = NewScene(t)
	c := Structure("Test Cathedral", 0, 7, ability.Keywords{})
	c.Ability = &ability.Def{Activated: []ability.Activated{ActivatedAbility([]ability.Cost{ExhaustSelfCost}, steps...)}}
	c.Ability.Activated[0].Effect.Targets = []ability.Target{{Filter: ability.Filter{Kinds: ability.KindUnit}}}
	cathedral = s.Put(0, ZoneMainTheater, c)
	victim = s.Put(1, ZoneMainTheater, Unit("Victim", 1, victimHealth, ability.Keywords{}))
	return s, cathedral, victim
}

// wantHealthDamage checks the damage on the victim and the one damage event.
func wantHealthDamage(t *testing.T, s *Scene, victim *Asset, sourceID, want int) {
	t.Helper()
	s.WantDamage(victim, want)
	evs := EffectEvents(s.G, 0, EventDamage)
	if len(evs) != 1 {
		t.Fatalf("%d damage events, want 1: %+v", len(evs), evs)
	}
	if evs[0].Raw != want || evs[0].Source != sourceID || evs[0].Target != victim.ID {
		t.Errorf("damage event raw %d from %d to %d; want raw %d from the structure (%d) to the unit (%d) (SVY-R10)",
			evs[0].Raw, evs[0].Source, evs[0].Target, want, sourceID, victim.ID)
	}
}

func TestFR_LAY_002_HealthValueReadsCurrentHealth(t *testing.T) {
	// Covers: FR-LAY-002, FR-ACT-001
	cases := []struct {
		name   string
		damage int
		want   int
	}{
		{"undamaged deals Maximum Health", 0, 7},
		{"3 damage deals Current Health, not Maximum Health", 3, 4},
		{"6 damage deals 1", 6, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, cat, victim := healthScene(t, 20)
			cat.Damage = c.damage
			s.Do(Activate(cat, 0))
			wantHealthDamage(t, s, victim, cat.ID, c.want)
		})
	}
}

func TestFR_LAY_001_HealthValueCountsMaxHealthModifiers(t *testing.T) {
	// Covers: FR-LAY-001, FR-LAY-002
	cases := []struct {
		name string
		mod  int
		want int
	}{
		{"+2 Maximum Health: 9 - 3", 2, 6},
		{"-2 Maximum Health: 5 - 3", -2, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, cat, victim := healthScene(t, 20)
			cat.Damage = 3
			cat.Modifiers = append(cat.Modifiers, Modifier{Layer: 5, MaxHealth: c.mod})
			s.Do(Activate(cat, 0))
			wantHealthDamage(t, s, victim, cat.ID, c.want)
		})
	}
}

func TestFR_ZON_004_HealthValueIsReadWhenTheStepResolves(t *testing.T) {
	// Covers: SVY-R10, FR-ZON-004
	s, cat, victim := healthScene(t, 20)
	done := false
	s.AtPlace(nil, func() {
		done = true
		cat.Damage += 2
	})
	s.Do(Activate(cat, 0))
	if !done {
		t.Fatalf("setup: the ability was never placed on the stack")
	}
	if !s.Alive(cat) {
		t.Fatalf("setup: the structure should still be on the battlefield")
	}
	wantHealthDamage(t, s, victim, cat.ID, 5)
}

func TestFR_ZON_004_HealthValueUsesLastKnownCurrentHealth(t *testing.T) {
	// Covers: SVY-R10, FR-ZON-004
	cases := []struct {
		name string
		mods []Modifier
		want int
	}{
		{"as is: 7 - 2", nil, 5},
		{"+2 Maximum Health as it left: 9 - 2", []Modifier{{Layer: 5, MaxHealth: 2}}, 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// The ability destroys its own source, then reads its last-known Current Health.
			s, cat, victim := healthScene(t, 20,
				ability.Step{Op: ability.OpKill, Subject: ability.SubjectSelf}, healthDamageStep)
			cat.Damage = 2
			cat.Modifiers = append(cat.Modifiers, c.mods...)
			s.Do(Activate(cat, 0))
			if s.Alive(cat) {
				t.Errorf("the structure is not on the battlefield after resolution")
			}
			wantHealthDamage(t, s, victim, cat.ID, c.want)
		})
	}
}

func TestFR_ZON_004_HealthValueIsTheSourcesNotTheTargets(t *testing.T) {
	// Covers: SVY-R10
	s, cat, victim := healthScene(t, 9)
	cat.Damage = 1
	victim.Damage = 4
	s.Do(Activate(cat, 0))
	evs := EffectEvents(s.G, 0, EventDamage)
	if len(evs) != 1 || evs[0].Raw != 6 {
		t.Errorf("damage events %+v; want one of raw 6, the structure's Current Health, not the unit's 5 (SVY-R10)", evs)
	}
}

func TestFR_REP_004_DamageAmountBelowZeroCountsAsZero(t *testing.T) {
	// Covers: SVY-R66, FR-REP-004, FR-LAY-002, SVY-R10, FR-ZON-004
	// The first step leaves the structure on the battlefield (deaths wait for the
	// item's sweep) at Current Health -2 when the second step reads it.
	selfNine := ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 9}, Subject: ability.SubjectSelf}
	cases := []struct {
		name      string
		resistant int
		before    int
		want      int
		steps     []ability.Step
	}{
		{"Resistant -1 takes 1, not 0", -1, 0, 1, []ability.Step{selfNine, healthDamageStep}},
		{"no Resistant keeps its damage: damage never heals", 0, 2, 0, []ability.Step{selfNine, healthDamageStep}},
		{"Resistant -3 takes 3, not 1", -3, 0, 3, []ability.Step{selfNine, healthDamageStep}},
		{"last-known Health -2 after the structure is destroyed inline: Resistant -1 takes 1", -1, 0, 1,
			[]ability.Step{selfNine, {Op: ability.OpKill, Subject: ability.SubjectSelf}, healthDamageStep}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewScene(t)
			cc := Structure("Test Cathedral", 0, 7, ability.Keywords{})
			cc.Ability = &ability.Def{Activated: []ability.Activated{ActivatedAbility([]ability.Cost{ExhaustSelfCost}, c.steps...)}}
			cc.Ability.Activated[0].Effect.Targets = []ability.Target{{Filter: ability.Filter{Kinds: ability.KindUnit}}}
			cat := s.Put(0, ZoneMainTheater, cc)
			victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 20, ability.Keywords{Resistant: c.resistant}))
			victim.Damage = c.before
			from := len(s.G.Log)
			s.Do(Activate(cat, 0))
			if s.Alive(cat) {
				t.Errorf("the structure is not on the battlefield after resolution (9 damage on 7 Health)")
			}
			s.WantDamage(victim, c.before+c.want)
			found := false
			for _, e := range EffectEvents(s.G, from, EventDamage) {
				if e.Target == victim.ID {
					found = true
					if e.Raw != 0 {
						t.Errorf("damage event raw %d, want 0: an amount below 0 counts as 0 (SVY-R66)", e.Raw)
					}
				}
			}
			if !found {
				t.Errorf("no damage event names the victim")
			}
		})
	}
}

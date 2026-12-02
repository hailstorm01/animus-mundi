package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0355: Cathedral of Self (Concordia structure, R4 T0, 0/7, Main
// Theater only): "T1, exhaust: Deal damage equal to this structure's current
// Health to chosen unit." Also directive #200 (1), SVY-R66: a damage amount
// below 0 counts as 0. The real card is loaded from data/cards. Player 0
// controls the Cathedral in the Main Theater and is the active player, with pool
// R0 T1 unless a test says otherwise.

const cathName = "Cathedral of Self"

// cathScene is a scene with a Readied Cathedral in player 0's Main Theater, pool R0 T1.
func cathScene(t *testing.T) (*scene, *Asset) {
	t.Helper()
	s := newScene(t)
	c := s.put(0, ZoneMainTheater, s.card(cathName))
	s.setPool(0, 0, 1)
	return s, c
}

// cathOnPlace runs f once, at the first place event (the ability going on the stack).
func cathOnPlace(s *scene, f func()) *bool {
	done := false
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" && !done {
			done = true
			f()
		}
	}
	s.g.obs = r
	return &done
}

// cathOneDamage returns the only damage event from index from, failing otherwise.
func cathOneDamage(t *testing.T, s *scene, from int) Event {
	t.Helper()
	evs := effectEvents(s.g, from, EventDamage)
	if len(evs) != 1 {
		t.Fatalf("%d damage events, want 1: %+v", len(evs), evs)
	}
	return evs[0]
}

func TestCard_CathedralOfSelf_DeploysToTheMainTheaterAsZeroSeven(t *testing.T) {
	// Covers: FR-TRN-003
	s := newScene(t)
	c := s.card(cathName)
	s.deployPaid(0, c, ZoneMainTheater, 4, 0)
	a := assetOf(s.g, c)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the Cathedral is on the battlefield in the Main Theater after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 0 || p.Health != 7 || p.Type != TypeStructure {
		t.Errorf("the Cathedral is a 0/7 structure: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed structure enters Readied (FR-SET-004)")
	}
	if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Cathedral costs R4 T0: pool R%d T%d left, want R0 T0", p.Req, p.Tac)
	}

	s2 := newScene(t)
	c2 := s2.card(cathName)
	inst2 := s2.give(0, c2)
	s2.setPool(0, 4, 0)
	s2.reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneReserves})
	if !inHand(s2.g.Players[0], inst2) || assetOf(s2.g, c2) != nil {
		t.Errorf("deploying the Cathedral to Reserves is rejected and the card stays in hand (FR-TRN-003)")
	}
}

func TestCard_CathedralOfSelf_DealsItsCurrentHealthToAChosenUnit(t *testing.T) {
	// Covers: FR-ACT-001, FR-TGT-001, FR-LAY-002, SVY-R10
	for i, name := range []string{"opposing Main Theater unit", "opposing Reserves unit", "allied Main Theater unit"} {
		t.Run(name, func(t *testing.T) {
			s, cat := cathScene(t)
			cat.Damage = 3
			units := []*Asset{
				s.put(1, ZoneMainTheater, unit("FoeMain", 1, 20, ability.Keywords{})),
				s.put(1, ZoneReserves, unit("FoeRes", 1, 20, ability.Keywords{})),
				s.put(0, ZoneMainTheater, unit("AllyMain", 1, 20, ability.Keywords{})),
			}
			s.put(1, ZoneMainTheater, structure("FoeWall", 0, 20, ability.Keywords{}))
			chosen := units[i]
			s.g.choosers[0] = func(_ *Game, d Decision) Answer {
				s.asks[0] = append(s.asks[0], d)
				for j, o := range d.Options {
					if o.Ref == chosen.ID {
						return Answer{Picks: []int{j}}
					}
				}
				t.Errorf("the chosen unit is not among the options %v (FR-TGT-001)", refs(d))
				return Answer{Timeout: true}
			}
			from := len(s.g.Log)
			s.do(activate(cat, 0))
			asked := s.asked(0)
			if len(asked) != 1 {
				t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
			}
			wantOptions(t, asked[0], "exactly the three units, either player's and either zone (FR-TGT-001)", units...)
			for _, u := range units {
				want := 0
				if u == chosen {
					want = 4
				}
				s.wantDamage(u, want)
			}
			ev := cathOneDamage(t, s, from)
			if ev.Source != cat.ID || ev.Target != chosen.ID || ev.Raw != 4 {
				t.Errorf("damage event from %d to %d raw %d; want from the Cathedral (%d) to the unit (%d), raw 4: its Current Health 7 - 3, not the printed 7 (SVY-R10)",
					ev.Source, ev.Target, ev.Raw, cat.ID, chosen.ID)
			}
			if p := s.g.Players[0]; p.Req != 0 || p.Tac != 0 {
				t.Errorf("the 1 Tactics is spent: pool R%d T%d, want R0 T0 (FR-ACT-001)", p.Req, p.Tac)
			}
			if !s.alive(cat) || cat.Zone != ZoneMainTheater || !cat.Exhausted || cat.Damage != 3 {
				t.Errorf("the Cathedral stays on the battlefield, Exhausted, with its 3 damage: alive %v exhausted %v damage %d",
					s.alive(cat), cat.Exhausted, cat.Damage)
			}
		})
	}
}

func TestCard_CathedralOfSelf_CostsOneTacticsAndExhausts(t *testing.T) {
	// Covers: FR-ACT-001, FR-ACT-002
	t.Run("without Tactics", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 20, ability.Keywords{}))
		s.setPool(0, 5, 0)
		if offersActivate(s.g, cat, 0) {
			t.Errorf("with R5 T0 the T1 cost cannot be paid, so Activate is not offered (FR-ACT-001)")
		}
		s.reject(activate(cat, 0))
		s.wantDamage(foe, 0)
		if cat.Exhausted {
			t.Errorf("a rejected Activate exhausts nothing (FR-ACT-001)")
		}
	})
	t.Run("exhausted", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 20, ability.Keywords{}))
		cat.Exhausted = true
		if offersActivate(s.g, cat, 0) {
			t.Errorf("an Exhausted Cathedral cannot pay its exhaust cost, so Activate is not offered (FR-ACT-002)")
		}
		s.reject(activate(cat, 0))
		s.wantDamage(foe, 0)
		if p := s.g.Players[0]; p.Tac != 1 {
			t.Errorf("a rejected Activate spends nothing: Tactics %d, want 1 (FR-ACT-001)", p.Tac)
		}
	})
	t.Run("once per turn", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 20, ability.Keywords{}))
		s.setPool(0, 0, 2)
		if !offersActivate(s.g, cat, 0) {
			t.Fatalf("with T2 and a Readied Cathedral Activate is offered (FR-ACT-001)")
		}
		s.do(activate(cat, 0))
		s.wantDamage(foe, 7)
		if offersActivate(s.g, cat, 0) {
			t.Errorf("after activating it is Exhausted, so Activate is not offered again this turn (FR-ACT-002)")
		}
		if p := s.g.Players[0]; p.Tac != 1 {
			t.Errorf("the ability costs 1 Tactics: %d left of 2, want 1 (FR-ACT-001)", p.Tac)
		}
	})
}

func TestCard_CathedralOfSelf_ReadsItsHealthAsTheAbilityResolves(t *testing.T) {
	// Covers: SVY-R10, FR-ZON-004
	s, cat := cathScene(t)
	foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 20, ability.Keywords{}))
	done := cathOnPlace(s, func() { cat.Damage += 2 })
	from := len(s.g.Log)
	s.do(activate(cat, 0))
	if !*done {
		t.Fatalf("setup: the ability was never placed on the stack")
	}
	if !s.alive(cat) {
		t.Fatalf("setup: the Cathedral should still be on the battlefield")
	}
	s.wantDamage(foe, 5)
	if ev := cathOneDamage(t, s, from); ev.Raw != 5 || ev.Source != cat.ID {
		t.Errorf("damage raw %d from %d; want raw 5 (7 - 2, read as the step resolves) from the Cathedral (%d) (SVY-R10)", ev.Raw, ev.Source, cat.ID)
	}
}

// cathDamagedAtPlace runs the ability with the Cathedral's Damage set to dmg at
// the place event. It is still on the battlefield when the step reads its
// Current Health (no sweep runs between placing and resolving), and is destroyed
// by the sweep after. It checks the victim's damage, the damage event (Raw 0,
// Amount wantAmount, source the Cathedral), the damage-before-destroy order and
// the Cathedral in player 0's discard pile.
func cathDamagedAtPlace(t *testing.T, dmg, resistant, preDamage, wantAmount int) {
	t.Helper()
	s, cat := cathScene(t)
	foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 20, ability.Keywords{Resistant: resistant}))
	foe.Damage = preDamage
	done := cathOnPlace(s, func() { cat.Damage = dmg })
	from := len(s.g.Log)
	s.do(activate(cat, 0))
	if !*done {
		t.Fatalf("setup: the ability was never placed on the stack")
	}
	if s.alive(cat) || !inDiscard(s.g.Players[0], cat.Inst) {
		t.Errorf("the Cathedral is destroyed by the sweep after resolution and is in player 0's discard pile (alive %v) (FR-LAY-002)", s.alive(cat))
	}
	s.wantDamage(foe, preDamage+wantAmount)
	ev := cathOneDamage(t, s, from)
	if ev.Raw != 0 || ev.Amount != wantAmount || ev.Source != cat.ID || ev.Target != foe.ID {
		t.Errorf("damage event raw %d amount %d from %d to %d; want raw 0, amount %d, from the Cathedral (%d) to the unit (%d) (FR-REP-004, SVY-R66)",
			ev.Raw, ev.Amount, ev.Source, ev.Target, wantAmount, cat.ID, foe.ID)
	}
	destroyAt, damageAt := -1, -1
	for i, e := range s.g.Log[from:] {
		if destroyAt < 0 && e.Kind == EventDestroy && (e.Source == cat.ID || e.Target == cat.ID || e.Card == cat.Inst.Card.Name) {
			destroyAt = i
		}
		if damageAt < 0 && e.Kind == EventDamage {
			damageAt = i
		}
	}
	if destroyAt < 0 || damageAt < 0 || damageAt > destroyAt {
		t.Errorf("the damage event (at %d) comes before the Cathedral's destroy event (at %d): it reads its Current Health on the battlefield (FR-LAY-002)", damageAt, destroyAt)
	}
}

func TestCard_CathedralOfSelf_AtZeroHealthDealsZero(t *testing.T) {
	// Covers: FR-LAY-002, FR-REP-004
	t.Run("no Resistant: 0 damage", func(t *testing.T) {
		cathDamagedAtPlace(t, 7, 0, 2, 0)
	})
	t.Run("Resistant -1: negative Resistant amplifies 0 to 1", func(t *testing.T) {
		cathDamagedAtPlace(t, 7, -1, 0, 1)
	})
}

func TestCard_CathedralOfSelf_HealthBelowZeroCountsAsZero(t *testing.T) {
	// Covers: SVY-R66, FR-REP-004, FR-LAY-002
	t.Run("Resistant -1 takes 1, not 0", func(t *testing.T) {
		cathDamagedAtPlace(t, 9, -1, 0, 1)
	})
	t.Run("no Resistant keeps its 2 damage: damage never heals", func(t *testing.T) {
		cathDamagedAtPlace(t, 9, 0, 2, 0)
	})
	t.Run("Resistant -3 takes 3, not 1", func(t *testing.T) {
		cathDamagedAtPlace(t, 9, -3, 0, 3)
	})
}

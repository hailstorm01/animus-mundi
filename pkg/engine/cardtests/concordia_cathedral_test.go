package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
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
func cathScene(t *testing.T) (*Scene, *Asset) {
	t.Helper()
	s := NewScene(t)
	c := s.Put(0, ZoneMainTheater, s.Card(cathName))
	s.SetPool(0, 0, 1)
	return s, c
}

// cathOneDamage returns the only damage event from index from, failing otherwise.
func cathOneDamage(t *testing.T, s *Scene, from int) Event {
	t.Helper()
	evs := EffectEvents(s.G, from, EventDamage)
	if len(evs) != 1 {
		t.Fatalf("%d damage events, want 1: %+v", len(evs), evs)
	}
	return evs[0]
}

func TestCard_CathedralOfSelf_DeploysToTheMainTheaterAsZeroSeven(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	c := s.Card(cathName)
	DeployPaid(s, 0, c, ZoneMainTheater, 4, 0)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the Cathedral is on the battlefield in the Main Theater after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 0 || p.Health != 7 || p.Type != TypeStructure {
		t.Errorf("the Cathedral is a 0/7 structure: got %d/%d type %v", p.Power, p.Health, p.Type)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed structure enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Cathedral costs R4 T0: pool R%d T%d left, want R0 T0", p.Req, p.Tac)
	}

	s2 := NewScene(t)
	c2 := s2.Card(cathName)
	inst2 := s2.Give(0, c2)
	s2.SetPool(0, 4, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst2.ID, Zone: ZoneReserves})
	if !InHand(s2.G.Players[0], inst2) || AssetOf(s2.G, c2) != nil {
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
				s.Put(1, ZoneMainTheater, Unit("FoeMain", 1, 20, ability.Keywords{})),
				s.Put(1, ZoneReserves, Unit("FoeRes", 1, 20, ability.Keywords{})),
				s.Put(0, ZoneMainTheater, Unit("AllyMain", 1, 20, ability.Keywords{})),
			}
			s.Put(1, ZoneMainTheater, Structure("FoeWall", 0, 20, ability.Keywords{}))
			chosen := units[i]
			ChooseAsset(s, chosen)
			from := len(s.G.Log)
			s.Do(Activate(cat, 0))
			asked := s.Asked(0)
			if len(asked) != 1 {
				t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
			}
			WantOptions(t, asked[0], "exactly the three units, either player's and either zone (FR-TGT-001)", units...)
			for _, u := range units {
				want := 0
				if u == chosen {
					want = 4
				}
				s.WantDamage(u, want)
			}
			ev := cathOneDamage(t, s, from)
			if ev.Source != cat.ID || ev.Target != chosen.ID || ev.Raw != 4 {
				t.Errorf("damage event from %d to %d raw %d; want from the Cathedral (%d) to the unit (%d), raw 4: its Current Health 7 - 3, not the printed 7 (SVY-R10)",
					ev.Source, ev.Target, ev.Raw, cat.ID, chosen.ID)
			}
			if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
				t.Errorf("the 1 Tactics is spent: pool R%d T%d, want R0 T0 (FR-ACT-001)", p.Req, p.Tac)
			}
			if !s.Alive(cat) || cat.Zone != ZoneMainTheater || !cat.Exhausted || cat.Damage != 3 {
				t.Errorf("the Cathedral stays on the battlefield, Exhausted, with its 3 damage: alive %v exhausted %v damage %d",
					s.Alive(cat), cat.Exhausted, cat.Damage)
			}
		})
	}
}

func TestCard_CathedralOfSelf_CostsOneTacticsAndExhausts(t *testing.T) {
	// Covers: FR-ACT-001, FR-ACT-002
	t.Run("without Tactics", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 20, ability.Keywords{}))
		s.SetPool(0, 5, 0)
		if OffersActivate(s.G, cat, 0) {
			t.Errorf("with R5 T0 the T1 cost cannot be paid, so Activate is not offered (FR-ACT-001)")
		}
		s.Reject(Activate(cat, 0))
		s.WantDamage(foe, 0)
		if cat.Exhausted {
			t.Errorf("a rejected Activate exhausts nothing (FR-ACT-001)")
		}
	})
	t.Run("exhausted", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 20, ability.Keywords{}))
		cat.Exhausted = true
		if OffersActivate(s.G, cat, 0) {
			t.Errorf("an Exhausted Cathedral cannot pay its exhaust cost, so Activate is not offered (FR-ACT-002)")
		}
		s.Reject(Activate(cat, 0))
		s.WantDamage(foe, 0)
		if p := s.G.Players[0]; p.Tac != 1 {
			t.Errorf("a rejected Activate spends nothing: Tactics %d, want 1 (FR-ACT-001)", p.Tac)
		}
	})
	t.Run("once per turn", func(t *testing.T) {
		s, cat := cathScene(t)
		foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 20, ability.Keywords{}))
		s.SetPool(0, 0, 2)
		if !OffersActivate(s.G, cat, 0) {
			t.Fatalf("with T2 and a Readied Cathedral Activate is offered (FR-ACT-001)")
		}
		s.Do(Activate(cat, 0))
		s.WantDamage(foe, 7)
		if OffersActivate(s.G, cat, 0) {
			t.Errorf("after activating it is Exhausted, so Activate is not offered again this turn (FR-ACT-002)")
		}
		if p := s.G.Players[0]; p.Tac != 1 {
			t.Errorf("the ability costs 1 Tactics: %d left of 2, want 1 (FR-ACT-001)", p.Tac)
		}
	})
}

func TestCard_CathedralOfSelf_ReadsItsHealthAsTheAbilityResolves(t *testing.T) {
	// Covers: SVY-R10, FR-ZON-004
	s, cat := cathScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 20, ability.Keywords{}))
	placed := false
	s.AtPlace(nil, func() { placed = true; cat.Damage += 2 })
	from := len(s.G.Log)
	s.Do(Activate(cat, 0))
	if !placed {
		t.Fatalf("setup: the ability was never placed on the stack")
	}
	if !s.Alive(cat) {
		t.Fatalf("setup: the Cathedral should still be on the battlefield")
	}
	s.WantDamage(foe, 5)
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
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 20, ability.Keywords{Resistant: resistant}))
	foe.Damage = preDamage
	placed := false
	s.AtPlace(nil, func() { placed = true; cat.Damage = dmg })
	from := len(s.G.Log)
	s.Do(Activate(cat, 0))
	if !placed {
		t.Fatalf("setup: the ability was never placed on the stack")
	}
	if s.Alive(cat) || !InDiscardPile(s.G.Players[0], cat.Inst) {
		t.Errorf("the Cathedral is destroyed by the sweep after resolution and is in player 0's discard pile (alive %v) (FR-LAY-002)", s.Alive(cat))
	}
	s.WantDamage(foe, preDamage+wantAmount)
	ev := cathOneDamage(t, s, from)
	if ev.Raw != 0 || ev.Amount != wantAmount || ev.Source != cat.ID || ev.Target != foe.ID {
		t.Errorf("damage event raw %d amount %d from %d to %d; want raw 0, amount %d, from the Cathedral (%d) to the unit (%d) (FR-REP-004, SVY-R66)",
			ev.Raw, ev.Amount, ev.Source, ev.Target, wantAmount, cat.ID, foe.ID)
	}
	destroyAt, damageAt := -1, -1
	for i, e := range s.G.Log[from:] {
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

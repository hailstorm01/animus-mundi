package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for Allshan, Chainbreaker Revenant (T-0070), written from the CSV
// rules text in data/cards/units-and-structures-path.csv: Unit, 5 Requisition,
// Reserves, 5/6, "Unbowed: This unit gains 2 armor." and "Cornered: Whenever
// this unit attacks, it gets +3 power until end of turn."
// Rules: FR-KWD-002a (Unbowed), FR-KWD-002k (Armor), FR-KWD-002e (Cornered),
// FR-LAY-003 (gate checked when the event happens), SVY-R13.

// Control: a 5/6 that enters Reserves for 5 Requisition and does nothing on deploy.
func TestCard_AllshanChainbreakerRevenant_EntersReservesAsFiveSixForFiveRequisitionAndDoesNothing(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.Script(1)
	c := DeployPath(s, "Allshan, Chainbreaker Revenant", 5)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Allshan is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 5 || p.Health != 6 {
		t.Errorf("Allshan is a 5/6: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Allshan costs 5 Requisition: %d left", s.G.Players[0].Req)
	}
	if a.Armor != 0 || a.TempPower() != 0 {
		t.Errorf("Unbowed and Cornered are not deploy triggers: Armor %d, TempPower %d", a.Armor, a.TempPower())
	}
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("nothing is asked on deploy: asked %d times", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing happens on deploy: total damage %d", got)
	}
}

// Covers: FR-KWD-002a
func TestCard_AllshanChainbreakerRevenant_UnbowedGainsTwoArmorWhenItSurvivesDamage(t *testing.T) {
	s := NewScene(t)
	al := s.Put(1, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(hitter, al))
	s.WantDamage(al, 2)
	if al.Armor != 2 {
		t.Errorf("Unbowed: Allshan gains 2 Armor after taking damage and surviving: got %d", al.Armor)
	}
}

// Covers: FR-KWD-002k, FR-REP-004
func TestCard_AllshanChainbreakerRevenant_UnbowedArmorAbsorbsLaterDamage(t *testing.T) {
	s := NewScene(t)
	al := s.Put(1, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	h1 := s.Put(0, ZoneMainTheater, Unit("First Hitter", 2, 9, ability.Keywords{}))
	h2 := s.Put(0, ZoneMainTheater, Unit("Second Hitter", 3, 9, ability.Keywords{}))
	s.Do(s.Attack(h1, al))
	s.Do(s.Attack(h2, al))
	// 3 damage: 2 absorbed by the Armor from the first hit, 1 marked on Health;
	// the second hit also triggers Unbowed for another 2 Armor.
	s.WantDamage(al, 3)
	if al.Armor != 2 {
		t.Errorf("the second hit consumes 2 Armor and Unbowed grants 2 more: Armor %d, want 2", al.Armor)
	}
}

// Covers: FR-KWD-002a
func TestCard_AllshanChainbreakerRevenant_UnbowedDoesNotFireWhenNoDamageIsDealt(t *testing.T) {
	s := NewScene(t)
	al := s.Put(1, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	hitter := s.Put(0, ZoneMainTheater, Unit("Harmless", 0, 9, ability.Keywords{}))
	s.Do(s.Attack(hitter, al))
	if al.Armor != 0 {
		t.Errorf("Unbowed needs at least 1 damage taken: Armor %d, want 0", al.Armor)
	}
}

// Covers: FR-KWD-002e, FR-LAY-003, FR-LAY-001
func TestCard_AllshanChainbreakerRevenant_CorneredAttackDealsEightAndPowerResetsAtEndOfTurn(t *testing.T) {
	s := NewScene(t)
	al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Second Wall", 0, 20, ability.Keywords{}))
	s.Do(s.Attack(al, def))
	s.WantDamage(def, 8)
	if al.TempPower() != 3 {
		t.Errorf("Cornered: +3 power until end of turn: TempPower %d, want 3", al.TempPower())
	}
	s.EndTurn()
	if al.TempPower() != 0 {
		t.Errorf("the +3 power expires at end of turn: TempPower %d, want 0", al.TempPower())
	}
	if p := al.Printed(); p.Power != 5 {
		t.Errorf("Allshan is a 5 power unit again: %d", p.Power)
	}
}

// Covers: FR-KWD-002e
func TestCard_AllshanChainbreakerRevenant_NotCorneredAttackGainsNothing(t *testing.T) {
	s := NewScene(t)
	al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
	s.Do(s.Attack(al, def))
	s.WantDamage(def, 5)
	if al.TempPower() != 0 {
		t.Errorf("Cornered needs the opponent to control strictly more Main Theater assets: TempPower %d, want 0", al.TempPower())
	}
}

// T-0075 (directive #60 part 2): the second line reads "Cornered: Aggressive 3."; the attack
// places the keyword trigger as a StackAbility item marked Aggressive, only while Cornered.
// Covers: FR-KWD-002e, FR-KWD-002f
func TestCard_Allshan_CorneredAggressiveIsTheKeywordTrigger(t *testing.T) {
	t.Run("cornered", func(t *testing.T) {
		s := NewScene(t)
		al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
		def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
		s.Put(1, ZoneMainTheater, Unit("Second Wall", 0, 20, ability.Keywords{}))
		items := RecordPlaced(s)
		s.Do(s.Attack(al, def))
		if n := AggressiveItems(*items); n != 1 {
			t.Fatalf("Cornered: Aggressive 3 places one Aggressive StackAbility item on attack: got %d in %+v", n, *items)
		}
		for _, it := range *items {
			if it.FromKeyword == ability.KeywordTriggerAggressive && it.Source != al.ID {
				t.Errorf("the Aggressive item's source is Allshan: %+v", it)
			}
		}
		if al.TempPower() != 3 {
			t.Errorf("Aggressive 3 gives +3 power until end of turn: TempPower %d, want 3", al.TempPower())
		}
	})
	t.Run("not cornered", func(t *testing.T) {
		s := NewScene(t)
		al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
		def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
		items := RecordPlaced(s)
		s.Do(s.Attack(al, def))
		if n := AggressiveItems(*items); n != 0 {
			t.Errorf("not Cornered, no Aggressive item is placed: got %d in %+v", n, *items)
		}
	})
}

// snapKeywords returns the Snapshot's Keywords for the asset.
func snapKeywords(t *testing.T, s *Scene, a *Asset) ability.Keywords {
	t.Helper()
	for _, as := range s.G.Snapshot().Theater {
		if as.ID == a.ID {
			return as.Keywords
		}
	}
	t.Fatalf("asset %d is not in the Snapshot's Theater", a.ID)
	return ability.Keywords{}
}

func TestCard_Allshan_HasAggressiveOnlyWhileCornered(t *testing.T) {
	// Covers: FR-KWD-002e, FR-LAY-001
	s := NewScene(t)
	al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
	s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 5, ability.Keywords{}))
	if got := s.G.Keywords(al).Aggressive; got != 0 {
		t.Errorf("1 against 1 is not Cornered, so Allshan has no Aggressive: got %d (SVY-R18)", got)
	}
	if got := snapKeywords(t, s, al).Aggressive; got != 0 {
		t.Errorf("Snapshot keywords agree: not Cornered, Aggressive 0, got %d", got)
	}
	extra := s.Put(1, ZoneMainTheater, Unit("Second Enemy", 0, 5, ability.Keywords{}))
	if got := s.G.Keywords(al).Aggressive; got != 3 {
		t.Errorf("Cornered (1 against 2): Allshan has Aggressive 3, got %d (SVY-R18)", got)
	}
	if got := snapKeywords(t, s, al).Aggressive; got != 3 {
		t.Errorf("Snapshot keywords agree: Cornered, Aggressive 3, got %d", got)
	}
	s.MoveTo(extra, ZoneReserves)
	if got := s.G.Keywords(al).Aggressive; got != 0 {
		t.Errorf("no longer Cornered once the extra enemy leaves the Main Theater: Aggressive 0, got %d (SVY-R18)", got)
	}
}

func TestCard_Allshan_InReservesHasAggressiveWhileItsControllerIsCornered(t *testing.T) {
	// Covers: FR-KWD-002e
	s := NewScene(t)
	al := s.Put(0, ZoneReserves, s.Card("Allshan, Chainbreaker Revenant"))
	s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 5, ability.Keywords{}))
	if got := s.G.Keywords(al).Aggressive; got != 3 {
		t.Errorf("Cornered belongs to the controller and counts the Main Theater only (0 against 1): Aggressive 3 in Reserves, got %d", got)
	}
	s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	if got := s.G.Keywords(al).Aggressive; got != 0 {
		t.Errorf("1 against 1 is not Cornered: Aggressive 0, got %d", got)
	}
}

func TestCard_Allshan_AggressiveComesFromTheKeyword(t *testing.T) {
	// Covers: FR-KWD-002e, SVY-R18
	t.Run("cornered", func(t *testing.T) {
		s := NewScene(t)
		al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
		def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
		s.Put(1, ZoneMainTheater, Unit("Second Wall", 0, 20, ability.Keywords{}))
		items := RecordPlaced(s)
		s.Do(s.Attack(al, def))
		if n := AggressiveItems(*items); n != 1 {
			t.Fatalf("Cornered attack places one Aggressive keyword item: got %d in %+v (FR-KWD-002f)", n, *items)
		}
		for _, it := range *items {
			if it.FromKeyword == ability.KeywordTriggerAggressive && it.Source != al.ID {
				t.Errorf("the Aggressive item's source is Allshan: %+v", it)
			}
		}
		s.WantDamage(def, 8)
	})
	t.Run("not cornered", func(t *testing.T) {
		s := NewScene(t)
		al := s.Put(0, ZoneMainTheater, s.Card("Allshan, Chainbreaker Revenant"))
		def := s.Put(1, ZoneMainTheater, Unit("Wall", 0, 20, ability.Keywords{}))
		items := RecordPlaced(s)
		s.Do(s.Attack(al, def))
		if n := AggressiveItems(*items); n != 0 {
			t.Errorf("not Cornered, no Aggressive item: got %d in %+v", n, *items)
		}
		s.WantDamage(def, 5)
	})
}

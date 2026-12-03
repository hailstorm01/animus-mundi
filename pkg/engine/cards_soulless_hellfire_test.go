package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0318 (Hellfire Armorers): "Ward" / "Allied units in the same zone have Aggressive 1."
// Player 0 controls the Armorers and is the active player. Every defender has power 0 and enough health to survive.

func hfAggressiveItems(items []StackItem) int {
	n := 0
	for _, it := range items {
		if it.FromKeyword == ability.KeywordTriggerAggressive {
			n++
		}
	}
	return n
}

func hfFoe(s *Scene) *Asset {
	return s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 20, ability.Keywords{}))
}

func TestCard_HellfireArmorers_AlliedUnitsInItsZone(t *testing.T) {
	// Covers: FR-LAY-001, FR-TGT-001 (SVY-R44), FR-KWD-002m
	s := NewScene(t)
	arm := s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 2, 5, ability.Keywords{}))
	scratch := s.PutScratch(0)
	s.MoveTo(scratch, ZoneMainTheater)
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 1, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Reserve Ally", 2, 5, ability.Keywords{}))
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 2, 5, ability.Keywords{}))
	s.WantPower(arm, 3, "the grant is a keyword, not power")
	s.WantPower(u, 2, "the grant is a keyword, not power")
	s.WantPower(scratch, 1, "the grant is a keyword, not power")
	for _, c := range []struct {
		a    *Asset
		want int
		why  string
	}{
		{arm, 1, "allied units includes the Armorers itself"},
		{u, 1, "an allied unit in the Armorers' zone has Aggressive 1"},
		{scratch, 1, "a face-down Scratch Company is a unit"},
		{st, 0, "an allied structure is not a unit"},
		{res, 0, "an allied unit in Reserves is not in the Armorers' zone"},
		{foe, 0, "an opposing unit is not allied"},
	} {
		if got := s.G.Keywords(c.a).Aggressive; got != c.want {
			t.Errorf("%s Aggressive = %d, want %d (%s)", c.a, got, c.want, c.why)
		}
	}
}

func TestCard_HellfireArmorers_HasWard(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	allyArm := s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	foeArm := s.Put(1, ZoneMainTheater, s.Card("Hellfire Armorers"))
	if !s.G.Keywords(allyArm).Ward {
		t.Errorf("Hellfire Armorers has Ward (FR-KWD-002h)")
	}
	StormChoose(s, func() *Asset { return allyArm })
	rifles := s.DeployPaid(0, s.Card("Conscript Rifles"), ZoneReserves, 2, 0)
	d := CrOneQuestion(t, s)
	WantOptions(t, d, "player 0's own Warded Armorers is offered, the opposing one is not (FR-KWD-002h)", allyArm, AssetOf(s.G, rifles.Card))
	s.WantDamage(foeArm, 0)
}

func TestCard_HellfireArmorers_AlliedAttackerGetsOneMorePower(t *testing.T) {
	// Covers: FR-KWD-002f, FR-CBT-002, FR-LAY-003
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 9, ability.Keywords{}))
	def := hfFoe(s)
	items := RecordPlaced(s)
	s.Do(s.Attack(att, def))
	if n := hfAggressiveItems(*items); n != 1 {
		t.Errorf("one Aggressive item is placed for the granted Aggressive 1: %d (FR-KWD-002f)", n)
	}
	s.WantDamage(def, 3)
	s.WantPower(att, 3, "the Aggressive bonus lasts until end of turn")
	s.EndTurn()
	s.WantPower(att, 2, "the bonus expires at end of turn (FR-LAY-003)")
}

func TestCard_HellfireArmorers_ItselfAttacksWithOneMore(t *testing.T) {
	// Covers: FR-KWD-002f
	s := NewScene(t)
	arm := s.Put(0, ZoneReserves, s.Card("Hellfire Armorers"))
	s.MoveTo(arm, ZoneMainTheater)
	def := hfFoe(s)
	s.Do(s.Attack(arm, def))
	s.WantDamage(def, 4)
}

func TestCard_HellfireArmorers_AddsToPrintedAggressive(t *testing.T) {
	// Covers: FR-KWD-002f, FR-LAY-001
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	att := s.Put(0, ZoneMainTheater, Unit("Raider", 1, 9, ability.Keywords{Aggressive: 2}))
	def := hfFoe(s)
	if got := s.G.Keywords(att).Aggressive; got != 3 {
		t.Errorf("printed Aggressive 2 plus the granted 1 is Aggressive 3: got %d (FR-LAY-001)", got)
	}
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 4)
}

func TestCard_HellfireArmorers_TwoArmorersAddUp(t *testing.T) {
	// Covers: FR-LAY-001, FR-KWD-002f
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 9, ability.Keywords{}))
	def := hfFoe(s)
	s.Script(0, Answer{Timeout: true})
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 4)
}

func TestCard_HellfireArmorers_FollowsItsZone(t *testing.T) {
	// Covers: FR-TGT-001 (SVY-R44)
	s := NewScene(t)
	arm := s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	main := s.Put(0, ZoneMainTheater, Unit("Main", 2, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Res", 2, 5, ability.Keywords{}))
	s.MoveTo(arm, ZoneReserves)
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 2, 5, ability.Keywords{}))
	for _, c := range []struct {
		a    *Asset
		want int
		why  string
	}{
		{res, 1, "the Armorers is now in player 0's Reserves"},
		{main, 0, "the Armorers left the Main Theater"},
		{arm, 1, "the Armorers still includes itself"},
		{foeRes, 0, "player 1's Reserves are not player 0's Reserves"},
	} {
		if got := s.G.Keywords(c.a).Aggressive; got != c.want {
			t.Errorf("%s Aggressive = %d, want %d (%s)", c.a, got, c.want, c.why)
		}
	}
}

func TestCard_HellfireArmorers_GoneBeforeTheAttackGrantsNothing(t *testing.T) {
	// Covers: FR-ZON-004, FR-KWD-002f
	s := NewScene(t)
	arm := s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 9, ability.Keywords{}))
	def := hfFoe(s)
	StormKill(s, arm)
	if got := s.G.Keywords(att).Aggressive; got != 0 {
		t.Errorf("an Armorers that left the battlefield grants nothing: Aggressive %d (FR-ZON-004)", got)
	}
	items := RecordPlaced(s)
	s.Do(s.Attack(att, def))
	if n := hfAggressiveItems(*items); n != 0 {
		t.Errorf("no Aggressive item is placed: %d (FR-KWD-002f)", n)
	}
	s.WantDamage(def, 2)
}

func TestCard_HellfireArmorers_BonusOutlastsTheAura(t *testing.T) {
	// Covers: FR-KWD-002f, FR-LAY-001 (One-Shot Modifier Snapshot Locking)
	s := NewScene(t)
	arm := s.Put(0, ZoneMainTheater, s.Card("Hellfire Armorers"))
	att := s.Put(0, ZoneMainTheater, Unit("Attacker", 2, 9, ability.Keywords{}))
	def := hfFoe(s)
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 3)
	StormKill(s, arm)
	s.WantPower(att, 3, "the resolved Aggressive bonus is locked in until end of turn")
	s.EndTurn()
	s.WantPower(att, 2, "the bonus expires at end of turn")
}

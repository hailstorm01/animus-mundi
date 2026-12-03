package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// Card tests for Broken Horn Armorer (T-0207), written from the CSV rules text
// in data/cards/units-and-structures-path.csv: Path Unit, Devilhorn,
// Specialist, R2 T0, deploys to Reserves, 2/2, "Whenever this unit moves to a
// new zone, chosen asset in that zone gains 1 armor."
// Rules: FR-ZON-002 and SVY-R1 (what counts as moving: a deploy does not),
// SVY-R45 and FR-TGT-001 ("that zone" is the move's destination; no "other"
// and no allegiance), FR-ZON-001 (Reserves are each player's own), FR-TGT-003
// (a target is checked on placement and before resolving), FR-ZON-004 (the
// source leaving does not change the locked zone), FR-TRG-004, FR-LAY-002.
// The helpers TzScript, TzWantOffered, TzWantArmor (that_zone_test.go) and
// PhalanxChooser (cards_path_phalanx_test.go) are reused.

// Covers: FR-ZON-002, SVY-R45, FR-TGT-001, FR-LAY-002
func TestCard_BrokenHornArmorer_MarchToMainTheaterArmorsChosenAsset(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
	r := s.Put(0, ZoneReserves, Unit("R", 2, 4, ability.Keywords{}))
	x := s.Put(1, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
	TzScript(s, x.ID)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	if got := s.G.Asset(a.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the March moves the Armorer to the Main Theater, got %v", got)
	}
	TzWantOffered(t, s, DecideTarget, "the move's destination is the Main Theater, so the legal targets are its assets (the Armorer and X) and not Reserves unit R (SVY-R45, FR-TGT-001)", a, x)
	TzWantArmor(t, x, 1, "the chosen asset gains 1 armor (FR-LAY-002)")
	TzWantArmor(t, a, 0, "the Armorer was not chosen")
	TzWantArmor(t, r, 0, "R was not chosen and is not in that zone")
	s.WantSettled("an Armorer March to the Main Theater")
}

// Covers: SVY-R45, FR-ZON-001
func TestCard_BrokenHornArmorer_MarchToReservesOffersOwnReserves(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, s.Card("Broken Horn Armorer"))
	r := s.Put(0, ZoneReserves, Unit("R", 2, 4, ability.Keywords{}))
	e := s.Put(1, ZoneReserves, Unit("E", 2, 4, ability.Keywords{}))
	x := s.Put(1, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
	TzScript(s, a.ID)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	if got := s.G.Asset(a.ID); got == nil || got.Zone != ZoneReserves {
		t.Fatalf("precondition: the March moves the Armorer to Reserves, got %v", got)
	}
	TzWantOffered(t, s, DecideTarget, "a move to Reserves locks its controller's own Reserves: the Armorer and R are offered, not E nor X (SVY-R45, FR-ZON-001)", a, r)
	TzWantArmor(t, a, 1, "the text has no \"other\", so the Armorer may choose itself (SVY-R45)")
	TzWantArmor(t, r, 0, "R was not chosen")
	TzWantArmor(t, e, 0, "E is in the other player's Reserves")
	TzWantArmor(t, x, 0, "X is in the Main Theater")
	s.WantSettled("an Armorer March to Reserves")
}

// Covers: SVY-R1
func TestCard_BrokenHornArmorer_DeployFiresNothing(t *testing.T) {
	s := NewScene(t)
	x := s.Put(0, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
	s.G.Players[0].Req, s.G.Players[0].Tac = 2, 0
	TzScript(s, x.ID)
	s.DeployFromHand(0, s.Card("Broken Horn Armorer"))
	if len(s.Asked(0)) != 0 {
		t.Errorf("deploying is entering the battlefield, not moving, so nothing is asked: %v (SVY-R1)", KindsOf(s.Asked(0)))
	}
	TzWantArmor(t, x, 0, "a deploy fires nothing (SVY-R1)")
	s.WantSettled("an Armorer deploy")
}

// Covers: FR-ZON-002, FR-TRG-004
func TestCard_BrokenHornArmorer_MovedByEffectFires(t *testing.T) {
	s := NewScene(t)
	p := s.Put(0, ZoneReserves, s.Card("Chainbreaker Phalanx"))
	a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
	// First question (Phalanx): only the Armorer is an allied Reserves unit.
	// Second question (Armorer, Main Theater): prefer the Phalanx.
	s.PhalanxChooser(Yes, p, a)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: p.ID})
	if got := s.G.Asset(a.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Fatalf("precondition: the Phalanx's trigger moves the Armorer to the Main Theater, got %v", got)
	}
	TzWantArmor(t, a, 2, "the Phalanx's armor step still applies to the moved Armorer")
	TzWantArmor(t, p, 1, "a unit moved by an effect fires its own trigger; the chosen Phalanx gains 1 armor (FR-ZON-002, FR-TRG-004)")
	s.WantSettled("a Phalanx move of an Armorer")
}

// Covers: SVY-R45, FR-TGT-003, FR-ZON-004
func TestCard_BrokenHornArmorer_TargetOutlivesSource(t *testing.T) {
	setup := func(t *testing.T) (*Scene, *Asset, *Asset) {
		s := NewScene(t)
		a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
		x := s.Put(1, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
		TzScript(s, x.ID)
		s.Fx.Move(a, ZoneMainTheater)
		s.G.FlushTriggers()
		return s, a, x
	}
	t.Run("source moves back to Reserves", func(t *testing.T) {
		s, a, x := setup(t)
		s.MoveTo(a, ZoneReserves)
		s.G.ResolveStack()
		TzWantArmor(t, x, 1, "the second check reads the locked zone, not the source's current zone (FR-TGT-003, SVY-R45)")
	})
	t.Run("source leaves the battlefield", func(t *testing.T) {
		s, a, x := setup(t)
		s.G.LeaveBattlefield(a, s.G.EffectiveState(a))
		s.G.ResolveStack()
		TzWantArmor(t, x, 1, "the locked zone outlives the departed source (FR-ZON-004, SVY-R45)")
	})
}

// Covers: FR-TGT-003
func TestCard_BrokenHornArmorer_TargetLeftZoneIsIllegal(t *testing.T) {
	s := NewScene(t)
	a := s.Put(0, ZoneReserves, s.Card("Broken Horn Armorer"))
	x := s.Put(0, ZoneMainTheater, Unit("X", 2, 4, ability.Keywords{}))
	o := s.Put(1, ZoneMainTheater, Unit("O", 2, 4, ability.Keywords{}))
	TzScript(s, x.ID)
	s.Fx.Move(a, ZoneMainTheater)
	s.G.FlushTriggers()
	s.MoveTo(x, ZoneReserves)
	s.G.ResolveStack()
	why := "a target that left the locked zone is illegal at the second check and the clause fizzles (FR-TGT-003)"
	TzWantArmor(t, x, 0, why)
	TzWantArmor(t, a, 0, why)
	TzWantArmor(t, o, 0, why)
}

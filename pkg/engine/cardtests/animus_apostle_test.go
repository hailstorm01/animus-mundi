package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"
)

// Infested Apostle (T-0073): "When this unit deploys, you may kill an allied
// unit. If you do, deal 2 damage to chosen opposing unit."
// Rulings: SVY-R9 ("you may" asked on placement), SVY-R3 (Y's target locked on
// placement), SVY-R14 (the kill is an untargeted pick on resolution and may
// take the Apostle itself), SVY-R16 (a timeout selects nothing).
// Player 0 deploys the Apostle; player 1 is the opponent.

// Covers: FR-MOD-001, FR-TGT-001, FR-TRG-005
func TestCard_InfestedApostle_KillHappensOnResolutionAfterTargetLocked(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v1 := s.Put(1, ZoneMainTheater, Unit("Victim One", 0, 5, ability.Keywords{}))
	v2 := s.Put(1, ZoneMainTheater, Unit("Victim Two", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(v2), Pick(ally))
	DeployApostle(s, "Infested Apostle")
	asks := s.Asked(0)
	want := []DecisionKind{DecideOptional, DecideTarget, DecidePick}
	if got := KindsOf(asks); !slices.Equal(got, want) {
		t.Fatalf("'you may' and the opposing target are asked on placement, the kill pick as the trigger resolves: got %v, want %v (SVY-R9, SVY-R3, SVY-R14)", got, want)
	}
	if got := SortedCopy(Refs(asks[1])); !slices.Equal(got, SortedCopy(Ids(v1, v2))) {
		t.Errorf("the chosen target is an opposing unit, so only the opposing units are options: %v, want %v (SVY-R3)", got, Ids(v1, v2))
	}
	if pk := asks[2]; !slices.Contains(Refs(pk), ally.ID) || len(pk.Options) != 2 {
		t.Errorf("the kill pick offers the allied units on the battlefield, the other ally and the Apostle: %v (SVY-R14)", Refs(pk))
	}
	if s.Alive(ally) {
		t.Errorf("the picked allied unit is killed (SVY-R14)")
	}
	if !InDiscardPile(s.G.Players[0], ally.Inst) {
		t.Errorf("the killed allied unit goes to its owner's discard pile")
	}
	s.WantDamage(v2, 2)
	s.WantDamage(v1, 0)
}

// Covers: FR-MOD-001, FR-TGT-001
func TestCard_InfestedApostle_MayKillItself(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	// Say yes to "you may", then pick whichever allied unit is not Ally.
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind == DecideOptional {
			return Yes
		}
		for i, o := range d.Options {
			if o.Ref != ally.ID {
				return Answer{Picks: []int{i}}
			}
		}
		return Answer{Timeout: true}
	})
	inst := DeployApostle(s, "Infested Apostle")
	if got := len(s.Asked(0)); got != 2 {
		t.Fatalf("'you may' and the kill pick are asked, the lone opposing unit is chosen automatically: %d decisions (SVY-R14, FR-MOD-001)", got)
	}
	if !InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("the Apostle picked itself and is killed: it may select itself (SVY-R14)")
	}
	if !s.Alive(ally) {
		t.Errorf("the other ally was not picked and is still on the battlefield")
	}
	s.WantDamage(v, 2)
}

// Covers: FR-MOD-001, SVY-R14, SVY-R48
func TestCard_InfestedApostle_NoOpposingUnitIsStillAsked(t *testing.T) {
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{No})
	DeployApostle(s, "Infested Apostle")
	asks := s.Asked(0)
	if len(asks) != 1 || asks[0].Kind != DecideOptional {
		t.Fatalf("the kill is a pick, not a target, so the 'you may' can still do something and is asked even with no opposing unit: got %v (SVY-R14, SVY-R48)", KindsOf(asks))
	}
}

// Covers: FR-MOD-001
func TestCard_InfestedApostle_TimeoutAtKillPickDealsNoDamage(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, TimeoutPick)
	inst := DeployApostle(s, "Infested Apostle")
	if got := KindsOf(s.Asked(0)); !slices.Equal(got, []DecisionKind{DecideOptional, DecidePick}) {
		t.Fatalf("'you may' then the kill pick are asked: got %v (SVY-R14)", got)
	}
	if !s.Alive(ally) || InDiscardPile(s.G.Players[0], inst) || len(s.G.Players[0].Discard) != 0 {
		t.Errorf("a timeout at the kill pick selects none, so nothing is killed (SVY-R14, SVY-R16)")
	}
	s.WantDamage(v, 0)
	if d := DamageTo(s.G.Log, v); len(d) != 0 {
		t.Errorf("X was not carried out, so Y does nothing: %+v (SVY-R14)", d)
	}
}

// Covers: FR-TRG-004, FR-MOD-001
func TestCard_InfestedApostle_DamageResolvesBeforeKilledUnitsDeathTriggers(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	scr := s.Put(0, ZoneMainTheater, s.Card("Portent Scrivener"))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	top := s.OnTop(0, Vanilla("Drawn", "Next")...)
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(scr))
	start := len(s.G.Log)
	DeployApostle(s, "Infested Apostle")
	if s.Alive(scr) {
		t.Fatalf("precondition: the Scrivener was picked and killed")
	}
	dmgAt, placeAt := -1, -1
	for i := start; i < len(s.G.Log); i++ {
		e := s.G.Log[i]
		if e.Kind == "damage" && e.Target == v.ID && dmgAt < 0 {
			dmgAt = i
		}
		if e.Kind == "place" && e.Source == scr.ID && placeAt < 0 {
			placeAt = i
		}
	}
	if dmgAt < 0 {
		t.Fatalf("the Apostle deals 2 damage to the chosen unit after the kill (SVY-R14)")
	}
	if placeAt < 0 {
		t.Fatalf("the killed Scrivener's death trigger is placed once the Apostle's trigger has finished (FR-TRG-004)")
	}
	if dmgAt > placeAt {
		t.Errorf("the 2 damage resolves before the killed unit's death trigger is placed (SVY-R14, FR-TRG-004)")
	}
	s.WantDamage(v, 2)
	if !InHand(p, top[0]) {
		t.Errorf("the death trigger then resolves: the Scrivener was killed on its controller's turn, so it draws a card")
	}
}

// Covers: FR-MOD-001
func TestCard_InfestedApostle_DecliningAsksNothingMoreAndDoesNothing(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v1 := s.Put(1, ZoneMainTheater, Unit("Victim One", 0, 5, ability.Keywords{}))
	v2 := s.Put(1, ZoneMainTheater, Unit("Victim Two", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{No})
	inst := DeployApostle(s, "Infested Apostle")
	if got := KindsOf(s.Asked(0)); !slices.Equal(got, []DecisionKind{DecideOptional}) {
		t.Errorf("a declined 'you may' asks no target and no pick: got %v (SVY-R9)", got)
	}
	if !s.Alive(ally) || len(s.G.Players[0].Discard) != 0 || InDiscardPile(s.G.Players[0], inst) {
		t.Errorf("declining kills nothing (SVY-R9)")
	}
	s.WantDamage(v1, 0)
	s.WantDamage(v2, 0)
}

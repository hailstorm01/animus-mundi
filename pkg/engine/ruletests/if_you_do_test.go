package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0072: "you may X. If you do, Y" (SVY-R14), the untargeted pick
// (SVY-R3, SVY-R16) and the kill step (FR-LAY-002). Cards are synthetic. Every
// scene deploys a unit "Source" from player 0's hand into Reserves; its deploy
// trigger runs the steps under test. Player 1 is the opponent.

func iydWantDead(s *Scene, why string, as ...*Asset) {
	s.T.Helper()
	for _, a := range as {
		if s.Alive(a) {
			s.T.Errorf("%s should be destroyed: %s", a, why)
		}
	}
}

// --- the untargeted pick ---

func TestFR_TGT_001_UntargetedPickIsMadeOnResolutionFromWhatMatchesThen(t *testing.T) {
	// Covers: SVY-R3, SVY-R14
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("A", 0, 5, ability.Keywords{}))
	b := s.Put(0, ZoneMainTheater, Unit("B", 0, 5, ability.Keywords{}))
	c := s.Put(0, ZoneMainTheater, Unit("C", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	// Target 0 is Y's (one opposing unit, so no question); target 1 is the
	// ally that a first kill step removes before the pick resolves.
	targets := []ability.Target{{Filter: OpposingUnit}, {Filter: OtherAlliedUnits}}
	kill1 := ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 1}
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(a), Pick(b))
	s.DeploySource(DeployTriggerWith(true, targets, kill1, KillPicked(OtherAlliedUnits, 0), IfYouDo(DmgTo(2, 0))))
	asks := s.Asked(0)
	want := []DecisionKind{DecideOptional, DecideTarget, DecidePick}
	if got := KindsOf(asks); !slices.Equal(got, want) {
		t.Fatalf("'you may' and the chosen target are asked on placement, the pick later as X resolves: got %v, want %v (SVY-R14)", got, want)
	}
	if got := SortedCopy(Refs(asks[1])); !slices.Equal(got, SortedCopy(Ids(a, b, c))) {
		t.Errorf("on placement all three allied units are legal for the chosen target, got %v", got)
	}
	pk := asks[2]
	if got := SortedCopy(Refs(pk)); !slices.Equal(got, SortedCopy(Ids(b, c))) {
		t.Errorf("the pick offers what matches when X resolves: %v, want %v; A left earlier in the effect (SVY-R3)", got, Ids(b, c))
	}
	if pk.Player != 0 || pk.Min != 1 || pk.Max != 1 {
		t.Errorf("the controller picks exactly one: %+v", pk)
	}
	iydWantDead(s, "A was chosen and B was picked", a, b)
	s.WantAlive("C was not picked", c)
	s.WantDamage(v, 2)
}

func TestFR_TGT_001_UntargetedPickIgnoresWard(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t)
	w := s.Put(1, ZoneMainTheater, Unit("Warded", 0, 5, ability.Keywords{Ward: true}))
	p := s.Put(1, ZoneMainTheater, Unit("Plain", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, nil, Pick(w))
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OpposingUnit, 0)))
	asks := s.Asked(0)
	if len(asks) != 1 {
		t.Fatalf("one pick question, got %d decisions", len(asks))
	}
	if got := SortedCopy(Refs(asks[0])); !slices.Equal(got, SortedCopy(Ids(w, p))) {
		t.Errorf("Ward does not apply to an untargeted selection: options %v, want %v", got, Ids(w, p))
	}
	iydWantDead(s, "the Ward unit was picked and killed", w)
	s.WantAlive("only the picked unit dies", p)
}

func TestFR_TGT_001_UntargetedPickMayPickTheSource(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	other := s.Put(0, ZoneMainTheater, Unit("Other Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	allies := ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit} // Other unset
	// The chooser says yes to "you may" and picks the newest option, which is the source.
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind == DecideOptional {
			return Yes
		}
		return Answer{Picks: []int{len(d.Options) - 1}} // options are oldest first
	})
	s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, KillPicked(allies, 0), IfYouDo(DmgTo(2, 0))))
	asks := s.Asked(0)
	if len(asks) != 2 || len(asks[1].Options) != 2 {
		t.Fatalf("'you may' then a pick between the other ally and the source: got %v", asks)
	}
	srcID := asks[1].Options[1].Ref
	if srcID == other.ID {
		t.Fatalf("the source is an option when 'other' is unset (SVY-R14): %+v", asks[1].Options)
	}
	if s.G.Asset(srcID) != nil {
		t.Errorf("the source picked itself and is destroyed")
	}
	s.WantAlive("the other ally was not picked", other)
	dmg := DamageTo(s.G.Log, v)
	if len(dmg) != 1 || dmg[0].Amount != 2 || dmg[0].Source != srcID {
		t.Errorf("Y still resolves after its source was killed, and its damage event names the source (asset %d): %+v (SVY-R14)", srcID, dmg)
	}
}

func TestFR_MOD_001_SinglePickWithOneMatchIsNotAsked(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OpposingUnit, 0)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single pick with one match is made without a question (FR-MOD-001 sec. 1): %d decisions", n)
	}
	iydWantDead(s, "the only match was picked", v)
}

func TestFR_MOD_001_SinglePickTimeoutPicksFirstInFixedOrder(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	older := s.Put(0, ZoneMainTheater, Unit("Older Theater", 0, 5, ability.Keywords{}))
	newer := s.Put(0, ZoneReserves, Unit("Newer Reserves", 0, 5, ability.Keywords{}))
	s.Script(0, Answer{Timeout: true})
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OtherAlliedUnits, 0)))
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("two matches are asked once: %d", n)
	}
	iydWantDead(s, "on a timeout the first in fixed order is picked: Reserves before the Main Theater (SVY-R16)", newer)
	s.WantAlive("the older Main Theater unit comes later in fixed order", older)
}

func TestFR_MOD_001_UpToPickTimeoutPicksNone(t *testing.T) {
	// Covers: SVY-R16
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.Script(0, Answer{Timeout: true})
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OpposingUnit, 1)))
	asks := s.Asked(0)
	if len(asks) != 1 {
		t.Fatalf("an 'up to' pick is asked even with one option: %d decisions", len(asks))
	}
	if asks[0].Min != 0 || asks[0].Max != 1 {
		t.Errorf("'up to 1' may pick none: Min %d Max %d, want 0 and 1", asks[0].Min, asks[0].Max)
	}
	s.WantAlive("an 'up to' selection selects none on a timeout (FR-MOD-001 sec. 6)", v)
}

func TestFR_TGT_001_UntargetedPickWithNoMatchDoesNothing(t *testing.T) {
	// Covers: SVY-R3
	s := NewScene(t) // player 1 has only a Headquarters
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OpposingUnit, 0), ScratchN(1)))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked when nothing matches: %d decisions", n)
	}
	if n := FaceDownCount(s.G.Players[0]); n != 1 {
		t.Errorf("only the pick clause does nothing; the ability still resolves, so Scratch happens: %d Scratch Companies, want 1", n)
	}
}

// --- the kill step ---

func TestFR_LAY_002_KillDestroysAtOnceDuringResolution(t *testing.T) {
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	o := s.Put(1, ZoneMainTheater, Unit("Other", 0, 5, ability.Keywords{}))
	kill := ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget}
	all := ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 2}, Subject: ability.SubjectAll, Filter: OpposingUnit}
	s.ScriptPlan(0, nil, nil, Pick(v))
	s.DeploySource(DeployTriggerWith(false, OneOpposingUnit, kill, all))
	iydWantDead(s, "a kill destroys at once", v)
	if !InDiscardPile(s.G.Players[1], v.Inst) {
		t.Errorf("the killed unit is in its owner's discard pile (FR-ZON-002)")
	}
	s.WantDamage(o, 2)
	if n, _ := Dealt(s.G, v); n != 0 {
		t.Errorf("the 'all' step right after the kill does not reach the dead unit (FR-LAY-002): %d damage events", n)
	}
	n := 0
	for _, e := range EventsOfKind(s.G.Log, "destroy") {
		if e.Target == v.ID {
			n++
		}
	}
	if n != 1 {
		t.Errorf("one destroy event names the killed unit, got %d", n)
	}
}

func TestFR_LAY_002_KilledScratchCompanyGoesFaceUpToItsOwnersDiscard(t *testing.T) {
	// Covers: FR-ZON-002
	s := NewScene(t)
	sc := s.PutScratch(1)
	s.DeploySource(DeployTriggerWith(false, nil, KillPicked(OpposingUnit, 0)))
	iydWantDead(s, "the face-down Scratch Company is a unit and was the only match", sc)
	if !InDiscardPile(s.G.Players[1], sc.Inst) {
		t.Errorf("a killed Scratch Company is revealed into its owner's discard pile (FR-ZON-002)")
	}
}

func TestFR_LAY_002_KillSkipsAHeadquarters(t *testing.T) {
	// Pins the documented M2 limit, not a rule.
	s := NewScene(t)
	u := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	killAll := ability.Step{Op: ability.OpKill, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied}}
	c := s.DeploySource(DeployTriggerWith(false, nil, killAll))
	iydWantDead(s, "kill reaches every allied asset except a Headquarters", u)
	if AssetOf(s.G, c) != nil {
		t.Errorf("the source is an allied asset and is killed too")
	}
	if hq := s.G.Players[0].HQ; hq == nil || !s.Alive(hq) {
		t.Errorf("a kill step leaves the Headquarters on the battlefield")
	}
}

// --- if you do ---

func TestFR_TRG_005_IfYouDoRunsYWhenXWasDone(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes})
	s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, KillPicked(OtherAlliedUnits, 0), IfYouDo(DmgTo(2, 0))))
	iydWantDead(s, "X killed the ally", a)
	s.WantDamage(v, 2)
}

func TestFR_TRG_005_IfYouDoSkipsYWhenXPickedNothing(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 5, ability.Keywords{}))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, TimeoutPick)
	s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, KillPicked(OtherAlliedUnits, 1), IfYouDo(DmgTo(2, 0))))
	s.WantAlive("X picked nothing on a timeout", a)
	s.WantDamage(v, 0)
}

func TestFR_TRG_005_IfYouDoSkipsYWhenNothingMatchesX(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes})
	s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, KillPicked(OtherAlliedUnits, 0), IfYouDo(DmgTo(2, 0))))
	s.WantDamage(v, 0)
}

func TestFR_TRG_004_DeathTriggersOfAnXKillArePlacedAfterTheTriggerFinishes(t *testing.T) {
	// Covers: SVY-R14
	s := NewScene(t)
	hit := ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{N: 3}, Subject: ability.SubjectAll, Filter: OpposingUnit}
	d := s.Put(0, ZoneMainTheater, Mortal("Doomed", 0, 1, KilledTrigger(hit)))
	v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 10, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes})
	s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, KillPicked(OtherAlliedUnits, 0), IfYouDo(DmgTo(2, 0))))
	iydWantDead(s, "X killed it", d)
	ev := DamageTo(s.G.Log, v)
	if len(ev) != 2 || ev[0].Amount != 2 || ev[1].Amount != 3 {
		t.Errorf("Y's 2 damage comes first, then the death trigger's 3: got %+v (FR-TRG-004, SVY-R14)", ev)
	}
}

func TestFR_TRG_005_IfYouDoFollowsADiscardCount(t *testing.T) {
	// Covers: SVY-R14, SVY-R15, SVY-R63
	disc := ability.Step{Op: ability.OpDiscard, Amount: ability.Value{N: 1}}
	t.Run("a card in hand", func(t *testing.T) {
		s, insts := DiscardScene(t, []string{"Card"})
		v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
		s.ScriptPlan(0, nil, []Answer{Yes})
		s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, disc, IfYouDo(DmgTo(2, 0))))
		if !InDiscardPile(s.G.Players[0], insts[0]) {
			t.Fatalf("X discarded the card")
		}
		s.WantDamage(v, 2)
	})
	t.Run("an empty hand", func(t *testing.T) {
		s, _ := DiscardScene(t, nil)
		v := s.Put(1, ZoneMainTheater, Unit("Victim", 0, 5, ability.Keywords{}))
		s.ScriptPlan(0, nil, nil)
		s.DeploySource(DeployTriggerWith(true, OneOpposingUnit, disc, IfYouDo(DmgTo(2, 0))))
		if n := len(s.Asked(0)); n != 0 {
			t.Errorf("a discard 1 X from an empty hand could do nothing, so nothing is asked: %d (SVY-R63)", n)
		}
		if got := PlacedOrder(s, s.G.Players[0].Reserves[0]); len(got) != 0 {
			t.Errorf("the trigger could do nothing, so it is not placed: placed from %v (SVY-R63, SVY-R48)", got)
		}
		s.WantDamage(v, 0)
	})
}

package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0140 (FR-TGT-002 "Another" Targets, SVY-R34, SVY-R35, board
// directives #88 and #91 (3)): a slot that says "another chosen unit" must pick
// an entity different from the slot it follows in the same clause. The effect is
// "Chosen unit deals damage equal to its power to another chosen unit": slot 1 is
// the dealer, slot 2 (Another: 1) is dealt to. Cards are synthetic Maneuvers
// enacted by player 0.
//
// Units on the dealer board (NewDealerBoard): X (power 4), Y (power 1) and Z
// (power 2), all health 30, player 1's, entering the Main Theater in that order,
// so the fixed order of FR-MOD-001 sec. 6 is X, Y, Z.

func anotherKillMode() ability.Effect {
	return Mode([]ability.Target{AnyUnit()}, ability.Step{Op: ability.OpKill, Subject: ability.SubjectTarget})
}

// anotherTargetAsks are the DecideTarget decisions seat 0 was asked, in order.
func anotherTargetAsks(s *Scene) []Decision {
	var out []Decision
	for _, d := range s.Asks[0] {
		if d.Kind == DecideTarget {
			out = append(out, d)
		}
	}
	return out
}

func anotherOffers(d Decision, a *Asset) bool {
	for _, o := range d.Options {
		if o.Ref == a.ID {
			return true
		}
	}
	return false
}

func anotherTargetRecords(g *Game) []DecisionRecord {
	var out []DecisionRecord
	for _, e := range EventsOfKind(g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == DecideTarget.String() {
			out = append(out, *e.Decision)
		}
	}
	return out
}

func TestFR_MNV_001_AnotherSlotNeedsTwoDifferentUnitsToEnact(t *testing.T) {
	// Covers: SVY-R34, SVY-R29, FR-TGT-002, FR-KWD-002h
	s := NewScene(t)
	inst := s.Give(0, Maneuver("Ambush", 0, 0, AnotherEffect()))
	s.Put(1, ZoneMainTheater, Unit("X", 4, 30, ability.Keywords{}))
	if OffersEnact(s.G, inst) {
		t.Errorf("an \"another\" slot with one unit on the battlefield cannot be filled with a different entity, so the Maneuver is not a legal action (SVY-R34, SVY-R29)")
	}
	s.Reject(EnactAction(inst))
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the rejected Maneuver stays in hand (SVY-R29)")
	}
	s.Put(1, ZoneMainTheater, Unit("Y", 1, 30, ability.Keywords{}))
	if !OffersEnact(s.G, inst) {
		t.Errorf("with two units both slots can be filled with different entities, so the Maneuver is a legal action (SVY-R34)")
	}

	s2 := NewScene(t)
	inst2 := s2.Give(0, Maneuver("Ambush", 0, 0, AnotherEffect()))
	s2.Put(1, ZoneMainTheater, Unit("X", 4, 30, ability.Keywords{}))
	s2.Put(1, ZoneMainTheater, Unit("Warded", 1, 30, ability.Keywords{Ward: true}))
	if OffersEnact(s2.G, inst2) {
		t.Errorf("an opposing Ward unit is never a legal target, so one legal entity is left and the Maneuver is not a legal action (SVY-R34, FR-KWD-002h)")
	}
}

func TestFR_MOD_001_AnotherSlotNeedsTwoUnits(t *testing.T) {
	// Covers: SVY-R34, SVY-R28, SVY-R29, FR-MNV-001, FR-TGT-002
	build := func(units int) (*DealerBoard, *Instance) {
		s := NewScene(t)
		b := &DealerBoard{S: s}
		b.X = s.Put(1, ZoneMainTheater, Unit("X", 4, 30, ability.Keywords{}))
		if units > 1 {
			b.Y = s.Put(1, ZoneMainTheater, Unit("Y", 1, 30, ability.Keywords{}))
		}
		inst := s.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{
			Modes: []ability.Effect{anotherKillMode(), AnotherEffect()}, ChooseN: 1}))
		return b, inst
	}
	b, inst := build(1)
	if !OffersEnact(b.S.G, inst) {
		t.Fatalf("with one unit the kill mode is legal, so the \"Choose one\" Maneuver is a legal action (SVY-R29)")
	}
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0)}, Pick(b.X))
	b.S.Do(EnactAction(inst))
	for _, r := range ModeRecords(b.S.G) {
		if len(r.Options) != 1 {
			t.Errorf("with one unit only the kill mode is offered, got %d options %v (SVY-R34, SVY-R28)", len(r.Options), r.Options)
		}
	}
	if b.S.Alive(b.X) {
		t.Errorf("the only legal mode, kill, was the one taken and X died (SVY-R34)")
	}
	if len(NonCombatDamage(b.S.G.Log)) != 0 {
		t.Errorf("the \"another\" mode was not legal and did not resolve (SVY-R34)")
	}

	b2, inst2 := build(2)
	b2.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(1)}, Pick(b2.X), Pick(b2.Y))
	b2.S.Do(EnactAction(inst2))
	recs := ModeRecords(b2.S.G)
	if len(recs) != 1 || len(recs[0].Options) != 2 {
		t.Fatalf("with two units both modes are legal and offered: mode decisions %+v (SVY-R34, FR-MOD-001 sec. 5)", recs)
	}
	WantDamageFrom(t, b2.S.G, b2.Y, b2.X, 4, "the \"another\" mode was chosen and resolved")
}

func TestFR_TGT_002_AnotherSlotExcludesEarlierPick(t *testing.T) {
	// Covers: SVY-R34, FR-MOD-001
	b := NewDealerBoard(t)
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, AnotherEffect()))
	b.S.ScriptModal(0, nil, nil, nil, Pick(b.Y), Pick(b.Z))
	b.S.Do(EnactAction(inst))
	asks := anotherTargetAsks(b.S)
	if len(asks) != 2 {
		t.Fatalf("both slots are asked with three units, got %d target decisions (SVY-R34)", len(asks))
	}
	if len(asks[0].Options) != 3 {
		t.Errorf("the first slot is offered every legal unit, got %d options (SVY-R34)", len(asks[0].Options))
	}
	if len(asks[1].Options) != 2 || !anotherOffers(asks[1], b.X) || !anotherOffers(asks[1], b.Z) || anotherOffers(asks[1], b.Y) {
		t.Errorf("the \"another\" slot is offered X and Z but not the earlier pick Y: got options %v (SVY-R34)", Labels(asks[1]))
	}
	WantDamageFrom(t, b.S.G, b.Z, b.Y, 1, "Y, picked first, deals its power to Z, picked for the \"another\" slot")
	NoFormatErrors(t, b.S.G)
}

func TestFR_MOD_001_AnotherSlotTimeoutTakesNextDifferent(t *testing.T) {
	// Covers: SVY-R34, SVY-R16, FR-TGT-002
	b := NewDealerBoard(t)
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, AnotherEffect()))
	b.S.ScriptModal(0, nil, nil, nil, TimeoutPick, TimeoutPick)
	b.S.Do(EnactAction(inst))
	WantDamageFrom(t, b.S.G, b.Y, b.X, 4, "a timeout takes the first unit in fixed order (X) for the dealer slot and the next different one (Y) for the \"another\" slot")
	if got := len(NonCombatDamage(b.S.G.Log)); got != 1 {
		t.Errorf("exactly one damage event, got %d (SVY-R34)", got)
	}
	b.S.WantDamage(b.X, 0)
	NoFormatErrors(t, b.S.G)
}

func TestFR_TGT_002_AnotherSlotSingleRemainingOptionIsTakenUnasked(t *testing.T) {
	// Covers: SVY-R34, FR-MOD-001
	s := NewScene(t)
	x := s.Put(1, ZoneMainTheater, Unit("X", 4, 30, ability.Keywords{}))
	y := s.Put(1, ZoneMainTheater, Unit("Y", 1, 30, ability.Keywords{}))
	inst := s.Give(0, Maneuver("Ambush", 0, 0, AnotherEffect()))
	s.ScriptModal(0, nil, nil, nil, Pick(y))
	s.Do(EnactAction(inst))
	recs := anotherTargetRecords(s.G)
	if len(recs) != 2 {
		t.Fatalf("two target decisions are recorded, got %+v", recs)
	}
	if recs[1].How != "auto" {
		t.Errorf("the \"another\" slot has a single remaining option and is taken unasked, recorded %q (SVY-R34, FR-MOD-001 sec. 1)", recs[1].How)
	}
	WantDamageFrom(t, s.G, x, y, 1, "Y deals its power to the other unit, X")
}

func TestFR_TGT_002_AnotherSlotInLaterModeFollowsItsOwnClause(t *testing.T) {
	// Covers: SVY-R34, SVY-R35, SVY-R25, FR-MOD-001
	b := NewDealerBoard(t)
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, ability.Effect{
		Modes: []ability.Effect{anotherKillMode(), AnotherEffect()}, ChooseN: 2}))
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.X), Pick(b.Y), Pick(b.X))
	b.S.Do(EnactAction(inst))
	asks := anotherTargetAsks(b.S)
	if len(asks) != 3 {
		t.Fatalf("three target decisions (kill, dealer, \"another\"), got %d (SVY-R25)", len(asks))
	}
	if len(asks[2].Options) != 2 || !anotherOffers(asks[2], b.X) || !anotherOffers(asks[2], b.Z) || anotherOffers(asks[2], b.Y) {
		t.Errorf("the \"another\" slot differs from its own clause's dealer pick Y, not from the kill mode's pick X: options %v (SVY-R34, SVY-R35)", Labels(asks[2]))
	}
}

func TestFR_MOD_001_AnotherSlotDoesNotChangeTheCardDefinition(t *testing.T) {
	// Covers: SVY-R34, FR-TGT-002
	b := NewDealerBoard(t)
	def := ability.Effect{Modes: []ability.Effect{anotherKillMode(), AnotherEffect()}, ChooseN: 2}
	inst := b.S.Give(0, Maneuver("Ambush", 0, 0, def))
	b.S.ScriptModal(0, nil, nil, []Answer{ModeAnswer(0, 1)}, Pick(b.X), Pick(b.Y), Pick(b.Z))
	b.S.Do(EnactAction(inst))
	if len(anotherTargetAsks(b.S)) != 3 {
		t.Fatalf("precondition: both modes were chosen and all three slots asked")
	}
	if got := def.Modes[1].Targets[1].Another; got != 1 {
		t.Errorf("the dealer mode's second slot still has Another 1 after the join, got %d (the join copies, never edits, the definition)", got)
	}
	want := ability.Effect{Modes: []ability.Effect{anotherKillMode(), AnotherEffect()}, ChooseN: 2}
	if !reflect.DeepEqual(def, want) {
		t.Errorf("the card's definition is unchanged by enacting it:\n got %+v\nwant %+v", def, want)
	}
	for i, m := range def.Modes {
		for _, tg := range m.Targets[len(m.Targets):cap(m.Targets)] {
			if !reflect.DeepEqual(tg, ability.Target{}) {
				t.Errorf("mode %d: a target was appended onto the card's own Targets slice: %+v", i+1, tg)
			}
		}
	}
}

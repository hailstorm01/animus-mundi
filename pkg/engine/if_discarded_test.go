package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0362 (FR-MOD-001 4, FR-TGT-001): Step.IfDiscarded runs only if
// the look just before it put a card meeting the gate's filter into the
// discard pile. Cards are synthetic. Player 0 is the active player and enacts
// a free Maneuver with one any-unit target slot and two steps: a look at 2
// (one card into hand, the rest into the discard pile), then 2 damage to the
// target with IfDiscarded.

var ifdLook = ability.Step{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{lpHandOne, lpDiscOne}}

func ifdGate(f ability.Filter) ability.Step {
	st := dmgTo(2, 0)
	st.IfDiscarded = &f
	return st
}

var ifdManeuverGate = ability.Filter{Kinds: ability.KindManeuver}

// ifdScene makes player 0's deck exactly cards (first on top), gives player 1
// one unit with Health 3, and gives player 0 a free Maneuver with the steps.
// It does not enact it.
func ifdScene(t *testing.T, cards []*Card, ss ...ability.Step) (s *scene, insts []*Instance, man *Instance, target *Asset) {
	t.Helper()
	s = newScene(t)
	target = s.put(1, ZoneMainTheater, unit("Target", 1, 3, ability.Keywords{}))
	s.g.Players[0].Deck = nil
	insts = s.onTop(0, cards...)
	man = s.give(0, maneuver("Gated Look", 0, 0, ability.Effect{Targets: anyUnitSlot(), Steps: ss}))
	return s, insts, man, target
}

func ifdUnit(name string) *Card { return unit(name, 1, 1, ability.Keywords{}) }

func TestFR_MOD_001_IfDiscardedRunsWhenTheDiscardedCardMatches(t *testing.T) {
	// Covers: FR-MOD-001, FR-TGT-001
	s, insts, man, target := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
	s.script(0, Answer{Picks: []int{0, 3}})
	s.do(enactAction(man))
	if !lpInHand(s, insts[0]) || !lpInDiscard(s, insts[1]) {
		t.Errorf("U is in hand and the Maneuver card M in the discard pile (FR-MOD-001 4)")
	}
	s.wantDamage(target, 2)
}

func TestFR_MOD_001_IfDiscardedSkipsWhenTheDiscardedCardDoesNotMatch(t *testing.T) {
	// Covers: FR-MOD-001, FR-TGT-001
	t.Run("ManeuverGate", func(t *testing.T) {
		s, insts, man, target := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
		s.script(0, Answer{Picks: []int{1, 2}})
		s.do(enactAction(man))
		if !lpInDiscard(s, insts[0]) || !lpInHand(s, insts[1]) {
			t.Errorf("U is in the discard pile and M in hand (FR-MOD-001 4)")
		}
		s.wantDamage(target, 0)
	})
	t.Run("UnitGateReadsItsFilter", func(t *testing.T) {
		s, insts, man, target := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ability.Filter{Kinds: ability.KindUnit}))
		s.script(0, Answer{Picks: []int{1, 2}})
		s.do(enactAction(man))
		if !lpInDiscard(s, insts[0]) || !lpInHand(s, insts[1]) {
			t.Errorf("U is in the discard pile and M in hand (FR-MOD-001 4)")
		}
		s.wantDamage(target, 2)
	})
}

func TestFR_MOD_001_IfDiscardedTimeoutFollowsThePrintedOrder(t *testing.T) {
	// Covers: SVY-R41, SVY-R42, FR-MOD-001
	t.Run("ManeuverOnTop", func(t *testing.T) {
		s, insts, man, target := ifdScene(t, []*Card{ltOther("M"), ifdUnit("U")}, ifdLook, ifdGate(ifdManeuverGate))
		s.script(0, Answer{Timeout: true})
		s.do(enactAction(man))
		if !lpInHand(s, insts[0]) || !lpInDiscard(s, insts[1]) {
			t.Errorf("a timeout puts the top card M into hand and U into the discard pile (SVY-R41, FR-MOD-001 6)")
		}
		s.wantDamage(target, 0)
	})
	t.Run("UnitOnTop", func(t *testing.T) {
		s, insts, man, target := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
		s.script(0, Answer{Timeout: true})
		s.do(enactAction(man))
		if !lpInHand(s, insts[0]) || !lpInDiscard(s, insts[1]) {
			t.Errorf("a timeout puts the top card U into hand and M into the discard pile (SVY-R41, FR-MOD-001 6)")
		}
		s.wantDamage(target, 2)
	})
}

func TestFR_MOD_001_IfDiscardedSkipsWhenNothingIsDiscarded(t *testing.T) {
	// Covers: SVY-R60, FR-MOD-001
	t.Run("OneCardLeft", func(t *testing.T) {
		s, insts, man, target := ifdScene(t, []*Card{ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
		s.script(0, Answer{Picks: []int{0}})
		s.do(enactAction(man))
		lpParts(t, s, []Part{{Label: "Into your hand", Min: 1, Max: 1}, {Label: "Into your discard pile", Min: 0, Max: 0}})
		if !lpInHand(s, insts[0]) {
			t.Errorf("M is put into hand, the first destination (SVY-R60)")
		}
		if d := s.g.Players[0].Discard; len(d) != 1 || d[0] != man {
			t.Errorf("the discard pile holds only the enacted Maneuver, got %d cards: no card was put there (SVY-R60)", len(d))
		}
		s.wantDamage(target, 0)
	})
	t.Run("EmptyDeck", func(t *testing.T) {
		s, _, man, target := ifdScene(t, nil, ifdLook, ifdGate(ifdManeuverGate))
		s.script(0)
		s.do(enactAction(man))
		if n := len(ltLooks(s)); n != 0 {
			t.Errorf("an empty deck is asked no DecideLook, got %d (FR-MOD-001)", n)
		}
		s.wantDamage(target, 0)
	})
}

func TestFR_TGT_001_IfDiscardedTargetIsChosenOnPlacement(t *testing.T) {
	// Covers: FR-TGT-001
	s, insts, man, a := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
	b := s.put(1, ZoneMainTheater, unit("Target B", 1, 3, ability.Keywords{}))
	s.asks = map[PlayerID][]Decision{}
	s.g.choosers[0] = func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		if d.Kind == DecideTarget {
			for i, o := range d.Options {
				if o.Ref == b.ID {
					return Answer{Picks: []int{i}}
				}
			}
			s.t.Errorf("B is not among the target options: %v", d.Options)
			return Answer{Timeout: true}
		}
		return Answer{Picks: []int{0, 3}}
	}
	s.do(enactAction(man))
	ti, li := -1, -1
	for i, d := range s.asked(0) {
		if d.Kind == DecideTarget && ti < 0 {
			ti = i
		}
		if d.Kind == DecideLook && li < 0 {
			li = i
		}
	}
	if ti < 0 || li < 0 || ti > li {
		t.Errorf("the target is asked before the look (positions target %d, look %d): it is chosen on placement (FR-TGT-001)", ti, li)
	}
	if !lpInHand(s, insts[0]) || !lpInDiscard(s, insts[1]) {
		t.Errorf("U is in hand and M in the discard pile (FR-MOD-001 4)")
	}
	s.wantDamage(b, 2)
	s.wantDamage(a, 0)
}

func TestFR_TGT_003_IfDiscardedTargetGoneTheLookStillResolves(t *testing.T) {
	// Covers: FR-TGT-003, FR-TGT-001
	s, insts, man, target := ifdScene(t, []*Card{ifdUnit("U"), ltOther("M")}, ifdLook, ifdGate(ifdManeuverGate))
	s.atPlace(func(e Event) bool { return e.Card == "Gated Look" }, func() { s.g.removeFromBattlefield(target) })
	s.script(0, Answer{Picks: []int{0, 3}})
	s.do(enactAction(man))
	if s.alive(target) {
		t.Fatalf("setup: the target should have left the battlefield at the Maneuver's placement")
	}
	if n := len(ltLooks(s)); n != 1 {
		t.Errorf("the look is not a targeted clause, so it is still asked once, got %d (FR-TGT-003)", n)
	}
	if !lpInHand(s, insts[0]) || !lpInDiscard(s, insts[1]) {
		t.Errorf("the look is carried out: U in hand, M in the discard pile (FR-TGT-003)")
	}
	if n := len(effectEvents(s.g, 0, EventDamage)); n != 0 {
		t.Errorf("the gated damage's only target is gone, so it fizzles: %d damage events, want 0 (FR-TGT-003)", n)
	}
}

func TestFR_MOD_001_IfDiscardedReadsOnlyTheLookJustBeforeIt(t *testing.T) {
	// Covers: FR-MOD-001
	s, insts, man, target := ifdScene(t,
		[]*Card{ltOther("M"), ifdUnit("U"), ifdUnit("U2"), ifdUnit("U3")},
		ifdLook, ifdLook, ifdGate(ifdManeuverGate))
	// First look: M into the discard pile (1), U into hand (2). Second: U2 into hand (0), U3 into the discard pile (3).
	s.script(0, Answer{Picks: []int{1, 2}}, Answer{Picks: []int{0, 3}})
	s.do(enactAction(man))
	if !lpInDiscard(s, insts[0]) || !lpInHand(s, insts[1]) || !lpInHand(s, insts[2]) || !lpInDiscard(s, insts[3]) {
		t.Errorf("M and U3 are in the discard pile, U and U2 in hand (FR-MOD-001 4)")
	}
	s.wantDamage(target, 0)
}

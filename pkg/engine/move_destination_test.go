package engine

import (
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0349 (SVY-R62, FR-TGT-001, FR-ZON-002, FR-MOD-001 sec. 6): when an
// effect moves a unit to "the Main Theater or Reserves", the zone is chosen on
// placement, after the targets, both zones are always offered with Reserves
// first, and a timeout or an invalid answer takes Reserves. A unit already in
// the chosen zone does not move. Cards are synthetic.
//
// This file does not compile until ability.Step has ChooseTo; that is expected
// until T-0349 is implemented.

// mdChosenMove is "move the chosen unit to the zone its controller chooses".
func mdChosenMove() ability.Step {
	return ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, Target: 0, ChooseTo: true}
}

// mdEffect is "choose an allied unit; move it to the Main Theater or Reserves".
func mdEffect() ability.Effect {
	return ability.Effect{
		Targets: []ability.Target{{Filter: mzAlliedUnits}},
		Steps:   []ability.Step{mdChosenMove()},
	}
}

// mdChooser installs a recording chooser for seat p: each DecideTarget takes the
// option whose Ref is the next of targets, each DecideZone takes the next of
// zones, and any other decision times out. It returns the decisions asked.
func (s *scene) mdChooser(p PlayerID, targets []int, zones []Answer) *[]Decision {
	asked := &[]Decision{}
	ti, zi := 0, 0
	s.g.choosers[p] = func(_ *Game, d Decision) Answer {
		*asked = append(*asked, d)
		switch d.Kind {
		case DecideTarget:
			if ti >= len(targets) {
				s.t.Errorf("asked a target past the script: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			ti++
			for i, o := range d.Options {
				if o.Ref == targets[ti-1] {
					return Answer{Picks: []int{i}}
				}
			}
			s.t.Errorf("target %d is not offered: %q", targets[ti-1], d.Prompt)
			return Answer{Timeout: true}
		case DecideZone:
			if zi >= len(zones) {
				s.t.Errorf("asked a zone past the script: %q", d.Prompt)
				return Answer{Timeout: true}
			}
			zi++
			return zones[zi-1]
		}
		return Answer{Timeout: true}
	}
	return asked
}

// mdPair puts allied unit A in Reserves and allied unit B in the Main Theater.
func mdPair(s *scene, mk func(string) *Card) (a, b *Asset) {
	a = s.put(0, ZoneReserves, mk("A"))
	b = s.put(0, ZoneMainTheater, mk("B"))
	return a, b
}

func mdPlain(name string) *Card { return unit(name, 1, 5, ability.Keywords{}) }

var (
	mdReserves = Answer{Picks: []int{0}}
	mdMain     = Answer{Picks: []int{1}}
)

func TestFR_TGT_001_MoveDestinationIsAskedOnPlacementAfterTheTarget(t *testing.T) {
	// Covers: SVY-R62, FR-TGT-001
	for _, c := range []struct {
		name   string
		pickA  bool
		answer Answer
	}{{"A in Reserves", true, mdMain}, {"B in the Main Theater", false, mdReserves}} {
		t.Run(c.name, func(t *testing.T) {
			s := newScene(t)
			a, b := mdPair(s, mdPlain)
			pick := b.ID
			if c.pickA {
				pick = a.ID
			}
			asked := s.mdChooser(0, []int{pick}, []Answer{c.answer})
			s.enactFree(mdEffect())
			kinds := kindsOf(*asked)
			if len(kinds) != 2 || kinds[0] != DecideTarget || kinds[1] != DecideZone {
				t.Fatalf("on placement player 0 is asked the target, then the zone: %v (SVY-R62, FR-TGT-001)", kinds)
			}
			opts := (*asked)[1].Options
			if len(opts) != 2 || !strings.Contains(strings.ToLower(opts[0].Label), "reserves") ||
				!strings.Contains(strings.ToLower(opts[1].Label), "main") {
				t.Errorf("both zones are offered, Reserves first then the Main Theater, whatever the target: %v (SVY-R62)", opts)
			}
		})
	}
}

func TestFR_ZON_002_ChosenDestinationMovesTheUnit(t *testing.T) {
	// Covers: SVY-R62, FR-ZON-002
	t.Run("Reserves to the Main Theater", func(t *testing.T) {
		s := newScene(t)
		a, _ := mdPair(s, mdPlain)
		s.mdChooser(0, []int{a.ID}, []Answer{mdMain})
		s.enactFree(mdEffect())
		if got := s.g.Asset(a.ID); got == nil || got.Zone != ZoneMainTheater || got.Controller != 0 {
			t.Errorf("A moves to player 0's Main Theater (SVY-R62, FR-ZON-002): %v", got)
		}
		if n := len(eventsOfKind(s.g.Log, "move")); n != 1 {
			t.Errorf("one move event is logged: %d (FR-ZON-002)", n)
		}
	})
	t.Run("Main Theater to Reserves", func(t *testing.T) {
		s := newScene(t)
		_, b := mdPair(s, mdPlain)
		s.mdChooser(0, []int{b.ID}, []Answer{mdReserves})
		s.enactFree(mdEffect())
		if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
			t.Errorf("B moves to player 0's Reserves (SVY-R62, FR-ZON-002): %v", got)
		}
		if n := len(eventsOfKind(s.g.Log, "move")); n != 1 {
			t.Errorf("one move event is logged: %d (FR-ZON-002)", n)
		}
	})
}

func TestFR_ZON_002_ChoosingTheUnitsOwnZoneMovesNothing(t *testing.T) {
	// Covers: SVY-R62
	t.Run("Reserves chosen for a unit in Reserves", func(t *testing.T) {
		s := newScene(t)
		a, _ := mdPair(s, moveWatcher)
		s.mdChooser(0, []int{a.ID}, []Answer{mdReserves})
		s.enactFree(mdEffect())
		if got := s.g.Asset(a.ID); got == nil || got.Zone != ZoneReserves {
			t.Errorf("A stays in Reserves (SVY-R62): %v", got)
		}
		if n := len(eventsOfKind(s.g.Log, "move")); n != 0 {
			t.Errorf("no move event is logged for a unit already there: %d (SVY-R62)", n)
		}
		s.wantScratches(0, 0, "a unit already in the chosen zone does not move, so its move trigger does not fire (SVY-R62)")
	})
	t.Run("Main Theater chosen for a unit in the Main Theater", func(t *testing.T) {
		s := newScene(t)
		_, b := mdPair(s, moveWatcher)
		s.mdChooser(0, []int{b.ID}, []Answer{mdMain})
		s.enactFree(mdEffect())
		if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneMainTheater {
			t.Errorf("B stays in the Main Theater (SVY-R62): %v", got)
		}
		if n := len(eventsOfKind(s.g.Log, "move")); n != 0 {
			t.Errorf("no move event is logged for a unit already there: %d (SVY-R62)", n)
		}
		s.wantScratches(0, 0, "a unit already in the chosen zone does not move, so its move trigger does not fire (SVY-R62)")
	})
}

func TestFR_MOD_001_MoveDestinationTimeoutTakesReserves(t *testing.T) {
	// Covers: SVY-R62, FR-MOD-001
	for _, c := range []struct {
		name string
		ans  Answer
	}{{"timeout", Answer{Timeout: true}}, {"invalid answer", Answer{Picks: []int{5}}}} {
		t.Run(c.name, func(t *testing.T) {
			s := newScene(t)
			_, b := mdPair(s, mdPlain)
			s.mdChooser(0, []int{b.ID}, []Answer{c.ans})
			s.enactFree(mdEffect())
			if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneReserves || got.Controller != 0 {
				t.Errorf("an unanswered zone question takes Reserves (FR-MOD-001 sec. 6, SVY-R62): %v", got)
			}
		})
	}
}

func TestFR_TGT_001_MoveDestinationIsNotAskedAgainOnResolution(t *testing.T) {
	// Covers: SVY-R62, FR-TGT-001
	s := newScene(t)
	a, _ := mdPair(s, mdPlain)
	asked := s.mdChooser(0, []int{a.ID}, []Answer{mdMain})
	s.enactFree(mdEffect())
	if n := len(*asked); n != 2 {
		t.Errorf("player 0 is asked only the target and the zone, both on placement, and nothing on resolution: %d decisions %v (SVY-R62)", n, kindsOf(*asked))
	}
	if got := s.g.Asset(a.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Errorf("A ends in the Main Theater, the zone chosen on placement: %v (SVY-R62)", got)
	}
	s.wantSettled("a chosen-destination move")
}

func TestFR_TGT_001_EachPlacementChoosesItsOwnDestination(t *testing.T) {
	// Covers: SVY-R62
	s := newScene(t)
	card := startStructure("Waystation", startTrigger(ability.TurnYours, mdEffect()))
	s.put(0, ZoneMainTheater, card)
	s.put(0, ZoneMainTheater, card)
	a, b := mdPair(s, mdPlain)
	s.endTurn()
	s.mdChooser(0, []int{a.ID, b.ID}, []Answer{mdMain, mdReserves})
	s.endTurn()
	if got := s.g.Asset(a.ID); got == nil || got.Zone != ZoneMainTheater {
		t.Errorf("A, chosen by the first trigger with the Main Theater, ends there (SVY-R62): %v", got)
	}
	if got := s.g.Asset(b.ID); got == nil || got.Zone != ZoneReserves {
		t.Errorf("B, chosen by the second trigger with Reserves, ends there; each placement asks its own zone (SVY-R62): %v", got)
	}
	if got := card.Ability.Triggers[0].Effect.Steps[0].To; got != ability.ZoneAny {
		t.Errorf("the card's definition is never written to: To = %v, want ZoneAny (SVY-R62)", got)
	}
	s.wantSettled("two chosen-destination triggers")
}

func TestLoadCards_ChooseToIsReadOnlyOnAMove(t *testing.T) {
	// Covers: SVY-R62
	t.Run("on another op", func(t *testing.T) {
		wantLoadError(t, shapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{
			{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, ChooseTo: true},
		}}}), "Test Unit", "Step.ChooseTo")
	})
	t.Run("with To set", func(t *testing.T) {
		wantLoadError(t, shapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{
			{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, To: ability.ZoneReserves, ChooseTo: true},
		}}}), "Test Unit", "Step.ChooseTo")
	})
	t.Run("on a move with To unset loads", func(t *testing.T) {
		mustLoad(t, shapeDef(ability.Def{
			Effect: ability.Effect{
				Targets: []ability.Target{{Filter: mzAlliedUnits}},
				Steps:   []ability.Step{mdChosenMove()},
			},
		}))
	})
}

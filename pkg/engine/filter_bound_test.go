package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0343 (FR-TGT-001, FR-TGT-003, FR-MNV-001): a filter's stat bound
// computed whenever the filter is checked, here the total Requisition yield of
// the structures the ability's controller controls (Consuming Earth's shape).
// Cards are synthetic. Player 0 is the active player.

// boundMarker is the name of the Maneuver below, so a recorder can find its placement.
const boundMarker = "Test Earth"

// earthManeuver is a free Maneuver that kills one chosen opposing unit whose
// power is at most the total Requisition yield of the structures its controller controls.
func earthManeuver() *Card {
	return maneuver(boundMarker, 0, 0, ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{
			Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit,
			Stat: ability.StatPower, Bound: ability.BoundRequisitionYield}}},
		Steps: []ability.Step{{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}},
	})
}

// yieldStructure puts a structure with Requisition yield n into the Main Theater for p.
func yieldStructure(s *scene, p PlayerID, name string, n int) *Asset {
	c := structure(name, 0, 9, ability.Keywords{})
	c.ReqYield = n
	return s.put(p, ZoneMainTheater, c)
}

// boundDestroyed reports whether the log from index from holds a destroy event for a.
func boundDestroyed(s *scene, from int, a *Asset) bool {
	for _, e := range s.g.Log[from:] {
		if e.Kind == EventDestroy && (e.Source == a.ID || e.Target == a.ID) {
			return true
		}
	}
	return false
}

func TestFR_TGT_001_YieldBoundOffersUnitsUpToTheTotalYield(t *testing.T) {
	// Covers: FR-TGT-001
	s := newScene(t)
	yieldStructure(s, 0, "Mine Two", 2)
	yieldStructure(s, 0, "Mine Three", 3)
	u4 := s.put(1, ZoneMainTheater, unit("Four", 4, 9, ability.Keywords{}))
	u5 := s.put(1, ZoneMainTheater, unit("Five", 5, 9, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Six", 6, 9, ability.Keywords{}))
	u1 := s.put(1, ZoneReserves, unit("One", 1, 9, ability.Keywords{}))
	s.put(1, ZoneMainTheater, structure("Their Wall", 0, 9, ability.Keywords{}))
	inst := s.give(0, earthManeuver())
	d := enactAsk(t, s, inst, Answer{Picks: []int{0}})
	wantOptions(t, d, "total yield 5 offers opposing units of power 5 or less, inclusive (FR-TGT-001)", u1, u4, u5)
	// A fresh scene picks the power 5 unit.
	s2 := newScene(t)
	yieldStructure(s2, 0, "Mine Two", 2)
	yieldStructure(s2, 0, "Mine Three", 3)
	v5 := s2.put(1, ZoneMainTheater, unit("Five", 5, 9, ability.Keywords{}))
	v6 := s2.put(1, ZoneMainTheater, unit("Six", 6, 9, ability.Keywords{}))
	inst2 := s2.give(0, earthManeuver())
	chooseAsset(s2, v5)
	s2.do(enactAction(inst2))
	if s2.alive(v5) {
		t.Errorf("the chosen power 5 unit is killed (FR-TGT-001)")
	}
	if !s2.alive(v6) {
		t.Errorf("the power 6 unit was not chosen and stays (FR-TGT-001)")
	}
}

func TestFR_TGT_001_YieldBoundCountsOnlyTheStructuresYouControl(t *testing.T) {
	// Covers: FR-TGT-001
	s := newScene(t)
	exhausted(yieldStructure(s, 0, "Tired Wall", 2))
	yieldStructure(s, 0, "Ready Wall", 1)
	s.put(0, ZoneMainTheater, unit("My Unit A", 1, 5, ability.Keywords{}))
	s.put(0, ZoneReserves, unit("My Unit B", 1, 5, ability.Keywords{}))
	// A structure player 1 owns but player 0 controls (as a control change leaves it).
	taken := yieldStructure(s, 1, "Taken Wall", 1)
	taken.Controller = 0
	yieldStructure(s, 1, "Their Wall", 4)
	u3 := s.put(1, ZoneMainTheater, unit("Three", 3, 9, ability.Keywords{}))
	u4 := s.put(1, ZoneMainTheater, unit("Four", 4, 9, ability.Keywords{}))
	s.put(1, ZoneMainTheater, unit("Five", 5, 9, ability.Keywords{}))
	inst := s.give(0, earthManeuver())
	d := enactAsk(t, s, inst, Answer{Picks: []int{0}})
	wantOptions(t, d, "the bound is 4: an exhausted structure and a taken one count, units, the Headquarters and an opposing structure do not (FR-TGT-001)", u3, u4)
}

func TestFR_TGT_001_YieldBoundWithNoStructuresIsZero(t *testing.T) {
	// Covers: FR-TGT-001, FR-MNV-001
	t.Run("a power 0 unit is offered", func(t *testing.T) {
		s := newScene(t)
		u0 := s.put(1, ZoneMainTheater, unit("Zero", 0, 9, ability.Keywords{}))
		u0b := s.put(1, ZoneReserves, unit("Zero B", 0, 9, ability.Keywords{}))
		s.put(1, ZoneMainTheater, unit("One", 1, 9, ability.Keywords{}))
		inst := s.give(0, earthManeuver())
		d := enactAsk(t, s, inst, Answer{Picks: []int{0}})
		wantOptions(t, d, "with no structures the bound is 0 (FR-TGT-001)", u0, u0b)
	})
	t.Run("no legal target means no Enact", func(t *testing.T) {
		s := newScene(t)
		s.put(1, ZoneMainTheater, unit("One", 1, 9, ability.Keywords{}))
		inst := s.give(0, earthManeuver())
		s.reject(enactAction(inst))
		if !inHand(s.g.Players[0], inst) {
			t.Errorf("a Maneuver that can't be enacted stays in hand (FR-MNV-001)")
		}
	})
}

func TestFR_TGT_003_YieldBoundIsReadAgainOnResolution(t *testing.T) {
	// Covers: FR-TGT-003
	cases := []struct {
		name  string
		power int
		dies  bool
	}{
		{"a power 5 target is above the new bound 2 and is skipped", 5, false},
		{"a power 2 target is still within the bound and is killed", 2, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newScene(t)
			yieldStructure(s, 0, "Mine Two", 2)
			lost := yieldStructure(s, 0, "Mine Three", 3)
			target := s.put(1, ZoneMainTheater, unit("Target", c.power, 9, ability.Keywords{}))
			inst := s.give(0, earthManeuver())
			chooseAsset(s, target)
			r := &recorder{}
			r.onEvent = func(e Event) {
				if e.Kind == "place" && e.Card == boundMarker && s.alive(lost) {
					s.g.removeFromBattlefield(lost)
				}
			}
			s.g.obs = r
			from := len(s.g.Log)
			s.do(enactAction(inst))
			if s.alive(lost) {
				t.Fatalf("setup: the yield 3 structure should have left at the Maneuver's placement")
			}
			if got := !s.alive(target); got != c.dies {
				t.Errorf("target killed = %v, want %v (bound read again on resolution, FR-TGT-003)", got, c.dies)
			}
			if got := boundDestroyed(s, from, target); got != c.dies {
				t.Errorf("destroy event for the target = %v, want %v (FR-TGT-003)", got, c.dies)
			}
		})
	}
}

package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0209: the "Dynamic Stats" criterion of FR-TGT-001 (line 375),
// first as "with power N or less". A card in a discard pile is read by its
// printed power (FR-ZON-004: off the battlefield it has only printed
// characteristics); an asset on the battlefield by its effective power
// (Layer 6). Cards are synthetic. Every scene deploys the unit "Source"
// (printed power 1) from player 0's hand (see DeploySource). Wherever a filter
// matches battlefield assets it sets Other, so the Source (power 1, which
// would satisfy "power 3 or less") stays out of the offers.

// paMax3 is "with power 3 or less".
func paMax3(f ability.Filter) ability.Filter {
	f.Stat = ability.StatPower
	f.AtMost = 3
	return f
}

func TestFR_TGT_001_PowerAtMostOffersPileCardsByPrintedPower(t *testing.T) {
	// Covers: FR-ZON-004
	s := NewScene(t)
	mine := s.InDiscard(0, Unit("P2", 2, 1, ability.Keywords{}), Unit("P3", 3, 1, ability.Keywords{}),
		Unit("P4", 4, 1, ability.Keywords{}), Structure("Wall0", 0, 3, ability.Keywords{}))
	s.InDiscard(1, Unit("Theirs1", 1, 1, ability.Keywords{}))
	pile := ability.Target{Filter: paMax3(UnitInDiscard)}
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{pile}, TargetStep(ability.OpReturnToHand, 0)))
	d := TargetAsk(t, s)
	want := InstIDs(mine[0], mine[1])
	if got := Refs(d); !slices.Equal(SortedCopy(got), SortedCopy(want)) {
		t.Errorf("'power 3 or less' offers exactly your unit cards of printed power 2 and 3 (inclusive bound; kind and allegiance still apply): got %v, want %v (FR-TGT-001, FR-ZON-004)", got, want)
	}
}

func TestFR_TGT_001_PowerAtMostReadsEffectivePowerOnTheBattlefield(t *testing.T) {
	// Covers: FR-TGT-001, FR-LAY-001
	s := NewScene(t)
	p2 := s.Put(1, ZoneMainTheater, Unit("P2", 2, 5, ability.Keywords{}))
	p3 := s.Put(1, ZoneMainTheater, Unit("P3", 3, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("P4", 4, 5, ability.Keywords{}))
	up := s.Put(1, ZoneMainTheater, Unit("P3plus1", 3, 5, ability.Keywords{}))
	up.Modifiers = []Modifier{{Layer: 5, Power: 1}} // effective 4
	down := s.Put(1, ZoneMainTheater, Unit("P4minus2", 4, 5, ability.Keywords{}))
	down.Modifiers = []Modifier{{Layer: 5, Power: -2}} // effective 2
	slot := ability.Target{Filter: paMax3(ability.Filter{Kinds: ability.KindUnit, Other: true})}
	s.Script(0, Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{slot}, ArmorStep(1, 0)))
	d := TargetAsk(t, s)
	want := Ids(p2, p3, down)
	if got := Refs(d); !slices.Equal(SortedCopy(got), SortedCopy(want)) {
		t.Errorf("'unit with power 3 or less' offers by effective power: printed 2, printed 3 and the unit lowered to 2; not the one raised to 4 nor printed 4: got %v, want %v (FR-TGT-001 line 375, Layer 6)", got, want)
	}
}

func TestFR_TGT_003_PowerAtMostTargetCheckedAgainOnResolution(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	a := s.Put(1, ZoneMainTheater, Unit("A", 3, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("B", 1, 5, ability.Keywords{}))
	slot := ability.Target{Filter: paMax3(ability.Filter{Kinds: ability.KindUnit, Other: true})}
	// The chooser picks A, then A gains +1 power (effective 4) before the
	// effect resolves.
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if o.Ref == a.ID {
				a.Modifiers = []Modifier{{Layer: 5, Power: 1}}
				return Answer{Picks: []int{i}}
			}
		}
		s.T.Errorf("A (power 3) is a legal target on placement: %+v", d.Options)
		return Answer{Timeout: true}
	})
	s.DeploySource(DeployTriggerWith(false, []ability.Target{slot}, ArmorStep(1, 0)))
	if len(s.Asked(0)) == 0 {
		t.Fatalf("precondition: the target was chosen on placement")
	}
	if a.Armor != 0 {
		t.Errorf("a chosen unit that no longer has power 3 or less when the effect resolves is an illegal target and gains no armor: Armor %d, want 0 (FR-TGT-003 second check)", a.Armor)
	}
}

func TestFR_TGT_001_PowerAtMostAllStepReadsEffectivePower(t *testing.T) {
	// Covers: FR-TGT-002, FR-LAY-001
	s := NewScene(t)
	allyLow := s.Put(0, ZoneMainTheater, Unit("AllyLow", 2, 5, ability.Keywords{}))
	allyHigh := s.Put(0, ZoneMainTheater, Unit("AllyHigh", 5, 5, ability.Keywords{}))
	allyDown := s.Put(0, ZoneMainTheater, Unit("AllyDown", 4, 5, ability.Keywords{}))
	allyDown.Modifiers = []Modifier{{Layer: 5, Power: -1}} // effective 3
	foeEdge := s.Put(1, ZoneMainTheater, Unit("FoeEdge", 3, 5, ability.Keywords{}))
	foeUp := s.Put(1, ZoneMainTheater, Unit("FoeUp", 3, 5, ability.Keywords{}))
	foeUp.Modifiers = []Modifier{{Layer: 5, Power: 1}} // effective 4
	foeDown := s.Put(1, ZoneMainTheater, Unit("FoeDown", 5, 5, ability.Keywords{}))
	foeDown.Modifiers = []Modifier{{Layer: 5, Power: -3}} // effective 2
	f := paMax3(ability.Filter{Kinds: ability.KindUnit, Other: true})
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, nil, AllStep(ability.OpAddArmor, 1, f)))
	for _, a := range []*Asset{allyLow, allyDown, foeEdge, foeDown} {
		if a.Armor != 1 {
			t.Errorf("%s has effective power 3 or less and gains 1 armor: Armor %d (FR-TGT-001 line 375)", a, a.Armor)
		}
	}
	for _, a := range []*Asset{allyHigh, foeUp} {
		if a.Armor != 0 {
			t.Errorf("%s has effective power above 3 and gains no armor: Armor %d (FR-TGT-001 line 375)", a, a.Armor)
		}
	}
}

func TestFR_TGT_001_PowerAtMostPilePickReadsPrintedPower(t *testing.T) {
	// Covers: SVY-R3, FR-ZON-004
	s := NewScene(t)
	mine := s.InDiscard(0, Unit("P2", 2, 1, ability.Keywords{}), Unit("P3", 3, 1, ability.Keywords{}),
		Unit("P4", 4, 1, ability.Keywords{}), Structure("Wall1", 1, 3, ability.Keywords{}))
	s.InDiscard(1, Unit("Theirs1", 1, 1, ability.Keywords{}))
	s.ScriptPicks(Answer{Picks: []int{0}})
	s.DeploySource(DeployTriggerWith(false, nil, PickStep(ability.OpReturnToHand, paMax3(UnitInDiscard), 0)))
	asks := AskedKind(s, 0, DecidePick)
	if len(asks) != 1 {
		t.Fatalf("two cards match, so one pick question: got %d", len(asks))
	}
	want := InstIDs(mine[0], mine[1])
	if got := Refs(asks[0]); !slices.Equal(SortedCopy(got), SortedCopy(want)) {
		t.Errorf("the pick offers exactly your unit cards of printed power 3 or less: got %v, want %v (SVY-R3, FR-ZON-004)", got, want)
	}
}

func TestFR_TGT_001_NoStatCriterionIgnoresAtMost(t *testing.T) {
	// Covers: FR-TGT-001
	s := NewScene(t)
	card := s.InDiscard(0, Unit("Big Card", 5, 1, ability.Keywords{}))[0]
	big := s.Put(1, ZoneMainTheater, Unit("Big", 5, 5, ability.Keywords{}))
	pile := ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard, AtMost: 0}}
	field := ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit, AtMost: 0}}
	s.Script(0)
	s.DeploySource(DeployTriggerWith(false, []ability.Target{pile, field},
		TargetStep(ability.OpReturnToHand, 0), ArmorStep(1, 1)))
	if !InHand(s.G.Players[0], card) {
		t.Errorf("with no stat set, AtMost means nothing: the power 5 unit card in the pile is a legal target (FR-TGT-001)")
	}
	if big.Armor != 1 {
		t.Errorf("with no stat set, AtMost means nothing: the power 5 unit on the battlefield is a legal target: Armor %d, want 1 (FR-TGT-001)", big.Armor)
	}
}

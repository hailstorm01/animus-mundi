package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for chosen targets on triggered abilities (T-0017): conjunction
// filters (FR-TGT-001), two-stage verification (FR-TGT-003), Ward
// (FR-KWD-002h), non-combat damage mitigation (FR-REP-004) and cascading
// triggers (FR-TRG-004). Cards here are synthetic, except the Saboteur: a unit
// deploys from hand into Reserves and its deploy trigger deals damage to chosen
// entities.
// Choices are observed through the scripted chooser's recorded Decisions.
// Scene.PutScratch(p) is a requested helper (see the task's Helpers Needed).

// --- FR-TGT-001: conjunction filtering ---

func TestFR_TGT_001_OptionsAreExactlyTheEntitiesMeetingEveryCriterion(t *testing.T) {
	const (
		allied   = ability.AllegianceAllied
		opposing = ability.AllegianceOpposing
		anyone   = ability.AllegianceAny
		unitK    = ability.KindUnit
		structK  = ability.KindStructure
		hqK      = ability.KindHeadquarters
	)
	type want func(b TargetBoard, src *Asset, s *Scene) []*Asset
	cases := []struct {
		name       string
		a          ability.Allegiance
		k          ability.Kinds
		nonScratch bool
		want       want
	}{
		{"allied unit", allied, unitK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.U0, b.C0, src} }},
		{"opposing unit", opposing, unitK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.U1, b.C1} }},
		{"allied non-Scratch unit", allied, unitK, true, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.U0, src} }},
		{"opposing non-Scratch unit", opposing, unitK, true, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.U1} }},
		{"allied structure", allied, structK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.S0} }},
		{"opposing structure", opposing, structK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{b.S1} }},
		{"allied Headquarters", allied, hqK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{s.G.Players[0].HQ} }},
		{"opposing Headquarters", opposing, hqK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset { return []*Asset{s.G.Players[1].HQ} }},
		{"opposing structure or Headquarters", opposing, structK | hqK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.S1, s.G.Players[1].HQ}
		}},
		{"allied structure or Headquarters", allied, structK | hqK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.S0, s.G.Players[0].HQ}
		}},
		{"opposing asset (no kind set)", opposing, 0, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.U1, b.C1, b.S1, s.G.Players[1].HQ}
		}},
		{"opposing non-Scratch asset", opposing, 0, true, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.U1, b.S1, s.G.Players[1].HQ}
		}},
		{"any unit", anyone, unitK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.U0, b.C0, b.U1, b.C1, src}
		}},
		{"any non-Scratch unit", anyone, unitK, true, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.U0, b.U1, src}
		}},
		{"any structure or Headquarters", anyone, structK | hqK, false, func(b TargetBoard, src *Asset, s *Scene) []*Asset {
			return []*Asset{b.S0, b.S1, s.G.Players[0].HQ, s.G.Players[1].HQ}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			b := s.TargetBoard()
			single := len(tc.want(b, nil, s)) == 1
			if single {
				s.Script(0)
			} else {
				s.Script(0, Answer{Picks: []int{0}})
			}
			src := s.DeployTargeter(0, []ability.Target{Tgt(tc.a, tc.k, tc.nonScratch)}, DmgTo(1, 0))
			want := tc.want(b, src, s)
			if single {
				if n := len(s.Asked(0)); n != 0 {
					t.Fatalf("%s: one legal target is chosen without a question (FR-MOD-001): asked %d times", tc.name, n)
				}
				s.WantDamage(want[0], 1)
				if got := TotalDamage(s.G); got != 1 {
					t.Errorf("%s: exactly the sole legal target takes the damage: total damage %d, want 1", tc.name, got)
				}
				return
			}
			asked := s.Asked(0)
			if len(asked) != 1 {
				t.Fatalf("%s: one chosen target is one question to the trigger's controller: asked %d times", tc.name, len(asked))
			}
			d := asked[0]
			if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
				t.Errorf("%s: the question is a mandatory single DecideTarget for player 0: %+v", tc.name, d)
			}
			if got, w := SortedCopy(Refs(d)), SortedCopy(Ids(want...)); !reflect.DeepEqual(got, w) {
				t.Errorf("%s: options are exactly the entities meeting every criterion (FR-TGT-001): got %v, want %v", tc.name, got, w)
			}
		})
	}
}

func TestFR_TGT_001_AllegianceIsRelativeToTheTriggersController(t *testing.T) {
	s := NewScene(t)
	s.EndTurn() // player 1 is active
	u0 := s.Put(0, ZoneMainTheater, Unit("P0 Unit A", 1, 5, ability.Keywords{}))
	u0b := s.Put(0, ZoneMainTheater, Unit("P0 Unit B", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("P1 Unit", 1, 5, ability.Keywords{}))
	s.Script(1, Answer{Picks: []int{0}})
	s.Script(0)
	s.DeployTargeter(1, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(1, 0))
	asked := s.Asked(1)
	if len(asked) != 1 || asked[0].Player != 1 {
		t.Fatalf("the deploying player (1) chooses: %+v", asked)
	}
	if got, w := SortedCopy(Refs(asked[0])), SortedCopy(Ids(u0, u0b)); !reflect.DeepEqual(got, w) {
		t.Errorf("for player 1, opposing units are player 0's: got %v, want %v (FR-TGT-001)", got, w)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the other player is not asked: %d", n)
	}
}

// --- FR-KWD-002h: Ward ---

func TestFR_KWD_002h_OpposingWardUnitIsNotAnOption(t *testing.T) {
	s := NewScene(t)
	plain := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 5, ability.Keywords{}))
	plain2 := s.Put(1, ZoneMainTheater, Unit("Plain 2", 1, 5, ability.Keywords{}))
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0, Answer{Picks: []int{0}})
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("two non-Warded options are asked once: %d", len(asked))
	}
	if got, w := SortedCopy(Refs(asked[0])), SortedCopy(Ids(plain, plain2)); !reflect.DeepEqual(got, w) {
		t.Errorf("an opposing Ward unit cannot be chosen by a triggered ability (FR-KWD-002h): got %v, want %v", got, w)
	}
	s.WantDamage(ward, 0)
}

func TestFR_KWD_002h_AlliedWardUnitIsAnOption(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 5, ability.Keywords{Ward: true}))
	plain := s.Put(0, ZoneMainTheater, Unit("Plain Ally", 1, 5, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{0}})
	src := s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceAllied, ability.KindUnit, true)}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("three allied options are asked once: %d", len(asked))
	}
	if got, w := SortedCopy(Refs(asked[0])), SortedCopy(Ids(ward, plain, src)); !reflect.DeepEqual(got, w) {
		t.Errorf("Ward restricts only opponents, so the controller's own Ward unit is an option (FR-KWD-002h): got %v, want %v", got, w)
	}
}

func TestFR_KWD_002h_OnlyWardedTargetMeansNoLegalTarget(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	src := s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(2, 0))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal option means no question: asked %d times", n)
	}
	s.WantDamage(ward, 0)
	if !s.Alive(src) {
		t.Errorf("the source still deploys when its trigger has no legal target (FR-TGT-003)")
	}
}

// --- FR-MOD-001 fast path and fallback, applied to targets ---

func TestFR_TGT_001_SingleLegalTargetIsNotAskedAndTakesTheDamage(t *testing.T) {
	s := NewScene(t)
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(2, 0))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single legal option is chosen without a question (FR-MOD-001 sec. 1): asked %d times", n)
	}
	s.WantDamage(victim, 2)
}

func TestFR_TGT_001_TimeoutOnTwoOptionsDamagesExactlyOneOfThem(t *testing.T) {
	s := NewScene(t)
	a := s.Put(1, ZoneMainTheater, Unit("Victim A", 1, 5, ability.Keywords{}))
	b := s.Put(1, ZoneMainTheater, Unit("Victim B", 1, 5, ability.Keywords{}))
	s.Script(0, Answer{Timeout: true})
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(2, 0))
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("two options are asked once: %d", n)
	}
	if (a.Damage == 2) == (b.Damage == 2) || a.Damage+b.Damage != 2 {
		t.Errorf("a timeout picks the first legal target in fixed order (FR-MOD-001 sec. 6, SVY-R16): damage A=%d B=%d, want exactly one with 2", a.Damage, b.Damage)
	}
}

// --- FR-REP-004: non-combat damage ---

func TestFR_KWD_002b_ResistantReducesTargetedDamage(t *testing.T) {
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Resistant", 1, 5, ability.Keywords{Resistant: 1}))
	s.Script(0)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
	s.WantDamage(v, 2)
}

func TestFR_KWD_002k_ArmorAbsorbsTargetedDamageOneForOne(t *testing.T) {
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Armored", 1, 5, ability.Keywords{Armor: 2}))
	s.Script(0)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
	s.WantDamage(v, 1)
	if v.Armor != 0 {
		t.Errorf("Armor 2 absorbs 2 of 3 damage and is consumed: Armor = %d, want 0 (FR-KWD-002k)", v.Armor)
	}
}

func TestFR_KWD_002c_StalwartDoesNotReduceNonCombatDamage(t *testing.T) {
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Stalwart", 1, 5, ability.Keywords{Stalwart: true}))
	s.Script(0)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(3, 0))
	s.WantDamage(v, 3)
}

func TestFR_TGT_001_LethalDamageKillsAtThatItemsSweep(t *testing.T) {
	s := NewScene(t)
	v := s.Put(1, ZoneMainTheater, Unit("Doomed", 1, 1, ability.Keywords{}))
	inst := v.Inst
	s.Script(0)
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(1, 0))
	if s.Alive(v) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("a unit taking lethal damage from the ability is destroyed into its owner's Discard (FR-ZON-002)")
	}
}

func TestFR_TGT_001_DamageToHeadquartersToZeroLosesTheMatchAtThatSweep(t *testing.T) {
	s := NewScene(t)
	p0 := s.G.Players[0]
	s.G.Players[1].HQ.Damage = 19
	cards := s.OnTop(0, Vanilla("A")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	// Printed 1 (the damage) resolves first; printed 0 (Scratch) is beneath it.
	c := TrigUnit("Source",
		DeployTrigger(ScratchN(1)),
		TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindHeadquarters, false)}, DmgTo(1, 0)))
	s.DeployFromHand(0, c)
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("an opposing HQ at 0 Current Health loses at the sweep after the item (FR-LAY-002, FR-CBT-003): outcome %+v", s.G.Outcome)
	}
	if Scratched(p0, cards[0]) {
		t.Errorf("the match ended at the damage trigger's sweep, so the trigger beneath it never resolved")
	}
}

// --- two targets in one effect ---

func TestFR_TGT_001_TwoSlotsAskInSlotOrderAndEachStepHitsItsOwnSlot(t *testing.T) {
	s := NewScene(t)
	u1a := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	u1b := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	s0a := s.Put(0, ZoneMainTheater, Structure("Ally Struct A", 0, 5, ability.Keywords{}))
	s0b := s.Put(0, ZoneMainTheater, Structure("Ally Struct B", 0, 5, ability.Keywords{}))
	s.Script(0, Answer{Picks: []int{1}}, Answer{Picks: []int{0}})
	// The steps are printed in the reverse of slot order.
	s.DeployTargeter(0, []ability.Target{
		Tgt(ability.AllegianceOpposing, ability.KindUnit, true),
		Tgt(ability.AllegianceAllied, ability.KindStructure, false),
	}, DmgTo(1, 1), DmgTo(2, 0))
	asked := s.Asked(0)
	if len(asked) != 2 {
		t.Fatalf("two chosen targets are two questions: asked %d times", len(asked))
	}
	if got, w := SortedCopy(Refs(asked[0])), SortedCopy(Ids(u1a, u1b)); !reflect.DeepEqual(got, w) {
		t.Errorf("the first question is slot 0 (opposing non-Scratch unit): got %v, want %v", got, w)
	}
	if got, w := SortedCopy(Refs(asked[1])), SortedCopy(Ids(s0a, s0b)); !reflect.DeepEqual(got, w) {
		t.Errorf("the second question is slot 1 (allied structure): got %v, want %v", got, w)
	}
	hit0 := s.G.Asset(asked[0].Options[1].Ref)
	hit1 := s.G.Asset(asked[1].Options[0].Ref)
	s.WantDamage(hit0, 2)
	s.WantDamage(hit1, 1)
	if got := TotalDamage(s.G); got != 3 {
		t.Errorf("only the two chosen entities take damage: total %d, want 3", got)
	}
}

// --- FR-TGT-003: no legal target ---

func TestFR_TGT_003_NoLegalTargetAsksNothingDamagesNothingAndDeploys(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A")...)
	s.Script(0)
	c := TrigUnit("Source", TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(2, 0), DrawN(1)))
	s.DeployFromHand(0, c)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal target means no question: asked %d times", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("the targeted clause does nothing: total damage %d (FR-TGT-003)", got)
	}
	if !InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the non-targeted Draw clause of the same effect still resolves (FR-TGT-003)")
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("the deployed unit stays on the battlefield (FR-TGT-003)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after resolution: %d items", len(s.G.Stack))
	}
}

// FR-TGT-003 "Deployment Triggers Without Legal Targets" names Saboteur: with
// no opposing non-Scratch unit, the opposing clause does nothing, the Saboteur
// still deploys, and the allied clause still resolves (on the only allied
// unit, the Saboteur itself, chosen without a question).
// Covers: FR-TGT-001, FR-MOD-001
func TestFR_TGT_003_SaboteurWithNoOpposingNonScratchUnitStillDeploysAndAlliedClauseResolves(t *testing.T) {
	s := NewScene(t)
	sc := s.PutScratch(1) // an opposing Scratch Company is not a legal target of the opposing clause
	s.Script(0)
	c := DeployPath(s, "Saboteur", 3)
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("Saboteur still enters the battlefield (FR-TGT-003)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal opposing target and one legal allied target: no question (FR-MOD-001), asked %d times", n)
	}
	s.WantDamage(a, 1)
	s.WantDamage(sc, 0)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("only the allied clause resolves: total damage %d, want 1 (FR-TGT-003)", got)
	}
}

// --- FR-TGT-003: second verification at resolution ---

func TestFR_TGT_003_TargetGoneAtResolutionTakesNoDamageButOtherStepsRun(t *testing.T) {
	s := NewScene(t)
	p0 := s.G.Players[0]
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 1, ability.Keywords{}))
	inst := victim.Inst
	hand := len(p0.Hand)
	s.OnTop(0, Vanilla("A", "B")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	hit := TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(1, 0), DrawN(1))
	s.DeployFromHand(0, TrigUnit("Source", hit, hit))
	if n := len(s.Asked(0)); n != 1 {
		t.Errorf("only the order question is asked, both targets being forced: %d questions", n)
	}
	if s.Alive(victim) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Fatalf("the first trigger to resolve kills the 1-health unit at its sweep")
	}
	if got := len(p0.Hand) - hand; got != 2 {
		t.Errorf("the second trigger's damage step does nothing but its Draw still happens: drew %d, want 2 (FR-TGT-003)", got)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing else takes the second trigger's damage: total %d", got)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("both triggers resolved: %d items left", len(s.G.Stack))
	}
}

func TestFR_TGT_003_PartialInvalidationResolvesForTheRemainingLegalTarget(t *testing.T) {
	s := NewScene(t)
	p0 := s.G.Players[0]
	victim := s.Put(1, ZoneMainTheater, Unit("Victim", 1, 1, ability.Keywords{}))
	wall := s.Put(1, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	hand := len(p0.Hand)
	s.OnTop(0, Vanilla("A")...)
	s.Script(0, Answer{Picks: []int{0, 1}})
	// Printed 0 is the two-slot composite; printed 1 resolves first and kills
	// the unit chosen for the composite's slot 0.
	composite := TargetTrigger([]ability.Target{
		Tgt(ability.AllegianceOpposing, ability.KindUnit, true),
		Tgt(ability.AllegianceOpposing, ability.KindStructure, false),
	}, DmgTo(1, 0), DmgTo(2, 1), DrawN(1))
	killer := TargetTrigger([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(1, 0))
	s.DeployFromHand(0, TrigUnit("Source", composite, killer))
	if s.Alive(victim) {
		t.Fatalf("precondition: the killer trigger destroyed the unit before the composite resolved")
	}
	s.WantDamage(wall, 2)
	if got := len(p0.Hand) - hand; got != 1 {
		t.Errorf("the composite's Draw still happens: drew %d, want 1", got)
	}
}

// --- FR-TRG-004: deep cascade ---

func TestFR_TRG_004_DeathTriggerFromTargetedDamageResolvesBeforeTheNextStackItem(t *testing.T) {
	s := NewScene(t)
	p0 := s.G.Players[0]
	victim := s.Put(0, ZoneMainTheater, Mortal("Victim", 1, 1, KilledTrigger(DrawN(1))))
	cards := s.OnTop(0, Vanilla("A", "B")...)
	// Printed [Y, X]; answer [0 1] places Y first and X above it, so X resolves
	// first. X kills the allied victim, whose death trigger Draws; Y Scratches
	// (a Scratch lands apart from the hand, so the two takes are told apart).
	y := DeployTrigger(ScratchN(1))
	x := TargetTrigger([]ability.Target{Tgt(ability.AllegianceAllied, ability.KindUnit, true)}, DmgTo(1, 0))
	s.ScriptRefs(0, []int{0, 1}, victim)
	s.DeployFromHand(0, TrigUnit("Source", y, x))
	if s.Alive(victim) {
		t.Fatalf("precondition: X's lethal damage destroyed the allied unit")
	}
	if !InHand(p0, cards[0]) {
		t.Errorf("the death trigger resolves completely before Y, so its Draw takes the top card (FR-TRG-004)")
	}
	if !Scratched(p0, cards[1]) {
		t.Errorf("Y resolves after the death trigger, so its Scratch takes the second card (FR-TRG-004)")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after the cascade: %d items", len(s.G.Stack))
	}
}

// --- Scratch filter (T-0098): only Scratch Company units ---

func TestFR_TGT_001_ScratchFilterTargetsOnlyScratchCompanies(t *testing.T) {
	// A chosen target with Scratch set (and no allegiance) offers the face-down
	// Scratch Companies of both players and no face-up unit, structure or
	// Headquarters (FR-TGT-001: subtype criteria in a filter).
	s := NewScene(t)
	b := s.TargetBoard()
	s.Script(0, Answer{Picks: []int{0}})
	f := ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchOnly}
	src := s.DeployTargeter(0, []ability.Target{{Filter: f}}, DmgTo(1, 0))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("two Scratch Companies are legal, so the controller is asked once: asked %d times (FR-TGT-001)", len(asked))
	}
	if got, w := SortedCopy(Refs(asked[0])), SortedCopy(Ids(b.C0, b.C1)); !reflect.DeepEqual(got, w) {
		t.Errorf("options are exactly both players' Scratch Companies (FR-TGT-001): got %v, want %v", got, w)
	}
	if s.Alive(b.C0) {
		t.Errorf("the picked Scratch Company takes 1 damage and, as a 1/1, is destroyed (FR-TGT-001)")
	}
	if !s.Alive(b.C1) {
		t.Errorf("the Scratch Company that was not picked is untouched (FR-TGT-001)")
	}
	for _, a := range []*Asset{b.U0, b.U1, b.S0, b.S1, src, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		s.WantDamage(a, 0)
	}
}

func TestFR_TGT_002_FilteredAllScratchHitsOnlyScratchCompanies(t *testing.T) {
	// An "all" damage step with Kinds unit and Scratch damages every Scratch
	// Company, of both players, and no other unit (FR-TGT-002).
	s, b, src, _ := Sweeper(t, 0, AllDamage(1, ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchOnly}))
	if s.Alive(b.C0) || s.Alive(b.C1) {
		t.Errorf("both 1/1 Scratch Companies take 1 damage and are destroyed (FR-TGT-002): ally alive %v, enemy alive %v", s.Alive(b.C0), s.Alive(b.C1))
	}
	for _, a := range []*Asset{b.U0, b.U1, b.S0, b.S1, src, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		s.WantDamage(a, 0)
	}
}

package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for Path cards. Each is written from the card's CSV rules text in
// data/cards/units-and-structures-path.csv and the FRD 01 lines the task cites.
// Cards are the real ones loaded with s.Card and deployed from hand through
// ActDeploy. Targets are chosen by asset (ScriptRefs, never by option index)
// and options are read from the recorded Decisions.

// --- Saboteur ---
// "When this unit deploys, deal 2 damage to chosen opposing non-Scratch unit
// and 1 damage to chosen allied unit."  Unit, 3 Requisition, Reserves, 3/3.

// Control: the unit itself is a 3/3 that enters Reserves.
func TestCard_Saboteur_EntersReservesAsThreeThree(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := DeployPath(s, "Saboteur", 3)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Saboteur is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 3 || p.Health != 3 {
		t.Errorf("Saboteur is a 3/3: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Saboteur costs 3 Requisition: %d left", s.G.Players[0].Req)
	}
}

// Covers: FR-TGT-001
func TestCard_Saboteur_BothClausesHitTheirOwnChosenTarget(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally A", 1, 5, ability.Keywords{}))
	a2 := s.Put(0, ZoneMainTheater, Unit("Ally B", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e2, a1)
	DeployPath(s, "Saboteur", 3)
	s.WantDamage(e2, 2)
	s.WantDamage(a1, 1)
	s.WantDamage(e1, 0)
	s.WantDamage(a2, 0)
	if got := TotalDamage(s.G); got != 3 {
		t.Errorf("2 damage to the chosen opposing unit and 1 to the chosen allied unit, nothing else: total %d, want 3", got)
	}
}

// Covers: FR-TGT-001, FR-MOD-001
func TestCard_Saboteur_AsksOpposingClauseFirstThenAlliedClause(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally A", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e1, a1)
	c := DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 2 {
		t.Fatalf("two chosen targets with several options each are two questions: asked %d times", len(asked))
	}
	for i, d := range asked {
		if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
			t.Errorf("question %d is a mandatory single DecideTarget for the deploying player: %+v", i, d)
		}
	}
	WantOptions(t, asked[0], "first question (opposing non-Scratch unit)", e1, e2)
	WantOptions(t, asked[1], "second question (allied unit, which includes the Saboteur)", a1, AssetOf(s.G, c))
}

// Covers: FR-TGT-001
func TestCard_Saboteur_ScratchCompanyIsNotAnOpposingOptionButIsAnAlliedOne(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	s.PutScratch(1)
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally A", 1, 5, ability.Keywords{}))
	sc0 := s.PutScratch(0)
	s.ScriptRefs(0, nil, e1, sc0)
	c := DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 2 {
		t.Fatalf("asked %d times, want 2", len(asked))
	}
	WantOptions(t, asked[0], "the opposing clause says non-Scratch, so the opposing Scratch Company is excluded", e1, e2)
	WantOptions(t, asked[1], "the allied clause has no Scratch exclusion, so the allied Scratch Company is an option", a1, sc0, AssetOf(s.G, c))
	if s.Alive(sc0) {
		t.Errorf("the chosen allied Scratch Company (a 1/1) takes 1 damage and is destroyed")
	}
}

// Covers: FR-TGT-001
func TestCard_Saboteur_StructuresAndHeadquartersAreNotOptions(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Structure("Enemy Wall", 0, 5, ability.Keywords{}))
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally A", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Structure("Ally Wall", 0, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e1, a1)
	c := DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 2 {
		t.Fatalf("asked %d times, want 2", len(asked))
	}
	WantOptions(t, asked[0], "opposing clause is units only", e1, e2)
	WantOptions(t, asked[1], "allied clause is units only", a1, AssetOf(s.G, c))
}

// The allied clause is "chosen allied unit" with no "other", so the Saboteur,
// already on the battlefield when its trigger is placed, is a legal choice.
// The chooser picks it by matching the option whose asset is the Saboteur.
// Covers: FR-TGT-001
func TestCard_Saboteur_ItselfIsALegalAlliedTarget(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	other := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	sab := s.Card("Saboteur")
	s.Asks = map[PlayerID][]Decision{}
	s.Fx.SetChooser(0, func(g *Game, d Decision) Answer {
		s.Asks[0] = append(s.Asks[0], d)
		for i, o := range d.Options {
			if x := g.Asset(o.Ref); x != nil && x.Inst.Card == sab {
				return Answer{Picks: []int{i}}
			}
		}
		return Answer{Picks: []int{0}}
	})
	inst := s.Give(0, sab)
	s.G.Players[0].Req = 3
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	a := AssetOf(s.G, sab)
	if a == nil {
		t.Fatalf("Saboteur is on the battlefield")
	}
	s.WantDamage(a, 1)
	s.WantDamage(other, 0)
	s.WantDamage(e, 2)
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

// Covers: FR-TGT-003
func TestCard_Saboteur_NoOpposingUnitStillResolvesAlliedClauseOnChosenUnit(t *testing.T) {
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, a1)
	c := DeployPath(s, "Saboteur", 3)
	if AssetOf(s.G, c) == nil {
		t.Fatalf("Saboteur still enters the battlefield (FR-TGT-003)")
	}
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("only the allied clause has choices: asked %d times, want 1", len(asked))
	}
	WantOptions(t, asked[0], "the only question is the allied clause", a1, AssetOf(s.G, c))
	s.WantDamage(a1, 1)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("the opposing clause does nothing: total damage %d, want 1", got)
	}
}

// Covers: FR-KWD-002h, FR-TGT-001
func TestCard_Saboteur_OpposingWardUnitCannotBeChosen(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e1, a1)
	DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) < 1 {
		t.Fatalf("no question asked")
	}
	WantOptions(t, asked[0], "an opposing Ward unit cannot be chosen by a triggered ability (FR-KWD-002h)", e1, e2)
	s.WantDamage(ward, 0)
}

// Covers: FR-KWD-002h, FR-TGT-003
func TestCard_Saboteur_OnlyOpposingUnitHasWardSoOpposingClauseDoesNothing(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	c := DeployPath(s, "Saboteur", 3)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal opposing target and only the Saboteur as allied target: no question, asked %d times", n)
	}
	s.WantDamage(ward, 0)
	a := AssetOf(s.G, c)
	if a == nil {
		t.Fatalf("Saboteur still deploys (FR-TGT-003)")
	}
	s.WantDamage(a, 1)
}

// Covers: FR-KWD-002h
func TestCard_Saboteur_AlliedWardUnitIsAnAlliedOption(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	ward := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, ward)
	c := DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("the single opposing unit is chosen without a question and the allied clause asks: asked %d times, want 1", len(asked))
	}
	WantOptions(t, asked[0], "Ward restricts only opponents, so the controller's Ward unit is an option (FR-KWD-002h)", ward, AssetOf(s.G, c))
	s.WantDamage(ward, 1)
	s.WantDamage(e, 2)
}

// Covers: FR-ZON-002
func TestCard_Saboteur_LethalDamageDestroysBothChosenUnits(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Fragile Enemy", 1, 2, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Other Enemy", 1, 5, ability.Keywords{}))
	a := s.Put(0, ZoneMainTheater, Unit("Fragile Ally", 1, 1, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("Other Ally", 1, 5, ability.Keywords{}))
	eInst, aInst := e.Inst, a.Inst
	s.ScriptRefs(0, nil, e, a)
	DeployPath(s, "Saboteur", 3)
	if s.Alive(e) || !slices.Contains(s.G.Players[1].Discard, eInst) {
		t.Errorf("the 1/2 opposing unit takes 2 and is destroyed into its owner's Discard")
	}
	if s.Alive(a) || !slices.Contains(s.G.Players[0].Discard, aInst) {
		t.Errorf("the 1/1 allied unit takes 1 and is destroyed into its owner's Discard")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after resolution: %d items", len(s.G.Stack))
	}
}

// Covers: FR-MOD-001
func TestCard_Saboteur_SoleOpposingTargetIsNotAsked(t *testing.T) {
	s := NewScene(t)
	s.PutScratch(1)
	e := s.Put(1, ZoneMainTheater, Unit("Only Enemy", 1, 5, ability.Keywords{}))
	a1 := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, a1)
	c := DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("a single legal opposing target is selected automatically (FR-MOD-001 sec. 1) and only the allied clause asks: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "the one question is the allied clause", a1, AssetOf(s.G, c))
	s.WantDamage(e, 2)
	s.WantDamage(a1, 1)
}

// Covers: FR-MOD-001
func TestCard_Saboteur_TimeoutOnOpposingChoiceDamagesExactlyOneLegalUnit(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	sc := s.PutScratch(1)
	s.Script(0, Answer{Timeout: true})
	c := DeployPath(s, "Saboteur", 3)
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("the opposing clause asks once and the allied clause (only the Saboteur) is automatic: asked %d times", n)
	}
	if (e1.Damage == 2) == (e2.Damage == 2) || e1.Damage+e2.Damage != 2 {
		t.Errorf("a timeout picks the first legal target in fixed order (FR-MOD-001 sec. 6, SVY-R16): damage A=%d B=%d, want exactly one with 2", e1.Damage, e2.Damage)
	}
	s.WantDamage(sc, 0)
	s.WantDamage(AssetOf(s.G, c), 1)
}

// --- Chainbreaker Sappers ---
// "When this unit deploys, deal 1 damage to chosen structure or Headquarters."
// Unit, 2 Requisition, Reserves, 3/2.

// Control: the unit itself is a 3/2 that enters Reserves.
func TestCard_ChainbreakerSappers_EntersReservesAsThreeTwo(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}})
	c := deploySappers(s)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Sappers is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 3 || p.Health != 2 {
		t.Errorf("Sappers is a 3/2: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Sappers costs 2 Requisition: %d left", s.G.Players[0].Req)
	}
}

// Covers: FR-TGT-001
func TestCard_ChainbreakerSappers_OptionsAreStructuresAndHeadquartersOfEitherSideOnly(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	s.ScriptRefs(0, nil, b.S1)
	deploySappers(s)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	WantOptions(t, d, "structures and Headquarters of both players; units, Scratch Companies and the Sappers itself are excluded",
		b.S0, b.S1, s.G.Players[0].HQ, s.G.Players[1].HQ)
	s.WantDamage(b.S1, 1)
	if got := TotalDamage(s.G); got != 1 {
		t.Errorf("exactly the chosen entity takes 1 damage: total %d, want 1", got)
	}
}

// Covers: FR-TGT-001
func TestCard_ChainbreakerSappers_CanDamageEachKindOfLegalTarget(t *testing.T) {
	cases := []struct {
		name string
		pick func(s *Scene, b TargetBoard) *Asset
	}{
		{"allied structure", func(s *Scene, b TargetBoard) *Asset { return b.S0 }},
		{"opposing structure", func(s *Scene, b TargetBoard) *Asset { return b.S1 }},
		{"allied Headquarters", func(s *Scene, b TargetBoard) *Asset { return s.G.Players[0].HQ }},
		{"opposing Headquarters", func(s *Scene, b TargetBoard) *Asset { return s.G.Players[1].HQ }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			b := s.TargetBoard()
			want := tc.pick(s, b)
			s.ScriptRefs(0, nil, want)
			deploySappers(s)
			s.WantDamage(want, 1)
			if got := TotalDamage(s.G); got != 1 {
				t.Errorf("only the chosen %s takes the 1 damage: total %d", tc.name, got)
			}
		})
	}
}

// Covers: FR-KWD-002h
func TestCard_ChainbreakerSappers_OpposingWardStructureCannotBeChosenButAlliedCan(t *testing.T) {
	s := NewScene(t)
	wardE := s.Put(1, ZoneMainTheater, Structure("Warded Enemy Wall", 0, 5, ability.Keywords{Ward: true}))
	wall := s.Put(1, ZoneMainTheater, Structure("Enemy Wall", 0, 5, ability.Keywords{}))
	wardA := s.Put(0, ZoneMainTheater, Structure("Warded Ally Wall", 0, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, wall)
	deploySappers(s)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("asked %d times, want 1", len(asked))
	}
	WantOptions(t, asked[0], "Ward removes only the opposing Ward structure (FR-KWD-002h)",
		wall, wardA, s.G.Players[0].HQ, s.G.Players[1].HQ)
	s.WantDamage(wardE, 0)
}

// Covers: FR-ZON-002
func TestCard_ChainbreakerSappers_LethalDamageDestroysAOneHealthStructure(t *testing.T) {
	s := NewScene(t)
	w := s.Put(1, ZoneMainTheater, Structure("Brittle Wall", 0, 1, ability.Keywords{}))
	inst := w.Inst
	s.ScriptRefs(0, nil, w)
	deploySappers(s)
	if s.Alive(w) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("a structure taking lethal damage from the trigger is destroyed into its owner's Discard")
	}
}

// Covers: FR-TGT-001
func TestCard_ChainbreakerSappers_DamagesHeadquartersWithoutEndingTheMatch(t *testing.T) {
	s := NewScene(t)
	hq1 := s.G.Players[1].HQ
	s.ScriptRefs(0, nil, hq1)
	deploySappers(s)
	s.WantDamage(hq1, 1)
	if s.G.Outcome.Over {
		t.Errorf("1 damage to a 20-health Headquarters does not end the match")
	}
}

// Covers: FR-LAY-002, FR-CBT-003
func TestCard_ChainbreakerSappers_DamageToOpposingHeadquartersToZeroWinsTheMatch(t *testing.T) {
	s := NewScene(t)
	s.G.Players[1].HQ.Damage = 19
	s.ScriptRefs(0, nil, s.G.Players[1].HQ)
	deploySappers(s)
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("an opposing HQ at 0 Current Health loses the match: outcome %+v", s.G.Outcome)
	}
}

// With no structures on the board the two Headquarters are the only options.
// Covers: FR-MOD-001
func TestCard_ChainbreakerSappers_TimeoutDamagesExactlyOneLegalTarget(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	deploySappers(s)
	h0, h1 := s.G.Players[0].HQ, s.G.Players[1].HQ
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("two Headquarters are two options: asked %d times, want 1", n)
	}
	if (h0.Damage == 1) == (h1.Damage == 1) || h0.Damage+h1.Damage != 1 {
		t.Errorf("a timeout picks the first legal target in fixed order (FR-MOD-001 sec. 6, SVY-R16): HQ damage %d and %d, want exactly one with 1", h0.Damage, h1.Damage)
	}
}

// With the opposing Headquarters unable to be chosen (Ward) and no structures,
// the allied Headquarters is the sole legal target.
// Covers: FR-MOD-001, FR-KWD-002h
func TestCard_ChainbreakerSappers_SoleLegalTargetIsNotAsked(t *testing.T) {
	s := NewScene(t)
	s.G.Players[1].HQ.Inst.Card.Keywords.Ward = true
	s.Script(0)
	deploySappers(s)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single legal option is chosen without a question (FR-MOD-001 sec. 1): asked %d times", n)
	}
	s.WantDamage(s.G.Players[0].HQ, 1)
	s.WantDamage(s.G.Players[1].HQ, 0)
}

// --- Devilhorn Guerrillas ---
// "When this unit deploys, if it was deployed to the Main Theater, deal 2
// damage to chosen opposing unit."  Unit, 4 Requisition, Main Theater or
// Reserves, 3/5.

// deployGuerrillas gives player 0 the real card with 4 Requisition and declares
// its deploy into zone z. It returns the card; find the asset with AssetOf.
func deployGuerrillas(s *Scene, z Zone) *Card {
	s.T.Helper()
	c := s.Card("Devilhorn Guerrillas")
	inst := s.Give(0, c)
	s.G.Players[0].Req = 4
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: z})
	return c
}

// Control: the unit is a 3/5 that enters the zone it was deployed to.
func TestCard_DevilhornGuerrillas_EntersDeclaredZoneAsThreeFive(t *testing.T) {
	for _, z := range []Zone{ZoneMainTheater, ZoneReserves} {
		s := NewScene(t)
		s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 9, ability.Keywords{}))
		s.Script(0)
		c := deployGuerrillas(s, z)
		a := AssetOf(s.G, c)
		if a == nil || a.Zone != z {
			t.Fatalf("Guerrillas deployed to %s are on the battlefield in %s", z, z)
		}
		if p := a.Printed(); p.Power != 3 || p.Health != 5 {
			t.Errorf("Guerrillas are a 3/5: got %d/%d", p.Power, p.Health)
		}
		if s.G.Players[0].Req != 0 {
			t.Errorf("Guerrillas cost 4 Requisition: %d left", s.G.Players[0].Req)
		}
	}
}

// Covers: FR-TGT-001
func TestCard_DevilhornGuerrillas_MainTheaterOffersOnlyOpposingUnitsAndDeals2(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	e2 := s.Put(1, ZoneReserves, Unit("Reserve Enemy", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e2)
	deployGuerrillas(s, ZoneMainTheater)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one opposing-unit question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "chosen opposing unit: opposing Units only, Scratch Companies included, no Structures or Headquarters, no allied units", b.U1, b.C1, e2)
	s.WantDamage(e2, 2)
	s.WantDamage(b.U1, 0)
	s.WantDamage(b.C1, 0)
}

// The text has no "non-Scratch", so a Scratch Company is a legal target.
func TestCard_DevilhornGuerrillas_ScratchCompanyIsALegalTargetAndDies(t *testing.T) {
	s := NewScene(t)
	sc := s.PutScratch(1)
	inst := sc.Inst
	s.Script(0)
	deployGuerrillas(s, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a Scratch Company is the sole legal target and is selected automatically: asked %d times", n)
	}
	if s.Alive(sc) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("2 damage destroys the 1/1 Scratch Company into its owner's Discard (FR-ZON-002)")
	}
}

// Covers: FR-TRN-003
func TestCard_DevilhornGuerrillas_ReservesAsksNothingAndDamagesNothing(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	s.Script(0)
	c := deployGuerrillas(s, ZoneReserves)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("deployed to Reserves the gate fails and no trigger is placed, so no target is asked: asked %d times (FR-TRN-003)", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("deployed to Reserves, nothing happens: total damage %d, want 0", got)
	}
	s.WantDamage(e1, 0)
	if a := AssetOf(s.G, c); a == nil || a.Zone != ZoneReserves {
		t.Errorf("the unit still deploys to Reserves")
	}
}

// Covers: FR-TRN-003
func TestCard_DevilhornGuerrillas_ReservesWithSoleOpposingUnitDoesNothing(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Only Enemy", 1, 5, ability.Keywords{}))
	s.Script(0)
	deployGuerrillas(s, ZoneReserves)
	s.WantDamage(e, 0)
}

// Covers: FR-TGT-003
func TestCard_DevilhornGuerrillas_NoOpposingUnitStillDeploys(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{}))
	s.Script(0)
	c := deployGuerrillas(s, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal target: no question, asked %d times", n)
	}
	if a := AssetOf(s.G, c); a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the unit still deploys to the Main Theater when the trigger has no legal target (FR-TGT-003)")
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("an opposing Structure and HQ are not units: total damage %d, want 0", got)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty: %d items", len(s.G.Stack))
	}
}

// Covers: FR-KWD-002h, FR-TGT-001
func TestCard_DevilhornGuerrillas_OpposingWardUnitCannotBeChosen(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, e1)
	deployGuerrillas(s, ZoneMainTheater)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "an opposing Ward unit cannot be chosen by a triggered ability (FR-KWD-002h)", e1, e2)
	s.WantDamage(ward, 0)
	s.WantDamage(e1, 2)
}

// Covers: FR-KWD-002h, FR-TGT-003
func TestCard_DevilhornGuerrillas_OnlyOpposingUnitHasWardSoNothingHappens(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	c := deployGuerrillas(s, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal target: no question, asked %d times", n)
	}
	s.WantDamage(ward, 0)
	if AssetOf(s.G, c) == nil {
		t.Errorf("the unit still deploys (FR-TGT-003)")
	}
}

// Covers: FR-MOD-001
func TestCard_DevilhornGuerrillas_SoleOpposingTargetIsNotAsked(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Only Enemy", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{}))
	s.Script(0)
	deployGuerrillas(s, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a single legal target is selected automatically (FR-MOD-001 sec. 1): asked %d times", n)
	}
	s.WantDamage(e, 2)
}

// Covers: FR-MOD-001
func TestCard_DevilhornGuerrillas_TimeoutDamagesExactlyOneLegalUnit(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	st := s.Put(1, ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{}))
	s.Script(0, Answer{Timeout: true})
	c := deployGuerrillas(s, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("asked %d times, want 1", n)
	}
	if (e1.Damage == 2) == (e2.Damage == 2) || e1.Damage+e2.Damage != 2 {
		t.Errorf("a timeout picks the first legal target in fixed order (FR-MOD-001 sec. 6, SVY-R16): damage A=%d B=%d, want exactly one with 2", e1.Damage, e2.Damage)
	}
	s.WantDamage(st, 0)
	s.WantDamage(AssetOf(s.G, c), 0)
}

// Covers: FR-ZON-002
func TestCard_DevilhornGuerrillas_LethalDamageDestroysTheUnit(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Fragile Enemy", 1, 2, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Other Enemy", 1, 5, ability.Keywords{}))
	inst := e.Inst
	s.ScriptRefs(0, nil, e)
	deployGuerrillas(s, ZoneMainTheater)
	if s.Alive(e) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("the 1/2 opposing unit takes 2 and is destroyed into its owner's Discard")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty after resolution: %d items", len(s.G.Stack))
	}
}

// --- Ironclad Colossus ---
// "Whenever this unit deploys or attacks, chosen unit gains 2 armor."  Unit,
// 6 Requisition, Reserves, 6/7.

func TestCard_IroncladColossus_EntersReservesAsSixSeven(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Ironclad Colossus is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 7 {
		t.Errorf("Ironclad Colossus is a 6/7: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Ironclad Colossus costs 6 Requisition: %d left", s.G.Players[0].Req)
	}
}

// Covers: FR-TGT-001, FR-KWD-002h
func TestCard_IroncladColossus_DeployOffersAnyUnitButNotStructuresHeadquartersOrOpposingWard(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, b.U0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "chosen unit: every Unit of either side (Scratch Companies and the Colossus itself included), no Structures, Headquarters or opposing Ward units", b.U0, b.C0, b.U1, b.C1, AssetOf(s.G, c))
	if b.U0.Armor != 2 {
		t.Errorf("the chosen unit gains 2 Armor: got %d", b.U0.Armor)
	}
}

// Covers: FR-KWD-002h
func TestCard_IroncladColossus_AlliedWardUnitIsAnOption(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 5, ability.Keywords{Ward: true}))
	s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, ward)
	DeployPath(s, "Ironclad Colossus", 6)
	if ward.Armor != 2 {
		t.Errorf("Ward restricts only opponents, so the controller's Ward unit can be chosen (FR-KWD-002h): Armor %d, want 2", ward.Armor)
	}
}

func TestCard_IroncladColossus_CanArmorAnOpposingUnit(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, e)
	DeployPath(s, "Ironclad Colossus", 6)
	if e.Armor != 2 {
		t.Errorf("the chosen unit may be opposing: Armor %d, want 2", e.Armor)
	}
}

// Covers: FR-MOD-001
func TestCard_IroncladColossus_OnlyItselfOnTheBoardIsGivenArmorWithoutAsking(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the Colossus is the sole legal target and is selected automatically (FR-MOD-001 sec. 1): asked %d times", n)
	}
	if a := AssetOf(s.G, c); a == nil || a.Armor != 2 {
		t.Errorf("the Colossus gains 2 Armor")
	}
}

// Covers: FR-KWD-002h, FR-TGT-003
func TestCard_IroncladColossus_OpposingWardIsTheOnlyOtherUnitSoOnlyItselfIsChosen(t *testing.T) {
	s := NewScene(t)
	ward := s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.Script(0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("asked %d times, want 0", n)
	}
	if ward.Armor != 0 {
		t.Errorf("an opposing Ward unit cannot be chosen: Armor %d", ward.Armor)
	}
	if a := AssetOf(s.G, c); a == nil || a.Armor != 2 {
		t.Errorf("the Colossus gains 2 Armor")
	}
}

// Covers: FR-KWD-002k, FR-LAY-002
func TestCard_IroncladColossus_GrantAddsToPrintedArmor(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Armored Ally", 1, 5, ability.Keywords{Armor: 1}))
	s.ScriptRefs(0, nil, ally)
	DeployPath(s, "Ironclad Colossus", 6)
	if ally.Armor != 3 {
		t.Errorf("printed Armor 1 plus a grant of 2 is one pool of 3: got %d (FR-KWD-002k)", ally.Armor)
	}
}

// Covers: FR-LAY-002
func TestCard_IroncladColossus_GrantPersistsPastEndOfTurn(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, ally)
	DeployPath(s, "Ironclad Colossus", 6)
	s.EndTurn()
	s.EndTurn()
	if ally.Armor != 2 {
		t.Errorf("granted Armor never expires at end of turn: got %d after a full round, want 2 (FR-KWD-002k)", ally.Armor)
	}
}

// Covers: FR-CBT-002
func TestCard_IroncladColossus_EachAttackGrantsAgainAndGrantsStack(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 20, ability.Keywords{}))
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	s.ScriptRefs(0, nil, ally, ally)
	c := DeployPath(s, "Ironclad Colossus", 6)
	a := AssetOf(s.G, c)
	ColossusCycle(s, a)
	if ally.Armor != 2 {
		t.Fatalf("precondition: the deploy grant landed: Armor %d", ally.Armor)
	}
	s.Do(s.Attack(a, dummy))
	if ally.Armor != 4 {
		t.Errorf("attacking grants 2 more Armor, stacking with the deploy grant: got %d, want 4", ally.Armor)
	}
	if n := len(s.Asked(0)); n != 2 {
		t.Errorf("one question for the deploy and one for the attack: asked %d times, want 2", n)
	}
}

// Covers: FR-CBT-002, FR-REP-004
func TestCard_IroncladColossus_AttackGrantResolvesBeforeCombatDamage(t *testing.T) {
	// The Colossus chooses itself at Step 2 and gains 2 Armor. Retaliation of 3
	// then loses 2 to Armor 1-for-1 and 1 reaches health. Without a Step 2
	// grant, 3 would reach health.
	s := NewScene(t)
	s.Script(0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	a := AssetOf(s.G, c)
	ColossusCycle(s, a)
	a.Armor = 0
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 3, 30, ability.Keywords{}))
	s.ScriptRefs(0, nil, a)
	s.Do(s.Attack(a, def))
	s.WantDamage(a, 1)
	if a.Armor != 0 {
		t.Errorf("the 2 granted Armor was consumed by retaliation: Armor %d, want 0 (FR-REP-004 Stage 4)", a.Armor)
	}
}

// Covers: FR-CBT-002
func TestCard_IroncladColossus_DefendingDoesNotTrigger(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	c := DeployPath(s, "Ironclad Colossus", 6)
	a := AssetOf(s.G, c)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	s.EndTurn()
	a.Armor = 0
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 30, ability.Keywords{}))
	s.Do(s.Attack(hitter, a))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("only attacking triggers the Colossus: asked %d times while defending", n)
	}
	if a.Armor != 0 {
		t.Errorf("no Armor is granted when defending: got %d", a.Armor)
	}
	s.WantDamage(a, 1)
}

// --- Necropolis Hunt ---
// "When this unit is killed, deal damage equal to its power to chosen
// non-Headquarters asset."  Unit, 3 Requisition and 3 Tactics, Main Theater
// only, 5/2.

// deployHunt gives player 0 the real card with 3 Requisition and 3 Tactics and
// declares its deploy into the Main Theater. It returns the asset.
func deployHunt(s *Scene) *Asset {
	s.T.Helper()
	c := s.Card("Necropolis Hunt")
	inst := s.Give(0, c)
	s.G.Players[0].Req = 3
	s.G.Players[0].Tac = 3
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	a := AssetOf(s.G, c)
	if a == nil {
		s.T.Fatalf("precondition: the Hunt is on the battlefield after deploying")
	}
	return a
}

// huntAttacks deploys the Hunt, readies it over a full round and has it attack
// a fresh 2/5 opposing Defender, so both die. Player 0 answers its death
// question by saying "you may" yes and then choosing want in order. It returns
// the Hunt and the Defender.
func huntAttacks(s *Scene, want ...*Asset) (hunt, def *Asset) {
	s.T.Helper()
	hunt = deployHunt(s)
	s.EndTurn()
	s.EndTurn()
	def = s.Put(1, ZoneMainTheater, Unit("Defender", 2, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, PicksOf(want)...)
	s.Do(s.Attack(hunt, def))
	if s.Alive(hunt) {
		s.T.Fatalf("precondition: the Hunt is destroyed by the Defender's retaliation")
	}
	return hunt, def
}

// huntDefends deploys the Hunt, passes the turn and has an opposing 2/20
// Hitter attack it. Player 0 answers its death question by choosing want in
// order after a "yes" to its "you may"; player 1 is given a script that records
// any question. It returns the
// Hunt and the Hitter.
func huntDefends(s *Scene, want ...*Asset) (hunt, hit *Asset) {
	s.T.Helper()
	hunt = deployHunt(s)
	s.EndTurn()
	hit = s.Put(1, ZoneMainTheater, Unit("Hitter", 2, 20, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, PicksOf(want)...)
	s.Script(1)
	s.Do(s.Attack(hit, hunt))
	if s.Alive(hunt) {
		s.T.Fatalf("precondition: the Hunt is destroyed by the Hitter")
	}
	return hunt, hit
}

func TestCard_NecropolisHunt_EntersMainTheaterAsFiveTwoForThreeRequisitionThreeTactics(t *testing.T) {
	s := NewScene(t)
	a := deployHunt(s)
	if a.Zone != ZoneMainTheater {
		t.Errorf("the Hunt deploys to the Main Theater: %s", a.Zone)
	}
	if p := a.Printed(); p.Power != 5 || p.Health != 2 {
		t.Errorf("the Hunt is a 5/2: got %d/%d", p.Power, p.Health)
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the Hunt costs 3 Requisition and 3 Tactics: %d Requisition and %d Tactics left", p.Req, p.Tac)
	}
}

// Covers: FR-TGT-001, FR-KWD-002h, FR-ZON-004
func TestCard_NecropolisHunt_KilledAttackingOffersEveryUnitAndStructureButNotHeadquartersItselfOrOpposingWard(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	s.Put(1, ZoneMainTheater, Unit("Warded Unit", 1, 5, ability.Keywords{Ward: true}))
	s.Put(1, ZoneMainTheater, Structure("Warded Structure", 0, 5, ability.Keywords{Ward: true}))
	reserve := s.Put(1, ZoneReserves, Unit("Reserve Enemy", 1, 5, ability.Keywords{}))
	_, def := huntAttacks(s, b.S1)
	if n := OptionalAsks(s.Asked(0)); n != 1 {
		t.Fatalf("the Hunt's controller is asked its \"you may\" once: asked %d times", n)
	}
	asked := AskedKind(s, 0, DecideTarget)
	if len(asked) != 1 {
		t.Fatalf("one target question for the Hunt's controller after the \"yes\": asked %d times", len(asked))
	}
	if d := asked[0]; d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("a mandatory single DecideTarget for the Hunt's controller: %+v", d)
	}
	WantOptions(t, asked[0], "any unit or structure of either side, Scratch Companies included; no Headquarters, no dead Hunt, no opposing Ward asset",
		b.U0, b.S0, b.C0, b.U1, b.S1, b.C1, reserve)
	for _, o := range asked[0].Options {
		if o.Ref == def.ID {
			t.Errorf("the Defender died with the Hunt in the same sweep, so it is not on the battlefield when the trigger is placed and is not an option (FR-TGT-001)")
		}
	}
	s.WantDamage(b.S1, 5)
}

// Covers: FR-ZON-004, FR-REP-004
func TestCard_NecropolisHunt_DamageEventNamesTheDeadHuntAsSourceAndIsNonCombat(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	hunt, _ := huntAttacks(s, b.U1)
	var found *Event
	for _, e := range DamageEvents(s.G.Log) {
		if e.Target == b.U1.ID {
			e := e
			found = &e
		}
	}
	if found == nil {
		t.Fatalf("a damage event against the chosen unit")
	}
	if found.Source != hunt.ID || found.Raw != 5 || found.Amount != 5 || found.Combat {
		t.Errorf("5 non-combat damage whose Source is the dead Hunt's asset: %+v (Hunt asset %d)", *found, hunt.ID)
	}
	s.WantDamage(b.U1, 5)
}

// Covers: FR-ZON-004
func TestCard_NecropolisHunt_KilledOnOpponentsTurnStillTriggersAndItsControllerChooses(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 9, ability.Keywords{}))
	_, hit := huntDefends(s, e)
	asked := AskedKind(s, 0, DecideTarget)
	if len(asked) != 1 || OptionalAsks(s.Asked(0)) != 1 {
		t.Fatalf("no turn gate: the Hunt's controller is asked its \"you may\" and then the target once on the opponent's turn: %+v", s.Asked(0))
	}
	WantOptions(t, asked[0], "every other unit and structure of either side", ally, e, hit)
	s.WantDamage(e, 5)
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("the Hunt's controller chooses, not the killer's: opponent asked %d times", n)
	}
}

// Covers: FR-REP-004
func TestCard_NecropolisHunt_StalwartTargetTakesTheFullFive(t *testing.T) {
	s := NewScene(t)
	wall := s.Put(1, ZoneMainTheater, Unit("Stalwart Wall", 0, 9, ability.Keywords{Stalwart: true}))
	huntDefends(s, wall)
	s.WantDamage(wall, 5)
}

// Covers: FR-REP-004
func TestCard_NecropolisHunt_ResistantTargetReducesTheFive(t *testing.T) {
	s := NewScene(t)
	worm := s.Put(1, ZoneMainTheater, Unit("Resistant Unit", 0, 9, ability.Keywords{Resistant: 2}))
	huntDefends(s, worm)
	s.WantDamage(worm, 3)
}

// Covers: FR-REP-004
func TestCard_NecropolisHunt_ArmorAbsorbsPartOfTheFive(t *testing.T) {
	s := NewScene(t)
	armored := s.Put(1, ZoneMainTheater, Unit("Armored Unit", 0, 9, ability.Keywords{Armor: 2}))
	huntDefends(s, armored)
	s.WantDamage(armored, 3)
	if armored.Armor != 0 {
		t.Errorf("the 2 Armor absorbed 2 of the 5 damage and is spent: Armor %d, want 0", armored.Armor)
	}
}

// Covers: FR-ZON-002
func TestCard_NecropolisHunt_FiveDamageDestroysAFiveHealthUnit(t *testing.T) {
	s := NewScene(t)
	frail := s.Put(1, ZoneMainTheater, Unit("Frail", 0, 5, ability.Keywords{}))
	inst := frail.Inst
	huntDefends(s, frail)
	if s.Alive(frail) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Errorf("5 damage destroys a 5-health unit into its owner's Discard")
	}
}

// Covers: FR-TGT-003, FR-MOD-001
func TestCard_NecropolisHunt_NoOtherUnitOrStructureAsksNothingAndDoesNothing(t *testing.T) {
	s := NewScene(t)
	huntAttacks(s)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("no legal target: no question, asked %d times", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no legal target: nothing is damaged, total damage %d", got)
	}
	if s.G.Outcome.Over {
		t.Errorf("Headquarters are not legal targets and the match goes on: %+v", s.G.Outcome)
	}
}

// Covers: FR-MOD-001
func TestCard_NecropolisHunt_SoleLegalTargetIsNotAsked(t *testing.T) {
	s := NewScene(t)
	wall := s.Put(1, ZoneMainTheater, Structure("Only Wall", 0, 9, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Warded Unit", 1, 5, ability.Keywords{Ward: true}))
	huntAttacks(s)
	if n := OptionalAsks(s.Asked(0)); n != 1 {
		t.Errorf("the \"you may\" is asked once: asked %d times", n)
	}
	if n := len(AskedKind(s, 0, DecideTarget)); n != 0 {
		t.Errorf("a single legal option is chosen without a target question (FR-MOD-001 sec. 1): asked %d times", n)
	}
	s.WantDamage(wall, 5)
}

// Covers: FR-MOD-001
func TestCard_NecropolisHunt_TimeoutDeclinesAndDealsNothing(t *testing.T) {
	s := NewScene(t)
	u := s.Put(1, ZoneMainTheater, Unit("Enemy A", 0, 9, ability.Keywords{}))
	w := s.Put(1, ZoneMainTheater, Structure("Enemy Wall", 0, 9, ability.Keywords{}))
	hunt := deployHunt(s)
	s.EndTurn()
	s.EndTurn()
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 2, 5, ability.Keywords{}))
	s.Script(0, Answer{Timeout: true})
	s.Do(s.Attack(hunt, def))
	if n := OptionalAsks(s.Asked(0)); n != 1 || len(s.Asked(0)) != 1 {
		t.Fatalf("one \"you may\" question and no target question: %+v", s.Asked(0))
	}
	if u.Damage != 0 || w.Damage != 0 {
		t.Errorf("a timeout on a \"you may\" declines (FR-MOD-001 sec. 6), so the Hunt deals no damage: damage %d and %d", u.Damage, w.Damage)
	}
}

// Covers: FR-TGT-002, FR-MOD-001
func TestCard_NecropolisHunt_DecliningDealsNoDamage(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	hunt := deployHunt(s)
	s.EndTurn()
	s.EndTurn()
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 2, 5, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{No})
	s.Do(s.Attack(hunt, def))
	if s.Alive(hunt) {
		t.Fatalf("precondition: the Hunt is destroyed by the Defender's retaliation")
	}
	if n := OptionalAsks(s.Asked(0)); n != 1 || len(s.Asked(0)) != 1 {
		t.Fatalf("one \"you may\" question and no target question after \"no\": %+v", s.Asked(0))
	}
	for _, e := range DamageEvents(s.G.Log) {
		if e.Source == hunt.ID && !e.Combat {
			t.Errorf("declining the Hunt's \"you may\" deals no damage, but the Hunt's trigger dealt %d to asset %d", e.Amount, e.Target)
		}
	}
	for _, a := range []*Asset{b.U0, b.S0, b.C0, b.U1, b.S1, b.C1} {
		s.WantDamage(a, 0)
	}
}

// Covers: FR-ZON-004
func TestCard_NecropolisHunt_FaceDownCopyFiresNothingWhenKilled(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, s.Card("Necropolis Hunt"))
	e := s.Put(1, ZoneMainTheater, Unit("Enemy A", 0, 9, ability.Keywords{}))
	e2 := s.Put(1, ZoneMainTheater, Unit("Enemy B", 0, 9, ability.Keywords{}))
	s.Script(0)
	s.Do(Action{Kind: ActScratch, Player: 0, Asset: p.HQ.ID})
	if !Scratched(p, top[0]) {
		t.Fatalf("precondition: the Hunt on top of the deck became a face-down Scratch Company")
	}
	var sc *Asset
	for _, a := range p.Reserves {
		if a.Inst == top[0] {
			sc = a
		}
	}
	// Ready the Scratch Company over a round, march it to the Main Theater (it
	// cannot be attacked in Reserves), then have the opponent kill it.
	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sc.ID})
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, sc))
	if s.Alive(sc) {
		t.Fatalf("precondition: the face-down Scratch Company is destroyed")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no printed abilities, so no death trigger: asked %d times (FR-ZON-004)", n)
	}
	s.WantDamage(e, 0)
	s.WantDamage(e2, 0)
	s.WantDamage(hit, 1) // only the Scratch Company's own 1 retaliation; no death damage
}

func TestCard_NecropolisHunt_NoEventDetailHasAFormatError(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	huntAttacks(s, b.U1)
	for _, e := range s.G.Log {
		if strings.Contains(e.Detail, "%!") {
			t.Errorf("event %d (%s) Detail has a formatting error: %q", e.Seq, e.Kind, e.Detail)
		}
	}
}

// SVY-R10: "its power" of a source that has left is its last-known effective
// power, so a temporary bonus the Hunt had when it died still counts.
// Covers: FR-ZON-004
func TestCard_NecropolisHunt_DealsItsLastKnownEffectivePowerNotAFixedFive(t *testing.T) {
	s := NewScene(t)
	e := s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 20, ability.Keywords{}))
	hunt := deployHunt(s)
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 2, 20, ability.Keywords{}))
	hunt.Modifiers = []Modifier{{Layer: 5, Power: 2}} // stands in for an until-end-of-turn bonus, still active this turn
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(e))
	s.Script(1)
	s.Do(s.Attack(hit, hunt))
	if s.Alive(hunt) {
		t.Fatalf("precondition: the Hunt is destroyed by the Hitter")
	}
	s.WantDamage(e, 7)
}

// --- Hammerhand Brigands ---
// "Unbowed: Scratch 1."  Unit, 1 Requisition, Reserves, 2/1. Unbowed fires when
// the asset takes damage (FR-KWD-002a, FR-REP-004 Stage 5): Armor absorbed plus
// Health committed is more than 0. Its Scratch does not act on the dead asset,
// so a destroyed Brigands still resolves it (FR-KWD-002a second bullet).

// putBrigands places the real card in zone z for player p with the given
// current Armor (0 for none).
func putBrigands(s *Scene, p PlayerID, z Zone, armor int) *Asset {
	s.T.Helper()
	a := s.Put(p, z, s.Card("Hammerhand Brigands"))
	a.Armor = armor
	return a
}

// Control: a 2/1 that enters Reserves for 1 Requisition and does nothing on deploy.
func TestCard_HammerhandBrigands_EntersReservesAsTwoOneForOneRequisitionAndDoesNothing(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	s.Script(1)
	c := DeployPath(s, "Hammerhand Brigands", 1)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Hammerhand Brigands is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 2 || p.Health != 1 {
		t.Errorf("Hammerhand Brigands is a 2/1: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Hammerhand Brigands costs 1 Requisition: %d left", s.G.Players[0].Req)
	}
	s.WantScratches(0, 0, "Unbowed is not a deploy trigger: nothing happens on deploy")
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("no question is ever asked: asked %d times", n)
	}
}

// Covers: FR-ZON-004
func TestCard_HammerhandBrigands_LethalCombatDamageAsDefenderScratchesFromDiscard(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	s.Script(1)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 3, 9, ability.Keywords{}))
	def := putBrigands(s, 1, ZoneMainTheater, 0)
	inst := def.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(def) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Fatalf("precondition: the 2/1 Brigands is destroyed into its owner's Discard")
	}
	s.WantScratches(1, 1, "lethal damage still fires Unbowed and Scratch 1 resolves in full from the discard pile (FR-KWD-002a)")
	s.WantScratches(0, 0, "the Scratch goes to the Brigands' controller, not the opponent (FR-TRG-001)")
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("no question is ever asked: asked %d times", n)
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the trigger resolves: %d items", len(s.G.Stack))
	}
	if err := s.G.CheckInvariants(); err != nil {
		t.Errorf("state after the Scratch: %v", err)
	}
}

// Covers: FR-ZON-004, FR-CBT-002
func TestCard_HammerhandBrigands_LethalRetaliationAsAttackerScratchesFromDiscard(t *testing.T) {
	s := NewScene(t)
	att := putBrigands(s, 0, ZoneMainTheater, 0)
	def := s.Put(1, ZoneMainTheater, Unit("Wall", 2, 9, ability.Keywords{}))
	inst := att.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(att) || !slices.Contains(s.G.Players[0].Discard, inst) {
		t.Fatalf("precondition: the attacking Brigands takes 2 retaliation on 1 Health and is destroyed")
	}
	s.WantScratches(0, 1, "retaliation is damage taken: Unbowed fires for the attacker and Scratches 1 (FR-REP-004 Stage 5)")
	s.WantScratches(1, 0, "the defender's controller does not Scratch")
}

// Covers: FR-REP-004
func TestCard_HammerhandBrigands_ArmorAbsorbingAllDamageStillScratches(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := putBrigands(s, 1, ZoneMainTheater, 3)
	s.Do(s.Attack(att, def))
	if !s.Alive(def) {
		t.Fatalf("precondition: Armor 3 absorbs all 2 damage and the Brigands survives")
	}
	s.WantDamage(def, 0)
	s.WantScratches(1, 1, "damage absorbed entirely by Armor still counts as taken (FR-REP-004 Stage 5)")
}

// Covers: FR-TGT-001, FR-REP-004
func TestCard_HammerhandBrigands_SaboteurDamageToAlliedBrigandsInReservesScratches(t *testing.T) {
	s := NewScene(t)
	e1 := s.Put(1, ZoneMainTheater, Unit("Enemy A", 1, 5, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	b := putBrigands(s, 0, ZoneReserves, 0)
	inst := b.Inst
	s.ScriptRefs(0, nil, e1, b)
	DeployPath(s, "Saboteur", 3)
	if s.Alive(b) || !slices.Contains(s.G.Players[0].Discard, inst) {
		t.Fatalf("precondition: Saboteur's 1 damage destroys the allied 2/1 Brigands in Reserves")
	}
	s.WantScratches(0, 1, "non-combat damage to a Brigands in Reserves fires Unbowed for its controller (FR-KWD-002a)")
	s.WantScratches(1, 0, "the opponent does not Scratch")
}

// Covers: FR-TGT-001, FR-REP-004
func TestCard_HammerhandBrigands_OpposingGuerrillasDamageScratchesForTheBrigandsController(t *testing.T) {
	s := NewScene(t)
	b := putBrigands(s, 1, ZoneMainTheater, 0)
	s.Put(1, ZoneMainTheater, Unit("Enemy B", 1, 5, ability.Keywords{}))
	s.ScriptRefs(0, nil, b)
	deployGuerrillas(s, ZoneMainTheater)
	if s.Alive(b) {
		t.Fatalf("precondition: 2 damage destroys the 2/1 Brigands")
	}
	s.WantScratches(1, 1, "the opponent's deploy damage fires the Brigands' Unbowed for its controller (FR-KWD-002a)")
	s.WantScratches(0, 0, "the deploying player does not Scratch")
}

// Covers: FR-REP-004, FR-TRG-004
func TestCard_HammerhandBrigands_TwoBrigandsHitByOneAllAssetsEffectScratchTwice(t *testing.T) {
	s := NewScene(t)
	putBrigands(s, 1, ZoneMainTheater, 0)
	putBrigands(s, 1, ZoneReserves, 0)
	s.DeployFromHand(0, TrigUnit("Cataclysm", TargetTrigger(nil, AllDamage(1, ability.Filter{}))))
	s.WantScratches(1, 2, "each Brigands took damage in the one effect, so each fires its own Unbowed: 2 Scratches (FR-KWD-002a)")
	s.WantScratches(0, 0, "player 0 has no Unbowed asset")
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once both triggers resolve: %d items", len(s.G.Stack))
	}
}

// Covers: FR-REP-004
func TestCard_HammerhandBrigands_OneBrigandsHitByTwoSeparateInstancesScratchesTwice(t *testing.T) {
	s := NewScene(t)
	a1 := s.Put(0, ZoneMainTheater, Unit("Hitter One", 1, 9, ability.Keywords{}))
	a2 := s.Put(0, ZoneMainTheater, Unit("Hitter Two", 1, 9, ability.Keywords{}))
	def := putBrigands(s, 1, ZoneMainTheater, 5)
	s.Do(s.Attack(a1, def))
	s.WantScratches(1, 1, "the first damage instance fires Unbowed once")
	s.Do(s.Attack(a2, def))
	if !s.Alive(def) {
		t.Fatalf("precondition: Armor keeps the Brigands alive through both hits")
	}
	s.WantScratches(1, 2, "a second, separate damage instance fires Unbowed again (FR-KWD-002a)")
}

// Covers: FR-ZON-004
func TestCard_HammerhandBrigands_ScratchGoesToTheControllerNotTheOwner(t *testing.T) {
	s := NewScene(t)
	s.EndTurn() // player 1 is active
	att := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	// Owned by player 1, controlled by player 0, with Armor so it survives.
	def := s.PutControlled(1, 0, s.Card("Hammerhand Brigands"))
	def.Armor = 2
	s.Do(s.Attack(att, def))
	if !s.Alive(def) {
		t.Fatalf("precondition: Armor 2 absorbs the 1 damage and the captured Brigands survives")
	}
	s.WantScratches(0, 1, "the trigger belongs to the asset's controller at the time of the damage, player 0 (FR-ZON-004)")
	s.WantScratches(1, 0, "the card's owner is not the trigger's controller")
}

// Covers: FR-REP-004
func TestCard_HammerhandBrigands_ZeroPowerAttackerDoesNotScratch(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Pacifist", 0, 9, ability.Keywords{}))
	def := putBrigands(s, 1, ZoneMainTheater, 0)
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	s.WantScratches(1, 0, "0 damage commits and absorbs nothing, so nothing is taken (FR-REP-004 Stage 5)")
}

// Covers: FR-REP-004, FR-KWD-002b
func TestCard_HammerhandBrigands_DamageReducedToZeroByResistantDoesNotScratch(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	c := s.Card("Hammerhand Brigands")
	c.Keywords.Resistant = 2
	def := s.Put(1, ZoneMainTheater, c)
	s.Do(s.Attack(att, def))
	s.WantDamage(def, 0)
	s.WantScratches(1, 0, "2 damage less Resistant 2 is 0 at Stage 2, so no damage is taken (FR-REP-004 Stage 5)")
}

func TestCard_HammerhandBrigands_DamageToAnotherAssetDoesNotScratch(t *testing.T) {
	s := NewScene(t)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Unit("Plain", 1, 5, ability.Keywords{}))
	putBrigands(s, 1, ZoneMainTheater, 0)
	s.Do(s.Attack(att, def))
	s.WantScratches(1, 0, "Unbowed fires for damage to the Brigands itself only (FR-KWD-002a)")
}

// Covers: FR-ZON-004
func TestCard_HammerhandBrigands_FaceDownCopyFiresNothingWhenDamaged(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, s.Card("Hammerhand Brigands"))
	s.Script(0)
	s.Do(Action{Kind: ActScratch, Player: 0, Asset: p.HQ.ID})
	var sc *Asset
	for _, a := range p.Reserves {
		if a.Inst == top[0] {
			sc = a
		}
	}
	if sc == nil || !sc.FaceDown {
		t.Fatalf("precondition: the Brigands on top of the deck became a face-down Scratch Company")
	}
	// Ready it over a round, march it to the Main Theater, then have the opponent kill it.
	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sc.ID})
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, sc))
	if s.Alive(sc) {
		t.Fatalf("precondition: the face-down Scratch Company is destroyed")
	}
	s.WantScratches(0, 0, "a face-down Scratch Company has no printed abilities, so Unbowed does not fire (FR-ZON-004)")
}

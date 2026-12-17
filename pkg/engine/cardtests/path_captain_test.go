package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Card tests for Devilhorn Captain (T-0052), written from the CSV rules text in
// data/cards/units-and-structures-path.csv: Unit, 2 Requisition, Reserves, 2/3,
// "Unbowed: You may deal 1 damage to chosen asset in the Main Theater." Cards are the
// real ones loaded with s.Card.

// Control: a 2/3 that enters Reserves for 2 Requisition and does nothing on deploy.
func TestCard_DevilhornCaptain_EntersReservesAsTwoThreeForTwoRequisitionAndDoesNothing(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.Script(1)
	c := DeployPath(s, "Devilhorn Captain", 2)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Devilhorn Captain is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 2 || p.Health != 3 {
		t.Errorf("Devilhorn Captain is a 2/3: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Devilhorn Captain costs 2 Requisition: %d left", s.G.Players[0].Req)
	}
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("Unbowed is not a deploy trigger, so nothing is asked on deploy: asked %d times", n)
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing happens on deploy: total damage %d", got)
	}
}

// Covers: FR-TGT-001, FR-KWD-002h, FR-KWD-002a
func TestCard_DevilhornCaptain_DamagedOffersEveryMainTheaterAssetOfEitherSideButNotOpposingWard(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{Yes}, Pick(b.U0))
	s.Do(s.Attack(hitter, b.Cap))
	asked := s.Asked(1)
	if len(asked) != 2 || asked[0].Kind != DecideOptional || asked[1].Kind != DecideTarget || asked[1].Player != 1 {
		t.Fatalf("the Captain's controller is asked its \"you may\", then chooses the target: %+v", asked)
	}
	WantOptions(t, asked[1], "units and structures of either side in the Main Theater, the Captain included; no Reserves asset, no Headquarters, no opposing Ward unit",
		b.Cap, b.U0, b.S0, b.U1, b.S1, hitter)
	s.WantDamage(b.U0, 1)
	s.WantDamage(b.Ward0, 0)
	s.WantDamage(b.Rs0, 0)
	s.WantDamage(b.Rs1, 0)
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the opponent is not asked: asked %d times", n)
	}
}

// Covers: FR-TGT-001, FR-KWD-002a
func TestCard_DevilhornCaptain_CanDamageAnAlliedStructureInTheMainTheater(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{Yes}, Pick(b.S1))
	s.Do(s.Attack(hitter, b.Cap))
	s.WantDamage(b.S1, 1)
	s.WantDamage(b.U0, 0)
}

// Covers: FR-KWD-002h
func TestCard_DevilhornCaptain_AlliedWardUnitInTheMainTheaterIsAnOption(t *testing.T) {
	s := NewScene(t)
	captain := s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain"))
	allyWard := s.Put(1, ZoneMainTheater, Unit("Warded Ally", 1, 5, ability.Keywords{Ward: true}))
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{Yes}, Pick(allyWard))
	s.Do(s.Attack(hitter, captain))
	asked := s.Asked(1)
	if len(asked) != 2 {
		t.Fatalf("the Captain's controller is asked its \"you may\" and then the target: %+v", asked)
	}
	WantOptions(t, asked[1], "Ward only protects against opposing players' targeting", captain, allyWard, hitter)
	s.WantDamage(allyWard, 1)
}

// Covers: FR-KWD-002a
func TestCard_DevilhornCaptain_FiresInReservesAndStillOffersOnlyMainTheaterAssets(t *testing.T) {
	s := NewScene(t)
	enemy := s.Put(1, ZoneMainTheater, Unit("Enemy Unit", 1, 5, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally Unit", 1, 5, ability.Keywords{}))
	s.Put(0, ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{}))
	captain := s.Put(0, ZoneReserves, s.Card("Devilhorn Captain"))
	// Saboteur: the opposing clause has a sole target (enemy, not asked); the
	// allied clause is asked and picks the Captain in Reserves. The Captain's
	// controller then says yes to its "you may" and picks the ally.
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(captain), Pick(ally))
	DeployPath(s, "Saboteur", 3)
	asked := s.Asked(0)
	if len(asked) != 3 || asked[1].Kind != DecideOptional {
		t.Fatalf("three questions: Saboteur's allied clause, the Captain's \"you may\", then its Unbowed target: %+v", asked)
	}
	s.WantDamage(captain, 1)
	WantOptions(t, asked[2], "the Captain in Reserves still chooses only among Main Theater assets", ally, enemy)
	s.WantDamage(ally, 1)
	s.WantDamage(enemy, 2) // Saboteur's 2 only
}

// Covers: FR-TGT-001, FR-KWD-002a
func TestCard_DevilhornCaptain_CanChooseItselfAndItsOwnDamageFiresUnbowedAgain(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{Yes, Yes}, Pick(b.Cap), Pick(b.U1))
	s.Do(s.Attack(hitter, b.Cap))
	asked := s.Asked(1)
	if len(asked) != 4 || OptionalAsks(asked) != 2 || CountKind(asked, DecideTarget) != 2 {
		t.Fatalf("combat damage fires Unbowed, and the 1 damage it deals to itself fires it again: %d questions, want 4 (two \"you may\", two targets) (FR-KWD-002a)", len(asked))
	}
	s.WantDamage(b.Cap, 2) // 1 from combat, 1 from its own Unbowed
	s.WantDamage(b.U1, 1)  // the second trigger's target
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the cascade resolves: %d items", len(s.G.Stack))
	}
}

// Covers: FR-ZON-004, FR-KWD-002a
func TestCard_DevilhornCaptain_LethalDamageResolvesFromDiscardAndTheDeadCaptainIsNotAnOption(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	inst := b.Cap.Inst
	s.ScriptPlan(1, nil, []Answer{Yes}, Pick(b.U1))
	s.Do(s.Attack(hitter, b.Cap))
	if s.Alive(b.Cap) || !slices.Contains(s.G.Players[1].Discard, inst) {
		t.Fatalf("precondition: 5 damage destroys the 2/3 Captain into its owner's Discard")
	}
	asked := s.Asked(1)
	if len(asked) != 2 || asked[0].Kind != DecideOptional || asked[1].Kind != DecideTarget || asked[1].Player != 1 {
		t.Fatalf("the dead Captain's controller is still asked, then chooses: %+v", asked)
	}
	WantOptions(t, asked[1], "the dead Captain is not on the battlefield, so not an option (FR-TGT-003)",
		b.U0, b.S0, b.U1, b.S1, hitter)
	s.WantDamage(b.U1, 1)
}

// Covers: FR-ZON-004
func TestCard_DevilhornCaptain_LethalDamageIsChosenByTheLastKnownController(t *testing.T) {
	s := NewScene(t)
	s.EndTurn() // player 1 is active
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	ally := s.Put(0, ZoneMainTheater, Unit("Ally of Controller", 1, 5, ability.Keywords{}))
	// Owned by player 1 and controlled by player 0 when it dies.
	captured := s.PutControlled(1, 0, s.Card("Devilhorn Captain"))
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(hitter))
	s.Script(1)
	s.Do(s.Attack(hitter, captured))
	if s.Alive(captured) {
		t.Fatalf("precondition: the captured Captain is destroyed")
	}
	asked := s.Asked(0)
	if len(asked) != 2 || asked[0].Player != 0 || asked[1].Player != 0 {
		t.Fatalf("the trigger is asked of and chosen by the Captain's last-known controller, player 0: %+v", asked)
	}
	WantOptions(t, asked[1], "both remaining Main Theater assets, whichever side they are on", ally, hitter)
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("the card's owner is not asked: asked %d times", n)
	}
}

// Covers: FR-MOD-001
func TestCard_DevilhornCaptain_SoleLegalTargetIsNotAsked(t *testing.T) {
	s := NewScene(t)
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	captain := s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain"))
	s.Put(1, ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{}))
	s.Script(0)
	s.Script(1, Yes)
	s.Do(s.Attack(hitter, captain))
	if s.Alive(captain) {
		t.Fatalf("precondition: the Captain is destroyed, leaving the hitter as the only Main Theater asset")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the opponent is not asked: asked %d times", n)
	}
	if a := s.Asked(1); len(a) != 1 || a[0].Kind != DecideOptional {
		t.Errorf("only the \"you may\" is asked; a sole legal target is selected without a question (FR-MOD-001): %+v", a)
	}
	s.WantDamage(hitter, 3) // 2 retaliation, 1 from the Captain's Unbowed
}

// Covers: FR-MOD-001
func TestCard_DevilhornCaptain_TimeoutDeclinesAndDealsNothing(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	s.Script(1, Answer{Timeout: true})
	s.Do(s.Attack(hitter, b.Cap))
	if s.Alive(b.Cap) {
		t.Fatalf("precondition: the Captain is destroyed, so its trigger cannot cascade")
	}
	if a := s.Asked(1); len(a) != 1 || a[0].Kind != DecideOptional {
		t.Errorf("only the \"you may\" is asked, and no target question follows: %+v", a)
	}
	got := b.U0.Damage + b.S0.Damage + b.U1.Damage + b.S1.Damage + (hitter.Damage - 2) // 2 is the retaliation
	if got != 0 {
		t.Errorf("a timeout on a \"you may\" declines (FR-MOD-001 sec. 6), so no Main Theater asset takes the Captain's damage: %d total on them", got)
	}
	for _, a := range []*Asset{b.Ward0, b.Rs0, b.Rs1, b.Scratch, s.G.Players[0].HQ, s.G.Players[1].HQ} {
		if a.Damage != 0 {
			t.Errorf("%s is not a legal option and takes no damage: damage %d", a, a.Damage)
		}
	}
}

// pingCaptain has player 0 deploy a Reserves unit whose deploy trigger deals 1
// non-combat damage to chosen opposing unit; the Captain is the only one.
func pingCaptain(s *Scene) {
	s.T.Helper()
	s.DeployTargeter(0, []ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, false)}, DmgTo(1, 0))
}

// Covers: FR-TGT-002, FR-MOD-001
func TestCard_DevilhornCaptain_DecliningDealsNoDamage(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{No})
	s.Do(s.Attack(hitter, b.Cap))
	if a := s.Asked(1); len(a) != 1 || a[0].Kind != DecideOptional {
		t.Fatalf("one \"you may\" question and no target question after \"no\": %+v", a)
	}
	s.WantDamage(b.Cap, 1) // the hitter's 1 only
	for _, a := range []*Asset{b.U0, b.S0, b.U1, b.S1, b.Ward0, b.Rs0, b.Rs1} {
		s.WantDamage(a, 0)
	}
	s.WantDamage(hitter, 2) // the Captain's retaliation only
}

// Covers: FR-TGT-002, FR-MOD-001
func TestCard_DevilhornCaptain_LoneDamagedCaptainCanDeclineAndSurvives(t *testing.T) {
	s := NewScene(t)
	captain := s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain"))
	s.Script(0)
	s.ScriptPlan(1, nil, []Answer{No})
	pingCaptain(s)
	if a := s.Asked(1); len(a) != 1 || a[0].Kind != DecideOptional {
		t.Fatalf("the lone Captain is asked its \"you may\" once (it is a legal target itself): %+v", a)
	}
	if !s.Alive(captain) {
		t.Fatalf("the Captain declined and is still on the battlefield")
	}
	s.WantDamage(captain, 1) // no more than the damage it took
}

// Covers: SVY-R48, FR-MOD-001
func TestCard_DevilhornCaptain_EmptyMainTheaterAsksNothing(t *testing.T) {
	s := NewScene(t)
	captain := s.Put(1, ZoneReserves, s.Card("Devilhorn Captain"))
	s.Script(0)
	s.Script(1)
	pingCaptain(s)
	s.WantDamage(captain, 1)
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("no Main Theater asset, so the \"you may\" could do nothing and is not asked (SVY-R48): asked %d times", n)
	}
	if got := PlacesFrom(s.G, captain); got != 0 {
		t.Errorf("no Captain trigger is placed (SVY-R48): %d place events", got)
	}
}

// Covers: FR-KWD-002a, FR-TGT-002
func TestCard_DevilhornCaptain_ChoosingAnAlliedUnbowedUnitFiresItsUnbowed(t *testing.T) {
	s := NewScene(t)
	first := s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain"))
	second := s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain"))
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.ScriptPlan(1, nil, []Answer{Yes, No}, Pick(second))
	s.Script(0)
	s.Do(s.Attack(hitter, first))
	asked := s.Asked(1)
	if len(asked) != 3 || OptionalAsks(asked) != 2 || CountKind(asked, DecideTarget) != 1 {
		t.Fatalf("a \"you may\" and a target for the hit Captain, then the hit second Captain's own \"you may\": %+v", asked)
	}
	s.WantDamage(second, 1)
}

// Covers: FR-REP-004, FR-KWD-002b
func TestCard_DevilhornCaptain_DamageReducedToZeroByResistantDoesNotFire(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	b.Cap.Inst.Card.Keywords.Resistant = 2
	hitter := s.Put(0, ZoneMainTheater, Unit("Hitter", 2, 9, ability.Keywords{}))
	s.Script(1)
	s.Do(s.Attack(hitter, b.Cap))
	s.WantDamage(b.Cap, 0)
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("2 damage less Resistant 2 is 0, so Unbowed does not trigger: asked %d times (FR-REP-004 Stage 5)", n)
	}
	for _, a := range []*Asset{b.U0, b.S0, b.U1, b.S1} {
		s.WantDamage(a, 0)
	}
}

// Covers: FR-REP-004
func TestCard_DevilhornCaptain_ZeroPowerAttackerDoesNotFireIt(t *testing.T) {
	s := NewScene(t)
	b := NewCaptainBoard(s, "Devilhorn Captain")
	hitter := s.Put(0, ZoneMainTheater, Unit("Pacifist", 0, 9, ability.Keywords{}))
	s.Script(1)
	s.Do(s.Attack(hitter, b.Cap))
	s.WantDamage(b.Cap, 0)
	if n := len(s.Asked(1)); n != 0 {
		t.Errorf("0 damage commits and absorbs nothing, so nothing is taken: asked %d times (FR-REP-004 Stage 5)", n)
	}
}

// Covers: FR-ZON-004
func TestCard_DevilhornCaptain_FaceDownCopyFiresNothingWhenDamaged(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, s.Card("Devilhorn Captain"))
	s.Script(0)
	s.Script(1)
	s.Do(Action{Kind: ActScratch, Player: 0, Asset: p.HQ.ID})
	var sc *Asset
	for _, a := range p.Reserves {
		if a.Inst == top[0] {
			sc = a
		}
	}
	if sc == nil || !sc.FaceDown {
		t.Fatalf("precondition: the Captain on top of the deck became a face-down Scratch Company")
	}
	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sc.ID})
	bystander0 := s.Put(0, ZoneMainTheater, Unit("Ally Bystander", 1, 5, ability.Keywords{}))
	bystander1 := s.Put(1, ZoneMainTheater, Unit("Enemy Bystander", 1, 5, ability.Keywords{}))
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, sc))
	if s.Alive(sc) {
		t.Fatalf("precondition: the face-down Scratch Company is destroyed")
	}
	if n := len(s.Asked(0)) + len(s.Asked(1)); n != 0 {
		t.Errorf("a face-down Scratch Company has no printed abilities: asked %d times (FR-ZON-004)", n)
	}
	s.WantDamage(bystander0, 0)
	s.WantDamage(bystander1, 0)
}

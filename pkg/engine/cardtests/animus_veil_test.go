package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"sort"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0216, Veil Render: "You may deploy this card from your discard
// pile by killing an allied unit in addition to paying its deployment costs."
// R3 T3, Reserves, power 5, health 4 (FR-TRN-003, FR-TRN-003a, FR-CST-001,
// FR-MOD-001; SVY-R46). Player 0 is the active player and deploys.

func TestCard_VeilRender_DiscardDeployKillsTheChosenAlliedUnit(t *testing.T) {
	// Covers: FR-TRN-003a
	s := NewScene(t)
	main := s.Put(0, ZoneMainTheater, Unit("Main Unit", 1, 5, ability.Keywords{}))
	res := s.Put(0, ZoneReserves, Unit("Reserves Unit", 1, 5, ability.Keywords{}))
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	p := s.G.Players[0]
	s.SetPool(0, 2, 3)
	if n := CountDiscardDeploys(s.G, inst); n != 0 {
		t.Errorf("at R2 T3 (one Requisition short) no discard deploy of Veil Render is offered: %d (FR-TRN-003)", n)
	}
	s.SetPool(0, 3, 3)
	if n := CountDiscardDeploys(s.G, inst); n != 1 {
		t.Fatalf("at R3 T3 with allied units, the discard deploy is offered exactly once (Reserves only): %d (FR-TRN-003)", n)
	}
	ScriptTargetAndPayer(s, nil, main)
	s.Do(DeployFromDiscardAction(inst))
	if s.Alive(main) || !InDiscardPile(p, main.Inst) {
		t.Errorf("the allied unit chosen for the cost is dead and in its owner's discard pile (FR-TRN-003a)")
	}
	if !s.Alive(res) {
		t.Errorf("the unchosen allied unit is untouched (FR-TRN-003a)")
	}
	a := OnField(s.G, inst)
	if a == nil || a.Zone != ZoneReserves || a.Controller != 0 {
		t.Fatalf("Veil Render is an asset in player 0's Reserves (FR-TRN-003)")
	}
	if s.G.Power(a) != 5 || s.G.MaxHealth(a) != 4 {
		t.Errorf("Veil Render has power 5 and Maximum Health 4: got %d/%d", s.G.Power(a), s.G.MaxHealth(a))
	}
	if InDiscardPile(p, inst) {
		t.Errorf("Veil Render left the discard pile (FR-TRN-003)")
	}
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("the deploy paid R3 T3: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
	}
}

func TestCard_VeilRender_ScratchCompanyCanPay(t *testing.T) {
	// Covers: SVY-R46
	s := NewScene(t)
	sc := s.PutScratch(0)
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	p := s.G.Players[0]
	s.SetPool(0, 3, 3)
	if n := CountDiscardDeploys(s.G, inst); n != 1 {
		t.Fatalf("a Scratch Company can pay the kill, so the discard deploy is offered: %d (SVY-R46)", n)
	}
	s.Script(0)
	s.Do(DeployFromDiscardAction(inst))
	if s.Alive(sc) || !InDiscardPile(p, sc.Inst) {
		t.Errorf("the Scratch Company is killed into player 0's discard pile (SVY-R46)")
	}
	if a := OnField(s.G, inst); a == nil || a.Zone != ZoneReserves {
		t.Errorf("Veil Render is an asset in Reserves (FR-TRN-003)")
	}
}

func TestCard_VeilRender_NotDeployableWithoutAnAlliedUnit(t *testing.T) {
	// Covers: SVY-R46, SVY-R29
	s := NewScene(t)
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	enemy := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	p := s.G.Players[0]
	s.SetPool(0, 5, 5)
	if n := CountDiscardDeploys(s.G, inst); n != 0 {
		t.Errorf("only a Structure and the Headquarters are allied: no discard deploy is offered, got %d (SVY-R46, SVY-R29)", n)
	}
	s.Reject(DeployFromDiscardAction(inst))
	if !InDiscardPile(p, inst) {
		t.Errorf("Veil Render stays in the discard pile (SVY-R29)")
	}
	if !s.Alive(st) || !s.Alive(enemy) || !s.Alive(VrHQ(s, 0)) || !s.Alive(VrHQ(s, 1)) {
		t.Errorf("nothing is killed: the Structure, the enemy unit and both Headquarters are alive (SVY-R46)")
	}
	s.WantDamage(st, 0)
	s.WantDamage(VrHQ(s, 0), 0)
	s.WantDamage(VrHQ(s, 1), 0)
	if p.Req != 5 || p.Tac != 5 {
		t.Errorf("a rejected Deploy spends nothing: pool R%d T%d, want R5 T5 (SVY-R29)", p.Req, p.Tac)
	}
}

func TestCard_VeilRender_TimedOutCostKillsTheFirstAlliedUnit(t *testing.T) {
	// Covers: FR-MOD-001, SVY-R46, SVY-R16
	s := NewScene(t)
	main := s.Put(0, ZoneMainTheater, Unit("Main Unit", 1, 5, ability.Keywords{}))
	a := s.Put(0, ZoneReserves, Unit("Unit A", 1, 5, ability.Keywords{}))
	b := s.Put(0, ZoneReserves, Unit("Unit B", 1, 5, ability.Keywords{}))
	st := s.Put(0, ZoneMainTheater, Structure("Wall", 0, 5, ability.Keywords{}))
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	s.SetPool(0, 3, 3)
	s.Script(0, Answer{Timeout: true})
	s.Do(DeployFromDiscardAction(inst))
	asks := s.Asked(0)
	if len(asks) != 1 {
		t.Fatalf("exactly one decision (the cost's pick) is asked: %d (FR-MOD-001)", len(asks))
	}
	got := Refs(asks[0])
	sort.Ints(got)
	want := []int{main.ID, a.ID, b.ID}
	sort.Ints(want)
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("the pick offers exactly the three allied units, never the Structure or the Headquarters: got %v, want %v (SVY-R46)", got, want)
	}
	if s.Alive(a) {
		t.Errorf("a timed-out pick kills the first allied unit in fixed order, Reserves before the Main Theater, oldest first: Unit A (FR-MOD-001 6, SVY-R16)")
	}
	if !s.Alive(main) || !s.Alive(b) || !s.Alive(st) || !s.Alive(VrHQ(s, 0)) {
		t.Errorf("only Unit A is killed: the Main Theater unit, Unit B, the Structure and the Headquarters are alive (SVY-R46)")
	}
	if d := OnField(s.G, inst); d == nil || d.Zone != ZoneReserves {
		t.Errorf("Veil Render is an asset in Reserves (FR-TRN-003)")
	}
}

func TestCard_VeilRender_CostDeathTriggerResolvesFirst(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	tide := s.Put(0, ZoneMainTheater, s.Card("Unceasing Tide"))
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	p := s.G.Players[0]
	s.SetPool(0, 3, 3)
	s.Script(0)
	s.Do(DeployFromDiscardAction(inst))
	if !InHand(p, tide.Inst) || InDiscardPile(p, tide.Inst) {
		t.Errorf("Unceasing Tide's death trigger returns it to its owner's hand, not the discard pile (FR-TRN-003a)")
	}
	if a := OnField(s.G, inst); a == nil || a.Zone != ZoneReserves {
		t.Errorf("Veil Render is an asset in Reserves (FR-TRN-003)")
	}
	var place, trig, deploy int
	for _, e := range s.G.Log {
		switch {
		case e.Kind == "place" && e.Card == "Veil Render" && place == 0:
			place = e.Seq
		case e.Kind == "place" && e.Card == "Unceasing Tide" && place != 0 && trig == 0:
			trig = e.Seq
		case e.Kind == "deploy" && e.Inst == inst.ID && deploy == 0:
			deploy = e.Seq
		}
	}
	if place == 0 || trig == 0 || deploy == 0 {
		t.Fatalf("missing events: place %d, trigger place %d, deploy %d", place, trig, deploy)
	}
	if trig < place || trig > deploy {
		t.Errorf("the cost's death trigger goes on top of the deploy and resolves first: trigger place seq %d, deploy place seq %d, deploy seq %d (FR-TRN-003a)", trig, place, deploy)
	}
}

func TestCard_VeilRender_ReplacedKillStillPays(t *testing.T) {
	// Covers: SVY-R15, FR-REP-001
	s := NewScene(t)
	si := s.Put(0, ZoneReserves, s.Card("Shifting Impossibility"))
	sc := s.PutScratch(0)
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	p := s.G.Players[0]
	s.SetPool(0, 3, 3)
	s.ScriptRefs(0, nil, sc)
	s.Do(DeployFromDiscardAction(inst))
	if s.Alive(sc) || !InHand(p, sc.Inst) || InDiscardPile(p, sc.Inst) {
		t.Errorf("the Scratch Company chosen for the cost is returned to its owner's hand instead of the discard pile (FR-REP-001)")
	}
	s.WantDamage(si, 1)
	if a := OnField(s.G, inst); a == nil || a.Zone != ZoneReserves {
		t.Errorf("the replaced kill still pays the cost, so Veil Render is an asset in Reserves (SVY-R15)")
	}
}

func TestCard_VeilRender_HandDeployHasNoKill(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	inst := s.Give(0, s.Card("Veil Render"))
	s.SetPool(0, 3, 3)
	s.Script(0)
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a hand Deploy asks no decision: %d (FR-TRN-003)", n)
	}
	if !s.Alive(ally) {
		t.Errorf("a hand Deploy kills nothing (FR-TRN-003)")
	}
	if a := OnField(s.G, inst); a == nil || a.Zone != ZoneReserves {
		t.Errorf("Veil Render is an asset in Reserves (FR-TRN-003)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("the hand deploy paid R3 T3: pool R%d T%d, want R0 T0 (FR-TRN-003)", p.Req, p.Tac)
	}
}

func TestCard_VeilRender_FreeDeployWaivesTheKill(t *testing.T) {
	// Covers: FR-TRN-003a, FR-CST-001
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	inst := s.InDiscard(0, s.Card("Veil Render"))[0]
	man := s.Give(0, FreeDeployManeuver(0, 0, ability.ZoneAny))
	s.SetPool(0, 3, 3)
	s.Script(0)
	s.Do(EnactAction(man))
	if a := OnField(s.G, inst); a == nil || a.Zone != ZoneReserves {
		t.Fatalf("the free deploy puts Veil Render into Reserves (FR-TRN-003a)")
	}
	if !s.Alive(ally) {
		t.Errorf("a free deploy waives the kill cost: the allied unit is alive (FR-TRN-003a)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a free deploy asks no cost decision: %d (FR-CST-001)", n)
	}
	if p := s.G.Players[0]; p.Req != 3 || p.Tac != 3 {
		t.Errorf("a free deploy pays no resources: pool R%d T%d, want R3 T3 (FR-CST-001)", p.Req, p.Tac)
	}
}

func TestCard_VeilRender_NotFromTheOpponentsPile(t *testing.T) {
	// Covers: FR-TRN-003
	s := NewScene(t)
	s.Put(0, ZoneMainTheater, Unit("Ally", 1, 5, ability.Keywords{}))
	inst := s.InDiscard(1, s.Card("Veil Render"))[0]
	s.SetPool(0, 5, 5)
	if n := CountDiscardDeploys(s.G, inst); n != 0 {
		t.Errorf("a card in the opponent's discard pile is never offered: %d (FR-TRN-003)", n)
	}
	s.Reject(DeployFromDiscardAction(inst))
	if !InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("Veil Render stays in player 1's discard pile (FR-TRN-003)")
	}
}

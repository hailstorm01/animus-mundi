package cardtests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"slices"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0304: Stormbolt Ray (structure, R3 T0, 0/7, Main Theater): "When
// this structure deploys, deal 3 damage to chosen asset." and "T2, exhaust:
// Return this structure to its owner's hand." The real card is loaded from
// data/cards. Player 0 controls the Ray and is the active player.

// stormDeploy gives player 0 the real Ray and the stated pool, and deploys it
// into zone. It returns the card; find the asset with AssetOf.
func stormDeploy(s *Scene, req, tac int, zone Zone) (*Card, *Instance) {
	s.T.Helper()
	c := s.Card("Stormbolt Ray")
	return c, DeployPaid(s, 0, c, zone, req, tac)
}

// stormRay is a scene with a Readied Ray put in player 0's Main Theater, pool R0 T2.
func stormRay(t *testing.T) (*Scene, *Asset) {
	t.Helper()
	s := NewScene(t)
	r := s.Put(0, ZoneMainTheater, s.Card("Stormbolt Ray"))
	s.SetPool(0, 0, 2)
	return s, r
}

// --- Deploying ---

func TestCard_StormboltRay_EntersMainTheaterAsZeroSeven(t *testing.T) {
	// Covers: FR-TRN-003, FR-SET-004
	s := NewScene(t)
	s.Script(0, Answer{Picks: []int{0}})
	c, _ := stormDeploy(s, 3, 0, ZoneMainTheater)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneMainTheater {
		t.Fatalf("the Ray is on the battlefield in the Main Theater after deploying (FR-TRN-003)")
	}
	if p := a.Printed(); p.Power != 0 || p.Health != 7 {
		t.Errorf("the Ray is a 0/7: got %d/%d", p.Power, p.Health)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed structure enters Readied (FR-SET-004)")
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("the Ray costs 3 Requisition: %d left", s.G.Players[0].Req)
	}

	s2 := NewScene(t)
	c2 := s2.Card("Stormbolt Ray")
	inst := s2.Give(0, c2)
	s2.SetPool(0, 3, 0)
	s2.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	if !InHand(s2.G.Players[0], inst) || AssetOf(s2.G, c2) != nil {
		t.Errorf("deploying the Ray to Reserves is rejected and the card stays in hand (FR-TRN-003)")
	}

	s3 := NewScene(t)
	c3 := s3.Card("Stormbolt Ray")
	inst3 := s3.Give(0, c3)
	s3.SetPool(0, 2, 0)
	s3.Reject(Action{Kind: ActDeploy, Player: 0, Card: inst3.ID, Zone: ZoneMainTheater})
	if !InHand(s3.G.Players[0], inst3) || AssetOf(s3.G, c3) != nil {
		t.Errorf("with 2 Requisition the Ray (cost 3) cannot be deployed (FR-TRN-003)")
	}
}

func TestCard_StormboltRay_AnyAssetOffered(t *testing.T) {
	// Covers: FR-TGT-001, SVY-R57
	s := NewScene(t)
	b := s.TargetBoard()
	allyRes := s.Put(0, ZoneReserves, Unit("AllyRes", 1, 5, ability.Keywords{}))
	foeRes := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return s.G.Players[1].HQ })
	c, _ := stormDeploy(s, 3, 0, ZoneMainTheater)
	ray := AssetOf(s.G, c)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one chosen target is one question: asked %d times (FR-TGT-001)", len(asked))
	}
	d := asked[0]
	if d.Kind != DecideTarget || d.Player != 0 || d.Min != 1 || d.Max != 1 {
		t.Errorf("the question is a mandatory single DecideTarget for the deploying player: %+v", d)
	}
	WantOptions(t, d, "every asset on the battlefield: units in the Main Theater and Reserves, a Scratch Company, a structure, both Headquarters and the Ray itself, of either side (SVY-R57)",
		b.U0, b.U1, allyRes, foeRes, b.C0, b.C1, b.S0, b.S1, s.G.Players[0].HQ, s.G.Players[1].HQ, ray)
}

func TestCard_StormboltRay_DealsThreeToEachKind(t *testing.T) {
	// Covers: FR-TGT-001
	cases := []struct {
		name string
		pick func(s *Scene, b TargetBoard, res *Asset) *Asset
	}{
		{"allied unit", func(s *Scene, b TargetBoard, res *Asset) *Asset { return b.U0 }},
		{"opposing unit in Reserves", func(s *Scene, b TargetBoard, res *Asset) *Asset { return res }},
		{"allied structure", func(s *Scene, b TargetBoard, res *Asset) *Asset { return b.S0 }},
		{"opposing structure", func(s *Scene, b TargetBoard, res *Asset) *Asset { return b.S1 }},
		{"allied Headquarters", func(s *Scene, b TargetBoard, res *Asset) *Asset { return s.G.Players[0].HQ }},
		{"opposing Headquarters", func(s *Scene, b TargetBoard, res *Asset) *Asset { return s.G.Players[1].HQ }},
		{"the Ray itself", func(s *Scene, b TargetBoard, res *Asset) *Asset { return nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScene(t)
			b := s.TargetBoard()
			res := s.Put(1, ZoneReserves, Unit("FoeRes", 1, 5, ability.Keywords{}))
			c := s.Card("Stormbolt Ray")
			StormChoose(s, func() *Asset {
				if w := tc.pick(s, b, res); w != nil {
					return w
				}
				return AssetOf(s.G, c)
			})
			DeployPaid(s, 0, c, ZoneMainTheater, 3, 0)
			want := tc.pick(s, b, res)
			if want == nil {
				want = AssetOf(s.G, c)
			}
			s.WantDamage(want, 3)
			if got := TotalDamage(s.G); got != 3 {
				t.Errorf("only the chosen %s takes the 3 damage: total %d, want 3 (FR-TGT-001)", tc.name, got)
			}
		})
	}
}

func TestCard_StormboltRay_DamageIsNotCombat(t *testing.T) {
	// Covers: FR-REP-004
	t.Run("event", func(t *testing.T) {
		s := NewScene(t)
		b := s.TargetBoard()
		StormChoose(s, func() *Asset { return b.U1 })
		c, _ := stormDeploy(s, 3, 0, ZoneMainTheater)
		evs := DamageTo(s.G.Log, b.U1)
		if len(evs) != 1 {
			t.Fatalf("one non-combat damage event against the chosen unit, got %d (FR-REP-004)", len(evs))
		}
		e, ray := evs[0], AssetOf(s.G, c)
		if e.Source != ray.ID || e.Raw != 3 || e.Amount != 3 || e.Combat {
			t.Errorf("3 non-combat damage whose Source is the Ray's asset: %+v (Ray asset %d)", e, ray.ID)
		}
	})
	t.Run("Stalwart takes the full 3", func(t *testing.T) {
		s := NewScene(t)
		w := s.Put(1, ZoneMainTheater, Unit("Stalwart Wall", 0, 9, ability.Keywords{Stalwart: true}))
		StormChoose(s, func() *Asset { return w })
		stormDeploy(s, 3, 0, ZoneMainTheater)
		s.WantDamage(w, 3)
	})
	t.Run("Resistant and Armor reduce it", func(t *testing.T) {
		s := NewScene(t)
		w := s.Put(1, ZoneMainTheater, Unit("Hardened", 0, 9, ability.Keywords{Resistant: 1, Armor: 1}))
		StormChoose(s, func() *Asset { return w })
		stormDeploy(s, 3, 0, ZoneMainTheater)
		s.WantDamage(w, 1)
		if w.Armor != 0 {
			t.Errorf("Resistant 1 cut 3 to 2 and the 1 Armor absorbed 1 and is spent: Armor %d, want 0 (FR-REP-004)", w.Armor)
		}
	})
}

func TestCard_StormboltRay_LethalDamageKills(t *testing.T) {
	// Covers: FR-LAY-002
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Frail", 1, 3, ability.Keywords{}))
	inst := foe.Inst
	StormChoose(s, func() *Asset { return foe })
	stormDeploy(s, 3, 0, ZoneMainTheater)
	if s.Alive(foe) || !InDiscardPile(s.G.Players[1], inst) {
		t.Errorf("a Health 3 unit taking 3 dies and its card is in its owner's discard pile (FR-LAY-002)")
	}

	s2 := NewScene(t)
	tough := s2.Put(1, ZoneMainTheater, Unit("Tough", 1, 4, ability.Keywords{}))
	StormChoose(s2, func() *Asset { return tough })
	stormDeploy(s2, 3, 0, ZoneMainTheater)
	if !s2.Alive(tough) {
		t.Errorf("a Health 4 unit survives 3 damage (FR-LAY-002)")
	}
	s2.WantDamage(tough, 3)
}

func TestCard_StormboltRay_OpposingHeadquartersToZeroWins(t *testing.T) {
	// Covers: FR-CBT-003
	s := NewScene(t)
	s.G.Players[1].HQ.Damage = 17
	StormChoose(s, func() *Asset { return s.G.Players[1].HQ })
	stormDeploy(s, 3, 0, ZoneMainTheater)
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("an opposing Headquarters at 0 Current Health loses the match: outcome %+v", s.G.Outcome)
	}
}

func TestCard_StormboltRay_WardedOpposingAssetNotOffered(t *testing.T) {
	// Covers: FR-KWD-002h
	s := NewScene(t)
	foeWard := s.Put(1, ZoneMainTheater, Unit("FoeWard", 1, 5, ability.Keywords{Ward: true}))
	allyWard := s.Put(0, ZoneMainTheater, Unit("AllyWard", 1, 5, ability.Keywords{Ward: true}))
	StormChoose(s, func() *Asset { return allyWard })
	c, _ := stormDeploy(s, 3, 0, ZoneMainTheater)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one question, got %d", len(asked))
	}
	WantOptions(t, asked[0], "an opposing Ward asset is not offered; the allied Ward unit is (FR-KWD-002h)",
		allyWard, s.G.Players[0].HQ, s.G.Players[1].HQ, AssetOf(s.G, c))
	s.WantDamage(foeWard, 0)
	s.WantDamage(allyWard, 3)
}

func TestCard_StormboltRay_TimeoutTakesTheFirstOption(t *testing.T) {
	// Covers: FR-MOD-001
	s := NewScene(t)
	b := s.TargetBoard()
	s.Script(0, Answer{Timeout: true})
	stormDeploy(s, 3, 0, ZoneMainTheater)
	if n := len(s.Asked(0)); n != 1 {
		t.Fatalf("asked %d times, want 1", n)
	}
	s.WantDamage(s.G.Players[0].HQ, 3)
	s.WantDamage(s.G.Players[1].HQ, 0)
	s.WantDamage(b.U0, 0)
	if got := TotalDamage(s.G); got != 3 {
		t.Errorf("a timeout deals exactly 3 to exactly one target, the first in fixed order, the choosing player's own Headquarters (FR-MOD-001 sec. 6, SVY-R16): total %d", got)
	}
}

func TestCard_StormboltRay_TargetGoneDealsNothing(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Fleeting", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	s.OnAbilityPlaced(func(int, StackItem) {
		if s.Alive(foe) {
			s.Fx.Remove(foe)
		}
	})
	c, _ := stormDeploy(s, 3, 0, ZoneMainTheater)
	if n := len(DamageEvents(s.G.Log)); n != 0 {
		t.Errorf("a target that left before resolution is skipped and no damage event is logged: %d (FR-TGT-003)", n)
	}
	if AssetOf(s.G, c) == nil {
		t.Errorf("the Ray stays on the battlefield")
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("nothing takes damage: total %d (FR-TGT-003)", got)
	}
}

func TestCard_StormboltRay_SourceGoneStillDeals(t *testing.T) {
	// Covers: FR-TGT-003
	s := NewScene(t)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 5, ability.Keywords{}))
	StormChoose(s, func() *Asset { return foe })
	c := s.Card("Stormbolt Ray")
	s.OnAbilityPlaced(func(int, StackItem) {
		if ray := AssetOf(s.G, c); ray != nil {
			StormKill(s, ray)
		}
	})
	DeployPaid(s, 0, c, ZoneMainTheater, 3, 0)
	if AssetOf(s.G, c) != nil {
		t.Fatalf("setup: the Ray should have left before resolution")
	}
	s.WantDamage(foe, 3)
}

// --- Activating ---

func TestCard_StormboltRay_ReturnsToOwnersHand(t *testing.T) {
	// Covers: FR-ACT-001, FR-ZON-004
	s, r := stormRay(t)
	b := s.TargetBoard()
	s.Script(0)
	s.Do(Activate(r, 0))
	if s.Alive(r) || slices.Contains(s.G.Theater, r) {
		t.Errorf("the Ray leaves the battlefield (FR-ZON-004)")
	}
	p := s.G.Players[0]
	if !InHand(p, r.Inst) {
		t.Errorf("the Ray's card is in its owner's hand (FR-ZON-004)")
	}
	if InDiscardPile(p, r.Inst) {
		t.Errorf("the Ray's card is not in a discard pile (FR-ZON-004)")
	}
	if p.Req != 0 || p.Tac != 0 {
		t.Errorf("the 2 Tactics are spent: pool R%d T%d, want R0 T0 (FR-ACT-001)", p.Req, p.Tac)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("nothing is asked: %d decisions (SVY-R36)", n)
	}
	for _, a := range []*Asset{b.U0, b.S0, b.C0, b.U1, b.S1, b.C1} {
		if !s.Alive(a) || a.Damage != 0 {
			t.Errorf("no other asset changes: %s alive %v damage %d", a, s.Alive(a), a.Damage)
		}
	}
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("no damage is dealt: total %d", got)
	}
}

func TestCard_StormboltRay_CostsPaidBeforeItResolves(t *testing.T) {
	// Covers: FR-ACT-001
	s := NewScene(t)
	r := s.Put(0, ZoneMainTheater, CardWithTrigger(s, "Stormbolt Ray", ExhaustTrigger(DamageOpposingHQ(1))))
	s.SetPool(0, 0, 2)
	places := 0
	var onField, exhausted, returnBelow bool
	var tac int
	s.OnAbilityPlaced(func(int, StackItem) {
		places++
		if places != 2 {
			return
		}
		onField, exhausted, tac = s.Alive(r), r.Exhausted, s.G.Players[0].Tac
		if n := len(s.G.Stack); n >= 2 {
			below := s.G.Stack[n-2]
			returnBelow = below.Kind == StackAbility && len(below.Effect.Steps) == 1 && below.Effect.Steps[0].Op == ability.OpReturnToHand
		}
	})
	s.Do(Activate(r, 0))
	if places != 2 {
		t.Fatalf("the ability and the exhaust trigger are placed, got %d items (SVY-R17)", places)
	}
	if !returnBelow {
		t.Errorf("when the trigger is placed the return is still on the stack below it (FR-ACT-001)")
	}
	if !onField || !exhausted {
		t.Errorf("when the trigger is placed the Ray is still on the battlefield and Exhausted: on battlefield %v, exhausted %v (FR-ACT-001)", onField, exhausted)
	}
	if tac != 0 {
		t.Errorf("the 2 Tactics are paid on declaration: %d left when the trigger is placed (FR-ACT-001)", tac)
	}
	if s.Alive(r) || !InHand(s.G.Players[0], r.Inst) {
		t.Errorf("the return then resolves: the Ray is in its owner's hand (FR-ZON-004)")
	}
}

func TestCard_StormboltRay_GoesToItsOwnersHand(t *testing.T) {
	// Covers: FR-ZON-003
	s := NewScene(t)
	r := s.PutControlled(1, 0, s.Card("Stormbolt Ray"))
	s.SetPool(0, 0, 2)
	s.Do(Activate(r, 0))
	if s.Alive(r) {
		t.Fatalf("the Ray leaves the battlefield (FR-ZON-004)")
	}
	if !InHand(s.G.Players[1], r.Inst) {
		t.Errorf("the card returns to its owner's (player 1's) hand (FR-ZON-003)")
	}
	if InHand(s.G.Players[0], r.Inst) {
		t.Errorf("the card does not go to the controller's hand (FR-ZON-003)")
	}
}

func TestCard_StormboltRay_RedeployedIsNew(t *testing.T) {
	// Covers: FR-ZON-004, FR-SET-004
	s, r := stormRay(t)
	r.Damage = 2
	r.Armor = 1
	c, inst := r.Inst.Card, r.Inst
	s.Do(Activate(r, 0))
	if !InHand(s.G.Players[0], inst) {
		t.Fatalf("setup: the Ray is back in hand")
	}
	hq1 := s.G.Players[1].HQ
	StormChoose(s, func() *Asset { return hq1 })
	s.SetPool(0, 3, 0)
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneMainTheater})
	n := AssetOf(s.G, c)
	if n == nil {
		t.Fatalf("the Ray is deployed again")
	}
	if n.Damage != 0 || n.Armor != 0 || n.Exhausted {
		t.Errorf("a redeployed Ray is a new Readied asset with no damage or Armor: damage %d, armor %d, exhausted %v (FR-ZON-004, FR-SET-004)", n.Damage, n.Armor, n.Exhausted)
	}
	if p := n.Printed(); p.Power != 0 || p.Health != 7 {
		t.Errorf("a redeployed Ray is a 0/7: got %d/%d", p.Power, p.Health)
	}
	s.WantDamage(hq1, 3)
}

func TestCard_StormboltRay_MayActivateTheTurnItDeploys(t *testing.T) {
	// Covers: FR-SET-004
	s := NewScene(t)
	StormChoose(s, func() *Asset { return s.G.Players[1].HQ })
	c, _ := stormDeploy(s, 3, 2, ZoneMainTheater)
	ray := AssetOf(s.G, c)
	if ray == nil {
		t.Fatalf("the Ray is deployed")
	}
	if !OffersActivate(s.G, ray, 0) {
		t.Errorf("a Ray deployed this turn may activate right away: there is no summoning sickness (FR-SET-004)")
	}
}

func TestCard_StormboltRay_NotOfferedWithoutTwoTactics(t *testing.T) {
	// Covers: FR-ACT-001
	s, r := stormRay(t)
	s.SetPool(0, 5, 1)
	if OffersActivate(s.G, r, 0) {
		t.Errorf("with R5 T1 the Ray's T2 cost cannot be paid, so Activate is not offered (FR-ACT-001)")
	}
	s.Reject(Activate(r, 0))
	p := s.G.Players[0]
	if !s.Alive(r) || r.Exhausted || InHand(p, r.Inst) || p.Req != 5 || p.Tac != 1 {
		t.Errorf("a rejected Activate moves nothing: alive %v, exhausted %v, pool R%d T%d (FR-ACT-001)", s.Alive(r), r.Exhausted, p.Req, p.Tac)
	}
}

func TestCard_StormboltRay_NotOfferedWhileExhausted(t *testing.T) {
	// Covers: FR-ACT-002
	s, r := stormRay(t)
	s.SetPool(0, 0, 4)
	r.Exhausted = true
	if OffersActivate(s.G, r, 0) {
		t.Errorf("an Exhausted Ray cannot pay its exhaust cost, so Activate is not offered (FR-ACT-002)")
	}
	s.Reject(Activate(r, 0))
	p := s.G.Players[0]
	if !s.Alive(r) || InHand(p, r.Inst) || p.Tac != 4 {
		t.Errorf("a rejected Activate moves nothing: alive %v, Tactics %d (FR-ACT-002)", s.Alive(r), p.Tac)
	}
}

func TestCard_StormboltRay_GoneBeforeResolutionStaysGone(t *testing.T) {
	// Covers: FR-ZON-004, FR-TGT-003
	s := NewScene(t)
	r := s.Put(0, ZoneMainTheater, CardWithTrigger(s, "Stormbolt Ray", ExhaustTrigger(ability.Step{Op: ability.OpKill, Subject: ability.SubjectSelf})))
	s.SetPool(0, 0, 2)
	s.Do(Activate(r, 0))
	p := s.G.Players[0]
	if s.Alive(r) {
		t.Fatalf("setup: the Ray should be dead")
	}
	if !InDiscardPile(p, r.Inst) {
		t.Errorf("the Ray's card stays in its owner's discard pile (FR-ZON-004)")
	}
	if InHand(p, r.Inst) {
		t.Errorf("a Ray that left the battlefield is not returned to hand: the last-known source is gone (FR-ZON-004, FR-TGT-003)")
	}
}

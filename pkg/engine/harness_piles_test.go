package engine

import (
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"slices"
	"testing"
)

func deckHQ(faction string) *Card {
	return &Card{Name: "Deck HQ " + faction, Type: TypeHeadquarters, Faction: faction, Rarity: "HQ",
		Power: 3, Health: 20, DeployZones: []Zone{ZoneHeadquarters}}
}

func deckCard(name, faction, rarity string) *Card {
	return &Card{Name: name, Type: TypeUnit, Faction: faction, Rarity: rarity, Power: 1, Health: 1,
		DeployZones: []Zone{ZoneReserves, ZoneMainTheater}}
}

func lpInHand(s *scene, inst *Instance) bool { return slices.Contains(s.g.Players[0].Hand, inst) }

func lpInDiscard(s *scene, inst *Instance) bool { return slices.Contains(s.g.Players[0].Discard, inst) }

// lpParts checks the one DecideLook's Parts and returns it.
func lpParts(t *testing.T, s *scene, want []Part) Decision {
	t.Helper()
	looks := ltLooks(s)
	if len(looks) != 1 {
		t.Fatalf("player 0 is asked one DecideLook, got %d (FR-MOD-001 4)", len(looks))
	}
	d := looks[0]
	if !d.Hidden {
		t.Errorf("a look is a hidden decision (FR-MOD-001 1): %+v", d)
	}
	if !slices.Equal(d.Parts, want) {
		t.Errorf("Parts = %+v, want %+v (FR-MOD-001 4, SVY-R60)", d.Parts, want)
	}
	return d
}

var (
	lpDeployOne = ability.LookPart{To: ability.LookDeploy, UpTo: 1, Filter: ltFilter}
	lpHandOne   = ability.LookPart{To: ability.LookHand}
	lpDiscOne   = ability.LookPart{To: ability.LookDiscard}
	lpBottom    = ability.LookPart{To: ability.LookBottom}
)

// ltFilter is "a unit costing 3 or less".
var ltFilter = ability.Filter{Kinds: ability.KindUnit, Stat: ability.StatRequisition, AtMost: 3}

// ltEligible is an eligible unit: Requisition cost 3, printing both zones.
func ltEligible(name string) *Card {
	c := unit(name, 2, 2, ability.Keywords{})
	c.ReqCost = 3
	return c
}

// ltOther is a card no ltFilter look can deploy: a Maneuver.
func ltOther(name string) *Card {
	return maneuver(name, 0, 0, ability.Effect{})
}

func ltLooks(s *scene) []Decision {
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == DecideLook {
			out = append(out, d)
		}
	}
	return out
}

// ltDeck is player 0's deck as indexes into insts, top first.
func ltDeck(s *scene, insts []*Instance) []int {
	var out []int
	for _, d := range s.g.Players[0].Deck {
		out = append(out, slices.Index(insts, d))
	}
	return out
}

// ltWantDeck checks the deck's top-first order, as indexes into insts.
func ltWantDeck(t *testing.T, s *scene, insts []*Instance, why string, want ...int) {
	t.Helper()
	if got := ltDeck(s, insts); !slices.Equal(got, want) {
		t.Errorf("deck top first (indexes of the listed cards) = %v, want %v: %s", got, want, why)
	}
}

// ltAsset is the battlefield asset a card instance became, or nil.
func ltAsset(s *scene, inst *Instance) *Asset {
	for _, a := range s.g.Assets() {
		if a.Inst == inst {
			return a
		}
	}
	return nil
}

func ltOneLook(t *testing.T, s *scene, looked, wantOptions int) Decision {
	t.Helper()
	looks := ltLooks(s)
	if len(looks) != 1 {
		t.Fatalf("player 0 is asked one DecideLook, got %d (FR-MOD-001 4)", len(looks))
	}
	d := looks[0]
	if d.Player != 0 || d.Min != looked || d.Max != looked || !d.Hidden || len(d.Options) != wantOptions ||
		len(d.Parts) != 2 || d.Parts[0].Label != "Deploy for free" || d.Parts[1].Label != "Bottom of your deck" {
		t.Fatalf("one hidden partition of the %d looked cards into Deploy for free and Bottom of your deck, %d options: %+v (FR-MOD-001 4)", looked, wantOptions, d)
	}
	return d
}

// ltLookEvent is the recorded decision of the DecideLook, or nil.
func ltLookEvent(s *scene) *DecisionRecord {
	for _, e := range eventsOfKind(s.g.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == DecideLook.String() {
			return e.Decision
		}
	}
	return nil
}

var (
	ppAllyUnitCards = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}
	ppOppHQ         = []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}}
)

// ppPick is "[op] a card picked from a discard pile", picked as the step resolves.
func ppPick(op ability.Op, f ability.Filter, upTo int) ability.Step {
	return ability.Step{Op: op, Subject: ability.SubjectPick, Filter: f, UpTo: upTo, Bottom: op == ability.OpPutOnDeck}
}

// ppScript installs a chooser for seat 0. It says yes to "you may", takes the
// first option of any target question, and answers each pick question from
// picks in order (a timeout once they run out).
func (s *scene) ppScript(picks ...Answer) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[0] = nil
	next := 0
	s.fx.SetChooser(0, func(_ *Game, d Decision) Answer {
		s.asks[0] = append(s.asks[0], d)
		switch d.Kind {
		case DecideOptional:
			return yes
		case DecidePick:
			if next >= len(picks) {
				return Answer{Timeout: true}
			}
			next++
			return picks[next-1]
		}
		return Answer{Picks: []int{0}}
	})
}

// ppRefs returns the option refs in option order (unlike refs, which sorts).
func ppRefs(d Decision) []int {
	out := make([]int, len(d.Options))
	for i, o := range d.Options {
		out[i] = o.Ref
	}
	return out
}

func ppInstIDs(is ...*Instance) []int {
	out := make([]int, len(is))
	for i, in := range is {
		out[i] = in.ID
	}
	return out
}

func ppPicks(s *scene) []Decision {
	var out []Decision
	for _, d := range s.asked(0) {
		if d.Kind == DecidePick {
			out = append(out, d)
		}
	}
	return out
}

// ptSlot is one "chosen unit card in your discard pile" target slot.
func ptSlot(upTo int) ability.Target {
	return ability.Target{Filter: ppAllyUnitCards, UpTo: upTo}
}

// ptStep is "[op] chosen <slot>".
func ptStep(op ability.Op, slot int) ability.Step {
	return ability.Step{Op: op, Subject: ability.SubjectTarget, Target: slot, Bottom: op == ability.OpPutOnDeck}
}

// ptPlaceHook runs fn each time an ability item is placed on the stack, with the
// number of decisions seat 0 had been asked by then and a copy of the item.
func (s *scene) ptPlaceHook(fn func(asked int, it StackItem)) {
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind != "place" || len(s.g.Stack) == 0 {
			return
		}
		if top := s.g.Stack[len(s.g.Stack)-1]; top.Kind == StackAbility {
			fn(len(s.asked(0)), *top)
		}
	}
	s.fx.SetObserver(r)
}

func ptLast(is []*Instance) *Instance {
	if len(is) == 0 {
		return nil
	}
	return is[len(is)-1]
}

// pileTrigger is one "When this card is put into your discard pile from your
// hand, <steps>" ability.
func pileTrigger(optional bool, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDiscardedFromHand, ActiveZone: ability.ZoneDiscard,
		Optional: optional, Effect: ability.Effect{Steps: steps}}
}

// byKind installs a chooser for seat p that records every decision and
// answers with fn.
func (s *scene) byKind(p PlayerID, fn func(d Decision) Answer) {
	if s.asks == nil {
		s.asks = map[PlayerID][]Decision{}
	}
	s.asks[p] = nil
	s.fx.SetChooser(p, func(_ *Game, d Decision) Answer {
		s.asks[p] = append(s.asks[p], d)
		return fn(d)
	})
}

// yesAndTimeouts accepts every optional question and lets everything else
// (an order, a hand pick, a target) time out.
func yesAndTimeouts(d Decision) Answer {
	if d.Kind == DecideOptional {
		return Answer{Picks: []int{0}}
	}
	return Answer{Timeout: true}
}

func askedKind(s *scene, p PlayerID, k DecisionKind) []Decision {
	var out []Decision
	for _, d := range s.asked(p) {
		if d.Kind == k {
			out = append(out, d)
		}
	}
	return out
}

// onField returns the battlefield asset of inst, or nil.
func onField(g *Game, inst *Instance) *Asset {
	lists := [][]*Asset{g.Theater}
	for _, p := range g.Players {
		lists = append(lists, []*Asset{p.HQ}, p.Reserves)
	}
	for _, list := range lists {
		for _, a := range list {
			if a != nil && a.Inst == inst {
				return a
			}
		}
	}
	return nil
}

// placeSeq is the Seq of the first place event naming card at stack depth
// depth (0: any depth), or 0.
func placeSeq(s *scene, card string, depth int) int {
	for _, e := range s.g.Log {
		if e.Kind == "place" && e.Card == card && (depth == 0 || e.Amount == depth) {
			return e.Seq
		}
	}
	return 0
}

func pileLogPlaces(s *scene, card string) int {
	n := 0
	for _, e := range s.g.Log {
		if e.Kind == "place" && e.Card == card {
			n++
		}
	}
	return n
}

// enactWith gives player 0 an empty hand, then the given cards in order, then
// a costless Maneuver with no targets whose steps are st, and enacts it. It
// returns the instances of the given cards.
func (s *scene) enactWith(hand []*Card, st ...ability.Step) []*Instance {
	s.t.Helper()
	s.g.Players[0].Hand = nil
	insts := make([]*Instance, len(hand))
	for i, c := range hand {
		insts[i] = s.give(0, c)
	}
	m := s.give(0, maneuver("Purge", 0, 0, steps(st...)))
	s.do(enactAction(m))
	return insts
}

func searchStep() ability.Step { return ability.Step{Op: ability.OpSearchDeck} }

// searcher puts a unit on p's Main Theater whose only ability exhausts it to run steps.
func (s *scene) searcher(p PlayerID, ss ...ability.Step) *Asset {
	return s.put(p, ZoneMainTheater, actUnit("Searcher", nil, actAbility([]ability.Cost{actExhaust}, ss...)))
}

// namedDeck replaces p's deck with n distinct cards, "Card 0" on top.
func (s *scene) namedDeck(p PlayerID, n int) []*Instance {
	s.g.Players[p].Deck = nil
	cards := make([]*Card, n)
	for i := range cards {
		cards[i] = unit(fmt.Sprintf("Card %d", i), 1, 1, ability.Keywords{})
	}
	return s.onTop(p, cards...)
}

func instIDs(xs []*Instance) []int {
	out := []int{}
	for _, x := range xs {
		out = append(out, x.ID)
	}
	return out
}

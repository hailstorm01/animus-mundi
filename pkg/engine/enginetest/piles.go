package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"slices"
	"testing"
)

// DeckHQ is a 3/20 Headquarters of the given faction, named "Deck HQ" and the faction, with rarity "HQ".
func DeckHQ(faction string) *engine.Card {
	return &engine.Card{Name: "Deck HQ " + faction, Type: engine.TypeHeadquarters, Faction: faction, Rarity: "HQ",
		Power: 3, Health: 20, DeployZones: []engine.Zone{engine.ZoneHeadquarters}}
}

// DeckCard is a 1/1 unit named name, of the given faction and rarity, deployable to Reserves or the Main Theater.
func DeckCard(name, faction, rarity string) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeUnit, Faction: faction, Rarity: rarity, Power: 1, Health: 1,
		DeployZones: []engine.Zone{engine.ZoneReserves, engine.ZoneMainTheater}}
}

// WantLookParts checks the one DecideLook's Parts and returns it.
func WantLookParts(t *testing.T, s *Scene, want []engine.Part) engine.Decision {
	t.Helper()
	looks := AskedKind(s, 0, engine.DecideLook)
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

// Look parts, in the forms the look tests print them.
var (
	// DeployOnePart is "deploy up to one unit costing 3 or less (UnitUpToCost3) for free".
	DeployOnePart = ability.LookPart{To: ability.LookDeploy, UpTo: 1, Filter: UnitUpToCost3}
	// HandOnePart is "put one card into your hand".
	HandOnePart = ability.LookPart{To: ability.LookHand}
	// DiscardOnePart is "put one card into your discard pile".
	DiscardOnePart = ability.LookPart{To: ability.LookDiscard}
	// BottomPart is "put the rest on the bottom of your deck"; as the last part it takes what the others leave.
	BottomPart = ability.LookPart{To: ability.LookBottom}
)

// UnitUpToCost3 is "a unit costing 3 or less".
var UnitUpToCost3 = ability.Filter{Kinds: ability.KindUnit, Stat: ability.StatRequisition, AtMost: 3}

// Cost3Unit is a 2/2 unit named name that UnitUpToCost3 matches: Requisition
// cost 3, deployable to Reserves or the Main Theater.
func Cost3Unit(name string) *engine.Card {
	c := Unit(name, 2, 2, ability.Keywords{})
	c.ReqCost = 3
	return c
}

// BlankManeuver is a costless Maneuver named name with no effect, which no unit
// filter matches.
func BlankManeuver(name string) *engine.Card {
	return Maneuver(name, 0, 0, ability.Effect{})
}

// deckIndexes is player 0's deck as indexes into insts, top first.
func deckIndexes(s *Scene, insts []*engine.Instance) []int {
	var out []int
	for _, d := range s.G.Players[0].Deck {
		out = append(out, slices.Index(insts, d))
	}
	return out
}

// WantDeckOrder checks the deck's top-first order, as indexes into insts.
func WantDeckOrder(t *testing.T, s *Scene, insts []*engine.Instance, why string, want ...int) {
	t.Helper()
	if got := deckIndexes(s, insts); !slices.Equal(got, want) {
		t.Errorf("deck top first (indexes of the listed cards) = %v, want %v: %s", got, want, why)
	}
}

// WantOneLook fails unless the one DecideLook asked of player 0 is hidden, looks at
// looked cards, has wantOptions options and splits them into "Deploy for free" and
// "Bottom of your deck". It returns the decision.
func WantOneLook(t *testing.T, s *Scene, looked, wantOptions int) engine.Decision {
	t.Helper()
	looks := AskedKind(s, 0, engine.DecideLook)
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

// LookRecord is the recorded decision of the DecideLook, or nil.
func LookRecord(s *Scene) *engine.DecisionRecord {
	for _, e := range EventsOfKind(s.G.Log, "decision") {
		if e.Decision != nil && e.Decision.Kind == engine.DecideLook.String() {
			return e.Decision
		}
	}
	return nil
}

var (
	// UnitInDiscard matches an allied unit card in the discard pile.
	UnitInDiscard = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}
	// OneOpposingHQ is one chosen opposing Headquarters, as an effect's targets.
	OneOpposingHQ = []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindHeadquarters}}}
)

// PickStep is "[op] a card picked from a discard pile", picked as the step
// resolves. f says which cards, upTo how many (0: exactly one), and OpPutOnDeck
// puts them on the bottom of the deck.
func PickStep(op ability.Op, f ability.Filter, upTo int) ability.Step {
	return ability.Step{Op: op, Subject: ability.SubjectPick, Filter: f, UpTo: upTo, Bottom: op == ability.OpPutOnDeck}
}

// ScriptPicks installs a chooser for seat 0 and records every Decision. It
// says yes to "you may", answers each pick question from picks in order (a
// timeout once they run out) and takes the first option of any other question.
func (s *Scene) ScriptPicks(picks ...engine.Answer) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	next := 0
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		switch d.Kind {
		case engine.DecideOptional:
			return Yes
		case engine.DecidePick:
			if next >= len(picks) {
				return engine.Answer{Timeout: true}
			}
			next++
			return picks[next-1]
		}
		return engine.Answer{Picks: []int{0}}
	})
}

// InstIDs returns the IDs of is in the order given (SortedCopy sorts them).
func InstIDs(is ...*engine.Instance) []int {
	out := make([]int, len(is))
	for i, in := range is {
		out[i] = in.ID
	}
	return out
}

// UnitInDiscardTarget is one "chosen unit card in your discard pile" target slot.
func UnitInDiscardTarget(upTo int) ability.Target {
	return ability.Target{Filter: UnitInDiscard, UpTo: upTo}
}

// TargetStep is "[op] chosen <slot>".
func TargetStep(op ability.Op, slot int) ability.Step {
	return ability.Step{Op: op, Subject: ability.SubjectTarget, Target: slot, Bottom: op == ability.OpPutOnDeck}
}

// OnAbilityPlaced runs fn each time an ability item is placed on the stack, with the
// number of decisions seat 0 had been asked by then and a copy of the item.
func (s *Scene) OnAbilityPlaced(fn func(asked int, it engine.StackItem)) {
	r := &Recorder{}
	r.OnEvent = func(e engine.Event) {
		if e.Kind != "place" || len(s.G.Stack) == 0 {
			return
		}
		if top := s.G.Stack[len(s.G.Stack)-1]; top.Kind == engine.StackAbility {
			fn(len(s.Asked(0)), *top)
		}
	}
	s.Fx.SetObserver(r)
}

// LastInstance returns the last of is, or nil if there are none.
func LastInstance(is []*engine.Instance) *engine.Instance {
	if len(is) == 0 {
		return nil
	}
	return is[len(is)-1]
}

// PileTrigger is one "When this card is put into your discard pile from your
// hand, <steps>" ability.
func PileTrigger(optional bool, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDiscardedFromHand, ActiveZone: ability.ZoneDiscard,
		Optional: optional, Effect: ability.Effect{Steps: steps}}
}

// ByKind installs a chooser for seat p that records every decision and
// answers with fn.
func (s *Scene) ByKind(p engine.PlayerID, fn func(d engine.Decision) engine.Answer) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[p] = nil
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[p] = append(s.Asks[p], d)
		return fn(d)
	})
}

// YesAndTimeouts accepts every optional question and lets everything else
// (an order, a hand pick, a target) time out.
func YesAndTimeouts(d engine.Decision) engine.Answer {
	if d.Kind == engine.DecideOptional {
		return engine.Answer{Picks: []int{0}}
	}
	return engine.Answer{Timeout: true}
}

// AskedKind returns the decisions of kind k that seat p's scripted chooser was asked, in order.
func AskedKind(s *Scene, p engine.PlayerID, k engine.DecisionKind) []engine.Decision {
	var out []engine.Decision
	for _, d := range s.Asked(p) {
		if d.Kind == k {
			out = append(out, d)
		}
	}
	return out
}

// OnField returns the battlefield asset of inst, or nil.
func OnField(g *engine.Game, inst *engine.Instance) *engine.Asset {
	for _, a := range g.Assets() {
		if a.Inst == inst {
			return a
		}
	}
	return nil
}

// PlaceSeq is the Seq of the first place event naming card at stack depth
// depth (0: any depth), or 0.
func PlaceSeq(s *Scene, card string, depth int) int {
	for _, e := range s.G.Log {
		if e.Kind == "place" && e.Card == card && (depth == 0 || e.Amount == depth) {
			return e.Seq
		}
	}
	return 0
}

// PileLogPlaces counts the place events logged for the card named card.
func PileLogPlaces(s *Scene, card string) int {
	n := 0
	for _, e := range s.G.Log {
		if e.Kind == "place" && e.Card == card {
			n++
		}
	}
	return n
}

// EnactWith gives player 0 an empty hand, then the given cards in order, then
// a costless Maneuver with no targets whose steps are st, and enacts it. It
// returns the instances of the given cards.
func (s *Scene) EnactWith(hand []*engine.Card, st ...ability.Step) []*engine.Instance {
	s.T.Helper()
	s.G.Players[0].Hand = nil
	insts := make([]*engine.Instance, len(hand))
	for i, c := range hand {
		insts[i] = s.Give(0, c)
	}
	m := s.Give(0, Maneuver("Purge", 0, 0, Steps(st...)))
	s.Do(EnactAction(m))
	return insts
}

// SearchStep is a step searching the deck (OpSearchDeck).
func SearchStep() ability.Step { return ability.Step{Op: ability.OpSearchDeck} }

// Searcher puts a unit on p's Main Theater whose only ability exhausts it to run steps.
func (s *Scene) Searcher(p engine.PlayerID, ss ...ability.Step) *engine.Asset {
	return s.Put(p, engine.ZoneMainTheater, ActivatedUnit("Searcher", nil, ActivatedAbility([]ability.Cost{ExhaustSelfCost}, ss...)))
}

// NamedDeck replaces p's deck with n distinct cards, "Card 0" on top.
func (s *Scene) NamedDeck(p engine.PlayerID, n int) []*engine.Instance {
	s.G.Players[p].Deck = nil
	cards := make([]*engine.Card, n)
	for i := range cards {
		cards[i] = Unit(fmt.Sprintf("Card %d", i), 1, 1, ability.Keywords{})
	}
	return s.OnTop(p, cards...)
}

// InDiscardPile reports whether inst is in p's discard pile.
func InDiscardPile(p *engine.Player, inst *engine.Instance) bool {
	for _, d := range p.Discard {
		if d == inst {
			return true
		}
	}
	return false
}

// RemnantChooser installs a chooser for seat p that records every decision.
// A hand question is answered with the pick (the first option when pick is
// nil), an optional question with opt, a target question with the option
// naming target (when set), and anything else times out.
func RemnantChooser(s *Scene, p engine.PlayerID, pick *engine.Instance, opt engine.Answer, target *engine.Asset) {
	s.ByKind(p, func(d engine.Decision) engine.Answer {
		switch d.Kind {
		case engine.DecideHand:
			if pick == nil {
				return engine.Answer{Picks: []int{0}}
			}
			for i, o := range d.Options {
				if o.Ref == pick.ID {
					return engine.Answer{Picks: []int{i}}
				}
			}
		case engine.DecideOptional:
			return opt
		case engine.DecideTarget:
			if target != nil {
				for i, o := range d.Options {
					if o.Ref == target.ID {
						return engine.Answer{Picks: []int{i}}
					}
				}
			}
		}
		return engine.Answer{Timeout: true}
	})
}

// RemnantOrdersScene gives player 0 a hand of the cards named orders and
// remnant, a pool of R0 T2 and three vanilla cards on top of the deck, then
// enacts the orders, discarding the remnant and answering the optional question
// with opt. It returns the scene, the orders, the remnant and the drawn cards.
func RemnantOrdersScene(t *testing.T, orders, remnant string, opt engine.Answer) (*Scene, *engine.Instance, *engine.Instance, []*engine.Instance) {
	t.Helper()
	s := NewScene(t)
	g0 := s.G.Players[0]
	g0.Hand = nil
	ord := s.Give(0, s.Card(orders))
	rem := s.Give(0, s.Card(remnant))
	g0.Req, g0.Tac = 0, 2
	deck := s.OnTop(0, Vanilla("D1", "D2", "D3")...)
	RemnantChooser(s, 0, rem, opt, nil)
	s.Script(1)
	s.Do(EnactAction(ord))
	return s, ord, rem, deck
}

// RemnantExhaustedInReserves reports whether inst is an Exhausted asset in p's
// Reserves, under p, and not in p's discard pile.
func RemnantExhaustedInReserves(s *Scene, p engine.PlayerID, inst *engine.Instance) bool {
	a := OnField(s.G, inst)
	return a != nil && a.Controller == p && a.Zone == engine.ZoneReserves && a.Exhausted &&
		!slices.Contains(s.G.Players[p].Discard, inst)
}

// ScriptLook scripts seat 0: a DecideLook is answered with the options labelled
// look, each picked in the order given (a timeout when look is empty); any other
// decision picks its first option.
func ScriptLook(s *Scene, look []string) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[0] = nil
	s.Fx.SetChooser(0, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[0] = append(s.Asks[0], d)
		if d.Kind != engine.DecideLook {
			return engine.Answer{Picks: []int{0}}
		}
		if len(look) == 0 {
			return engine.Answer{Timeout: true}
		}
		var picks []int
		for _, l := range look {
			found := false
			for i, o := range d.Options {
				if o.Label == l {
					picks = append(picks, i)
					found = true
					break
				}
			}
			if !found {
				s.T.Errorf("no DecideLook option is labelled %q; options: %v", l, Labels(d))
				return engine.Answer{Timeout: true}
			}
		}
		return engine.Answer{Picks: picks}
	})
}

// LookScene gives player 0 exactly the deck deckOf returns (first card on top)
// and the card named party with exactly R0 T2, scripts the look, and enacts the
// card. setup, if any, runs before the enactment.
func LookScene(t *testing.T, party string, deckOf func(s *Scene) []*engine.Card, look []string, setup func(s *Scene)) (*Scene, []*engine.Instance, *engine.Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, deckOf(s)...)
	if setup != nil {
		setup(s)
	}
	man := s.Give(0, s.Card(party))
	s.SetPool(0, 0, 2)
	ScriptLook(s, look)
	s.Do(EnactAction(man))
	return s, insts, man
}

// RealDeck builds a deck of real cards by name; "X" is a filler Maneuver.
func RealDeck(names ...string) func(s *Scene) []*engine.Card {
	return func(s *Scene) []*engine.Card {
		var cs []*engine.Card
		for _, n := range names {
			if n == "X" {
				cs = append(cs, BlankManeuver("X"))
			} else {
				cs = append(cs, s.Card(n))
			}
		}
		return cs
	}
}

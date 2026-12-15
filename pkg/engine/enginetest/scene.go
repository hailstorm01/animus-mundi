package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"animus-mundi/pkg/engine/internal/access"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// Scenario helpers. Rules tests are named TestFR_<DOM>_<NNN>_<Behavior> so
// `cardtown lint rules` can trace them back to docs/frd/01_Game_Rules_FRD.md.

func Hq(power, health int) *engine.Card {
	return &engine.Card{Name: fmt.Sprintf("Test HQ %d/%d", power, health), Type: engine.TypeHeadquarters,
		Power: power, Health: health, ReqYield: 1, TacYield: 2, DeployZones: []engine.Zone{engine.ZoneHeadquarters}}
}

func Unit(name string, power, health int, kw ability.Keywords) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeUnit, Power: power, Health: health, ReqYield: 1, TacYield: 1,
		DeployZones: []engine.Zone{engine.ZoneReserves, engine.ZoneMainTheater}, Keywords: kw}
}

func Structure(name string, power, health int, kw ability.Keywords) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeStructure, Power: power, Health: health, ReqYield: 2, TacYield: 2,
		DeployZones: []engine.Zone{engine.ZoneMainTheater}, Keywords: kw}
}

func Filler(n int) []*engine.Card {
	out := make([]*engine.Card, n)
	for i := range out {
		out[i] = Unit("Filler", 1, 1, ability.Keywords{})
	}
	return out
}

type Scene struct {
	T  *testing.T
	G  *engine.Game
	Fx *engine.Fixture

	Asks map[engine.PlayerID][]engine.Decision // decisions put to each seat's scripted chooser
}

// NewScene starts a match where player 0 takes Turn 1, both HQs are 3/20 and
// both decks hold 20 vanilla 1/1 fillers.
func NewScene(t *testing.T) *Scene {
	t.Helper()
	g, err := engine.NewGame(engine.Config{
		Seed:      1,
		Decks:     [2]engine.DeckList{{HQ: Hq(3, 20), Main: Filler(20)}, {HQ: Hq(3, 20), Main: Filler(20)}},
		PlayFirst: func(decider engine.PlayerID) bool { return decider == 0 },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &Scene{T: t, G: g, Fx: g.Fixture(access.Key{})}
}

// Put places a Readied asset directly onto the battlefield, bypassing the stack.
func (s *Scene) Put(p engine.PlayerID, zone engine.Zone, c *engine.Card) *engine.Asset {
	a := &engine.Asset{ID: s.Fx.NewID(), Inst: &engine.Instance{ID: s.Fx.NewID(), Card: c, Owner: p}, Controller: p, Armor: c.Keywords.Armor}
	s.Fx.Place(a, zone)
	return a
}

// PutScratch places a face-down, Exhausted Scratch Company in p's Reserves,
// built as the kernel's Deploy Scratch Company does, and returns it.
func (s *Scene) PutScratch(p engine.PlayerID) *engine.Asset {
	a := &engine.Asset{ID: s.Fx.NewID(), Inst: &engine.Instance{ID: s.Fx.NewID(), Card: Unit("Filler", 1, 1, ability.Keywords{}), Owner: p},
		Controller: p, FaceDown: true, Exhausted: true}
	s.Fx.Place(a, engine.ZoneReserves)
	return a
}

// OnTop puts new instances of cards on top of p's deck, cards[0] on top.
func (s *Scene) OnTop(p engine.PlayerID, cards ...*engine.Card) []*engine.Instance {
	insts := make([]*engine.Instance, len(cards))
	for i, c := range cards {
		insts[i] = &engine.Instance{ID: s.Fx.NewID(), Card: c, Owner: p}
	}
	pl := s.G.Players[p]
	pl.Deck = append(append([]*engine.Instance{}, insts...), pl.Deck...)
	return insts
}

// InDiscard puts new instances of cards on top of p's discard pile, in order.
// It is setup: it appends directly and fires no enters-discard trigger.
func (s *Scene) InDiscard(p engine.PlayerID, cards ...*engine.Card) []*engine.Instance {
	insts := make([]*engine.Instance, len(cards))
	for i, c := range cards {
		insts[i] = &engine.Instance{ID: s.Fx.NewID(), Card: c, Owner: p}
		s.G.Players[p].Discard = append(s.G.Players[p].Discard, insts[i])
	}
	return insts
}

// Give puts a card into p's hand.
func (s *Scene) Give(p engine.PlayerID, c *engine.Card) *engine.Instance {
	inst := &engine.Instance{ID: s.Fx.NewID(), Card: c, Owner: p}
	s.G.Players[p].Hand = append(s.G.Players[p].Hand, inst)
	return inst
}

// GivePaid gives p the card c, sets p's pool to req Requisition and tac
// Tactics, and returns its hand instance. It doesn't enact or deploy, so a test
// can script its choices first.
func (s *Scene) GivePaid(p engine.PlayerID, c *engine.Card, req, tac int) *engine.Instance {
	s.T.Helper()
	inst := s.Give(p, c)
	s.SetPool(p, req, tac)
	return inst
}

// DeployPaid gives p the card c, sets p's pool to req Requisition and tac
// Tactics, deploys it from hand to zone z, and returns its hand instance.
func (s *Scene) DeployPaid(p engine.PlayerID, c *engine.Card, z engine.Zone, req, tac int) *engine.Instance {
	s.T.Helper()
	inst := s.GivePaid(p, c, req, tac)
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: p, Card: inst.ID, Zone: z})
	return inst
}

// HandOf empties p's hand and gives p n known vanilla cards.
func (s *Scene) HandOf(p engine.PlayerID, n int) []*engine.Instance {
	s.G.Players[p].Hand = nil
	out := make([]*engine.Instance, n)
	for i := range out {
		out[i] = s.Give(p, Unit("Hand Card", 1, 1, ability.Keywords{}))
	}
	return out
}

// AtPlace makes the game's observer a recorder that runs f once, at the first
// place event that match accepts (a nil match accepts any): the moment an item
// goes on the stack, so f acts in response, before the item resolves.
func (s *Scene) AtPlace(match func(engine.Event) bool, f func()) {
	done := false
	s.Fx.SetObserver(&Recorder{OnEvent: func(e engine.Event) {
		if done || e.Kind != engine.EventPlace || (match != nil && !match(e)) {
			return
		}
		done = true
		f()
	}})
}

func (s *Scene) Do(a engine.Action) {
	s.T.Helper()
	if err := s.G.Apply(a); err != nil {
		s.T.Fatalf("%s rejected: %v", a.Kind, err)
	}
}

func (s *Scene) Reject(a engine.Action) {
	s.T.Helper()
	if err := s.G.Apply(a); !errors.Is(err, engine.ErrIllegal) {
		s.T.Fatalf("%s should be illegal, got err=%v", a.Kind, err)
	}
}

func (s *Scene) Attack(att, def *engine.Asset) engine.Action {
	return engine.Action{Kind: engine.ActAttack, Player: att.Controller, Asset: att.ID, Target: def.ID}
}

func (s *Scene) EndTurn() { s.Do(engine.Action{Kind: engine.ActEndTurn, Player: s.G.Active}) }

// MoveTo moves battlefield asset a to zone z (Main Theater or Reserves),
// keeping the zone lists consistent. It sets state and asserts nothing.
func (s *Scene) MoveTo(a *engine.Asset, z engine.Zone) {
	s.Fx.Remove(a)
	s.Fx.Place(a, z)
}

func (s *Scene) Alive(a *engine.Asset) bool { return s.G.Asset(a.ID) != nil }

func (s *Scene) WantDamage(a *engine.Asset, want int) {
	s.T.Helper()
	if a.Damage != want {
		s.T.Errorf("%s damage = %d, want %d", a, a.Damage, want)
	}
}

var (
	realCardsOnce sync.Once
	realCards     map[string]*engine.Card
	realCardsErr  error
)

// RealCard returns a shallow copy of the named card from data/cards, loaded
// once per test binary. It finds data/cards from this source file, not from the
// test's working directory.
func RealCard(name string) (*engine.Card, error) {
	realCardsOnce.Do(func() {
		_, here, _, _ := runtime.Caller(0)
		root := filepath.Join(filepath.Dir(here), "..", "..", "..")
		realCards, realCardsErr = engine.LoadCards(filepath.Join(root, "data", "cards"))
	})
	if realCardsErr != nil {
		return nil, realCardsErr
	}
	c, ok := realCards[name]
	if !ok {
		return nil, fmt.Errorf("RealCard: no card named %q in data/cards", name)
	}
	cp := *c
	return &cp, nil
}

// Card returns the real repository card, or fails the test.
func (s *Scene) Card(name string) *engine.Card {
	s.T.Helper()
	c, err := RealCard(name)
	if err != nil {
		s.T.Fatalf("%v", err)
	}
	return c
}

// CardWithTrigger returns a copy of the real named card whose definition's
// triggers also hold trig. The shared definition is not changed. With an
// ExhaustTrigger, paying the card's exhaust cost fires trig, so it is placed on
// top of the ability and resolves first (FR-TRN-003a, SVY-R17).
func (s *Scene) CardWithTrigger(name string, trig ability.Trigger) *engine.Card {
	s.T.Helper()
	c := s.Card(name)
	if c.Ability == nil {
		s.T.Fatalf("%s has no executable definition", name)
	}
	d := *c.Ability
	d.Triggers = append(append([]ability.Trigger(nil), d.Triggers...), trig)
	c.Ability = &d
	return c
}

// Script installs a chooser for seat p that returns answers in order and
// records every Decision it is asked. Asked past the end of the script, it
// reports an error naming the prompt and returns a timeout.
func (s *Scene) Script(p engine.PlayerID, answers ...engine.Answer) {
	if s.Asks == nil {
		s.Asks = map[engine.PlayerID][]engine.Decision{}
	}
	s.Asks[p] = nil
	next := 0
	s.Fx.SetChooser(p, func(_ *engine.Game, d engine.Decision) engine.Answer {
		s.Asks[p] = append(s.Asks[p], d)
		if next >= len(answers) {
			s.T.Errorf("player %d chooser asked past the end of its script: %q", p, d.Prompt)
			return engine.Answer{Timeout: true}
		}
		next++
		return answers[next-1]
	})
}

// Asked returns the decisions seat p's scripted chooser was asked, in order.
func (s *Scene) Asked(p engine.PlayerID) []engine.Decision { return s.Asks[p] }

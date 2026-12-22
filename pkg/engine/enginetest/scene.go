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

// Hq is a Headquarters card named "Test HQ <power>/<health>" with that power and
// health, yielding 1 Requisition and 2 Tactics.
func Hq(power, health int) *engine.Card {
	return &engine.Card{Name: fmt.Sprintf("Test HQ %d/%d", power, health), Type: engine.TypeHeadquarters,
		Power: power, Health: health, ReqYield: 1, TacYield: 2, DeployZones: []engine.Zone{engine.ZoneHeadquarters}}
}

// Unit is a unit card named name with the given power, health and keywords,
// yielding 1 Requisition and 1 Tactics and deployable to Reserves or the Main Theater.
func Unit(name string, power, health int, kw ability.Keywords) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeUnit, Power: power, Health: health, ReqYield: 1, TacYield: 1,
		DeployZones: []engine.Zone{engine.ZoneReserves, engine.ZoneMainTheater}, Keywords: kw}
}

// Structure is a structure card named name with the given power, health and
// keywords, yielding 2 Requisition and 2 Tactics and deployable to the Main Theater only.
func Structure(name string, power, health int, kw ability.Keywords) *engine.Card {
	return &engine.Card{Name: name, Type: engine.TypeStructure, Power: power, Health: health, ReqYield: 2, TacYield: 2,
		DeployZones: []engine.Zone{engine.ZoneMainTheater}, Keywords: kw}
}

// Filler returns n vanilla 1/1 units named "Filler".
func Filler(n int) []*engine.Card {
	out := make([]*engine.Card, n)
	for i := range out {
		out[i] = Unit("Filler", 1, 1, ability.Keywords{})
	}
	return out
}

// Scene is a match under test: the testing.T, the game, its fixture and the
// decisions each seat's scripted chooser was asked.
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
	return sceneWith(t, Hq(3, 20), Hq(3, 20))
}

// HqScene starts a match like NewScene, but with the named real
// Headquarters cards in seats 0 and 1. It sets state and asserts nothing.
func HqScene(t *testing.T, hq0, hq1 string) *Scene {
	t.Helper()
	var hqs [2]*engine.Card
	for i, name := range []string{hq0, hq1} {
		c, err := RealCard(name)
		if err != nil {
			t.Fatal(err)
		}
		hqs[i] = c
	}
	return sceneWith(t, hqs[0], hqs[1])
}

// sceneWith starts the match of NewScene and HqScene with the given
// Headquarters cards in seats 0 and 1.
func sceneWith(t *testing.T, hq0, hq1 *engine.Card) *Scene {
	t.Helper()
	g, err := engine.NewGame(engine.Config{
		Seed:      1,
		Decks:     [2]engine.DeckList{{HQ: hq0, Main: Filler(20)}, {HQ: hq1, Main: Filler(20)}},
		PlayFirst: func(decider engine.PlayerID) bool { return decider == 0 },
	})
	if err != nil {
		t.Fatal(err)
	}
	return SceneOf(t, g)
}

// SceneOf wraps g, a match the test started itself with engine.NewGame, in a
// Scene. NewScene and HqScene are for a test that needs no match of its own.
func SceneOf(t *testing.T, g *engine.Game) *Scene {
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

// Do applies a and fails the test if it is rejected.
func (s *Scene) Do(a engine.Action) {
	s.T.Helper()
	if err := s.G.Apply(a); err != nil {
		s.T.Fatalf("%s rejected: %v", a.Kind, err)
	}
}

// Reject applies a and fails the test unless it is rejected as illegal.
func (s *Scene) Reject(a engine.Action) {
	s.T.Helper()
	if err := s.G.Apply(a); !errors.Is(err, engine.ErrIllegal) {
		s.T.Fatalf("%s should be illegal, got err=%v", a.Kind, err)
	}
}

// Attack is the action of att's controller attacking def with att; it applies nothing.
func (s *Scene) Attack(att, def *engine.Asset) engine.Action {
	return engine.Action{Kind: engine.ActAttack, Player: att.Controller, Asset: att.ID, Target: def.ID}
}

// EndTurn has the active player end the turn.
func (s *Scene) EndTurn() { s.Do(engine.Action{Kind: engine.ActEndTurn, Player: s.G.Active}) }

// MoveTo moves battlefield asset a to zone z (Main Theater or Reserves),
// keeping the zone lists consistent. It sets state and asserts nothing.
func (s *Scene) MoveTo(a *engine.Asset, z engine.Zone) {
	s.Fx.Remove(a)
	s.Fx.Place(a, z)
}

// Alive reports whether a is still in the game.
func (s *Scene) Alive(a *engine.Asset) bool { return s.G.Asset(a.ID) != nil }

// WantDamage fails unless a has want damage counters.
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

// CaptainBoard is player 1's Captain in the Main Theater facing player 0 (the
// active player), with units, structures and Reserves assets of both sides.
type CaptainBoard struct {
	Cap                                      *engine.Asset
	U0, S0, U1, S1, Ward0, Rs0, Rs1, Scratch *engine.Asset
}

// NewCaptainBoard puts the Captain named captain and the other CaptainBoard
// assets on the board of s.
func NewCaptainBoard(s *Scene, captain string) CaptainBoard {
	return CaptainBoard{
		Cap:     s.Put(1, engine.ZoneMainTheater, s.Card(captain)),
		U0:      s.Put(0, engine.ZoneMainTheater, Unit("Enemy Unit", 1, 5, ability.Keywords{})),
		S0:      s.Put(0, engine.ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{})),
		U1:      s.Put(1, engine.ZoneMainTheater, Unit("Ally Unit", 1, 5, ability.Keywords{})),
		S1:      s.Put(1, engine.ZoneMainTheater, Structure("Ally Structure", 0, 5, ability.Keywords{})),
		Ward0:   s.Put(0, engine.ZoneMainTheater, Unit("Warded Enemy", 1, 5, ability.Keywords{Ward: true})),
		Rs0:     s.Put(0, engine.ZoneReserves, Unit("Enemy Reserves Unit", 1, 5, ability.Keywords{})),
		Rs1:     s.Put(1, engine.ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{})),
		Scratch: s.PutScratch(0),
	}
}

// CardInHandScene is a NewScene in which player 0 also holds the real card named
// rush and has exactly R0 T3 in the pool. It returns the scene and the card's
// instance.
func CardInHandScene(t *testing.T, rush string) (*Scene, *engine.Instance) {
	t.Helper()
	s := NewScene(t)
	inst := s.Give(0, s.Card(rush))
	s.SetPool(0, 0, 3)
	return s, inst
}

// DeployFromPileScene builds a CardInHandScene for the real card named rush,
// puts the real card named guerrillas in player 0's discard pile and a 1/9 "Foe"
// in player 1's Main Theater, scripts player 0's answers to ans, and enacts
// rush. It fails unless the one decision player 0 is asked is a DecideZone. It
// returns the scene, the guerrillas card and the foe.
func DeployFromPileScene(t *testing.T, rush, guerrillas string, ans engine.Answer) (*Scene, *engine.Card, *engine.Asset) {
	t.Helper()
	s, r := CardInHandScene(t, rush)
	g := s.Card(guerrillas)
	s.InDiscard(0, g)
	foe := s.Put(1, engine.ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	s.Script(0, ans)
	s.Do(EnactAction(r))
	if n := len(s.Asked(0)); n != 1 || len(AskedKind(s, 0, engine.DecideZone)) != 1 {
		t.Fatalf("the one decision player 0 is asked is a DecideZone: %v (FR-TRN-003a 1)", KindsOf(s.Asked(0)))
	}
	return s, g, foe
}

// DeployPath gives player 0 the real card with req Requisition and declares its
// deploy into Reserves. It returns the card; find the asset with AssetOf.
func DeployPath(s *Scene, name string, req int) *engine.Card {
	s.T.Helper()
	c := s.Card(name)
	inst := s.Give(0, c)
	s.G.Players[0].Req = req
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves})
	return c
}

// WantSettled fails unless the stack is empty and the invariants hold.
func (s *Scene) WantSettled(why string) {
	s.T.Helper()
	if n := len(s.G.Stack); n != 0 {
		s.T.Errorf("stack has %d items, want 0: %s", n, why)
	}
	if err := s.G.CheckInvariants(); err != nil {
		s.T.Errorf("invariants after %s: %v", why, err)
	}
}

// DeployApostle gives player 0 the real card named apostle with enough
// Requisition and declares its deploy into Reserves. It returns the card's
// instance.
func DeployApostle(s *Scene, apostle string) *engine.Instance {
	s.T.Helper()
	inst := s.Give(0, s.Card(apostle))
	s.G.Players[0].Req = 4
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: 0, Card: inst.ID, Zone: engine.ZoneReserves})
	return inst
}

// CliffScene is a scene with the card named cliff on player 0's Main Theater,
// an n-card named deck for player 0 and R3 T2 in the pool.
func CliffScene(t *testing.T, cliff string, n int) (*Scene, *engine.Asset, []*engine.Instance) {
	t.Helper()
	s := NewScene(t)
	a := s.Put(0, engine.ZoneMainTheater, s.Card(cliff))
	insts := s.NamedDeck(0, n)
	s.SetPool(0, 3, 2)
	return s, a, insts
}

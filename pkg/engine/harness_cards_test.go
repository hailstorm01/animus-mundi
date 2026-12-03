package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"
)

// deployApostle gives player 0 the real Apostle with enough Requisition and
// declares its deploy into Reserves. It returns the card's instance.
func deployApostle(s *Scene) *Instance {
	s.T.Helper()
	inst := s.Give(0, s.Card("Infested Apostle"))
	s.G.Players[0].Req = 4
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	return inst
}

// cliffScene is a scene with Cliff of Portents on player 0's Main Theater, an
// n-card named deck for player 0 and R3 T2 in the pool.
func cliffScene(t *testing.T, n int) (*Scene, *Asset, []*Instance) {
	t.Helper()
	s := NewScene(t)
	a := s.Put(0, ZoneMainTheater, s.Card("Cliff of Portents"))
	insts := s.NamedDeck(0, n)
	s.SetPool(0, 3, 2)
	return s, a, insts
}

const shambler = "Animoceps Shambler"

// putShambler puts a Readied real Animoceps Shambler for p into zone z with
// the given damage. It sets state and asserts nothing.
func putShambler(s *Scene, p PlayerID, z Zone, damage int) *Asset {
	a := s.Put(p, z, s.Card(shambler))
	a.Damage = damage
	return a
}

const (
	rager    = "Animoceps Rager"
	watchman = "Eternal Watchman"
)

// wmScene starts a match with the Watchman in seat 0 and the Rager in seat 1.
func wmScene(t *testing.T) *Scene { return HqScene(t, watchman, rager) }

func newCaptainBoard(s *Scene) CaptainBoard {
	return CaptainBoard{
		Cap:     s.Put(1, ZoneMainTheater, s.Card("Devilhorn Captain")),
		U0:      s.Put(0, ZoneMainTheater, Unit("Enemy Unit", 1, 5, ability.Keywords{})),
		S0:      s.Put(0, ZoneMainTheater, Structure("Enemy Structure", 0, 5, ability.Keywords{})),
		U1:      s.Put(1, ZoneMainTheater, Unit("Ally Unit", 1, 5, ability.Keywords{})),
		S1:      s.Put(1, ZoneMainTheater, Structure("Ally Structure", 0, 5, ability.Keywords{})),
		Ward0:   s.Put(0, ZoneMainTheater, Unit("Warded Enemy", 1, 5, ability.Keywords{Ward: true})),
		Rs0:     s.Put(0, ZoneReserves, Unit("Enemy Reserves Unit", 1, 5, ability.Keywords{})),
		Rs1:     s.Put(1, ZoneReserves, Unit("Ally Reserves Unit", 1, 5, ability.Keywords{})),
		Scratch: s.PutScratch(0),
	}
}

// rrScene gives player 0 Reaver's Rush with exactly R0 T3.
func rrScene(t *testing.T) (*Scene, *Instance) {
	t.Helper()
	s := NewScene(t)
	inst := s.Give(0, s.Card("Reaver's Rush"))
	s.SetPool(0, 0, 3)
	return s, inst
}

// rrGuerrillas sets up the real Devilhorn Guerrillas in player 0's pile and an
// opposing unit in the Main Theater, answers the one DecideZone with ans, and
// enacts. It returns the scene, the Guerrillas card and the opposing unit.
func rrGuerrillas(t *testing.T, ans Answer) (*Scene, *Card, *Asset) {
	t.Helper()
	s, rush := rrScene(t)
	g := s.Card("Devilhorn Guerrillas")
	s.InDiscard(0, g)
	foe := s.Put(1, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	s.Script(0, ans)
	s.Do(EnactAction(rush))
	if n := len(s.Asked(0)); n != 1 || len(RrZoneAsks(s)) != 1 {
		t.Fatalf("the one decision player 0 is asked is a DecideZone: %v (FR-TRN-003a 1)", KindsOf(s.Asked(0)))
	}
	return s, g, foe
}

// remnantOrdersScene gives player 0 a hand of Improvised Orders and Eerie
// Remnant, a pool of R0 T2 and three vanilla cards on top of the deck, then
// enacts the Orders, discarding Remnant and answering the optional question
// with opt. It returns the scene, the Orders, Remnant and the drawn cards.
func remnantOrdersScene(t *testing.T, opt Answer) (*Scene, *Instance, *Instance, []*Instance) {
	t.Helper()
	s := NewScene(t)
	g0 := s.G.Players[0]
	g0.Hand = nil
	orders := s.Give(0, s.Card("Improvised Orders"))
	rem := s.Give(0, s.Card("Eerie Remnant"))
	g0.Req, g0.Tac = 0, 2
	deck := s.OnTop(0, Vanilla("D1", "D2", "D3")...)
	RemnantChooser(s, 0, rem, opt, nil)
	s.Script(1)
	s.Do(EnactAction(orders))
	return s, orders, rem, deck
}

// sctScene gives player 0 exactly the deck deckOf returns (first card on top)
// and Scouting Party with exactly R0 T2, scripts the look, and enacts the card.
// setup, if any, runs before the enactment.
func sctScene(t *testing.T, deckOf func(s *Scene) []*Card, look []string, setup func(s *Scene)) (*Scene, []*Instance, *Instance) {
	t.Helper()
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	insts := s.OnTop(0, deckOf(s)...)
	if setup != nil {
		setup(s)
	}
	man := s.Give(0, s.Card("Devilhorn Scouting Party"))
	s.SetPool(0, 0, 2)
	SctScript(s, look)
	s.Do(EnactAction(man))
	return s, insts, man
}

func deploySaboteur(s *Scene) *Card { return DeployPath(s, "Saboteur", 3) }

func deploySappers(s *Scene) *Card { return DeployPath(s, "Chainbreaker Sappers", 2) }

package engine

import (
	"animus-mundi/pkg/engine/ability"
	"testing"
)

// deployApostle gives player 0 the real Apostle with enough Requisition and
// declares its deploy into Reserves. It returns the card's instance.
func deployApostle(s *scene) *Instance {
	s.t.Helper()
	inst := s.give(0, s.card("Infested Apostle"))
	s.g.Players[0].Req = 4
	s.do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	return inst
}

// cliffScene is a scene with Cliff of Portents on player 0's Main Theater, an
// n-card named deck for player 0 and R3 T2 in the pool.
func cliffScene(t *testing.T, n int) (*scene, *Asset, []*Instance) {
	t.Helper()
	s := newScene(t)
	a := s.put(0, ZoneMainTheater, s.card("Cliff of Portents"))
	insts := s.namedDeck(0, n)
	s.setPool(0, 3, 2)
	return s, a, insts
}

const shambler = "Animoceps Shambler"

// putShambler puts a Readied real Animoceps Shambler for p into zone z with
// the given damage. It sets state and asserts nothing.
func putShambler(s *scene, p PlayerID, z Zone, damage int) *Asset {
	a := s.put(p, z, s.card(shambler))
	a.Damage = damage
	return a
}

const (
	rager    = "Animoceps Rager"
	watchman = "Eternal Watchman"
)

// wmScene starts a match with the Watchman in seat 0 and the Rager in seat 1.
func wmScene(t *testing.T) *scene { return hqScene(t, watchman, rager) }

func newCaptainBoard(s *scene) captainBoard {
	return captainBoard{
		cap:     s.put(1, ZoneMainTheater, s.card("Devilhorn Captain")),
		u0:      s.put(0, ZoneMainTheater, unit("Enemy Unit", 1, 5, ability.Keywords{})),
		s0:      s.put(0, ZoneMainTheater, structure("Enemy Structure", 0, 5, ability.Keywords{})),
		u1:      s.put(1, ZoneMainTheater, unit("Ally Unit", 1, 5, ability.Keywords{})),
		s1:      s.put(1, ZoneMainTheater, structure("Ally Structure", 0, 5, ability.Keywords{})),
		ward0:   s.put(0, ZoneMainTheater, unit("Warded Enemy", 1, 5, ability.Keywords{Ward: true})),
		rs0:     s.put(0, ZoneReserves, unit("Enemy Reserves Unit", 1, 5, ability.Keywords{})),
		rs1:     s.put(1, ZoneReserves, unit("Ally Reserves Unit", 1, 5, ability.Keywords{})),
		scratch: s.putScratch(0),
	}
}

// rrScene gives player 0 Reaver's Rush with exactly R0 T3.
func rrScene(t *testing.T) (*scene, *Instance) {
	t.Helper()
	s := newScene(t)
	inst := s.give(0, s.card("Reaver's Rush"))
	s.setPool(0, 0, 3)
	return s, inst
}

// rrGuerrillas sets up the real Devilhorn Guerrillas in player 0's pile and an
// opposing unit in the Main Theater, answers the one DecideZone with ans, and
// enacts. It returns the scene, the Guerrillas card and the opposing unit.
func rrGuerrillas(t *testing.T, ans Answer) (*scene, *Card, *Asset) {
	t.Helper()
	s, rush := rrScene(t)
	g := s.card("Devilhorn Guerrillas")
	s.inDiscard(0, g)
	foe := s.put(1, ZoneMainTheater, unit("Foe", 1, 9, ability.Keywords{}))
	s.script(0, ans)
	s.do(enactAction(rush))
	if n := len(s.asked(0)); n != 1 || len(rrZoneAsks(s)) != 1 {
		t.Fatalf("the one decision player 0 is asked is a DecideZone: %v (FR-TRN-003a 1)", kindsOf(s.asked(0)))
	}
	return s, g, foe
}

// remnantOrdersScene gives player 0 a hand of Improvised Orders and Eerie
// Remnant, a pool of R0 T2 and three vanilla cards on top of the deck, then
// enacts the Orders, discarding Remnant and answering the optional question
// with opt. It returns the scene, the Orders, Remnant and the drawn cards.
func remnantOrdersScene(t *testing.T, opt Answer) (*scene, *Instance, *Instance, []*Instance) {
	t.Helper()
	s := newScene(t)
	g0 := s.g.Players[0]
	g0.Hand = nil
	orders := s.give(0, s.card("Improvised Orders"))
	rem := s.give(0, s.card("Eerie Remnant"))
	g0.Req, g0.Tac = 0, 2
	deck := s.onTop(0, vanilla("D1", "D2", "D3")...)
	remnantChooser(s, 0, rem, opt, nil)
	s.script(1)
	s.do(enactAction(orders))
	return s, orders, rem, deck
}

// sctScene gives player 0 exactly the deck deckOf returns (first card on top)
// and Scouting Party with exactly R0 T2, scripts the look, and enacts the card.
// setup, if any, runs before the enactment.
func sctScene(t *testing.T, deckOf func(s *scene) []*Card, look []string, setup func(s *scene)) (*scene, []*Instance, *Instance) {
	t.Helper()
	s := newScene(t)
	s.g.Players[0].Deck = nil
	insts := s.onTop(0, deckOf(s)...)
	if setup != nil {
		setup(s)
	}
	man := s.give(0, s.card("Devilhorn Scouting Party"))
	s.setPool(0, 0, 2)
	sctScript(s, look)
	s.do(enactAction(man))
	return s, insts, man
}

func deploySaboteur(s *scene) *Card { return deployPath(s, "Saboteur", 3) }

func deploySappers(s *scene) *Card { return deployPath(s, "Chainbreaker Sappers", 2) }

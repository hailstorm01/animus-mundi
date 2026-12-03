package engine_test

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"reflect"
	"testing"
)

// Card tests for Animus cards. Each is written from the card's CSV rules text
// in data/cards/units-and-structures-animus.csv and loads the real card with
// s.Card. Later Animus card tasks append their tests here.

// deployCreeper gives the real Spoil Forest Creeper (cost 3 Requisition) to
// player 0 with enough Requisition and declares its deploy into Reserves.
func deployCreeper(s *Scene) *Instance {
	s.T.Helper()
	inst := s.Give(0, s.Card("Spoil Forest Creeper"))
	s.G.Players[0].Req = 3
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	return inst
}

// "When this unit deploys, Scratch 1."
// Covers: FR-KWD-002m, FR-ZON-005, FR-TRG-004
func TestCard_SpoilForestCreeper_DeployScratchesOne(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("Top", "Next")...)
	deckBefore := len(p.Deck)
	deployCreeper(s)
	if !Scratched(p, top[0]) {
		t.Errorf("deploying the Creeper scratches the top card of its controller's deck into Reserves as a face-down Scratch Company (FR-KWD-002m, FR-ZON-005)")
	}
	if n := FaceDownCount(p); n != 1 {
		t.Errorf("Scratch 1 creates exactly one Scratch Company: got %d (FR-KWD-002m)", n)
	}
	if len(p.Deck) != deckBefore-1 || p.Deck[0] != top[1] {
		t.Errorf("Scratch 1 takes exactly one card, leaving the second card on top of the deck (FR-KWD-002m)")
	}
}

// Covers: FR-ZON-005
func TestCard_SpoilForestCreeper_ScratchCompanyEntersExhausted(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("Top")...)
	deployCreeper(s)
	for _, a := range p.Reserves {
		if a.Inst == top[0] {
			if !a.FaceDown || !a.Exhausted || a.Zone != ZoneReserves {
				t.Errorf("a Scratch Company enters face-down and Exhausted in Reserves: faceDown=%v exhausted=%v zone=%v (FR-ZON-005)", a.FaceDown, a.Exhausted, a.Zone)
			}
			return
		}
	}
	t.Errorf("the scratched card is a Scratch Company in Reserves (FR-ZON-005)")
}

func TestCard_SpoilForestCreeper_ItselfIsFaceUpThreeTwoInReserves(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := deployCreeper(s)
	for _, a := range p.Reserves {
		if a.Inst == inst {
			if a.FaceDown {
				t.Errorf("the deployed Creeper is face-up; only the scratched card is face-down")
			}
			if c := a.Printed(); c.Power != 3 || c.Health != 2 {
				t.Errorf("the Creeper is a 3/2 unit: got %d/%d", c.Power, c.Health)
			}
			if InHand(p, inst) {
				t.Errorf("the Creeper left the hand when deployed")
			}
			return
		}
	}
	t.Errorf("the Creeper is on the battlefield in Reserves after deploying (FR-TRG-004)")
}

func TestCard_SpoilForestCreeper_DeployPaysThreeRequisition(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	deployCreeper(s)
	if p.Req != 0 {
		t.Errorf("deploying with exactly 3 Requisition spends all of it: %d left", p.Req)
	}
}

// Covers: FR-KWD-002m
func TestCard_SpoilForestCreeper_ScratchOnEmptyDeckDoesNothing(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	p.Deck = nil
	inst := deployCreeper(s)
	if n := FaceDownCount(p); n != 0 {
		t.Errorf("Scratch 1 on an empty deck creates no Scratch Company: got %d (FR-KWD-002m)", n)
	}
	if len(p.Reserves) != 1 || p.Reserves[0].Inst != inst {
		t.Errorf("only the Creeper itself is in Reserves after a Scratch on an empty deck: %d assets", len(p.Reserves))
	}
	if s.G.Outcome.Over {
		t.Errorf("Scratch on an empty deck is not a loss: %+v (FR-KWD-002m)", s.G.Outcome)
	}
}

// Covers: FR-ZON-005, FR-TRG-003
func TestCard_SpoilForestCreeper_FaceDownCopyDoesNotTrigger(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	cards := s.OnTop(0, s.Card("Spoil Forest Creeper"), Vanilla("B")[0], Vanilla("C")[0])
	s.Script(0)
	s.Do(Action{Kind: ActScratch, Player: 0, Asset: p.HQ.ID})
	if !Scratched(p, cards[0]) {
		t.Fatalf("the Creeper on top of the deck became a face-down Scratch Company")
	}
	if n := FaceDownCount(p); n != 1 {
		t.Errorf("a face-down Scratch Company has no printed abilities, so no second Scratch happens: %d face-down (FR-ZON-005)", n)
	}
	if len(p.Deck) == 0 || p.Deck[0] != cards[1] {
		t.Errorf("the face-down Creeper does not take another card from the deck (FR-ZON-005)")
	}
}

// --- Despoiler Larva: "Whenever this unit attacks, Scratch 1." ---

// larvaAttack puts the real Despoiler Larva (face-down if asked) into the Main
// Theater for player 0 and attacks a 0/10 dummy with it. top are the first
// cards of player 0's deck.
func larvaAttack(s *Scene, faceDown bool, top ...*Card) (dummy *Asset, cards []*Instance) {
	s.T.Helper()
	cards = s.OnTop(0, top...)
	larva := s.Put(0, ZoneMainTheater, s.Card("Despoiler Larva"))
	larva.FaceDown = faceDown
	dummy = s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 10, ability.Keywords{}))
	s.Do(s.Attack(larva, dummy))
	return dummy, cards
}

// Covers: FR-CBT-002, FR-KWD-002m
func TestCard_DespoilerLarva_AttackScratchesOne(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	_, cards := larvaAttack(s, false, Vanilla("A", "B")...)
	if !Scratched(p, cards[0]) {
		t.Errorf("attacking with the Larva scratches the top card of its controller's deck into a face-down Scratch Company (FR-KWD-002m)")
	}
	if n := FaceDownCount(p); n != 1 {
		t.Errorf("one attack fires Scratch 1 once, creating exactly one Scratch Company: got %d (FR-CBT-002, FR-KWD-002m)", n)
	}
	if len(p.Deck) == 0 || p.Deck[0] != cards[1] {
		t.Errorf("Scratch 1 takes exactly one card, leaving the second card on top (FR-KWD-002m)")
	}
}

// Covers: FR-CBT-002
func TestCard_DespoilerLarva_ScratchResolvesBeforeCombatDamage(t *testing.T) {
	// The Larva deals lethal damage to the 19-damage Headquarters. The Step 2
	// Scratch resolves before that damage, so it happens although the match ends
	// in the same Attack.
	s := NewScene(t)
	p := s.G.Players[0]
	cards := s.OnTop(0, Vanilla("A")...)
	s.G.Players[1].HQ.Damage = 19
	larva := s.Put(0, ZoneMainTheater, s.Card("Despoiler Larva"))
	s.Do(s.Attack(larva, s.G.Players[1].HQ))
	if !s.G.Outcome.Over || s.G.Outcome.Winner != 0 {
		t.Fatalf("precondition: the Larva's 1 damage destroys the 19-damage Headquarters: %+v", s.G.Outcome)
	}
	if !Scratched(p, cards[0]) {
		t.Errorf("the attack trigger resolves in Step 2, before combat damage ends the match (FR-CBT-002)")
	}
}

// Covers: FR-KWD-002m
func TestCard_DespoilerLarva_ScratchOnEmptyDeckDoesNothing(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	p.Deck = nil
	dummy, _ := larvaAttack(s, false)
	if n := FaceDownCount(p); n != 0 {
		t.Errorf("Scratch 1 on an empty deck creates no Scratch Company: got %d (FR-KWD-002m)", n)
	}
	if s.G.Outcome.Over {
		t.Errorf("Scratch on an empty deck is not a loss: %+v (FR-KWD-002m)", s.G.Outcome)
	}
	s.WantDamage(dummy, 1)
}

// Covers: FR-ZON-005
func TestCard_DespoilerLarva_FaceDownCopyAttackingDoesNotScratch(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	_, cards := larvaAttack(s, true, Vanilla("A", "B")...)
	if Scratched(p, cards[0]) || len(p.Deck) == 0 || p.Deck[0] != cards[0] {
		t.Errorf("a face-down Scratch Company has no printed abilities, so attacking does not Scratch (FR-ZON-005)")
	}
}

// Covers: FR-CBT-002
func TestCard_DespoilerLarva_DefendingDoesNotScratch(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[1]
	cards := s.OnTop(1, Vanilla("A")...)
	larva := s.Put(1, ZoneMainTheater, s.Card("Despoiler Larva"))
	hit := s.Put(0, ZoneMainTheater, Unit("Hitter", 0, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, larva))
	if Scratched(p, cards[0]) {
		t.Errorf("the Larva's trigger fires only when it attacks, not when it is attacked (FR-CBT-002)")
	}
}

// --- Fungal Evangelist: "When this unit deploys or is killed, Scratch 2." ---

func deployEvangelist(s *Scene) {
	s.T.Helper()
	inst := s.Give(0, s.Card("Fungal Evangelist"))
	s.G.Players[0].Req = 6
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
}

// Covers: FR-KWD-002m
func TestCard_FungalEvangelist_DeployScratchesTwo(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B", "C")...)
	deployEvangelist(s)
	if !Scratched(p, top[0]) || !Scratched(p, top[1]) {
		t.Errorf("deploying the Evangelist scratches the top two cards into face-down Scratch Companies (FR-KWD-002m)")
	}
	if n := FaceDownCount(p); n != 2 {
		t.Errorf("Scratch 2 creates exactly two Scratch Companies: got %d (FR-KWD-002m)", n)
	}
	if len(p.Deck) == 0 || p.Deck[0] != top[2] {
		t.Errorf("Scratch 2 takes exactly two cards, leaving the third on top (FR-KWD-002m)")
	}
}

// Covers: FR-KWD-002m
func TestCard_FungalEvangelist_DeployWithOneCardLeftScratchesItAndDoesNotLose(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	p.Deck = nil
	top := s.OnTop(0, Vanilla("Only")...)
	deployEvangelist(s)
	if !Scratched(p, top[0]) || FaceDownCount(p) != 1 {
		t.Errorf("Scratch 2 on a one-card deck scratches that card and stops (FR-KWD-002m): %d face-down", FaceDownCount(p))
	}
	if s.G.Outcome.Over {
		t.Errorf("Scratch on a short deck is not a loss: %+v (FR-KWD-002m)", s.G.Outcome)
	}
}

// Covers: FR-KWD-002m
func TestCard_FungalEvangelist_DeployOnEmptyDeckDoesNothing(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	deployEvangelist(s)
	if n := FaceDownCount(s.G.Players[0]); n != 0 || s.G.Outcome.Over {
		t.Errorf("Scratch 2 on an empty deck makes no Scratch Company and is no loss: %d face-down, outcome %+v (FR-KWD-002m)", n, s.G.Outcome)
	}
}

// killOnOpponentsTurn puts card c (face-down if asked) for player 0 into the
// Main Theater, passes the turn and has player 1's 9-power hitter destroy it.
func killOnOpponentsTurn(s *Scene, c *Card, faceDown bool) {
	s.T.Helper()
	victim := s.Put(0, ZoneMainTheater, c)
	victim.FaceDown = faceDown
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, victim))
	if s.Alive(victim) {
		s.T.Fatalf("precondition: the victim is destroyed")
	}
}

// Covers: FR-ZON-004, FR-KWD-002m
func TestCard_FungalEvangelist_DeathScratchesTwoOnItsControllersTurn(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B", "C")...)
	ev := s.Put(0, ZoneMainTheater, s.Card("Fungal Evangelist"))
	def := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(ev, def))
	if s.Alive(ev) {
		t.Fatalf("precondition: the Evangelist is destroyed")
	}
	if !Scratched(p, top[0]) || !Scratched(p, top[1]) || FaceDownCount(p) != 2 {
		t.Errorf("the Evangelist's death scratches two cards for its controller (FR-ZON-004, FR-KWD-002m): %d face-down", FaceDownCount(p))
	}
}

// Covers: FR-ZON-004
func TestCard_FungalEvangelist_DeathOnOpponentsTurnScratchesForItsController(t *testing.T) {
	s := NewScene(t)
	p0, p1 := s.G.Players[0], s.G.Players[1]
	top := s.OnTop(0, Vanilla("A", "B", "C")...)
	killOnOpponentsTurn(s, s.Card("Fungal Evangelist"), false)
	if !Scratched(p0, top[0]) || !Scratched(p0, top[1]) || FaceDownCount(p0) != 2 {
		t.Errorf("killed on the opponent's turn, the Evangelist still scratches two cards for its own controller (FR-ZON-004): %d face-down", FaceDownCount(p0))
	}
	if FaceDownCount(p1) != 0 {
		t.Errorf("the killer's controller does not Scratch: %d face-down (FR-ZON-004)", FaceDownCount(p1))
	}
}

// Covers: FR-KWD-002m
func TestCard_FungalEvangelist_DeathOnEmptyDeckDoesNothing(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	killOnOpponentsTurn(s, s.Card("Fungal Evangelist"), false)
	if n := FaceDownCount(s.G.Players[0]); n != 0 || s.G.Outcome.Over {
		t.Errorf("Scratch 2 on an empty deck makes no Scratch Company and is no loss: %d face-down, outcome %+v (FR-KWD-002m)", n, s.G.Outcome)
	}
}

// Covers: FR-ZON-004
func TestCard_FungalEvangelist_FaceDownCopyDoesNotScratchWhenKilled(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B")...)
	killOnOpponentsTurn(s, s.Card("Fungal Evangelist"), true)
	if Scratched(p, top[0]) || len(p.Deck) == 0 || p.Deck[0] != top[0] {
		t.Errorf("a face-down Scratch Company has no abilities, so its death scratches nothing (FR-ZON-004)")
	}
}

// --- Titanic Spore Carrier: "When this unit is killed, Scratch 1 and draw a card." ---

// Covers: FR-ZON-004, FR-KWD-002m
func TestCard_TitanicSporeCarrier_DeathScratchesFirstCardThenDrawsSecond(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("First", "Second", "Third")...)
	killOnOpponentsTurn(s, s.Card("Titanic Spore Carrier"), false)
	if !Scratched(p, top[0]) || InHand(p, top[0]) {
		t.Errorf("the top card becomes the Scratch Company, because Scratch comes first in the printed text (FR-KWD-002m)")
	}
	if !InHand(p, top[1]) || Scratched(p, top[1]) {
		t.Errorf("the second card is the one drawn, because the draw follows the Scratch")
	}
	if InHand(p, top[2]) || Scratched(p, top[2]) || len(p.Deck) == 0 || p.Deck[0] != top[2] {
		t.Errorf("exactly one card is scratched and one drawn; the third stays on top")
	}
}

// Covers: FR-WIN-001
func TestCard_TitanicSporeCarrier_DrawFromEmptyDeckLosesAtThatSweep(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	killOnOpponentsTurn(s, s.Card("Titanic Spore Carrier"), false)
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 1 {
		t.Errorf("the Carrier's required draw from an empty deck loses its controller at the trigger's sweep (FR-WIN-001): outcome %+v", o)
	}
}

// Covers: FR-WIN-001, FR-KWD-002m
func TestCard_TitanicSporeCarrier_ScratchTakesTheLastCardSoOnlyTheDrawLoses(t *testing.T) {
	// With one card left, Scratch (first) takes it, so the Draw finds an empty
	// deck and the controller loses. The Scratch itself is never the loss.
	s := NewScene(t)
	p := s.G.Players[0]
	p.Deck = nil
	top := s.OnTop(0, Vanilla("Last")...)
	killOnOpponentsTurn(s, s.Card("Titanic Spore Carrier"), false)
	if !Scratched(p, top[0]) || InHand(p, top[0]) {
		t.Errorf("Scratch resolves first and takes the last card (FR-KWD-002m)")
	}
	if o := s.G.Outcome; !o.Over || o.Winner != 1 {
		t.Errorf("the draw after the Scratch finds an empty deck and loses (FR-WIN-001): outcome %+v", o)
	}
}

// Covers: FR-ZON-004
func TestCard_TitanicSporeCarrier_FaceDownCopyDoesNothingWhenKilled(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B")...)
	killOnOpponentsTurn(s, s.Card("Titanic Spore Carrier"), true)
	if Scratched(p, top[0]) || InHand(p, top[0]) {
		t.Errorf("a face-down Scratch Company has no abilities, so its death neither scratches nor draws (FR-ZON-004)")
	}
}

// --- Portent Scrivener: "When this unit is killed on your turn, draw a card." ---

// scrivenerKilledOnOwnTurn puts the real Scrivener (face-down if asked) for
// player 0 and has it attack a 9/9 that destroys it on player 0's own turn.
func scrivenerKilledOnOwnTurn(s *Scene, faceDown bool) {
	s.T.Helper()
	scr := s.Put(0, ZoneMainTheater, s.Card("Portent Scrivener"))
	scr.FaceDown = faceDown
	def := s.Put(1, ZoneMainTheater, Unit("Hitter", 9, 9, ability.Keywords{}))
	s.Do(s.Attack(scr, def))
	if s.Alive(scr) {
		s.T.Fatalf("precondition: the Scrivener is destroyed")
	}
}

// Covers: FR-ZON-004
func TestCard_PortentScrivener_KilledOnYourTurnDrawsOne(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B")...)
	scrivenerKilledOnOwnTurn(s, false)
	if !InHand(p, top[0]) {
		t.Errorf("killed on its controller's turn, the Scrivener's controller draws the top card (FR-ZON-004)")
	}
	if InHand(p, top[1]) || len(p.Deck) == 0 || p.Deck[0] != top[1] {
		t.Errorf("exactly one card is drawn; the second stays on top of the deck")
	}
}

// Covers: FR-ZON-004
func TestCard_PortentScrivener_KilledOnOpponentsTurnDrawsNothing(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B")...)
	killOnOpponentsTurn(s, s.Card("Portent Scrivener"), false)
	if InHand(p, top[0]) || len(p.Deck) == 0 || p.Deck[0] != top[0] {
		t.Errorf("killed on the opponent's turn, the Scrivener's 'on your turn' condition fails and nothing is drawn")
	}
	if s.G.Outcome.Over {
		t.Errorf("no draw happens, so no one loses: %+v", s.G.Outcome)
	}
}

// Covers: FR-WIN-001
func TestCard_PortentScrivener_DrawFromEmptyDeckLosesAtThatSweep(t *testing.T) {
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	scrivenerKilledOnOwnTurn(s, false)
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 1 {
		t.Errorf("the Scrivener's required draw from an empty deck loses its controller at the trigger's sweep (FR-WIN-001): outcome %+v", o)
	}
}

// Covers: FR-ZON-004
func TestCard_PortentScrivener_FaceDownCopyDoesNotDraw(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	top := s.OnTop(0, Vanilla("A", "B")...)
	scrivenerKilledOnOwnTurn(s, true)
	if InHand(p, top[0]) || len(p.Deck) == 0 || p.Deck[0] != top[0] {
		t.Errorf("a face-down Scratch Company has no abilities, so its death draws nothing (FR-ZON-004)")
	}
}

// --- Despoiler Worm: "When this unit is killed, all opponents draw 2 cards." ---

// wormKilled puts the real Worm (face-down if asked) for player 0 and has a
// 20-power hitter destroy it, on player 0's turn if ownTurn, else on player 1's.
// Player 1's deck is replaced by exactly oppDeck once the hitter's turn begins,
// so the turn-start draw cannot disturb it.
func wormKilled(s *Scene, ownTurn, faceDown bool, oppDeck ...*Card) []*Instance {
	s.T.Helper()
	worm := s.Put(0, ZoneMainTheater, s.Card("Despoiler Worm"))
	worm.FaceDown = faceDown
	if !ownTurn {
		s.EndTurn()
	}
	s.G.Players[1].Deck = nil
	insts := s.OnTop(1, oppDeck...)
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 20, 9, ability.Keywords{}))
	if ownTurn {
		s.Do(s.Attack(worm, hit))
	} else {
		s.Do(s.Attack(hit, worm))
	}
	if s.Alive(worm) {
		s.T.Fatalf("precondition: the Worm is destroyed")
	}
	return insts
}

// Covers: FR-ZON-004
func TestCard_DespoilerWorm_KilledMakesOpponentDrawTwo(t *testing.T) {
	s := NewScene(t)
	opp := s.G.Players[1]
	top := wormKilled(s, false, false, Vanilla("A", "B", "C")...)
	if !InHand(opp, top[0]) || !InHand(opp, top[1]) {
		t.Errorf("when the Worm is killed the opponent draws the top two cards (FR-ZON-004)")
	}
	if InHand(opp, top[2]) || len(opp.Deck) == 0 || opp.Deck[0] != top[2] {
		t.Errorf("exactly two cards are drawn; the third stays on top of the opponent's deck")
	}
}

// Covers: FR-ZON-004
func TestCard_DespoilerWorm_ControllerDrawsNothing(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	mine := s.OnTop(0, Vanilla("Mine1", "Mine2")...)
	wormKilled(s, false, false, Vanilla("A", "B", "C")...)
	if InHand(p, mine[0]) || len(p.Deck) == 0 || p.Deck[0] != mine[0] {
		t.Errorf("only opponents draw from the Worm's trigger; its controller draws nothing")
	}
}

// Covers: FR-ZON-004
func TestCard_DespoilerWorm_TriggersOnItsControllersTurnToo(t *testing.T) {
	s := NewScene(t)
	opp := s.G.Players[1]
	top := wormKilled(s, true, false, Vanilla("A", "B", "C")...)
	if !InHand(opp, top[0]) || !InHand(opp, top[1]) || InHand(opp, top[2]) {
		t.Errorf("the Worm's trigger has no turn condition, so killed on its controller's turn the opponent still draws exactly two (FR-ZON-004)")
	}
}

// Covers: FR-WIN-001
func TestCard_DespoilerWorm_OpponentWithOneCardInDeckLosesAtThatSweep(t *testing.T) {
	s := NewScene(t)
	wormKilled(s, false, false, Vanilla("Only")...)
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 0 {
		t.Errorf("the opponent cannot draw its second card and loses at the trigger's sweep (FR-WIN-001): outcome %+v", o)
	}
}

// Covers: FR-WIN-001
func TestCard_DespoilerWorm_OpponentWithEmptyDeckLosesAtThatSweep(t *testing.T) {
	s := NewScene(t)
	wormKilled(s, false, false)
	if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 0 {
		t.Errorf("the opponent's required draw from an empty deck loses at the trigger's sweep (FR-WIN-001): outcome %+v", o)
	}
}

func TestCard_DespoilerWorm_ResistantTwoReducesDamage(t *testing.T) {
	s := NewScene(t)
	hit := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	worm := s.Put(1, ZoneMainTheater, s.Card("Despoiler Worm"))
	s.Do(s.Attack(hit, worm))
	s.WantDamage(worm, 3) // 5 -> 3 (Resistant 2)
}

// Covers: FR-ZON-004
func TestCard_DespoilerWorm_FaceDownCopyDoesNotMakeOpponentDraw(t *testing.T) {
	s := NewScene(t)
	opp := s.G.Players[1]
	top := wormKilled(s, false, true, Vanilla("A", "B", "C")...)
	if InHand(opp, top[0]) || len(opp.Deck) == 0 || opp.Deck[0] != top[0] {
		t.Errorf("a face-down Scratch Company has no abilities, so its death makes no one draw (FR-ZON-004)")
	}
}

// --- Stormfront of Ideals and Unceasing Tide: self-relocating death triggers ---

// bottomOfDeck reports whether inst is the last card of p's deck.
func bottomOfDeck(p *Player, inst *Instance) bool {
	return len(p.Deck) > 0 && p.Deck[len(p.Deck)-1] == inst
}

// selfRelocKilled puts the real named card (face-down if asked) for player 0
// and has a 20-power hitter destroy it, on player 0's turn if ownTurn, else on
// player 1's. It returns the destroyed card's instance.
func selfRelocKilled(s *Scene, name string, ownTurn, faceDown bool) *Instance {
	s.T.Helper()
	victim := s.Put(0, ZoneMainTheater, s.Card(name))
	victim.FaceDown = faceDown
	inst := victim.Inst
	if !ownTurn {
		s.EndTurn()
	}
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 20, 9, ability.Keywords{}))
	if ownTurn {
		s.Do(s.Attack(victim, hit))
	} else {
		s.Do(s.Attack(hit, victim))
	}
	if s.Alive(victim) {
		s.T.Fatalf("precondition: %s is destroyed", name)
	}
	return inst
}

// stolenKilled puts the real named card owned by player 0 but controlled by
// player 1, and has player 0's 20-power hitter destroy it on player 0's turn.
func stolenKilled(s *Scene, name string) *Instance {
	s.T.Helper()
	c := s.Card(name)
	a := &Asset{ID: s.Fx.NewID(), Inst: &Instance{ID: s.Fx.NewID(), Card: c, Owner: 0}, Controller: 1, Armor: c.Keywords.Armor}
	s.Fx.Place(a, ZoneMainTheater)
	hit := s.Put(0, ZoneMainTheater, Unit("Hitter", 20, 9, ability.Keywords{}))
	s.Do(s.Attack(hit, a))
	if s.Alive(a) {
		s.T.Fatalf("precondition: %s is destroyed", name)
	}
	return a.Inst
}

// Covers: FR-ZON-004
func TestCard_StormfrontOfIdeals_KilledGoesToBottomOfOwnersDeck(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	before := len(p.Deck)
	inst := selfRelocKilled(s, "Stormfront of Ideals", false, false)
	if !bottomOfDeck(p, inst) {
		t.Errorf("when Stormfront is killed that exact card goes to the bottom of its owner's deck (FR-ZON-004)")
	}
	if InDiscardPile(p, inst) {
		t.Errorf("the card leaves the discard pile for the deck; it must not stay in discard (FR-ZON-004)")
	}
	if len(p.Deck) != before+1 {
		t.Errorf("exactly one card is added to the deck: had %d, now %d", before, len(p.Deck))
	}
}

// Covers: FR-ZON-004
func TestCard_StormfrontOfIdeals_TriggersOnItsControllersTurnToo(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := selfRelocKilled(s, "Stormfront of Ideals", true, false)
	if !bottomOfDeck(p, inst) || InDiscardPile(p, inst) {
		t.Errorf("Stormfront's trigger has no turn condition, so killed on its controller's turn it still goes to the bottom of the deck (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_StormfrontOfIdeals_OwnerGetsItNotController(t *testing.T) {
	s := NewScene(t)
	owner, ctrl := s.G.Players[0], s.G.Players[1]
	inst := stolenKilled(s, "Stormfront of Ideals")
	if !bottomOfDeck(owner, inst) {
		t.Errorf("Stormfront goes to the bottom of its owner's deck, not its controller's (FR-ZON-004)")
	}
	if bottomOfDeck(ctrl, inst) || InDiscardPile(ctrl, inst) || InDiscardPile(owner, inst) {
		t.Errorf("the card must not remain in either discard pile or enter the controller's deck (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_StormfrontOfIdeals_FaceDownCopyStaysInDiscard(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := selfRelocKilled(s, "Stormfront of Ideals", false, true)
	if !InDiscardPile(p, inst) || bottomOfDeck(p, inst) {
		t.Errorf("a face-down Scratch Company has no abilities, so it stays in discard and is not moved to the deck (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_UnceasingTide_KilledReturnsToOwnersHand(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := selfRelocKilled(s, "Unceasing Tide", false, false)
	if !InHand(p, inst) {
		t.Errorf("when Unceasing Tide is killed that exact card returns to its owner's hand (FR-ZON-004)")
	}
	if InDiscardPile(p, inst) {
		t.Errorf("the card leaves the discard pile for the hand (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_UnceasingTide_TriggersOnItsControllersTurnToo(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := selfRelocKilled(s, "Unceasing Tide", true, false)
	if !InHand(p, inst) || InDiscardPile(p, inst) {
		t.Errorf("Tide's trigger has no turn condition, so killed on its controller's turn it still returns to hand (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_UnceasingTide_OwnerGetsItNotController(t *testing.T) {
	s := NewScene(t)
	owner, ctrl := s.G.Players[0], s.G.Players[1]
	inst := stolenKilled(s, "Unceasing Tide")
	if !InHand(owner, inst) {
		t.Errorf("Tide returns to its owner's hand, not its controller's (FR-ZON-004)")
	}
	if InHand(ctrl, inst) || InDiscardPile(ctrl, inst) || InDiscardPile(owner, inst) {
		t.Errorf("the card must not remain in either discard pile or enter the controller's hand (FR-ZON-004)")
	}
}

// Covers: FR-ZON-004
func TestCard_UnceasingTide_FaceDownCopyStaysInDiscard(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[0]
	inst := selfRelocKilled(s, "Unceasing Tide", false, true)
	if !InDiscardPile(p, inst) || InHand(p, inst) {
		t.Errorf("a face-down Scratch Company has no abilities, so it stays in discard and is not returned to hand (FR-ZON-004)")
	}
}

// --- Spoil Forest Colossus ---
// "Whenever this unit deploys or attacks, chosen asset heals 2."  Unit,
// 6 Requisition, Reserves, 6/7. Uses DeployPath, ColossusCycle and WantOptions
// from cards_path_test.go.

func TestCard_SpoilForestColossus_EntersReservesAsSixSeven(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Spoil Forest Colossus is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 7 {
		t.Errorf("Spoil Forest Colossus is a 6/7: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Spoil Forest Colossus costs 6 Requisition: %d left", s.G.Players[0].Req)
	}
}

// Covers: FR-TGT-001, FR-KWD-002h
func TestCard_SpoilForestColossus_DeployOffersEveryAssetOfBothSidesButOpposingWard(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	s.Put(1, ZoneMainTheater, Unit("Warded", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, b.U0)
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "chosen asset: every asset of both sides (both Headquarters, Structures, Scratch Companies and the Colossus itself included), no opposing Ward unit",
		s.G.Players[0].HQ, s.G.Players[1].HQ, b.U0, b.S0, b.C0, b.U1, b.S1, b.C1, AssetOf(s.G, c))
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_DeployHealsChosenAssetOf2(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	ally.Damage = 5
	s.ScriptRefs(0, nil, ally)
	DeployPath(s, "Spoil Forest Colossus", 6)
	s.WantDamage(ally, 3)
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_CanHealAnOpposingAsset(t *testing.T) {
	s := NewScene(t)
	enemy := s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 9, ability.Keywords{}))
	enemy.Damage = 4
	s.ScriptRefs(0, nil, enemy)
	DeployPath(s, "Spoil Forest Colossus", 6)
	s.WantDamage(enemy, 2)
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_CanHealAHeadquarters(t *testing.T) {
	s := NewScene(t)
	hq0 := s.G.Players[0].HQ
	hq0.Damage = 6
	s.ScriptRefs(0, nil, hq0)
	DeployPath(s, "Spoil Forest Colossus", 6)
	s.WantDamage(hq0, 4)
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_HealNeverGoesBelowZero(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	ally.Damage = 1
	s.ScriptRefs(0, nil, ally)
	DeployPath(s, "Spoil Forest Colossus", 6)
	s.WantDamage(ally, 0)
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_HealingAnUndamagedAssetChangesNothing(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 9, ability.Keywords{}))
	s.ScriptRefs(0, nil, ally)
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("healing an undamaged asset leaves no damage anywhere: total %d", got)
	}
	if AssetOf(s.G, c) == nil || !s.Alive(ally) {
		t.Errorf("both assets are still on the battlefield")
	}
}

// Covers: FR-KWD-002d
func TestCard_SpoilForestColossus_HealLeavesArmorAlone(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Armored Ally", 1, 9, ability.Keywords{Armor: 2}))
	ally.Damage = 3
	s.ScriptRefs(0, nil, ally)
	DeployPath(s, "Spoil Forest Colossus", 6)
	s.WantDamage(ally, 1)
	if ally.Armor != 2 {
		t.Errorf("Heal removes damage and does not touch Armor: got %d, want 2 (FR-KWD-002d)", ally.Armor)
	}
}

// Covers: FR-KWD-002h
func TestCard_SpoilForestColossus_OpposingWardUnitCannotBeChosenButAlliedCan(t *testing.T) {
	s := NewScene(t)
	enemyWard := s.Put(1, ZoneMainTheater, Unit("Warded Enemy", 1, 9, ability.Keywords{Ward: true}))
	enemyWard.Damage = 4
	allyWard := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 9, ability.Keywords{Ward: true}))
	allyWard.Damage = 4
	s.ScriptRefs(0, nil, allyWard)
	DeployPath(s, "Spoil Forest Colossus", 6)
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one question: asked %d times", len(asked))
	}
	for _, o := range asked[0].Options {
		if o.Ref == enemyWard.ID {
			t.Errorf("an opposing Ward asset cannot be chosen by a triggered ability (FR-KWD-002h)")
		}
	}
	s.WantDamage(allyWard, 2)
	s.WantDamage(enemyWard, 4)
}

// Covers: FR-CBT-002, FR-KWD-002d
func TestCard_SpoilForestColossus_HealsAgainEachTimeItAttacks(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 1, 20, ability.Keywords{}))
	ally.Damage = 9
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	s.ScriptRefs(0, nil, ally, ally, ally)
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	a := AssetOf(s.G, c)
	s.WantDamage(ally, 7)
	ColossusCycle(s, a)
	s.Do(s.Attack(a, dummy))
	s.WantDamage(ally, 5)
	s.EndTurn()
	s.EndTurn()
	s.Do(s.Attack(a, dummy))
	s.WantDamage(ally, 3)
	if n := len(s.Asked(0)); n != 3 {
		t.Errorf("one question for the deploy and one per attack: asked %d times, want 3", n)
	}
}

// Covers: FR-CBT-002
func TestCard_SpoilForestColossus_AttackHealResolvesBeforeCombatDamage(t *testing.T) {
	// The Colossus has 6 damage on 7 health. It heals itself 2 at Step 2 (4
	// damage), then takes 2 retaliation and ends at 6. Without a Step 2 heal it
	// would take 8 and die.
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	a := AssetOf(s.G, c)
	ColossusCycle(s, a)
	a.Damage = 6
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 2, 30, ability.Keywords{}))
	s.ScriptRefs(0, nil, a)
	s.Do(s.Attack(a, def))
	if !s.Alive(a) {
		t.Fatalf("the Step 2 heal resolves before combat damage, so the Colossus survives 2 retaliation (FR-CBT-002)")
	}
	s.WantDamage(a, 6)
}

// Covers: FR-CBT-002
func TestCard_SpoilForestColossus_DefendingDoesNotHeal(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	c := DeployPath(s, "Spoil Forest Colossus", 6)
	a := AssetOf(s.G, c)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: a.ID})
	s.EndTurn()
	a.Damage = 3
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 30, ability.Keywords{}))
	s.Script(0)
	s.Do(s.Attack(hitter, a))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("only attacking triggers the Colossus: asked %d times while defending", n)
	}
	s.WantDamage(a, 4)
}

// --- Craterfall Ancient ---
// "Whenever this unit attacks, you may deal damage equal to its power to each
// of up to 2 other chosen assets."  "When this unit is killed, deal 4 damage to
// all assets."  Unit, 10 Requisition, Reserves, 6/13. Rulings SVY-R9 (you may),
// SVY-R10 (its power), SVY-R11 (up to N, distinct). Uses DeployPath,
// ColossusCycle and WantOptions from cards_path_test.go, and ScriptPlan, pick,
// yes, no, WantDealt and KindsOf from optional_upto_test.go.

// ancientBoard is the battlefield around the Ancient. Every asset has 20 or
// more health, so nothing dies in a sweep or from the Ancient's 6 or 8 damage.
type ancientBoard struct {
	ally, enemy, enemy2, ward, dummy *Asset
}

// ancientScene puts the board on the battlefield, deploys the real Ancient for
// 10 Requisition (a question on deploy fails the test) and cycles it to the Main
// Theater, Readied, with player 0 to act. Player 0 then has an empty plan.
func ancientScene(t *testing.T) (*Scene, *Asset, ancientBoard) {
	t.Helper()
	s := NewScene(t)
	b := ancientBoard{
		ally:   s.Put(0, ZoneMainTheater, Unit("Ally", 0, 20, ability.Keywords{})),
		enemy:  s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 20, ability.Keywords{})),
		enemy2: s.Put(1, ZoneMainTheater, Unit("Enemy Two", 0, 20, ability.Keywords{})),
		ward:   s.Put(1, ZoneMainTheater, Unit("Warded", 0, 20, ability.Keywords{Ward: true})),
		dummy:  s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{})),
	}
	s.ScriptPlan(0, nil, nil)
	c := DeployPath(s, "Craterfall Ancient", 10)
	anc := AssetOf(s.G, c)
	if anc == nil {
		t.Fatalf("precondition: the Ancient is on the battlefield after deploying")
	}
	ColossusCycle(s, anc)
	s.ScriptPlan(0, nil, nil)
	return s, anc, b
}

// ancientKilled passes to player 1's turn, where a 13-power Hitter destroys the
// Readied Ancient, and returns the Hitter. The Hitter has 30 health, so it
// survives the 6 retaliation and the 4 of the death trigger.
func ancientKilled(s *Scene, anc *Asset) *Asset {
	s.T.Helper()
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 13, 30, ability.Keywords{}))
	s.Do(s.Attack(hit, anc))
	if s.Alive(anc) {
		s.T.Fatalf("precondition: the Ancient is destroyed")
	}
	return hit
}

func TestCard_CraterfallAncient_EntersReservesAsSixThirteenForTenRequisition(t *testing.T) {
	s := NewScene(t)
	s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 20, ability.Keywords{}))
	s.ScriptPlan(0, nil, nil)
	c := DeployPath(s, "Craterfall Ancient", 10)
	a := AssetOf(s.G, c)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("Craterfall Ancient is on the battlefield in Reserves after deploying")
	}
	if p := a.Printed(); p.Power != 6 || p.Health != 13 {
		t.Errorf("Craterfall Ancient is a 6/13: got %d/%d", p.Power, p.Health)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("Craterfall Ancient costs 10 Requisition: %d left", s.G.Players[0].Req)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("deploying asks no question, the triggers are on attack and death: asked %d times", n)
	}
	if got := NonCombatDamage(s.G.Log); len(got) != 0 {
		t.Errorf("deploying deals no damage: %d damage events", len(got))
	}
}

// Covers: FR-CBT-002, FR-TGT-001, FR-KWD-002h
func TestCard_CraterfallAncient_AttackAsksMayThenOffersEveryOtherAssetButOpposingWard(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(b.enemy))
	s.Do(s.Attack(anc, b.dummy))
	asked := s.Asked(0)
	if want := []DecisionKind{DecideOptional, DecideTarget}; !reflect.DeepEqual(KindsOf(asked), want) {
		t.Fatalf("'you may' is asked first, then the targets: %v (SVY-R9)", KindsOf(asked))
	}
	if d := asked[1]; d.Min != 0 || d.Max != 2 {
		t.Errorf("up to 2 targets: Min 0, Max 2, got Min %d, Max %d (SVY-R11)", d.Min, d.Max)
	}
	WantOptions(t, asked[1], "other chosen assets: both Headquarters and every asset of both sides, not the Ancient, not the opposing Ward unit",
		s.G.Players[0].HQ, s.G.Players[1].HQ, b.ally, b.enemy, b.enemy2, b.dummy)
}

// Covers: SVY-R9, SVY-R11
func TestCard_CraterfallAncient_YesDealsPowerToEachOfTwoAssetsOwnHeadquartersIncluded(t *testing.T) {
	s, anc, b := ancientScene(t)
	hq0 := s.G.Players[0].HQ
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(hq0, b.enemy2))
	s.Do(s.Attack(anc, b.dummy))
	WantDealt(t, s.G, hq0, 1, 6, "the Ancient's own Headquarters is a legal choice and takes its power, 6")
	WantDealt(t, s.G, b.enemy2, 1, 6, "the second chosen asset takes 6")
	WantDealt(t, s.G, b.enemy, 0, 0, "an unchosen asset takes none")
	WantDealt(t, s.G, b.ward, 0, 0, "an unchosen Ward unit takes none")
	WantDealt(t, s.G, anc, 0, 0, "the Ancient itself is not a legal choice")
	if got := len(NonCombatDamage(s.G.Log)); got != 2 {
		t.Errorf("two chosen assets are two non-combat damage instances: %d", got)
	}
	for _, e := range NonCombatDamage(s.G.Log) {
		if e.Source != anc.ID {
			t.Errorf("the damage comes from the Ancient: source %d, want %d", e.Source, anc.ID)
		}
	}
}

// Covers: SVY-R9, SVY-R11
func TestCard_CraterfallAncient_YesCanHitTheOpposingHeadquartersAndAnAlliedUnit(t *testing.T) {
	s, anc, b := ancientScene(t)
	hq1 := s.G.Players[1].HQ
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(hq1, b.ally))
	s.Do(s.Attack(anc, b.dummy))
	WantDealt(t, s.G, hq1, 1, 6, "the opposing Headquarters takes 6")
	WantDealt(t, s.G, b.ally, 1, 6, "an allied unit takes 6: the targets are not limited to opposing assets")
}

// Covers: SVY-R11
func TestCard_CraterfallAncient_YesWithOneAssetDealsOneInstance(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(b.enemy))
	s.Do(s.Attack(anc, b.dummy))
	WantDealt(t, s.G, b.enemy, 1, 6, "the one chosen asset takes 6")
	if got := len(NonCombatDamage(s.G.Log)); got != 1 {
		t.Errorf("up to 2 allows choosing 1, which is one instance: %d", got)
	}
}

// Covers: SVY-R11
func TestCard_CraterfallAncient_YesWithZeroAssetsDamagesNothing(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick())
	s.Do(s.Attack(anc, b.dummy))
	WantNoNonCombatDamage(t, s.G, "up to 2 allows choosing none")
	WantNoInvalid(t, s.G)
}

// Covers: SVY-R9
func TestCard_CraterfallAncient_NoDealsNothingAndAsksNoTarget(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{No})
	s.Do(s.Attack(anc, b.dummy))
	WantNoNonCombatDamage(t, s.G, "the 'you may' was declined")
	if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(s.Asked(0)), want) {
		t.Errorf("a declined trigger asks no target: %v", KindsOf(s.Asked(0)))
	}
}

// Covers: SVY-R9
func TestCard_CraterfallAncient_TimeoutOnTheQuestionDeclines(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{{Timeout: true}})
	s.Do(s.Attack(anc, b.dummy))
	WantNoNonCombatDamage(t, s.G, "a timeout on 'you may' declines")
	if want := []DecisionKind{DecideOptional}; !reflect.DeepEqual(KindsOf(s.Asked(0)), want) {
		t.Errorf("a timed-out trigger asks no target: %v", KindsOf(s.Asked(0)))
	}
}

// Covers: SVY-R10
func TestCard_CraterfallAncient_DamageEqualsEffectivePowerAtResolution(t *testing.T) {
	s, anc, b := ancientScene(t)
	anc.Modifiers = []Modifier{{Layer: 5, Power: 2}} // stands in for an until-end-of-turn bonus, active this turn
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(b.enemy, b.enemy2))
	s.Do(s.Attack(anc, b.dummy))
	WantDealt(t, s.G, b.enemy, 1, 8, "power 6 plus 2 temporary is 8, not the printed 6")
	WantDealt(t, s.G, b.enemy2, 1, 8, "each chosen asset takes the same 8")
}

// Covers: FR-CBT-002
func TestCard_CraterfallAncient_AttackDamageResolvesBeforeCombatSoAKilledDefenderFizzlesTheAttack(t *testing.T) {
	s, anc, _ := ancientScene(t)
	frail := s.Put(1, ZoneMainTheater, Unit("Frail Defender", 5, 6, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(frail))
	s.Do(s.Attack(anc, frail))
	if s.Alive(frail) {
		t.Fatalf("6 damage at Step 2 destroys the 6-health defender")
	}
	s.WantDamage(anc, 0) // a destroyed defender deals no retaliation (FR-CBT-002)
}

// Covers: FR-CBT-002
func TestCard_CraterfallAncient_AsksAgainOnEachAttack(t *testing.T) {
	s, anc, b := ancientScene(t)
	s.ScriptPlan(0, nil, []Answer{Yes, Yes}, Pick(b.enemy), Pick(b.enemy))
	s.Do(s.Attack(anc, b.dummy))
	s.EndTurn()
	s.EndTurn()
	s.Do(s.Attack(anc, b.dummy))
	WantDealt(t, s.G, b.enemy, 2, 12, "each attack fires the trigger once")
	if n := len(s.Asked(0)); n != 4 {
		t.Errorf("one 'you may' and one target question per attack: asked %d times, want 4", n)
	}
}

// Covers: FR-CBT-002
func TestCard_CraterfallAncient_DefendingDoesNotTrigger(t *testing.T) {
	s, anc, _ := ancientScene(t)
	s.EndTurn()
	hit := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 30, ability.Keywords{}))
	s.Do(s.Attack(hit, anc))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("only attacking triggers the Ancient: asked %d times while defending", n)
	}
	WantNoNonCombatDamage(t, s.G, "the attack trigger does not fire when defending")
}

// Covers: FR-ZON-004
func TestCard_CraterfallAncient_FaceDownCopyAttackingAsksNothing(t *testing.T) {
	s := NewScene(t)
	fd := s.Put(0, ZoneMainTheater, s.Card("Craterfall Ancient"))
	fd.FaceDown = true
	dummy := s.Put(1, ZoneMainTheater, Unit("Dummy", 0, 30, ability.Keywords{}))
	s.ScriptPlan(0, nil, nil)
	s.Do(s.Attack(fd, dummy))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no printed trigger: asked %d times (FR-ZON-004)", n)
	}
	WantNoNonCombatDamage(t, s.G, "a face-down copy fires no attack trigger")
}

func TestCard_CraterfallAncient_DeathDealsFourToEveryAssetOfBothSidesWithoutAQuestion(t *testing.T) {
	s, anc, b := ancientScene(t)
	hit := ancientKilled(s, anc)
	hq0, hq1 := s.G.Players[0].HQ, s.G.Players[1].HQ
	for _, a := range []*Asset{hq0, hq1, b.ally, b.enemy, b.enemy2, b.dummy, hit} {
		WantDealt(t, s.G, a, 1, 4, "every asset on the battlefield takes one 4-damage instance, allied, opposing and Headquarters")
	}
	WantDealt(t, s.G, b.ward, 1, 4, "'all assets' is not a target, so an opposing Ward unit still takes 4 (FR-TGT-002)")
	if got := len(NonCombatDamage(s.G.Log)); got != 8 {
		t.Errorf("eight assets are left, so eight instances: %d", got)
	}
	for _, e := range NonCombatDamage(s.G.Log) {
		if e.Source != anc.ID {
			t.Errorf("the damage comes from the dead Ancient: source %d, want %d", e.Source, anc.ID)
		}
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the death trigger asks no question: asked %d times", n)
	}
}

func TestCard_CraterfallAncient_DeathKillsAssetsWithFourOrLessHealthAndSparesTheRest(t *testing.T) {
	s, anc, _ := ancientScene(t)
	frailAlly := s.Put(0, ZoneMainTheater, Unit("Frail Ally", 0, 4, ability.Keywords{}))
	frailEnemy := s.Put(1, ZoneMainTheater, Unit("Frail Enemy", 0, 4, ability.Keywords{}))
	sturdy := s.Put(1, ZoneMainTheater, Unit("Sturdy Enemy", 0, 5, ability.Keywords{}))
	ancientKilled(s, anc)
	if s.Alive(frailAlly) || s.Alive(frailEnemy) {
		t.Errorf("4 damage destroys 4-health assets of both sides in the same sweep")
	}
	if !s.Alive(sturdy) {
		t.Fatalf("a 5-health asset survives 4 damage")
	}
	s.WantDamage(sturdy, 4)
}

func TestCard_CraterfallAncient_DeathAppliesResistantAndArmorPerInstance(t *testing.T) {
	s, anc, _ := ancientScene(t)
	resist := s.Put(1, ZoneMainTheater, Unit("Resistant Unit", 0, 20, ability.Keywords{Resistant: 2}))
	armored := s.Put(0, ZoneMainTheater, Unit("Armored Unit", 0, 20, ability.Keywords{Armor: 3}))
	ancientKilled(s, anc)
	s.WantDamage(resist, 2) // 4 - Resistant 2 (FR-REP-004)
	s.WantDamage(armored, 1)
	if armored.Armor != 0 {
		t.Errorf("3 Armor absorbs 3 of the 4 damage 1-for-1 and is gone: Armor %d (FR-REP-004)", armored.Armor)
	}
}

// Covers: FR-CBT-003
func TestCard_CraterfallAncient_DeathWithBothHeadquartersAtFourOrLessIsAMatchDraw(t *testing.T) {
	s, anc, _ := ancientScene(t)
	s.G.Players[0].HQ.Damage = 16
	s.G.Players[1].HQ.Damage = 16
	ancientKilled(s, anc)
	if o := s.G.Outcome; !o.Over || !o.Draw {
		t.Errorf("both Headquarters die in the one sweep: outcome %+v, want Match Draw (FR-CBT-003)", o)
	}
}

// Covers: FR-CBT-003
func TestCard_CraterfallAncient_DeathWithOneHeadquartersAtFourOrLessLosesThatPlayer(t *testing.T) {
	for _, loser := range []PlayerID{0, 1} {
		s, anc, _ := ancientScene(t)
		s.G.Players[loser].HQ.Damage = 16
		ancientKilled(s, anc)
		if o := s.G.Outcome; !o.Over || o.Draw || o.Winner != 1-loser {
			t.Errorf("player %d's Headquarters dies alone: outcome %+v, want player %d wins (FR-CBT-003)", loser, o, 1-loser)
		}
	}
}

// Covers: FR-ZON-004
func TestCard_CraterfallAncient_FaceDownCopyFiresNothingWhenKilled(t *testing.T) {
	s := NewScene(t)
	ally := s.Put(0, ZoneMainTheater, Unit("Ally", 0, 20, ability.Keywords{}))
	s.Put(1, ZoneMainTheater, Unit("Enemy", 0, 20, ability.Keywords{}))
	s.ScriptPlan(0, nil, nil)
	killOnOpponentsTurn(s, s.Card("Craterfall Ancient"), true)
	WantNoNonCombatDamage(t, s.G, "a face-down Scratch Company has no printed death trigger (FR-ZON-004)")
	s.WantDamage(ally, 0)
	s.WantDamage(s.G.Players[0].HQ, 0)
}

// Covers: FR-CBT-002
func TestCard_CraterfallAncient_AttackThenLethalRetaliationFiresBothTriggers(t *testing.T) {
	s, anc, b := ancientScene(t)
	brute := s.Put(1, ZoneMainTheater, Unit("Brute", 13, 30, ability.Keywords{}))
	s.ScriptPlan(0, nil, []Answer{Yes}, Pick(b.enemy, b.ally))
	s.Do(s.Attack(anc, brute))
	if s.Alive(anc) {
		t.Fatalf("precondition: 13 retaliation destroys the 13-health Ancient")
	}
	WantDealt(t, s.G, b.enemy, 2, 10, "6 from the attack trigger, then 4 from the death trigger")
	WantDealt(t, s.G, b.ally, 2, 10, "6 from the attack trigger, then 4 from the death trigger")
	WantDealt(t, s.G, b.dummy, 1, 4, "an unchosen asset takes only the death trigger's 4")
	WantDealt(t, s.G, brute, 1, 4, "the defender takes the death trigger's 4 on top of the combat damage")
	WantDealt(t, s.G, s.G.Players[0].HQ, 1, 4, "the death trigger hits the Headquarters")
	if want := []DecisionKind{DecideOptional, DecideTarget}; !reflect.DeepEqual(KindsOf(s.Asked(0)), want) {
		t.Errorf("one 'you may' and one target question, none for the death: %v", KindsOf(s.Asked(0)))
	}
}

// --- Animoceps Shambler ---
// "Whenever this unit exhausts, chosen allied asset in the Main Theater heals
// 1."  Unit, 2 Requisition, Reserves, 2/2, yields 1R 2T (T-0064).
//
// FR-CAP-001 and SVY-R17: every change from Readied to Exhausted fires it
// (March, Attack, Generate). A March's or Attack's trigger is placed on top of
// the action and resolves before it; a Generate's trigger is placed after the
// generation completes and resolves before the player acts again. SVY-R3: the
// target is chosen when the trigger is placed, and FR-TGT-003 checks it again
// when the trigger resolves. SVY-R16: a timeout picks the first legal option
// in fixed order. Heal is FR-KWD-002d.

// putDamaged puts a Readied vanilla unit for p into zone z with the given
// damage. It sets state and asserts nothing.
func putDamaged(s *Scene, p PlayerID, z Zone, name string, health, damage int) *Asset {
	a := s.Put(p, z, Unit(name, 0, health, ability.Keywords{}))
	a.Damage = damage
	return a
}

// firstTargetDecision is the log position of the first recorded target
// decision (answered, fast-pathed or timed out), or -1.
func firstTargetDecision(g *Game) int {
	for i, e := range g.Log {
		if e.Kind == "decision" && e.Decision != nil && e.Decision.Kind == "Target" {
			return i
		}
	}
	return -1
}

func TestCard_AnimocepsShambler_DeploysToReservesReadiedAsTwoTwoAndAsksNothing(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	inst := s.Give(0, s.Card(shambler))
	s.G.Players[0].Req = 2
	s.Do(Action{Kind: ActDeploy, Player: 0, Card: inst.ID, Zone: ZoneReserves})
	a := AssetOf(s.G, inst.Card)
	if a == nil || a.Zone != ZoneReserves {
		t.Fatalf("the Shambler is on the battlefield in Reserves after deploying, got %v", a)
	}
	if p := a.Printed(); p.Power != 2 || p.Health != 2 || p.ReqYield != 1 || p.TacYield != 2 {
		t.Errorf("the Shambler is a 2/2 yielding 1R 2T: got %d/%d, %dR %dT", p.Power, p.Health, p.ReqYield, p.TacYield)
	}
	if s.G.Players[0].Req != 0 {
		t.Errorf("the Shambler costs 2 Requisition: %d left", s.G.Players[0].Req)
	}
	if a.Exhausted {
		t.Errorf("the Shambler enters Readied (FR-CAP-001)")
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("deploying is not exhausting, so the trigger does not fire: asked %d times (SVY-R17)", n)
	}
}

// Covers: FR-CAP-001, FR-QUE-001, FR-TGT-003
func TestCard_AnimocepsShambler_MarchTriggerResolvesBeforeTheMarch(t *testing.T) {
	// The Shambler marches from the Main Theater back to Reserves and is the
	// only allied asset in the Main Theater, so it is chosen. Its trigger sits
	// on top of the March and resolves first, while the Shambler is still in
	// the Main Theater, so it heals. Had the March resolved first, the
	// Shambler would be in Reserves and the heal would fizzle (FR-TGT-003).
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 1)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sh.ID})
	if sh.Zone != ZoneReserves {
		t.Fatalf("precondition: the March still resolves after the trigger: Shambler in %s, want Reserves", sh.Zone)
	}
	if sh.Damage != 0 {
		t.Errorf("a March's exhaust trigger is placed on top of the March and resolves first, while its target is still in the Main Theater, so the Shambler heals 1 (SVY-R17): damage %d, want 0", sh.Damage)
	}
	s.WantSettled("a March with the Shambler's trigger")
}

// Covers: FR-CAP-001, FR-QUE-001
func TestCard_AnimocepsShambler_GenerateTriggerResolvesBeforeTheNextAction(t *testing.T) {
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 5, 1)
	tac := s.G.Players[0].Tac
	s.ScriptRefs(0, nil, ally)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	if got, want := s.G.Players[0].Tac, tac+2; got != want {
		t.Errorf("the Shambler in the Main Theater generates its Tactics Yield of 2: Tactics %d, want %d (FR-CAP-001)", got, want)
	}
	gen, dec := LogIndex(s.G, "generate"), firstTargetDecision(s.G)
	if gen < 0 || dec < 0 {
		t.Fatalf("expected a generate event and a target decision in the log, got generate at %d, decision at %d", gen, dec)
	}
	if dec < gen {
		t.Errorf("a Generate's exhaust trigger is placed, and its target chosen, after the generation completes (SVY-R17, SVY-R3): decision event %d came before generate event %d", dec, gen)
	}
	if ally.Damage != 0 {
		t.Errorf("the trigger has resolved by the time the Generate returns, before the player acts again (SVY-R17): ally damage %d, want 0", ally.Damage)
	}
	s.WantSettled("a Generate with the Shambler's trigger")
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: ally.ID})
	s.WantDamage(ally, 0)
}

// Covers: FR-TGT-001
func TestCard_AnimocepsShambler_MarchingFromReservesCannotChooseItself(t *testing.T) {
	// SVY-R3: the target is chosen when the trigger is placed. The Shambler is
	// still in Reserves then, so it is not an asset in the Main Theater.
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneReserves, 1)
	a1 := putDamaged(s, 0, ZoneMainTheater, "Ally One", 5, 1)
	a2 := putDamaged(s, 0, ZoneMainTheater, "Ally Two", 5, 1)
	s.ScriptRefs(0, nil, a2)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sh.ID})
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "chosen allied asset in the Main Theater, placed while the Shambler is in Reserves: the two allies, not the Shambler (SVY-R3)", a1, a2)
	s.WantDamage(a2, 0)
	s.WantDamage(a1, 1)
	s.WantDamage(sh, 1)
	if sh.Zone != ZoneMainTheater {
		t.Errorf("the March resolves after the trigger: Shambler in %s, want the Main Theater", sh.Zone)
	}
}

// Covers: FR-TGT-001, FR-CBT-002
func TestCard_AnimocepsShambler_AttackingFromTheMainTheaterMayChooseItself(t *testing.T) {
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 1)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 5, 1)
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 0, 9, ability.Keywords{}))
	s.ScriptRefs(0, nil, sh)
	s.Do(s.Attack(sh, def))
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "an attacking Shambler is an allied asset in the Main Theater, so it is offered with the ally (FR-TGT-001)", sh, ally)
	s.WantDamage(sh, 0)
	s.WantDamage(ally, 1)
	s.WantDamage(def, 2)
}

// Covers: FR-TGT-001, FR-KWD-002h
func TestCard_AnimocepsShambler_OffersOnlyAlliedAssetsInTheMainTheater(t *testing.T) {
	s := NewScene(t)
	b := s.TargetBoard()
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	s.Put(0, ZoneReserves, Unit("Ally In Reserves", 1, 5, ability.Keywords{}))
	scratchMT := s.PutScratch(0)
	s.MoveTo(scratchMT, ZoneMainTheater)
	allyWard := s.Put(0, ZoneMainTheater, Unit("Warded Ally", 1, 5, ability.Keywords{Ward: true}))
	s.ScriptRefs(0, nil, b.U0)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	asked := s.Asked(0)
	if len(asked) != 1 {
		t.Fatalf("one target question: asked %d times", len(asked))
	}
	WantOptions(t, asked[0], "chosen allied asset in the Main Theater: allied units, structures and Scratch Companies there (the Shambler and an allied Ward unit included); no Reserves asset, no Headquarters, no opposing asset",
		sh, b.U0, b.S0, scratchMT, allyWard)
}

// Covers: FR-TGT-003
func TestCard_AnimocepsShambler_NoLegalTargetAsksNothingAndHealsNothing(t *testing.T) {
	// Marching from Reserves with no other allied asset in the Main Theater:
	// only damaged assets that are not legal targets exist.
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneReserves, 1)
	res := putDamaged(s, 0, ZoneReserves, "Ally In Reserves", 5, 1)
	enemy := putDamaged(s, 1, ZoneMainTheater, "Enemy", 5, 1)
	s.G.Players[0].HQ.Damage = 1
	s.Script(0)
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sh.ID})
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("with no legal target nothing is asked: asked %d times (FR-TGT-003)", n)
	}
	s.WantDamage(sh, 1)
	s.WantDamage(res, 1)
	s.WantDamage(enemy, 1)
	s.WantDamage(s.G.Players[0].HQ, 1)
	if sh.Zone != ZoneMainTheater {
		t.Errorf("the March still resolves: Shambler in %s, want the Main Theater", sh.Zone)
	}
	s.WantSettled("a March whose trigger has no legal target")
}

// Covers: FR-KWD-002d
func TestCard_AnimocepsShambler_HealsExactlyOne(t *testing.T) {
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 9, 3)
	s.ScriptRefs(0, nil, ally)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	s.WantDamage(ally, 2)
}

// Covers: FR-KWD-002d
func TestCard_AnimocepsShambler_HealingAnUndamagedAssetChangesNothing(t *testing.T) {
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 5, 0)
	s.ScriptRefs(0, nil, ally)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	if got := TotalDamage(s.G); got != 0 {
		t.Errorf("healing an undamaged asset leaves no damage anywhere: total %d (FR-KWD-002d)", got)
	}
	if !s.Alive(ally) || !s.Alive(sh) {
		t.Errorf("both assets are still on the battlefield")
	}
}

// Covers: FR-CBT-002, FR-KWD-002d
func TestCard_AnimocepsShambler_AttackHealResolvesBeforeCombatDamage(t *testing.T) {
	// The 2/2 Shambler has 1 damage and is the only allied asset in the Main
	// Theater, so it heals itself to full at Step 2, then takes 1 retaliation
	// and survives with 1 damage. Healed after combat, it would have died.
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 1)
	def := s.Put(1, ZoneMainTheater, Unit("Defender", 1, 9, ability.Keywords{}))
	s.Do(s.Attack(sh, def))
	if !s.Alive(sh) {
		t.Fatalf("the Step 2 heal resolves before combat damage, so the Shambler survives 1 retaliation (SVY-R17, FR-CBT-002)")
	}
	s.WantDamage(sh, 1)
	s.WantDamage(def, 2)
}

// Covers: FR-MOD-001
func TestCard_AnimocepsShambler_TimeoutHealsTheFirstAlliedAssetToEnterTheMainTheater(t *testing.T) {
	// SVY-R16: own assets first; Headquarters, then Reserves, then the Main
	// Theater, each zone in entry order. Only Main Theater assets are legal,
	// so the first one to enter it is healed.
	s := NewScene(t)
	s.G.Players[0].HQ.Damage = 1
	res := putDamaged(s, 0, ZoneReserves, "Ally In Reserves", 5, 1)
	first := putDamaged(s, 0, ZoneMainTheater, "First", 5, 1)
	sh := putShambler(s, 0, ZoneMainTheater, 1)
	last := putDamaged(s, 0, ZoneMainTheater, "Last", 5, 1)
	s.Script(0, Answer{Timeout: true})
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	s.WantDamage(first, 0)
	s.WantDamage(sh, 1)
	s.WantDamage(last, 1)
	s.WantDamage(res, 1)
	s.WantDamage(s.G.Players[0].HQ, 1)
}

// Covers: FR-CAP-001
func TestCard_AnimocepsShambler_HealsAgainOnEachExhaust(t *testing.T) {
	// Generate Requisition in Reserves on one turn, March on the next: two
	// exhausts, two heals. The ally is the only legal target both times.
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneReserves, 0)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 9, 3)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Requisition})
	s.WantDamage(ally, 2)
	s.EndTurn()
	s.EndTurn()
	s.Do(Action{Kind: ActMarch, Player: 0, Asset: sh.ID})
	s.WantDamage(ally, 1)
}

// Covers: FR-CBT-002
func TestCard_AnimocepsShambler_DefendingDoesNotHeal(t *testing.T) {
	// Being attacked does not exhaust the Shambler, so nothing fires.
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 5, 1)
	s.EndTurn()
	hitter := s.Put(1, ZoneMainTheater, Unit("Hitter", 1, 9, ability.Keywords{}))
	s.Script(0)
	s.Do(s.Attack(hitter, sh))
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("only the Shambler exhausting fires its trigger: asked %d times while defending", n)
	}
	s.WantDamage(ally, 1)
	s.WantDamage(sh, 1)
}

// Covers: FR-ZON-005
func TestCard_AnimocepsShambler_FaceDownCopyExhaustingHealsNothing(t *testing.T) {
	s := NewScene(t)
	sh := putShambler(s, 0, ZoneMainTheater, 0)
	sh.FaceDown = true
	ally := putDamaged(s, 0, ZoneMainTheater, "Ally", 5, 1)
	s.Script(0)
	s.Do(Action{Kind: ActGenerate, Player: 0, Asset: sh.ID, Resource: Tactics})
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("a face-down Scratch Company has no printed abilities: asked %d times (FR-ZON-005)", n)
	}
	s.WantDamage(ally, 1)
}

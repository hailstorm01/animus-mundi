package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for death ("When this is killed, ...") triggers fired by the death
// sweep (T-0008): cross-player APNAP (FR-TRG-003), the non-active player's own
// ordering (FR-TRG-002), buffering until the sweep (FR-TRG-004) and the
// face-down rule (FR-ZON-004). Collection order is battlefield order, then
// printed order (board directive #10).

// --- FR-TRG-003: cross-player APNAP ---

func TestFR_TRG_003_NonActivePlayersDeathTriggerResolvesFirst(t *testing.T) {
	// Both units kill each other. Both decks are empty and both triggers are
	// Draw 1, so whichever resolves first loses at its own sweep. The non-active
	// player's trigger sits on top of the stack, so player 1 loses and 0 wins.
	s := NewScene(t)
	s.G.Players[0].Deck = nil
	s.G.Players[1].Deck = nil
	att := s.Put(0, ZoneMainTheater, Mortal("Attacker", 1, 1, KilledTrigger(DrawN(1))))
	def := s.Put(1, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, def))
	if s.Alive(att) || s.Alive(def) {
		t.Fatalf("precondition: both units are destroyed by the combat (attacker alive=%v, defender alive=%v)", s.Alive(att), s.Alive(def))
	}
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 0 {
		t.Errorf("the non-active player's death trigger resolves first (FR-TRG-003): player 1 draws from an empty deck and loses, outcome %+v", s.G.Outcome)
	}
}

func TestFR_TRG_003_NonActiveIsRelativeToTheTurn(t *testing.T) {
	// The same combat on player 1's turn: now player 0 is non-active and resolves first.
	s := NewScene(t)
	s.EndTurn()
	s.G.Players[0].Deck = nil
	s.G.Players[1].Deck = nil
	att := s.Put(1, ZoneMainTheater, Mortal("Attacker", 1, 1, KilledTrigger(DrawN(1))))
	def := s.Put(0, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, def))
	if !s.G.Outcome.Over || s.G.Outcome.Draw || s.G.Outcome.Winner != 1 {
		t.Errorf("on player 1's turn player 0 is non-active and resolves first, so player 0 loses (FR-TRG-003): outcome %+v", s.G.Outcome)
	}
}

// --- FR-TRG-002 / FR-TRG-003: each player orders their own death triggers ---

// sweepKillsTwo has player 0 deploy a unit whose deploy trigger deals 5 damage
// to every opposing unit, so both of player 1's units die in one sweep. Player
// 1's deck top is A, B.
func sweepKillsTwo(s *Scene, d, sec *Card) []*Instance {
	s.T.Helper()
	cards := s.OnTop(1, Vanilla("A", "B")...)
	dv := s.Put(1, ZoneMainTheater, d)
	sv := s.Put(1, ZoneMainTheater, sec)
	opposing := ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit}
	s.DeployFromHand(0, TrigUnit("Sweeper", DeployTrigger(AllDamage(5, opposing))))
	if s.Alive(dv) || s.Alive(sv) {
		s.T.Fatalf("precondition: both of player 1's units die in one sweep")
	}
	return cards
}

func TestFR_TRG_002_NonActivePlayerOrdersTheirOwnDeathTriggers(t *testing.T) {
	s := NewScene(t)
	s.Script(0)
	s.Script(1, Answer{Picks: []int{0, 1}})
	sweepKillsTwo(s,
		Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))),
		Mortal("Bystander", 0, 1, KilledTrigger(ScratchN(1))))
	asked := s.Asked(1)
	if len(asked) != 1 {
		t.Fatalf("the non-active player with two simultaneous triggers is asked once, through their own chooser: asked %d times (FR-TRG-002)", len(asked))
	}
	if d := asked[0]; d.Kind != DecideOrder || d.Player != 1 || len(d.Options) != 2 || d.Min != 2 || d.Max != 2 {
		t.Errorf("the decision orders both triggers for the non-active player (DecideOrder, 2 options, Min=Max=2, Player 1): %+v", d)
	}
	if n := len(s.Asked(0)); n != 0 {
		t.Errorf("the active player has no triggers and is not asked about the non-active player's: asked %d times (FR-TRG-002)", n)
	}
}

func TestFR_TRG_003_NonActivePlayersOrderAnswerIsApplied(t *testing.T) {
	// Options are in collection order: 0 = Defender's Draw, 1 = Bystander's Scratch.
	// Answer [1 0] places Scratch first and Draw on top, so Draw resolves first.
	s := NewScene(t)
	s.Script(0)
	s.Script(1, Answer{Picks: []int{1, 0}})
	cards := sweepKillsTwo(s,
		Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))),
		Mortal("Bystander", 0, 1, KilledTrigger(ScratchN(1))))
	p := s.G.Players[1]
	if !InHand(p, cards[0]) || !Scratched(p, cards[1]) {
		t.Errorf("answer [1 0]: the Draw trigger resolves first and takes the top card, then Scratch takes the next (FR-TRG-003)")
	}

	s2 := NewScene(t)
	s2.Script(0)
	s2.Script(1, Answer{Picks: []int{0, 1}})
	cards2 := sweepKillsTwo(s2,
		Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))),
		Mortal("Bystander", 0, 1, KilledTrigger(ScratchN(1))))
	p2 := s2.G.Players[1]
	if !Scratched(p2, cards2[0]) || !InHand(p2, cards2[1]) {
		t.Errorf("answer [0 1]: the Scratch trigger resolves first and takes the top card, then Draw takes the next (FR-TRG-003)")
	}
}

func TestFR_TRG_002_BothPlayersWithTwoTriggersAreEachAskedOnceAboutTheirOwn(t *testing.T) {
	s := NewScene(t)
	s.Script(0, Answer{Timeout: true})
	s.Script(1, Answer{Timeout: true})
	att := s.Put(0, ZoneMainTheater, Mortal("Attacker", 1, 1, KilledTrigger(DrawN(1)), KilledTrigger(DrawN(1))))
	def := s.Put(1, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1)), KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, def))
	for p := PlayerID(0); p < 2; p++ {
		asked := s.Asked(p)
		if len(asked) != 1 {
			t.Fatalf("player %d has two simultaneous triggers and is asked once: asked %d times (FR-TRG-003)", p, len(asked))
		}
		if asked[0].Kind != DecideOrder || asked[0].Player != p || len(asked[0].Options) != 2 {
			t.Errorf("player %d orders only their own two triggers: %+v", p, asked[0])
		}
	}
}

// --- collection order fallback (directive #10) ---

func TestFR_TRG_003_DeathTriggersOfOneAssetFallBackToPrintedOrder(t *testing.T) {
	// 0 = Draw, 1 = Scratch. Printed order places Draw first, so Scratch resolves
	// first and takes the top card.
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A", "B")...)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1)), KilledTrigger(ScratchN(1))))
	s.Do(s.Attack(att, def))
	p := s.G.Players[1]
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("without a chooser one asset's death triggers are placed in printed order, so the last printed resolves first")
	}
}

func TestFR_TRG_003_SimultaneousDeathsFallBackToBattlefieldOrder(t *testing.T) {
	// The earlier asset in battlefield order (Defender, Draw) is placed first and
	// resolves last; the later one (Bystander, Scratch) resolves first.
	s := NewScene(t)
	cards := sweepKillsTwo(s,
		Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))),
		Mortal("Bystander", 0, 1, KilledTrigger(ScratchN(1))))
	p := s.G.Players[1]
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("collection order is battlefield order: the earlier asset's trigger is placed first and resolves last (directive #10)")
	}
}

// --- FR-TRG-004: death triggers wait for the sweep, and resolve without their source ---

func TestFR_TRG_004_DeathTriggersAreOrderedAfterTheSweepAndResolveWithoutTheirSource(t *testing.T) {
	s := NewScene(t)
	p := s.G.Players[1]
	cards := s.OnTop(1, Vanilla("A", "B")...)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1)), KilledTrigger(ScratchN(1))))
	handBefore := len(p.Hand)
	var handAtAsk int
	var aliveAtAsk bool
	s.Fx.SetChooser(1, func(_ *Game, _ Decision) Answer {
		handAtAsk = len(p.Hand)
		aliveAtAsk = s.Alive(def)
		return Answer{Picks: []int{0, 1}}
	})
	s.Do(s.Attack(att, def))
	if aliveAtAsk {
		t.Errorf("the sweep has completed before the death triggers are placed (FR-TRG-004): source still on the battlefield")
	}
	if handAtAsk != handBefore {
		t.Errorf("no death trigger has resolved when the player orders them: hand %d, want %d (FR-TRG-004)", handAtAsk, handBefore)
	}
	if !Scratched(p, cards[0]) || !InHand(p, cards[1]) {
		t.Errorf("both death triggers resolve although their source has left the battlefield")
	}
	if len(s.G.Stack) != 0 {
		t.Errorf("the stack is empty once the death triggers have resolved: %d items", len(s.G.Stack))
	}
}

func TestFR_TRG_004_SingleDeathTriggerResolvesWithoutQuestion(t *testing.T) {
	s := NewScene(t)
	cards := s.OnTop(1, Vanilla("A", "B")...)
	s.Script(0)
	s.Script(1)
	att := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.Put(1, ZoneMainTheater, Mortal("Defender", 1, 1, KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, def))
	p := s.G.Players[1]
	if !InHand(p, cards[0]) || InHand(p, cards[1]) {
		t.Errorf("a Draw 1 death trigger draws exactly the top card")
	}
	if len(s.Asked(0))+len(s.Asked(1)) != 0 {
		t.Errorf("one trigger needs no ordering question (FR-TRG-003)")
	}
}

func TestFR_TRG_004_MatchEndedBySweepResolvesNoDeathTrigger(t *testing.T) {
	// The attacker kills the nearly dead HQ and dies in the same sweep. The match
	// is over, so the attacker's death trigger never resolves.
	s := NewScene(t)
	cards := s.OnTop(0, Vanilla("A")...)
	s.G.Players[1].HQ.Damage = 19
	att := s.Put(0, ZoneMainTheater, Mortal("Attacker", 1, 1, KilledTrigger(DrawN(1))))
	s.Do(s.Attack(att, s.G.Players[1].HQ))
	if s.Alive(att) {
		t.Fatalf("precondition: the attacker dies to the HQ's combat damage")
	}
	if !s.G.Outcome.Over || s.G.Outcome.Winner != 0 {
		t.Fatalf("precondition: destroying the HQ wins the match for player 0: %+v", s.G.Outcome)
	}
	if InHand(s.G.Players[0], cards[0]) {
		t.Errorf("the match ended at the sweep, so the buffered death trigger is discarded (FR-TRG-004)")
	}
}

// --- FR-ZON-004: a face-down Scratch Company has no abilities ---

func TestFR_ZON_004_FaceDownScratchCompanyFiresNoDeathTrigger(t *testing.T) {
	for _, faceDown := range []bool{true, false} {
		s := NewScene(t)
		cards := s.OnTop(1, Vanilla("A", "B")...)
		s.Script(1, Answer{Timeout: true})
		att := s.Put(0, ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
		def := s.Put(1, ZoneMainTheater, Mortal("Printed", 1, 1, KilledTrigger(DrawN(1)), KilledTrigger(DrawN(1))))
		def.FaceDown = faceDown
		s.Do(s.Attack(att, def))
		if s.Alive(def) {
			t.Fatalf("faceDown=%v: precondition: the unit is destroyed", faceDown)
		}
		p := s.G.Players[1]
		fired := InHand(p, cards[0])
		if faceDown && (fired || len(s.Asked(1)) != 0) {
			t.Errorf("a face-down Scratch Company never fires printed death triggers, and is not asked to order any (FR-ZON-004)")
		}
		if !faceDown && !fired {
			t.Errorf("control: the same face-up unit does fire its printed death triggers")
		}
	}
}

// --- playouts: a rejected chooser answer is an error ---

// deployPolicy deploys to Reserves whenever it can, else ends the turn.
func deployPolicy(_ *Game, legal []Action) Action {
	for _, a := range legal {
		if a.Kind == ActDeploy && a.Zone == ZoneReserves {
			return a
		}
	}
	for _, a := range legal {
		if a.Kind == ActEndTurn {
			return a
		}
	}
	return legal[0]
}

func twoTriggerDeck() DeckList {
	main := make([]*Card, 50)
	for i := range main {
		main[i] = TrigUnit("Twin", DeployTrigger(DrawN(1)), DeployTrigger(ScratchN(1)))
	}
	return DeckList{HQ: Hq(3, 20), Main: main}
}

// playDeploy plays g to completion with deployPolicy for both seats, as sim.Playout
// would (sim imports engine, so it cannot be called here): it checks invariants
// after every action and returns an error on a rejected chooser answer.
func playDeploy(g *Game) error {
	for !g.Outcome.Over {
		if g.Turn > 400 {
			return fmt.Errorf("match did not end within %d turns", 400)
		}
		a := deployPolicy(g, g.LegalActions())
		logged := len(g.Log)
		if err := g.Apply(a); err != nil {
			return fmt.Errorf("turn %d: policy chose an action LegalActions offered but Apply rejected: %w", g.Turn, err)
		}
		for _, e := range g.Log[logged:] {
			if e.Kind == "invalid-answer" {
				return fmt.Errorf("turn %d after %s: a chooser answer was rejected: %s", g.Turn, a.Kind, e.Detail)
			}
		}
		if err := g.CheckInvariants(); err != nil {
			return fmt.Errorf("turn %d after %s: %w", g.Turn, a.Kind, err)
		}
	}
	return nil
}

func playoutWith(t *testing.T, ch Chooser) error {
	t.Helper()
	g, err := NewGame(Config{Seed: 3, Decks: [2]DeckList{twoTriggerDeck(), twoTriggerDeck()}, Choosers: [2]Chooser{ch, ch}})
	if err != nil {
		t.Fatal(err)
	}
	return playDeploy(g)
}

func TestPlayout_InvalidOrderAnswerIsAnError(t *testing.T) {
	bad := func(_ *Game, _ Decision) Answer { return Answer{Picks: []int{0, 0}} }
	if err := playoutWith(t, bad); err == nil {
		t.Errorf("a playout whose chooser gives an invalid ordering answer must return an error")
	}
}

func TestPlayout_ValidAndTimedOutOrderAnswersAreNotErrors(t *testing.T) {
	good := func(_ *Game, d Decision) Answer {
		picks := make([]int, len(d.Options))
		for i := range picks {
			picks[i] = i
		}
		return Answer{Picks: picks}
	}
	if err := playoutWith(t, good); err != nil {
		t.Errorf("control: valid ordering answers must not fail a playout: %v", err)
	}
	timeout := func(_ *Game, _ Decision) Answer { return Answer{Timeout: true} }
	if err := playoutWith(t, timeout); err != nil {
		t.Errorf("control: a timed-out answer is not a rejected answer: %v", err)
	}
}

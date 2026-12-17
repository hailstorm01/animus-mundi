package sim

import (
	"animus-mundi/pkg/engine/ability"
	"path/filepath"
	"strings"
	"testing"

	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/enginetest"
)

// Tests for T-0026: the damage-sequence and targeting monitors, and the event
// facts they read. Each TestDamage_Case<N> is Acceptance Case N.

var (
	damageRules    = []string{"FR-CBT-002", "FR-KWD-002b", "FR-KWD-002c", "FR-KWD-002k", "FR-REP-004"}
	targetingRules = []string{"FR-KWD-002h", "FR-TGT-001", "SVY-R3"}
)

// damageDecks gives both seats cards with the mitigation keywords.
func damageDecks() [2]engine.DeckList {
	pool := []*engine.Card{
		enginetest.Unit("Vanilla", 3, 5, ability.Keywords{}),
		enginetest.Unit("Wall", 2, 9, ability.Keywords{Stalwart: true}),
		enginetest.Unit("Tough", 1, 9, ability.Keywords{Resistant: 1}),
		enginetest.Unit("Plated", 2, 9, ability.Keywords{Armor: 2}),
		enginetest.Unit("Warded", 1, 9, ability.Keywords{Ward: true}),
	}
	return [2]engine.DeckList{{HQ: enginetest.Hq(3, 20), Main: pool}, {HQ: enginetest.Hq(3, 20), Main: pool}}
}

func damageFeed() *feed {
	f := &feed{m: NewMonitors(damageDecks(), 3)}
	f.event(engine.Event{Kind: "match-start", Player: -1, Start: &engine.MatchStart{Seed: feedSeed}})
	return f
}

// powered is a snapshot asset with an effective power and Armor pool.
func powered(id int, card string, owner int, power, armor int) engine.AssetSnap {
	a := snapAsset(id, card, owner, zMT)
	a.Power, a.Armor = power, armor
	return a
}

// dmgEvent is a damage event from asset src to asset tgt.
func dmgEvent(src, tgt, raw int, combat bool, armor, absorbed, amount int) engine.Event {
	return engine.Event{Kind: "damage", Player: -1, Source: src, Target: tgt,
		Raw: raw, Combat: combat, Armor: armor, Absorbed: absorbed, Amount: amount}
}

func combatEvent(att, def int) engine.Event {
	return engine.Event{Kind: "combat", Player: -1, Source: att, Target: def}
}

// damageCase feeds a snapshot, then events, and returns the feed and the Seq
// of the last event sent. A damage event reports its target's keywords in the
// snapshot, as the engine does.
func damageCase(snap engine.Snapshot, evs ...engine.Event) (*feed, int) {
	f := damageFeed()
	f.settle(snap)
	seq := 0
	for _, e := range evs {
		if t := find(snap, e.Target); t != nil && e.Kind == "damage" {
			e.Resistant, e.Stalwart = t.Keywords.Resistant, t.Keywords.Stalwart
		}
		seq = f.event(e)
	}
	return f, seq
}

func TestDamage_Case3_DamageSequence(t *testing.T) {
	// Attacker 10 (power 3) and defender 11 of the given card.
	board := func(card string, armor int) engine.Snapshot {
		return baseSnap(0, 0, powered(10, "Vanilla", 0, 3, 0), powered(11, card, 1, 2, armor))
	}
	cases := []struct {
		name string
		snap engine.Snapshot
		evs  []engine.Event
	}{
		{"Amount ignores Resistant", board("Tough", 0),
			[]engine.Event{dmgEvent(10, 11, 3, false, 0, 0, 3)}},
		{"Stalwart applied to non-combat damage", board("Wall", 0),
			[]engine.Event{dmgEvent(10, 11, 3, false, 0, 0, 1)}},
		{"Stalwart not applied to combat damage", board("Wall", 0),
			[]engine.Event{combatEvent(10, 11), dmgEvent(10, 11, 3, true, 0, 0, 3)}},
		{"Armor absorbs nothing", board("Plated", 2),
			[]engine.Event{dmgEvent(10, 11, 2, false, 2, 0, 2)}},
		{"Armor does not match the snapshot", board("Plated", 2),
			[]engine.Event{dmgEvent(10, 11, 2, false, 1, 1, 1)}},
		{"combat Raw differs from the attacker's power", board("Vanilla", 0),
			[]engine.Event{combatEvent(10, 11), dmgEvent(10, 11, 5, true, 0, 0, 5)}},
		{"third Combat damage after one combat", board("Vanilla", 0),
			[]engine.Event{combatEvent(10, 11), dmgEvent(10, 11, 3, true, 0, 0, 3), dmgEvent(11, 10, 2, true, 0, 0, 2),
				dmgEvent(10, 11, 3, true, 0, 0, 3)}},
	}
	for _, c := range cases {
		f, seq := damageCase(c.snap, c.evs...)
		wantViolation(t, c.name, f.m, "damage-sequence", damageRules, seq)
	}

	// Valid sequences.
	f, _ := damageCase(board("Plated", 2),
		combatEvent(10, 11),
		dmgEvent(11, 10, 2, true, 0, 0, 2),
		dmgEvent(10, 11, 3, true, 2, 2, 1))
	wantClean(t, "combat pair into Armor, reversed order", f.m)
	wantCounts(t, "combat pair", f.m, "damage-sequence", "FR-REP-004", "FR-CBT-002", "FR-KWD-002k")

	f, _ = damageCase(board("Plated", 2),
		dmgEvent(10, 11, 1, false, 2, 1, 0),
		dmgEvent(10, 11, 2, false, 1, 1, 1))
	wantClean(t, "two hits on one Armor pool", f.m)

	f, _ = damageCase(board("Wall", 0), combatEvent(10, 11),
		dmgEvent(10, 11, 3, true, 0, 0, 1), dmgEvent(11, 10, 2, true, 0, 0, 2),
		dmgEvent(10, 11, 3, false, 0, 0, 3))
	wantClean(t, "Stalwart caps only combat", f.m)
	wantCounts(t, "Stalwart", f.m, "damage-sequence", "FR-KWD-002c")

	f, _ = damageCase(board("Tough", 0), dmgEvent(10, 11, 3, false, 0, 0, 2))
	wantClean(t, "Resistant", f.m)
	wantCounts(t, "Resistant", f.m, "damage-sequence", "FR-KWD-002b")
}

func TestDamage_Case3_Targeting(t *testing.T) {
	target := func(player int, refs ...int) engine.Event {
		return engine.Event{Kind: "decision", Player: player,
			Decision: &engine.DecisionRecord{Kind: "Target", Player: player, Refs: refs}}
	}
	board := baseSnap(0, 0, powered(10, "Vanilla", 0, 3, 0), powered(11, "Vanilla", 1, 3, 0), powered(12, "Warded", 1, 1, 0))

	// The first event after the decision breaks the rule; the violation is
	// reported at the decision.
	f, _ := damageCase(board, target(0, 11))
	dseq := f.seq
	f.event(dmgEvent(10, 11, 1, false, 0, 0, 1))
	wantViolation(t, "Target decision followed by damage", f.m, "targeting", targetingRules, dseq)

	f, _ = damageCase(board, target(0, 11))
	dseq = f.seq
	f.event(engine.Event{Kind: "place", Player: 1, Detail: "player 1 places Attack on the stack"})
	wantViolation(t, "place from the other player", f.m, "targeting", targetingRules, dseq)

	f, seq := damageCase(board, target(0, 11, 12))
	wantViolation(t, "opponent's Ward asset offered", f.m, "targeting", targetingRules, seq)

	// Valid.
	f, _ = damageCase(board, target(0, 11), target(0, 11),
		engine.Event{Kind: "place", Player: 0, Detail: "player 0 places ability on the stack"})
	wantClean(t, "two slots then a place", f.m)
	wantCounts(t, "two slots then a place", f.m, "targeting", "FR-TGT-001", "SVY-R3", "FR-KWD-002h")

	// An allied Ward asset is a fine option.
	f, _ = damageCase(board, target(1, 12, 11),
		engine.Event{Kind: "place", Player: 1, Detail: "player 1 places ability on the stack"})
	wantClean(t, "allied Ward asset offered", f.m)

	// The game ends after a Target decision: dropped.
	f, _ = damageCase(board, target(0, 11))
	wantClean(t, "decision at game end", f.m)
}

// Case 2 (sweep): every Deploy, March, Attack and Scratch action is followed,
// past any decisions, by the place event of its item.
func TestDamage_Case2_PlaceFollowsEveryAction(t *testing.T) {
	var cols []*gameCollector
	opt := SimOptions{DeckNames: simDeckNames, Observer: func(game int, s uint64) engine.Observer {
		c := &gameCollector{}
		cols = append(cols, c)
		return c
	}}
	if _, err := SimulateWith(simStarterDecks(t), 20, 1, 400, opt); err != nil {
		t.Fatal(err)
	}
	checked := map[string]int{}
	for g, c := range cols {
		for i, e := range c.events {
			if e.Kind != "action" {
				continue
			}
			kind, _, _ := strings.Cut(e.Detail, " ")
			switch kind {
			case "Deploy", "March", "Attack", "Scratch":
			default:
				continue
			}
			j := i + 1
			for j < len(c.events) && c.events[j].Kind == "decision" {
				j++
			}
			if j >= len(c.events) {
				t.Errorf("game %d: %s action at event %d has no event after it", g+1, kind, e.Seq)
				continue
			}
			p := c.events[j]
			ok := p.Kind == "place" && p.Player == e.Player
			if kind == "Deploy" {
				ok = ok && p.Inst == e.Inst
			} else {
				ok = ok && p.Source == e.Source
			}
			if !ok {
				t.Errorf("game %d: %s action at event %d is followed by %+v, want its place event", g+1, kind, e.Seq, p)
			}
			checked[kind]++
		}
	}
	for _, k := range []string{"Deploy", "March", "Attack", "Scratch"} {
		if checked[k] == 0 {
			t.Errorf("no %s action in 20 games", k)
		}
	}
}

// Case 4: the monitors hold on real games.
func TestDamage_Case4_RealGamesAreClean(t *testing.T) {
	games, stressGames := 500, 200
	if testing.Short() {
		games, stressGames = 50, 20
	}
	cards, err := engine.LoadCards(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	var stress [2]engine.DeckList
	for i, f := range []string{"SOULLESS", "CONCORDIA"} {
		if stress[i], err = FactionDeck(cards, f); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []struct {
		name   string
		policy func(seed uint64) Policy
	}{{"RandomPolicy", nil}, {"ProgressPolicy", ProgressPolicy}} {
		if _, err := SimulateWith(simStarterDecks(t), games, 1, 400, SimOptions{DeckNames: simDeckNames, Policy: p.policy}); err != nil {
			t.Errorf("%s, starter decks: %v", p.name, err)
		}
		if _, err := SimulateWith(stress, stressGames, 1, 400, SimOptions{Policy: p.policy}); err != nil {
			t.Errorf("%s, stress decks: %v", p.name, err)
		}
	}
}

func TestDamage_RedirectedCombat(t *testing.T) {
	board := baseSnap(0, 0,
		powered(10, "Vanilla", 0, 3, 0),
		powered(11, "Vanilla", 1, 2, 0),
		powered(12, "Plated", 1, 2, 2),
		powered(13, "Vanilla", 0, 3, 0),
	)
	rep := func(src, tgt int) engine.Event {
		return engine.Event{Kind: "replace", Player: -1, Source: src, Target: tgt}
	}

	t.Run("redirected attacker half", func(t *testing.T) {
		f, _ := damageCase(board,
			combatEvent(10, 11),
			rep(12, 11),
			dmgEvent(10, 12, 3, true, 2, 2, 1),
			dmgEvent(11, 10, 2, true, 0, 0, 2),
		)
		wantClean(t, "redirected attacker half", f.m)
		wantCounts(t, "redirected attacker half", f.m, "damage-sequence", "FR-CBT-002", "FR-KWD-002k")
	})

	t.Run("redirected defender half", func(t *testing.T) {
		f, _ := damageCase(board,
			combatEvent(10, 11),
			dmgEvent(10, 11, 3, true, 0, 0, 3),
			rep(13, 10),
			dmgEvent(11, 13, 2, true, 0, 0, 2),
		)
		wantClean(t, "redirected defender half", f.m)
	})

	t.Run("redirected hit with the wrong raw", func(t *testing.T) {
		f, seq := damageCase(board,
			combatEvent(10, 11),
			dmgEvent(11, 10, 2, true, 0, 0, 2),
			rep(12, 11),
			dmgEvent(10, 12, 5, true, 2, 2, 3),
		)
		wantViolation(t, "wrong raw", f.m, "damage-sequence", damageRules, seq)
		if v := f.m.Violation(); v != nil && !strings.Contains(v.Detail, "want the dealer's effective power 3") {
			t.Errorf("got detail %q, want it to contain %q", v.Detail, "want the dealer's effective power 3")
		}
	})

	t.Run("no replace event, no redirect", func(t *testing.T) {
		f, seq := damageCase(board,
			combatEvent(10, 11),
			dmgEvent(10, 12, 3, true, 2, 2, 1),
		)
		wantViolation(t, "no replace", f.m, "damage-sequence", damageRules, seq)
		if v := f.m.Violation(); v != nil && !strings.Contains(v.Detail, "is not the attacker 10 / defender 11 exchange") {
			t.Errorf("got detail %q, want it to contain %q", v.Detail, "is not the attacker 10 / defender 11 exchange")
		}
	})

	t.Run("redirect from another target does not apply", func(t *testing.T) {
		f, seq := damageCase(board,
			combatEvent(10, 11),
			rep(12, 13),
			dmgEvent(10, 12, 3, true, 2, 2, 1),
		)
		wantViolation(t, "redirect from other target", f.m, "damage-sequence", damageRules, seq)
		if v := f.m.Violation(); v != nil && !strings.Contains(v.Detail, "is not the attacker 10 / defender 11 exchange") {
			t.Errorf("got detail %q, want it to contain %q", v.Detail, "is not the attacker 10 / defender 11 exchange")
		}
	})

	t.Run("redirect consumed by next damage event", func(t *testing.T) {
		f, seq := damageCase(board,
			combatEvent(10, 11),
			rep(12, 10),
			dmgEvent(10, 11, 3, true, 0, 0, 3),
			dmgEvent(11, 12, 2, true, 2, 2, 0),
		)
		wantViolation(t, "redirect consumed", f.m, "damage-sequence", damageRules, seq)
		if v := f.m.Violation(); v != nil && !strings.Contains(v.Detail, "is not the attacker 10 / defender 11 exchange") {
			t.Errorf("got detail %q, want it to contain %q", v.Detail, "is not the attacker 10 / defender 11 exchange")
		}
	})

	t.Run("replace event outside exchange", func(t *testing.T) {
		f1, _ := damageCase(board,
			rep(12, 11),
			dmgEvent(10, 12, 3, false, 2, 2, 1),
		)
		wantClean(t, "outside exchange non-combat", f1.m)

		f2, seq2 := damageCase(board,
			rep(12, 11),
			dmgEvent(10, 12, 3, true, 2, 2, 1),
		)
		wantViolation(t, "outside exchange combat", f2.m, "damage-sequence", damageRules, seq2)
		if v := f2.m.Violation(); v != nil && !strings.Contains(v.Detail, "outside a combat exchange") {
			t.Errorf("got detail %q, want it to contain %q", v.Detail, "outside a combat exchange")
		}
	})
}

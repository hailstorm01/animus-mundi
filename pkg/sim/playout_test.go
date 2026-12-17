package sim

import (
	"animus-mundi/pkg/engine/ability"
	"path/filepath"
	"sort"
	"testing"

	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/enginetest"
)

// keywordDeck exercises every M1 keyword.
func keywordDeck() []*engine.Card {
	pool := []*engine.Card{
		enginetest.Unit("Vanilla", 2, 2, ability.Keywords{}),
		enginetest.Unit("Resister", 1, 3, ability.Keywords{Resistant: 1}),
		enginetest.Unit("Brittle", 3, 2, ability.Keywords{Resistant: -1}),
		enginetest.Unit("Stalwart", 1, 2, ability.Keywords{Stalwart: true}),
		enginetest.Unit("Brawler", 1, 3, ability.Keywords{Aggressive: 2}),
		enginetest.Unit("Ghost", 2, 1, ability.Keywords{Ethereal: true}),
		enginetest.Unit("Warded", 2, 2, ability.Keywords{Ward: true}),
		enginetest.Unit("Sneak", 1, 2, ability.Keywords{Versatile: true}),
		enginetest.Unit("Bodyguard", 0, 4, ability.Keywords{Guardian: true}),
		enginetest.Unit("Plated", 2, 1, ability.Keywords{Armor: 2}),
		enginetest.Unit("Slowpoke", 3, 3, ability.Keywords{DeploysExhausted: true}),
		enginetest.Structure("Bastion", 0, 6, ability.Keywords{Guardian: true}),
	}
	for i, c := range pool {
		c.ReqCost = i % 3
		c.TacCost = i % 2
	}
	var deck []*engine.Card
	for len(deck) < 50 {
		deck = append(deck, pool[len(deck)%len(pool)])
	}
	return deck
}

func TestRandomPlayoutsTerminateAndHoldInvariants(t *testing.T) {
	games := 300
	if testing.Short() {
		games = 30
	}
	for seed := range uint64(games) {
		decks := [2]engine.DeckList{{HQ: enginetest.Hq(3, 20), Main: keywordDeck()}, {HQ: enginetest.Hq(2, 25), Main: keywordDeck()}}
		mon := NewMonitors(decks, int(seed)+1)
		g, err := engine.NewGame(engine.Config{Seed: seed, Decks: decks, Observer: mon})
		if err != nil {
			t.Fatal(err)
		}
		_, err = Playout(g, [2]Policy{RandomPolicy(seed, 0.1), RandomPolicy(seed+1000, 0.1)}, 400)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if v := mon.Violation(); v != nil {
			t.Fatalf("seed %d: %v", seed, v)
		}
	}
}

func TestPlayoutsAreDeterministicPerSeed(t *testing.T) {
	run := func() (engine.Outcome, int) {
		g, _ := engine.NewGame(engine.Config{Seed: 42, Decks: [2]engine.DeckList{{HQ: enginetest.Hq(3, 20), Main: keywordDeck()}, {HQ: enginetest.Hq(3, 20), Main: keywordDeck()}}})
		res, err := Playout(g, [2]Policy{RandomPolicy(1, 0.1), RandomPolicy(2, 0.1)}, 400)
		if err != nil {
			t.Fatal(err)
		}
		return res.Outcome, res.Actions
	}
	o1, n1 := run()
	o2, n2 := run()
	if o1 != o2 || n1 != n2 {
		t.Fatalf("same seed produced different matches: %+v/%d vs %+v/%d", o1, n1, o2, n2)
	}
}

func TestLoadCardsFromRepositoryData(t *testing.T) {
	cards, err := engine.LoadCards(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) < 150 {
		t.Fatalf("loaded %d cards, expected the full catalog", len(cards))
	}
	var supported []string
	for name, c := range cards {
		if c.Supported() {
			supported = append(supported, name)
		}
	}
	sort.Strings(supported)
	t.Logf("%d of %d cards are executable by the kernel: %v", len(supported), len(cards), supported)
}

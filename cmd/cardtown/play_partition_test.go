package main

import (
	"bufio"
	"bytes"
	"slices"
	"strings"
	"testing"

	"animus-mundi/pkg/engine"
)

// Tests for T-0360 (ADR 0010, FR-MOD-001): terminalChooser lists a partition's
// destinations and limits, asks for one option per card, and explains an
// answer that Decision.Valid refuses.

func TestPlay_ChooserExplainsAPartition(t *testing.T) {
	look3 := engine.Decision{
		Kind:   engine.DecideLook,
		Prompt: "Look at the top 3 cards of your deck",
		Hidden: true,
		Min:    3,
		Max:    3,
		Parts: []engine.Part{
			{Label: "Deploy for free", Min: 0, Max: 1},
			{Label: "Into your hand", Min: 1, Max: 1},
			{Label: "Bottom of your deck", Min: 1, Max: 2},
		},
		Options: []engine.Option{
			{Label: "Card 1, Alpha: deploy to Reserves", Ref: 11, Part: 0},
			{Label: "Card 1, Alpha: into your hand", Ref: 11, Part: 1},
			{Label: "Card 1, Alpha: bottom of your deck", Ref: 11, Part: 2},
			{Label: "Card 2, Beta: into your hand", Ref: 12, Part: 1},
			{Label: "Card 2, Beta: bottom of your deck", Ref: 12, Part: 2},
			{Label: "Card 3, Alpha: deploy to Reserves", Ref: 13, Part: 0},
			{Label: "Card 3, Alpha: into your hand", Ref: 13, Part: 1},
			{Label: "Card 3, Alpha: bottom of your deck", Ref: 13, Part: 2},
		},
	}
	look1 := engine.Decision{
		Kind:   engine.DecideLook,
		Prompt: "Look at the top 1 cards of your deck",
		Hidden: true,
		Min:    1,
		Max:    1,
		Parts: []engine.Part{
			{Label: "Deploy for free", Min: 0, Max: 0},
			{Label: "Into your hand", Min: 0, Max: 1},
			{Label: "Bottom of your deck", Min: 0, Max: 1},
		},
		Options: []engine.Option{
			{Label: "Same", Ref: 11, Part: 1},
			{Label: "Same", Ref: 11, Part: 2},
		},
	}

	const listing3 = "Look at the top 3 cards of your deck\n" +
		"  1) Card 1, Alpha: deploy to Reserves\n" +
		"  2) Card 1, Alpha: into your hand\n" +
		"  3) Card 1, Alpha: bottom of your deck\n" +
		"  4) Card 2, Beta: into your hand\n" +
		"  5) Card 2, Beta: bottom of your deck\n" +
		"  6) Card 3, Alpha: deploy to Reserves\n" +
		"  7) Card 3, Alpha: into your hand\n" +
		"  8) Card 3, Alpha: bottom of your deck\n" +
		"Where the cards go, and how many each place takes:\n" +
		"  Deploy for free: up to 1\n" +
		"  Into your hand: exactly 1\n" +
		"  Bottom of your deck: 1 to 2\n" +
		"Cards go to each place in the order you name them. On the bottom of a deck, the first one named ends highest.\n"
	const ask3 = "Choose one option per card, 3 in all (space-separated): "

	for _, tc := range []struct {
		name  string
		d     engine.Decision
		input string
		picks []int
		want  string
	}{
		{
			"1 valid answer accepted at once",
			look3,
			"8 4 3\n", []int{7, 3, 2},
			listing3 + ask3,
		},
		{
			"2 two options for the same card and a card left out",
			look3,
			"1 2 5\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice: options 1 and 2 are the same card; a card is left out (options 6, 7, 8)\n" +
				ask3,
		},
		{
			"3 an option named twice",
			look3,
			"1 4 8 8\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice: option 8 is named twice\n" +
				ask3,
		},
		{
			"4 empty line leaves every card out",
			look3,
			"\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice: a card is left out (options 1, 2, 3); a card is left out (options 4, 5); a card is left out (options 6, 7, 8)\n" +
				ask3,
		},
		{
			"5 deploy over max and hand under min",
			look3,
			"1 5 6\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice: Deploy for free takes up to 1, not 2; Into your hand takes exactly 1, not 0\n" +
				ask3,
		},
		{
			"6 hand under min and bottom over max",
			look3,
			"3 5 8\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice: Into your hand takes exactly 1, not 0; Bottom of your deck takes 1 to 2, not 3\n" +
				ask3,
		},
		{
			"7 option number out of range",
			look3,
			"9\n8 4 3\n", []int{7, 3, 2},
			listing3 + ask3 +
				"Invalid choice \"9\": must be a number between 1 and 8\n" +
				ask3,
		},
		{
			"8 one card lists identical labels and none limit",
			look1,
			"2\n", []int{1},
			"Look at the top 1 cards of your deck\n" +
				"  1) Same\n" +
				"  2) Same\n" +
				"Where the cards go, and how many each place takes:\n" +
				"  Deploy for free: none\n" +
				"  Into your hand: up to 1\n" +
				"  Bottom of your deck: up to 1\n" +
				"Cards go to each place in the order you name them. On the bottom of a deck, the first one named ends highest.\n" +
				"Choose one option per card, 1 in all (space-separated): ",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			a := terminalChooser(bufio.NewScanner(strings.NewReader(tc.input)), &out)(nil, tc.d)
			if !slices.Equal(a.Picks, tc.picks) {
				t.Errorf("picks %v, want %v", a.Picks, tc.picks)
			}
			if got := out.String(); got != tc.want {
				t.Errorf("output:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}

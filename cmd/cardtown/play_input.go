// Command: play, input: action prompts and the terminal Chooser.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"animus-mundi/pkg/engine"
)

var errQuit = errors.New("quit")

func promptAction(scanner *bufio.Scanner, out io.Writer, legal []engine.Action) engine.Action {
	for {
		fmt.Fprintf(out, "Action [1-%d, q to quit]: ", len(legal))
		if !scanner.Scan() {
			panic(errQuit)
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "q" {
			panic(errQuit)
		}
		val, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintf(out, "Invalid input %q: please enter a number between 1 and %d\n", line, len(legal))
			continue
		}
		if val < 1 || val > len(legal) {
			fmt.Fprintf(out, "Invalid choice %d: must be between 1 and %d\n", val, len(legal))
			continue
		}
		return legal[val-1]
	}
}

func terminalChooser(scanner *bufio.Scanner, out io.Writer) engine.Chooser {
	return func(g *engine.Game, d engine.Decision) engine.Answer {
		fmt.Fprintln(out, d.Prompt)
		if d.Source != nil {
			fmt.Fprintln(out, sourceLine(d.Source))
		}

		if d.Kind == engine.DecideOptional {
			for {
				fmt.Fprint(out, "Choose [y/n]: ")
				if !scanner.Scan() {
					panic(errQuit)
				}
				line := strings.TrimSpace(scanner.Text())
				if line == "q" {
					panic(errQuit)
				}
				if line == "" || strings.EqualFold(line, "n") || strings.EqualFold(line, "no") {
					return engine.Answer{Picks: []int{}}
				}
				if strings.EqualFold(line, "y") || strings.EqualFold(line, "yes") {
					return engine.Answer{Picks: []int{0}}
				}
				fmt.Fprintln(out, "Invalid input: please enter y or n")
			}
		}

		shown := shownOptions(d)
		for k, i := range shown {
			fmt.Fprintf(out, "  %d) %s\n", k+1, d.Options[i].Label)
		}
		if len(d.Parts) > 0 {
			fmt.Fprintln(out, "Where the cards go, and how many each place takes:")
			for _, p := range d.Parts {
				fmt.Fprintf(out, "  %s: %s\n", p.Label, partLimit(p))
			}
			fmt.Fprintln(out, "Cards go to each place in the order you name them. On the bottom of a deck, the first one named ends highest.")
		}

		for {
			if len(d.Parts) > 0 {
				fmt.Fprintf(out, "Choose one option per card, %d in all (space-separated): ", d.Min)
			} else if d.Min == 0 && d.Max > 0 {
				fmt.Fprintf(out, "Choose up to %d options (space-separated, empty for none): ", d.Max)
			} else if d.Min == 1 && d.Max == 1 {
				fmt.Fprint(out, "Choose option (1-N): ")
			} else if d.Kind == engine.DecideOrder {
				fmt.Fprintf(out, "Order all %d options (space-separated): ", len(d.Options))
			} else {
				fmt.Fprintf(out, "Choose %d-%d options (space-separated): ", d.Min, d.Max)
			}

			if !scanner.Scan() {
				panic(errQuit)
			}
			line := strings.TrimSpace(scanner.Text())
			if line == "q" {
				panic(errQuit)
			}
			picks := []int{}
			parsed := true
			for _, p := range strings.Fields(line) {
				idx, err := strconv.Atoi(p)
				if err != nil || idx < 1 || idx > len(shown) {
					fmt.Fprintf(out, "Invalid choice %q: must be a number between 1 and %d\n", p, len(shown))
					parsed = false
					break
				}
				picks = append(picks, shown[idx-1])
			}
			if !parsed {
				continue
			}

			if !d.Valid(picks) {
				if len(d.Parts) > 0 {
					fmt.Fprintf(out, "Invalid choice: %s\n", explainPartition(d, picks))
					continue
				}
				suffix := ""
				if !d.Repeats {
					suffix = ", no repeats"
				}
				fmt.Fprintf(out, "Invalid choice: pick %d to %d option(s)%s\n", d.Min, d.Max, suffix)
				continue
			}

			return engine.Answer{Picks: picks}
		}
	}
}

// partLimit formats how many cards one destination of a partition takes (ADR 0010).
func partLimit(p engine.Part) string {
	switch {
	case p.Max == 0:
		return "none"
	case p.Min == p.Max:
		return fmt.Sprintf("exactly %d", p.Min)
	case p.Min == 0:
		return fmt.Sprintf("up to %d", p.Max)
	default:
		return fmt.Sprintf("%d to %d", p.Min, p.Max)
	}
}

// explainPartition reports why Decision.Valid refused picks on a partition
// (d.Parts, ADR 0010): repeated cards in answer order, then cards left out in
// listed order, or each part outside its limits in part order when every card
// is named once.
func explainPartition(d engine.Decision, picks []int) string {
	var problems []string
	first := make(map[int]int, len(picks))
	dup := make(map[int]bool)
	counts := make([]int, len(d.Parts))
	for _, p := range picks {
		o := d.Options[p]
		if prev, ok := first[o.Ref]; !ok {
			first[o.Ref] = p + 1
			if o.Part >= 0 && o.Part < len(counts) {
				counts[o.Part]++
			}
		} else if !dup[o.Ref] {
			dup[o.Ref] = true
			if prev == p+1 {
				problems = append(problems, fmt.Sprintf("option %d is named twice", p+1))
			} else {
				problems = append(problems, fmt.Sprintf("options %d and %d are the same card", prev, p+1))
			}
		}
	}
	var refs []int
	byRef := make(map[int][]string)
	for i, o := range d.Options {
		if byRef[o.Ref] == nil {
			refs = append(refs, o.Ref)
		}
		byRef[o.Ref] = append(byRef[o.Ref], strconv.Itoa(i+1))
	}
	for _, ref := range refs {
		if _, ok := first[ref]; !ok {
			nums := byRef[ref]
			noun := "options"
			if len(nums) == 1 {
				noun = "option"
			}
			problems = append(problems, fmt.Sprintf("a card is left out (%s %s)", noun, strings.Join(nums, ", ")))
		}
	}
	if len(problems) == 0 {
		for i, part := range d.Parts {
			if counts[i] < part.Min || counts[i] > part.Max {
				problems = append(problems, fmt.Sprintf("%s takes %s, not %d", part.Label, partLimit(part), counts[i]))
			}
		}
	}
	return strings.Join(problems, "; ")
}

// sourceLine is what terminalChooser prints under the prompt of a decision with
// a source card (Decision.Source, #149): the card's name and its printed rules
// text, each further line of the text indented under the first.
func sourceLine(c *engine.Card) string {
	text := strings.ReplaceAll(strings.TrimSpace(c.RulesText), "\n", "\n    ")
	if text == "" {
		return "  [" + c.Name + "]"
	}
	return "  [" + c.Name + "] " + text
}

// shownOptions returns the indices of d's options that terminalChooser lists,
// in order: the listed number k+1 answers option shownOptions(d)[k]. A
// non-partition decision that picks at most one lists each option text once, at
// its first option, so identical outcomes (two copies of a card) aren't offered
// twice (#151); any other decision lists every option, because picking two
// copies there is a real choice. A partition (d.Parts) always lists every
// option, so a listed number there is always the option's index plus 1.
func shownOptions(d engine.Decision) []int {
	var shown []int
	seen := make(map[string]bool, len(d.Options))
	for i, opt := range d.Options {
		if d.Max == 1 && len(d.Parts) == 0 {
			if seen[opt.Label] {
				continue
			}
			seen[opt.Label] = true
		}
		shown = append(shown, i)
	}
	return shown
}

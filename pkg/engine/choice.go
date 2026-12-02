// Choices: the decisions put to a player, the Chooser that answers them, and the fallback for a missing, timed-out or invalid answer (FR-MOD-001 §6).

package engine

import (
	"math/rand/v2"
	"slices"
)

// DecisionKind says what a Decision asks, and so which FR-MOD-001 §6 fallback applies.
type DecisionKind int

const (
	DecideTarget      DecisionKind = iota // mandatory targets: fallback picks the first legal options in fixed order (SVY-R16); a repeated target choice times out to the first legal entity for every repetition (SVY-R32)
	DecideMode                            // "Choose N" modes: fallback picks the first listed options
	DecideOptional                        // "you may": fallback declines (no picks)
	DecideOrder                           // order own triggers (FR-TRG-003): Min==Max==len(Options), fallback is collection order
	DecideHand                            // choose cards from a hand: from your own, not an inspection (fast path applies); from an opponent's revealed hand, Hidden (no fast path, FR-MOD-001 §3); fallback picks the cards most recently added to that hand (SVY-R16, SVY-R50), unless the decision has NoneOnTimeout
	DecidePick                            // untargeted pick from the battlefield or a discard pile as a step resolves (SVY-R3, SVY-R14): not a target, so Ward and the targeting checks skip it; same fallback as DecideTarget
	DecideReplacement                     // choose which of several replacements applies to one event (FR-REP-001, SVY-R23), asked of the affected asset's controller: same fallback as DecideTarget, the first source in fixed order (SVY-R16), a source's own replacements in listed (printed) order
	DecideSearch                          // choose a card from your own deck (FR-DEK-001): must choose (SVY-R37), a deck inspection so no fast path; fallback takes the first listed, the top card (SVY-R38)
	DecideZone                            // choose a battlefield zone through chooseZone, such as the zone a free-deployed card enters (FR-TRN-003a 1): fallback takes the first listed, which each caller lists as Reserves (SVY-R43)
	DecideLook                            // a look at the top cards of your own deck (FR-MOD-001 §4): a partition (Decision.Parts, ADR 0010), one option per card and destination; a deck inspection, so no fast path; the fallback is partitionPicks (SVY-R41, SVY-R42, SVY-R43)
)

func (k DecisionKind) String() string {
	return [...]string{"Target", "Mode", "Optional", "Order", "Hand", "Pick", "Replacement", "Search", "Zone", "Look"}[k]
}

// Option is one legal answer element, in the order the card or rules list it.
type Option struct {
	Label string // for logs and cardtown play
	Ref   int    // the asset or card instance ID it refers to, or 0
	Part  int    // in a partition (Decision.Parts), the index of the part this option puts its card (Ref) into
}

// Part is one destination of a partitioned decision (Decision.Parts,
// ADR 0010): the label a client shows, and how many cards it takes.
type Part struct {
	Label    string
	Min, Max int
}

// Decision is one question to one player. Options holds only legal options.
type Decision struct {
	Player   PlayerID
	Kind     DecisionKind
	Prompt   string
	Options  []Option
	Min, Max int  // how many picks a valid answer has
	Hidden   bool // the choice inspects hidden cards in a Hand or Deck (no fast path, and the play log keeps it from the other seat)
	Repeats  bool // the same option may be picked more than once (FR-MOD-001 §5)
	// Parts, when non-empty, makes d a partition (ADR 0010): the destinations
	// in printed order, the last taking the rest. Every option names a card
	// (Ref) and a part (Part). A valid answer picks one option per card, each
	// part takes Min to Max cards, and the order of the picks within a part is
	// the order the cards go there (on the bottom of a deck, the first named
	// ends highest).
	Parts []Part
	// NoneOnTimeout makes a timeout, a nil chooser or an invalid answer pick
	// none, though a valid answer has Min to Max picks as usual: the selection
	// for X in "you may X. If you do, Y" is optional and selects none, so X is
	// not carried out (FR-MOD-001 §6, SVY-R14).
	NoneOnTimeout bool
	// Source is the card whose Deploy, Maneuver or ability is being placed or
	// resolved as d is asked, as both seats see it (FR-ZON-005: the Scratch
	// face for a face-down asset), so a client can show its rules text; nil for
	// a decision outside any, such as the mulligan or the trigger order. choose
	// fills it in from the scope askFor opened.
	Source *Card
}

// Answer is a Chooser's reply: indexes into Decision.Options, or a timeout.
type Answer struct {
	Picks   []int
	Timeout bool
}

// Chooser answers decisions for one seat.
type Chooser func(g *Game, d Decision) Answer

// Valid reports whether picks is a legal answer to d: Min to Max picks, each an index into Options, with no repeats unless Repeats (FR-MOD-001). For a partition (Parts) it also needs one pick per card (no two name the same Ref, and every card with an option is named) and each part's count within its Min and Max (ADR 0010). The kernel applies the same rule to every Chooser answer.
func (d Decision) Valid(picks []int) bool {
	if len(picks) < d.Min || len(picks) > d.Max {
		return false
	}
	seen := make(map[int]bool, len(picks))
	for _, p := range picks {
		if p < 0 || p >= len(d.Options) || (seen[p] && !d.Repeats) {
			return false
		}
		seen[p] = true
	}
	if len(d.Parts) > 0 {
		return d.validPartition(picks)
	}
	return true
}

// validPartition checks the partition rules of Valid (ADR 0010).
func (d Decision) validPartition(picks []int) bool {
	cards := make(map[int]bool)
	for _, o := range d.Options {
		cards[o.Ref] = true
	}
	named := make(map[int]bool, len(picks))
	counts := make([]int, len(d.Parts))
	for _, p := range picks {
		o := d.Options[p]
		if named[o.Ref] || o.Part < 0 || o.Part >= len(d.Parts) {
			return false
		}
		named[o.Ref] = true
		counts[o.Part]++
	}
	if len(picks) != len(cards) {
		return false
	}
	for i, part := range d.Parts {
		if counts[i] < part.Min || counts[i] > part.Max {
			return false
		}
	}
	return true
}

// satisfiable reports whether any valid answer to d exists.
func (d Decision) satisfiable() bool {
	if d.Min < 0 || d.Min > d.Max {
		return false
	}
	if d.Repeats {
		return len(d.Options) > 0 || d.Min == 0
	}
	return d.Min <= len(d.Options)
}

// soleAnswer returns the only valid answer to d, if there is exactly one
// (FR-MOD-001 §1). A "you may" decision always has two, so it never has one.
func (d Decision) soleAnswer() ([]int, bool) {
	if d.Kind == DecideOptional || d.Min != d.Max {
		return nil, false
	}
	switch {
	case !d.Repeats && d.Min == len(d.Options):
		return listedOrder(d), true
	case d.Repeats && len(d.Options) == 1:
		return make([]int, d.Min), true // Min copies of option 0
	}
	return nil, false
}

// askFor opens a scope in which every decision choose asks names c as its
// Source, and returns the func that closes it, restoring the source before it.
// Scopes nest: a free deploy declared while an ability resolves names the
// deployed card until its declaration ends. A nil c opens a scope with no source.
func (g *Game) askFor(c *Card) (restore func()) {
	prev := g.asking
	g.asking = c
	return func() { g.asking = prev }
}

// choose returns the picks for d (indexes into d.Options). It takes the
// single-option fast path itself, otherwise asks the deciding seat's Chooser,
// and applies the FR-MOD-001 §6 fallback on a nil chooser, a timeout or an
// invalid answer. With no valid answer at all it returns no picks and asks no one.
func (g *Game) choose(d Decision) []int {
	if d.Source == nil {
		d.Source = g.asking
	}
	if !d.satisfiable() {
		return nil
	}
	// Order matters for DecideOrder, so with 2+ options there is no sole answer.
	if !d.Hidden && !(d.Kind == DecideOrder && len(d.Options) >= 2) {
		if picks, ok := d.soleAnswer(); ok {
			g.emitDecision(d, picks, "auto")
			return picks
		}
	}
	var ch Chooser
	if int(d.Player) >= 0 && int(d.Player) < len(g.choosers) {
		ch = g.choosers[d.Player]
	}
	how := "timeout"
	if ch != nil {
		a := ch(g, d)
		if !a.Timeout {
			if d.Valid(a.Picks) {
				g.emitDecision(d, a.Picks, "answer")
				return a.Picks
			}
			g.logf(EventInvalidAnswer, "player %d gave an invalid answer %v to %q", d.Player, a.Picks, d.Prompt)
			how = "invalid"
		}
	}
	picks := g.fallbackPicks(d)
	g.emitDecision(d, picks, how)
	return picks
}

// fallbackPicks is the FR-MOD-001 §6 answer for a missing, timed-out or invalid reply.
func (g *Game) fallbackPicks(d Decision) []int {
	if d.NoneOnTimeout {
		return nil
	}
	if len(d.Parts) > 0 {
		return partitionPicks(d)
	}
	switch d.Kind {
	case DecideTarget, DecidePick, DecideReplacement:
		return g.fixedOrderPicks(d)
	case DecideOrder, DecideMode, DecideSearch, DecideZone, DecideLook:
		return firstPicks(d, listedOrder(d))
	case DecideHand:
		return g.handPicks(d)
	}
	return nil
}

// partitionOrder returns the cards of a partition in look order (the Refs in
// order of first appearance in d.Options) and, for each, its option indexes
// by part.
func partitionOrder(d Decision) (refs []int, opts map[int]map[int][]int) {
	opts = map[int]map[int][]int{}
	for i, o := range d.Options {
		if opts[o.Ref] == nil {
			opts[o.Ref] = map[int][]int{}
			refs = append(refs, o.Ref)
		}
		opts[o.Ref][o.Part] = append(opts[o.Ref][o.Part], i)
	}
	return refs, opts
}

// partitionPicks is the FR-MOD-001 §6 answer to a partition (SVY-R41,
// SVY-R42, SVY-R43): each part but the last, in printed order, takes its Min
// cards from the top that have an option in it, each with its first option
// there; the last part takes every card left in the order seen. The picks are
// grouped by part in printed order. It draws nothing from g.rng.
func partitionPicks(d Decision) []int {
	refs, opts := partitionOrder(d)
	taken := map[int]bool{}
	var picks []int
	last := len(d.Parts) - 1
	for pi, part := range d.Parts {
		n := 0
		for _, ref := range refs {
			if taken[ref] || len(opts[ref][pi]) == 0 || (pi != last && n >= part.Min) {
				continue
			}
			taken[ref] = true
			picks = append(picks, opts[ref][pi][0])
			n++
		}
	}
	return picks
}

// randomPartition draws a valid partition from r: each part but the last, in
// printed order, takes a count from its Min to min(Max, the cards left that
// have an option in it) of those cards chosen at random, each with a random
// option of that part; the last takes every card left in a random order. If
// the result is not valid it is partitionPicks. It draws only from r.
func randomPartition(r *rand.Rand, d Decision) []int {
	refs, opts := partitionOrder(d)
	taken := map[int]bool{}
	var picks []int
	last := len(d.Parts) - 1
	for pi, part := range d.Parts {
		var avail []int
		for _, ref := range refs {
			if !taken[ref] && len(opts[ref][pi]) > 0 {
				avail = append(avail, ref)
			}
		}
		r.Shuffle(len(avail), func(i, j int) { avail[i], avail[j] = avail[j], avail[i] })
		if pi != last {
			hi := min(part.Max, len(avail))
			lo := min(part.Min, hi)
			avail = avail[:lo+r.IntN(hi-lo+1)]
		}
		for _, ref := range avail {
			taken[ref] = true
			o := opts[ref][pi]
			picks = append(picks, o[r.IntN(len(o))])
		}
	}
	if !d.Valid(picks) {
		return partitionPicks(d)
	}
	return picks
}

// listedOrder returns d's option indexes in the order d lists them.
func listedOrder(d Decision) []int {
	order := make([]int, len(d.Options))
	for i := range order {
		order[i] = i
	}
	return order
}

// firstPicks returns the first d.Min options in order, which holds d's option
// indexes. For a Repeats decision every one of the d.Min picks is the first
// option in that order, never a cycle (SVY-R32).
func firstPicks(d Decision, order []int) []int {
	picks := make([]int, d.Min)
	for i := range picks {
		if d.Repeats {
			picks[i] = order[0]
		} else {
			picks[i] = order[i]
		}
	}
	return picks
}

// handPicks returns the indexes of the d.Min options whose cards come latest in
// the hand that holds them, most recent first (FR-MOD-001 §6, SVY-R16, SVY-R50):
// the deciding player's own, or the opponent's one they inspect. It draws
// nothing from g.rng.
func (g *Game) handPicks(d Decision) []int {
	var hand []*Instance
	for _, p := range g.Players {
		for _, inst := range p.Hand {
			if len(d.Options) > 0 && inst.ID == d.Options[0].Ref {
				hand = p.Hand
			}
		}
	}
	pos := make(map[int]int, len(hand))
	for i, inst := range hand {
		pos[inst.ID] = i
	}
	idx := listedOrder(d)
	rank := func(i int) int {
		if r, ok := pos[d.Options[i].Ref]; ok {
			return r
		}
		return -1 // not in hand: after all that are
	}
	slices.SortStableFunc(idx, func(a, b int) int { return rank(b) - rank(a) })
	return firstPicks(d, idx)
}

// fixedOrderPicks returns the indexes of the first d.Min options in the FR-MOD-001
// §6 fixed order (SVY-R16), in that order. It draws nothing from g.rng.
func (g *Game) fixedOrderPicks(d Decision) []int {
	if d.Min == 0 {
		return nil
	}
	pos := g.fixedOrderPositions(d.Player)
	idx := listedOrder(d)
	rank := func(i int) int {
		if r, ok := pos[d.Options[i].Ref]; ok {
			return r
		}
		return len(pos) // not a battlefield asset: after all that are
	}
	slices.SortStableFunc(idx, func(a, b int) int { return rank(a) - rank(b) })
	return firstPicks(d, idx)
}

// randomPicks returns n uniformly random picks for d: distinct unless d.Repeats.
func randomPicks(r *rand.Rand, d Decision, n int) []int {
	if n == 0 {
		return nil
	}
	picks := make([]int, n)
	if d.Repeats {
		for i := range picks {
			picks[i] = r.IntN(len(d.Options))
		}
		return picks
	}
	idx := listedOrder(d)
	for i := 0; i < n; i++ { // partial Fisher-Yates
		j := i + r.IntN(len(idx)-i)
		idx[i], idx[j] = idx[j], idx[i]
	}
	copy(picks, idx[:n])
	return picks
}

// RandomChooser returns a Chooser that gives a uniformly random valid answer to
// every Decision, deterministic for a seed. Playouts and cardtown sim use it.
func RandomChooser(seed uint64) Chooser {
	r := rand.New(rand.NewPCG(seed, ^seed^0xC401CE))
	return func(_ *Game, d Decision) Answer {
		if !d.satisfiable() {
			return Answer{Timeout: true}
		}
		if len(d.Parts) > 0 {
			return Answer{Picks: randomPartition(r, d)}
		}
		hi := d.Max
		if !d.Repeats && hi > len(d.Options) {
			hi = len(d.Options)
		}
		if d.Repeats && len(d.Options) == 0 {
			hi = 0
		}
		return Answer{Picks: randomPicks(r, d, d.Min+r.IntN(hi-d.Min+1))}
	}
}

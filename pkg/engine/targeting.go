// Targeting: choosing targets on placement and untargeted picks on resolution (FR-TGT-001, FR-TGT-003, SVY-R14). Filters are filter.go's.

package engine

import (
	"fmt"
	"slices"

	"animus-mundi/pkg/engine/ability"
)

// chooseTargets asks pl's controller to choose each of e's Targets, in
// slot order, when the effect is placed on the stack (FR-TGT-001). Only legal
// entities are offered. A single-entity slot is not asked about with one
// option, and a timeout picks the first legal one in fixed order (SVY-R16).
// An "up to N" slot is always asked (Min 0 != Max), its picks are distinct
// and a timeout picks none (SVY-R11). A slot with no legal entity stays empty
// and asks nothing: deploying never requires a target (FR-TGT-003). A slot
// whose filter names ZoneDiscard chooses cards in discard piles, and its Refs
// are card instance IDs. A repeated slot is chosen repetitions times: once for
// each card discarded (PerDiscard, SVY-R4), or once for every PerKilled assets
// the counted kill cost kills (SVY-R53). With zero repetitions or no options it
// asks nothing and stays empty; otherwise it is asked once, and every pick's
// Ref is appended in pick order. Its picks may repeat unless the slot is
// Different, whose picks are different entities (SVY-R54). An "another" slot (Target.Another, SVY-R34) is never
// offered the entity chosen for the slot it follows, so a single remaining
// option is taken unasked, a timeout takes the first remaining one in fixed
// order, and with none left it stays empty and asks nothing.
func (g *Game) chooseTargets(pl placement, e ability.Effect) [][]int {
	targets := e.Targets
	if len(targets) == 0 {
		return nil
	}
	chosen := make([][]int, len(targets))
	for i, t := range targets {
		d := g.targetDecision(pl, i, t)
		if k, ok := anotherOf(targets, i); ok {
			d = withoutRefs(d, chosen[k], t.UpTo)
		}
		if t.UpTo > 0 && len(d.Options) == 0 {
			continue
		}
		if n, ok := repetitions(pl, t); ok && (n == 0 || len(d.Options) == 0) {
			continue
		}
		for _, k := range g.choose(d) {
			chosen[i] = append(chosen[i], d.Options[k].Ref)
		}
	}
	return chosen
}

// anotherOf returns the index of the earlier slot that slot i of ts must differ
// from (Target.Another, SVY-R34), and whether it has one.
func anotherOf(ts []ability.Target, i int) (k int, ok bool) {
	k, ok = ts[i].AnotherSlot()
	return k, ok && k < i
}

// withoutRefs returns d without the options whose Ref is in refs, with its
// bounds recomputed for the remaining options (SVY-R34).
func withoutRefs(d Decision, refs []int, upTo int) Decision {
	var opts []Option
	for _, o := range d.Options {
		if !slices.Contains(refs, o.Ref) {
			opts = append(opts, o)
		}
	}
	d.Options = opts
	if !d.Repeats {
		d.Min, d.Max = pickBounds(upTo, len(opts))
	}
	return d
}

// targetDecision builds the decision for target slot i (clause t) of the
// effect pl places: the legal entities of the slot, as pileDecision or
// assetDecision list them. chooseTargets asks it, and legalModes reads its
// Options (FR-MOD-001 §5), so both use the same filters.
func (g *Game) targetDecision(pl placement, i int, t ability.Target) Decision {
	prompt := fmt.Sprintf("%s: choose target %d", pl.label, i+1)
	if t.UpTo > 0 {
		prompt = fmt.Sprintf("%s: choose up to %d for target %d", pl.label, t.UpTo, i+1)
	}
	n, repeated := repetitions(pl, t)
	if repeated {
		prompt = fmt.Sprintf("%s: choose target %d (%d times)", pl.label, i+1, n)
		if t.Different {
			prompt = fmt.Sprintf("%s: choose %d different for target %d", pl.label, n, i+1)
		}
	}
	var d Decision
	if t.Filter.InPile() {
		d, _ = g.pileDecision(pl.controller, DecideTarget, prompt, t.UpTo, func(inst *Instance) bool {
			return g.matchesCard(pl.controller, pl.inst, t.Filter, inst)
		})
	} else {
		d, _ = g.assetDecision(pl.controller, DecideTarget, prompt, t.UpTo, func(a *Asset) bool {
			return g.legalTarget(pl.controller, pl.source, pl.locked, t.Filter, a)
		})
	}
	if repeated {
		d = repeatedPicks(d, n)
		if t.Different {
			d.Repeats = false
		}
	}
	return d
}

// repetitions is the one place the number of times a repeated target slot is
// chosen is computed: once for each card pl discarded (PerDiscard, SVY-R4), or
// once for every PerKilled assets its counted kill cost kills (SVY-R53). ok is
// false for a slot that is not repeated.
func repetitions(pl placement, t ability.Target) (n int, ok bool) {
	switch {
	case t.PerDiscard:
		return len(pl.discards), true
	case t.PerKilled > 0:
		return pl.count / t.PerKilled, true
	}
	return 0, false
}

// repeatedPicks bounds d to exactly n picks, each of which may repeat an
// option: the answer shape of a per-discard or per-kill target slot and of a
// pool split among the options one point per pick. targetDecision clears
// Repeats again for a Different slot (SVY-R54).
func repeatedPicks(d Decision, n int) Decision {
	d.Min, d.Max, d.Repeats = n, n, true
	return d
}

// assetDecision builds a decision of the given kind (DecideTarget for targets,
// DecidePick for untargeted picks) for player p over the battlefield
// assets for which ok holds, and returns it with those assets in option order.
// Options are listed oldest asset first (by ID), not by zone (SVY-R11). With
// upTo 0 exactly one is picked (Min = Max = 1); with upTo N up to N distinct
// assets are, possibly none (Min 0, Max min(N, len)). Callers handle an empty
// option list themselves.
func (g *Game) assetDecision(p PlayerID, kind DecisionKind, prompt string, upTo int, ok func(*Asset) bool) (Decision, []*Asset) {
	d := Decision{Player: p, Kind: kind, Prompt: prompt}
	var as []*Asset
	for _, a := range g.assetsByID() {
		if ok(a) {
			as = append(as, a)
			d.Options = append(d.Options, Option{Label: a.String(), Ref: a.ID})
		}
	}
	d.Min, d.Max = pickBounds(upTo, len(as))
	return d, as
}

// pickBounds is the bounds rule of a pick over n options: with upTo 0 exactly
// one is picked (1, 1); with upTo N up to N distinct ones are, possibly none
// (0, min(N, n)). Asset and pile decisions and a look's parts share it.
func pickBounds(upTo, n int) (lo, hi int) {
	if upTo > 0 {
		return 0, min(upTo, n)
	}
	return 1, 1
}

// pileDecision builds a decision of the given kind for player p over the cards
// in discard piles for which ok holds, and returns it with those cards in
// option order: p's pile first, then the opponent's, each from the bottom (the
// order of Player.Discard). A discard pile is public, so the decision is not
// Hidden. Bounds are pickBounds'. Callers handle an empty option list.
func (g *Game) pileDecision(p PlayerID, kind DecisionKind, prompt string, upTo int, ok func(*Instance) bool) (Decision, []*Instance) {
	d := Decision{Player: p, Kind: kind, Prompt: prompt}
	var cs []*Instance
	for _, id := range []PlayerID{p, p.Opponent()} {
		for _, inst := range g.Players[id].Discard {
			if ok(inst) {
				cs = append(cs, inst)
				d.Options = append(d.Options, Option{Label: inst.Card.Name, Ref: inst.ID})
			}
		}
	}
	d.Min, d.Max = pickBounds(upTo, len(cs))
	return d, cs
}

// pickAssets is the untargeted pick: the item's controller picks from every
// battlefield asset matching st.Filter now, oldest first. It is not a target, so
// Ward excludes nothing (SVY-R3, SVY-R14). It asks a DecidePick, which has the
// same FR-MOD-001 section 6 fallback as a target: UpTo 0 picks exactly one (a single option is not
// asked, a timeout picks the first in fixed order); UpTo N picks up to N, always
// asked, and a timeout picks none. With no match nothing is asked.
func (g *Game) pickAssets(r *resolution, st ability.Step) []*Asset {
	d, opts := g.pickAssetDecision(r, st)
	return pickFrom(g, d, opts)
}

// pickAssetDecision is the decision of an untargeted asset pick: the options
// are every battlefield asset matching st.Filter now, oldest first. Both
// pickAssets and splitAssets ask it, so a pool's options are SubjectPick's.
func (g *Game) pickAssetDecision(r *resolution, st ability.Step) (Decision, []*Asset) {
	return g.assetDecision(r.it.Controller, DecidePick, g.pickPrompt(r.it, st), st.UpTo, func(a *Asset) bool {
		return g.matchesFilterAt(r.it.Controller, r.it.Source, r.it.Locked, st.Filter, a)
	})
}

// splitAssets is the untargeted pool (SVY-R51): the item's controller splits
// pool among the assets matching st.Filter now, one point per pick, and the
// result is each asset that got a share, in first-pick order, with its share.
// It is not a target. With no pool or no match nothing is asked; one match
// takes the whole pool unasked, and a timeout puts it all on the first option
// in fixed order (SVY-R52), as choose's fast path and fallback give.
func (g *Game) splitAssets(r *resolution, st ability.Step, pool int) ([]*Asset, []int) {
	if pool <= 0 {
		return nil, nil
	}
	d, opts := g.pickAssetDecision(r, st)
	d.Prompt = fmt.Sprintf("%s: distribute %d", g.sourceName(r.it), pool)
	var as []*Asset
	var shares []int
	for _, a := range pickFrom(g, repeatedPicks(d, pool), opts) {
		if i := slices.Index(as, a); i >= 0 {
			shares[i]++
			continue
		}
		as = append(as, a)
		shares = append(shares, 1)
	}
	return as, shares
}

// pickPrompt is the prompt of an untargeted pick step. It names the card the
// item shows as its source (sourceName), the Scratch face for a source turned
// face down after the item was placed (FR-ZON-005).
func (g *Game) pickPrompt(it *StackItem, st ability.Step) string {
	name := g.sourceName(it)
	if st.UpTo > 0 {
		return fmt.Sprintf("%s: pick up to %d", name, st.UpTo)
	}
	return name + ": pick one"
}

// pickCards is the untargeted pick over discard piles: the item's controller
// picks from every card matching st.Filter now, as pickAssets does for assets
// (SVY-R3, SVY-R14). The options are fixed before any card moves.
func (g *Game) pickCards(r *resolution, st ability.Step) []*Instance {
	d, opts := g.pileDecision(r.it.Controller, DecidePick, g.pickPrompt(r.it, st), st.UpTo, func(inst *Instance) bool {
		return g.matchesCard(r.it.Controller, r.it.Inst, st.Filter, inst)
	})
	return pickFrom(g, d, opts)
}

// pickFrom asks d and returns the options picked, in pick order: the body of
// every untargeted pick, over assets or cards. opts are d's options, in order
// (as assetDecision and pileDecision return them). With no option nothing is
// asked.
func pickFrom[T any](g *Game, d Decision, opts []T) []T {
	if len(opts) == 0 {
		return nil
	}
	var out []T
	for _, k := range g.choose(d) {
		out = append(out, opts[k])
	}
	return out
}

// pileTarget returns the card with instance ID id if it is still in a discard
// pile (DiscardCard) and still meets the pile filter f (FR-TGT-003), else nil.
// A card goes only to its owner's pile, so this is also "still in the zone the
// filter names". A card in a pile has no Ward, so only matchesCard is checked.
func (g *Game) pileTarget(ctl PlayerID, src *Instance, f ability.Filter, id int) *Instance {
	if inst := g.DiscardCard(id); inst != nil && g.matchesCard(ctl, src, f, inst) {
		return inst
	}
	return nil
}

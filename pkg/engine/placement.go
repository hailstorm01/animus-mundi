// Placement: placing an effect on the stack, with its modes and then its targets chosen on placement (FR-MOD-001 §5, FR-TGT-001, SVY-R3).

package engine

import (
	"fmt"
	"slices"

	"animus-mundi/pkg/engine/ability"
)

// placement is an effect being placed on the stack, as choosing its modes and
// targets sees it: who controls it, its source and the label its prompts use.
// A fired trigger carries one (pendingTrigger); a played Maneuver does too
// (maneuverPlacement), and so does an activated ability (activatedPlacement).
type placement struct {
	controller PlayerID
	source     int       // source asset ID
	inst       *Instance // source card instance, tracked by identity (FR-ZON-004)
	label      string
	costs      []ability.Cost // costs paid with this placement: a Maneuver's additional costs (FR-TRN-003a) or an activated ability's (FR-ACT-001); a trigger has none
	locked     *LockedZone    // zone locked for source-relative filters (SVY-R44, SVY-R45); nil if none
	discards   []*Instance    // hand cards its discard cost picked on declaration, in pick order; nil without one
	count      int            // the count its counted kill cost pays, chosen on declaration (SVY-R53); 0 without one
	zone       Zone           // a deploy's declared battlefield zone; zero for every other placement
}

// stackItem builds the item pl goes on the stack as: its kind, and the
// controller, source and instance pl already holds.
func (pl placement) stackItem(kind StackKind) *StackItem {
	return &StackItem{Kind: kind, Controller: pl.controller, Source: pl.source, Inst: pl.inst, Locked: pl.locked, Zone: pl.zone}
}

// chooseOnPlacement chooses what e needs on placement, in rules order: its
// modes first, if it has any, then the targets of the effect that leaves
// (FR-MOD-001 §5, SVY-R3), then the destination of each ChooseTo step
// (SVY-R62). It returns the effect the stack item resolves, with those
// destinations chosen, and the chosen targets, one slice of Refs per target slot.
func (g *Game) chooseOnPlacement(pl placement, e ability.Effect) (ability.Effect, [][]int) {
	if len(e.Modes) > 0 {
		e = g.chooseModes(pl, e)
	}
	chosen := g.chooseTargets(pl, e)
	return g.chooseDestinations(pl, e), chosen
}

// chooseDestinations asks pl's controller the zone of each ChooseTo step of e,
// in step order, between Reserves and the Main Theater, Reserves first so a
// timeout takes it (SVY-R62). It returns e unchanged when no step has ChooseTo,
// and otherwise e with a copy of its steps whose chosen steps have To set: a
// definition's Steps are never written to.
func (g *Game) chooseDestinations(pl placement, e ability.Effect) ability.Effect {
	var steps []ability.Step
	for i, s := range e.Steps {
		if !s.ChooseTo {
			continue
		}
		if steps == nil {
			steps = slices.Clone(e.Steps)
		}
		to := g.chooseZone(pl.controller, pl.label+": choose the zone to move to", []Zone{ZoneReserves, ZoneMainTheater})
		if to == ZoneReserves {
			steps[i].To = ability.ZoneReserves
		} else {
			steps[i].To = ability.ZoneMainTheater
		}
	}
	if steps != nil {
		e.Steps = steps
	}
	return e
}

// declare runs the declare sequence for an effect declared by a manual action,
// in rules order: the discard cost's cards are picked, the kill cost's count is
// chosen, e's modes and targets are chosen and filled into a stack item of this
// kind, the item goes on the stack, and the costs are paid (FR-TRN-003,
// FR-TRN-003a, FR-ACT-001).
func (g *Game) declare(pl placement, e ability.Effect, kind StackKind) {
	defer g.askFor(g.shownCard(pl.source, pl.inst))()
	pl.discards = g.chooseCostDiscards(pl)
	pl.count = g.chooseCostCount(pl, g.legalCounts(pl, e))
	item := pl.stackItem(kind)
	item.Effect, item.Chosen = g.chooseOnPlacement(pl, e)
	g.push(item)
	g.payCosts(pl)
}

// shownCard is the card that a placement or a stack item with source asset ID
// source and card instance inst shows as its source: the source asset's printed
// face while it is on the battlefield (the Scratch face if face-down,
// FR-ZON-005), else inst's card (a card being deployed or played, or a card in
// a discard pile), else nil. Decision.Source and SourceCard both read it.
func (g *Game) shownCard(source int, inst *Instance) *Card {
	if a := g.Asset(source); source != 0 && a != nil {
		return a.Printed()
	}
	if inst != nil {
		return inst.Card
	}
	return nil
}

// SourceCard is the card stack item it shows as its source, as both seats see
// it (shownCard): its Source asset's printed face while that asset is on the
// battlefield, else its Inst's card (a Deploy's or a Maneuver's own card, or an
// ability's card that has left the battlefield), else nil.
func (g *Game) SourceCard(it *StackItem) *Card {
	return g.shownCard(it.Source, it.Inst)
}

// sourceName is the name of the card stack item it shows as its source
// (SourceCard), "" when it shows none. A stack item's label and the prompts
// of the decisions it asks as it resolves read it, so neither names a card
// that is face down (FR-ZON-005).
func (g *Game) sourceName(it *StackItem) string {
	if c := g.SourceCard(it); c != nil {
		return c.Name
	}
	return ""
}

// maneuverPlacement is the placement of the Maneuver inst that pid enacts, for
// both its legality check and the choosing of its modes and targets.
func maneuverPlacement(pid PlayerID, inst *Instance) placement {
	pl := placement{controller: pid, inst: inst, label: inst.Card.Name}
	if inst.Card.Ability != nil {
		pl.costs = inst.Card.Ability.ExtraCosts
	}
	return pl
}

// deployPlacement is the placement of the card inst that pid deploys to zone,
// for both its legality check and declaring it: its additional costs are paid
// with it (FR-TRN-003a). From is the pile it comes from: for a discard deploy
// the permission's costs follow its own (FR-TRN-003).
func deployPlacement(pid PlayerID, inst *Instance, zone, from Zone) placement {
	pl := placement{controller: pid, inst: inst, label: inst.Card.Name, zone: zone}
	if inst.Card.Ability != nil {
		pl.costs = inst.Card.Ability.ExtraCosts
	}
	if from == ZoneDiscard {
		if perm := deployPermission(inst.Card); perm != nil {
			pl.costs = slices.Concat(pl.costs, perm.Costs)
		}
	}
	return pl
}

// deployPermission returns c's first printed deploy permission that is active in
// the discard pile, or nil: the one reader of it (FR-TRN-003, FR-CST-001).
func deployPermission(c *Card) *ability.Static {
	if c.Ability == nil {
		return nil
	}
	for i := range c.Ability.Statics {
		st := &c.Ability.Statics[i]
		if st.Kind == ability.StaticDeployPermission && st.ActiveZone == ability.ZoneDiscard {
			return st
		}
	}
	return nil
}

// activatedPlacement is the placement of the printed ability act of asset a,
// activated by pid, for both its legality check and declaring it.
func (g *Game) activatedPlacement(pid PlayerID, a *Asset, act ability.Activated) placement {
	pl := placement{controller: pid, source: a.ID, inst: a.Inst, label: a.Printed().Name, costs: act.Costs}
	pl.locked = g.sameZoneLock(act.Effect, a.ID, pl.locked)
	return pl
}

// sameZoneLock is the zone lock an item whose effect e reads "in the same
// zone" takes on placement: the zone of its source now, or its last-known zone
// if it has left, and none for a source in a pile (SVY-R44, FR-ZON-004). For
// any other effect it is held, the lock the placement already has. Activated
// abilities and triggers both lock through it.
func (g *Game) sameZoneLock(e ability.Effect, source int, held *LockedZone) *LockedZone {
	if !e.ReadsZoneRef(ability.ZoneRefSame) {
		return held
	}
	src := g.sourceAsset(source)
	if src == nil {
		return nil
	}
	return zoneLock(src)
}

// zoneLock is the zone a's source-relative filters lock: a's zone and
// controller (SVY-R44, SVY-R45).
func zoneLock(a *Asset) *LockedZone { return &LockedZone{Zone: a.Zone, Player: a.Controller} }

// slotsLegal reports whether the exactly-one slots of ts can all be filled at
// once now: one legal entity each, with every "another" slot's entity
// different from the one assigned to the slot it follows when that slot is
// exactly-one too (Target.Another, SVY-R34). It checks a joint assignment, in
// slot order, not each slot alone. An "up to N" slot never makes it false
// (design note Open Question 11), nor does a PerDiscard slot: its controller
// can discard none, which needs no target, and the count is not known before
// the discard is picked (SVY-R29). A PerKilled slot needs nothing at count 0,
// else one legal entity, or with Different as many different ones as it has
// repetitions (SVY-R53, SVY-R54). An "another" slot that follows a repeated
// slot needs only a legal entity of its own.
func (g *Game) slotsLegal(pl placement, ts []ability.Target) bool {
	opts := make([][]Option, len(ts))
	for i, t := range ts {
		opts[i] = g.targetDecision(pl, i, t).Options
	}
	assigned := make([]int, len(ts))
	exactlyOne := func(t ability.Target) bool {
		_, repeated := repetitions(pl, t)
		return t.UpTo == 0 && !repeated
	}
	var fill func(i int) bool
	fill = func(i int) bool {
		if i == len(ts) {
			return true
		}
		if n, repeated := repetitions(pl, ts[i]); repeated && ts[i].PerKilled > 0 && n > 0 {
			need := 1
			if ts[i].Different {
				need = n
			}
			if len(opts[i]) < need {
				return false
			}
		}
		if !exactlyOne(ts[i]) {
			return fill(i + 1)
		}
		k, hasPrev := anotherOf(ts, i)
		hasPrev = hasPrev && exactlyOne(ts[k])
		for _, o := range opts[i] {
			if hasPrev && o.Ref == assigned[k] {
				continue
			}
			assigned[i] = o.Ref
			if fill(i + 1) {
				return true
			}
		}
		return false
	}
	return fill(0)
}

// placeable reports whether e can be placed with everything it requires
// (SVY-R29): every cost payable (costsPayable), then at least
// ChooseN legal modes, or a legal entity for each exactly-one slot. It applies
// to enacting a Maneuver and to activating an ability (SVY-R29, SVY-R36). A
// trigger is still placed whatever it finds (SVY-R30, FR-TGT-003), except an
// optional one that couldDoNothing (SVY-R48).
func (g *Game) placeable(pl placement, e ability.Effect) bool {
	if !g.costsPayable(pl) {
		return false
	}
	if countedKillCost(pl) != nil {
		return len(g.legalCounts(pl, e)) > 0
	}
	return g.targetsLegal(pl, e)
}

// targetsLegal reports whether e's modes or targets can be filled now: at
// least ChooseN legal modes, or slotsLegal on its targets.
func (g *Game) targetsLegal(pl placement, e ability.Effect) bool {
	if len(e.Modes) > 0 {
		return len(g.legalModes(pl, e)) >= e.ChooseN
	}
	return g.slotsLegal(pl, e.Targets)
}

// legalCounts returns the counts of pl's counted kill cost that can be paid
// (payableCounts) and whose targets can be filled with that count (SVY-R53),
// in printed order. It is nil without a counted kill cost.
func (g *Game) legalCounts(pl placement, e ability.Effect) []int {
	var out []int
	for _, n := range g.payableCounts(pl) {
		pl.count = n
		if g.targetsLegal(pl, e) {
			out = append(out, n)
		}
	}
	return out
}

// couldDoNothing reports whether e, placed as pl, could do nothing if its
// controller accepted: it has no modes, has at least one target slot, every
// step acts on a target slot (ability.SubjectTarget), and no slot has a legal
// entity now, judged by the same Options chooseTargets would offer
// (targetDecision). Only an optional trigger reads it, so a "you may" that
// could do nothing is neither asked nor placed (SVY-R48, FR-MOD-001 §7); a
// mandatory trigger is placed anyway (SVY-R30). It is also true for a trigger
// whose first step is a discard X of a fixed N cards from its controller's
// hand (discardX), every later step IfDone, when that hand holds fewer than N
// cards now: accepting could do nothing (SVY-R63).
func (g *Game) couldDoNothing(pl placement, e ability.Effect) bool {
	if len(e.Modes) == 0 && g.discardXShort(pl, e) {
		return true
	}
	if len(e.Modes) > 0 || len(e.Targets) == 0 {
		return false
	}
	for _, s := range e.Steps {
		if s.Subject != ability.SubjectTarget {
			return false
		}
	}
	for i, t := range e.Targets {
		if len(g.targetDecision(pl, i, t).Options) > 0 {
			return false
		}
	}
	return true
}

// discardXShort reports whether e is a discard X trigger (SVY-R63) its
// controller's hand can't fill: e's first step is a discard X of a fixed N on
// the controller's own hand, every later step has IfDone, and the hand can't do
// it (discardXFits). The preconditions decide when placement can predict the
// outcome; discardXFits holds the hand-size rule.
func (g *Game) discardXShort(pl placement, e ability.Effect) bool {
	if len(e.Steps) == 0 || !discardX(e.Steps, 0) {
		return false
	}
	st := e.Steps[0]
	if st.Subject == ability.SubjectOpponents || st.Amount.From != ability.ValueSourceFixed {
		return false
	}
	for _, s := range e.Steps[1:] {
		if !s.IfDone {
			return false
		}
	}
	return !g.discardXFits(pl.controller, st.Amount.N)
}

// legalModes returns the indices of e's legal modes, in printed order. A mode
// is legal if each of its exactly-one target slots has a legal entity now (slotsLegal).
func (g *Game) legalModes(pl placement, e ability.Effect) []int {
	var legal []int
	for k, m := range e.Modes {
		if g.slotsLegal(pl, m.Targets) {
			legal = append(legal, k)
		}
	}
	return legal
}

// chooseModes asks pl's controller which modes of e to use, when it is placed
// and before its targets (FR-MOD-001 §5, SVY-R3), and returns the effect the
// item resolves: the chosen modes joined in printed order. Only legal modes
// (legalModes) are offered, so a timeout takes the first listed legal ones
// (§6) and a single legal mode is answered automatically (§1). With no legal
// mode nothing is asked and the effect is empty. With fewer legal modes than
// ChooseN all of them are chosen; an enacted Maneuver or an activated ability
// never gets here with fewer than ChooseN (placeable, SVY-R29, SVY-R36). Only
// a trigger does (SVY-R30).
func (g *Game) chooseModes(pl placement, e ability.Effect) ability.Effect {
	legal := g.legalModes(pl, e)
	if len(legal) == 0 {
		return ability.Effect{}
	}
	n := min(e.ChooseN, len(legal))
	prompt := fmt.Sprintf("%s: choose %d", pl.label, e.ChooseN)
	if e.ChooseN == 1 {
		prompt = pl.label + ": choose one"
	}
	d := Decision{Player: pl.controller, Kind: DecideMode, Prompt: prompt, Min: n, Max: n}
	for _, k := range legal {
		d.Options = append(d.Options, Option{Label: fmt.Sprintf("mode %d", k+1), Ref: pl.source})
	}
	picked := g.choose(d)
	slices.Sort(picked)
	modes := make([]ability.Effect, len(picked))
	for i, j := range picked {
		modes[i] = e.Modes[legal[j]]
	}
	return joinModes(modes)
}

// joinModes joins modes, in the order given, into the one effect the stack
// item resolves: each mode's targets and steps follow the last mode's, with
// their slot references renumbered for the joined Targets (shiftSlots).
func joinModes(modes []ability.Effect) ability.Effect {
	var joined ability.Effect
	for _, m := range modes {
		shifted := shiftSlots(m, len(joined.Targets))
		joined.Targets = append(joined.Targets, shifted.Targets...)
		joined.Steps = append(joined.Steps, shifted.Steps...)
	}
	return joined
}

// shiftSlots returns a copy of mode m with every reference to a target slot
// moved up by shift: a target's Another, and a step's Target and Dealer. New
// slices: a mode's own Targets and Steps belong to the card's definition and
// must never be written to.
func shiftSlots(m ability.Effect, shift int) ability.Effect {
	out := ability.Effect{Targets: slices.Clone(m.Targets), Steps: slices.Clone(m.Steps)}
	for i := range out.Targets {
		if out.Targets[i].Another > 0 {
			out.Targets[i].Another += shift
		}
	}
	for i := range out.Steps {
		st := &out.Steps[i]
		if st.Subject == ability.SubjectTarget {
			st.Target += shift
		}
		if st.Dealer > 0 {
			st.Dealer += shift
		}
	}
	return out
}

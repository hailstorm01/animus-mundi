// Effects: resolving a stack item's effect, its steps in order and their values (FR-TGT-003). Untargeted picks are targeting.go's; free deploys are freedeploy.go's; the look at the top cards is look.go's.

package engine

import (
	"fmt"
	"slices"
	"strings"

	"animus-mundi/pkg/engine/ability"
)

// resolution is one resolving ability as its steps see it: the stack item and,
// for each target slot, the chosen entities still legal after the second
// verification stage, in pick order (board directive #51): chosen holds an
// asset slot's assets, cards a pile slot's cards (the other is empty). Then how many things
// each step did so far, one entry per step (IfDone, SVY-R14), and in lethal how many
// assets each step made lethal (IfKilled, FR-LAY-002).
type resolution struct {
	it     *StackItem
	chosen [][]*Asset
	cards  [][]*Instance
	done   []int
	// at is the index of the step running now, set by runSteps. It is the one
	// record of the running step: every reader of a step's neighbours or of its
	// entries in done and lethal (discardX, ValueSourceDone, IfKilled's count)
	// indexes from it.
	at int
	// lethal is how many assets each step made lethal so far, one entry per
	// step (IfKilled, FR-LAY-002); only a damage step counts any.
	lethal []int
	// discarded is the cards each step put into a discard pile so far, one
	// entry per step (IfDiscarded); only a look step records any.
	discarded [][]*Instance
	// replaced is the asset whose event a replacement replaces: SubjectReplaced (replace.go).
	replaced *Asset
	// became is, per pile slot, the assets that cards deployed by an earlier
	// step of this resolution became ("it", FR-TRN-003a).
	became map[int][]*Asset
}

// resolveAbility runs the stack item's effect, a triggered or activated
// ability's or an enacted Maneuver's, step by step in order. It resolves even if
// its source has left the battlefield: untargeted steps verify nothing.
func (g *Game) resolveAbility(it *StackItem) {
	// Second verification stage (FR-TGT-003), entity by entity: one that is
	// gone or no longer legal is dropped, and the slot keeps the rest (partial
	// invalidation).
	r := &resolution{it: it, chosen: make([][]*Asset, len(it.Chosen)), cards: make([][]*Instance, len(it.Chosen))}
	for i, ids := range it.Chosen {
		for _, id := range ids {
			if it.PileSlot(i) {
				if c := g.pileTarget(it.Controller, it.Inst, it.Effect.Targets[i].Filter, id); c != nil {
					r.cards[i] = append(r.cards[i], c)
				}
				continue
			}
			if a := g.Asset(id); a != nil && g.legalTarget(it.Controller, it.Source, it.Locked, it.Effect.Targets[i].Filter, a) {
				r.chosen[i] = append(r.chosen[i], a)
			}
		}
	}
	g.runSteps(r)
}

// runSteps runs the steps of r's item in order, recording how many things each
// did. A resolving ability and an inline replacement (replace.go) share it.
// Every decision a step asks names the item's source card (Decision.Source,
// SourceCard), a replacement choice in a kill step's window included.
func (g *Game) runSteps(r *resolution) {
	defer g.askFor(g.SourceCard(r.it))()
	for i, st := range r.it.Effect.Steps {
		n := 0
		r.at = i
		r.lethal = append(r.lethal, 0)
		r.discarded = append(r.discarded, nil)
		if g.stepRuns(r, i, st) {
			n = g.runStep(r, st)
		}
		r.done = append(r.done, n)
	}
}

// stepRuns reports whether step i may run: every gate it sets must hold. A
// skipped step counts as 0 in r.done. Each gate is read as the step is reached.
func (g *Game) stepRuns(r *resolution, i int, st ability.Step) bool {
	// "If you do": the step just before it must have done something.
	if st.IfDone && (i == 0 || r.done[i-1] == 0) {
		return false
	}
	// "If you have no cards in hand": the controller's hand, never an opponent's.
	if st.IfHandEmpty && len(g.Players[r.it.Controller].Hand) != 0 {
		return false
	}
	// "If the chosen unit is killed this way": the damage step just before it must have made an asset lethal.
	if st.IfKilled && (i == 0 || r.lethal[i-1] == 0) {
		return false
	}
	// "If the card put into your discard pile this way was a maneuver card": the look just before it must have put a matching card there.
	if st.IfDiscarded != nil {
		if i == 0 {
			return false
		}
		met := false
		for _, c := range r.discarded[i-1] {
			if g.cardMeets(r.it.Controller, r.it.Inst, *st.IfDiscarded, c) {
				met = true
				break
			}
		}
		if !met {
			return false
		}
	}
	return true
}

// runStep runs one step and returns how many things it did.
func (g *Game) runStep(r *resolution, st ability.Step) int {
	switch st.Op {
	case ability.OpDealDamage:
		return g.stepDealDamage(r, st)
	case ability.OpHeal:
		return g.stepHeal(r, st)
	case ability.OpAddArmor:
		return g.stepAddArmor(r, st)
	case ability.OpScratch:
		return g.stepScratch(r, st)
	case ability.OpDraw:
		return g.stepDraw(r, st)
	case ability.OpDiscard:
		return g.stepDiscard(r, st)
	case ability.OpModifyStat:
		return g.stepModifyStat(r, st)
	case ability.OpKill:
		return g.stepKill(r, st)
	case ability.OpReturnToHand, ability.OpPutOnDeck:
		return g.stepRelocate(r, st)
	case ability.OpMoveZone:
		return g.stepMoveZone(r, st)
	case ability.OpSearchDeck:
		return g.stepSearchDeck(r, st)
	case ability.OpDeployFree:
		return g.stepDeployFree(r, st)
	case ability.OpMorphScratch:
		return g.stepMorphScratch(r, st)
	case ability.OpGrantKeyword:
		return g.stepGrantKeyword(r, st)
	case ability.OpLookTop:
		return g.stepLookTop(r, st)
	case ability.OpGainControl:
		return g.stepGainControl(r, st)
	case ability.OpReady:
		return g.stepReady(r, st)
	}
	return 0
}

// stepSearchDeck has each step player choose a card from their deck, shuffle
// the rest and put the chosen card into their hand (FR-DEK-001). The decision
// is hidden and must pick one (SVY-R37); an empty deck is unsatisfiable, so
// nothing is asked, but it is still shuffled and the shuffle logged. A search
// is not a draw (FR-WIN-001). It returns how many cards moved to a hand.
func (g *Game) stepSearchDeck(r *resolution, st ability.Step) int {
	n := 0
	for _, pid := range stepPlayers(r.it, st) {
		p := g.Players[pid]
		d := Decision{Player: pid, Kind: DecideSearch, Prompt: "Search your deck for a card", Min: 1, Max: 1, Hidden: true}
		for _, inst := range p.Deck {
			d.Options = append(d.Options, Option{Label: inst.Card.Name, Ref: inst.ID})
		}
		var found *Instance
		if picks := g.choose(d); len(picks) > 0 {
			found = p.Deck[picks[0]]
			g.takeCard(found)
		}
		g.shuffle(p)
		g.logEvent(Event{Kind: EventShuffle, Player: int(pid), Zone: ZoneDeck.String()}, "player %d shuffles their deck", pid)
		if found != nil {
			g.putCard(found, ZoneHand, false)
			n++
		}
	}
	return n
}

// stepMoveZone moves each unit of stepAssets to st.To in its controller's
// battlefield and returns how many moved. A Structure, a Headquarters and a
// unit already there are skipped and don't count (FR-ZON-002). The unit keeps
// its state (FR-ZON-004); moving is not deploying, so no deploy trigger fires
// (SVY-R1). The event carries no Card, as stepRelocate's leave doesn't.
func (g *Game) stepMoveZone(r *resolution, st ability.Step) int {
	to, ok := battlefieldZone(st.To)
	if !ok {
		return 0
	}
	n := 0
	for _, a := range g.stepAssets(r, st) {
		if a.Printed().Type != TypeUnit || a.Zone == to {
			continue
		}
		g.moveOnBattlefield(a, to)
		g.logEvent(Event{Kind: EventMove, Player: -1, Target: a.ID, Zone: to.String()}, "%s moves to %s", a, to)
		n++
	}
	return n
}

// stepGainControl gives the ability's controller control of each Subject unit
// in the Main Theater that an opponent controls (FR-ZON-002, FR-ZON-003). The
// Main Theater is shared, so the unit stays where it is with its arrival
// number, readiness, damage, Armor, modifiers and owner (SVY-R7). A unit in
// Reserves, a Structure, a Headquarters and a unit already controlled by the
// controller are skipped.
func (g *Game) stepGainControl(r *resolution, st ability.Step) int {
	n := 0
	for _, a := range g.stepAssets(r, st) {
		if a.Printed().Type != TypeUnit || a.Zone != ZoneMainTheater || a.Controller == r.it.Controller {
			continue
		}
		a.Controller = r.it.Controller
		g.logEvent(Event{Kind: EventControl, Player: int(r.it.Controller), Target: a.ID}, "player %d gains control of %s", int(r.it.Controller), a)
		n++
	}
	return n
}

// stepReady readies each Subject asset that is Exhausted (Regroup,
// FR-KWD-002n) and returns how many it readied. An asset already Readied may
// be chosen: it stays Readied, logs nothing and doesn't count (SVY-R57), and
// the rest of the effect still applies to it.
func (g *Game) stepReady(r *resolution, st ability.Step) int {
	n := 0
	for _, a := range g.stepAssets(r, st) {
		if !g.ready(a) {
			continue
		}
		g.logEvent(Event{Kind: EventReady, Player: -1, Target: a.ID}, "%s readies", a)
		n++
	}
	return n
}

// stepPlayers returns the players a player step acts on: the opponent for
// SubjectOpponents, else the item's controller.
func stepPlayers(it *StackItem, st ability.Step) []PlayerID {
	if st.Subject == ability.SubjectOpponents {
		return []PlayerID{it.Controller.Opponent()}
	}
	return []PlayerID{it.Controller}
}

// stepDealDamage deals one instance per asset, all before the item's death
// sweep, so the deaths they cause are simultaneous (FR-REP-004, FR-LAY-002).
// Like every step it returns how many things it did: here, the assets it hit.
// It also counts the assets its damage made lethal (IfKilled, FR-LAY-002), read
// on the asset the step acts on, not the one the damage was redirected to.
// With a chosen dealer (Step.Dealer) that asset deals the damage, at its current
// power; with none left the step deals nothing and logs no event (SVY-R27).
func (g *Game) stepDealDamage(r *resolution, st ability.Step) int {
	src, dealer := g.sourceAsset(r.it.Source), (*Asset)(nil)
	if slot, ok := st.DealerSlot(); ok {
		ds := g.slotAssets(r, slot)
		if len(ds) == 0 {
			return 0
		}
		dealer = ds[0]
		src = dealer
	}
	n := g.value(r, st.Amount, dealer)
	as := g.stepAssets(r, st)
	for _, a := range as {
		was := g.IsLethal(a)
		g.dealDamage(src, a, n, false)
		if !was && g.IsLethal(a) {
			r.lethal[r.at]++
		}
	}
	return len(as)
}

// stepHeal removes damage from each asset the step acts on. Its event's Amount is
// the damage actually removed.
func (g *Game) stepHeal(r *resolution, st ability.Step) int {
	n := g.value(r, st.Amount, nil)
	as := g.stepAssets(r, st)
	for _, a := range as {
		before := a.Damage
		a.Damage = max(0, a.Damage-n)
		g.logEvent(Event{Kind: EventHeal, Player: -1, Target: a.ID, Amount: before - a.Damage}, "%s heals %d", a, before-a.Damage)
	}
	return len(as)
}

// stepAddArmor gives each asset the step acts on Armor.
func (g *Game) stepAddArmor(r *resolution, st ability.Step) int {
	n := g.value(r, st.Amount, nil)
	if st.Split {
		as, shares := g.splitAssets(r, st, n)
		for i, a := range as {
			a.Armor += shares[i]
			g.logEvent(Event{Kind: EventArmor, Player: -1, Target: a.ID, Amount: shares[i]}, "%s gains %d Armor", a, shares[i])
		}
		return len(as)
	}
	as := g.stepAssets(r, st)
	for _, a := range as {
		a.Armor += n
		g.logEvent(Event{Kind: EventArmor, Player: -1, Target: a.ID, Amount: n}, "%s gains %d Armor", a, n)
	}
	return len(as)
}

// stepScratch has each step player scratch. It returns the cards that left the
// step players' decks.
func (g *Game) stepScratch(r *resolution, st ability.Step) int {
	return g.deckDrop(r, st, g.scratch)
}

// stepDraw has each step player draw. It returns the cards that left the step
// players' decks: a draw from an empty deck counts nothing.
func (g *Game) stepDraw(r *resolution, st ability.Step) int {
	return g.deckDrop(r, st, g.draw)
}

// deckDrop runs take for each step player and returns how many cards left their decks.
func (g *Game) deckDrop(r *resolution, st ability.Step, take func(PlayerID, int)) int {
	total := 0
	for _, pid := range stepPlayers(r.it, st) {
		before := len(g.Players[pid].Deck)
		take(pid, g.value(r, st.Amount, nil))
		total += before - len(g.Players[pid].Deck)
	}
	return total
}

// modifier fills in how long a modifier a step makes lasts (Step.Until) and who
// made it (FR-LAY-003).
func (r *resolution) modifier(st ability.Step, m Modifier) Modifier {
	m.Until = st.Until
	m.By = r.it.Controller
	return m
}

// stepModifyStat gives each Subject +Amount to Step.Stat for Step.Until: a Layer 5
// modifier, which expires in Sub-Phase 4c (FR-LAY-001, FR-LAY-003). Power clamps at 0;
// Maximum Health doesn't (FR-LAY-001), and Maximum Health 0 or less is lethal at the
// sweep after the item (FR-LAY-002). Any other stat is a definition bug.
func (g *Game) stepModifyStat(r *resolution, st ability.Step) int {
	as := g.stepAssets(r, st)
	for _, a := range as {
		n := g.value(r, st.Amount, nil)
		switch st.Stat {
		case ability.StatNone, ability.StatPower:
			a.Modifiers = append(a.Modifiers, r.modifier(st, Modifier{Layer: 5, Power: n}))
			g.logEvent(Event{Kind: EventPower, Player: -1, Target: a.ID, Amount: n}, "%s gets %+d power %s", a, n, st.Until)
		case ability.StatMaxHealth:
			a.Modifiers = append(a.Modifiers, r.modifier(st, Modifier{Layer: 5, MaxHealth: n}))
			g.logEvent(Event{Kind: EventMaxHealth, Player: -1, Target: a.ID, Amount: n}, "%s gets %+d max health %s", a, n, st.Until)
		default:
			panic(fmt.Sprintf("engine: OpModifyStat on stat %d", st.Stat))
		}
	}
	return len(as)
}

// stepKill kills the step assets as one moment (kill). It returns how many it killed.
func (g *Game) stepKill(r *resolution, st ability.Step) int {
	return g.kill(g.stepAssets(r, st))
}

// discardX reports whether steps[i] is the X of "you may discard N. If you do,
// Y": an OpDiscard whose next step has IfDone (SVY-R63, SVY-R14).
func discardX(steps []ability.Step, i int) bool {
	return steps[i].Op == ability.OpDiscard && i+1 < len(steps) && steps[i+1].IfDone
}

// discardXFits reports whether pid's hand can do a discard X of n cards: a
// hand with fewer than n cards can't, and its player discards none (SVY-R63).
// Resolution (stepDiscard) and placement (discardXShort) both read it.
func (g *Game) discardXFits(pid PlayerID, n int) bool {
	return len(g.Players[pid].Hand) >= n
}

// stepDiscard has each step player discard Amount cards from their own hand
// (discardFromHand): of their own choice, or with st.ControllerChooses of the
// ability controller's choice. It returns how many cards they discarded. A
// discard X (discardX) is all or nothing: a player with fewer than Amount
// cards discards none (SVY-R63), and one whose choice times out or is answered
// invalidly discards none (SVY-R14); any other discard takes as many as it can.
func (g *Game) stepDiscard(r *resolution, st ability.Step) int {
	n, total := g.value(r, st.Amount, nil), 0
	x := discardX(r.it.Effect.Steps, r.at)
	pick := handExactly
	if x {
		pick = handX
	}
	for _, pid := range stepPlayers(r.it, st) {
		if x && !g.discardXFits(pid, n) {
			continue
		}
		chooser := pid
		if st.ControllerChooses {
			chooser = r.it.Controller
		}
		total += len(g.discardFromHand(chooser, pid, n, pick))
	}
	return total
}

// relocateTo maps a relocate step to where its cards go: its owner's hand, or
// its owner's deck (the bottom if st.Bottom).
func relocateTo(st ability.Step) (to Zone, bottom bool) {
	if st.Op == ability.OpPutOnDeck {
		return ZoneDeck, st.Bottom
	}
	return ZoneHand, false
}

// stepRelocate moves each asset of stepAssets, then each card of stepCards, to
// its owner's hand or deck, and returns how many moved. An asset leaves the
// battlefield with its last-known state (FR-ZON-004); the event carries no
// Card, as a face-down asset's card is private in a hand or deck. A card of
// stepCards is still in a discard pile, which is public: its event names it
// there, before the move can hide it.
func (g *Game) stepRelocate(r *resolution, st ability.Step) int {
	to, bottom := relocateTo(st)
	text := "%s returns to its owner's hand"
	if to == ZoneDeck {
		text = "%s is put into its owner's deck"
	}
	n := 0
	for _, a := range g.stepAssets(r, st) {
		g.logEvent(Event{Kind: EventLeave, Player: -1, Target: a.ID, Zone: to.String()}, text, a)
		g.leaveBattlefield(a, g.effectiveState(a))
		g.putCard(a.Inst, to, bottom)
		n++
	}
	for _, inst := range g.stepCards(r, st) {
		g.logEvent(Event{Kind: EventCardMove, Player: -1, Card: inst.Card.Name, Inst: inst.ID, Zone: to.String()}, text, inst.Card.Name)
		g.takeCard(inst)
		g.putCard(inst, to, bottom)
		n++
	}
	return n
}

// stepCards returns the cards a card step acts on, each once and only while
// its exact instance is still in its owner's discard pile (FR-ZON-004): the one
// place a card step checks this, as slotAssets is for assets. SubjectSelf is a
// Tracked item's own card. SubjectPick with a pile filter is the cards picked
// from discard piles, in pick order. SubjectTarget is the cards chosen for its
// pile slot that are still legal. Anything else has none.
func (g *Game) stepCards(r *resolution, st ability.Step) []*Instance {
	var cards []*Instance
	switch st.Subject {
	case ability.SubjectSelf:
		if it := r.it; it.Tracked && it.Inst != nil {
			cards = []*Instance{it.Inst}
		}
	case ability.SubjectTarget:
		if st.Target >= 0 && st.Target < len(r.cards) {
			cards = r.cards[st.Target]
		}
	case ability.SubjectPick:
		if st.Filter.InPile() {
			cards = g.pickCards(r, st)
		}
	}
	var out []*Instance
	for _, inst := range cards {
		if g.DiscardCard(inst.ID) == inst && !slices.Contains(out, inst) {
			out = append(out, inst)
		}
	}
	return out
}

// slotAssets returns slot i's chosen assets that are still on the battlefield,
// in pick order, or nil for an index out of range (FR-ZON-004, SVY-R27).
func (g *Game) slotAssets(r *resolution, i int) []*Asset {
	if i < 0 || i >= len(r.chosen) {
		return nil
	}
	var out []*Asset
	for _, a := range append(slices.Clone(r.chosen[i]), r.became[i]...) {
		if g.Asset(a.ID) == a {
			out = append(out, a)
		}
	}
	return out
}

// value reads v as a step resolves (SVY-R10), in resolution r. ValueSourceDone
// is the count r.done holds for the step v.Back steps before the running one
// (r.at; 0 if out of range), and ValueSourceHandSize is the size of the ability
// controller's hand. ValueSourceHealth is the source's Current Health
// (FR-LAY-002, not clamped), or its last-known Current Health
// (EffectiveState.CurrentHealth, FR-ZON-004), else 0. With a nil dealer, source power is the source's effective
// power if it is on the battlefield, else the effective power recorded as it left
// (FR-ZON-004), else 0. With a chosen dealer it is that asset's current power,
// never a last-known value (SVY-R27).
func (g *Game) value(r *resolution, v ability.Value, dealer *Asset) int {
	switch v.From {
	case ability.ValueSourceDone:
		if i := r.at - v.Back; i >= 0 && i < len(r.done) {
			return r.done[i]
		}
		return 0
	case ability.ValueSourceHandSize:
		return len(g.Players[r.it.Controller].Hand)
	case ability.ValueSourceHealth:
		if a := g.Asset(r.it.Source); a != nil {
			return g.CurrentHealth(a)
		}
		if k := g.LastKnownEffective(r.it.Source); k != nil {
			return k.CurrentHealth
		}
		return 0
	case ability.ValueSourcePower:
	default:
		return v.N
	}
	source := r.it.Source
	if dealer != nil {
		return g.Power(dealer)
	}
	if a := g.Asset(source); a != nil {
		return g.Power(a)
	}
	if k := g.LastKnownEffective(source); k != nil {
		return k.Power
	}
	return 0
}

// stepAssets returns the assets an asset step acts on: the entities chosen for
// its slot that are still legal and still on the battlefield, in pick order (a
// target an earlier step or mode removed is skipped: FR-ZON-004, FR-TGT-003
// partial invalidation), or for SubjectAll every
// battlefield asset matching st.Filter now, oldest first, or for SubjectSelf the
// source if it is still on the battlefield. "All" is not a
// target, so Ward excludes nothing and nothing is asked (FR-TGT-002,
// FR-KWD-002h, SVY-R3).
func (g *Game) stepAssets(r *resolution, st ability.Step) []*Asset {
	switch st.Subject {
	case ability.SubjectTarget:
		return g.slotAssets(r, st.Target)
	case ability.SubjectReplaced:
		if a := r.replaced; a != nil && g.Asset(a.ID) == a {
			return []*Asset{a}
		}
	case ability.SubjectSelf:
		// The source itself, if it is still on the battlefield; once it has
		// left, the step fizzles (FR-TGT-003).
		if a := g.Asset(r.it.Source); a != nil {
			return []*Asset{a}
		}
	case ability.SubjectWatched:
		// The asset whose event fired the trigger, if that same asset is still
		// on the battlefield; not a target (FR-TGT-001, FR-ZON-004).
		if it := r.it; it.Watched != 0 {
			if a := g.Asset(it.Watched); a != nil {
				return []*Asset{a}
			}
		}
	case ability.SubjectAll:
		var out []*Asset
		for _, a := range g.assetsByID() {
			if g.matchesFilterAt(r.it.Controller, r.it.Source, r.it.Locked, st.Filter, a) {
				out = append(out, a)
			}
		}
		return out
	case ability.SubjectPick:
		if !st.Filter.InPile() {
			return g.pickAssets(r, st)
		}
	}
	return nil
}

// stepMorphScratch turns each unit of stepAssets face down in place and
// returns how many it turned (FR-ENT-103). Printed() then reads the Scratch
// face; nothing else changes. A Structure, a Headquarters and a unit already
// face down are skipped. The event is logged first, so its text names the card
// while it is still public.
func (g *Game) stepMorphScratch(r *resolution, st ability.Step) int {
	n := 0
	for _, a := range g.stepAssets(r, st) {
		if a.Printed().Type != TypeUnit || a.FaceDown {
			continue
		}
		g.logEvent(Event{Kind: EventFaceDown, Player: -1, Target: a.ID}, "%s turns face down", a)
		a.FaceDown = true
		n++
	}
	return n
}

// stepGrantKeyword gives each asset of stepAssets the step's Keywords for
// Step.Until, as a Layer 3 modifier (FR-LAY-001, FR-LAY-003), and returns how many
// it granted. An empty set grants nothing.
func (g *Game) stepGrantKeyword(r *resolution, st ability.Step) int {
	if st.Keywords == (ability.Keywords{}) {
		return 0
	}
	as := g.stepAssets(r, st)
	for _, a := range as {
		a.Modifiers = append(a.Modifiers, r.modifier(st, Modifier{Layer: 3, Keywords: st.Keywords}))
		g.logEvent(Event{Kind: EventKeyword, Player: -1, Target: a.ID}, "%s gains %s %s", a, strings.Join(st.Keywords.Lines(), ", "), st.Until)
	}
	return len(as)
}

// Zones: shuffling, drawing, deploying and moving cards and assets between zones, and the zone a shape names (FR-ZON-001, FR-ZON-004).

package engine

import (
	"fmt"
	"slices"

	"animus-mundi/pkg/engine/ability"
)

func (g *Game) shuffle(p *Player) {
	g.rng.Shuffle(len(p.Deck), func(i, j int) { p.Deck[i], p.Deck[j] = p.Deck[j], p.Deck[i] })
}

func (g *Game) moveTopToHand(p *Player) {
	if len(p.Deck) > 0 {
		inst := p.Deck[0]
		g.takeCard(inst)
		g.putCard(inst, ZoneHand, false)
	}
}

// draw draws n cards. A draw from an empty deck does nothing and marks the
// player to lose at the next death sweep (FR-WIN-001).
func (g *Game) draw(pid PlayerID, n int) {
	p := g.Players[pid]
	for range n {
		if len(p.Deck) == 0 {
			p.DrewFromEmpty = true
			g.logEvent(Event{Kind: EventDraw, Player: int(pid)}, "player %d must draw from an empty deck", pid)
			return
		}
		g.moveTopToHand(p)
	}
}

// deployCard puts inst, already out of its pile, onto the battlefield face-up in
// zone under controller, with its own deploy event and deploy triggers, and
// returns the new asset. A free deploy enters this way during resolution, with
// no stack item and no costs (FR-TRN-003a). scratch has its own path, because it
// deploys face-down and logs its own event.
func (g *Game) deployCard(inst *Instance, controller PlayerID, zone Zone) *Asset {
	a := g.newAsset(inst, controller, false)
	g.placeOnBattlefield(a, zone)
	g.logEvent(Event{Kind: EventDeploy, Player: int(controller), Card: inst.Card.Name, Inst: inst.ID, Source: a.ID, Zone: zone.String()},
		"player %d deploys %s to %s", controller, a, zone)
	g.fireDeploy(a)
	return a
}

// scratch performs Deploy Scratch Company n times (FR-ZON-005, FR-KWD-002m).
func (g *Game) scratch(pid PlayerID, n int) {
	p := g.Players[pid]
	for range n {
		if len(p.Deck) == 0 {
			return // not a draw: no Empty Deck Loss
		}
		inst := p.Deck[0]
		g.takeCard(inst)
		a := g.newAsset(inst, pid, true)
		g.placeOnBattlefield(a, ZoneReserves)
		g.logEvent(Event{Kind: EventScratch, Player: int(pid), Source: a.ID}, "player %d deploys %s", pid, a)
		g.fireDeploy(a) // a scratch is a unit deploying (KIM-S05)
	}
}

// discardFromHand has player chooser pick n cards from owner's hand, or the
// whole hand if it holds fewer, and owner discard them. It returns the cards
// discarded, in pick order: chooseHandCards, then discardCards.
func (g *Game) discardFromHand(chooser, owner PlayerID, n int, pick handPick) []*Instance {
	picked := g.chooseHandCards(chooser, owner, n, pick)
	g.discardCards(owner, picked)
	return picked
}

// handPick says how many cards a hand choice picks and what its timeout does.
type handPick int

const (
	// handExactly picks exactly n cards, or the whole hand if it holds fewer; a
	// timeout picks the cards most recently added (SVY-R16).
	handExactly handPick = iota
	// handUpTo picks up to n cards, possibly none; a timeout picks none
	// (FR-MOD-001 §6, FR-TRN-003a).
	handUpTo
	// handX picks exactly n cards, as handExactly, but a timeout or an invalid
	// answer picks none: a discard X, so X is not carried out (SVY-R63, SVY-R14).
	handX
)

// chooseHandCards has player chooser pick n cards from owner's hand, or the
// whole hand if it holds fewer, and returns them in pick order. It moves
// nothing. Choosing from your own hand is not an inspection, so an owner's
// hand of exactly n cards is picked without asking (FR-MOD-001 §1, §6;
// SVY-R16). A chooser who isn't the owner inspects the owner's revealed hand
// (FR-MOD-001 §3), so the decision is Hidden and asked even for a hand of
// exactly n cards (§1, SVY-R50). With handUpTo it picks up to n cards, possibly
// none: the choice is asked whenever the hand isn't empty, and a timeout picks
// none (FR-MOD-001 §6, FR-TRN-003a). With handX it picks exactly n, and a
// timeout or an invalid answer picks none (SVY-R14, SVY-R63). Every hand-discard decision is built here.
func (g *Game) chooseHandCards(chooser, owner PlayerID, n int, pick handPick) []*Instance {
	hand := g.Players[owner].Hand
	n = min(n, len(hand))
	if n <= 0 {
		return nil
	}
	d := Decision{Player: chooser, Kind: DecideHand, Prompt: "Discard a card", Min: n, Max: n, Hidden: chooser != owner}
	if n > 1 {
		d.Prompt = fmt.Sprintf("Discard %d cards", n)
	}
	d.NoneOnTimeout = pick == handX
	if pick == handUpTo {
		d.Min = 0
		d.Prompt = fmt.Sprintf("Discard up to %d cards", n)
		if n == 1 {
			d.Prompt = "Discard up to 1 card"
		}
	}
	for _, inst := range hand {
		d.Options = append(d.Options, Option{Label: inst.Card.Name, Ref: inst.ID})
	}
	var picked []*Instance
	for _, i := range g.choose(d) {
		picked = append(picked, hand[i])
	}
	return picked
}

// discardCards moves each of cards, in the given order, from its pile to its
// owner's discard pile and logs the discard, then fires its discarded-from-hand
// triggers. Every discard from hand is moved here.
func (g *Game) discardCards(pid PlayerID, cards []*Instance) {
	for _, inst := range cards {
		g.takeCard(inst)
		g.putCard(inst, ZoneDiscard, false)
		g.logEvent(Event{Kind: EventDiscard, Player: int(pid), Card: inst.Card.Name, Inst: inst.ID, Zone: ZoneHand.String()},
			"player %d discards %s", pid, inst.Card.Name)
		g.fireDiscarded(inst)
	}
}

// takeCard removes inst from whichever of its owner's piles (deck, hand or
// discard) holds it, and reports whether one did. A card on the battlefield,
// on the stack or set aside is in no pile.
func (g *Game) takeCard(inst *Instance) bool {
	p := g.Players[inst.Owner]
	for _, pile := range []*[]*Instance{&p.Deck, &p.Hand, &p.Discard} {
		if slices.Contains(*pile, inst) {
			*pile = remove(*pile, inst)
			return true
		}
	}
	return false
}

// putCard puts inst into its owner's pile to, which is ZoneDeck, ZoneHand or
// ZoneDiscard. On the deck, bottom chooses the bottom over the top (index 0).
// Hand and discard always add at the end. This is the one place a card enters a
// discard pile, so putting into ZoneDiscard fires its enters-discard triggers
// (FR-ZON-004) whatever the route, including routes added later.
func (g *Game) putCard(inst *Instance, to Zone, bottom bool) {
	p := g.Players[inst.Owner]
	switch to {
	case ZoneDeck:
		if bottom {
			p.Deck = append(p.Deck, inst)
		} else {
			p.Deck = append([]*Instance{inst}, p.Deck...)
		}
	case ZoneHand:
		p.Hand = append(p.Hand, inst)
	case ZoneDiscard:
		p.Discard = append(p.Discard, inst)
		g.fireEntersDiscard(inst)
	default:
		panic(fmt.Sprintf("engine: putCard to zone %v, which is not a pile", to))
	}
}

// DiscardCard returns the card with instance ID id if it is in a discard pile,
// else nil. It is the one lookup of a chosen pile card by ID: the engine
// re-verifies a pile target with it (pileTarget, FR-TGT-003), and a client
// uses it to show a chosen card that is still there.
func (g *Game) DiscardCard(id int) *Instance {
	for _, pl := range g.Players {
		if inst := pileCard(pl, id, ZoneDiscard); inst != nil {
			return inst
		}
	}
	return nil
}

// pileCard returns the card with instance ID id in the pile of p that from
// names: the hand or the discard pile (Action.pile says which one an action
// names). It is nil for any other zone, and for a card in another player's pile.
func pileCard(p *Player, id int, from Zone) *Instance {
	var pile []*Instance
	switch from {
	case ZoneHand:
		pile = p.Hand
	case ZoneDiscard:
		pile = p.Discard
	}
	for _, inst := range pile {
		if inst.ID == id {
			return inst
		}
	}
	return nil
}

// leaveBattlefield removes a from the battlefield to a non-battlefield zone,
// keeping a last-known record with eff, a's effective characteristics taken
// immediately prior to departure. A lone departure passes g.effectiveState(a);
// the death sweep takes every dying asset's state before any of them leaves.
func (g *Game) leaveBattlefield(a *Asset, eff EffectiveState) {
	if g.lastKnown == nil {
		g.lastKnown = make(map[int]*lastKnownRecord)
	}
	g.lastKnown[a.ID] = &lastKnownRecord{asset: *a, eff: eff}
	g.removeFromBattlefield(a)
}

// removeFromBattlefield detaches a from whichever battlefield zone holds it.
func (g *Game) removeFromBattlefield(a *Asset) {
	switch a.Zone {
	case ZoneMainTheater:
		g.Theater = remove(g.Theater, a)
	case ZoneReserves:
		p := g.Players[a.Controller]
		p.Reserves = remove(p.Reserves, a)
	case ZoneHeadquarters:
		g.Players[a.Controller].HQ = nil
	}
}

// moveOnBattlefield moves a from its battlefield zone to the battlefield zone to.
// Damage, Armor and modifiers persist across battlefield zones (FR-ZON-004), and
// a gets a new arrival number on placement (SVY-R7).
func (g *Game) moveOnBattlefield(a *Asset, to Zone) {
	g.removeFromBattlefield(a)
	g.placeOnBattlefield(a, to)
	g.fireMoved(a)
}

// newAsset builds the asset inst becomes as it enters the battlefield under
// controller, with a new ID. Every way onto the battlefield builds its asset
// here. The entry state comes from the printed keywords: Deploys Exhausted
// replaces entering Readied (FR-KWD-002l; the Scratch Company face prints it,
// FR-ZON-005), and Armor N fills the Armor pool (FR-LAY-002, FR-KWD-002k).
func (g *Game) newAsset(inst *Instance, controller PlayerID, faceDown bool) *Asset {
	a := &Asset{ID: g.newID(), Inst: inst, Controller: controller, FaceDown: faceDown}
	kw := a.Printed().Keywords
	a.Exhausted = kw.DeploysExhausted
	a.Armor = kw.Armor
	return a
}

// placeOnBattlefield puts a into zone under its controller.
func (g *Game) placeOnBattlefield(a *Asset, zone Zone) {
	g.arrivals++
	a.arrived = g.arrivals
	a.Zone = zone
	switch zone {
	case ZoneMainTheater:
		g.Theater = append(g.Theater, a)
	case ZoneReserves:
		p := g.Players[a.Controller]
		p.Reserves = append(p.Reserves, a)
	case ZoneHeadquarters:
		g.Players[a.Controller].HQ = a
	}
}

// zoneMatches reports whether an asset in zone at is in zone z, the zone a shape
// names: a filter's zone, or for a deploy or move trigger the zone its deploy
// or move put it in. ZoneAny always holds.
func zoneMatches(at Zone, z ability.Zone) bool {
	if to, ok := battlefieldZone(z); ok {
		return at == to
	}
	return true
}

// battlefieldZone maps a battlefield zone a shape names to the engine's zone.
// It is false for ZoneAny and ZoneDiscard, which are not battlefield zones.
func battlefieldZone(z ability.Zone) (Zone, bool) {
	switch z {
	case ability.ZoneReserves:
		return ZoneReserves, true
	case ability.ZoneMainTheater:
		return ZoneMainTheater, true
	}
	return 0, false
}

// chooseZone is the one place a player chooses a battlefield zone: p picks one
// of zones, in the order listed, as a DecideZone. A single zone is taken
// unasked, and a timeout or an invalid answer takes the first listed, so a
// caller lists Reserves first when a timeout takes Reserves (SVY-R43). zones
// must not be empty.
func (g *Game) chooseZone(p PlayerID, prompt string, zones []Zone) Zone {
	if len(zones) == 1 {
		return zones[0]
	}
	d := Decision{Player: p, Kind: DecideZone, Prompt: prompt, Min: 1, Max: 1}
	for _, z := range zones {
		d.Options = append(d.Options, Option{Label: z.String()})
	}
	if picks := g.choose(d); len(picks) > 0 {
		return zones[picks[0]]
	}
	return zones[0]
}

func remove[T comparable](s []T, v T) []T {
	for i, x := range s {
		if x == v {
			return append(s[:i:i], s[i+1:]...)
		}
	}
	return s
}

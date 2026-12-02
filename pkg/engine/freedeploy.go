// Free deploys: deploying a card from a discard pile for free, and looking at the top cards of a deck to deploy some for free and put the rest on the bottom (FR-TRN-003a, FR-MOD-001 §4).

package engine

import (
	"fmt"
	"slices"

	"animus-mundi/pkg/engine/ability"
)

// stepDeployFree puts each card of stepCards, each still in its owner's
// discard pile, onto the battlefield for free under the ability's controller and
// returns how many it deployed (FR-TRN-003a, FR-CST-001). Only a supported Unit
// or Structure card goes. The zone is st.To if it names one (FR-TRN-003a 2),
// else the card's printed zone limited to Reserves and the Main Theater; with
// both printed the controller chooses (chooseZone), Reserves listed first, and
// a timeout takes Reserves (SVY-R43). A card printing neither is skipped. It enters
// through deployCard, so deploy triggers fire and it is not a move (SVY-R1).
func (g *Game) stepDeployFree(r *resolution, st ability.Step) int {
	n := 0
	for _, inst := range g.stepCards(r, st) {
		c := inst.Card
		zones := freeDeployZones(c, st.To)
		if len(zones) == 0 {
			continue
		}
		zone := g.chooseZone(r.it.Controller, "Choose the zone to deploy "+c.Name+" into", zones)
		g.takeCard(inst)
		a := g.deployCard(inst, r.it.Controller, zone)
		if st.Subject == ability.SubjectTarget {
			if r.became == nil {
				r.became = map[int][]*Asset{}
			}
			r.became[st.Target] = append(r.became[st.Target], a)
		}
		n++
	}
	return n
}

// freeDeployZones returns the zones a free deploy of c may enter, in listed
// order (FR-TRN-003a, SVY-R43): nil unless c is a supported Unit or Structure;
// [to] if to names a battlefield zone (FR-TRN-003a 2); else the printed
// Reserves, then the Main Theater, whichever c.DeployZones contains
// (FR-TRN-003a 1).
func freeDeployZones(c *Card, to ability.Zone) []Zone {
	if !c.Deployable() || !c.Supported() {
		return nil
	}
	if zone, ok := battlefieldZone(to); ok {
		return []Zone{zone}
	}
	var zones []Zone
	for _, z := range []Zone{ZoneReserves, ZoneMainTheater} {
		if slices.Contains(c.DeployZones, z) {
			zones = append(zones, z)
		}
	}
	return zones
}

// stepLookTop has the controller look at the top st.Amount cards of their deck
// and answer one hidden partition (DecideLook, Decision.Parts, ADR 0010): each
// card goes to Deploy for free (up to st.UpTo, or exactly one when UpTo is 0
// and a card is eligible, its zone chosen in the same answer) or to the
// bottom of the deck, in the order named (FR-MOD-001 §4, SVY-R41-SVY-R43). A
// card is eligible if it meets st.Filter's card-level criteria and has a free
// deploy zone. It takes every looked card from the deck, then carries out the
// picks part by part in printed order and in answer order: a deploy through
// deployCard, so deploy triggers fire (SVY-R1), a bottom card through
// putCard. It returns how many cards it deployed.
func (g *Game) stepLookTop(r *resolution, st ability.Step) int {
	ctl := r.it.Controller
	p := g.Players[ctl]
	n := min(g.value(r, st.Amount, nil), len(p.Deck))
	if n <= 0 {
		return 0
	}
	looked := slices.Clone(p.Deck[:n])
	eligible := 0
	var opts []Option
	var zones []Zone // each option's deploy zone, beside opts
	for i, inst := range looked {
		if fz := freeDeployZones(inst.Card, st.To); len(fz) > 0 && g.cardMeets(ctl, r.it.Inst, st.Filter, inst) {
			eligible++
			for _, z := range fz {
				opts = append(opts, Option{Label: fmt.Sprintf("Card %d, %s: deploy to %s", i+1, inst.Card.Name, z), Ref: inst.ID, Part: 0})
				zones = append(zones, z)
			}
		}
		opts = append(opts, Option{Label: fmt.Sprintf("Card %d, %s: bottom of your deck", i+1, inst.Card.Name), Ref: inst.ID, Part: 1})
		zones = append(zones, ZoneDeck)
	}
	lo, hi := min(1, eligible), min(1, eligible)
	if st.UpTo > 0 {
		lo, hi = 0, min(st.UpTo, eligible)
	}
	parts := []Part{{Label: "Deploy for free", Min: lo, Max: hi}, {Label: "Bottom of your deck", Min: n - hi, Max: n - lo}}
	d := Decision{Player: ctl, Kind: DecideLook, Prompt: fmt.Sprintf("Look at the top %d cards of your deck", n), Options: opts, Min: n, Max: n, Hidden: true, Parts: parts}
	picks := g.choose(d)
	byID := make(map[int]*Instance, n)
	for _, inst := range looked {
		g.takeCard(inst)
		byID[inst.ID] = inst
	}
	deployed := 0
	for pi := range parts {
		for _, pick := range picks {
			o := opts[pick]
			if o.Part != pi {
				continue
			}
			if pi == 0 {
				g.deployCard(byID[o.Ref], ctl, zones[pick])
				deployed++
			} else {
				g.putCard(byID[o.Ref], ZoneDeck, true)
			}
		}
	}
	return deployed
}

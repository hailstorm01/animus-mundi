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
// card goes to one of st.Look's destinations, deploy for free (its zone chosen
// in the same answer), hand, discard pile or the bottom of the deck in the
// order named (FR-MOD-001 §4, SVY-R41-SVY-R43). The limits are set in printed
// order, so with too few cards the earlier destinations fill first and the last
// part takes the rest (SVY-R60). It takes every looked card from the deck, then
// carries out the picks part by part in printed order and in answer order: a
// deploy through deployCard, so deploy triggers fire (SVY-R1), a hand or
// discard card through putCard (a discard card fires its enter-discard
// triggers, FR-ZON-004), a bottom card through putCard. It returns how many
// cards it deployed, and records the cards it put into the discard pile in
// r.discarded (IfDiscarded).
func (g *Game) stepLookTop(r *resolution, st ability.Step) int {
	ctl := r.it.Controller
	p := g.Players[ctl]
	n := min(g.value(r, st.Amount, nil), len(p.Deck))
	if n <= 0 {
		return 0
	}
	looked := slices.Clone(p.Deck[:n])
	np := len(st.Look)
	// zonesOf[pi][k] is the free deploy zones of looked[k] for part pi, or nil
	// if the part can't take it; a non-deploy part takes any card.
	zonesOf := make([][][]Zone, np)
	parts := make([]Part, np)
	left, sumMax, sumMin := n, 0, 0
	for pi, lp := range st.Look {
		zonesOf[pi] = make([][]Zone, len(looked))
		avail := 0
		for k, inst := range looked {
			switch {
			case lp.To != ability.LookDeploy:
				zonesOf[pi][k] = []Zone{ZoneDeck} // a placeholder: only a deploy reads its zone
			case g.cardMeets(ctl, r.it.Inst, lp.Filter, inst):
				zonesOf[pi][k] = freeDeployZones(inst.Card, ability.ZoneAny)
			}
			if len(zonesOf[pi][k]) > 0 {
				avail++
			}
		}
		label := lookLabels[lp.To]
		if pi == np-1 {
			parts[pi] = Part{Label: label, Min: max(0, n-sumMax), Max: n - sumMin}
			break
		}
		avail = min(avail, left)
		lo, hi := 0, min(lp.UpTo, avail)
		if lp.UpTo == 0 {
			lo, hi = min(1, avail), min(1, avail)
		}
		parts[pi] = Part{Label: label, Min: lo, Max: hi}
		left -= lo
		sumMax += hi
		sumMin += lo
	}
	var opts []Option
	var zones []Zone // each option's deploy zone, beside opts
	for k, inst := range looked {
		for pi, lp := range st.Look {
			if parts[pi].Max == 0 {
				continue
			}
			for _, z := range zonesOf[pi][k] {
				var verb string
				switch lp.To {
				case ability.LookDeploy:
					verb = "deploy to " + fmt.Sprint(z)
				case ability.LookHand:
					verb = "into your hand"
				case ability.LookDiscard:
					verb = "into your discard pile"
				default:
					verb = "bottom of your deck"
				}
				opts = append(opts, Option{Label: fmt.Sprintf("Card %d, %s: %s", k+1, inst.Card.Name, verb), Ref: inst.ID, Part: pi})
				zones = append(zones, z)
			}
		}
	}
	d := Decision{Player: ctl, Kind: DecideLook, Prompt: fmt.Sprintf("Look at the top %d cards of your deck", n), Options: opts, Min: n, Max: n, Hidden: true, Parts: parts}
	picks := g.choose(d)
	byID := make(map[int]*Instance, n)
	for _, inst := range looked {
		g.takeCard(inst)
		byID[inst.ID] = inst
	}
	deployed := 0
	for pi, lp := range st.Look {
		for _, pick := range picks {
			o := opts[pick]
			if o.Part != pi {
				continue
			}
			inst := byID[o.Ref]
			switch lp.To {
			case ability.LookDeploy:
				g.deployCard(inst, ctl, zones[pick])
				deployed++
			case ability.LookHand:
				g.putCard(inst, ZoneHand, false)
			case ability.LookDiscard:
				g.putCard(inst, ZoneDiscard, false)
				r.discarded[r.at] = append(r.discarded[r.at], inst)
			default:
				g.putCard(inst, ZoneDeck, true)
			}
		}
	}
	return deployed
}

// lookLabels names each look destination's part (ability.LookDest).
var lookLabels = map[ability.LookDest]string{
	ability.LookDeploy:  "Deploy for free",
	ability.LookHand:    "Into your hand",
	ability.LookDiscard: "Into your discard pile",
	ability.LookBottom:  "Bottom of your deck",
}

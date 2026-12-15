// Look: looking at the top cards of a deck and partitioning them across destinations in one hidden decision (FR-MOD-001 §4, ADR 0010).

package engine

import (
	"fmt"
	"slices"

	"animus-mundi/pkg/engine/ability"
)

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
		label := lookDests[lp.To].label
		if pi == np-1 {
			parts[pi] = Part{Label: label, Min: max(0, n-sumMax), Max: n - sumMin}
			break
		}
		avail = min(avail, left)
		lo, hi := pickBounds(lp.UpTo, avail)
		lo, hi = min(lo, avail), min(hi, avail)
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
				v := lookDests[lp.To].verb
				if lp.To == ability.LookDeploy {
					v = fmt.Sprintf(v, z)
				}
				opts = append(opts, Option{Label: fmt.Sprintf("Card %d, %s: %s", k+1, inst.Card.Name, v), Ref: inst.ID, Part: pi})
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

// lookDests names each look destination's part label and option verb
// (ability.LookDest). LookDeploy's verb carries a %s for the chosen zone.
var lookDests = map[ability.LookDest]struct{ label, verb string }{
	ability.LookDeploy:  {"Deploy for free", "deploy to %s"},
	ability.LookHand:    {"Into your hand", "into your hand"},
	ability.LookDiscard: {"Into your discard pile", "into your discard pile"},
	ability.LookBottom:  {"Bottom of your deck", "bottom of your deck"},
}

// Free deploys: deploying a card from a discard pile for free (FR-TRN-003a).

package engine

import (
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

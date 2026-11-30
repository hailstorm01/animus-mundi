// Filters: checking assets and cards in discard piles against an ability's filter (FR-TGT-001, FR-ZON-004, FR-KWD-002h).

package engine

import "animus-mundi/pkg/engine/ability"

// kindOf maps a printed card type to its filter kind.
func kindOf(t CardType) ability.Kinds {
	switch t {
	case TypeUnit:
		return ability.KindUnit
	case TypeStructure:
		return ability.KindStructure
	case TypeHeadquarters:
		return ability.KindHeadquarters
	case TypeManeuver:
		return ability.KindManeuver
	}
	return 0
}

// matchesCard reports whether card inst, in a discard pile, meets every
// criterion of the pile filter f for an ability controlled by ctl whose own
// card is src: allegiance by the card's owner, Kinds, Subtypes and Scratch by its
// printed characteristics (FR-ZON-004), Stat by its printed value, Other not
// src. f must be InPile.
func (g *Game) matchesCard(ctl PlayerID, src *Instance, f ability.Filter, inst *Instance) bool {
	return f.InPile() && g.cardMeets(ctl, src, f, inst)
}

// cardMeets reports whether card inst, wherever it is, meets every card-level
// criterion of f: Other (not src), Stat by its printed value, then allegiance
// by the card's owner, Kinds, Subtypes and Scratch by its printed
// characteristics. It reads no zone or readiness criterion. The look at the top cards
// (T-0222) checks a deck card with it.
func (g *Game) cardMeets(ctl PlayerID, src *Instance, f ability.Filter, inst *Instance) bool {
	if f.Other && inst == src {
		return false
	}
	if !g.withinStat(ctl, f, cardStat(f.Stat, inst.Card)) {
		return false
	}
	return matchesPrinted(ctl, f, inst.Owner, inst.Card)
}

// withinStat reports whether v meets f's stat criterion: true when f has none,
// else v is the bound or less. The bound is read now (statBound), so a check at
// resolution sees the bound of that moment (FR-TGT-003).
func (g *Game) withinStat(ctl PlayerID, f ability.Filter, v int) bool {
	return f.Stat == ability.StatNone || v <= g.statBound(ctl, f)
}

// statBound is the bound of f's Stat for an ability controlled by ctl: f.AtMost
// for BoundFixed, else the total printed Requisition yield of the structures ctl
// controls, readied or exhausted, in any zone (units and Headquarters don't count).
func (g *Game) statBound(ctl PlayerID, f ability.Filter) int {
	if f.Bound != ability.BoundRequisitionYield {
		return f.AtMost
	}
	total := 0
	for _, a := range g.Assets() {
		if a.Controller == ctl && a.Printed().Type == TypeStructure {
			total += a.Printed().ReqYield
		}
	}
	return total
}

// cardStat is a card's printed value of s (FR-ZON-004); 0 for StatNone.
func cardStat(s ability.Stat, c *Card) int {
	switch s {
	case ability.StatPower:
		return c.Power
	case ability.StatRequisition:
		return c.ReqCost
	case ability.StatMaxHealth:
		return c.Health
	}
	return 0
}

// assetStat is an asset's effective value of s (Layer 6, FR-TGT-001); 0 for
// StatNone. Maximum Health is Game.MaxHealth, not Current Health. Requisition cost is the cost printed on what the asset is now (a
// face-down unit's is the Scratch Company face's, 0): no layer changes a
// Requisition cost, so printed is effective.
func (g *Game) assetStat(s ability.Stat, a *Asset) int {
	switch s {
	case ability.StatPower:
		return g.Power(a)
	case ability.StatRequisition:
		return a.Printed().ReqCost
	case ability.StatMaxHealth:
		return g.MaxHealth(a)
	}
	return 0
}

// legalTarget reports whether battlefield asset a meets every criterion of f
// for an ability controlled by ctl whose source is asset src. An opponent's
// Ward asset is never legal (FR-KWD-002h).
func (g *Game) legalTarget(ctl PlayerID, src int, lock *LockedZone, f ability.Filter, a *Asset) bool {
	if a.Controller != ctl && g.Keywords(a).Ward {
		return false
	}
	return g.matchesFilterAt(ctl, src, lock, f, a)
}

// matchesPrinted is the card-level part of a filter, shared by assets and
// cards in piles: Allegiance by side, the player the entity belongs to (relative
// to ctl), then Kinds, Subtypes and Scratch by the card's printed characteristics.
func matchesPrinted(ctl PlayerID, f ability.Filter, side PlayerID, c *Card) bool {
	switch f.Allegiance {
	case ability.AllegianceAllied:
		if side != ctl {
			return false
		}
	case ability.AllegianceOpposing:
		if side == ctl {
			return false
		}
	}
	if f.Kinds != 0 && f.Kinds&kindOf(c.Type) == 0 {
		return false
	}
	if len(f.Subtypes) > 0 {
		found := false
		for _, st := range f.Subtypes {
			if c.HasSubtype(st) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	switch f.Scratch {
	case ability.ScratchOnly:
		return c.IsScratchCompany()
	case ability.ScratchExcluded:
		return !c.IsScratchCompany()
	}
	return true
}

// inLocked reports whether a is in the zone lock names: for Reserves or the
// Headquarters Zone also that zone's owner's, not the shared Main Theater's
// (FR-ZON-001). A nil lock holds for nothing.
func inLocked(a *Asset, lock *LockedZone) bool {
	if lock == nil || a.Zone != lock.Zone {
		return false
	}
	return lock.Zone == ZoneMainTheater || a.Controller == lock.Player
}

// matchesFromSource reports whether battlefield asset a meets f, the filter of
// a printed continuous ability of asset src: judged against src's current
// controller, and a ZoneRef criterion against src's current zone (SVY-R44).
// Auras and replacements both read their filters through it.
func (g *Game) matchesFromSource(src *Asset, f ability.Filter, a *Asset) bool {
	return g.matchesFilterAt(src.Controller, src.ID, zoneLock(src), f, a)
}

// matchesFilterAt reports whether battlefield asset a meets every criterion of f
// (allegiance relative to ctl, kinds, subtypes, Scratch, Other: not the source asset
// src, Stat: its effective value, Zone: currently in that battlefield zone, Readiness: its current state, ZoneRef: in lock's zone, never the source's current one). Targeting adds Ward on top (legalTarget); an untargeted "all" step uses
// this alone. Costs and watching triggers have no stack item and pass a nil
// lock; a continuous ability reads its filter through matchesFromSource.
func (g *Game) matchesFilterAt(ctl PlayerID, src int, lock *LockedZone, f ability.Filter, a *Asset) bool {
	if f.Other && a.ID == src {
		return false
	}
	if f.ZoneRef != ability.ZoneRefNone && !inLocked(a, lock) {
		return false
	}
	if f.InPile() || !zoneMatches(a.Zone, f.Zone) {
		return false
	}
	if !readinessMatches(f.Readiness, a) {
		return false
	}
	if !g.withinStat(ctl, f, g.assetStat(f.Stat, a)) {
		return false
	}
	return matchesPrinted(ctl, f, a.Controller, a.Printed())
}

// readinessMatches reports whether asset a is in the state r requires: any
// state for ReadinessAny.
func readinessMatches(r ability.Readiness, a *Asset) bool {
	switch r {
	case ability.ReadinessReadied:
		return !a.Exhausted
	case ability.ReadinessExhausted:
		return a.Exhausted
	}
	return true
}

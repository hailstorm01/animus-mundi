package cardtests

// Helpers that only card tests use and that name a card, so they cannot go to enginetest (ADR 0011).

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
)

const shambler = "Animoceps Shambler"

// putShambler puts a Readied real Animoceps Shambler for p into zone z with
// the given damage. It sets state and asserts nothing.
func putShambler(s *Scene, p PlayerID, z Zone, damage int) *Asset {
	a := s.Put(p, z, s.Card(shambler))
	a.Damage = damage
	return a
}

const (
	rager    = "Animoceps Rager"
	watchman = "Eternal Watchman"
)

func deploySappers(s *Scene) *Card { return DeployPath(s, "Chainbreaker Sappers", 2) }

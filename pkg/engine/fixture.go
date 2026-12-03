package engine

import "animus-mundi/pkg/engine/internal/access"

// A Fixture puts a match into a state without the rules: it is the setup
// handle that tests use, in place of the unexported kernel functions. Only
// packages under pkg/engine/ can open one, because Game.Fixture takes an
// access.Key. No rule step (resolve, flush, sweep, choose, deal damage,
// deploy, attack, draw, exhaust) goes on it. Each method reaches one kernel
// function or field and adds no rule (ADR 0011).
type Fixture struct {
	g *Game
}

// Fixture opens the setup handle for g. The access.Key keeps callers outside
// pkg/engine from opening it (ADR 0011).
func (g *Game) Fixture(access.Key) *Fixture {
	return &Fixture{g: g}
}

// NewID returns the next ID from the game's one counter (Game.newID).
func (f *Fixture) NewID() int {
	return f.g.newID()
}

// Place puts a onto the battlefield zone under its controller
// (Game.placeOnBattlefield).
func (f *Fixture) Place(a *Asset, zone Zone) {
	f.g.placeOnBattlefield(a, zone)
}

// Remove detaches a from whichever battlefield zone holds it
// (Game.removeFromBattlefield).
func (f *Fixture) Remove(a *Asset) {
	f.g.removeFromBattlefield(a)
}

// Move moves a from its battlefield zone to the battlefield zone to
// (Game.moveOnBattlefield). It fires the asset's moved triggers.
func (f *Fixture) Move(a *Asset, to Zone) {
	f.g.moveOnBattlefield(a, to)
}

// TakeCard removes inst from whichever of its owner's piles holds it, and
// reports whether one did (Game.takeCard).
func (f *Fixture) TakeCard(inst *Instance) bool {
	return f.g.takeCard(inst)
}

// PutCard puts inst into its owner's pile to; bottom picks the deck's bottom
// (Game.putCard). Putting into ZoneDiscard fires enters-discard triggers.
func (f *Fixture) PutCard(inst *Instance, to Zone, bottom bool) {
	f.g.putCard(inst, to, bottom)
}

// Chooser returns seat p's current chooser (Game.choosers).
func (f *Fixture) Chooser(p PlayerID) Chooser {
	return f.g.choosers[p]
}

// SetChooser sets seat p's chooser (Game.choosers).
func (f *Fixture) SetChooser(p PlayerID, c Chooser) {
	f.g.choosers[p] = c
}

// SetObserver sets the game's observer (Game.obs).
func (f *Fixture) SetObserver(o Observer) {
	f.g.obs = o
}

package engine

import "animus-mundi/pkg/engine/ability"

// This file exposes to package engine_test the unexported kernel declarations
// that white-box tests call, and nothing else (ADR 0011). Like Fixture, it is an
// access gate, so ADR 0007's ban on forwarding wrappers and aliases does not
// apply to it. Each declaration's body is one statement that reaches the kernel
// declaration its comment names.

// AskFor reaches Game.askFor.
func (g *Game) AskFor(c *Card) (restore func()) {
	return g.askFor(c)
}

// Asking reaches Game.asking.
func (g *Game) Asking() *Card {
	return g.asking
}

// Check reaches Game.check.
func (g *Game) Check(a Action) error {
	return g.check(a)
}

// Choose reaches Game.choose.
func (g *Game) Choose(d Decision) []int {
	return g.choose(d)
}

// Cornered reaches Game.cornered.
func (g *Game) Cornered(p PlayerID) bool {
	return g.cornered(p)
}

// DealDamage reaches Game.dealDamage.
func (g *Game) DealDamage(source, target *Asset, raw int, combat bool) DamageResult {
	return g.dealDamage(source, target, raw, combat)
}

// DeathSweep reaches Game.deathSweep.
func (g *Game) DeathSweep() {
	g.deathSweep()
}

// DeclareAttack reaches Game.declareAttack.
func (g *Game) DeclareAttack(a Action) {
	g.declareAttack(a)
}

// DeployCard reaches Game.deployCard.
func (g *Game) DeployCard(inst *Instance, controller PlayerID, zone Zone) *Asset {
	return g.deployCard(inst, controller, zone)
}

// Draw reaches Game.draw.
func (g *Game) Draw(pid PlayerID, n int) {
	g.draw(pid, n)
}

// EffectiveState reaches Game.effectiveState.
func (g *Game) EffectiveState(a *Asset) EffectiveState {
	return g.effectiveState(a)
}

// EmitAction reaches Game.emitAction.
func (g *Game) EmitAction(a Action) {
	g.emitAction(a)
}

// Exhaust reaches Game.exhaust.
func (g *Game) Exhaust(a *Asset) {
	g.exhaust(a)
}

// FireHook reaches Game.fireHook.
func (g *Game) FireHook(src triggerSource, hook ability.Hook, watched, victim *Asset) []pendingTrigger {
	return g.fireHook(src, hook, watched, victim)
}

// FlushTriggers reaches Game.flushTriggers.
func (g *Game) FlushTriggers() {
	g.flushTriggers()
}

// LeaveBattlefield reaches Game.leaveBattlefield.
func (g *Game) LeaveBattlefield(a *Asset, eff EffectiveState) {
	g.leaveBattlefield(a, eff)
}

// MoveOnBattlefield reaches Game.moveOnBattlefield.
func (g *Game) MoveOnBattlefield(a *Asset, to Zone) {
	g.moveOnBattlefield(a, to)
}

// Push reaches Game.push.
func (g *Game) Push(item *StackItem) {
	g.push(item)
}

// ResolveStack reaches Game.resolveStack.
func (g *Game) ResolveStack() {
	g.resolveStack()
}

// RunStep reaches Game.runStep.
func (g *Game) RunStep(r *resolution, st ability.Step) int {
	return g.runStep(r, st)
}

// AssetSource reaches assetSource.
func AssetSource(a *Asset) triggerSource {
	return assetSource(a)
}

// LoadCardsWithDefs reaches loadCards, which LoadCards wraps with the shipped
// definitions.
func LoadCardsWithDefs(dir string, defs map[string]*ability.Def) (map[string]*Card, error) {
	return loadCards(dir, defs)
}

// NewResolution builds a resolution of it with cards (the resolution struct).
func NewResolution(it *StackItem, cards [][]*Instance) *resolution {
	return &resolution{it: it, cards: cards}
}

// ScratchFaceCard returns the kernel's scratchFace card itself, not the copy
// ScratchFace returns.
func ScratchFaceCard() *Card {
	return scratchFace
}

// SheetErrors is the type of a card sheet's error list (sheetErrors); a test
// function's result type names it.
type SheetErrors = sheetErrors

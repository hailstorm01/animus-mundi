---
id: T-0337
title: "Frostfire Breath: 2 damage to a chosen exhausted non-Scratch unit; if it is killed this way, draw a card (wave B card, flash)"
kind: card
tier: flash
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0337-frostfire-breath
depends_on: [T-0333, T-0336]
claims: [card:Frostfire Breath]
cards: [Frostfire Breath]
requirements: [FR-LAY-002, FR-TGT-001, FR-TGT-003, FR-MNV-001, FR-REP-004]
---

## Goal
*Frostfire Breath* (Concordia Maneuver, 0 Requisition / 2 Tactics, three copies in `data/decks/concordia-starter.txt`): *"Deal 2 damage to chosen exhausted non-Scratch unit. If the chosen unit is killed this way, draw a card."* It only combines shapes that are `done` once T-0336 merges: one exactly-one slot whose filter is a unit of either player (no allegiance is printed, `SVY-R57`), `ScratchExcluded` and T-0333's `ReadinessExhausted`; a damage step on it; and a draw of one with T-0336's `IfKilled`. Its *"the chosen unit"* is its one target (`SVY-R35`, FRD 01 line 432). It leaves `cards.NotYetExecutable`.

Covers (to be written in full against the code of the day before it leaves `queued`):
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), between *Echoing Nightmare* and *Growing Legion*: `Text` `[]string{"Deal 2 damage to chosen exhausted non-Scratch unit. If the chosen unit is killed this way, draw a card."}`; `Effect.Targets` one slot `{Filter: ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchExcluded, Readiness: ability.ReadinessExhausted}}`; `Effect.Steps` `{Op: ability.OpDealDamage, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0}` then `{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}`. The lead's T-0336 probe used exactly this definition.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Card tests (`cards_concordia_maneuvers_test.go`): an Exhausted non-Scratch unit of either player may be chosen, and a Readied unit, a Scratch Company, a structure and a Headquarters are not offered; with no legal unit it can't be enacted (`SVY-R29`); lethal damage draws a card and the unit is destroyed after resolution; a unit that survives (more Health, or Armor absorbing) draws nothing; a target readied or gone before resolution is skipped, nothing is drawn, and the card still goes to the discard pile (`FR-TGT-003`); a lethal hit on a unit an allied redirector protects draws nothing (`FR-REP-004` Stage 1, only if a redirecting card is in the card pool, *Animoceps Spore Cloud*); it costs R0 T2.

## Log
- 2026-11-28 lead-architect (wave B run, session 11): Queued with T-0336, split off from it (D2.4) by the size rule (the shape and the card together touch six non-test files) and by tier: the gate is `sonnet` and needs rules tests, the card is `flash` and only combines it with T-0333's readiness filter. The next wave B task after T-0336.

---
id: T-0349
title: "A move's destination chosen on placement with the target, Reserves or the Main Theater, a timeout takes Reserves (wave C shape G14, sonnet)"
kind: shape
tier: sonnet
wave: C
status: queued
branch: m3/autoloop-wave-c/T-0349-chosen-move-destination
depends_on: [T-0348]
claims: [shape:Step.ChooseTo (an OpMoveZone whose destination is chosen on placement, SVY-R62), func:engine.chooseDestinations]
cards: []
requirements: [FR-ZON-002, FR-TGT-001, FR-MOD-001]
---

## Goal
Survey §3 G14 (line 68), directive #187 (1), `SVY-R62` (FRD 01 line 431, and line 460 for the timeout): *"the Main Theater or Reserves"* is chosen on placement with the target, both zones are always offered, a timeout takes Reserves, and choosing the zone the unit is already in moves nothing and logs no move. First card: *Sandstorm Lightbringer* (*"Exhaust: Move chosen allied unit to the Main Theater or Reserves."*), whose definition stays in its card task, as *Piston Fist Prototype*'s did after G12 (T-0345), to keep `Allowed Files` at four non-test files.

Covers (written in full against the code of the day before it leaves `queued`; the lead's plan at session 8, `autoloop/m3-wave-c` f0dcb85f):
- `pkg/engine/ability/ability.go`: `Step.ChooseTo bool`: `OpMoveZone` only, with `To` `ZoneAny`; the destination is chosen on placement, after the targets, between the controller's Reserves and Main Theater, both always offered and Reserves listed first (`SVY-R62`). `OpMoveZone`'s and `To`'s comments say so. LoadCards rejects it anywhere else.
- `pkg/engine/placement.go`: `chooseOnPlacement` asks modes, then targets, then `chooseDestinations(pl, e)`, which asks T-0348's `chooseZone` once per `ChooseTo` step, in step order, and returns `e` with a new `Steps` slice in which each such step's `To` is the chosen zone. A definition's `Steps` is never written to (as `shiftSlots` says), and an effect with no `ChooseTo` step comes back unchanged, so every sim log is byte-identical. Both placement paths (`declare` and `placeTrigger`) already go through `chooseOnPlacement`, so neither changes, and `stepMoveZone` reads `To` as today: a unit already there doesn't move and logs nothing.
- `pkg/engine/cardload.go`: `checkStepReads` rejects `ChooseTo` off `OpMoveZone`, or with `To` set.
- `pkg/engine/doc.go`: the `DecideZone` mention (line 39) gains a move's destination (`SVY-R62`).
- Tests (`rules-test-author`, a new `pkg/engine/move_destination_test.go`, synthetic cards): the zone is asked on placement, after the target, with both zones offered in the order Reserves, Main Theater, even when the target is already in one of them; choosing the Main Theater moves a unit from Reserves, and Reserves a unit from the Main Theater; choosing the unit's own zone moves nothing, logs no `EventMove` and fires no `HookMoves`; a timeout takes Reserves (`FR-MOD-001` §6, `SVY-R62`); the zone chosen on placement holds at resolution; a second activation asks again (the definition is not written to); LoadCards rejects `ChooseTo` on another op and with `To` set.

## Log
- 2026-11-30 lead-architect (wave C run, session 8): Queued with T-0348 (D2.4), in T-0348's commit. Applies #187 (1), the last part of #187 left. Written in full when T-0348 is `done`.

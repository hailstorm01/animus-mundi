---
id: T-0330
title: "OpReady: a step readies each Subject asset that is Exhausted (Regroup, `FR-KWD-002n`), with a ready event (wave B shape G4, sonnet)"
kind: shape
tier: sonnet
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0330-ready-step
depends_on: [T-0329]
claims: [shape:OpReady (a step that readies each Subject asset that is Exhausted through ready; a Readied one may be chosen, stays Readied and doesn't count, SVY-R57; works with SubjectTarget, SubjectAll and SubjectSelf), event:EventReady]
cards: []
requirements: [FR-KWD-002n, FR-TGT-001]
---

## Goal
A step can say "Regroup" (survey §3 G4, `FR-KWD-002n`): `OpReady` readies each asset the step acts on that is Exhausted, through T-0329's `ready`, logs one `ready` event per asset readied, and returns how many it readied (so `IfDone` reads it). A Readied asset may be chosen, stays Readied, logs nothing and doesn't count (`SVY-R57`). The step takes no readiness filter (board directive #186 (1)).

Written against the code of the day before it leaves `queued` (D2.4): Inputs, Shape, Tests and Allowed Files.

## Covers
- `pkg/engine/ability/ability.go`: `OpReady` after `OpGainControl`.
- `pkg/engine/effects.go`: `runStep` dispatches it to `stepReady`, which calls `g.ready` for each of `g.stepAssets(r, st)`.
- `pkg/engine/events.go`: `EventReady = "ready"`; `TestEventKinds_ValuesAreTheSchema` gains it (a named edit in the `test(T-0330)` commit). The lead adds the ADR 0005 addendum when it writes the task in full.
- `pkg/engine/doc.go`: the ops list gains `OpReady`, and "Regroup N" leaves the "Not built yet" list.
- Directive #186 (1) and the first test of (2): `TestFR_KWD_002n_ReadiedAssetMayBeChosenAndStaysReadied`. The *Armored Charge* card test of (2) is T-0331's. (3) is the *All-Out War* task's and (4) the *Tempest Runner* task's.
- Not this task: the readiness criterion on `Filter` (G5, *Visionary's Insight*, *Frostfire Breath*), and any card.

## Log
- 2026-11-27 lead-architect (wave B run, session 4): Queued with T-0329, split off under the D2 size rule. It is the first wave B shape task, so #186 (`open: before the first wave B shape task`) is applied in it, as its parts say.

---
id: T-0340
title: "All-Out War: discard your hand, then a chosen allied asset gets +X power, Scratch X, and Regroup every allied Scratch Company in Reserves (wave B card, flash)"
kind: card
tier: flash
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0340-all-out-war
depends_on: [T-0338, T-0339]
claims: [card:All-Out War]
cards: [All-Out War]
requirements: [FR-MOD-001, FR-LAY-001, FR-LAY-003, FR-KWD-002m, FR-KWD-002n, FR-ZON-005, FR-TGT-003, FR-MNV-001]
---

## Goal
*All-Out War* (Soulless Maneuver, 3 Requisition / 3 Tactics, `data/cards/maneuvers-soulless.csv` line 10): *"Discard your hand. Then: - Chosen allied asset gets +X power until end of turn, where X is the number of cards discarded this way. - Scratch X. - Regroup all Scratch Company units in your Reserves."* It only combines shapes that are `done`: T-0338's `ValueSourceHandSize` discard and `ValueSourceDone` values, `OpModifyStat` on one exactly-one allied slot (any asset kind), `OpScratch`, and T-0330's `OpReady` over `SubjectAll` allied Scratch Company units in Reserves, which then finds the new Scratch Companies itself (survey G8). It leaves `cards.NotYetExecutable`. Directive #186 (3) is applied here: *All-Out War* adds power, a Layer 5 modifier (`SVY-R58`).

Covers (written in full against the code of the day before it leaves `queued`):
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), with its four text lines. The lead's probe (T-0338's Log) used: one slot `{Filter: ability.Filter{Allegiance: ability.AllegianceAllied}}`; steps `{Op: OpDiscard, Amount: {From: ValueSourceHandSize}}`, `{Op: OpModifyStat, Amount: {From: ValueSourceDone, Back: 1}, Subject: SubjectTarget, Target: 0}`, `{Op: OpScratch, Amount: {From: ValueSourceDone, Back: 2}}`, `{Op: OpReady, Subject: SubjectAll, Filter: {Allegiance: Allied, Kinds: KindUnit, Scratch: ScratchOnly, Zone: ZoneReserves}}`.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Card tests in a new `pkg/engine/cards_soulless_all_out_war_test.go`, among them: X adds to the chosen asset's power and expires at end of turn (#186 (3), `SVY-R58`); an empty hand gives +0, scratches nothing and still regroups Scratch Companies already in Reserves; the new Scratch Companies end Readied, and those in the Main Theater stay Exhausted; a chosen target gone by resolution skips only the power clause (survey §6 row: "Only the targeted clause can fizzle"); a Headquarters may be chosen; no hand question is asked.
- Gates: `go tool task check`, `go tool task sim`, `go tool task sim-matrix`.

## Log
- 2026-11-28 lead-architect (wave B run, session 13): Queued with T-0338 (D2.4). Written in full after T-0338 and T-0339 are `done`.

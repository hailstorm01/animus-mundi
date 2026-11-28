---
id: T-0334
title: "Visionary's Insight: regroup up to one chosen exhausted allied asset (wave B card, flash)"
kind: card
tier: flash
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0334-visionarys-insight
depends_on: [T-0330, T-0333]
claims: [card:Visionary's Insight]
cards: [Visionary's Insight]
requirements: [FR-KWD-002n, FR-TGT-001, FR-TGT-003, FR-MNV-001, FR-MOD-001]
---

## Goal
*Visionary's Insight* (Soulless Maneuver, 1 Requisition / 1 Tactics, two copies in `data/decks/soulless-starter.txt`): *"Regroup up to one chosen exhausted allied asset."* It only combines shapes that are `done` once T-0333 merges: one "up to one" slot (`Target.UpTo` 1, `SVY-R11`) whose filter is allied with T-0333's `ReadinessExhausted` and no kind (an asset: a unit, a structure or a Headquarters, `FR-TGT-001`), and T-0330's `OpReady` on it. Unlike *Armored Charge* and *Tempest Runner*, its text prints "exhausted", so a Readied asset is not offered (`FR-KWD-002n` line 654). Being an "up to" slot, it never stops the enact (`SVY-R29`). It leaves `cards.NotYetExecutable`.

Covers (to be written in full against the code of the day before it leaves `queued`):
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), after *Visionary's Eye*: `Text` `[]string{"Regroup up to one chosen exhausted allied asset."}`; `Effect.Targets` one slot `{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessExhausted}, UpTo: 1}`; `Effect.Steps` one `{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}`. The lead's T-0333 probe used exactly this definition.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Card tests (new file or the Soulless Maneuvers test file): an Exhausted allied unit, structure, Scratch Company or Headquarters may be chosen and ends Readied; a Readied asset and an opposing asset are not offered; choosing none is allowed and readies nothing; with no Exhausted allied asset it can still be enacted (`SVY-R29`) and does nothing; a target readied before resolution is skipped (`FR-TGT-003`) and the card still goes to the discard pile; a timeout takes no asset or the first option, as `FR-MOD-001` §6 says for an "up to" slot (check against the existing up-to timeout tests); it costs R1 T1.

## Log
- 2026-11-28 lead-architect (wave B run, session 8): Queued with T-0333, split off from it (D2.4) by tier and test author: the shape is `sonnet` and needs the rules tests of a new criterion, the card is `flash` and only combines it with `OpReady`, as T-0330 and T-0331 were split. The next wave B task after T-0333.

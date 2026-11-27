---
id: T-0331
title: "Armored Charge: regroup chosen allied Mechanized unit, it heals 5 and gains 2 armor (wave B card, flash)"
kind: card
tier: flash
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0331-armored-charge
depends_on: [T-0330]
claims: []
cards: [Armored Charge]
requirements: [FR-KWD-002n, FR-KWD-002d, FR-LAY-002, FR-TGT-001]
---

## Goal
*Armored Charge* (Soulless Maneuver, 0 Requisition / 3 Tactics: "Regroup chosen allied Mechanized unit. It heals 5 and gains 2 armor.") executes: one target slot (allied Mechanized unit, no readiness criterion, `SVY-R57`) and three steps on it, `OpReady`, `OpHeal` 5 and `OpAddArmor` 2. It leaves `cards.NotYetExecutable`.

Written against the code of the day before it leaves `queued` (D2.4): Inputs, Tests and Allowed Files.

## Covers
- `pkg/engine/cards/soulless.go`: the definition. `pkg/engine/cards/cards.go`: the name leaves `NotYetExecutable`.
- Directive #186 (2), its card half: an *Armored Charge* card test on a Readied unit, which may be chosen, stays Readied, and still heals 5 and gains 2 armor.
- Survey §6 row (`docs/design/survey/m3_full_catalog_ability_survey.md:181`): G4, `SVY-R57`.

## Log
- 2026-11-27 lead-architect (wave B run, session 4): Queued with T-0329 and T-0330, as the first card of G4 (it needs no shape but G4: heal, armor and the Mechanized subtype filter exist).

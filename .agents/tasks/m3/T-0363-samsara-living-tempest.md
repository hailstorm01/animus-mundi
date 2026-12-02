---
id: T-0363
title: "Samsara, Living Tempest: whenever it attacks, look at the top 2, one into your hand and the other into your discard pile; a maneuver discarded deals 2 to the chosen asset (FR-TGT-001, SVY-R60, directive #188 (2); wave D card, flash)"
kind: card
tier: flash
wave: D
status: queued
branch: m3/autoloop-wave-d/T-0363-samsara-living-tempest
depends_on: [T-0362]
claims: [card:Samsara, Living Tempest]
cards: [Samsara, Living Tempest]
requirements: [FR-TGT-001, FR-MOD-001, FR-ZON-004, FR-CBT-002, FR-TRN-003]
---

## Goal
*Samsara, Living Tempest* (Concordia unit, Elemental, Tempest, R6 T0, 6/7, Main Theater only, yields 0/2, Mythic, 1 copy in `data/decks/concordia-starter.txt`) executes: *"Whenever this unit attacks, look at the top 2 cards of your deck. Put one into your hand and the other into your discard pile. If the card put into your discard pile this way was a maneuver card, deal 2 damage to chosen asset."* It combines shapes that are `done` once T-0362 merges: a `HookAttacks` trigger with one target slot matching any asset, chosen on placement (`FR-TGT-001` line 417), whose steps are T-0359's look (`Step.Look` parts *into your hand*, exactly one, and *into your discard pile*, the rest) and a 2-damage step on the slot gated by T-0362's `IfDiscarded` (`&ability.Filter{Kinds: ability.KindManeuver}`). No kernel change. It leaves `cards.NotYetExecutable`.

It also applies directive #188 (2), the *Samsara* half (`SVY-R60`): with one card left in the deck, it goes into hand, the look is still asked, and *Samsara* deals no damage.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), between *Leyline Regrowth* and *Sandstorm Lightbringer*.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- `pkg/engine/doc.go`'s step-gate sentence (lines 49-53) gains T-0362's gate, after the `IfKilled` clause: "and a step with IfDiscarded runs only if the look before it put a matching card into the discard pile ("if the card put into your discard pile this way was a maneuver card", FR-MOD-001 §4)", keeping the sentence's form (split off T-0362 under D2.4's file limit).

Before it leaves `queued`, the lead writes its Inputs, Tests (from the CSV text: deploy as 6/7 to the Main Theater only; an attack asks the target on placement, then the look; a discarded maneuver deals 2 to the chosen asset, a discarded unit none; a timeout puts the top card into hand; #188 (2): one card left goes into hand and no damage; an empty deck asks no look and deals none; the discarded card's enter-discard triggers fire, `FR-ZON-004`) and Allowed Files (`concordia.go`, `cards.go`, `doc.go`, and the test file `pkg/engine/cards_concordia_samsara_test.go`) against the code of the day.

## Log
- 2026-12-02 lead-architect (wave D run, session 6): Split off T-0362 (D2.4): the shape's four files leave no room for the card's two or `doc.go`'s gate sentence. Holds #188 (2)'s *Samsara* half. The lead's probe of T-0362 included this definition (`Targets: [{Filter: {}}]`, steps: the look at 2 with parts `{To: LookHand}`, `{To: LookDiscard}`, then `{Op: OpDealDamage, Amount: {N: 2}, Subject: SubjectTarget, Target: 0, IfDiscarded: &Filter{Kinds: KindManeuver}}`) and passed `check`, `sim` and `sim-matrix`.

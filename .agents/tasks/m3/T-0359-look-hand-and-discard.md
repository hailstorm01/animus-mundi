---
id: T-0359
title: "A look puts cards into hand or the discard pile, its parts' limits set in printed order (SVY-R60); Hourglass Diviner (wave D shape G15, sonnet)"
kind: shape
tier: sonnet
wave: D
status: queued
branch: m3/autoloop-wave-d/T-0359-look-hand-and-discard
depends_on: [T-0358]
claims: [shape:look destinations (a look step lists its parts in printed order: deploy for free, hand, discard pile, bottom of your deck, the last taking the rest), shape:look limits in printed order (SVY-R60, directive #188 (1))]
cards: [Hourglass Diviner]
requirements: [FR-MOD-001, FR-ZON-004]
---

## Goal
A look at the top cards can put cards into its controller's hand or discard pile as well as deploy them or put them on the bottom (survey §3 G15: *"Partition destinations: hand, discard pile, bottom"*), through T-0358's partitioned `DecideLook` ([ADR 0010](../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md)). A look step lists its destinations in printed order, the last taking the rest, and the kernel sets each part's limits in printed order, so with too few cards the earlier destinations fill first (`SVY-R60`, directive #188 (1)). The first card is *Hourglass Diviner*: *"When this unit deploys, look at the top 2 cards of your deck. Put one into your hand and the other on the bottom of your deck."*

Covers (written in full against the code of the day before it leaves `queued`):
- `ability.Step` gains the look's destinations (a hand and a discard destination beside the deploy and the bottom ones); `LoadCards` rejects a look whose destinations don't end with one that takes the rest. *Devilhorn Scouting Party*'s definition moves to it if the representation replaces `UpTo` and `Filter` for the deploy part (no second way to write a look, D2.0).
- `stepLookTop` builds the parts from the step and puts hand cards into the controller's hand and discard cards into their owner's discard pile (an enter-discard event, `FR-ZON-004`).
- Directive #188 (1) and (2), the *Hourglass Diviner* half: a look with one card left puts it into hand, and it is still asked (`TestFR_MOD_001_LookTopIsHiddenSoNoFastPath` still applies); a timeout puts the top card into hand (`SVY-R41`).
- *Hourglass Diviner*'s definition in `pkg/engine/cards/concordia.go`, and its row off `cards.NotYetExecutable`.

Not this task: *Samsara, Living Tempest* (its gate on the discarded card, with its target locked on placement) and *Light of the World Soul* (`SVY-R61`, directive #188 (3)), their own tasks; `cardtown play`'s partition hint, T-0360.

## Log
- 2026-12-02 lead-architect (wave D run, session 3): Queued by T-0358's plan (D2.4): the hand and discard destinations, `SVY-R60`'s limits and the first card that needs them. Inputs, Tests and Allowed Files are written against the code of the day once T-0358 is `done`.

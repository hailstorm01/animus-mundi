---
id: T-0347
title: "A timed-out discard X choice discards nothing (wave C shape G13, part 2, sonnet)"
kind: shape
tier: sonnet
wave: C
status: queued
branch: m3/autoloop-wave-c/T-0347-discard-x-timeout
depends_on: [T-0346]
claims: [shape:the discard X hand choice's timeout (FR-MOD-001 §6, SVY-R14, SVY-R63)]
cards: []
requirements: [FR-MOD-001, FR-TGT-001]
---

## Goal
The second half of survey §3 G13, split off T-0346 (D2.4). When a discard X (T-0346's `discardX`: an `OpDiscard` whose next step has `IfDone`) asks its player which N cards to discard and the player times out, nothing is discarded, so Y does nothing (`FR-MOD-001` §6, FRD 01 line 463: *"The selection for X in "you may X. If you do, Y" is optional and also selects none, so X is not carried out (`SVY-R14`)"*; directive #187 (4): *"A timed-out discard choice discards nothing"*). Today the choice is a `DecideHand`, whose fallback discards the cards most recently added to the hand (`handPicks`, `SVY-R16`), which stays the rule for every discard that is no X (*Dolus Refiner*, Discard costs).

Covers (write the Inputs, Shape, Tests and Allowed Files against the code of the day before it leaves `queued`):
- The discard X's hand decision falls back to no picks on a timeout or an invalid answer; an answered choice is still exactly N cards, and a hand of exactly N is still picked without asking (T-0346, `FR-MOD-001` §1).
- Every other hand decision keeps its fallback (`TestFR_MOD_001_DiscardTimeoutDiscardsTheCardMostRecentlyAdded` and the discard-cost timeout tests unchanged).
- Tests: a "you may discard 2. If you do, Scratch 1" trigger with three cards in hand, accepted, whose hand choice times out: no card is discarded and player 0 Scratches 0; an invalid answer does the same; a mandatory discard 2 from three cards that times out still discards the two most recently added.
- Likely files: `pkg/engine/choice.go` (how a decision says its timeout picks none), `pkg/engine/zones.go` (`chooseHandCards` builds it), `pkg/engine/effects.go` (`stepDiscard` asks for it on a discard X), and `pkg/engine/costs.go` only if a signature it calls changes (a reference update, ADR 0007).

## Log
- 2026-11-30 lead-architect (wave C run, session 6): Queued with T-0346 (D2.4), in T-0346's commit. Written in full when T-0346 is `done`.

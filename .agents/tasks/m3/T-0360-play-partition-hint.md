---
id: T-0360
title: "cardtown play says what a partition answer is: one option per card, the bottom in the order named (ADR 0010, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: queued
branch: m3/autoloop-wave-d.2/T-0360-play-partition-hint
depends_on: [T-0358]
claims: [harness:terminalChooser partition prompt]
cards: []
requirements: [FR-MOD-001]
---

## Goal
`cardtown play`'s terminal chooser handles a partitioned decision (`Decision.Parts`, [ADR 0010](../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md), T-0358) with its existing multi-pick prompt, which says only *"Choose 3-3 options"* and, on a wrong answer, *"pick 3 to 3 option(s), no repeats"*. The stakeholder plays the Concordia deck at the playtest checkpoint (design note Deliverable 5), and *Hourglass Diviner*, *Samsara* and *Light of the World Soul* all ask one.

Covers (Acceptance Cases written against the code of the day before it leaves `queued`):
- For a partition, the chooser prints each part's label and limits, and asks for one option per card, saying that cards put on the bottom go in the order named, the first ending highest.
- A wrong partition answer names what is wrong (a card named twice or left out, or a part over or under its limits) and asks again; `Decision.Valid` stays the one check.
- A decision without parts prints exactly what it does today (`play_test.go` and `play_distinct_test.go` unchanged).

## Log
- 2026-12-02 lead-architect (wave D run, session 3): Queued by T-0358's plan (D2.4). Acceptance Cases and Allowed Files (`cmd/cardtown/play_input.go` and its test) are written against the code of the day once T-0358 is `done`.
- 2026-12-16 lead-architect: Moved to wave D.2 (design note Deliverable 5c), after directives #216 to #223, which block it. Still `queued`.

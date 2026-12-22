---
id: T-0360
title: "cardtown play says what a partition answer is: one option per card, the bottom in the order named (ADR 0010, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0360-play-partition-hint
depends_on: [T-0358]
claims: [harness:terminalChooser partition prompt]
cards: []
requirements: [FR-MOD-001]
---

## Goal
`cardtown play`'s terminal chooser handles a partitioned decision (`Decision.Parts`, [ADR 0010](../../../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md), T-0358) with its existing multi-pick prompt, which says only *"Choose 3-3 options"* and, on a wrong answer, *"pick 3 to 3 option(s), no repeats"*. The stakeholder plays the Concordia deck at the playtest checkpoint (design note Deliverable 5), and *Hourglass Diviner*, *Samsara* and *Light of the World Soul* all ask one. When this is done, the prompt says where cards may go, how many each place takes and what the order means, and a wrong answer is told what is wrong with it.

## Inputs
- `cmd/cardtown/play_input.go`: `terminalChooser` (line 44) and `shownOptions` (line 143).
- `pkg/engine/choice.go`: `Option`, `Part`, `Decision.Parts` and `Decision.Valid` (lines 30-125). Read only.
- ADR 0010, Decision section (parts, options, answers).
- `cmd/cardtown/play_distinct_test.go`: the table style to follow (whole output compared).

## Acceptance Cases
All in one new file, `cmd/cardtown/play_partition_test.go`, as one table test, `TestPlay_ChooserExplainsAPartition`. Each case runs `terminalChooser` on a scripted input and compares the returned picks and the **whole** output, exactly.

**Decision `look3`:** Kind `DecideLook`, Prompt `Look at the top 3 cards of your deck`, Hidden, Min 3, Max 3. Parts, in order: `Deploy for free` (0 to 1), `Into your hand` (1 to 1), `Bottom of your deck` (1 to 2). Options, in order (Ref, Part):

| Number | Label | Ref | Part |
| :---: | :--- | :---: | :---: |
| 1 | `Card 1, Alpha: deploy to Reserves` | 11 | 0 |
| 2 | `Card 1, Alpha: into your hand` | 11 | 1 |
| 3 | `Card 1, Alpha: bottom of your deck` | 11 | 2 |
| 4 | `Card 2, Beta: into your hand` | 12 | 1 |
| 5 | `Card 2, Beta: bottom of your deck` | 12 | 2 |
| 6 | `Card 3, Alpha: deploy to Reserves` | 13 | 0 |
| 7 | `Card 3, Alpha: into your hand` | 13 | 1 |
| 8 | `Card 3, Alpha: bottom of your deck` | 13 | 2 |

**Listing.** It is printed once, before the first question: the prompt line and the eight options as today (`  1) Card 1, Alpha: deploy to Reserves`, and so on), then these lines:

```text
Where the cards go, and how many each place takes:
  Deploy for free: up to 1
  Into your hand: exactly 1
  Bottom of your deck: 1 to 2
Cards go to each place in the order you name them. On the bottom of a deck, the first one named ends highest.
```

**Question**, printed before every answer, with no line break after its last space: `Choose one option per card, 3 in all (space-separated): `

A wrong answer prints one `Invalid choice: …` line and then the question again, not the listing. In cases 2 to 7 the second answer is `8 4 3`, which is accepted.

| # | First answer | Expected |
| :---: | :--- | :--- |
| 1 | `8 4 3` | accepted at once: picks `[7 3 2]`, in the order named; no `Invalid` line |
| 2 | `1 2 5` | `Invalid choice: options 1 and 2 are the same card; a card is left out (options 6, 7, 8)` |
| 3 | `1 4 8 8` | `Invalid choice: option 8 is named twice` |
| 4 | an empty line | `Invalid choice: a card is left out (options 1, 2, 3); a card is left out (options 4, 5); a card is left out (options 6, 7, 8)` |
| 5 | `1 5 6` | `Invalid choice: Deploy for free takes up to 1, not 2; Into your hand takes exactly 1, not 0` |
| 6 | `3 5 8` | `Invalid choice: Into your hand takes exactly 1, not 0; Bottom of your deck takes 1 to 2, not 3` |
| 7 | `9` | `Invalid choice "9": must be a number between 1 and 8` (today's message) |

**Case 8, one card.** Prompt `Look at the top 1 cards of your deck`, Min 1, Max 1. Parts `Deploy for free` (0 to 0), `Into your hand` (0 to 1), `Bottom of your deck` (0 to 1). Two options, both labelled `Same`, Ref 11, parts 1 and 2. Both are listed (a partition never drops an option as a repeat). The limits read `none`, `up to 1` and `up to 1`. The question is `Choose one option per card, 1 in all (space-separated): `. The answer `2` gives picks `[1]`.

**Rules behind the cases:**
- `Decision.Valid` stays the one check of an answer. The new code only explains an answer that `Valid` has already refused; it never accepts or refuses one.
- Limits read `none` (Max 0), `exactly N` (Min equals Max), `up to N` (Min 0), otherwise `N to M`. One function writes them, for the listing and the message.
- Problems are joined by `; `: first cards named twice, in the order of the answer, then cards left out, in listed order. Parts over or under their limits are named, in part order, only when every card is named exactly once.
- The code reads `Ref` and `Part`, never a label's text, and names no card or destination of its own beyond the fixed sentence above.
- `shownOptions` lists every option of a partition, so a listed number is always the option's index plus 1. Say so in its doc comment.
- A decision without parts prints exactly what it does today: no existing test changes.

## Allowed Files
- `cmd/cardtown/play_input.go`
- `cmd/cardtown/play_partition_test.go` (new, tests only)
- This task file (status and Log)

## Done When
- [x] `go test ./cmd/cardtown -run TestPlay_ChooserExplainsAPartition` passes, and failed before the implementation commit
- [x] `go test ./cmd/cardtown` passes, with every other test file unchanged
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)

## Log
- 2026-12-02 lead-architect (wave D run, session 3): Queued by T-0358's plan (D2.4). Acceptance Cases and Allowed Files (`cmd/cardtown/play_input.go` and its test) are written against the code of the day once T-0358 is `done`.
- 2026-12-16 lead-architect: Moved to wave D.2 (design note Deliverable 5c), after directives #216 to #223, which block it. Still `queued`.
- 2026-12-21 lead-architect (wave D.2 run, session 9): Acceptance Cases and Allowed Files written against the code of the day; `ready` (a harness task skips `tests`). The lead dry-ran the eight cases in a scratch worktree (not committed), and every existing `cmd/cardtown` test passes unchanged. Nothing equivalent exists: no code outside the kernel reads `Decision.Parts`, and `validPartition` answers only yes or no.
- 2026-12-21 kernel-engineer: Added `TestPlay_ChooserExplainsAPartition` in `cmd/cardtown/play_partition_test.go` covering all eight acceptance cases (`108798be`, verified failing before implementation). Updated `cmd/cardtown/play_input.go` (`bae57b12`): `shownOptions` (and its doc comment) now keeps every option on a partition (`len(d.Parts) > 0`), so listed option numbers are always `index + 1` even when `d.Max == 1`; `terminalChooser` prints the destination limits and ordering sentence once after the options on a partition, prompts with `Choose one option per card, N in all (space-separated): `, and calls `explainPartition` after `d.Valid(picks)` refuses an answer; added `partLimit` (shared by the listing and invalid-choice message) and `explainPartition` (reading only `Option.Ref`, `Option.Part` and `Part`, reporting repeated cards in answer order, left-out cards in listed order, or out-of-bounds parts in part order when every card is named once). Reuse search (`git grep "\.Parts"`): confirmed nothing outside `pkg/engine` reads `Decision.Parts` and `Decision.Valid` remains the sole answer validity check. Verification: `go test ./cmd/cardtown -run TestPlay_ChooserExplainsAPartition` failed before `bae57b12` and passed after (`0.540s`); `go test ./cmd/cardtown` passed (`0.814s`) with all other test files unchanged; `go tool task check` passed (`gofmt`, `go vet`, all Go tests, `cardtown lint --all`). Note for reviewer: when a left-out card has only one listed option, `explainPartition` writes singular `(option N)` vs `(options ...)`.
- 2026-12-21 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as a276cd13. Verified against the diff, not the Log. Scope: only Allowed Files changed, and the test file is unchanged since 108798be, where all eight cases fail. Reuse: `partLimit` writes the limits for both the listing and the message, and `Decision.Valid` stays the one check. The singular `(option N)` for a card with one option is an improvement on the task's wording, which no case covered. The lead's own eight cases pass against this code. In 40 trial games (Concordia against Path, a temporary test, not committed), all 145 partitions the kernel asked, from *Devilhorn Scouting Party*, *Hourglass Diviner*, *Samsara* and *Light of the World Soul*, took a wrong answer, explained it, and then took the right one unchanged. Re-run on the task branch, whose tree the merge matches: `go tool task check` exit 0; `lint rules` 59 of 62, unchanged; the starter sim (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation) and both `sim-matrix` commands exit 0.

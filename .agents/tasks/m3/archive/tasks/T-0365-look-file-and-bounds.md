---
id: T-0365
title: "The look takes its bounds from pickBounds, its destinations from one table, and moves to look.go; engine-structs.md follows (#205–#208, harness, flash)"
kind: harness
tier: flash
wave: D.1
status: done
branch: m3/autoloop-wave-d.1/T-0365-look-file-and-bounds
depends_on: [T-0358, T-0359]
claims: [file:pkg/engine/look.go, func:stepLookTop, table:look destinations]
cards: []
requirements: [FR-MOD-001]
---

## Goal
Wave D's cleanup from structural review 20, board directives #205 to #208 in one task (design note Deliverable 5b: "#205 to #208 may share one harness task"). The partitioned look writes the `UpTo` bounds rule only through `pickBounds` (#205), names each destination in one table (#207), lives in its own file `pkg/engine/look.go` (#206), and `docs/architecture/engine-structs.md` shows wave D's types (#208). No behavior changes: every option label, part label and limit stays byte for byte the same.

## Inputs
- Board directives #205, #206, #207, #208 in `.agents/tasks/m3/BOARD.md` (on this branch). They hold the findings, the fixes and the acceptance; this file narrows two of their greps (see the Log).
- Structural review: `.agents/tasks/m3/runs/autoloop-m3-wave-d-structural-review.md`, findings 1 to 4.
- ADR 0010 (`docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md`) and ADR 0007 (`docs/architecture/decisions/0007-moves-update-every-reference.md`: a move updates every reference, docs included; no alias or forwarding wrapper).
- Design note: `docs/architecture/m3-full-catalog.md`, Deliverable 5b.

## Acceptance Cases
No new test: every case is checked by the existing tests, a grep or `sim-compare`. Write no `test(T-0365)` commit, and change no `_test.go` file.

1. **#205, one bounds rule.** In `stepLookTop`, a non-last part's limits come from `lo, hi := pickBounds(lp.UpTo, avail)` followed by `lo, hi = min(lo, avail), min(hi, avail)` (after `avail = min(avail, left)`, as today). The hand-written `lo, hi := 0, min(lp.UpTo, avail)` and its `if lp.UpTo == 0 { … }` are gone. The last part's limits (`SVY-R60`) are unchanged. `pickBounds`' doc comment (`pkg/engine/targeting.go`) names the look as its third user (for example "Asset and pile decisions and a look's parts share it"). → `git grep -n -F 'lp.UpTo == 0' pkg/engine` finds nothing.
2. **#207, one table of destinations.** Replace `lookLabels` with one table keyed by `ability.LookDest` that holds, for each destination, the part's label and the option's verb (for `LookDeploy` the verb `"deploy to %s"`, filled with the zone by `fmt.Sprintf`). The option loop reads the table instead of the `switch lp.To` that sets `verb`. Part labels (`Deploy for free`, `Into your hand`, `Into your discard pile`, `Bottom of your deck`) and option labels (`Card 1, <name>: into your hand`, `…: deploy to <zone>`, `…: into your discard pile`, `…: bottom of your deck`) stay byte for byte the same. The `switch lp.To` that carries out the picks (`deployCard`, `putCard`) is behavior and stays as it is. → `git grep -n -F 'verb = ' pkg/engine/look.go pkg/engine/freedeploy.go` finds nothing.
3. **#206, `look.go`.** `stepLookTop` and the table from case 2 move, unchanged apart from cases 1 and 2, to a new file `pkg/engine/look.go`, whose first-line header names the partitioned look (`FR-MOD-001` §4, ADR 0010), in the style of the other engine file headers. `freedeploy.go` keeps `stepDeployFree` and `freeDeployZones`; its header names only free deploys (FR-TRN-003a). Remove any import `freedeploy.go` no longer uses. Every reference follows (ADR 0007): `effects.go`'s header ("free deploys are freedeploy.go's; the look at the top cards is look.go's", or similar), `pkg/engine/doc.go`'s file list (`freedeploy.go: free deploys.` and a `look.go: the look at the top cards of a deck, one partition (ADR 0010).` entry), and the M2 design note's #148 line (`docs/architecture/m2-ability-model.md:184`: add that the look moved on to `look.go` in wave D.1, #206). → `git grep -n -F 'func (g *Game) stepLookTop' pkg/engine` finds it only in `pkg/engine/look.go`.
4. **#208, the struct map.** In `docs/architecture/engine-structs.md`: remove `lookOutcome` (the `freedeploy_go` subgraph node, the subgraph if it is left empty, and the `lookOutcome -.->|"stepLookTop builds"| Option` edge); add `Part` to the `choice_go` subgraph and an edge `Decision -->|"Parts []Part"| Part`; add `LookPart` and `LookDest` to the `ability_go` subgraph with edges `Step -->|"Look []LookPart"| LookPart` and `LookPart -->|"To"| LookDest`; in the file table, `freedeploy.go`'s row lists no type and only `stepDeployFree` and `freeDeployZones`, a new `look.go` row lists `stepLookTop` (and the destination table), `choice.go`'s row lists `Part`, and `ability/ability.go`'s row lists `LookPart` and `LookDest`. → `git grep -n lookOutcome -- pkg docs` finds nothing; `engine-structs.md` names `Part`, `LookPart`, `LookDest` and `look.go`.
5. **No behavior change.** The same sorted test names as the run branch (`go test -list '.*' ./pkg/engine/...`: 1956 names); `look_parts_test.go`, `look_top_test.go`, `partition_test.go`, `TestCard_HourglassDiviner_*`, `TestCard_Samsara_*`, `TestCard_LightOfTheWorldSoul_*` and `TestCard_DevilhornScoutingParty_*` pass unchanged; `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`; `go tool task sim-compare` passes (starter and stress sims byte for byte).

## Allowed Files
- `pkg/engine/look.go` (new)
- `pkg/engine/freedeploy.go`
- `pkg/engine/targeting.go` (the `pickBounds` doc comment only)
- Reference updates only (ADR 0007; they don't count toward the four): `pkg/engine/effects.go` (header line only), `pkg/engine/doc.go` (the file list only), `docs/architecture/engine-structs.md`, `docs/architecture/m2-ability-model.md` (line 184 only)
- This task file (status and Log)

## Done When
- [x] `git grep -n -F 'lp.UpTo == 0' pkg/engine` finds nothing
- [x] `git grep -n -F 'verb = ' pkg/engine/look.go pkg/engine/freedeploy.go` finds nothing
- [x] `git grep -n -F 'func (g *Game) stepLookTop' pkg/engine` lists only `pkg/engine/look.go`
- [x] `git grep -n lookOutcome -- pkg docs` finds nothing
- [x] `go run ./cmd/cardtown lint frd docs/architecture/engine-structs.md docs/architecture/m2-ability-model.md` passes
- [x] `go test ./pkg/engine/... -run 'Look|Partition|HourglassDiviner|Samsara|LightOfTheWorldSoul|DevilhornScoutingParty'` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-03 lead-architect (wave D.1 run, session 1): Written from directives #205 to #208, which Deliverable 5b lets one harness task apply; `ready` (a harness task skips `tests`). Two greps narrowed from the directives, with the same intent: #207's `git grep -n 'verb = "' pkg/engine` would also find `costs.go:59` (`verb = "exhaust"`, a cost label, not the look), so case 2 greps only `look.go` and `freedeploy.go`; and #206's "docs that name the look's file" include `pkg/engine/doc.go:136`, which the directive didn't list. Allowed Files: three non-test files plus four reference-only updates (D2.4's move exception). No new test, so no `test(T-0365)` commit: the existing look and card tests pin every label and limit, and `sim-compare` pins the rest.
- 2026-12-03 kernel-engineer: Moved `stepLookTop` from `pkg/engine/freedeploy.go` to `pkg/engine/look.go` (#206) and dropped `freedeploy.go`'s unused `"fmt"` import and look header text. Reused `pickBounds(lp.UpTo, avail)` (`pkg/engine/targeting.go`) clamped with `min(lo, avail), min(hi, avail)` for non-last part limits in `stepLookTop`, removing the hand-written `lp.UpTo == 0` branch and updating `pickBounds`' doc comment (#205). Replaced `lookLabels` and the option-loop `switch lp.To` verb assignment with one `lookDests` table (`map[ability.LookDest]struct{ label, verb string }`, filling `LookDeploy`'s `"deploy to %s"` via `fmt.Sprintf`) while keeping the pick-execution `switch lp.To` unchanged (#207). Updated file references in `pkg/engine/effects.go`, `pkg/engine/doc.go`, and `docs/architecture/m2-ability-model.md:184`, and updated `docs/architecture/engine-structs.md` (#208: removed `lookOutcome` and the empty `freedeploy_go` subgraph, added `Part` to `choice.go` and `LookPart`/`LookDest` to `ability/ability.go`, and updated the file table with `look.go`). Verified: all four `git grep` gates passed (`lp.UpTo == 0`, `verb = `, `stepLookTop` only in `look.go`, `lookOutcome` absent); `go run ./cmd/cardtown lint frd docs/architecture/engine-structs.md docs/architecture/m2-ability-model.md` passed; `go test -list '.*' ./pkg/engine/...` listed 1956 test names; `go test ./pkg/engine/... -run 'Look|Partition|HourglassDiviner|Samsara|LightOfTheWorldSoul|DevilhornScoutingParty'` passed; `go run ./cmd/cardtown lint rules` reported `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`; `go tool task check` passed; `go tool task sim-compare -- autoloop/m3-wave-d.1` passed byte for byte on starter and stress sims.
- 2026-12-03 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.1` as a6456079. Scope: only Allowed Files changed (the four reference-only updates within their named lines), no `_test.go` file, no test commit, as the task said. Verified against the diff, not the Log: `stepLookTop` and the table moved byte for byte apart from cases 1 and 2 (the lead's own dry run of the same edits matched it); `pickBounds` then the `avail` clamp gives the old limits for every `UpTo` and `avail`; the pick-carrying `switch lp.To` is unchanged; `lookLabels` is gone from `pkg` and `docs` (it survives only in frozen archives, the review report and the directives being archived). Reuse: `pickBounds`; no alias or forwarding wrapper (ADR 0007). Gates re-run in a review worktree: the four greps find what they should; `go test -list` 1956 names, unchanged; `lint rules` 59 of 62, unchanged; `lint frd` on both docs passes; `go tool task check` exit 0; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.1` `[PASS]`. Lead mutant (the hand verb reworded in `lookDests`): 25 look tests fail. #205 to #208 applied.

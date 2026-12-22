---
id: T-0378
title: "Rule tests in ruletests, card tests in cardtests (#223, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0378-tests-in-their-package
depends_on: [T-0377]
claims: [file:pkg/engine/ruletests/cornered_keywords_test.go, file:pkg/engine/cardtests/path_allshan_test.go, helper:enginetest.AggressiveItems, helper:enginetest.EnactFor, helper:enginetest.WantRequisitionCost]
cards: []
requirements: []
---

## Goal
Board directive #223 (structural review 21, finding 8): no `TestFR_*` is in `pkg/engine/cardtests` and no `TestCard_*` is in `pkg/engine/ruletests`. Seven tests move, and one is renamed where it is. No behavior change: the same assertions pass.

## Inputs
- Board directive #223 in `.agents/tasks/m3/BOARD.md` (on this branch).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`), "Where a new test goes": a helper with a user outside `cardtests` goes to `enginetest`.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0378)` commit. Make all the edits in one `feat(engine): … (T-0378)` commit.

Every function moves whole, with the comment above it, and its body doesn't change except where a case says so.

1. **Four rule tests move to `ruletests`:**
   - `TestFR_TRN_003a_RhapsodysEmbrace` and `TestFR_TRN_003a_FeedTheDespoiler`, from `cardtests/animus_maneuvers_test.go` to the end of `kill_cost_test.go`, with the free-standing comment above the first ("Rhapsody's Embrace (T-0128): …").
   - `TestFR_CST_001_ReductionOnlyFromHand`, from `cardtests/path_amalgam_test.go` to `deploy_discard_test.go`, right after `TestFR_CST_001_HandReductionDoesNotApplyInThePile`. `amalgamUnits` stays behind for the card tests, so `amalgamUnits(s, 3)...` becomes `s.Card("Saboteur"), s.Card("Saboteur"), s.Card("Saboteur")`, the same cards.
   - `TestFR_TGT_003_SaboteurWithNoOpposingNonScratchUnitStillDeploysAndAlliedClauseResolves`, from `cardtests/path_test.go` to `targeting_test.go`, right after `TestFR_TGT_003_NoLegalTargetAsksNothingDamagesNothingAndDeploys`.
2. **Three card tests move to `cardtests`:** `TestCard_Allshan_HasAggressiveOnlyWhileCornered`, `TestCard_Allshan_InReservesHasAggressiveWhileItsControllerIsCornered` and `TestCard_Allshan_AggressiveComesFromTheKeyword`, from `ruletests/cornered_keywords_test.go` to the end of `path_allshan_test.go`, in that order. `snapKeywords`, which only they use, goes above them, unchanged. The heading `// --- Allshan, Chainbreaker Revenant (SVY-R18) ---` goes.
3. **`TestCard_SupportedManeuverNeedsAnEffect` is renamed** `TestFR_MNV_001_SupportedManeuverNeedsAnEffect` in `ruletests/maneuver_test.go`, and its line `// Covers: FR-MNV-001` goes, because the name says it.
4. **Three helpers get users in both packages, so they go to `enginetest`:**
   - `EnactFor` (`cardtests/helpers_test.go`) → `enginetest/maneuvers.go`, after `OffersEnact`, comment and body unchanged.
   - `AmalgamCost` (`cardtests/helpers_test.go`) → `enginetest/maneuvers.go`, after `EnactFor`, body unchanged, as `WantRequisitionCost`, because an `enginetest` name says what it does and names no card. Its comment: `// WantRequisitionCost fails unless inst's effective cost is wantReq Requisition and` / `// no Tactics.` Every call in `path_amalgam_test.go`, `concordia_dustdevil_test.go` and case 1's test follows.
   - `aggressiveItems` (`ruletests/cornered_keywords_test.go`) → `enginetest/events.go`, after `RecordPlaced`, body unchanged, as `AggressiveItems`. Its comment: `// AggressiveItems counts the Aggressive keyword items among the placed items (RecordPlaced).` Its two copies in `cardtests` go, and their calls use it: the closure `count` in `TestCard_Allshan_CorneredAggressiveIsTheKeywordTrigger`, and `hfAggressiveItems` in `soulless_hellfire_test.go`. (`hfAggressiveItems` leaves out the `Kind` check, which changes nothing: only a `StackAbility` item has a `FromKeyword`, `pkg/engine/stack.go:43`.)
5. **Four file comments follow the moves:**
   - `kill_cost_test.go`: "Maneuvers are synthetic; the real cards are tested in cardtests/animus_maneuvers_test.go." becomes "Maneuvers are synthetic, except in the last two tests, which enact the real cards."
   - `deploy_discard_test.go`: "Cards are synthetic." becomes "Cards are synthetic, except in TestFR_CST_001_ReductionOnlyFromHand."
   - `targeting_test.go`: "Cards here are synthetic: a unit deploys" becomes "Cards here are synthetic, except the Saboteur: a unit deploys".
   - `concordia_dustdevil_test.go`: "It reuses AmalgamCost and AmalgamDeployLegal (helpers_test.go)." becomes "It reuses AmalgamDeployLegal (helpers_test.go)."

   Rewrap each to the width of the lines around it.

## Allowed Files
- `pkg/engine/enginetest/maneuvers.go`, `pkg/engine/enginetest/events.go` (case 4)
- Test files in `pkg/engine/cardtests`: `animus_maneuvers_test.go`, `concordia_dustdevil_test.go`, `helpers_test.go`, `path_allshan_test.go`, `path_amalgam_test.go`, `path_test.go`, `soulless_hellfire_test.go`
- Test files in `pkg/engine/ruletests`: `cornered_keywords_test.go`, `deploy_discard_test.go`, `kill_cost_test.go`, `maneuver_test.go`, `targeting_test.go`
- This task file (status and Log)

An import that a move leaves unused goes, and one it needs is added.

## Done When
- [x] `git grep -n "^func TestFR_" -- pkg/engine/cardtests` and `git grep -n "^func TestCard_" -- pkg/engine/ruletests` find nothing
- [x] `git grep -nE "AmalgamCost|hfAggressiveItems|aggressiveItems|SupportedManeuverNeedsAnEffect" -- pkg` finds only `TestFR_MNV_001_SupportedManeuverNeedsAnEffect`
- [x] `go test ./pkg/engine/...` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)

`go tool task check` takes about four minutes: use a timeout above the two-minute default. The lead compares the sorted test names (1956 under `pkg/engine/...`, one renamed) and the `cardtown lint rules` coverage line at review.

## Log
- 2026-12-21 lead-architect (wave D.2 run, session 8): Written from directive #223, first in board order after #221; `ready` (a harness task skips `tests`). Sonnet: it moves long functions verbatim across 14 files, which suits a script that a headless Flash run isn't allowed. Session 7 ended on a usage limit before it committed anything; this plan starts from its uncommitted dry run, re-checked in this session's scratch worktree: the same 1956 names with the one rename, and `go tool task check` passes. Beyond the directive's text, with the same intent: `EnactFor`, `AmalgamCost` and `aggressiveItems` would each have users in both packages once the tests move, so ADR 0011 puts them in `enginetest`, and the two copies of `aggressiveItems` that would then sit beside it go. #224 (`pkg/view`'s copy of the scene) stays on the board for the next task.
- 2026-12-21 kernel-engineer: Implemented cases 1 to 5 in one `feat(engine)` commit, moving the functions with a script kept outside the worktree. Seven tests moved, `TestFR_MNV_001_SupportedManeuverNeedsAnEffect` renamed, `snapKeywords` moved with the Allshan tests. Reuse: nothing new was written; `EnactFor`, `AmalgamCost` (as `WantRequisitionCost`) and `aggressiveItems` (as `AggressiveItems`) moved to `enginetest`, and the closure `count` and `hfAggressiveItems` were deleted in favour of `AggressiveItems`. One thing differs from "body unchanged": `enginetest` imports `engine` by name, so the moved helpers write `engine.Instance`, `engine.StackItem` and `engine.StackAbility`. Verified: `go vet ./pkg/engine/...` clean; `go tool task check` exit 0 (it runs every test and `cardtown lint --all`); both `git grep` checks as `Done When` says; 1956 `func Test` names under `pkg/engine`, differing from the base only by the rename; `cardtown lint rules` reports 59 of 62 active FRD 01 requirements (not yet executable: FR-ENT-102, FR-KWD-002p, FR-TRG-006).
- 2026-12-21 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as 6e99af2c. Scope: only Allowed Files changed, in one `feat(engine)` commit (503e9a36), with no test commit, as the task said. Verified against the diff, not the Log: `pkg` is identical to the lead's dry run except for where one comment line wraps, so no assertion changed. The `engine.` qualifier on the three moved helpers is what the move to `enginetest` needs. Reuse: no old name, copy or wrapper is left (`git grep`). Gates re-run in a review worktree: the same 1956 test names with the one rename; `go tool task check` exit 0; `lint rules` 59 of 62, the same line as on the run branch; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #223 applied.

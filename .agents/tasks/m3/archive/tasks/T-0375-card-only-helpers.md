---
id: T-0375
title: "Card-only helpers leave enginetest, path.go and factions.go split by topic, and the package doc says what is true (#219, #222, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0375-card-only-helpers
depends_on: [T-0374]
claims: [file:pkg/engine/enginetest/path.go, file:pkg/engine/enginetest/factions.go, file:pkg/engine/cardtests/helpers_test.go, file:pkg/engine/enginetest/doc.go]
cards: []
requirements: []
---

## Goal
Board directives #219 and #222 (structural review 21, findings 4 and 7): a helper that only card tests use is in `cardtests/helpers_test.go`, every other helper of `enginetest`'s `path.go` and `factions.go` is in the file for its topic, and `enginetest`'s package doc stops saying that it asserts nothing. A pure move: the same tests pass.

## Inputs
- Board directives #219 and #222 in `.agents/tasks/m3/BOARD.md` (on this branch).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`), "Where a new test goes". The lead added the card-only rule in this task's commit.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0375)` commit. Make all the edits in one `feat(engine): … (T-0375)` commit.

Every helper keeps its name, its doc comment and its body, except as a case says. Don't merge helpers that look alike (#220), rename any, or add doc comments (#221).

1. **23 helpers move to `pkg/engine/cardtests/helpers_test.go`,** appended after `deploySappers` in this order: `AmalgamCost`, `AmalgamDeployLegal`, `AmalgamDeploy`, `ActivateChoosing`, `TargetOffers`, `HandDiscards`, `PhalanxChooser`, `RrUnit`, `SctDeploy`, `SctBottom`, `SctNoZoneAsked`, `ColossusCycle` (from `path.go`), `EnactFor`, `DamageEventsOn`, `VrHQ`, `StormChoose`, `StormKill`, `CrOneQuestion` (from `factions.go`), `GivePaid`, `DeployPaid`, `CardWithTrigger` (from `scene.go`), `TargetAsks`, `PicksOf` (from `targeting.go`). That file dot-imports `engine`, so the `engine.` qualifier goes; `ability.` stays, and the file imports `ability`, `fmt` and `testing`.
2. **Four of them are `Scene` methods, and become functions** whose first parameter is `s *Scene`, because `cardtests` can't declare a method on `Scene`: `PhalanxChooser(s, opt, prefer...)`, `GivePaid(s, p, c, req, tac)`, `DeployPaid(s, p, c, z, req, tac)` and `CardWithTrigger(s, name, trig)`. `DeployPaid`'s body calls `GivePaid(s, p, c, req, tac)`. Every call in `cardtests` follows. For the last three, `gofmt` does it safely:

   ```sh
   gofmt -w -r 's.DeployPaid(a, b, c, d, e) -> DeployPaid(s, a, b, c, d, e)' pkg/engine/cardtests
   gofmt -w -r 's.GivePaid(a, b, c, d) -> GivePaid(s, a, b, c, d)' pkg/engine/cardtests
   gofmt -w -r 's.CardWithTrigger(a, b) -> CardWithTrigger(s, a, b)' pkg/engine/cardtests
   ```

   `PhalanxChooser` is variadic, so its eight calls (`path_armorer_test.go`, `path_phalanx_test.go`) are edited directly.
3. **The rest of `path.go` and `factions.go` moves to the topic files,** appended at the end of each in this order, and both files are deleted (`git rm`):
   - `scene.go`: `CaptainBoard`, `NewCaptainBoard`, `RrScene`, `RrGuerrillas`, `DeployPath`, `HqScene`, `WantSettled`, `DeployApostle`, `CliffScene`
   - `targeting.go`: `TargetAsk`, `EnactAsk`, `ChooseAsset`, `CountKind`, `RrZoneAsks`
   - `piles.go`: `InDiscard` (the function), `InDiscardPile`, `RemnantChooser`, `RemnantOrdersScene`, `RemnantExhaustedInReserves`, `SctLabels`, `SctScript`, `SctScene`, `SctReal`
   - `combat.go`: `NewDefileScene`
4. **Two comments follow the move.** At the top of `cardtests/helpers_test.go`:

   ```go
   // Helpers that only card tests use, and helpers that name a card, which
   // enginetest may not (ADR 0011).
   ```

   In `cardtests/path_armorer_test.go`, line 20 becomes `// PhalanxChooser (helpers_test.go) are reused.`
5. **`enginetest`'s package doc (#222).** In `pkg/engine/enginetest/doc.go`, the first paragraph becomes (the second doesn't change):

   ```go
   // Package enginetest is the scenario harness for the engine's tests: the Scene
   // (a match with its setup handle and scripted choosers), the card builders, the
   // loader for real cards from data/cards, the scripted chooser, the Recorder, and
   // the helpers that more than one test file uses. It holds setup, which opens the
   // engine's setup handle (engine.Fixture) and applies actions through the
   // engine's public API, and the assertion helpers that test files share (Want...).
   // The FR ID a test pins is in the test's name. It names no card (the card-name
   // fence of cardtown lint fences covers it), and a helper that only card tests
   // use is not here but in cardtests/helpers_test.go (ADR 0011).
   ```

## Allowed Files
- `pkg/engine/enginetest/path.go`, `pkg/engine/enginetest/factions.go` (deleted)
- `pkg/engine/enginetest/scene.go`, `targeting.go`, `piles.go`, `combat.go` (the declarations of cases 1 and 3, and their imports)
- `pkg/engine/enginetest/doc.go` (case 5)
- Test files: `pkg/engine/cardtests/helpers_test.go`, and the `pkg/engine/cardtests/*_test.go` files that call a helper of case 2 (only those calls, and case 4's comment)
- This task file (status and Log)

More than four non-test files, because it is a move (Runbook D2.4): only `doc.go` gets new text.

## Done When
- [x] `git ls-files "pkg/engine/enginetest/path.go" "pkg/engine/enginetest/factions.go"` lists nothing
- [x] `git grep -nE "\.(PhalanxChooser|GivePaid|DeployPaid|CardWithTrigger)\(" -- pkg` finds nothing
- [x] `go doc ./pkg/engine/enginetest` no longer says it asserts nothing
- [x] `go test ./pkg/engine/...` passes
- [x] `go run ./cmd/cardtown lint fences` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

`go tool task check` and `sim-compare` take several minutes each: use a timeout above the two-minute default. The lead compares the sorted test names (1956 under `pkg/engine/...`) and lists `enginetest`'s users at review.

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 4): Written from directive #219, first in board order after #218, with #222, whose row allows it in any of these tasks and whose paragraph #219 changes anyway; `ready` (a harness task skips `tests`). Sonnet: it deletes files and edits 32 test files, which a headless Flash run isn't allowed or suited to. The lead listed every user of every `enginetest` declaration with the type checker, not by name, and dry-ran all the cases in a scratch worktree, not committed: `go vet`, `go test ./pkg/...`, `lint fences` and the same 1956 names pass. How the list differs from the directive's 22 names: (a) its acceptance covers all of `enginetest`, so five helpers outside the two files go too (`GivePaid`, `DeployPaid`, `CardWithTrigger`, `TargetAsks`, `PicksOf`); (b) `RemnantChooser`, `SctLabels` and `TargetAsk` stay, because an `enginetest` helper that rule tests use calls each (`RemnantOrdersScene`, `SctScript`, `EnactAsk`), which the directive's "and that no `enginetest` declaration calls" keeps; `RrScene` and `CountKind` stay for the same reason. This commit also makes the ADR 0011 edit that #219 (1) gives the lead (approved by the user, 2026-12-14): the card-only rule under "Where a new test goes", with the same words in the layout table's `enginetest` row and the M3 design note's Boundaries row. #222's note for `workflow-steward` needs nothing: the skills already say `enginetest` holds setup and the shared assertion helpers (`kernel-engineer` §2).
- 2026-12-16 kernel-engineer (sonnet): Moved with a script (scratch, removed) that cut each declaration with its doc comment and appended it as the task lists: 23 helpers to cardtests/helpers_test.go (engine. qualifier dropped, four Scene methods turned into functions, DeployPaid calls GivePaid(s, ...)), the rest of path.go and factions.go to scene/targeting/piles/combat, then git rm of both files. Calls rewritten with the three gofmt -r commands and sed for PhalanxChooser (8 calls); path_armorer_test.go line 20 and doc.go as written. Reuse: none needed, a pure move. Results: git grep of the four method calls finds nothing; go doc no longer says it asserts nothing; go test -list finds 1956 tests under pkg/engine/...; go test ./pkg/engine/... passes; go tool task check passes; go tool task sim-compare -- autoloop/m3-wave-d.2 passes. Reviewer: the 39-file diff is mostly moved text; check helpers_test.go imports and that no body changed beyond engine. and the four receivers.
- 2026-12-16 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as 2853508e. Scope: only Allowed Files changed, in one `feat(engine)` commit (7dd98a47), with no test commit, as the task said. Verified against the diff, not the Log: everything under `pkg` is identical to the lead's dry run, so no body, assertion or test name changed beyond the `engine.` qualifier, the four receivers and their calls. Reuse: no old name or wrapper is left (`git grep` for the four method calls finds nothing). The lead's typed listing of `enginetest`'s users: the only declarations whose outside users are all in `cardtests` are the five that an `enginetest` helper calls (`RemnantChooser`, `SctLabels`, `RrScene`, `TargetAsk`, `CountKind`). Gates re-run in a review worktree: the same 1956 test names; `go tool task check` exit 0 (`lint fences` included); `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #219 and #222 applied.

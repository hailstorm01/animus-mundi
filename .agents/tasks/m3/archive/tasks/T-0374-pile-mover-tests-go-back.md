---
id: T-0374
title: "The takeCard and putCard unit tests go back to pkg/engine (#218, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0374-pile-mover-tests-go-back
depends_on: [T-0373]
claims: [file:pkg/engine/zones_test.go]
cards: []
requirements: []
---

## Goal
Board directive #218 (structural review 21, finding 3): the seven unit tests of the kernel's `takeCard` and `putCard` pin no rule, so they leave `ruletests` and go back to `pkg/engine` as white-box tests. A pure move: the same tests pass.

## Inputs
- Board directive #218 in `.agents/tasks/m3/BOARD.md` (on this branch).
- `pkg/engine/ruletests/zones_test.go` (the file that moves), `pkg/engine/doc.go` (lines 6 to 10) and `pkg/engine/fixture.go` (`TakeCard`, `PutCard`; it doesn't change).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`), layout table, `pkg/engine` row. The lead added "or a test of the kernel function that a `Fixture` method reaches" in this task's commit.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0374)` commit. Make all the edits in one `feat(engine): … (T-0374)` commit.

1. **The file moves.** `git mv pkg/engine/ruletests/zones_test.go pkg/engine/zones_test.go`, and its package clause becomes `package engine_test`. The imports, the helpers (`piles`, `snapPiles`, `loose`, `samePiles`) and the seven tests stay as they are, calls through `s.Fx` included. No `export_test.go` entry is added.
2. **Its comment says why it is there.** The comment above `piles` becomes:

   ```go
   // Tests for the one place that moves a card between deck, hand and discard
   // (takeCard and putCard). They test the kernel functions that Fixture.TakeCard
   // and Fixture.PutCard reach, so they are white-box and stay in pkg/engine
   // (ADR 0011).
   ```
3. **The package doc follows.** In `pkg/engine/doc.go`, the sentence about this folder's tests becomes (the lines before and after don't change):

   ```go
   // tests in this folder are the white-box ones, which reach unexported
   // declarations through export_test.go, or test the kernel function that a
   // Fixture method reaches (ADR 0011).
   ```
4. **Nothing else changes.** The other tests that call `Fx.TakeCard` or `Fx.PutCard` use them as setup, and stay where they are.

## Allowed Files
- `pkg/engine/doc.go` (the sentence of case 3)
- Test files: `pkg/engine/ruletests/zones_test.go`, moved to `pkg/engine/zones_test.go`
- This task file (status and Log)

## Done When
- [x] `git ls-files "pkg/engine/*zones_test.go"` lists `pkg/engine/zones_test.go` and no `ruletests/zones_test.go`
- [x] `go test ./pkg/engine -run "^Test(PutCard|TakeCard)_" -v` runs and passes seven tests
- [x] `go test ./pkg/engine/...` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

The lead compares the sorted test names at review (1956 under `pkg/engine/...`).

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 3): Written from directive #218, first in board order after #217; `ready` (a harness task skips `tests`). Sonnet, though the edit is small: it needs `git mv`, which a headless Flash run isn't allowed (`kernel-engineer` §3 step 5). The lead dry-ran cases 1 to 3 in a scratch worktree, not committed: `gofmt`, `go vet` and `go test` pass for `pkg/engine` and `ruletests`, the 1956 names under `pkg/engine/...` are the same, and no name in the file clashes with one in `engine_test`. Beyond the directive's text, with the same intent: cases 2 and 3, because the package doc would otherwise say every test here goes through `export_test.go`, and nothing in the file would say why it isn't in `ruletests`. This commit also makes the ADR 0011 edit that #218 (1) gives the lead (approved by the user, 2026-12-14), and the same words in the M3 design note's Boundaries row for `pkg/engine`. The other `ruletests` and `cardtests` files that call `Fx.TakeCard` or `Fx.PutCard` do it to set up a rule or card scenario, so they don't move.
- 2026-12-16 kernel-engineer: Did cases 1 to 3 in one commit: `git mv` of `ruletests/zones_test.go` to `pkg/engine/zones_test.go` with `package engine_test`, the new comment above `piles`, and the `doc.go` sentence. Nothing reused or added (a pure move; no `export_test.go` entry). Ran: `git ls-files "pkg/engine/*zones_test.go"` lists only `pkg/engine/zones_test.go`; `go test ./pkg/engine -run "^Test(PutCard|TakeCard)_" -v` passes 7; `go test ./pkg/engine/...` passes; `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (byte-identical).
- 2026-12-16 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as df8b032d. Scope: only Allowed Files changed, in one `feat(engine)` commit (894be76d), with no test commit, as the task said. Verified against the diff, not the Log: everything under `pkg` is identical to the lead's dry run, so no import, helper, call, assertion or test name changed. Fences and reuse: `export_test.go` gains nothing, and no copy is left in `ruletests`. Gates re-run in a review worktree: `git ls-files` lists only `pkg/engine/zones_test.go`; the seven tests pass; the same 1956 test names; `go tool task check` exit 0; `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #218 applied.

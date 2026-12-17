---
id: T-0373
title: "Fixture.Move goes: a move that fires triggers is a rule step (#217, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0373-fixture-move-goes
depends_on: [T-0372]
claims: [file:pkg/engine/fixture.go, file:pkg/engine/export_test.go]
cards: []
requirements: []
---

## Goal
Board directive #217 (structural review 21, finding 2): the setup handle `Fixture` has no method that runs a rule step. `Fixture.Move` fires the asset's moved triggers, so it goes, and the white-box tests that need that step reach `Game.moveOnBattlefield` through `export_test.go`. No behavior changes: the same tests pass.

## Inputs
- Board directive #217 in `.agents/tasks/m3/BOARD.md` (on this branch).
- `pkg/engine/fixture.go` (`Move`), `pkg/engine/export_test.go` (the idiom to follow) and `pkg/engine/zones.go` (`moveOnBattlefield`, which doesn't change).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): a rule step never goes on `Fixture`, and a test that needs one is a white-box test; `export_test.go` is an access gate, not a forwarding wrapper. ADR 0007: no alias or wrapper keeps the old name.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0373)` commit. Make all the edits in one `feat(engine): … (T-0373)` commit.

1. **The method goes.** `Fixture.Move` and its two-line doc comment are deleted from `pkg/engine/fixture.go`. Nothing else in that file changes.
2. **The white-box gate.** `pkg/engine/export_test.go` gains this declaration, between `LeaveBattlefield` and `Push` (the `Game` methods are in alphabetical order):

   ```go
   // MoveOnBattlefield reaches Game.moveOnBattlefield.
   func (g *Game) MoveOnBattlefield(a *Asset, to Zone) {
   	g.moveOnBattlefield(a, to)
   }
   ```
3. **The 16 calls switch to it,** arguments unchanged: `s.Fx.Move(…)` becomes `s.G.MoveOnBattlefield(…)`, and `f.S.Fx.Move(…)` becomes `f.S.G.MoveOnBattlefield(…)`.

   | File | Lines |
   | :--- | :--- |
   | `pkg/engine/cards_path_armorer_test.go` | 23, 48 |
   | `pkg/engine/locked_zone_test.go` | 23, 35, 47, 48, 78, 89 |
   | `pkg/engine/that_zone_test.go` | 49, 57, 68, 80, 89, 102, 115, 131 |
4. **The docs follow.** In `docs/architecture/engine-structs.md`, the `fixture.go` row (line 286) drops `` `Move`, `` from its list of methods. Nothing else on the line changes.
5. **Nothing else changes.** No assertion, comment or test name changes, `Scene.MoveTo` stays as it is (`Remove`, then `Place`, with no trigger), and so does `Fixture.PutCard`.

## Allowed Files
- `pkg/engine/fixture.go`
- `docs/architecture/engine-structs.md` (the `fixture.go` row)
- Test files, each edited only as the cases above say: `pkg/engine/export_test.go`, `pkg/engine/cards_path_armorer_test.go`, `pkg/engine/locked_zone_test.go`, `pkg/engine/that_zone_test.go`
- This task file (status and Log)

## Done When
- [x] `git grep -n -F -e 'func (f *Fixture) Move' -e 'Fx.Move(' -- pkg` finds nothing
- [x] `git grep -n -F 'G.MoveOnBattlefield(' -- pkg` finds 16 lines, in the three test files of case 3
- [x] `go test ./pkg/engine` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

The lead compares the sorted test names at review (1956 under `pkg/engine/...`), because that needs a pipe.

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 2): Written from directive #217, first in board order after #216; `ready` (a harness task skips `tests`). Flash: the edits are mechanical. The lead dry-ran the code edits (cases 1 to 3) in a scratch worktree, not committed: `gofmt`, `go vet ./pkg/engine/...` and `go test ./pkg/engine` pass, with the same 1956 names. Search for an equivalent: nothing in `export_test.go` reaches `moveOnBattlefield`, and `Scene.MoveTo` fires no trigger, so it is not one. ADR 0011 says `Fixture` can "remove or move an asset on the battlefield". It isn't edited: a decided record's substance stays, a setup move is still `Remove` then `Place`, and its next lines (no rule step on `Fixture`) are the rule this task applies.
- 2026-12-16 kernel-engineer: Implemented directive #217 (`45499bb1`).
  - **Reuse search:** Checked `pkg/engine/export_test.go`, `pkg/engine` and `docs/`: no existing gate in `export_test.go` reached `Game.moveOnBattlefield`, and all 16 `Fx.Move` call sites were in the three white-box test files (`cards_path_armorer_test.go`, `locked_zone_test.go`, `that_zone_test.go`).
  - **Changes:**
    - `pkg/engine/fixture.go`: deleted `Fixture.Move` and its two-line doc comment (`PutCard` and the rest of `Fixture` untouched).
    - `pkg/engine/export_test.go`: added `(g *Game) MoveOnBattlefield(a *Asset, to Zone)` reaching `g.moveOnBattlefield(a, to)`, placed alphabetically between `LeaveBattlefield` and `Push`.
    - `pkg/engine/cards_path_armorer_test.go` (lines 23, 48), `pkg/engine/locked_zone_test.go` (lines 23, 35, 47, 48, 78, 89) and `pkg/engine/that_zone_test.go` (lines 49, 57, 68, 80, 89, 102, 115, 131): switched all 16 `Fx.Move(...)` calls to `G.MoveOnBattlefield(...)`, arguments, comments, assertions and `Scene.MoveTo` calls unchanged.
    - `docs/architecture/engine-structs.md`: removed `` `Move`, `` from the `fixture.go` row (line 286).
  - **Verification:**
    - `git grep -n -F -e 'func (f *Fixture) Move' -e 'Fx.Move(' -- pkg` -> 0 matches (exit 1).
    - `git grep -n -F 'G.MoveOnBattlefield(' -- pkg` -> 16 matches across `cards_path_armorer_test.go` (2), `locked_zone_test.go` (6) and `that_zone_test.go` (8).
    - `go test ./pkg/engine` -> PASS.
    - `go tool task check` -> PASS (`gofmt`, `go vet`, all Go tests, `cardtown lint --all`).
    - `go tool task sim-compare -- autoloop/m3-wave-d.2` -> PASS (`starter` and `stress` sims match `autoloop/m3-wave-d.2` byte for byte, exit codes included).
- 2026-12-16 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as c8f61c30. Scope: only Allowed Files changed, in one `feat(engine)` commit (45499bb1), with no test commit, as the task said. Verified against the diff, not the Log: everything under `pkg` is identical to the lead's dry run, and `engine-structs.md` changes by one word. So no assertion, comment or test name changed. Fences and reuse: `Fixture` has no rule step left, no old name survives (ADR 0007), and `MoveOnBattlefield` is an `export_test.go` gate (ADR 0011). Gates re-run in a review worktree: the first grep finds nothing and the second 16 lines; the same 1956 test names; `go tool task check` exit 0; `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #217 applied.

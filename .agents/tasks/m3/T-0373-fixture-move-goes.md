---
id: T-0373
title: "Fixture.Move goes: a move that fires triggers is a rule step (#217, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: in-progress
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
- [ ] `git grep -n -F -e 'func (f *Fixture) Move' -e 'Fx.Move(' -- pkg` finds nothing
- [ ] `git grep -n -F 'G.MoveOnBattlefield(' -- pkg` finds 16 lines, in the three test files of case 3
- [ ] `go test ./pkg/engine` passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

The lead compares the sorted test names at review (1956 under `pkg/engine/...`), because that needs a pipe.

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 2): Written from directive #217, first in board order after #216; `ready` (a harness task skips `tests`). Flash: the edits are mechanical. The lead dry-ran the code edits (cases 1 to 3) in a scratch worktree, not committed: `gofmt`, `go vet ./pkg/engine/...` and `go test ./pkg/engine` pass, with the same 1956 names. Search for an equivalent: nothing in `export_test.go` reaches `moveOnBattlefield`, and `Scene.MoveTo` fires no trigger, so it is not one. ADR 0011 says `Fixture` can "remove or move an asset on the battlefield". It isn't edited: a decided record's substance stays, a setup move is still `Remove` then `Place`, and its next lines (no rule step on `Fixture`) are the rule this task applies.

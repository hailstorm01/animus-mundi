---
id: T-0366
title: "The rules linter reads every engine test file, and the fences know the new test packages (#209, harness, flash)"
kind: harness
tier: flash
wave: D.1
status: done
branch: m3/autoloop-wave-d.1/T-0366-linters-know-test-layout
depends_on: [T-0365]
claims: [func:rules.Analyze, table:fences.allowedImports]
cards: []
requirements: []
---

## Goal
Board directive #209 (ADR 0011, step 1): before any engine test moves out of the top folder of `pkg/engine`, the two linters that read it know the new layout. `cardtown lint rules` counts a `TestFR_*` in any `_test.go` under `pkg/engine`, subfolders included (today it reads only `pkg/engine/*_test.go`, so a test moved to `pkg/engine/ruletests` would drop out of coverage). `cardtown lint fences` checks the imports of the four new packages and lets `pkg/engine` import `pkg/engine/internal/access`. Nothing in the real repository moves yet, so both linters' output on the real repository is unchanged.

## Inputs
- Board directive #209 in `.agents/tasks/m3/BOARD.md` (on this branch).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): the layout table and the Consequences bullet on the two linters.
- `pkg/toolchain/linter/rules/rules.go` (`Analyze`, `EngineDir`) and `pkg/toolchain/linter/fences/fences.go` (`allowedImports`, `checkImports`).
- Existing tests to follow for style: `pkg/toolchain/linter/rules/rules_test.go`, and `pkg/toolchain/linter/fences/fences_test.go` cases 32 to 34 (`setupFixtureRepo`, `writePkgFile`, `expectFail`, `expectPass`).

## Acceptance Cases
Turn each case into a test, committed first as `test(T-0366): …`; cases 1, 2, 6, 9, 11, 13 and 14 must fail before the implementation commit. Cases 3, 4, 5, 7, 8, 10, 12, 15 and 16 already hold today (case 8 because `enginetest` isn't in the table yet, so nothing checks it) and are regression guards: say so in their comments; they need not fail first. Add the tests to the two existing test files. Don't change any existing test.

**Rules linter** (`pkg/toolchain/linter/rules`). Build a fixture repository in `t.TempDir()`: `docs/frd/01_Game_Rules_FRD.md` holding four requirement headings (`#### FR-AAA-001 One`, `#### FR-AAA-002 Two`, `#### FR-AAA-003 Three`, `#### FR-AAA-004 Four`; a line starting `####` defines a requirement, `specdoc.DefLineRegex`), plus the Go files each case names, each a `package x` file with one `func TestFR_…(t *testing.T) {}`. Call `rules.Analyze(<fixture root>)` and check `Coverage.Tests` and `Coverage.Problems`. A shared fixture helper in the test file is fine.
1. A `TestFR_AAA_001_InRuleTests` in `pkg/engine/ruletests/x_test.go` → `Tests["FR-AAA-001"]` is `[TestFR_AAA_001_InRuleTests]`.
2. A `TestFR_AAA_002_InCardTests` in `pkg/engine/cardtests/y_test.go` → `Tests["FR-AAA-002"]` is `[TestFR_AAA_002_InCardTests]`.
3. A `TestFR_AAA_003_InSim` in `pkg/sim/z_test.go` → `Tests["FR-AAA-003"]` is empty (outside `pkg/engine`).
4. A `TestFR_AAA_004_TopLevel` in `pkg/engine/w_test.go` → `Tests["FR-AAA-004"]` is `[TestFR_AAA_004_TopLevel]` (regression guard).
5. A `func TestFR_AAA_001_NotATest(t *testing.T) {}` line in a non-test file `pkg/engine/ruletests/doc.go` → not counted (only `_test.go` files are read).
6. **Where a problem is.** `func TestFR_ZZZ_001_Bad(t *testing.T) {}` on line 3 of `pkg/engine/ruletests/x_test.go` → one problem that contains `(ruletests/x_test.go:3)` and `FR-ZZZ-001, which FRD 01 does not define`. The location is the file's path relative to `EngineDir`, slash-separated, so a file directly in `pkg/engine` still reads `(w_test.go:N)` as today.
7. The real repository: `go run ./cmd/cardtown lint rules` still prints `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` and `Not yet executable: FR-ENT-102, FR-KWD-002p, FR-TRG-006` (the existing `TestRulesLint` keeps passing; check the line by hand and in the Log).

**Fences linter** (`pkg/toolchain/linter/fences`), with `setupFixtureRepo` and `writePkgFile`, numbered on from `TestFences_Case52_…`.

8. `pkg/engine/enginetest/x.go` importing `animus-mundi/pkg/engine`, `animus-mundi/pkg/engine/ability` and `animus-mundi/pkg/engine/internal/access` → passes.
9. `pkg/engine/enginetest/x.go` importing `animus-mundi/pkg/sim` → fails with exactly one error, containing `imports animus-mundi/pkg/sim; pkg/engine/enginetest may import only pkg/engine, pkg/engine/ability, pkg/engine/internal/access`.
10. A non-test `pkg/sim/x.go` importing `animus-mundi/pkg/engine/enginetest` → fails (`pkg/sim may import only pkg/engine`; regression guard).
11. `pkg/engine/x.go` importing `animus-mundi/pkg/engine/internal/access` → passes.
12. `pkg/engine/x.go` importing `animus-mundi/pkg/sim` → fails (regression guard: `pkg/engine` gains only `internal/access`).
13. `pkg/engine/internal/access/x.go` importing `animus-mundi/pkg/engine/ability` → fails with `pkg/engine/internal/access may import nothing from this module`.
14. `pkg/engine/ruletests/doc.go` and `pkg/engine/cardtests/doc.go`, each importing `animus-mundi/pkg/engine` → two errors, each `… may import nothing from this module`, one per package.
15. Test files in the new packages are not import-checked: `pkg/engine/ruletests/x_test.go` and `pkg/engine/cardtests/y_test.go`, each importing `animus-mundi/pkg/engine` and `animus-mundi/pkg/engine/enginetest` → passes.
16. A card name (`steelRainSrc`) in `pkg/engine/enginetest/x.go` → fails with a `contains card name "Steel Rain"` error at `pkg/engine/enginetest/x.go:3` (the card-name fence covers the harness).

## Shape
- `rules.Analyze`: replace `filepath.Glob(<EngineDir>/*_test.go)` with a walk (`filepath.WalkDir`) of `<repoRoot>/<EngineDir>` that collects every `_test.go` file, sorted, and names each test's location by its path relative to `EngineDir`, slash-separated (case 6). Update `EngineDir`'s and `Analyze`'s doc comments to say subfolders are read. `Reads` already covers every Go file under `pkg/engine`; leave it.
- `fences.allowedImports`: `"pkg/engine"` gains `"pkg/engine/internal/access"`; add `"pkg/engine/internal/access": {}`, `"pkg/engine/enginetest": {"pkg/engine", "pkg/engine/ability", "pkg/engine/internal/access"}`, `"pkg/engine/ruletests": {}` and `"pkg/engine/cardtests": {}`. `gofmt` aligns the table. No other fences change.
- No doc outside these two files changes in this task: #214 updates the docs that describe the layout.

## Allowed Files
- `pkg/toolchain/linter/rules/rules.go`
- `pkg/toolchain/linter/rules/rules_test.go` (new tests only)
- `pkg/toolchain/linter/fences/fences.go` (the `allowedImports` table only)
- `pkg/toolchain/linter/fences/fences_test.go` (new tests only)
- This task file (status and Log)

## Done When
- [x] `go test ./pkg/toolchain/linter/rules/ ./pkg/toolchain/linter/fences/` passes
- [x] `go run ./cmd/cardtown lint rules` prints `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [x] `go run ./cmd/cardtown lint fences` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)

## Log
- 2026-12-03 lead-architect (wave D.1 run, session 2): Written from directive #209; `ready` (a harness task skips `tests`). Two details beyond the directive's text, with the same intent: case 6 (a problem in a subfolder names its path relative to `pkg/engine`, because `filepath.Base` alone would hide which package it is in) and case 16 (the card-name fence reaches `enginetest`, which the directive says "already covers"; one test pins it). No engine file changes, so no `sim-compare` (the sims don't read the linters).
- 2026-12-03 kernel-engineer: Implemented T-0366, status `review`.
  - Pre-implementation tests (`test(T-0366)` `ff7a385d`): added `setupRulesFixture` and `TestAnalyze_Case01`–`Case06` in `pkg/toolchain/linter/rules/rules_test.go` (Case 7 is covered by the existing `TestRulesLint` and checked via CLI below) and `TestFences_Case53`–`Case61` in `pkg/toolchain/linter/fences/fences_test.go` (cases 8–16), leaving all existing tests untouched. Confirmed before implementation that cases 1, 2, 6, 9 (`Case54`), 11 (`Case56`), 13 (`Case58`), and 14 (`Case59`) failed while regression guards 3, 4, 5, 7 (`TestRulesLint`), 8 (`Case53`), 10 (`Case55`), 12 (`Case57`), 15 (`Case60`), and 16 (`Case61`) passed.
  - Implementation (`feat(linter)` `ca1abfe1`):
    - `pkg/toolchain/linter/rules/rules.go`: replaced `filepath.Glob(<EngineDir>/*_test.go)` in `Analyze` with `filepath.WalkDir` over `<repoRoot>/<EngineDir>` (ignoring a missing `EngineDir` via `os.IsNotExist` to preserve `Glob`'s behavior when `pkg/engine` is absent in a fixture), collecting slash-separated paths relative to `EngineDir`, sorting them, and formatting problem locations as `<rel>:<line>` (`ruletests/x_test.go:3` in subfolders, `w_test.go:3` at top level). Updated `EngineDir` and `Analyze` doc comments to state that subfolders are read; `Reads` left unchanged.
    - `pkg/toolchain/linter/fences/fences.go`: updated only `allowedImports` (`"pkg/engine"` appends `"pkg/engine/internal/access"`, preserving `TestFences_Case39_EngineImports`; added `"pkg/engine/internal/access": {}`, `"pkg/engine/enginetest": {"pkg/engine", "pkg/engine/ability", "pkg/engine/internal/access"}`, `"pkg/engine/ruletests": {}`, and `"pkg/engine/cardtests": {}`).
  - Reuse: searched `pkg/toolchain` for `WalkDir`; `fences.goFilesUnder` is unexported and skips `_test.go`, so `rules.Analyze` follows its `os.Stat`/`os.IsNotExist` + `filepath.WalkDir` + `filepath.ToSlash(rel)` pattern directly and reuses `specdoc.ReadLines` and `specdoc.DefLineRegex`; tests reuse `setupFixtureRepo`, `writePkgFile`, `expectPass`, `expectFail`, and `steelRainSrc`.
  - Verification: `go test -count=1 ./pkg/toolchain/linter/rules/ ./pkg/toolchain/linter/fences/` passed (exit 0); `go run ./cmd/cardtown lint rules` exited 0 and printed `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` and `Not yet executable: FR-ENT-102, FR-KWD-002p, FR-TRG-006`; `go run ./cmd/cardtown lint fences` exited 0 (`[PASS]`); `go tool task check` exited 0 (`fmt-check`, `vet`, all Go test packages, and `cardtown lint --all` `All executed checks PASSED!`).
- 2026-12-03 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.1` as 202fa7c1. Scope: only Allowed Files changed; the tests are all in `test(T-0366)` (ff7a385d), and no `_test.go` changed after it. Verified against the diff, not the Log: `Analyze` walks `pkg/engine` for `_test.go` files and names each by its path relative to `EngineDir` (a missing `EngineDir` still gives no files, as `Glob` did); `allowedImports` has exactly the five entries #209 gives. Fail-first re-run by the lead (the test commit's tests against the old `rules.go` and `fences.go`): exactly cases 1, 2, 6, 9, 11, 13 and 14 fail, and the guards pass. Reuse: the walk resembles `fences.goFilesUnder`, which lists non-test files for another linter; a directory walk with a different filter is not a rule written twice (D2.0), so no directive. Gates re-run in a review worktree: `go tool task check` exit 0; `lint rules` 59 of 62 and the same three unexecutable IDs; `lint fences` `[PASS]`; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation). No engine file changed, so no `sim-compare`. #209 applied.

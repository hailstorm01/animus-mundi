---
id: T-0368
title: "Tests set a match up through Game.Fixture, gated by access.Key (#211, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.1
status: done
branch: m3/autoloop-wave-d.1/T-0368-game-fixture
depends_on: [T-0367]
claims: [file:pkg/engine/fixture.go, file:pkg/engine/internal/access/key.go, Game.Fixture, access.Key, test uses of choosers/obs/newID/placeOnBattlefield/putCard/takeCard/removeFromBattlefield/moveOnBattlefield]
cards: []
requirements: []
---

## Goal
Board directive #211 (ADR 0011, step 3): add `pkg/engine/internal/access` with `Key`, and `pkg/engine/fixture.go` with `func (g *Game) Fixture(access.Key) *Fixture`, a setup handle whose methods each call one existing unexported kernel function or set one field, and add no rule. Every engine test then sets a match up through `Fixture` and never touches the unexported setup names, so #212 can move the tests to `package engine_test`. No behavior changes: the same tests run and the sims are byte-identical.

## Inputs
- Board directive #211 in `.agents/tasks/m3/BOARD.md` (on this branch): the finding, the method list and the acceptance grep.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`), "The setup handle": `Fixture` holds only what tests use today to set a match up; no rule step (resolve, flush, sweep, choose, deal damage, deploy, attack, draw, exhaust) goes on it. `Fixture` is an access gate, not a moved declaration, so ADR 0007's ban on forwarding wrappers doesn't apply to it; the unexported functions stay where they are, under their names.
- Design note `docs/architecture/m3-full-catalog.md`, Boundaries (rows for `pkg/engine` and `pkg/engine/internal/access`) and Deliverable 5b.
- The functions it gates: `newID` (`pkg/engine/state.go`), `takeCard`, `putCard`, `removeFromBattlefield`, `moveOnBattlefield`, `placeOnBattlefield` (`pkg/engine/zones.go`), and the `Game` fields `choosers` and `obs` (`pkg/engine/state.go`).
- `cardtown lint fences` already lets `pkg/engine` import `pkg/engine/internal/access`, and lets `internal/access` import nothing from the module (T-0366).
- The lead's count at `6972f6dc` (the run branch head): test lines using `.choosers` 66 (47 files), `.obs` 12 (11), `.newID(` 15 (9), `.placeOnBattlefield(` 7 (4), `.putCard(` 20 (11), `.takeCard(` 14 (9), `.removeFromBattlefield(` 13 (12), `.moveOnBattlefield(` 16 (3). Each is reached through a scene (`s.g`, `b.s.g`, `f.s.g`, `a.s.g`, `c.s.g`). One reads a chooser instead of setting it: `attack_reverify_test.go:84`, `inner := s.g.choosers[0]`, which wraps the current chooser.

## Acceptance Cases
No new test: every case is checked by a grep, the test list, the coverage line or `sim-compare`. Write no `test(T-0368)` commit.

1. **`access.Key`.** New file `pkg/engine/internal/access/key.go`, `package access`, importing nothing. It declares `type Key struct{ private struct{} }` (one named unexported field) and nothing else. Its package doc comment says the `internal` path lets only packages under `pkg/engine/` import it, that its only use is to open `Game.Fixture`, and cites ADR 0011. → `go doc ./pkg/engine/internal/access` lists only `Key`; `go run ./cmd/cardtown lint fences` passes.
2. **`Game.Fixture`.** New file `pkg/engine/fixture.go` declares `type Fixture struct { g *Game }` (unexported field), `func (g *Game) Fixture(access.Key) *Fixture` returning `&Fixture{g: g}`, and exactly these methods, each body a single statement that calls or sets the named kernel declaration and nothing else:

   | Method | Body |
   | :--- | :--- |
   | `NewID() int` | `return f.g.newID()` |
   | `Place(a *Asset, zone Zone)` | `f.g.placeOnBattlefield(a, zone)` |
   | `Remove(a *Asset)` | `f.g.removeFromBattlefield(a)` |
   | `Move(a *Asset, to Zone)` | `f.g.moveOnBattlefield(a, to)` |
   | `TakeCard(inst *Instance) bool` | `return f.g.takeCard(inst)` |
   | `PutCard(inst *Instance, to Zone, bottom bool)` | `f.g.putCard(inst, to, bottom)` |
   | `Chooser(p PlayerID) Chooser` | `return f.g.choosers[p]` |
   | `SetChooser(p PlayerID, c Chooser)` | `f.g.choosers[p] = c` |
   | `SetObserver(o Observer)` | `f.g.obs = o` |

   The file's doc comment says a `Fixture` puts a match into a state without the rules, that only packages under `pkg/engine/` can open one (`access.Key`), that no rule step goes on it, and cites ADR 0011. Each method's doc comment names the kernel function or field it reaches and keeps that function's own caveat where it has one (`Move` fires the asset's moved triggers, `PutCard` into `ZoneDiscard` fires enters-discard triggers, as their kernel doc comments say). No other kernel file changes, except `doc.go` (case 6). → `go doc ./pkg/engine Fixture` lists exactly these nine methods.
3. **The scene carries a `Fixture`.** `scene` (`scenario_test.go`) gains a field `fx *Fixture`. Every `&scene{...}` literal sets it with `g.Fixture(access.Key{})` (today two: `scenario_test.go:57` and `harness_factions_test.go:104`). `scene`'s other fields and `newScene`'s match setup don't change.
4. **Every test goes through `Fixture`.** Every use in `pkg/engine/*_test.go` is rewritten in place, with the same arguments and nothing else on the line changed: `X.g.choosers[i] = c` → `X.fx.SetChooser(i, c)`; a read `X.g.choosers[i]` → `X.fx.Chooser(i)`; `X.g.obs = o` → `X.fx.SetObserver(o)`; `X.g.newID()` → `X.fx.NewID()`; `X.g.placeOnBattlefield(` → `X.fx.Place(`; `X.g.removeFromBattlefield(` → `X.fx.Remove(`; `X.g.moveOnBattlefield(` → `X.fx.Move(`; `X.g.takeCard(` → `X.fx.TakeCard(`; `X.g.putCard(` → `X.fx.PutCard(` (`X` is `s`, `b.s`, `f.s`, `a.s`, `c.s` or whatever reaches the scene). Where a use reaches a `*Game` that no scene holds, call `g.Fixture(access.Key{})` there instead; name each such place in your Log. Calls to kernel steps (`choose`, `resolveStack`, `flushTriggers`, `effectiveState`, `deathSweep`, `askFor`, `runStep`, `emitAction`, `loadCards`, `sheetErrors` and the rest) stay as they are: #212 moves them behind `export_test.go`. → `git grep -n -E '\.(choosers|obs)\b|\.(newID|placeOnBattlefield|putCard|takeCard|removeFromBattlefield|moveOnBattlefield)\(' -- 'pkg/engine/*_test.go'` finds nothing.
5. **Tests don't change behavior.** No `Test*` function changes except the rewrites of case 4, and no test is added or removed: `go test -list '.*' ./pkg/engine/...`, sorted, gives the same 1956 test names as `autoloop/m3-wave-d.1` at `6972f6dc`. `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (byte for byte: no kernel behavior changed).
6. **The docs name the new file (ADR 0007).** `pkg/engine/doc.go`'s `Files:` list gains `fixture.go: Fixture, the setup handle that tests open with access.Key (ADR 0011)` (your wording, one line or two). `docs/architecture/engine-structs.md` gains: in §1's diagram, a `fixture_go["fixture.go"]` subgraph holding `Fixture`, with `Fixture -->|"g"| Game`; and in §3's table, a row for [`fixture.go`](../../pkg/engine/fixture.go) (`Fixture`; "Test setup without the rules, opened with `access.Key` (ADR 0011): `NewID`, `Place`, `Remove`, `Move`, `TakeCard`, `PutCard`, `Chooser`, `SetChooser`, `SetObserver`"), placed under **Core State** after `setup.go`'s row or wherever it reads best. Add `pkg/engine/internal/access` to the doc's **Scope** line. → `go run ./cmd/cardtown lint frd docs/architecture/engine-structs.md` passes.

## Allowed Files
- `pkg/engine/internal/access/key.go` (new)
- `pkg/engine/fixture.go` (new)
- `pkg/engine/doc.go` (the `Files:` list only)
- `docs/architecture/engine-structs.md` (case 6 only)
- `pkg/engine/*_test.go`: only the rewrites of case 4, the `fx` field and constructors of case 3, and the `animus-mundi/pkg/engine/internal/access` import where a file now names `access.Key`. The move exception (D2.4, ADR 0007) applies: test files that change only to follow case 4 don't count toward the four.
- This task file (status and Log)

## Done When
- [x] The grep of case 4 finds nothing
- [x] `go doc ./pkg/engine Fixture` lists the nine methods of case 2, and `go doc ./pkg/engine/internal/access` only `Key`
- [x] `go test -list '.*' ./pkg/engine/...`, sorted, matches the run branch at `6972f6dc` (1956 names)
- [x] `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [x] `go run ./cmd/cardtown lint frd docs/architecture/engine-structs.md` passes
- [x] `git diff --stat autoloop/m3-wave-d.1...HEAD` lists only the Allowed Files
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-03 lead-architect (wave D.1 run, session 4): Written from directive #211; `ready` (a harness task skips `tests`), sonnet tier as the directive says. The directive left the method names to the task; the lead fixed them (case 2) so the review can check the diff against one table. One method beyond the directive's list, with the same intent: `Chooser(p)` reads a seat's current chooser, because `attack_reverify_test.go:84` wraps it (setup today, ADR 0011's "what tests use today to set a match up"). `doc.go` and `engine-structs.md` name the new file under ADR 0007's "docs follow" (T-0365 did the same for `look.go`). No new test and no `test(T-0368)` commit: 1956 existing tests run through `Fixture`, and the grep, the test list and `sim-compare` pin the change.
- 2026-12-03 kernel-engineer (sonnet): Added `pkg/engine/internal/access/key.go` (`Key` only) and `pkg/engine/fixture.go` (`Fixture`, `Game.Fixture`, the nine methods of case 2, one statement each). Reuse search: no existing handle for test setup; each method forwards to the existing kernel function or field, none added. `scene` gained `fx`, set in both literals (`scenario_test.go`, `harness_factions_test.go`, which now import `access`). 77 test files rewritten in place by a throwaway script (brace-matched for multi-line chooser and observer literals): `SetChooser`, `SetObserver`, `NewID`, `Place`, `Remove`, `Move`, `TakeCard`, `PutCard`, and `attack_reverify_test.go:84` now `s.fx.Chooser(0)`. Every use reached a scene, so no place needed its own `g.Fixture(access.Key{})`. `doc.go` `Files:` and `engine-structs.md` (diagram, §3 row, Scope) name the new file. Commands: the case-4 grep finds nothing; `go doc ./pkg/engine Fixture` lists 9 methods, `go doc ./pkg/engine/internal/access` only `Key`; `go test -list` gives 1956 names; `lint rules` says 59 of 62; `lint frd docs/architecture/engine-structs.md` passes; `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.1` passes byte for byte. Reviewer: spot-check the three multi-line observer rewrites (`combat_kill_test.go`, `effect_events_test.go`, `scenario_test.go`) and `gofmt` realignment of the `scene` struct fields.
- 2026-12-03 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.1` as b779f81f. Scope: 82 files, only the Allowed Files (`fixture.go`, `internal/access/key.go`, `doc.go`'s `Files:` list, `engine-structs.md`'s Scope line, diagram and §3 row, 77 `pkg/engine/*_test.go` files, this task file). `fixture.go` matches case 2's table method for method, one statement each, with no rule; `access` declares only `Key`. Verified against the diff, not the Log, with a throwaway program that reverses every rewrite of case 4 (brace-matched for the multi-line `SetChooser` and `SetObserver` calls, so the three hand-fixed observer rewrites are covered) and compares each test file with the run branch, whitespace-insensitively: all 77 files are identical to the run branch apart from the `fx` field, the two constructors and the `access` imports (a mutant of the program that skips one reversal reports 12 files differing, so it does catch a change). Gates re-run in a review worktree: the case-4 grep finds nothing; `go doc` lists the nine methods and only `Key`; `go test -list`, sorted, the same 1956 names (the only new line is `internal/access [no test files]`); `lint rules` 59 of 62; `go tool task check` exit 0; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.1` `[PASS]`. #211 applied.

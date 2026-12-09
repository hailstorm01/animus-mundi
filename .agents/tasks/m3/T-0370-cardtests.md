---
id: T-0370
title: "Card tests move to pkg/engine/cardtests (#213, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.1
status: review
branch: m3/autoloop-wave-d.1/T-0370-cardtests
depends_on: [T-0369]
claims: [package:pkg/engine/cardtests, file:pkg/engine/harness_cards_test.go, every pkg/engine/cards_*_test.go, new enginetest helpers DeployApostle CliffScene NewCaptainBoard RrScene RrGuerrillas RemnantOrdersScene SctScene NewDefileScene]
cards: []
requirements: []
---

## Goal
Board directive #213 (ADR 0011, step 5): every card test file `pkg/engine/cards_<faction>_<name>_test.go` moves by `git mv` to `pkg/engine/cardtests/<faction>_<name>_test.go`, in `package cardtests`, beside a new `doc.go`. The three card tests that call `export_test.go` names stay in `pkg/engine`. `harness_cards_test.go`'s helpers go where their users can reach them, and what is left of it becomes `cardtests/helpers_test.go`. A pure move: the same 1956 tests run, and the sims are byte-identical.

## Inputs
- Board directive #213 in `.agents/tasks/m3/BOARD.md` (on this branch): the finding and the acceptance checks.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): the layout table, "Imports" (test files dot-import `engine` and `enginetest`, and a dot import goes nowhere else) and "Where a new test goes" (a helper with a card name stays in the test package that uses it, because `enginetest` is fenced).
- ADR 0007 (`docs/architecture/decisions/0007-moves-update-every-reference.md`): every reference to a moved or renamed name or file is updated in this task, comments included, and no old name is kept (no alias, no forwarding wrapper).
- `cardtown lint rules` (T-0366) already reads `TestFR_*` from every `_test.go` under `pkg/engine`, subfolders included (`cards_path_test.go` holds one `TestFR_TGT_003_*`). `cardtown lint fences` (T-0366) already allows `cardtests` to import `engine` and `enginetest`. Its card-name check reads **every line** of `enginetest`'s non-test files, comments included, so a helper moved there names no card, not even in its doc comment.
- **The lead's survey at `02be024c`** (a throwaway `go/packages` program over the `engine_test` package, transitive through helpers; not committed):
  - Exactly three card test functions reach an `export_test.go` name, directly or through a helper: `TestCard_BrokenHornArmorer_TargetOutlivesSource` (`EffectiveState`, `FlushTriggers`, `LeaveBattlefield`, `ResolveStack`) and `TestCard_BrokenHornArmorer_TargetLeftZoneIsIllegal` (`FlushTriggers`, `ResolveStack`) in `cards_path_armorer_test.go`, and `TestCard_BlindDefile_DefileGoneBeforeResolutionKillsNothing` (`EffectiveState`, `FlushTriggers`, `LeaveBattlefield`, and `declareThen` from `harness_whitebox_test.go`) in `cards_path_defile_test.go`.
  - No top-level declaration of a card test file is used by another test file, and no card test file uses a declaration of a rule test file. Cross-file use goes only through `enginetest`, `harness_whitebox_test.go` (the Defile test above) and `harness_cards_test.go`.
  - `harness_cards_test.go`'s users:

    | Declaration | Card test users | Rule test users |
    | :--- | :--- | :--- |
    | `deployApostle` | `cards_animus_apostle_test.go` (6), `cards_animus_impossibility_test.go` (1) | `decision_source_trigger_test.go` (1) |
    | `cliffScene` | `cards_animus_cliff_test.go` (8) | `decision_source_trigger_test.go` (1) |
    | `shambler`, `putShambler` | `cards_animus_test.go`, `cards_animus_maneuvers_test.go` | none |
    | `rager`, `watchman` | `cards_headquarters_test.go`, `cards_headquarters_watchman_test.go`, `cards_concordia_enclave_test.go` (`enclaveScene`), `cards_soulless_colossus_test.go` (`cpScene`) | none |
    | `wmScene` | `cards_headquarters_watchman_test.go` (6) | `combat_kill_replaced_test.go` (1) |
    | `newCaptainBoard` | `cards_path_captain_test.go` (8) | `decision_source_trigger_test.go` (1) |
    | `rrScene` | `cards_path_reavers_rush_test.go` (3), and `rrGuerrillas` | none directly |
    | `rrGuerrillas` | `cards_path_reavers_rush_test.go` (2) | `decision_source_trigger_test.go` (1) |
    | `remnantOrdersScene` | `cards_path_remnant_test.go` (4) | `decision_source_trigger_test.go` (1) |
    | `sctScene` | `cards_path_scouting_party_test.go` (8) | `decision_source_trigger_test.go` (1) |
    | `deploySaboteur` | `cards_path_test.go` (14), `cards_path_captain_test.go` (1) | `events_test.go` (4) |
    | `deploySappers` | `cards_path_test.go`, `cards_headquarters_test.go` | none |

  - `newDefileScene` (`cards_path_defile_test.go`) is used by four tests that move and by the white-box Defile test that stays.
  - No card test file reads a path relative to its folder (`RealCard` finds `data/cards` through `runtime.Caller`, and `FixtureDir` writes a temp folder), and none has a `TestMain` or `init`.
- Five comment lines name a card test file: `cards_animus_test.go:692` and `:879` (`… from cards_path_test.go.`), `cards_concordia_dustdevil_test.go:14` (`… from cards_path_amalgam_test.go.`), `cards_path_armorer_test.go:20` (`PhalanxChooser (cards_path_phalanx_test.go)`) and `kill_cost_test.go:16` (`… tested in cards_animus_maneuvers_test.go.`). The helpers the first four name already live in `enginetest` (T-0367, T-0369).

## Acceptance Cases
No new test: every case is checked by a grep, the build, the test list, the coverage line or `sim-compare`. Write no `test(T-0370)` commit.

1. **`cardtests`.** `git mv` each `pkg/engine/cards_<rest>_test.go` (74 files) to `pkg/engine/cardtests/<rest>_test.go` (`cards_animus_test.go` → `animus_test.go`, `cards_path_test.go` → `path_test.go`, `cards_headquarters_test.go` → `headquarters_test.go`), and change its package clause to `package cardtests`. Imports stay as they are (the two dot imports, `ability`, `cards` and so on), less any the file no longer uses. A new `pkg/engine/cardtests/doc.go` (`package cardtests`) holds the package doc comment: the card tests (`TestCard_*`), one file per card or group, written from the cards' rules text on the public API, `Fixture` and `enginetest`; test files only besides this one; a card test that must call an unexported kernel declaration stays in `pkg/engine` as a white-box test (ADR 0011). → `go vet ./pkg/engine/...` passes; `go test ./pkg/engine/cardtests` passes.
2. **The white-box card tests stay.** `TestCard_BrokenHornArmorer_TargetOutlivesSource` and `TestCard_BrokenHornArmorer_TargetLeftZoneIsIllegal` stay in `pkg/engine/cards_path_armorer_test.go`, and `TestCard_BlindDefile_DefileGoneBeforeResolutionKillsNothing` in `pkg/engine/cards_path_defile_test.go`, each with its `// Covers:` line, unchanged except case 3's `NewDefileScene` call. Move the file with `git mv` (so history follows the larger part), then recreate the old path holding only those functions, in `package engine_test`, with a file comment that names the card, says its other tests are in `cardtests/path_armorer_test.go` (or `path_defile_test.go`), and says these call `export_test.go` names, so they are white-box and stay in `pkg/engine` (ADR 0011). The moved file keeps its rules-text comment and loses the white-box functions. → `git ls-files 'pkg/engine/cards_*_test.go'` lists exactly those two files; `git grep -c '^func Test' -- pkg/engine/cards_path_armorer_test.go pkg/engine/cards_path_defile_test.go` gives 2 and 1.
3. **Helpers with users on both sides go to `enginetest`, with their card names as parameters.** `deployApostle`, `cliffScene`, `newCaptainBoard`, `rrScene`, `rrGuerrillas`, `remnantOrdersScene`, `sctScene` and `newDefileScene` move to `enginetest`, exported by upper-casing, each card-name literal in the body replaced by a `string` parameter, placed right after the leading `t` or `s`, and nothing else in the body changed:

   | New declaration | File | Each caller passes |
   | :--- | :--- | :--- |
   | `func DeployApostle(s *Scene, apostle string) *engine.Instance` | `factions.go` | `"Infested Apostle"` |
   | `func CliffScene(t *testing.T, cliff string, n int) (*Scene, *engine.Asset, []*engine.Instance)` | `factions.go` | `"Cliff of Portents"` |
   | `func NewCaptainBoard(s *Scene, captain string) CaptainBoard` | `path.go`, after `CaptainBoard` | `"Devilhorn Captain"` |
   | `func RrScene(t *testing.T, rush string) (*Scene, *engine.Instance)` | `path.go`, before `RrZoneAsks` | `"Reaver's Rush"` |
   | `func RrGuerrillas(t *testing.T, rush, guerrillas string, ans engine.Answer) (*Scene, *engine.Card, *engine.Asset)` (calls `RrScene(t, rush)`) | `path.go`, after `RrScene` | `"Reaver's Rush", "Devilhorn Guerrillas"` |
   | `func RemnantOrdersScene(t *testing.T, orders, remnant string, opt engine.Answer) (*Scene, *engine.Instance, *engine.Instance, []*engine.Instance)` | `path.go`, after `RemnantChooser` | `"Improvised Orders", "Eerie Remnant"` |
   | `func SctScene(t *testing.T, party string, deckOf func(s *Scene) []*engine.Card, look []string, setup func(s *Scene)) (*Scene, []*engine.Instance, *engine.Instance)` | `path.go`, after `SctScript` | `"Devilhorn Scouting Party"` |
   | `func NewDefileScene(t *testing.T, defile string) (*Scene, *engine.Asset, *engine.Asset)` | `path.go` | `"Blind Defile"` |

   Each caller passes the card name as a string literal, in the card test files and the rule test files alike. Each doc comment keeps its sense but names no card (say "the card named apostle" or "the Captain named captain", as `CaptainBoard`'s comment already says "the Captain"); `newDefileScene`, which had none, gets one. `go run ./cmd/cardtown lint fences` checks this. → `git grep -n -w -E 'deployApostle|cliffScene|newCaptainBoard|rrScene|rrGuerrillas|remnantOrdersScene|sctScene|newDefileScene' -- pkg` finds nothing.
4. **Two helpers whose parameterized form `enginetest` already has are deleted.** `wmScene(t)` is `HqScene(t, watchman, rager)`, and `deploySaboteur(s)` is `DeployPath(s, "Saboteur", 3)`. A copy taking the names as parameters would be a forwarding wrapper of `HqScene` or `DeployPath` (ADR 0007), so neither moves: every call is replaced by its body. In card test files: `HqScene(t, watchman, rager)` and `DeployPath(s, "Saboteur", 3)` (with the caller's own variable for `s`). In `combat_kill_replaced_test.go`: `HqScene(t, "Eternal Watchman", "Animoceps Rager")`. In `events_test.go`: `DeployPath(s, "Saboteur", 3)`. → `git grep -n -w -E 'wmScene|deploySaboteur' -- pkg` finds nothing.
5. **Helpers only card tests use go to `cardtests/helpers_test.go`.** `shambler`, `putShambler`, the `rager` and `watchman` constants and `deploySappers` are all that is left in `harness_cards_test.go` once cases 3 and 4 are done. `git mv` it to `pkg/engine/cardtests/helpers_test.go`, change its package clause to `package cardtests`, and give it a one-line file comment: helpers that only card tests use and that name a card, so they can't go to `enginetest` (ADR 0011). The five declarations stay byte for byte, comments included. → `git ls-files pkg/engine/harness_cards_test.go` lists nothing.
6. **Comments that name a moved file follow it (ADR 0007).** In the moved `cardtests/animus_test.go` (both lines, old 692 and 879) and `cardtests/concordia_dustdevil_test.go` (old line 14), `from cards_path_test.go` and `from cards_path_amalgam_test.go` become `from enginetest`. In the moved `cardtests/path_armorer_test.go` (old line 20), `PhalanxChooser (cards_path_phalanx_test.go)` becomes `PhalanxChooser (enginetest)`. In `pkg/engine/kill_cost_test.go:16`, `cards_animus_maneuvers_test.go` becomes `cardtests/animus_maneuvers_test.go`. Rewrap a comment line only if `gofmt` needs it. → `git grep -n -E 'cards_(animus|concordia|path|soulless|headquarters)[a-z_]*_test\.go' -- pkg` finds nothing.
7. **Nothing else moves or changes behavior.** No kernel non-test file and no `enginetest` declaration other than case 3's changes. No `Test*` function changes beyond case 3's calls, case 4's replacements and the move itself, and no test is added or removed. `go test -list '.*' ./pkg/engine/...`, keeping the lines that start with `Test`, sorted, gives the same 1956 names as `autoloop/m3-wave-d.1` at `02be024c`. `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` `go tool task sim-compare -- autoloop/m3-wave-d.1` passes.

## Allowed Files
- `pkg/engine/cardtests/*_test.go` (the 74 moved files and the new `helpers_test.go`) and `pkg/engine/cardtests/doc.go` (new)
- `pkg/engine/cards_path_armorer_test.go`, `pkg/engine/cards_path_defile_test.go` (recreated, case 2)
- `pkg/engine/harness_cards_test.go` (moved to `cardtests/helpers_test.go`, case 5)
- `pkg/engine/enginetest/factions.go`, `pkg/engine/enginetest/path.go` (case 3 only)
- `pkg/engine/decision_source_trigger_test.go`, `pkg/engine/combat_kill_replaced_test.go`, `pkg/engine/events_test.go` (case 3 and 4 call sites only), `pkg/engine/kill_cost_test.go` (line 16 only). The move exception applies (D2.4, ADR 0007): files that change only to follow the move don't count toward the four.
- This task file (status and Log)

## Done When
- [ ] The greps and `git ls-files` checks of cases 2 to 6 give what they say
- [ ] `git diff --stat autoloop/m3-wave-d.1...HEAD` lists only the Allowed Files, and no kernel non-test file
- [ ] `go test -list '.*' ./pkg/engine/...`, `Test` lines sorted, matches the run branch at `02be024c` (1956 names)
- [ ] `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [ ] `go run ./cmd/cardtown lint fences` passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-09 lead-architect (wave D.1 run, session 6): Written from directive #213; `ready` (a harness task skips `tests`), sonnet tier as the directive says. The directive left the helpers' sorting to the task; the lead's `go/packages` survey (Inputs) fixed it. Beyond the directive's text, with the same intent: `newDefileScene` is needed by a moving test and by the white-box one that stays, so it goes to `enginetest` like a helper rule tests share (case 3); `wmScene` and `deploySaboteur` are deleted rather than moved, because their parameterized forms are `HqScene` and `DeployPath` (case 4, ADR 0007); `harness_cards_test.go` keeps only card-test helpers and becomes `cardtests/helpers_test.go` (case 5), which leaves nothing of it for #214; and five comment lines that name a card test file follow (case 6). Suggested order, so the tree compiles at each step: (a) in `pkg/engine`, add case 3's helpers to `enginetest` and switch every caller, apply case 4, and delete the old helpers; (b) split the two white-box tests out (case 2); (c) `git mv` the card files and `harness_cards_test.go` (as `cardtests/helpers_test.go`), change the package clauses, add `doc.go`, and drop imports `go vet` reports unused.
- 2026-12-09 kernel-engineer (sonnet): Implemented cases 1 to 6. Reuse search: `HqScene` and `DeployPath` already exist in `enginetest`, so `wmScene` and `deploySaboteur` are deleted and their calls replaced by the bodies (case 4); the other eight helpers moved to `enginetest` (`DeployApostle`, `CliffScene` in `factions.go`; `NewCaptainBoard`, `RrScene`, `RrGuerrillas`, `RemnantOrdersScene`, `SctScene`, `NewDefileScene` in `path.go`) with card names as parameters and no card name in any comment. 74 `cards_*_test.go` files `git mv`ed to `cardtests/` (package clause `cardtests`), `harness_cards_test.go` to `cardtests/helpers_test.go` (shambler, putShambler, rager/watchman, deploySappers unchanged), new `cardtests/doc.go`. The three white-box tests stay in recreated `cards_path_armorer_test.go` (2 tests) and `cards_path_defile_test.go` (1 test, `NewDefileScene(t, "Blind Defile")`). The `Covers:` line of the Defile test: that function had none, none added. Five comment lines updated (case 6); `cards_path_defile_test.go` lost its now unused dot import of `engine`. Commands: `go vet ./pkg/engine/...` ok; case 2/3/4/6 greps and `git ls-files` give the stated results; sorted `go test -list` Test names diff empty vs names-before.txt (1956); `lint rules` says 59 of 62; `lint fences` passes; `go tool task check` rc 0; `go tool task sim-compare -- autoloop/m3-wave-d.1` PASS. Reviewer: check the rewritten doc comments in `enginetest` and that `git diff -M` shows moved files changing only the package clause (and call-site edits).

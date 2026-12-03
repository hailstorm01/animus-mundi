---
id: T-0367
title: "Shared engine test helpers move into harness files, and the scene's stray methods follow (#210, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.1
status: review
branch: m3/autoloop-wave-d.1/T-0367-shared-test-helpers
depends_on: [T-0366]
claims: [file:pkg/engine/harness_*_test.go, test helpers shared across engine test files, methods on scene outside scenario_test.go]
cards: []
requirements: []
---

## Goal
Board directive #210 (ADR 0011, step 2): every top-level declaration in a `pkg/engine` test file that another test file uses moves, under its own name, into `pkg/engine/harness_<topic>_test.go` files beside `scenario_test.go`. Methods on the scene follow their type, so #212 can move the harness to `enginetest` without leaving a method behind. A pure move inside `package engine`: no non-test file changes, no test changes behavior, and the same tests run.

## Inputs
- Board directive #210 in `.agents/tasks/m3/BOARD.md` (on this branch): the finding, the file naming and the acceptance.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): `enginetest` holds every helper used by more than one test file and no card name; a helper used by one file stays with it. ADR 0007 (`docs/architecture/decisions/0007-moves-update-every-reference.md`): no alias or forwarding wrapper, every reference follows.
- Design note: `docs/architecture/m3-full-catalog.md`, Deliverable 5b.
- Directives #212 to #214 (the next steps), which this task prepares for: #212 makes every engine test file `package engine_test` and moves `scenario_test.go` and the harness files except `harness_cards_test.go` into `pkg/engine/enginetest`.
- The lead's listing (a throwaway, type-checked program in the session scratch folder, not committed): at `c56572db`, 311 declarations in 91 test files are used by another test file; 11 of them name a card; and 55 methods on `*scene` are declared outside `scenario_test.go`, in 42 files (`-mode strays` below).

## Acceptance Cases
No new test: every case is checked by the lead's listing, a grep, the test list or `sim-compare`. Write no `test(T-0367)` commit. Checking program (the lead's, read-only for you; `<wt>` is your worktree):
`C:/Users/blade/AppData/Local/Temp/wave-run/autoloop-m3-wave-d.1/20261203-145345-3/xuse/xuse.exe -dir <wt>/pkg/engine -repo <wt> [-mode violations|strays|cards]`. It prints one line per problem and a count on stderr. It reads only `package engine` files of the folder.

1. **Shared helpers live in harness files.** Every top-level declaration (func, method, type, var, const) of a `pkg/engine/*_test.go` file that another file of the package uses moves, under its own name, with its doc comment and body unchanged, to a new `pkg/engine/harness_<topic>_test.go` (events and recorders, hand and piles, maneuvers and activation, targeting and choosers, damage and combat, triggers, and so on; your choice of topics), each under about 400 lines. Moving one declaration may make another shared (the moved one uses a helper that stays): move that one too, until nothing is left. A type moves with all its methods. `scenario_test.go` doesn't change. Helpers used by one file stay in it. → `xuse -mode violations` prints nothing (`0 cross-file declarations`).
2. **The scene's methods sit with the scene.** A method on a type declared in `scenario_test.go` or a harness file (today only `*scene`; also any type that case 1 moves, such as `recorder`, `arena`, `sides`) is declared in `scenario_test.go` or a harness file other than `harness_cards_test.go`, because #212 can't leave a method outside its type's package. For each of the 55 methods `-mode strays` lists today:
   - used by more than one file, and naming no card (case 3): it moves as a method to a harness file, under case 1;
   - otherwise (one file uses it, or it names a card): it becomes a plain function under the same name, in the file it goes to under case 1 or 3 (or stays in, when one file uses it), with the receiver as its first parameter, `func (s *scene) cpAttack(x T) U` → `func cpAttack(s *scene, x T) U`, and its body unchanged. Every call `s.cpAttack(a)` becomes `cpAttack(s, a)` (`gofmt -r` does this per method). Two names clash with a type of the same name and are the only renames: `(*scene).captainBoard` (`cards_path_captain_test.go`, names *Devilhorn Captain*, used by `decision_source_trigger_test.go`) becomes `newCaptainBoard(s *scene)` in `harness_cards_test.go`, which then also holds the `captainBoard` type (case 1's closure); `(*scene).zoneBoard` (`zone_filter_test.go`, one file) becomes `newZoneBoard(s *scene)` there. `(*scene).wantPower` (`aura_test.go`, shared) stays a method, so it doesn't clash with the function `wantPower` (`opponent_turn_duration_test.go`). If any other name clashes, stop and report (`blocked`) rather than rename. → `xuse -mode strays` prints nothing (`0 stray methods`).
3. **Card names stay out of what #212 moves.** A declaration of case 1 whose lines (doc comment included) name a card the way `cardtown lint fences` matches card names (word sequence, any case: `xuse` prints the card in the fourth column of `-mode all`), or that uses such a declaration, goes to `harness_cards_test.go` instead of a topic file. At `c56572db` the direct ones are `deployApostle`, `cliffScene`, `putShambler`, `rager`, `watchman`, `captainBoard`, `rrGuerrillas`, `remnantOrdersScene`, `sctScene`, `deploySaboteur` and `deploySappers`. → `xuse -mode cards` prints nothing (`0 card-fence problems in harness files`: no harness file but `harness_cards_test.go` names a card or uses a `harness_cards_test.go` declaration).
4. **Tests don't change.** No `Test*` function changes, except the call rewrites of case 2, and no test is added or removed: `go test -list '.*' ./pkg/engine/...`, sorted, gives the same 1956 names as `autoloop/m3-wave-d.1` at `c56572db`. No file outside `pkg/engine/*_test.go` and this task file changes (`git diff --stat autoloop/m3-wave-d.1...HEAD` lists nothing else). No test file is deleted. A file left with no declarations but its imports can't exist, because each source file keeps its tests.
5. **Gates.** `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`; `go vet ./pkg/engine/...` and `gofmt -l pkg/engine` are clean (goimports-style unused imports removed from the files helpers left); `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (byte for byte; no non-test file changed).

You may write a throwaway rewriting program in your own scratch folder (outside the worktree, never committed), for example with `go/ast` and `go/printer` or `gofmt -r`. Keep each moved declaration's text byte for byte, comments included.

## Allowed Files
- `pkg/engine/harness_*_test.go` (new files only)
- `pkg/engine/*_test.go`: only to remove the declarations that move, to convert and call the methods of case 2, and to drop imports the removals leave unused. `scenario_test.go` doesn't change.
- This task file (status and Log)

No non-test file changes. The move exception (D2.4, ADR 0007) applies: the test files that only lose a declaration or follow a conversion don't count toward the four.

## Done When
- [ ] `xuse -mode violations`, `-mode strays` and `-mode cards` each print nothing (case 1 to 3)
- [ ] `go test -list '.*' ./pkg/engine/...`, sorted, matches the run branch (1956 names)
- [ ] `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [ ] `git diff --stat autoloop/m3-wave-d.1...HEAD` lists only `pkg/engine/*_test.go` files and this task file
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-03 lead-architect (wave D.1 run, session 3): Written from directive #210; `ready` (a harness task skips `tests`), sonnet tier as the directive says. Sized with a type-checked listing of cross-file uses at `c56572db` (the program the Acceptance Cases name): 311 shared declarations in 91 files, 11 naming a card. One case beyond the directive's text, with the same intent (case 2): 55 methods on `*scene` sit outside `scenario_test.go`, and #212 can't leave a method on `Scene` outside `enginetest`. The shared ones move with the harness; the one-file and card-naming ones become functions under the same name (ADR 0011: a one-file helper stays with its test, and a card-naming one can't enter `enginetest`). That is a signature change with every call updated in the same task (ADR 0007), done here so #212 stays a package move. The lead checked the 55 names against the package: two would clash with a type (`captainBoard`, `zoneBoard`) and get a `new` prefix; nothing else clashes. No new test and no `test(T-0367)` commit: the listing, the test-name list and `sim-compare` pin the move.
- 2026-12-03 kernel-engineer (sonnet): Moved 323 declarations from 91 test files into 11 new `pkg/engine/harness_<topic>_test.go` files (cards, choosers, combat, events, factions, maneuvers, path, piles, replacement, targeting, triggers; 126 to 365 lines each). 311 were directly shared; 12 more followed by closure (a moved declaration used one that stayed, or a type's methods, or a card-fence dependency such as `shambler`, `wmScene`, `rrScene`). A grouped `var (...)`/`const` declaration moves whole when one of its names is shared. Method-to-function: 18 `*scene` methods became functions with the receiver first (17 in place in their file, plus `captainBoard` renamed `newCaptainBoard` in `harness_cards_test.go`); `zoneBoard` is among the 17 and became `newZoneBoard`; the other 37 shared, card-free methods moved as methods. Every call was rewritten (`s.x(a)` to `x(s, a)`), nested calls included. Done by a throwaway go/ast + go/types program (scratch, not committed): text of each declaration copied from the source bytes, with only the call rewrites and the method header changed. Unused imports dropped, all touched files gofmt-formatted. No name clash other than the two renames. Verification (in the task worktree): `xuse -mode violations`, `-mode strays`, `-mode cards` print 0 each; `go test -list '.*' ./pkg/engine/...` sorted equals the run branch's apart from the timing in the two `ok` lines (the 1956 test names are identical); `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`; `go vet ./pkg/engine/` and `gofmt -l pkg/engine` clean; `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.1` passes; `git diff --stat autoloop/m3-wave-d.1` shows only `pkg/engine/*_test.go` files and this task file. Reviewer: check the convert-in-place list (`git diff` call-site changes) and the whole-group moves.

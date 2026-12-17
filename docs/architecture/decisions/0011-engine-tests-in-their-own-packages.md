# 0011. Engine scenario tests live in their own packages, on one exported harness

- **Status:** Accepted
- **Date:** 2026-12-03

## Context

At the end of M3 wave D, `pkg/engine` holds 28 kernel files and 186 test files (about 48,000 test lines against 6,000 kernel lines). The kernel's files are hard to find among them (user, 2026-12-03). Every test is an internal test (`package engine`), so Go doesn't let one move to another folder as it is:

- The scene harness in `scenario_test.go` reaches into the kernel: `newID`, `placeOnBattlefield` and `g.choosers`.
- 97 test files call unexported kernel code. Most of them only set a match up: they swap `g.choosers` or `g.obs`, put an asset on the battlefield, move a card between piles, or remove or move an asset "in response". About 25 call kernel steps directly (`choose`, `resolveStack`, `flushTriggers`, `effectiveState`, `deathSweep`, `askFor`, `runStep`, `emitAction`, `loadCards`, `sheetErrors` and others). These are white-box tests of the kernel's parts.
- About 300 helpers are declared in one test file and used in others (`inHand` in `trigger_test.go`, `eventsOfKind` and `recorder` in `events_test.go`, `enactAction` in `maneuver_test.go`, and so on).

Three forms were considered:

- **Editor-only** (fold tests in VS Code): nothing moves, but agents, `git grep` and `rg` still see one folder of 214 files.
- **Merge test files:** fewer files, but the build loop gives each task its own new test file, which keeps tasks from editing the same file. Merging would undo that.
- **Separate packages on an exported harness** (this decision).

## Decision

**Layout.**

| Path | Holds | Package |
| :--- | :--- | :--- |
| `pkg/engine` | The kernel, plus the white-box tests: test functions that call an unexported kernel declaration other than through `Fixture`, or a test of the kernel function that a `Fixture` method reaches. | `engine`; tests `engine_test` |
| `pkg/engine/export_test.go` | The unexported kernel declarations that the white-box tests call, exposed to `engine_test` (the standard Go idiom). | `engine` (test builds only) |
| `pkg/engine/internal/access` | `Key`, a type that only packages under `pkg/engine/` can name. | `access` |
| `pkg/engine/enginetest` | The scenario harness: the scene, card builders, real-card loading, the scripted chooser, the recorder and every helper used by more than one test file, unless only card tests use it. Non-test files, no card names (the card-name fence covers it, like `pkg/view/viewtest`). | `enginetest` |
| `pkg/engine/ruletests` | Rule scenario tests (`TestFR_*` and the other non-card tests), each file keeping its name. A `doc.go` and test files only. | `ruletests` |
| `pkg/engine/cardtests` | Card tests (`TestCard_*`), one file per card or group as today. `cards_<faction>_<name>_test.go` becomes `<faction>_<name>_test.go`. A `doc.go` and test files only. | `cardtests` |

**The setup handle.** `func (g *Game) Fixture(access.Key) *Fixture` in a new kernel file `fixture.go`. A `Fixture` puts a match into a state without the rules. It holds only what tests use today to set a match up: place an asset on the battlefield, move a card between piles, remove or move an asset on the battlefield, set a seat's `Chooser`, and set the `Observer`. Each method calls the kernel's existing unexported function and adds no rule. A rule step (resolve, flush, sweep, choose, deal damage, deploy, attack, draw, exhaust) never goes on `Fixture`: a test that needs one is a white-box test. `Fixture` is an access gate for code that stays where it is, not a moved declaration, so ADR 0007's ban on forwarding wrappers doesn't apply to it. The same holds for `export_test.go`.

**Imports.** Test files in `ruletests`, `cardtests` and `pkg/engine` (`engine_test`) dot-import `engine` and `enginetest`, so `PlayerID`, `ZoneMainTheater` and the harness read as they do today. A dot import goes nowhere else. Harness names are exported (`newScene` becomes `NewScene`, `s.put` becomes `s.Put`). Every reference is renamed in the same task, with no old name kept (ADR 0007).

**Where a new test goes.** A rule test goes in `ruletests`, and a card test in `cardtests`. A helper that a second test file needs moves to `enginetest` in the task that adds the second user. A helper that only card tests use goes in `cardtests/helpers_test.go` instead, however many card test files share it, and moves to `enginetest` in the task that gives it a user outside `cardtests`. A helper with a card name stays in the test package that uses it, because `enginetest` is fenced. New white-box tests are written only when the public API and `Fixture` can't reach the behavior, and only by the engineer in a task that names them.

## Consequences

- `pkg/engine` lists the kernel, `export_test.go` and about 25 white-box test files.
- Rule and card tests can use only the public API, `Fixture` and the harness. The compiler now enforces the "independent oracle" rule that `rules-test-author` follows today by instruction.
- `cardtown lint rules` reads `TestFR_*` from every `_test.go` under `pkg/engine`, not only the top folder. `cardtown lint fences` allows the import of the two new non-test packages: `enginetest` imports `engine`, `ability` and `internal/access`, and `engine` imports `internal/access`.
- The persona skills and the task template name the new paths: `rules-test-author`'s read and write lists, `kernel-engineer`'s "Helpers Needed" (now `pkg/engine/enginetest`), and `lead-architect` D5.1. That is `workflow-steward`'s change, and it lands before the next wave writes a test.
- Revisit this if `Fixture` grows a method that isn't setup, or if white-box tests grow back past a few dozen files.

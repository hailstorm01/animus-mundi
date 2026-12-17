---
id: T-0372
title: "pkg/sim's tests use enginetest, and their copy of the engine harness goes (#216, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0372-sim-tests-use-enginetest
depends_on: [T-0369]
claims: [file:pkg/sim/helpers_test.go]
cards: []
requirements: []
---

## Goal
Board directive #216 (structural review 21, finding 1): `pkg/sim`'s tests set a match up through `pkg/engine/enginetest`, the one harness, and the copies of its card builders and scene in `pkg/sim` are deleted. No behavior changes: the same 64 tests pass, and no non-test file changes.

## Inputs
- Board directive #216 in `.agents/tasks/m3/BOARD.md` (on this branch).
- `pkg/sim/helpers_test.go` (the copies) and `pkg/engine/enginetest/scene.go` and `piles.go` (the originals: `Hq`, `Unit`, `Structure`, `Scene`, `NewScene`, `DeckHQ`, `DeckCard`). `go doc ./pkg/engine/enginetest Scene` lists the methods.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): outside `pkg/engine`'s own test packages, `enginetest` is a normal import, never a dot import. ADR 0007: no alias or forwarding wrapper keeps an old name.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0372)` commit. Make all the edits in one `feat(sim): … (T-0372)` commit.

1. **The copies go.** `pkg/sim/helpers_test.go` keeps only `writeDeckFile`, its body unchanged, and the three imports it uses (`os`, `path/filepath`, `testing`). `hq`, `unit`, `structure`, `deckHQ`, `deckCard`, the type `scene`, `newScene` and the methods `id`, `put` and `give` are deleted. The file's opening comment is replaced by a doc comment on `writeDeckFile` that says it is a copy of the helper in `pkg/engine/ruletests/deck_load_test.go`, which is unexported test code there.
2. **Every call site uses `enginetest`.** Add `"animus-mundi/pkg/engine/enginetest"` to the imports, beside `"animus-mundi/pkg/engine"`, in the six files below, and rewrite each reference, arguments unchanged:

   | Old | New |
   | :--- | :--- |
   | `unit(…)`, `structure(…)`, `hq(…)` | `enginetest.Unit(…)`, `enginetest.Structure(…)`, `enginetest.Hq(…)` |
   | `deckHQ(…)`, `deckCard(…)` | `enginetest.DeckHQ(…)`, `enginetest.DeckCard(…)` |
   | `newScene(t)`, `*scene` | `enginetest.NewScene(t)`, `*enginetest.Scene` |
   | `s.g` | `s.G` |
   | `s.put(…)`, `s.give(…)` | `s.Put(…)`, `s.Give(…)` |

   The files: `decks_test.go` (2 calls), `monitor_damage_test.go`, `monitor_keywords_test.go`, `monitor_test.go`, `playout_test.go` and `policy_test.go` (most of them). Three things with a similar name are not references, and stay: `scene`, the local function variable in `TestProgress_ActivationIsAnAct` (only its result type changes); `hq`, the named result of `deckNames` in `decknames_test.go`; and `s`, where it is a seed or a snapshot and not a scene (`TestProgress_Case1_LegalOnly`, `activationCounter.Settled`, `monitor_test.go`).
3. **`inDiscard` in `policy_test.go` goes too.** It is a copy of `Scene.InDiscard`, and it calls the deleted `s.id`. Delete it and its doc comment. In `TestProgress_DiscardDeployBudgets`, `inst := inDiscard(s, revenant(nil))` becomes `inst := s.InDiscard(0, revenant(nil))[0]`, and `inDiscard(s, c)` becomes `s.InDiscard(0, c)`.
4. **Nothing else changes.** No assertion, seed, loop bound, comment or test name changes, and no file outside `pkg/sim/*_test.go`. `gofmt` may realign trailing code.

## Allowed Files
Test files only, each edited as the cases above say:
- `pkg/sim/helpers_test.go`
- `pkg/sim/decks_test.go`, `pkg/sim/monitor_damage_test.go`, `pkg/sim/monitor_keywords_test.go`, `pkg/sim/monitor_test.go`, `pkg/sim/playout_test.go`, `pkg/sim/policy_test.go`
- This task file (status and Log)

## Done When
`go test ./pkg/sim` takes about two minutes, as it does today, so `check` takes longer than that.
- [x] `git grep -n -F -e 'func (s *scene)' -e 'func newScene' -e 'func hq(' -e 'func unit(' -e 'func inDiscard' -- pkg/sim` finds nothing
- [x] `git grep -n -w -F -e 's.g' -e 'newScene' -e 's.put' -e 's.give' -- pkg/sim` finds nothing
- [x] `go test -list '.*' ./pkg/sim` lists the same 64 test names as the run branch
- [x] `go test ./pkg/sim` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 1): Written from directive #216, first in board order; `ready` (a harness task skips `tests`). Flash: the edits are mechanical. The lead dry-ran them in a scratch worktree (not committed): `go vet` and `go test ./pkg/sim` pass, with the same 64 names. Beyond the directive's text, with the same intent: `policy_test.go`'s `inDiscard` goes, because it is another copy (`Scene.InDiscard`) and calls the deleted `s.id` (case 3). IDs now come from the game's own counter, not from 100001; no `pkg/sim` test reads an ID's value. The search for other copies found the same hand-written scene and `put` in `pkg/view/view_test.go`, which the review didn't list. This task keeps it, so #224 goes on the board (D2.3).
- 2026-12-16 kernel-engineer: Commit `3b23b912` removes the copied engine harness from `pkg/sim` and switches all call sites to `pkg/engine/enginetest` (normal import, ADR 0011; no aliases or wrappers, ADR 0007). Changed: (1) `pkg/sim/helpers_test.go` deletes `hq`, `unit`, `structure`, `deckHQ`, `deckCard`, `scene`, `newScene`, `id`, `put` and `give`, keeps `writeDeckFile` unchanged with `os`, `path/filepath` and `testing`, and replaces the opening comment with a doc comment on `writeDeckFile` noting it copies the unexported helper in `pkg/engine/ruletests/deck_load_test.go`; (2) `decks_test.go`, `monitor_damage_test.go`, `monitor_keywords_test.go`, `monitor_test.go`, `playout_test.go` and `policy_test.go` import `"animus-mundi/pkg/engine/enginetest"` beside `"animus-mundi/pkg/engine"` and rewrite references to `enginetest.Unit`, `enginetest.Structure`, `enginetest.Hq`, `enginetest.DeckHQ`, `enginetest.DeckCard`, `enginetest.NewScene`, `*enginetest.Scene`, `s.G`, `s.Put` and `s.Give` (`scene` local func variable in `TestProgress_ActivationIsAnAct`, `hq` named result in `decknames_test.go`, and non-scene `s` variables unchanged); (3) `policy_test.go` deletes `inDiscard` and its doc comment and rewrites the two calls in `TestProgress_DiscardDeployBudgets` to `s.InDiscard(0, revenant(nil))[0]` and `s.InDiscard(0, c)`. Reused existing `enginetest` declarations (`scene.go`, `piles.go`); added no new helpers. Verification: both `git grep` checks returned no matches (exit 1); `go test -list '.*' ./pkg/sim` listed the identical 64 test names; `go test ./pkg/sim` passed (124.3s); `go tool task check` passed (gofmt, `go vet`, all tests, `cardtown lint --all`); `go tool task sim-compare -- autoloop/m3-wave-d.2` passed byte for byte.
- 2026-12-16 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as 98745751. Scope: only Allowed Files changed, in one `feat(sim)` commit (3b23b912), with no test commit, as the task said. Verified against the diff, not the Log: the engineer's seven files are identical to the lead's own dry run of the same edits, except for the wording of `writeDeckFile`'s doc comment. So no assertion, seed, bound or test name changed, and `decknames_test.go` is untouched. Reuse: every call goes to an existing `enginetest` declaration, with no alias or wrapper (ADR 0007); `pkg/view`'s copy is #224. Gates re-run in a review worktree: both greps find nothing; the same 64 test names (the dry run's list against the run branch's); `go tool task check` exit 0; `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #216 applied.

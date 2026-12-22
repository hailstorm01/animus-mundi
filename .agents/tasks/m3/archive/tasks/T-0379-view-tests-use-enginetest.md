---
id: T-0379
title: "pkg/view's tests use enginetest's scene, and their copy of it goes (#224, harness, flash)"
kind: harness
tier: flash
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0379-view-tests-use-enginetest
depends_on: [T-0372, T-0378]
claims: [file:pkg/view/view_test.go, helper:enginetest.SceneOf]
cards: []
requirements: []
---

## Goal
Board directive #224: `pkg/view`'s tests set a match up through `pkg/engine/enginetest`, the one harness, and their own `scene` type with its `id`, `inst` and `put` is deleted. No behavior changes: the same 31 tests pass, and the only non-test-file change is one constructor in `enginetest`.

## Inputs
- Board directive #224 in `.agents/tasks/m3/BOARD.md` (on this branch).
- `pkg/view/view_test.go:37-92` (the copy) and `pkg/engine/enginetest/scene.go` (the original: `Scene`, `sceneWith`, `Put`, `Give`, `OnTop`, `InDiscard`).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): here `enginetest` is a normal import, never a dot import. ADR 0007: no alias or forwarding wrapper keeps an old name.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0379)` commit. Make all the edits in one `feat(view): … (T-0379)` commit.

1. **One constructor wraps a game.** In `pkg/engine/enginetest/scene.go`, right after `sceneWith`, add the function below. `sceneWith` ends with `return SceneOf(t, g)` in place of its own `Scene` literal.

   ```go
   // SceneOf wraps g, a match the test started itself with engine.NewGame, in a
   // Scene. NewScene and HqScene are for a test that needs no match of its own.
   func SceneOf(t *testing.T, g *engine.Game) *Scene {
   	return &Scene{T: t, G: g, Fx: g.Fixture(access.Key{})}
   }
   ```
2. **The copy goes.** In `pkg/view/view_test.go`, delete the type `scene` with its comment and the methods `id`, `inst` and `put`. `newScene` keeps its body and comment, but returns `*enginetest.Scene` and ends with `return enginetest.SceneOf(t, g)`. The two `&scene{g: g, nextID: 100000}` literals (`TestView_ActivatedAbilityItemShowsItsTargets`, `TestView_SearchInAGameStaysPrivate`) become `enginetest.SceneOf(t, g)`. `contentScene` embeds `*enginetest.Scene`, built with `&contentScene{Scene: newScene(t)}`. `testHQ` and `testUnit` stay as they are. Add the import `"animus-mundi/pkg/engine/enginetest"` after `"animus-mundi/pkg/engine/ability"`.
3. **Two small functions take the place of the deleted methods,** in `view_test.go` before `mustJSON`:

   ```go
   // loose is a new instance of c, owned by p, that is in no zone.
   func loose(s *enginetest.Scene, p engine.PlayerID, c *engine.Card) *engine.Instance {
   	return &engine.Instance{ID: s.Fx.NewID(), Card: c, Owner: p}
   }

   // hasNumber reports whether js contains n as a whole number. The IDs in a scene
   // are small, so a plain substring search would find one inside another number.
   func hasNumber(js string, n int) bool {
   	return regexp.MustCompile(fmt.Sprintf(`\b%d\b`, n)).MatchString(js)
   }
   ```
4. **Names, in all four test files** (`view_test.go`, `chosen_test.go`, `stack_label_test.go`, `yield_test.go`): `s.g` becomes `s.G`, and `s.put(…)` becomes `s.Put(…)`, arguments unchanged.
5. **Cards are put in piles by the harness.** In `view_test.go`, each `s.inst(p, card)` becomes one of these, with the same card:

   | Where | Becomes |
   | :--- | :--- |
   | `newContentScene`: `p0Hand`, and both `p1Hand` cards | `s.Give(p, card)`; the assignments to `p0.Hand` and `p1.Hand` go |
   | `newContentScene`: the two deck loops | `s.OnTop(p, card)` in the same loop, in place of the `append` |
   | `newContentScene`: "Alpha Fallen", "Beta Fallen" | `s.InDiscard(p, card)`, in place of the assignment |
   | `newContentScene`: "Beta Incoming" (in no zone) | `loose(s.Scene, 1, card)` |
   | "Card In Pile" (two tests) | `inPile := s.InDiscard(0, card)[0]`; the next `Discard = …{inPile}` line goes |
   | "Card Gone From Piles" (two tests), both "Alpha Volley" cards, "Maneuver In Question" (in no zone) | `loose(s, 0, card)` |
   | `TestView_EnactedManeuverEndsInItsOwnersDiscard` | `s.OnTop(0, card)` for "Drawn Card", with no `deckCard` variable; `mInst := s.Give(0, maneuverCard)`; the `Deck = …` and `Hand = …` lines go |
   | `TestView_HandCardShowsItsLowerCost` | `s.Give(0, cards["Boneyard Amalgam"])`, then one `s.InDiscard(0, …)` with `cards["Saboteur"]` three times; the loop and `p0` go |
   | `TestView_SearchInAGameStaysPrivate` | `g.Players[0].Deck = nil`, then one `s.OnTop(0, …)` with the three "Alpha Search" cards in the same order |
6. **Face-down assets are placed by the harness.**
   - `TestView_Case2_FaceDown`: `fd` stays a literal, because the test needs the instance ID 424242, but its ID is `s.Fx.NewID()`, it sets no `Zone`, and `s.Fx.Place(fd, engine.ZoneMainTheater)` takes the place of the `append`.
   - `TestView_FaceDownAssetHidesItsText`, and `TestView_AssetShowsItsPrintedYields` in `yield_test.go`: `fd := s.Put(0, engine.ZoneMainTheater, hidden)`, then `fd.FaceDown = true`.
7. **Instance IDs are matched as whole numbers** (authorized test edits). Five checks call `hasNumber`, their messages unchanged:
   - `TestView_Case1_Contents`: `strings.Contains(js, fmt.Sprint(inst.ID))` → `hasNumber(js, inst.ID)`; `strings.Contains(mustJSON(t, a), fmt.Sprint(inst.ID))` → `hasNumber(mustJSON(t, a), inst.ID)`; `strings.Contains(wjs, fmt.Sprint(s.p0Hand.ID))` → `hasNumber(wjs, s.p0Hand.ID)`.
   - `TestView_PileTargetShowsCardNamesNotInstanceIDs` and `TestView_ManeuverPileTargetShowsCardNamesNotInstanceIDs`: `regexp.MustCompile(…).MatchString(js)` → `hasNumber(js, id)`.
   - The checks for `"424242"` stay.
8. **Nothing else changes.** No other assertion, card, comment or test name changes, and no other file. `pkg/view/view.go` isn't touched.

## Allowed Files
- `pkg/engine/enginetest/scene.go` (case 1 only)
- `pkg/view/view_test.go`, `pkg/view/chosen_test.go`, `pkg/view/stack_label_test.go`, `pkg/view/yield_test.go`
- This task file (status and Log)

## Done When
- [x] `git grep -n -F -e nextID -e 'Theater = append' -e 'type scene struct' -e 'func (s *scene)' -- pkg/view` finds nothing
- [x] `git grep -n -w -F -e 's.g' -e 's.put' -e 's.inst' -e 's.id' -- pkg/view` finds nothing
- [x] `go test -list '.*' ./pkg/view` lists the same 31 test names as the run branch
- [x] `go test ./pkg/view` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)

The lead checks in review that a view which leaks an instance ID still fails the tests (the directive's mutant). The engineer doesn't edit `view.go` for that.

## Log
- 2026-12-21 lead-architect (wave D.2 run, session 8): Written from directive #224, the last directive of the wave; `ready` (a harness task skips `tests`). Flash: the edits are listed one by one. The lead dry-ran them in a scratch worktree (not committed): `go vet` and `go test ./pkg/view` pass, with the same 31 names, and three mutants of `view.go` (an opponent's hand instance ID, an asset's instance ID, an opponent's discard instance ID) each fail. Beyond the directive's text, with the same intent: cards go into hands, decks and discard piles through `Give`, `OnTop` and `InDiscard`, not by hand, and the two checks that already matched whole numbers share `hasNumber` with the three that now must. Nothing equivalent to `SceneOf` exists: `sceneWith` is the only place that builds a `Scene`, and it now calls it.
- 2026-12-21 kernel-engineer: Reuse search across `pkg/engine/enginetest/*.go` confirmed `sceneWith` in `scene.go` was the only `Scene` constructor and no `SceneOf` equivalent existed; reused `Scene.Put`, `Give`, `OnTop`, `InDiscard`, `Fx.NewID` and `Fx.Place`. In commit `048bdbf5` (`feat(view): use enginetest scene in view tests (T-0379)`): (1) added `enginetest.SceneOf(t, g)` in `pkg/engine/enginetest/scene.go` and had `sceneWith` delegate to it; (2) in `pkg/view/view_test.go`, imported `animus-mundi/pkg/engine/enginetest`, deleted `type scene` and `id`/`inst`/`put`, updated `newScene` and the two `&scene{…}` literals to call `enginetest.SceneOf`, embedded `*enginetest.Scene` in `contentScene`, added `loose` and `hasNumber`, migrated pile setup to `Give`/`OnTop`/`InDiscard`, unzoned instances to `loose`, face-down placement to `s.Fx.NewID`+`s.Fx.Place` (`TestView_Case2_FaceDown`) and `s.Put`+`FaceDown = true` (`TestView_FaceDownAssetHidesItsText`), and the five instance-ID JSON checks to `hasNumber`; (3) renamed `s.g`/`s.put` to `s.G`/`s.Put` across `view_test.go`, `chosen_test.go`, `stack_label_test.go` and `yield_test.go`, and replaced `yield_test.go`'s manual face-down append with `s.Put`+`fd.FaceDown = true`. Verification: both `Done When` `git grep` checks returned no matches (exit 1); `go test -list '.*' ./pkg/view` listed the same 31 test names; `go test ./pkg/view` passed (`5.530s`); `go tool task check` passed (`fmt-check`, `vet`, all tests including `pkg/sim`, and `cardtown lint --all`). Reviewer note: `TestView_Case2_FaceDown` keeps `Inst.ID: 424242` and its `"424242"` substring checks as specified, and `pkg/view/view.go` is untouched; setting `status: review`.
- 2026-12-21 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as b36b26e4. Scope: only Allowed Files changed, in one `feat(view)` commit (048bdbf5), with no test commit, as the task said. Verified against the diff, not the Log: the five files are identical to the lead's dry run except for one line break in `TestView_SearchInAGameStaysPrivate`. Reuse: `SceneOf` is now the only place that builds a `Scene`, and no old name survives (ADR 0007). Re-run on the committed branch: both greps find nothing; the same 31 `pkg/view` test names; the three mutants of `view.go` (an opponent's hand instance ID, an asset's instance ID, an opponent's discard instance ID) each fail; `go tool task check` exit 0; `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation). `sim-compare` not run: #224 doesn't ask for it, and no code a sim builds changed. #224 applied.

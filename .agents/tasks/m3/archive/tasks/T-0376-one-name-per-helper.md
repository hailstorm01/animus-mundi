---
id: T-0376
title: "One name for each harness helper written twice (#220, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0376-one-name-per-helper
depends_on: [T-0375]
claims: [enginetest:duplicate-helpers, func:enginetest.Offers, func:enginetest.Refs, func:enginetest.Ids, func:enginetest.InstIDs]
cards: []
requirements: []
---

## Goal
Board directive #220 (structural review 21, finding 5): a test author who looks for a setup or assertion helper finds one, not two or three copies. Every copy goes, every caller uses the kept name, and no alias or forwarding wrapper is left (ADR 0007). No test checks anything different.

## Inputs
- Board directive #220 in `.agents/tasks/m3/BOARD.md` (on this branch).
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`), ADR 0007.

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0376)` commit. Make all the edits in one `feat(engine): … (T-0376)` commit. Work by script where you can: about 100 files change, nearly all by one substitution each.

1. **The left name is deleted, with its doc comment, and every call becomes the right one.** "Same arguments" unless the row shows others. `enginetest` code writes `engine.DecideZone`, and so on.

   | Deleted (where) | Every call becomes |
   | :--- | :--- |
   | `InDiscard`, the function (`piles.go`) | `InDiscardPile`. The method `Scene.InDiscard` is setup, and stays as it is. |
   | `LpInDiscard(s, i)`, `LpInHand(s, i)` (`piles.go`) | `InDiscardPile(s.G.Players[0], i)`, `InHand(s.G.Players[0], i)` |
   | `InAssets`, `InZone` (`events.go`), `containsAsset` (`cardtests/animus_maneuvers_test.go`), `actHasMode` (`ruletests/activated_test.go`) | `slices.Contains` |
   | `PaSorted` (`combat.go`), `sorted` (`pkg/engine/choice_test.go`) | `SortedCopy` |
   | `KcRefs` (`maneuvers.go`), `PpRefs` (`piles.go`) | `Refs` (case 2) |
   | `PpInstIDs` (`piles.go`), `idsOf` (`cardtests/soulless_salvage_test.go`) | `InstIDs` (case 2; a call that passes a slice adds `...`) |
   | `TargetAsks(x.Asked(0))` (`cardtests/helpers_test.go`), and `swTargetAsks(x)` (`cardtests/concordia_soulwhip_test.go`), `atTargetAsks(x)` (`cardtests/path_maneuvers_test.go`), `anotherTargetAsks(x)` (`ruletests/another_target_test.go`) | `AskedKind(x, 0, DecideTarget)`. The two `len(TargetAsks(asked))` in `path_captain_test.go` become `CountKind(asked, DecideTarget)`. |
   | `PpPicks(s)` (`piles.go`), `spPicks(s)` (`cardtests/animus_maneuvers_test.go`) | `AskedKind(s, 0, DecidePick)` |
   | `RrZoneAsks(s)` (`targeting.go`), `dfZoneAsks(s)` (`ruletests/deploy_free_test.go`) | `AskedKind(s, 0, DecideZone)` |
   | `LtLooks(s)` (`piles.go`) | `AskedKind(s, 0, DecideLook)` |
   | `PaTargetAsk` (`combat.go`) | `TargetAsk` (case 3) |
   | `swOffers`, `atOffers`, `anotherOffers` (the files of their `TargetAsks` twins) | `Offers` (case 3) |
   | `hasOptionRef` (`cardtests/path_solarheart_monk_test.go`) | `slices.Contains(Refs(got[0]), ref)` in the first call, `Offers(d, hurt)` in the second |
   | `WantPower(t, s, a, n, why)`, the function (`combat.go`), `maWantPower` (`cardtests/soulless_armory_test.go`) | the method: `s.WantPower(a, n, why)` |
   | `sporeNoReplace(t, s)` (`cardtests/animus_spore_cloud_test.go`), `wantNoReplace(t, s)` (`ruletests/redirect_test.go`) | `s.WantNoReplace()` (case 3) |
   | `Bowed` (`replacement.go`) | `Striker` |
   | `ArmorSelf`'s copy `actArmorSelf` (`ruletests/activated_test.go`) | `ArmorSelf` |
   | `AmalgamDeploy` (`cardtests/helpers_test.go`) | `DcDeployToReserves` |
   | `topOfDiscard` (`cardtests/path_irregulars_test.go`) | `LastDiscard` |
   | `gkEnact` (`ruletests/grant_keyword_test.go`) | `MorphEnact` |
   | `rhRun(s, …)` (`ruletests/revealed_hand_test.go`) | `s.RunDiscardSource(…)` |
   | `DcAssetOf(g, i)` (`maneuvers.go`), `LtAsset(s, i)` (`piles.go`) | `OnField(g, i)`, `OnField(s.G, i)` (case 3) |
   | `SctLabels` (`piles.go`) | `Labels` |
   | `ptRecord` (`pkg/engine/partition_test.go`) | `LtLookEvent` |

   Only calls change, never a string: `"Bowed"` is also a card name in some tests, and `pingedBowed` is another helper.

2. **`Refs`, `Ids` and `InstIDs` no longer sort.** The copies differed only in sorting, so the kept ones return option order or argument order, and a caller that doesn't care about order says so with `SortedCopy`:

   ```go
   // Refs returns d's option refs in option order (SortedCopy sorts them).
   func Refs(d engine.Decision) []int {
   	out := make([]int, len(d.Options))
   	for i, o := range d.Options {
   		out[i] = o.Ref
   	}
   	return out
   }

   // Ids returns the IDs of as in the order given (SortedCopy sorts them).
   func Ids(as ...*engine.Asset) []int {   // the same body over as

   // InstIDs returns the IDs of is in the order given (SortedCopy sorts them).
   func InstIDs(is ...*engine.Instance) []int {   // the same body over is
   ```

   **No assertion may get stricter or looser.** Every call that was to `Refs` or `Ids` before this task, and whose result is compared with a list, becomes `SortedCopy(Refs(…))` or `SortedCopy(Ids(…))` on both sides, unless `SortedCopy` already wraps it there (`SortedCopy(got)` included), or the other side is a list of one. Those sites are in `cardtests/`: `animus_apostle_test.go` (1), `animus_rhapsodys_hollow_test.go` (1), `concordia_regent_test.go` (2), `concordia_soulwhip_test.go` (3); in `ruletests/`: `if_you_do_test.go` (3), `modal_test.go` (1), `optional_upto_test.go` (3: the `want` of both branches, and `wantOpts`), `source_power_test.go` (1), `targeting_test.go` (7); and `WantOptions` in `enginetest/targeting.go`, whose comment ends at "in any order." A call that is only printed, ranged over or searched stays plain. A call that was to `PpRefs`, `KcRefs`, `PpInstIDs` or the old `InstIDs` gets no `SortedCopy` it didn't have: those tests check the order.

3. **Kept bodies that change, and the two new helpers.**
   - `TargetAsk` (`targeting.go`): its loop becomes `out := AskedKind(s, 0, engine.DecideTarget)`, and its message is `PaTargetAsk`'s, which fits every caller: `t.Fatalf("expected exactly one target question, got %d (%v)", len(out), KindsOf(s.Asked(0)))`.
   - `OnField` (`piles.go`): the body of `DcAssetOf` (a loop over `g.Assets()`).
   - New, at the end of `targeting.go`:

     ```go
     // Offers reports whether d has an option that refers to a.
     func Offers(d engine.Decision, a *engine.Asset) bool { return slices.Contains(Refs(d), a.ID) }
     ```
   - New, at the end of `replacement.go`:

     ```go
     // WantNoReplace fails if the log holds a replace event: the damage target was
     // outside the replacement's filter.
     func (s *Scene) WantNoReplace() {
     	s.T.Helper()
     	if n := len(EventsOfKind(s.G.Log, engine.EventReplace)); n != 0 {
     		s.T.Errorf("the damage target is outside the filter, so no replace event; got %d (FR-REP-004 Stage 1)", n)
     	}
     }
     ```

4. **`NewScene` and `HqScene` share one constructor** in `scene.go`, right after them (`HqScene` moves up next to `NewScene`). Both keep their doc comments. `NewScene` is `return sceneWith(t, Hq(3, 20), Hq(3, 20))` after `t.Helper()`, and `HqScene` loads its two cards and returns `sceneWith(t, hqs[0], hqs[1])`:

   ```go
   // sceneWith starts the match of NewScene and HqScene with the given
   // Headquarters cards in seats 0 and 1.
   func sceneWith(t *testing.T, hq0, hq1 *engine.Card) *Scene {
   ```

   Its body is `NewScene`'s, with `hq0` and `hq1` in the two `DeckList`s.

5. **One comment follows:** in `cardtests/concordia_dustdevil_test.go`, the header's last line becomes `// AmalgamCost and AmalgamDeployLegal (helpers_test.go).`

Don't rename a kept helper, even one with a prefix (`DcDeployToReserves`, `LtLookEvent`, `MorphEnact`), and add no doc comment beyond the ones above: that is #221. If you find another copy, don't fix it: name it in the Log.

## Allowed Files
- `pkg/engine/enginetest/combat.go`, `events.go`, `maneuvers.go`, `piles.go`, `replacement.go`, `scene.go`, `targeting.go`
- Test files: any `_test.go` directly in `pkg/engine`, `pkg/engine/cardtests` or `pkg/engine/ruletests` that declares or calls a name of case 1 or 2 (about 94), only for the edits above and their imports
- This task file (status and Log)

More than four non-test files, because the files change only to delete a copy and to follow the kept name (Runbook D2.4).

## Done When
- [x] This finds nothing: `git grep -nwE "PaSorted|KcRefs|PpRefs|PpInstIDs|InAssets|InZone|containsAsset|actHasMode|maWantPower|AmalgamDeploy|topOfDiscard|gkEnact|actArmorSelf|rhRun|PpPicks|spPicks|RrZoneAsks|dfZoneAsks|LtLooks|TargetAsks|swTargetAsks|atTargetAsks|anotherTargetAsks|swOffers|atOffers|anotherOffers|hasOptionRef|idsOf|ptRecord|PaTargetAsk|sporeNoReplace|wantNoReplace|LpInDiscard|LpInHand|DcAssetOf|LtAsset|SctLabels" -- pkg`
- [x] `git grep -nE "(^|[^A-Za-z])Bowed\(|func InDiscard\(|func WantPower\(|func sorted\(" -- pkg/engine` finds nothing
- [x] `go test -list ".*" ./pkg/engine/...` lists the same 1956 test names
- [x] `go test ./pkg/engine/...` passes
- [x] `go run ./cmd/cardtown lint fences` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

`go tool task check` and `sim-compare` take several minutes each: use a timeout above the two-minute default, and wait for each in the foreground.

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 5): Written from directive #220, first in board order after #219 and #222; `ready` (a harness task skips `tests`). Sonnet: it edits 94 test files, which a headless Flash run isn't suited to. The lead grouped every helper in `enginetest`, `cardtests`, `ruletests` and `pkg/engine`'s tests by normalized body (qualifiers, local names and strings dropped), then read the ones with equal signatures, and dry-ran all the cases in a scratch worktree, not committed: `go vet`, `go test ./pkg/...`, `lint fences` and the same 1956 names pass. Beyond the directive's groups, with the same intent: `LpInDiscard`, `LpInHand`, `actHasMode`, `idsOf`, `TargetAsks`, `PpPicks`, `spPicks`, `RrZoneAsks`, `dfZoneAsks`, `LtLooks`, `hasOptionRef`, `maWantPower`, the two no-replace checks, `DcAssetOf`, `LtAsset`, `SctLabels` and `ptRecord`. Two choices the directive leaves open: (a) `InAssets`, `InZone` and `containsAsset` become the standard library's `slices.Contains`, which is what each was, instead of one kept copy; (b) `Ids` and `InstIDs` stay two names, because one takes assets and the other instances, and neither sorts any more. Looked at and kept apart, because they differ in a card name or a label: `dustScene` and `amalgamScene`, `stormRay` and `trayRay`, `lwHand` and `SctBottom`. `dustAssetOf` looks only in player 0's Reserves, which its test checks.
- 2026-12-16 kernel-engineer (sonnet): Implemented all five cases in one commit by script (substitution, definition removal, `slices` import fix-up), then by hand: `Refs`/`Ids`/`InstIDs` (no sort, `InstIDs` variadic in `piles.go`), `OnField` body, `TargetAsk` body and message, `Offers`, `WantNoReplace`, `sceneWith` with `HqScene` moved up, the dustdevil header, and `hasOptionRef`'s two calls. 97 files changed. Reuse: every kept helper already existed except `Offers`, `WantNoReplace`, `sceneWith` and the variadic `InstIDs`. Sorting: `SortedCopy` added on both sides at the sites the task lists, plus `optional_upto_test.go` (`want := Ids(a.Dummy, a.E1, a.E2)` compared with `Refs(d)`, about line 353), which the rule covers but the count of 3 omits; `PpRefs`/`KcRefs`/`PpInstIDs` callers got none. Review closely: `LtAsset` calls became `OnField(x.G, i)`, and `OnField` now loops over `g.Assets()` instead of the HQ/Reserves/Theater lists; the old `WantPower(t, …)` function's message ("FR-LAY-003") is replaced by the method's at its callers. Commands: `go vet ./pkg/...` clean; both `git grep` Done-When checks find nothing; `go test -list ".*" ./pkg/engine/...` lists 1956 names; `go test ./pkg/engine/...` passes; `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.2` passes. No other copies found beyond the task's list.
- 2026-12-16 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d.2` as 69b86c94. Scope: 102 files in one `feat(engine)` commit (0a1642f7), the seven `enginetest` files, 94 test files and this file (the 97 above is a miscount); no test commit, as the task said. Verified against the diff, not the Log: `pkg` is the lead's dry run except for the place of the `slices` import line in 20 test files and of `InstIDs` in `piles.go`, so no assertion got stricter or looser. Acceptance case 2's count of 3 for `optional_upto_test.go` was unclear, and the engineer read it as the rule means: the compare at line 353, the one with two branches, and `wantOpts`. Reuse: the lead's body listing finds none of #220's groups; what is left is `Ids` and `InstIDs` (assets and instances) and the three pairs the first entry keeps apart. Both Done-When greps find nothing. Gates re-run in a review worktree: the same 1956 test names; `go tool task check` exit 0 (`lint fences` included); `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. #220 applied.

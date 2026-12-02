---
id: T-0347
title: "A timed-out discard X choice discards nothing (wave C shape G13, part 2, sonnet)"
kind: shape
tier: sonnet
wave: C
status: done
branch: m3/autoloop-wave-c/T-0347-discard-x-timeout
depends_on: [T-0346]
claims: [shape:the discard X hand choice's timeout (FR-MOD-001 §6, SVY-R14, SVY-R63), shape:Decision.NoneOnTimeout (a decision whose timeout or invalid answer picks none, though a valid answer has Min picks)]
cards: []
requirements: [FR-MOD-001, FR-TGT-001]
---

## Goal
The second half of survey §3 G13, split off T-0346 (D2.4). When a discard X (T-0346's `discardX`: an `OpDiscard` whose next step has `IfDone`) asks its player which N cards to discard and the player times out or gives an invalid answer, nothing is discarded, so Y does nothing. FRD 01 line 463 (`FR-MOD-001` §6, the *Mandatory Targets and Untargeted Selections* bullet, its last sentence): *"The selection for X in "you may X. If you do, Y" is optional and also selects none, so X is not carried out (`SVY-R14`)"*; line 423 (`FR-TGT-001`, `SVY-R14`): *"If nothing matches X on resolution, or the controller does not answer X's selection in time (`FR-MOD-001` §6), X is not carried out and Y does nothing."* Directive #187 (4): *"A timed-out discard choice discards nothing."*

Today the choice is a `DecideHand` whose fallback discards the cards most recently added to the hand (`handPicks`, `SVY-R16`, FRD 01 line 466). That stays the rule for every hand choice that is no X: a mandatory discard (*Dolus Refiner*) and a discard cost.

Readings this task fixes (no ruling needed):
- **A valid answer is still exactly N cards.** "Optional" in line 463 is about the timeout: the player who accepted the "you may" picks exactly N cards (`Min` = `Max` = N, as T-0346's test 2 (b) pins), and a hand of exactly N is still picked without asking (`FR-MOD-001` §1, T-0346's test 2 (a)). Only a timeout or an invalid answer (`FR-MOD-001` §6: the kernel treats both alike in `choose`) picks none.
- **A nil chooser** is a timeout in `choose` today, so it picks none too.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 423 (`FR-TGT-001`, `SVY-R14`, its sentence on a selection not answered in time, and its last three sentences on a discard X, `SVY-R63`); line 463 (`FR-MOD-001` §6, the X selection selects none); line 466 (§6, choosing cards from a hand: the most recently added, `SVY-R16`, `SVY-R50`); line 449 (§1, your own hand is not an inspection).
- Outcome: `docs/design/outcomes/2026-11-24-m3-survey-rulings-r57-r65.md` line 18 (`SVY-R63`), line 86 (#187 (4)).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G13 (line 67).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 40 (the `Step` line), which the lead updated in this task's commit.
- The code, at `autoloop/m3-wave-c` 973a701a:
  - [choice.go:10-24](../../../../../pkg/engine/choice.go) `DecisionKind` (line 18: `DecideHand`'s fallback); [choice.go:37-51](../../../../../pkg/engine/choice.go) `Decision`; [choice.go:113-150](../../../../../pkg/engine/choice.go) `choose` (a nil chooser, a timeout and an invalid answer all go to `fallbackPicks`); [choice.go:152-163](../../../../../pkg/engine/choice.go) `fallbackPicks`; [choice.go:189-215](../../../../../pkg/engine/choice.go) `handPicks`.
  - [zones.go:68-111](../../../../../pkg/engine/zones.go) `discardFromHand` (its only caller, `stepDiscard`, passes `upTo` false) and `chooseHandCards`, where every hand-discard decision is built.
  - [effects.go:350-375](../../../../../pkg/engine/effects.go) `discardX` and `stepDiscard` (`x := discardX(r.it.Effect.Steps, r.at)`, then `g.discardFromHand(chooser, pid, n, false)`).
  - [costs.go:128-153](../../../../../pkg/engine/costs.go) `chooseCostDiscards`, the other caller of `chooseHandCards` (`false` for a discard of one, `true` for up to N): a reference update only.
  - [events.go:120-137](../../../../../pkg/engine/events.go) `emitDecision` copies `Decision` field by field into `DecisionRecord`, so a new `Decision` field changes no log.
  - Test helpers: `discardScene`, `discardN`, `runDiscardSource`, `discardNames` (`discard_test.go:13-42`); `xThenScratch` (`discard_x_test.go:14`); `iydDeploy` (`if_you_do_test.go:36`); `inHand` (`trigger_test.go:46`); `inDiscardPile` (`cards_animus_test.go:548`); `scratchN` (`trigger_test.go`); `s.wantScratches` (`unbowed_test.go:48`); `yes` (`optional_upto_test.go:57`); `s.script` and `s.asked` (`scenario_test.go:222-240`: answers in the order asked, whatever their kind).
- `RandomChooser` always answers validly, and no starter or stress definition has a discard X, so every sim log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/choice.go`:
  - `Decision` gains `NoneOnTimeout bool`: a timeout, a nil chooser or an invalid answer picks none, though a valid answer has `Min` to `Max` picks as usual. Its comment cites `FR-MOD-001` §6 and `SVY-R14` (the selection for X in *"you may X. If you do, Y"*).
  - `fallbackPicks` returns no picks for a decision with `NoneOnTimeout`, before its kind switch, so the rule is one line for every kind. `DecideHand`'s comment (line 18) says its fallback applies unless `NoneOnTimeout`.
- `pkg/engine/zones.go`: `chooseHandCards`' and `discardFromHand`'s `upTo bool` parameter becomes `pick handPick`, a type declared beside them, with three values: `handExactly` (exactly n cards, or the whole hand if it holds fewer: today's `false`), `handUpTo` (up to n, possibly none: today's `true`) and `handX` (exactly n, as `handExactly`, with `NoneOnTimeout` set: a discard X, `SVY-R63`, `SVY-R14`). The doc comments say what each does on a timeout. One parameter, not a second bool beside `upTo`, because the two would never both be true.
- `pkg/engine/effects.go` `stepDiscard`: passes `handX` when `x`, `handExactly` otherwise. Its doc comment says a timed-out discard X discards nothing (`SVY-R14`).
- `pkg/engine/costs.go` `chooseCostDiscards`: `false` becomes `handExactly` and `true` becomes `handUpTo`, nothing else (a reference update, ADR 0007).
- Nothing else: no new `DecisionKind`, no change to `handPicks`, `choose` or `DecisionRecord`, no card definition. No type alias or wrapper keeps the old `upTo bool` signature (ADR 0007).

## Tests
New scenario tests go at the end of `pkg/engine/discard_x_test.go` (adding functions to it; no existing test changes). Cards are synthetic. Player 0's hand is set with `discardScene`; the deployed Source leaves the hand before its trigger is placed. Script each seat with `s.script`, which answers in the order asked. Each test names its `// Covers:` line.

1. `TestFR_MOD_001_DiscardXTimeoutDiscardsNothing` (`// Covers: SVY-R14, SVY-R63`): three cards in hand (A, B, C); the Source has `xThenScratch()` (via `s.iydDeploy`); `s.script(0, yes, Answer{Timeout: true})`. Player 0 is asked a `DecideOptional` and then a `DecideHand` with `Min` and `Max` 2 (so the timeout is on the hand choice, not the "you may"). All three cards are still in player 0's hand, player 0's discard pile is empty, and player 0 Scratches 0.
2. `TestFR_MOD_001_InvalidDiscardXAnswerDiscardsNothing` (`// Covers: SVY-R14, SVY-R63`): as test 1, with the hand choice answered invalidly. Cases: (a) one pick for a discard of 2 (`Answer{Picks: []int{0}}`); (b) an out-of-range pick (`Answer{Picks: []int{0, 7}}`). In each: all three cards are still in hand, the discard pile is empty, and player 0 Scratches 0.
3. `TestFR_MOD_001_MandatoryDiscardTimeoutStillDiscardsTheNewest` (`// Covers: SVY-R16, SVY-R63`): no X, so the fallback is unchanged. Three cards in hand (A, B, C); `s.script(0, Answer{Timeout: true})`. Cases: (a) `s.runDiscardSource(discardN(2))`: B and C are in player 0's discard pile and A is in hand; (b) `s.runDiscardSource(discardN(2), scratchN(1))` (the Scratch is not `IfDone`, so the discard is no X): B and C are discarded, A is in hand, and player 0 Scratches 1.

Before the implementation, tests 1 and 2 fail (today the fallback discards B and C, and Y Scratches 1); test 3 passes and pins what must not change, as do the existing hand-timeout tests (`TestFR_MOD_001_DiscardTimeoutDiscardsTheCardMostRecentlyAdded`, `TestFR_MOD_001_InvalidDiscardAnswerFallsBackToTheCardMostRecentlyAdded`, `TestFR_MOD_001_DrawThenDiscardTimeoutDiscardsTheCardJustDrawn`, `TestFR_MOD_001_MandatoryDiscardCostTimeoutDiscardsTheNewestCard`, `TestFR_MOD_001_DiscardCostTimeoutDiscardsNone`, `TestFR_TRN_003a_DiscardChosenBeforeTargetsOnTimeout`).

## Allowed Files
- `pkg/engine/choice.go`, `pkg/engine/zones.go`, `pkg/engine/effects.go`; `pkg/engine/costs.go` (the reference update in `chooseCostDiscards` only, ADR 0007: it doesn't count toward the four).
- Tests (the `test(T-0347)` commit only): `pkg/engine/discard_x_test.go` (new test functions only).

## Done When
- [ ] The tests above are committed as `test(T-0347): …`, and tests 1 and 2 fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0347)`, and every test passes
- [ ] `git grep -n "upTo bool" -- pkg/engine/zones.go` finds nothing
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition has a discard X, and `RandomChooser` never times out, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 6): Queued with T-0346 (D2.4), in T-0346's commit. Written in full when T-0346 is `done`.
- 2026-11-30 lead-architect (wave C run, session 7): Written in full against `autoloop/m3-wave-c` 973a701a, wave C's sixth shape task (survey §2 row C, G13 part 2; G9 to G12 and G13 part 1 are T-0342 to T-0346, done). Board directives first (D2.0): #187 is `open: before` the *Sandstorm Lightbringer* and *Redlined Brawler* tasks; (4)'s timeout test applies here, (1) in the G14 task. #182 is the *Dread Manifestation* card task's, and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). No existing equivalent: an up-to choice also times out to none, but through `Min` 0, which a discard X can't use, because a valid answer must be exactly N; `NoneOnTimeout` is the one place that says a decision's timeout picks none while its answers need `Min` picks, and `handPick` replaces `upTo bool` rather than sitting beside it. The M2 design note's `Step` line gains the timeout in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0347-discard-x-timeout`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Tests written at the end of `pkg/engine/discard_x_test.go` (plus a shared check, `wantDiscardXUntouched`): `TestFR_MOD_001_DiscardXTimeoutDiscardsNothing`, `TestFR_MOD_001_InvalidDiscardXAnswerDiscardsNothing` (two subtests: one pick, out-of-range pick), `TestFR_MOD_001_MandatoryDiscardTimeoutStillDiscardsTheNewest` (two subtests). The first two fail before the implementation (the fallback discards C and B, and Y Scratches 1); the third passes and pins the unchanged fallback. Helpers requested: none. Cases left out: none. `go vet` and `cardtown lint rules` pass.
- 2026-11-30 lead-architect (D4, round 1): tests approved. d268e084 adds tests 1 to 3 at the end of `discard_x_test.go`, with a shared check, `wantDiscardXUntouched` (test code only); no existing test changed. Each checks what FRD 01 lines 423 and 463 say: a discard X whose hand choice times out, or is answered invalidly (one pick for two, an out-of-range pick), selects none, so every card stays in hand and Y does nothing; test 1 also pins that the timeout is on a `DecideHand` with `Min` and `Max` 2, after the "you may". Test 3 pins line 466's fallback for a discard that is no X, alone and before a step that is not `IfDone`. Against the lead's probe of the Shape all pass, with the whole `pkg/engine` suite; two lead mutants are caught (`NoneOnTimeout` on every exact hand choice: 12 tests fail, the discard-cost and discard timeouts among them; only an invalid answer picking none: test 1). Status `ready`, tier `sonnet`.
- 2026-11-30 kernel-engineer: Implemented. choice.go: `Decision.NoneOnTimeout`, and `fallbackPicks` returns nil for it before the kind switch; `DecideHand` comment updated. zones.go: `handPick` type (`handExactly`, `handUpTo`, `handX`) replaces `upTo bool` in `chooseHandCards` and `discardFromHand`; `handX` sets `NoneOnTimeout`. effects.go `stepDiscard` passes `handX` for a discard X, else `handExactly`. costs.go: reference update only. Reuse search: no existing none-on-timeout flag besides up-to via `Min` 0, which a discard X can't use. Commands: `go tool task check`, `sim`, `sim-compare -- autoloop/m3-wave-c`, `sim-matrix` all pass; `git grep "upTo bool" -- pkg/engine/zones.go` finds nothing. Tests unchanged.
- 2026-11-30 lead-architect (D5, wave C run, session 7): approved and merged into `autoloop/m3-wave-c` (merge 662acd37). Scope: only the four `Allowed Files` (`costs.go` with the two reference updates only) and the task file changed after the approval commit a5e0e173, and no test changed after the `test(T-0347)` commit d268e084. Fences: no card name, no new `DecisionKind`, and no definition has a discard X. Reuse: `fallbackPicks` reads `NoneOnTimeout` once, before its kind switch; `handPick` replaces `upTo bool` in `chooseHandCards` and `discardFromHand`, and `git grep -n "upTo bool" -- pkg/engine/zones.go` finds nothing, with no alias or wrapper (ADR 0007). Rules fidelity: only a discard X's hand choice sets `NoneOnTimeout` (`handX`), so a timeout, an invalid answer or a nil chooser picks none there (FRD 01 lines 423, 463), and every other hand choice keeps line 466's fallback. Gates re-run in a review worktree of the task branch: `go tool task check` exit 0, `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, `go tool task sim-matrix` exit 0. #187 (4) is now fully applied; (1) is the G14 task's. FRD 02 needs no change (`Decision` fields are not in its tables; `DecisionRecord` is unchanged).

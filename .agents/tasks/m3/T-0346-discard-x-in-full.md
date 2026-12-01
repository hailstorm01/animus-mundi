---
id: T-0346
title: "A discard X is all or nothing: \"you may discard N. If you do\" discards nothing with fewer than N cards, and isn't asked then (wave C shape G13, part 1, sonnet)"
kind: shape
tier: sonnet
wave: C
status: review
branch: m3/autoloop-wave-c/T-0346-discard-x-in-full
depends_on: []
claims: [shape:discardX (an OpDiscard step whose next step has IfDone is the X of "you may X. If you do, Y", carried out in full or not at all, SVY-R63), shape:couldDoNothing on a discard X its controller's hand can't fill]
cards: []
requirements: [FR-TGT-001, FR-MOD-001, FR-TRG-005]
---

## Goal
*"You may discard N cards. If you do, Y"* is all or nothing (`SVY-R63`, survey §3 G13: *"`IfDone` is true after one of two discards"*). Two rules, FRD 01 line 24, line 423 (`FR-TGT-001`, the `SVY-R14` bullet) and line 470 (`FR-MOD-001` §7):
- **On resolution:** an X of "discard N cards" with fewer than N cards in its player's hand discards nothing, so Y does nothing. A mandatory discard that is no such X still discards as many as it can (*Dolus Refiner*).
- **On placement:** the "you may" is not asked, and the trigger is not placed, when its X is "discard N cards" and its controller has fewer than N cards in hand as it would be placed. This extends `couldDoNothing` (`SVY-R48`).

This is directive #187 parts (2), (3) and three of (4)'s four tests. *Redlined Brawler*'s definition (*"When this unit deploys, you may discard 2 cards. If you do, move this unit to the Main Theater."*) stays in its card task.

Readings this task fixes (no ruling needed):
- **What an X is.** An `OpDiscard` step is a discard X when the step right after it has `IfDone`: that is how a definition writes *"If you do"* after it (`SVY-R14`, as *Infested Apostle*'s kill pick, `cards/animus.go:448-482`). No new `Step` field: a definition can't mark a discard X without its Y, or a Y without its X being all or nothing. No card in `data/cards` has a discard followed by *"If you do"* but *Redlined Brawler* (searched 2026-11-30), and no definition has an `OpDiscard` followed by an `IfDone` step today.
- **"Its X" on placement** is the trigger of that form: no modes, its first step a discard X, and every later step `IfDone` (so each runs only if the one before it did, and all hang off X). With any other step, accepting could still do something, so it is asked as today. The hand read is the controller's (FRD line 470), so a discard X on `SubjectOpponents`, or whose `Amount` is not a fixed number (`ValueSourceFixed`), is asked as today. No card has either.
- **With N or more cards on resolution** the discard is the same choice it is today: exactly N cards of the player's choice, picked without asking from a hand of exactly N (`FR-MOD-001` §1; choosing from your own hand is not an inspection). What a **timeout** on that choice does (it discards nothing, #187 (4)) is T-0347.

Not this task:
- A timed-out discard X choice discards nothing (#187 (4), `FR-MOD-001` §6: *"The selection for X in "you may X. If you do, Y" is optional and also selects none"*): T-0347, queued after this one. Splitting it off keeps each task within four non-test files (D2.4): it needs `choice.go` and `zones.go` besides `effects.go`.
- *Redlined Brawler*'s definition: its card task (wave C), after T-0347.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 24 (`SVY-R63` summary); line 423 (`FR-TGT-001`, *"You May X. If You Do, Y"* (`SVY-R14`), its last three sentences on a discard X and *Dolus Refiner*); line 470 (`FR-MOD-001` §7, *"Not Asked When It Could Do Nothing"* (`SVY-R48`), its last sentence); line 449 (§1, the fast path for your own hand).
- Card text, `data/cards/units-and-structures-soulless.csv`: line 29 *Redlined Brawler*; line 22 *Dolus Refiner* (*"Exhaust: Draw 2 cards, then discard 2 cards."*, the mandatory discard).
- Outcome: `docs/design/outcomes/2026-11-24-m3-survey-rulings-r57-r65.md` line 18 (`SVY-R63`), lines 84 to 86 (#187 (2) to (4)).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G13 (line 67), §2 wave C row (line 37), §6 *Redlined Brawler* row (line 185).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 40 (the `Step` line), which the lead updates in this task's commit.
- The code, at `autoloop/m3-wave-c` 0750ef0f:
  - [effects.go:12-31](../../../pkg/engine/effects.go) `resolution`; [effects.go:58-70](../../../pkg/engine/effects.go) `runSteps`, which appends to `r.lethal` before each step and to `r.done` after it; [effects.go:72-89](../../../pkg/engine/effects.go) `stepRuns` (the `IfDone` gate reads `r.done[i-1]`); [effects.go:346-358](../../../pkg/engine/effects.go) `stepDiscard` (`g.value(r, st.Amount, nil)`, then `discardFromHand` for each of `stepPlayers(r.it, st)`, which picks `min(n, len(hand))` cards); [effects.go:220-225](../../../pkg/engine/effects.go) `stepPlayers`.
  - [placement.go:257-277](../../../pkg/engine/placement.go) `couldDoNothing`, read only at [trigger.go:286](../../../pkg/engine/trigger.go) for an optional trigger.
  - [zones.go:71-111](../../../pkg/engine/zones.go) `discardFromHand` and `chooseHandCards` (unchanged here).
  - [doc.go:33-36](../../../pkg/engine/doc.go): the package doc's sentence on `couldDoNothing`; [doc.go:43-51](../../../pkg/engine/doc.go): the steps paragraph and its `IfDone` sentence.
  - The design note's convention (M2 note line 57): each op's body is its own `(g *Game) step<Op>(r *resolution, st)`, so `stepDiscard` keeps that signature.
  - Test helpers: `discardScene` and `discardN` (`discard_test.go:13-29`), `discardNames`, `inHand` (`trigger_test.go:46`), `iydTrigger`, `iydIfDone`, `iydDeploy`, `iydOneOpp` (`if_you_do_test.go:18-41`), `scratchN` and `drawN` (`trigger_test.go:14-17`), `trigUnit`, `deployTrigger`, `s.wantScratches` (`unbowed_test.go:48`), `wantPlaced` and `placedOrder` (`trigger_order_test.go:59`), `s.scriptPlan` and `yes` (`optional_upto_test.go`), `s.script` and `s.asked` (`scenario_test.go:222-240`).
- No starter or stress definition has an `OpDiscard` followed by an `IfDone` step, so every log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/effects.go`:
  - `discardX(steps []ability.Step, i int) bool`: steps[i] is an `OpDiscard` and the step after it has `IfDone` (`SVY-R63`, `SVY-R14`). The one place that says what a discard X is; `stepDiscard` and `couldDoNothing` both read it.
  - `resolution` gains `at int`, the index of the step running now, which `runSteps` sets before it runs each step (so no `step<Op>` signature changes).
  - `stepDiscard`: when `discardX(r.it.Effect.Steps, r.at)`, a step player whose hand holds fewer than n cards discards nothing; otherwise as today. A discard that is no X is unchanged (as many as it can). Its doc comment cites `SVY-R63`.
- `pkg/engine/placement.go` `couldDoNothing`: also true when e has no modes, its first step is a discard X (`discardX(e.Steps, 0)`) whose `Subject` isn't `SubjectOpponents` and whose `Amount.From` is `ValueSourceFixed`, every later step has `IfDone`, and `pl.controller`'s hand holds fewer than `Amount.N` cards now. The existing target clause is unchanged. Its doc comment cites `SVY-R63`.
- `pkg/engine/doc.go`: the `couldDoNothing` sentence (lines 33-36) gains the discard X case, and the steps paragraph says a discard X is all or nothing (`SVY-R63`).
- Nothing else: no new `Step` field, no `checkShapeReads` rule, no card definition, no change to `discardFromHand` or `chooseHandCards`.

## Tests
New scenario tests go in `pkg/engine/discard_x_test.go`. Cards are synthetic. `xThenScratch` below means `iydTrigger(true, nil, discardN(2), iydIfDone(scratchN(1)))`, a "you may discard 2 cards. If you do, Scratch 1" deploy trigger (a file-local helper or var is fine). Player 0's hand is set with `discardScene`; the deployed Source leaves the hand before its trigger is placed. Each test names its `// Covers:` line.

1. `TestFR_MOD_001_DiscardXWithTooFewCardsIsNotAsked` (`// Covers: SVY-R63, SVY-R48`): the Source has `xThenScratch`; `s.scriptPlan(0, nil, nil)`. Cases: (a) one card in hand; (b) an empty hand. Player 0 is asked nothing, the Source's trigger is not placed (`wantPlaced` with no sources, of the Source's asset), the card in hand (a) stays there, and player 0 Scratches 0.
2. `TestFR_MOD_001_DiscardXWithEnoughCardsIsAsked` (`// Covers: SVY-R63, SVY-R14`): the Source has `xThenScratch`; player 0 answers "yes". Cases: (a) exactly two cards in hand: one `DecideOptional` is asked and no hand decision (`FR-MOD-001` §1), both cards are in player 0's discard pile, and player 0 Scratches 1; (b) three cards in hand: after the "yes", a `DecideHand` with `Min` and `Max` 2 is asked; player 0 picks the first two, which are discarded, the third stays in hand, and player 0 Scratches 1.
3. `TestFR_TGT_001_DiscardXWithTooFewCardsOnResolutionDiscardsNothing` (`// Covers: SVY-R63, SVY-R14`): the hand shrinks between placement and resolution. The Source prints two deploy triggers in order: `xThenScratch`, then a mandatory `deployTrigger(discardN(1))`. Player 0's hand holds two cards. Both triggers are placed in the fixed order (printed order: the first placed resolves last, `FR-TRG-003`, `SVY-R7`), so the discard 1 resolves first and leaves one card; player 0 answers "yes" to the "you may" and picks one card for the discard 1 (script the answers in the order they are asked). Then the X discards nothing: one card is in player 0's discard pile, the other is still in hand, and player 0 Scratches 0.
4. `TestFR_TGT_001_MandatoryDiscardWithTooFewCardsDiscardsWhatItCan` (`// Covers: SVY-R63`): no X. Cases: (a) `deployTrigger(discardN(2))` with one card in hand: that card is in player 0's discard pile; (b) `deployTrigger(discardN(2), scratchN(1))` (the Scratch is not `IfDone`) with one card in hand: the card is discarded and player 0 Scratches 1.

**Authorized edit of an existing test (#187 (3)):** in `TestFR_TRG_005_IfYouDoFollowsADiscardCount` (`pkg/engine/if_you_do_test.go:307-327`), the `"an empty hand"` subtest scripts a "yes" (`s.scriptPlan(0, nil, []Answer{yes})`) that is no longer asked. Change it to `s.scriptPlan(0, nil, nil)` and assert that player 0 is asked nothing and the Source's trigger is not placed (`wantPlaced` with no sources), keeping `s.wantDamage(v, 0)`. Add `SVY-R63` to the test's `// Covers:` line. The `"a card in hand"` subtest is unchanged (a discard 1 X with one card is asked, and its card is picked without a hand decision). The edit lands in the `test(T-0346)` commit. No other existing test changes.

Before the implementation, tests 1 (both cases), 3, and the edited subtest fail; tests 2 and 4 pass today and pin what must not change.

## Allowed Files
- `pkg/engine/effects.go`, `pkg/engine/placement.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0346)` commit only): `pkg/engine/discard_x_test.go` (new); `pkg/engine/if_you_do_test.go` (the authorized edit above only).

## Done When
- [ ] The tests above and the authorized edit are committed as `test(T-0346): …`, and the new failing ones fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0346)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition has a discard X, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 6): Written in full against `autoloop/m3-wave-c` 0750ef0f, wave C's fifth shape task (survey §2 row C, G13; G9 to G12 are T-0342 to T-0345, done). Board directives first (D2.0): #187 is `open: before` the *Sandstorm Lightbringer* and *Redlined Brawler* tasks; its parts (2), (3) and three of (4)'s tests apply here, (4)'s timeout test in T-0347 and (1) in the G14 task. #182 is the *Dread Manifestation* card task's, and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). No existing equivalent: nothing makes a discard all or nothing, and `couldDoNothing` reads only target slots; the X test is one helper (`discardX`) that both readers share. G13 is split by behavior (D2.4): with the timeout, `Allowed Files` would be five non-test files (`effects.go`, `placement.go`, `doc.go`, `zones.go`, `choice.go`), so the timeout is T-0347, `queued`, with its board row, in this commit. The M2 design note's `Step` line gains the discard X in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0346-discard-x-in-full`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Wrote pkg/engine/discard_x_test.go: TestFR_MOD_001_DiscardXWithTooFewCardsIsNotAsked (2 cases), TestFR_MOD_001_DiscardXWithEnoughCardsIsAsked (2 cases), TestFR_TGT_001_DiscardXWithTooFewCardsOnResolutionDiscardsNothing, TestFR_TGT_001_MandatoryDiscardWithTooFewCardsDiscardsWhatItCan (2 cases); edited the empty-hand subtest of TestFR_TRG_005_IfYouDoFollowsADiscardCount as authorized. Failing now: test 1 (both), 3, the edited subtest; tests 2 and 4 pass. Helpers requested: none. Note: wantPlaced with no sources can never pass (it compares an empty non-nil slice with the nil placedOrder returns), so the not-placed checks call placedOrder and test len == 0 instead. Test 3 uses a kind-switching chooser (Order [0 1], yes, hand pick 0) because scriptPlan answers no DecideHand. No cases left out.
- 2026-11-30 lead-architect (D4, round 1): tests approved. 04a6fa5a adds tests 1 to 4 in the new `discard_x_test.go` and makes the authorized edit to `TestFR_TRG_005_IfYouDoFollowsADiscardCount`'s "an empty hand" subtest (no answer scripted, nothing asked, nothing placed, `SVY-R63` on its `// Covers:` line); no other existing test changed. Each checks what the Goal and FRD 01 lines 423 and 470 say: a discard X its controller's hand can't fill isn't asked or placed (`FR-MOD-001` §7), one with enough cards is asked and a hand of exactly N is picked without a hand decision (§1), a hand that shrinks before resolution discards nothing and Y does nothing, and a discard that is no X discards what it can. The not-placed checks use `placedOrder` with `len == 0`, because `wantPlaced` with no sources compares a non-nil empty slice with nil; that is fine. Test 3's chooser answers the trigger order `[0, 1]`, which places the X first so it resolves last (`FR-TRG-003`). Against the lead's probe of the Shape all pass, with the whole `pkg/engine` suite; each of four lead mutants fails 1 to 5 of them (every discard all or nothing: 4; no resolution check: 1; no placement clause: 5; `<=` for `<` on placement: 4). Status `ready`, tier `sonnet`.
- 2026-11-30 kernel-engineer: Implemented. effects.go: discardX(steps, i) (OpDiscard followed by an IfDone step), resolution.at set by runSteps, stepDiscard skips a step player with fewer than n cards when it is a discard X. placement.go: couldDoNothing now also true via new discardXShort (no modes, first step a discard X, not SubjectOpponents, ValueSourceFixed, later steps all IfDone, controller hand < N). doc.go: both sentences updated. Reuse: no existing equivalent (couldDoNothing read only targets). Ran: go tool task check (pass, incl. the new tests and the edited TRG_005 subtest), go tool task sim (pass), sim-compare -- autoloop/m3-wave-c (byte-identical), sim-matrix (rc 0). Reviewer: discardXShort is called before the target clause and only when len(e.Modes)==0.

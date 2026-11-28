---
id: T-0338
title: "ValueSourceDone and ValueSourceHandSize: a value that reads what an earlier step did, and a discard of the whole hand (wave B shape G8, sonnet)"
kind: shape
tier: sonnet
wave: B
status: tests-review
branch: m3/autoloop-wave-b/T-0338-done-count-value
depends_on: []
claims: [shape:ValueSourceDone (a Value reading resolution.done of the step Value.Back steps before the reading step, in the same step list; LoadCards rejects a Back that reaches outside the list, and Back with any other source), shape:ValueSourceHandSize (a Value reading the number of cards in the ability controller's hand as the step resolves, so "Discard your hand" is an OpDiscard of that many; LoadCards rejects it on a SubjectOpponents step), signature:Game.value takes the resolution]
cards: []
requirements: [FR-MOD-001, FR-LAY-001, FR-LAY-003, FR-KWD-002m, FR-TGT-003, FR-MNV-001, FR-ABL-007, FR-ABL-014]
---

## Goal
A step's number can be what an earlier step of the same resolution did, and a discard can take the whole hand (survey §3 G8: *"No `Value` reads what an earlier step did, and no step discards a whole hand"*). Two new `ability.ValueSource` members:

- `ValueSourceDone`, with a new `Value.Back` field: the count `resolution.done` holds for the step `Back` steps before the reading step, in the same step list (1 is the step just before). This is *All-Out War*'s *"X is the number of cards discarded this way"* (`SVY-R58`). The offset is relative, not an index, so a value inside a mode still reads its own mode's step once `chooseModes` joins the chosen modes into one step list (`placement.go:302-333`).
- `ValueSourceHandSize`: the number of cards in the ability's controller's hand as the step resolves. *"Discard your hand"* is an `OpDiscard` of that many, which `chooseHandCards` picks without asking (a hand of exactly n cards, `FR-MOD-001` §1).

`Game.value` takes the resolution instead of the source's ID, since it now reads `r.done` and `r.it.Controller` as well as `r.it.Source`. Every caller passes `r` (ADR 0007: no wrapper keeps the old signature). `LoadCards` rejects a `Back` that reaches before its step list's first step, a `Back` set with any other source, and `ValueSourceHandSize` on a `SubjectOpponents` step (`FR-ABL-014`). No card uses either in this task: *All-Out War* is T-0340, queued, after T-0339 (the sim's entry-state monitor, which a Scratch Company readied in the resolution that deployed it would trip).

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `SVY-R58` (line 19: *All-Out War* adds power, "where X is the number of cards discarded this way", and "Scratch X"); `FR-MOD-001` (line 448 on: §1, a choice from your own hand of exactly the number asked is made without asking; §6 timeouts); `FR-LAY-001` (line 528 on: Layer 5, temporary modifiers, line 522) and `FR-LAY-003` (until end of turn expires in Sub-Phase 4c); `FR-KWD-002m` (Scratch) and `FR-ZON-005` (line 288: a Scratch Company enters Reserves face down and Exhausted); `FR-TGT-003` (a target gone at the second check is skipped and the other clauses still resolve); `FR-MNV-001` (a Maneuver's clauses resolve in order, then the card goes to its owner's discard pile).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G8 (line 62), §2 wave B row (line 36), §6 *All-Out War* row (line 182: "Only the targeted clause can fizzle").
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 311 (`FR-ABL-007`) lists the `Value` sources (fixed and source power only); line 315 lists how an effect may refer back to what happened earlier; line 276 says loading rejects a parameter set where nothing reads it (`FR-ABL-014`). Lines 311 and 315 gain both sources by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B); `docs/architecture/m2-ability-model.md` line 41 (the `Value` line, rewritten by the lead in this task's commit: a count source is now built, and it reads a step's count, not `countPileCards`).
- The code, at `autoloop/m3-wave-b` 2521ef46:
  - `ability.ValueSource` and `ability.Value`, [ability.go:519-535](../../../pkg/engine/ability/ability.go): `ValueSourceFixed` (the zero value) and `ValueSourcePower`; `Value`'s comment says a later source adds its own field there without changing `Step`.
  - `resolution.done`, [effects.go:13-32](../../../pkg/engine/effects.go), filled by `runSteps` (`effects.go:62-72`), which appends each step's count after the step runs, so while step i runs `len(r.done)` is i, and a skipped step's entry is 0. `runSteps` runs a resolving ability's steps and an inline replacement's (`replace.go:115`).
  - `Game.value`, [effects.go:444-463](../../../pkg/engine/effects.go), and its seven callers, all inside a step with `r` in scope, each passing `r.it.Source`: `stepDealDamage` (`effects.go:244`), `stepHeal` (259), `stepAddArmor` (271), `deckDrop` (305), `stepModifyStat` (326), `stepDiscard` (350), and `stepLookTop` ([freedeploy.go:91](../../../pkg/engine/freedeploy.go)).
  - `stepDiscard` (`effects.go:346-359`) returns the cards discarded, and `chooseHandCards` ([zones.go:77-111](../../../pkg/engine/zones.go)) clamps n to the hand and, for a hand of exactly n cards chosen by its owner, takes them all without asking, in hand order.
  - `checkShapeReads` and `checkStepReads`, [cardload.go:59-120](../../../pkg/engine/cardload.go): each step list (an effect's, each mode's through `Effect.Parts`, each replacement's) is checked on its own, so a `Back` can't reach outside its own list.
  - `pkg/engine/doc.go` line 44 lists "source-power values" among the step features.
  - Test helpers: `maneuver`, `steps`, `enactAction` (`maneuver_test.go:21-33`); `drawN`, `scratchN` (`trigger_test.go:14-17`); `discardN`, `discardNames` (`discard_test.go:13`, `:36`); `modifyPower` (`cornered_test.go:29`); `tgt` (`targeting_test.go:20`); `recorder` (`events_test.go:20`); `shapeDef`, `wantLoadError`, `mustLoad` (`card_test.go`); `s.put`, `s.putScratch`, `s.give`, `s.onTop`, `s.do`, `s.endTurn`, `s.alive`, `s.asked`, `s.script` (`scenario_test.go`); the target-removed-at-`place` pattern of `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` (`if_killed_test.go`).
- No definition uses either source, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-b`).

## Shape
- `pkg/engine/ability/ability.go`:
  - `ValueSource` gains two members after `ValueSourcePower`:
    - `ValueSourceDone // how many things the step Value.Back steps before this one, in the same step list, did in this resolution ("the number of cards discarded this way", SVY-R58); a skipped step did none; N is ignored`
    - `ValueSourceHandSize // the number of cards in the ability's controller's hand when the step resolves: "Discard your hand" is an OpDiscard of this many; N is ignored. LoadCards rejects it on a SubjectOpponents step`
  - `Value` gains a last field, `Back int`, commented: read only with `ValueSourceDone`: k > 0 is the step k steps before the reading step in its own step list (1 is the step just before); `LoadCards` rejects one that reaches before the list's first step, and `Back` set with any other source.
- `pkg/engine/effects.go`:
  - `value` becomes `func (g *Game) value(r *resolution, v ability.Value, dealer *Asset) int`. `ValueSourceDone` returns `r.done[len(r.done)-v.Back]` when that index is in range (else 0). `ValueSourceHandSize` returns `len(g.Players[r.it.Controller].Hand)`. `ValueSourcePower` reads `r.it.Source` as the old `source` parameter did, unchanged. Any other source returns `v.N`. Its doc comment names the two new sources.
  - Each of the six callers in `effects.go` passes `r` in place of `r.it.Source`. Nothing else in them changes.
- `pkg/engine/freedeploy.go`: `stepLookTop`'s call passes `r` (a reference update only).
- `pkg/engine/cardload.go`: `checkStepReads` returns, for a step `s` at index `i`:
  - `Value.Back must name an earlier step of the same step list` when `s.Amount.From` is `ValueSourceDone` and `s.Amount.Back` is less than 1 or greater than `i`;
  - `Value.Back is read only with ValueSourceDone` when `s.Amount.Back` is not 0 and the source is any other;
  - `ValueSourceHandSize reads its controller's hand and is never read on a SubjectOpponents step` when `s.Amount.From` is `ValueSourceHandSize` and `s.Subject` is `SubjectOpponents`.
  `checkShapeReads`' doc comment adds the three rules to its list.
- `pkg/engine/doc.go`: line 44's "source-power values" becomes "source-power values, values that read what an earlier step did (ValueSourceDone) or the controller's hand size (ValueSourceHandSize)", keeping the sentence's form.
- Nothing else: `chooseHandCards`, `discardFromHand`, `runSteps` and every step's return value stay as they are. No card definition changes.

## Tests
New scenario tests go in `pkg/engine/done_value_test.go`. Cards are synthetic (`unit`, `maneuver`). Player 0 is the active player and enacts a zero-cost Maneuver; when it resolves, the Maneuver is on the stack, not in the hand. Give player 0's hand known cards (`s.give`) and put known cards on top of player 0's deck (`s.onTop`), and check hands, piles and deck sizes, not only counts. A slot for "chosen allied asset" is `{Filter: ability.Filter{Allegiance: ability.AllegianceAllied}}` (a Headquarters is legal); where only one asset is legal it is picked without asking, otherwise script the pick. The discard-the-hand step is `{Op: ability.OpDiscard, Amount: ability.Value{From: ability.ValueSourceHandSize}}`. Each test names its `// Covers:` line.

1. `TestFR_MOD_001_DiscardHandSizeDiscardsTheWholeHandUnasked` (`// Covers: FR-MOD-001`): player 0 holds three cards. After the Maneuver resolves, player 0's hand is empty, the three cards are in player 0's discard pile, and no `DecideHand` decision reached player 0's chooser. Player 1's hand is unchanged.
2. `TestFR_MOD_001_DiscardHandSizeWithAnEmptyHandDiscardsNothing` (`// Covers: FR-MOD-001, FR-MNV-001`): steps: the discard-the-hand step, then `{Op: ability.OpDraw, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}}`. Player 0's hand holds nothing but the Maneuver. Nothing is discarded and nothing is drawn (deck size unchanged, hand empty), and the Maneuver is in the discard pile.
3. `TestFR_LAY_001_DoneValueAddsThatMuchPower` (`// Covers: FR-LAY-001, FR-LAY-003, SVY-R58`): steps: the discard-the-hand step, then `{Op: ability.OpModifyStat, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}, Subject: ability.SubjectTarget, Target: 0}` on the one slot, an allied unit with power 2 (the only allied asset besides the Headquarters: script the pick). With three cards in hand, the unit has power 5 after resolution (the count is added, not set: not 3), and power 2 again after the turn ends.
4. `TestFR_KWD_002m_DoneValueReadsTheStepItNamesBack` (`// Covers: FR-KWD-002m, FR-ZON-005`): steps: the discard-the-hand step, the power step of test 3 on a chosen allied unit, then `{Op: ability.OpScratch, Amount: ability.Value{From: ability.ValueSourceDone, Back: 2}}`. With two cards in hand, player 0's Reserves gain exactly two new Scratch Companies, face down and Exhausted, and the deck loses two cards: the scratch reads the discard (2), not the power step just before it (1). A second case with `Back: 1` scratches exactly one.
5. `TestFR_MNV_001_DoneValueOfASkippedStepIsZero` (`// Covers: FR-MNV-001`): steps: `{Op: ability.OpDraw, Amount: ability.Value{N: 2}, IfHandEmpty: true}`, then `{Op: ability.OpScratch, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}}`. With one card in player 0's hand the draw is skipped, and nothing is scratched. With an empty hand (the Maneuver aside), player 0 draws two and scratches two.
6. `TestFR_TGT_003_DoneValueStillCountsWhenTheTargetIsGone` (`// Covers: FR-TGT-003`): the steps of test 4 with `Back: 2`, and the chosen allied unit removed from the battlefield after placement and before resolution (at the Maneuver's `place` event, as `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` does). With two cards in hand, the hand is still discarded, two Scratch Companies still enter, no power event is logged, and the Maneuver is in the discard pile.

In `pkg/engine/card_test.go`:

7. `TestLoadCards_DoneValueOnTheFirstStepRejected`: `wantLoadError(t, shapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{{Op: ability.OpDraw, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}}}}}), "Test Unit", "Value.Back")`.
8. `TestLoadCards_DoneValueOutsideItsStepListRejected`: rows, each wanting `"Test Unit", "Value.Back"`: (a) `Back: 2` on the second step of an effect; (b) `Back: 0` with `ValueSourceDone` on a second step; (c) a replacement whose steps are (a)'s; (d) a modal effect, `ChooseN: 2`, whose first mode's steps are `[drawN(1)]` and whose second mode's steps are `[{Op: ability.OpScratch, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}}]`, so the value reaches before its own mode.
9. `TestLoadCards_BackWithAnotherSourceRejected`: `Amount: ability.Value{N: 1, Back: 1}` on a second step, wanting `"Test Unit", "Value.Back"`.
10. `TestLoadCards_HandSizeOnAnOpponentsStepRejected`: `{Op: ability.OpDiscard, Subject: ability.SubjectOpponents, Amount: ability.Value{From: ability.ValueSourceHandSize}}`, wanting `"Test Unit", "ValueSourceHandSize"`.
11. **Authorized edit** of `TestLoadCards_ShapeReadsWhereReadLoad` (`card_test.go:311`): append two steps to its `Effect.Steps`, after the `IfKilled` draw: `{Op: ability.OpDiscard, Amount: ability.Value{From: ability.ValueSourceHandSize}}` and `{Op: ability.OpScratch, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}}`. Nothing else in it changes.

No other existing test changes. Before the implementation, the new tests and the edited one fail to compile only on the missing `ValueSourceDone`, `ValueSourceHandSize` and `Value.Back`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/effects.go`, `pkg/engine/cardload.go`, `pkg/engine/doc.go`; and `pkg/engine/freedeploy.go` for the `value` reference update only (ADR 0007, outside the count of four).
- Tests (the `test(T-0338)` commit only): `pkg/engine/done_value_test.go` (new); `pkg/engine/card_test.go` (tests 7 to 10 appended, and the authorized edit 11).

## Done When
- [ ] The tests above are committed as `test(T-0338): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0338)`, and every test passes
- [ ] `git grep -n "value(r.it.Source"` finds nothing
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-b` passes (no definition uses either source, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-28 lead-architect (wave B run, session 13): Written in full against `autoloop/m3-wave-b` 2521ef46, the G8 task, the last wave B shape. Board directives first (D2.0): nothing is `open: before` a wave B task but #186 (3), which is the *All-Out War* card task's (T-0340). No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row). No existing equivalent: `IfDone` reads `r.done` only as a gate, no `Value` reads it, and `countPileCards` (`costs.go`) counts pile cards, not what a step did; "discard your hand" could be written today only as a discard of a large fixed number, which `chooseHandCards` clamps, a magic number this task avoids. `Back` is a relative offset, not an index, because `chooseModes` joins the chosen modes' steps into one list. Four non-test files, plus `freedeploy.go` for the signature's reference update. A lead probe of the Shape with T-0340's *All-Out War* definition, on the run branch at 2521ef46, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards` passed, but `go tool task check` failed in `pkg/sim` and `pkg/eventlog` on the entry-state monitor (`pkg/sim/monitor_entry.go:15`): it reads a Scratch Company's readiness at the next settled snapshot, after *All-Out War*'s Regroup has readied it. With the monitor also skipping that check when an `EventReady` on the asset followed its entry, `check`, `sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `sim-matrix` passed. That monitor fix is T-0339 (harness, `queued`), and *All-Out War* is T-0340 (card, `queued`, depends on both), both in this commit (D2.4). The M2 design note's `Value` line (line 41) is updated in this commit. FRD 02 lines 311 and 315 gain both sources by sync handoff to `pm-frd-drafter` once this merges, which a wave run doesn't dispatch (noted in the run-file row). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-b/T-0338-done-count-value`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Tests written, status `tests-review`. `pkg/engine/done_value_test.go`: TestFR_MOD_001_DiscardHandSizeDiscardsTheWholeHandUnasked, TestFR_MOD_001_DiscardHandSizeWithAnEmptyHandDiscardsNothing, TestFR_LAY_001_DoneValueAddsThatMuchPower, TestFR_KWD_002m_DoneValueReadsTheStepItNamesBack (Back 2 and Back 1 cases), TestFR_MNV_001_DoneValueOfASkippedStepIsZero, TestFR_TGT_003_DoneValueStillCountsWhenTheTargetIsGone. `pkg/engine/card_test.go`: TestLoadCards_DoneValueOnTheFirstStepRejected, TestLoadCards_DoneValueOutsideItsStepListRejected (4 rows), TestLoadCards_BackWithAnotherSourceRejected, TestLoadCards_HandSizeOnAnOpponentsStepRejected, and the authorized edit of TestLoadCards_ShapeReadsWhereReadLoad. Helpers requested: none (test-local `dv*` helpers only). Cases left out: none. Vet fails only on the missing ValueSourceDone, ValueSourceHandSize and Value.Back; `cardtown lint rules` passes.

---
id: T-0330
title: "OpReady: a step readies each Subject asset that is Exhausted (Regroup, `FR-KWD-002n`), with a ready event (wave B shape G4, sonnet)"
kind: shape
tier: sonnet
wave: B
status: review
branch: m3/autoloop-wave-b/T-0330-ready-step
depends_on: [T-0329]
claims: [shape:OpReady (a step that readies each Subject asset that is Exhausted through ready; a Readied one may be chosen, stays Readied and doesn't count, SVY-R57; works with SubjectTarget, SubjectAll and SubjectSelf), event:EventReady]
cards: []
requirements: [FR-KWD-002n, FR-TGT-001]
---

## Goal
A step can say "Regroup" (survey §3 G4, `FR-KWD-002n`): `OpReady` readies each asset the step acts on that is Exhausted, through T-0329's `ready`, logs one `ready` event per asset readied, and returns how many it readied (so `IfDone` reads it). A Readied asset may be chosen, stays Readied, logs nothing and doesn't count (`SVY-R57`), and the rest of the effect still applies to it. The step takes no readiness filter (board directive #186 (1)): the targets and filters it acts on are the card's printed ones.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-KWD-002n` Regroup N (line 654: "Each asset it names changes from Exhausted to Readied. An asset that is already Readied may be chosen and stays Readied (`SVY-R57`). Text that needs an Exhausted target says so"); `SVY-R57` (line 18) and its `FR-TGT-001` entry, Only Stated Criteria Count (line 413: "That instruction does nothing to it, and the rest of the effect applies: *Armored Charge* on a Readied unit still heals it and gives it armor"); `FR-ZON-005` (line 288: a Scratch Company "readies ... when an effect readies it (`FR-KWD-002n`)").
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G4 (line 58: "One `Op` that changes its Subject from Exhausted to Readied. It works with `SubjectTarget`, `SubjectAll` and `SubjectSelf`"), wave B row (line 36).
- Design note: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B) and Boundaries (line 27, "Regroup (`FR-KWD-002n`)").
- Board directive #186: (1) G4's readying step takes no readiness filter and skips Readied assets; (2) `TestFR_KWD_002n_ReadiedAssetMayBeChosenAndStaysReadied`, and an *Armored Charge* card test on a Readied unit (T-0331's). Parts (3) (*All-Out War* adds power) and (4) (two *Tempest Runners*) go with those cards' tasks.
- ADR 0005 (`docs/architecture/decisions/0005-structured-game-events-and-observer.md`): the `ready` event's addendum (T-0330), written by the lead in this task's commit.
- The code, at `autoloop/m3-wave-b` f26e01f0:
  - `ready`, [state.go:335-345](../../../pkg/engine/state.go) (T-0329): readies an Exhausted asset and reports whether it changed. The Ready Phase ([turn.go:11](../../../pkg/engine/turn.go)) is its only caller and logs nothing.
  - The `Op` const block, [ability.go:447-465](../../../pkg/engine/ability/ability.go); `OpGainControl` (line 464) is last.
  - `runStep`'s switch, [effects.go:84-120](../../../pkg/engine/effects.go); `stepGainControl` (lines 172-189) is the skip-and-count form to copy: loop over `g.stepAssets(r, st)` ([effects.go:440](../../../pkg/engine/effects.go)), skip what the op leaves alone, log one event, count it.
  - `stepHeal`'s event (`effects.go:231`): `Player: -1`, `Target: a.ID`, text through the asset's `String` (`%s`), so a face-down asset stays hidden.
  - The event kinds, [events.go:262-288](../../../pkg/engine/events.go); `EventControl` (line 284) is followed by `EventCardMove`.
  - `doc.go:42-43`: the ops list (which also lacks `OpGainControl`), and `doc.go:103-105`: "Regroup N" in "Not built yet".
  - Test helpers: `effectSource` and `effectEvents` (`effect_events_test.go:15`, `:32`), `enactOn` (`opponent_turn_duration_test.go:23`), `tgt` (`targeting_test.go:20`), `actUnit`, `actAbility`, `actExhaust` and `activate` (`activated_test.go:21-43`), `hasAction` and `inAssets` (`gain_control_test.go`), `s.put`, `s.putScratch`, `s.give`, `s.do` (`scenario_test.go`).
- No other code switches on `Op` for this step: `cardload.go:110-113` checks only `Split` and `ControllerChooses`. No card uses `OpReady` yet, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-b`).

## Shape
- `pkg/engine/ability/ability.go`: `OpReady` after `OpGainControl`, commented: each Subject asset that is Exhausted becomes Readied (Regroup, `FR-KWD-002n`). One already Readied may be chosen, stays Readied and doesn't count (`SVY-R57`). Nothing else changes: no new `Step` field, and no readiness criterion on `Filter` (that is G5, a later task).
- `pkg/engine/effects.go`: `runStep` dispatches `ability.OpReady` to a new `stepReady(r, st)`, placed right after `stepGainControl`. For each asset of `g.stepAssets(r, st)`, call `g.ready(a)`. When it returns false (the asset was already Readied), skip it. Otherwise log `Event{Kind: EventReady, Player: -1, Target: a.ID}` with text `"%s readies"` (the asset), and count it. Return the count. No type skip: any asset, a Structure or a Headquarters included, can be Exhausted and readied. Never write `a.Exhausted` here: `ready` is the one place (T-0329). No sweep call (the sweep after each stack item already runs).
- `pkg/engine/events.go`: `EventReady = "ready"` right after `EventControl`, commented: an effect readied an Exhausted battlefield asset (`FR-KWD-002n`).
- `pkg/engine/doc.go`: in the ops list (lines 42-43), add `OpGainControl (a control change, FR-ZON-002)` and `OpReady (Regroup, FR-KWD-002n)` after `OpLookTop (…)`, keeping the sentence's "and" before the last item. In "Not built yet" (lines 104-105), remove "Regroup N, " so the list reads "… and its own hand-active cost reduction, replacement effects other than …".
- The Ready Phase stays as it is: it calls `ready` and logs no `ready` event (its readying is part of the turn, recorded by `turn-start`).

## Tests
New tests go in `pkg/engine/regroup_test.go`. Cards are synthetic (`unit`, `structure`, `actUnit`, `maneuver` in the test files). Player 0 is the active player. Write a local step, `var readyStep = ability.Step{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}`, and enact it on one allied unit with `enactOn(s, ability.AllegianceAllied, readyStep)` (or a local Maneuver like `gainOpposing`, `gain_control_test.go:18`, where a test needs more steps). For steps over many assets, use `SubjectAll` with an explicit `Filter` from an `effectSource`, activated with `activate(src, 0)`. Set `a.Exhausted = true` directly in setup to exhaust an asset.

1. `TestFR_KWD_002n_RegroupReadiesAnExhaustedAsset`: player 0's Exhausted unit in the Main Theater is the one legal target; after the enact it is the same asset (`s.g.Asset(id) == a`), Readied, in the same zone, with the same damage and Armor.
2. `TestFR_KWD_002n_ReadiedAssetMayBeChosenAndStaysReadied` (`// Covers: SVY-R57, FR-TGT-001`; directive #186 (2)): two allied units in the Main Theater, one Readied and one Exhausted, and a Maneuver with one target `tgt(ability.AllegianceAllied, ability.KindUnit, false)` and steps `[readyStep, {Op: ability.OpHeal, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0}]`. The target decision offers both units (the Readied one is legal: no readiness criterion). Script the pick of the Readied unit, which has 3 damage. After it resolves, that unit is still Readied, has 1 damage (the heal still applied), and no `ready` event was logged from the enact; the Exhausted unit is still Exhausted.
3. `TestFR_KWD_002n_RegroupAllReadiesEachExhaustedMatch`: an `effectSource` step `{Op: ability.OpReady, Subject: ability.SubjectAll, Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}`, over: two Exhausted allied units (one in the Main Theater, one in Reserves), one Readied allied unit, an Exhausted allied structure, and an Exhausted opposing unit. After the activation, both allied units are Readied, the structure and the opposing unit are still Exhausted (the filter leaves them alone), and exactly two `ready` events were logged from the activation, in `stepAssets`' order (oldest first). The source is Readied (a free ability doesn't exhaust it), so it logs nothing.
4. `TestFR_KWD_002n_RegroupSelfReadiesTheSource`: `SubjectSelf` (as *Redline Infusion*'s "Ready this unit" will use): `actUnit("Runner", nil, actAbility([]ability.Cost{actExhaust}, ability.Step{Op: ability.OpReady, Subject: ability.SubjectSelf}))` in the Main Theater. After `activate(src, 0)` resolves, the source is Readied again (the cost exhausted it, the step readied it), and exactly one `ready` event names it.
5. `TestFR_KWD_002n_RegroupStepCountsForIfDone`: the step returns how many assets it readied, so `IfDone` reads it. Two scenes, each an `effectSource` ability with steps `[{Op: ability.OpReady, Subject: ability.SubjectAll, Filter: <allied units>}, {Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfDone: true}]` and cards in player 0's deck: with one Exhausted allied unit, player 0's hand grows by one; with every allied unit Readied, the hand doesn't grow.
6. `TestFR_KWD_002n_RegroupedUnitMayAttackAgain`: player 0's Exhausted unit in the Main Theater, with an opposing target it could attack, is not offered `ActAttack` in `s.g.LegalActions()`; after a regroup on it resolves, it is (use `hasAction`, or a scan of `LegalActions` for `ActAttack` with that `Asset`).
7. `TestFR_ZON_005_RegroupReadiesAScratchCompany`: a Scratch Company from `s.putScratch(0)` enters Exhausted (Deploys Exhausted); a regroup with `SubjectAll` over allied units readies it.
8. `TestEffectEvents_ReadyLogsTheChange`: the event of test 1's kind: one `EventReady` event, with `Player` -1, `Target` the unit's ID, `Amount` 0, `Card` empty, and `Detail` `a.String() + " readies"`.
9. `TestEffectEvents_ReadyFaceDownAssetStaysHidden`: a regroup on a Scratch Company: the event's `Detail` doesn't contain the face-down card's name (as `TestEffectEvents_ControlFaceDownAssetStaysHidden`, `gain_control_test.go`, checks).

Named edit of an existing test, in the `test(T-0330)` commit: `TestEventKinds_ValuesAreTheSchema` (`pkg/engine/eventkinds_test.go:35`) gains `{EventReady, "ready"},` right after `{EventControl, "control"},`. No other existing test changes.

Before the implementation, the new tests fail to compile only on the missing `ability.OpReady` and `EventReady`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/effects.go`, `pkg/engine/events.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0330)` commit only): `pkg/engine/regroup_test.go` (new), `pkg/engine/eventkinds_test.go` (the named edit).

## Done When
- [x] The tests above are committed as `test(T-0330): …` and fail before the implementation
- [x] The implementation is committed as `feat(engine): … (T-0330)`, and every test passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` passes
- [x] `go tool task sim-compare -- autoloop/m3-wave-b` passes (no card uses `OpReady`, so every log is byte-identical)
- [x] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-27 lead-architect (wave B run, session 4): Queued with T-0329, split off under the D2 size rule. It is the first wave B shape task, so #186 (`open: before the first wave B shape task`) is applied in it, as its parts say.
- 2026-11-27 lead-architect (wave B run, session 5): Written in full against `autoloop/m3-wave-b` f26e01f0, which has T-0329's `ready`. Board directives first: #186 is `open: before the first wave B shape task`, this one; it applies (1) and (2)'s first test here, (2)'s card test in T-0331, (3) and (4) in the *All-Out War* and *Tempest Runner* tasks. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2), #106, #120, #142, #183 (2): no card or shape of theirs here; #184: no `needsRework` row). No existing equivalent: no step readies (`git grep "Exhausted = false" -- pkg ':!*_test.go'` finds only `ready`). Four non-test files, within the D2 size rule. The ADR 0005 addendum for `ready` is in this commit. FRD 02 `FR-PRM-001`'s op table ("This is the whole set") follows by sync handoff once this merges, which a wave run doesn't dispatch (noted in the run-file row). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-b/T-0330-ready-step`, from `autoloop/m3-wave-b`.
- 2026-11-27 rules-test-author: Wrote pkg/engine/regroup_test.go (TestFR_KWD_002n_RegroupReadiesAnExhaustedAsset, _ReadiedAssetMayBeChosenAndStaysReadied, _RegroupAllReadiesEachExhaustedMatch, _RegroupSelfReadiesTheSource, _RegroupStepCountsForIfDone, _RegroupedUnitMayAttackAgain; TestFR_ZON_005_RegroupReadiesAScratchCompany; TestEffectEvents_ReadyLogsTheChange, _ReadyFaceDownAssetStaysHidden) and the named edit in eventkinds_test.go. Helpers requested: none. Cases left out: none. They fail to compile only on ability.OpReady and EventReady. Test 2 picks the Readied unit through a local chooser that selects the option whose Ref is its ID (not by index); the SubjectAll tests assume the filter Kinds: KindUnit matches a face-down Scratch Company. cardtown lint rules passes.
- 2026-11-27 lead-architect (D4): tests approved. Each of the nine tests checks what FRD 01 says: `FR-KWD-002n` (Exhausted to Readied, state kept, an attack offered again), `SVY-R57` with `FR-TGT-001` line 413 (a Readied unit is offered, stays Readied, logs nothing, and the heal still applies), `FR-ZON-005` (a Scratch Company readies), and the event schema in ADR 0005's T-0330 addendum. The named edit in `eventkinds_test.go` is the only change to an existing test. The helpers they use exist (`wantOptions`, `refs`, `filler`, `onTop`, `putScratch`, whose card is `Filler`). Both assumptions hold: picking by `Ref` is what a player does, and a face-down Scratch Company is a unit (`KindUnit`, `FR-ZON-005`). Status `ready`, tier `sonnet`.
- 2026-11-27 kernel-engineer: Implemented OpReady (ability.go), stepReady after stepGainControl (effects.go, dispatched in runStep; calls `ready`, skips false, logs EventReady with "%s readies", counts), EventReady after EventControl (events.go), and the doc.go ops list and "Not built yet" edits. Reuse: `ready` (T-0329), `stepAssets`, `stepGainControl`'s skip-and-count form; no `Exhausted` write added. Ran in the worktree: `go tool task check` (exit 0, all nine new tests pass), `go tool task sim` (pass), `go tool task sim-compare -- autoloop/m3-wave-b` (byte-identical), `go tool task sim-matrix` (exit 0). Nothing special for the reviewer beyond the doc.go sentence, where I turned "and OpLookTop" into a plain list item so "and" precedes the new last item.

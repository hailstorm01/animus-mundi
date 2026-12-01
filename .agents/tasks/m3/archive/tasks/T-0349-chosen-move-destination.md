---
id: T-0349
title: "A move's destination chosen on placement with the target, Reserves or the Main Theater, a timeout takes Reserves (wave C shape G14, sonnet)"
kind: shape
tier: sonnet
wave: C
status: done
branch: m3/autoloop-wave-c/T-0349-chosen-move-destination
depends_on: [T-0348]
claims: [shape:Step.ChooseTo (an OpMoveZone whose destination is chosen on placement, SVY-R62), func:engine.chooseDestinations]
cards: []
requirements: [FR-ZON-002, FR-TGT-001, FR-MOD-001]
---

## Goal
Survey §3 G14 (line 68), directive #187 (1), `SVY-R62` (FRD 01 line 431, and line 460 for the timeout): when an effect moves a unit to *"the Main Theater or Reserves"*, the zone is chosen on placement with the target, both zones are always offered, a timeout takes Reserves, and choosing the zone the unit is already in moves nothing. `ability.Step` gains `ChooseTo`, and placement asks the destination of each such step through T-0348's one `chooseZone`, after the targets. First card: *Sandstorm Lightbringer* (*"Exhaust: Move chosen allied unit to the Main Theater or Reserves."*), whose definition stays in its card task, as *Piston Fist Prototype*'s did after G12 (T-0345), to keep `Allowed Files` at four non-test files.

Readings this task fixes (no ruling needed):
- **After the targets.** `SVY-R62` says *"with the target"*, and `chooseOnPlacement` already orders modes, then targets (`FR-MOD-001` §5, `SVY-R3`). The destination is the last choice on placement, so a player sees the unit before choosing where it goes.
- **Both zones, Reserves first, whatever the target.** Both are offered even when the chosen unit is already in one of them (FRD 01 line 431: *"Either zone may be chosen. A unit already there does not move."*). Reserves is listed first, so `chooseZone`'s timeout and invalid-answer fallback, the first listed, takes Reserves (FRD 01 line 460).
- **The zone is the stack item's, not the definition's.** The item resolves an effect whose `ChooseTo` step has `To` set to the chosen zone. The card's definition is never written to, so every placement asks again (as `shiftSlots` already keeps a mode's slices).
- **The rest is `stepMoveZone` as today.** It reads `To`, and a unit already there doesn't move, logs no `EventMove` and fires no `HookMoves` (`moveOnBattlefield` is never called).

Not this task:
- *Sandstorm Lightbringer*'s definition: its card task (wave C).
- A `ChooseTo` step whose target slot has no legal entity still asks the zone, and the move then does nothing. *Sandstorm Lightbringer*'s activated ability is never placed with no legal target (`placeable`, `SVY-R29`), and no other card has the step.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 431, *Choosing a Destination Zone* (`SVY-R62`); line 460, the timeout (`FR-MOD-001` §6); `FR-TGT-001` (targets chosen on placement); `FR-ZON-002` (a move between battlefield zones).
- Card text, `data/cards/units-and-structures-concordia.csv` line 6: *Sandstorm Lightbringer*, *"Exhaust: Move chosen allied unit to the Main Theater or Reserves."* (not built here).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G14 (line 68), §2 wave C row.
- Directive #187 (1) on `BOARD.md`: the last part of #187 left. This task applies it.
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 40 (the `Step` line), which the lead updates in this task's commit.
- The code, at `autoloop/m3-wave-c` eddd1eed:
  - [ability.go:484](../../../../../pkg/engine/ability/ability.go) `OpMoveZone`'s comment, and [ability.go:509-528](../../../../../pkg/engine/ability/ability.go) `Step`, whose `To` comment (line 518) says what `OpMoveZone` reads.
  - [placement.go:34-44](../../../../../pkg/engine/placement.go) `chooseOnPlacement`: modes, then `chooseTargets`. Both placement paths go through it: `declare` (a Maneuver, an activated ability, a deploy) and `placeTrigger` ([trigger.go:283](../../../../../pkg/engine/trigger.go)). [placement.go:364-386](../../../../../pkg/engine/placement.go) `shiftSlots`: new slices, never the definition's.
  - [zones.go:286-315](../../../../../pkg/engine/zones.go): `battlefieldZone` (the shape zone to the engine zone) and `chooseZone(p, prompt, zones)`, the one `DecideZone`: a single zone unasked, a timeout or an invalid answer takes the first listed. [freedeploy.go:29](../../../../../pkg/engine/freedeploy.go) is its other caller.
  - [effects.go:165-185](../../../../../pkg/engine/effects.go) `stepMoveZone`: reads `To` through `battlefieldZone`, skips a unit already there. No other code reads an `OpMoveZone` step's `To` (`git grep -n '\.To\b' -- pkg cmd`).
  - [cardload.go:113](../../../../../pkg/engine/cardload.go) `checkStepReads`: the `IfKilled`, `Split` and `ControllerChooses` checks, each rejecting a field off its op.
  - [doc.go:39](../../../../../pkg/engine/doc.go): the Chooser bullet, which names *"the zone of a free deploy (DecideZone, SVY-R43)"*.
  - Test helpers and patterns: `moveStep`, `choosesAssets` and `enactFree` (`move_zone_test.go:17-49`); `s.script`, `s.asked`, `kindsOf`, and the zone-answer pattern of `rrGuerrillas` (`cards_path_reavers_rush_test.go:144-158`); `startTrigger`, `startStructure` and `s.endTurn` (`turn_start_trigger_test.go:14-35`); `move_hook_test.go` for `HookMoves`; `wantLoadError` and `shapeDef` (`card_test.go:114`, and the `IfKilled` rejection table near line 340).
- No definition uses `ChooseTo`, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/ability/ability.go`: `Step` gains, after `IfKilled`,
  ```go
  ChooseTo bool // OpMoveZone only, with To ZoneAny: the ability's controller chooses To on placement, after the targets, between their Reserves and their Main Theater, both always offered, Reserves listed first so a timeout takes it (SVY-R62). LoadCards rejects it anywhere else
  ```
  `To`'s comment and `OpMoveZone`'s comment each add that `ChooseTo` chooses `To` on placement.
- `pkg/engine/placement.go`:
  - `chooseOnPlacement` asks, in rules order, the modes, then the targets (`chooseTargets`), then the destinations (`chooseDestinations`), and returns the effect `chooseDestinations` gives with the chosen targets. Its doc comment says so.
  - `chooseDestinations(pl placement, e ability.Effect) ability.Effect`: for each step with `ChooseTo`, in step order, `g.chooseZone(pl.controller, pl.label+": choose the zone to move to", []Zone{ZoneReserves, ZoneMainTheater})`, and the step's `To` becomes the matching `ability.Zone`. It returns `e` unchanged when no step has `ChooseTo`, and otherwise `e` with a new `Steps` slice (`slices.Clone`): a definition's `Steps` is never written to (`shiftSlots`). No second zone question and no second `Decision`: `chooseZone` is the one place.
- `pkg/engine/cardload.go` `checkStepReads`: rejects `ChooseTo` on any op but `OpMoveZone`, and with `To` set (`To != ability.ZoneAny`), with an error that names `Step.ChooseTo`, as the other checks name their field.
- `pkg/engine/doc.go`: the Chooser bullet's *"the zone of a free deploy (DecideZone, SVY-R43)"* becomes *"the zone of a free deploy or of a move's destination (DecideZone, SVY-R43, SVY-R62)"*.
- Nothing else: `stepMoveZone`, `declare`, `placeTrigger` and `chooseZone` don't change, and there is no new decision kind, event or stack item field.

## Tests
New scenario tests go in `pkg/engine/move_destination_test.go`. Cards are synthetic. `chosenMove` below means `ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, Target: 0, ChooseTo: true}`, and `alliedUnit` a target slot `ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}`. Unless a test says otherwise, player 0 enacts a free Maneuver whose effect is `alliedUnit` plus `chosenMove` (as `enactFree` does), answering the target and then the zone with `s.script`. Each test names its `// Covers:` line.

1. `TestFR_TGT_001_MoveDestinationIsAskedOnPlacementAfterTheTarget` (`// Covers: SVY-R62, FR-TGT-001`): two allied units, A in Reserves and B in the Main Theater, so the target is asked. Player 0 is asked exactly two decisions on placement, in this order: the target, then a `DecideZone` whose options are, in order, Reserves and the Main Theater. Both cases, (a) choosing A (in Reserves) and (b) choosing B (in the Main Theater), offer both zones.
2. `TestFR_ZON_002_ChosenDestinationMovesTheUnit` (`// Covers: SVY-R62, FR-ZON-002`): (a) A in Reserves, the Main Theater chosen: A is in player 0's Main Theater; (b) B in the Main Theater, Reserves chosen: B is in player 0's Reserves. In each case one `EventMove` is logged for it.
3. `TestFR_ZON_002_ChoosingTheUnitsOwnZoneMovesNothing` (`// Covers: SVY-R62`): (a) A in Reserves, Reserves chosen; (b) B in the Main Theater, the Main Theater chosen. Each stays where it is, no `EventMove` is logged, and a `HookMoves` trigger on it (as in `move_hook_test.go`) doesn't fire.
4. `TestFR_MOD_001_MoveDestinationTimeoutTakesReserves` (`// Covers: SVY-R62, FR-MOD-001`): B in the Main Theater is chosen, and the zone question (a) times out, (b) gets an invalid answer (a pick out of range). Either way B is in player 0's Reserves.
5. `TestFR_TGT_001_MoveDestinationIsNotAskedAgainOnResolution` (`// Covers: SVY-R62, FR-TGT-001`): A in Reserves, the Main Theater chosen on placement. Player 0 is asked nothing more once the item is on the stack, through its resolution, and A ends in the Main Theater.
6. `TestFR_TGT_001_EachPlacementChoosesItsOwnDestination` (`// Covers: SVY-R62`): two assets of one synthetic structure card (`startStructure`), each with a start-of-turn trigger (`startTrigger`) whose effect is `alliedUnit` plus `chosenMove`, so both are placed in one flush from one definition. Two allied units, A in Reserves and B in the Main Theater. The first trigger placed chooses A and the Main Theater, the second B and Reserves. After both resolve, A is in the Main Theater and B in Reserves, and the card's definition still has `To` `ZoneAny` on that step.
7. `TestLoadCards_ChooseToIsReadOnlyOnAMove` (`// Covers: SVY-R62`): `wantLoadError(t, shapeDef(…), "Test Unit", "Step.ChooseTo")` for (a) `ChooseTo` on an `OpDealDamage` step, and (b) `ChooseTo` on an `OpMoveZone` step with `To: ability.ZoneReserves`. (c) An `OpMoveZone` step with `ChooseTo` and `To` `ZoneAny` loads.

No existing test changes. Before the implementation, the new test file fails to compile only on the missing `Step.ChooseTo`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/placement.go`, `pkg/engine/cardload.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0349)` commit only): `pkg/engine/move_destination_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0349): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0349)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition uses `ChooseTo`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 8): Queued with T-0348 (D2.4), in T-0348's commit. Applies #187 (1), the last part of #187 left. Written in full when T-0348 is `done`.
- 2026-11-30 lead-architect (wave C run, session 10): Written in full against `autoloop/m3-wave-c` eddd1eed (T-0348 `done`, merge 247ef3b1, gave `chooseZone`). Board directives first (D2.0): nothing is `open: before` this task but #187, whose part (1) it applies; #182 is the *Dread Manifestation* card task's, and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). No existing equivalent: the zone is asked through the one `chooseZone`, and `chooseDestinations` copies the steps as `shiftSlots` does, writing nothing to a definition. M2 design note `Step` line updated in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0349-chosen-move-destination`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote `pkg/engine/move_destination_test.go` (started from an unverified draft left by a cut-off run, each test checked against the Tests section, FRD 01 lines 431 and 460). Tests: `TestFR_TGT_001_MoveDestinationIsAskedOnPlacementAfterTheTarget`, `TestFR_ZON_002_ChosenDestinationMovesTheUnit`, `TestFR_ZON_002_ChoosingTheUnitsOwnZoneMovesNothing`, `TestFR_MOD_001_MoveDestinationTimeoutTakesReserves`, `TestFR_TGT_001_MoveDestinationIsNotAskedAgainOnResolution`, `TestFR_TGT_001_EachPlacementChoosesItsOwnDestination`, `TestLoadCards_ChooseToIsReadOnlyOnAMove`. Helpers requested: none (local `mdChooser` etc. live in the test file). `go vet` fails only on the missing `Step.ChooseTo`; `cardtown lint rules` passes. Nothing left out. Note: test 1 reads zone option labels for "reserves"/"main".
- 2026-12-01 lead-architect (wave C run, session 11): Tests approved (D4), status `ready`. Session 10 was cut off by a usage limit after dispatching the test author; this session removed its leftover worktrees and re-dispatched the test author, who checked and committed the draft (6d7c3521). Each test checked against FRD 01 lines 431 and 460 (`SVY-R62`) and the Tests section. Test 1's labels come from `Zone.String()` through the existing `chooseZone`, so they don't depend on wording the engineer picks. The lead dry-ran the Shape (not committed): all seven tests pass, `go vet` is clean; a mutant that writes `To` into the definition's `Steps` fails test 6, and one that asks the zone before the target fails test 1.
- 2026-12-01 kernel-engineer: Implemented. `ability.Step.ChooseTo` (ability.go, with `To` and `OpMoveZone` comments); `chooseOnPlacement` now returns `chooseDestinations(pl, e)` after `chooseTargets`; `chooseDestinations` asks `g.chooseZone(pl.controller, ..., {Reserves, MainTheater})` per `ChooseTo` step and writes `To` into a `slices.Clone` of the steps (definition untouched); `checkStepReads` rejects `ChooseTo` off `OpMoveZone` or with `To` set (error names `Step.ChooseTo`); doc.go Chooser bullet updated. Reuse: `chooseZone` and `battlefieldZone`/`stepMoveZone` unchanged. Ran: the seven new tests pass; `go tool task check` exit 0; `go tool task sim` exit 0; `go tool task sim-compare -- autoloop/m3-wave-c` PASS byte-identical; `go tool task sim-matrix` passed. Reviewer: a `ChooseTo` step inside a chosen mode relies on `chooseModes` returning an effect whose `Steps` hold the mode's steps.
- 2026-12-01 lead-architect (wave C run, session 11): Approved (D5), merged into `autoloop/m3-wave-c` as 7948d777 (`--no-ff`; its tree is the reviewed branch's). Scope: only the four `Allowed Files` and the task file changed after the `test(T-0349)` commit, and no test was touched (`git diff 6d7c3521 <branch> -- '*_test.go'` is empty). Fences: no card name, no new decision kind, event or stack item field; `stepMoveZone`, `declare`, `placeTrigger` and `chooseZone` unchanged. Reuse: the zone is asked only through `chooseZone`; `chooseDestinations` clones `Steps` before writing, as `shiftSlots` does; a `ChooseTo` step in a mode is reached because `chooseModes` joins the chosen modes' steps into `e.Steps` first. The engine-to-shape zone conversion in `chooseDestinations` (Reserves or else the Main Theater, from a two-zone list it builds itself) is the inverse of `battlefieldZone`, not a second copy of a rule, so no directive. Gates re-run in a scratch worktree of the branch at 189a577b: `go tool task check` exit 0, `go tool task sim` exit 0, `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]` (byte-identical), `go tool task sim-matrix` exit 0. Directive #187 is now fully applied and archived.

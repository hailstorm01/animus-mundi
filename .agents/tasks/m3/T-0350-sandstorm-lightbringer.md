---
id: T-0350
title: "Sandstorm Lightbringer: exhaust to move a chosen allied unit to the Main Theater or Reserves, the zone chosen on placement (wave C card, flash)"
kind: card
tier: flash
wave: C
status: in-progress
branch: m3/autoloop-wave-c/T-0350-sandstorm-lightbringer
depends_on: [T-0349]
claims: [card:Sandstorm Lightbringer]
cards: [Sandstorm Lightbringer]
requirements: [FR-ACT-001, FR-ACT-002, FR-TRN-003, FR-SET-004, FR-TGT-001, FR-TGT-003, FR-MOD-001, FR-ZON-002, FR-ZON-004]
---

## Goal
*Sandstorm Lightbringer* (Concordia unit, Sands Mage, R1 T1, 1/4, deploys to Reserves only, two copies in `data/decks/concordia-starter.txt`): *"Exhaust: Move chosen allied unit to the Main Theater or Reserves."* It only combines shapes that are `done`: an activated ability whose one cost is `CostExhaustSelf`, one exactly-one slot of allied units (no *"another"*, so the Lightbringer may choose itself, `SVY-R34`; only stated criteria count, `SVY-R57`), and an `OpMoveZone` step on it with T-0349's `ChooseTo` (`SVY-R62`: the zone is asked on placement after the target, both zones always offered, Reserves first, a timeout takes Reserves, a unit already in the chosen zone doesn't move). A move to Reserves goes to the unit's controller's Reserves (`SVY-R65`, `stepMoveZone` already). It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 6): Concordia unit, subtypes Sands, Mage; Requisition 1, Tactics 1; deployment zones `RESERVES`; power 1, Health 4; yields R2 T2.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 142: G14, `SVY-R62`), §3 G14 (line 68), §2 wave C row (line 37).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-TGT-001` (line 407 on: only stated criteria count, `SVY-R57`, line 413, with Ward still applying, `FR-KWD-002h`; *"another"* is what excludes the source, `SVY-R34`, line 430; *Choosing a Destination Zone*, `SVY-R62`, line 431); `FR-MOD-001` (line 448 on: §1 Single-Option Fast-Path; §6, the destination zone timeout takes Reserves, line 460); `FR-ZON-002` (line 271 on: a unit moves between Reserves and the Main Theater by effect; a move to Reserves goes to the controller's, `SVY-R65`, line 273; Headquarters and structures can't be moved, line 272); `FR-ZON-004` (line 278 on: a move between battlefield zones keeps damage, Armor, modifiers and readiness); `FR-ACT-001` and `FR-ACT-002` (line 388 on: costs paid on activation, an Exhausted asset can't pay an exhaust cost); `FR-TRN-003` (line 393 on: deployment zones); `FR-SET-004` (line 201: no summoning sickness); `FR-TGT-003` (line 435 on: a target gone at resolution is skipped).
- Board directives: none due here (#181 is Deliverable 6a's; #182 the *Dread Manifestation* task's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'; #198 is asked before the *Cathedral of Self* task).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` 33b80c54: `Step.ChooseTo` (T-0349; `ability/ability.go`), read by `chooseDestinations` ([placement.go:52](../../../pkg/engine/placement.go)) after `chooseTargets` in `chooseOnPlacement` (placement.go:39), through the one `chooseZone` ([zones.go:303](../../../pkg/engine/zones.go)); `stepMoveZone` ([effects.go:170](../../../pkg/engine/effects.go)); `checkStepReads` accepts `ChooseTo` only on `OpMoveZone` with `To` `ZoneAny` ([cardload.go:121](../../../pkg/engine/cardload.go)). Existing cards with the same parts: *Tempest Runner* (`CostExhaustSelf`, an allied-unit slot; `concordia.go`) and *Tempest City Ray* (`OpMoveZone` on a chosen unit). Existing tests of the generic rules: `move_destination_test.go` (T-0349), whose `s.mdChooser`, `mdReserves` and `mdMain` are package-level test helpers this task may reuse.

### Definition (the engineer adds it to `concordiaDefs`, between *Leyline Regrowth* and *Seismic Instability*)
- `"Sandstorm Lightbringer"`, `Text`: `[]string{"Exhaust: Move chosen allied unit to the Main Theater or Reserves."}`.
- `Activated`: one, with
  - `Costs`: `{Kind: ability.CostExhaustSelf}`.
  - `Effect`:
    - `Targets`: one slot, `{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}}`.
    - `Steps`: one, `{Op: ability.OpMoveZone, Subject: ability.SubjectTarget, Target: 0, ChooseTo: true}`.

A lead probe with this definition on the run branch at 33b80c54, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_lightbringer_test.go` (one file per Concordia card), from the CSV text, loading the real card (`s.card("Sandstorm Lightbringer")`), in the style of `cards_concordia_tempest_runner_test.go` and `move_destination_test.go`. Player 0 controls the Lightbringer, which is Readied in player 0's Reserves (the only zone it deploys to), and is the active player, unless a case says otherwise. Reuse the existing test helpers (`s.put`, `s.putScratch`, `s.putControlled`, `s.moveTo`, `s.card`, `s.deployPaid`, `s.reject`, `s.do`, `s.script`, `s.asked`, `s.alive`, `s.setPool`, `s.mdChooser`, `mdReserves`, `mdMain`, `activate`, `offersActivate`, `targetAsk`, `wantOptions`, `kindsOf`, `effectEvents`, `inAssets`, `exhausted`, `recorder`, `stormKill`, `unit`, `structure`). A Headquarters is `s.g.Players[p].HQ`; the Main Theater is `s.g.Theater`. Where only one unit is legal, the target is picked without asking (`FR-MOD-001` §1): the zone is still asked.

- `TestCard_SandstormLightbringer_DeploysToReservesAsOneFour` (`FR-TRN-003`, `FR-SET-004`): deployed with R1 T1 to Reserves, it is a 1/4 unit in player 0's Reserves, Readied, the pool is empty, and Activate is offered at once (no summoning sickness). A deploy to the Main Theater is rejected and the card stays in hand.
- `TestCard_SandstormLightbringer_MovesAnAlliedUnitFromReservesToTheMainTheater` (`SVY-R62`, `FR-ZON-002`, `FR-ZON-004`, `FR-ACT-001`): allied unit A in Reserves, Exhausted, with 1 damage, 1 Armor and a power modifier; allied unit B in the Main Theater, so the target is asked; pool R3 T3. Choosing A and then the Main Theater: player 0 was asked, on placement, exactly a `DecideTarget` and then a `DecideZone` (`kindsOf`); A is the same asset, in the Main Theater and not in Reserves, still Exhausted with its damage, Armor and modifier; one `EventMove` naming A; the Lightbringer is Exhausted and still in Reserves; B didn't move; the pool is still R3 T3 (exhaust is the only cost).
- `TestCard_SandstormLightbringer_MovesAnAlliedUnitFromTheMainTheaterToReserves` (`SVY-R62`, `FR-ZON-002`): A in Reserves and B in the Main Theater; choosing B and then Reserves puts B in player 0's Reserves, not in the Main Theater, with one `EventMove` naming it.
- `TestCard_SandstormLightbringer_MayMoveItself` (`SVY-R34`, `FR-TGT-001`, `FR-MOD-001` §1): the Lightbringer is player 0's only unit, so it is the only legal target and isn't asked; the zone is. Choosing the Main Theater moves the Lightbringer there, Exhausted.
- `TestCard_SandstormLightbringer_OffersEveryAlliedUnitAndNothingElse` (`FR-TGT-001`, `SVY-R57`, `FR-KWD-002h`, `FR-ZON-002`, `SVY-R65`): on the battlefield, besides the Lightbringer, are player 0's Readied unit in the Main Theater, Exhausted unit in Reserves, Scratch Company (`s.putScratch`), Warded unit, a unit player 1 owns and player 0 controls (`s.putControlled(1, 0, …)`) and a structure; player 1's units in both zones and a structure; and both Headquarters. The target question offers exactly the Lightbringer and player 0's five units, with Min 1 and Max 1.
- `TestCard_SandstormLightbringer_ChoosingTheUnitsOwnZoneMovesNothing` (`SVY-R62`): (a) A in Reserves with Reserves chosen; (b) B in the Main Theater with the Main Theater chosen. Each stays where it is, no `EventMove` is logged, and the Lightbringer is Exhausted (its cost is paid regardless).
- `TestCard_SandstormLightbringer_ZoneTimeoutTakesReserves` (`SVY-R62`, `FR-MOD-001` §6): B in the Main Theater is chosen, and the zone question times out. B is in player 0's Reserves.
- `TestCard_SandstormLightbringer_ControlledUnitGoesToItsControllersReserves` (`SVY-R65`, `FR-ZON-002`): a unit player 1 owns and player 0 controls, in the Main Theater, chosen with Reserves. It is in player 0's Reserves, not player 1's, and player 0 still controls it.
- `TestCard_SandstormLightbringer_NotOfferedWhileExhausted` (`FR-ACT-002`): with the Lightbringer Exhausted and an allied unit in the Main Theater, Activate is not offered and is rejected, and nothing moves.
- `TestCard_SandstormLightbringer_TargetGoneMovesNothing` (`FR-TGT-003`): the chosen unit (B, in the Main Theater) is removed between the placement and the resolution, through a `recorder` whose `onEvent` calls `stormKill` on the activated ability's `place` event (as the *Frostfire Breath* tests do for a Maneuver). No `EventMove` is logged after the placement, no other unit moves, and the Lightbringer stays Exhausted.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0350)` commit only): `pkg/engine/cards_concordia_lightbringer_test.go` (new)

## Done When
- [ ] The tests above are committed as `test(T-0350): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_SandstormLightbringer`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 11's session): Written in full against `autoloop/m3-wave-c` 33b80c54, where every wave C shape (G9 to G14, T-0342 to T-0349) is `done`. The first wave C card task, in the order the last row gave. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185 (4), #188 and #189 name other tasks; #198 is asked before the *Cathedral of Self* task), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan* (#197, #199), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (`CostExhaustSelf`, the allied-unit slot, `OpMoveZone` with T-0349's `ChooseTo`), so no kernel change and no duplicate. Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` all exit 0; `sim-compare` differs only in the stress logs, which now play the card. Status `tests` on `m3/autoloop-wave-c/T-0350-sandstorm-lightbringer`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote pkg/engine/cards_concordia_lightbringer_test.go: TestCard_SandstormLightbringer_ DeploysToReservesAsOneFour, MovesAnAlliedUnitFromReservesToTheMainTheater, MovesAnAlliedUnitFromTheMainTheaterToReserves, MayMoveItself, OffersEveryAlliedUnitAndNothingElse, ChoosingTheUnitsOwnZoneMovesNothing (two subtests), ZoneTimeoutTakesReserves, ControlledUnitGoesToItsControllersReserves, NotOfferedWhileExhausted, TargetGoneMovesNothing. Helpers requested: none (reuses mdChooser, mdReserves, mdMain). Cases left out: none. go vet clean, lint rules passes, tests fail as expected (card not yet defined). Note: the Lightbringer is itself a legal target, so the target is asked whenever another allied unit exists.
- 2026-12-01 lead-architect (D4): tests approved (round 1), status `ready`, tier `flash`. aa8c9222 adds the ten tests under Tests in the new `cards_concordia_lightbringer_test.go`, with the file-local `slScene` and T-0349's `s.mdChooser`, `mdReserves` and `mdMain`. No existing test changed. Each test checks what the text it cites says: `SVY-R62` (target then zone on placement, both directions, the unit's own zone moves nothing, a timeout takes Reserves), `SVY-R34` (no *"another"*, so it may move itself), `SVY-R57` with `FR-TGT-001` and `FR-KWD-002h` (every allied unit, Scratch, Warded and controlled ones included, nothing else), `SVY-R65` (a controlled unit goes to its controller's Reserves), `FR-ZON-004` (a move keeps readiness, damage, Armor and modifiers), `FR-ACT-001` and `FR-ACT-002` (exhaust is the only cost; not offered while Exhausted), `FR-TRN-003` and `FR-SET-004` (R1 T1, Reserves only, activatable at once) and `FR-TGT-003` (a gone target moves nothing). Nine fail on the run branch's code; the tenth, `NotOfferedWhileExhausted`, is a negative case that passes there because the card has no ability yet (as *Tempest Runner*'s did), and it fails with the probe once the exhaust cost is dropped. All ten pass with the lead's probe Definition. Each of five lead mutants fails 1 to 3 of them (no `Allegiance`, `Other: true`, a fixed `To: ZoneReserves` in place of `ChooseTo`, no `Kinds`, an extra T1 cost).

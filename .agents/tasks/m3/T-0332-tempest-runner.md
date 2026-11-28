---
id: T-0332
title: "Tempest Runner: exhaust to regroup another chosen allied unit in the same zone (wave B card, flash)"
kind: card
tier: flash
wave: B
status: in-progress
branch: m3/autoloop-wave-b/T-0332-tempest-runner
depends_on: [T-0330]
claims: [card:Tempest Runner]
cards: [Tempest Runner]
requirements: [FR-KWD-002n, FR-ACT-001, FR-ACT-002, FR-TGT-001, FR-TGT-002, FR-TGT-003, FR-MOD-001, FR-SET-004, FR-TRN-003, FR-KWD-002h, FR-ZON-004, FR-ZON-005, FR-TRN-001]
---

## Goal
*Tempest Runner* (Concordia unit, Cavalry, Tempest; 3 Requisition / 0 Tactics; 3 power, 2 health; Main Theater or Reserves; three copies in `data/decks/concordia-starter.txt`): *"Exhaust: Regroup another chosen allied unit in the same zone."* It only combines shapes that are `done`: an activated ability with *Icewind Regent*'s `CostExhaustSelf` cost, one target slot of allied units that excludes its source (`Filter.Other`, `SVY-R34`: "another" with no earlier slot) and reads the zone locked on placement (`ZoneRefSame`, `SVY-R44`), with no readiness criterion (`SVY-R57`), and T-0330's `OpReady` on it. It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Directive #186 (4): two *Tempest Runners* can ready each other endlessly; check that the sim policies and the turn clock end such a turn. The engine half is a card test (two Runners ready each other, and each may activate again), the policy half a `pkg/sim` test that both policies end that turn. The turn clock half needs no code: the engine has no match clocks yet (`pkg/engine/doc.go`, "Not built yet": "match clocks"), so no clock can end a turn there, and in `cardtown play` the human player ends the turn. FRD 01's Main Phase Turn Clock (`FR-TRN-001`, line 334: 75 seconds, then the Reserve Time Bank, then the End Phase) ends it in a clocked match, whenever clocks are built.

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 18): Concordia unit, subtypes Cavalry, Tempest; Requisition cost 3, Tactics cost 0; Deployment Zones Main Theater, Reserves; power 3, health 2; yields R1 T2.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 135: G4, `SVY-R34`, `SVY-R44`, `SVY-R57`), §3 G4 (line 58), §2 wave B row (line 36), and `SVY-R57` (line 91).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-KWD-002n` Regroup (line 654); `FR-TGT-001` (line 407 on), with "In the Same Zone" Is Locked on Placement (`SVY-R44`, line 421) and Only Stated Criteria Count (`SVY-R57`, line 413: "*Tempest Runner* may choose a Readied unit"); `FR-TGT-002`'s "Another" Targets (`SVY-R34`, line 430: "With no earlier slot in its clause, it must differ from the effect's source (*Tempest Runner*)"); `FR-ACT-001` and `FR-ACT-002` (line 388 on: costs paid on declaration, an exhaust cost needs the asset Readied) with An Activated Ability Needs Its Required Targets (`SVY-R36`); `FR-TGT-003` (line 435 on: a target illegal at resolution, a source gone); `FR-ZON-004` (last-known information); `FR-MOD-001` (line 448 on: §1 Single-Option Fast-Path; §6 timeouts, `SVY-R16`); `FR-SET-004` (line 201: no summoning sickness); `FR-KWD-002h` Ward (it stops only opponents); `FR-ZON-005` (a Scratch Company is a unit); `FR-TRN-003` (deploying to a printed zone).
- Board directive #186: (1) and (2) applied (T-0330, T-0331); (4) here; (3) goes with *All-Out War*.
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave B).
- The code, at `autoloop/m3-wave-b` d029d2fc: `OpReady` and `stepReady` (T-0330; `effects.go`), which skips a Readied asset and logs one `ready` event (`EventReady`) per asset it readies; `CostExhaustSelf` (*Icewind Regent*, *Tempest City Ray*); `Filter.Other` and `ZoneRefSame` (*Ancestral Monument*'s aura, `path.go`; the activated-ability placement locks the zone through `sameZoneLock`, `placement.go`). The sim policies: `ProgressPolicy` picks an Attack, March, Scratch or Activate with probability 0.9 when nothing better is legal, else `EndTurn`; `RandomPolicy` ends the turn with probability `DefaultEndBias` (0.1) on each call (`pkg/sim/policy.go`, `sim.go`).

### Definition (the engineer adds it to `concordiaDefs`, right after *Tempest City Ray*)
- `"Tempest Runner"`, `Text`: `[]string{"Exhaust: Regroup another chosen allied unit in the same zone."}`.
- `Activated`: one ability:
  - `Costs`: `[]ability.Cost{{Kind: ability.CostExhaustSelf}}`.
  - `Effect.Targets`: one slot, `Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true, ZoneRef: ability.ZoneRefSame}`.
  - `Effect.Steps`: `[]ability.Step{{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}}`.

A lead probe with this definition on the run branch at d029d2fc, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0). A throwaway `pkg/sim` probe of the policy test below, also reverted, ended every turn within 6 actions over 64 seeds of each policy, with up to 5 `ready` events in one turn.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
Engine card tests go in a new file `pkg/engine/cards_concordia_tempest_runner_test.go`, from the CSV text, loading the real card (`s.card("Tempest Runner")`), in the style of `cards_concordia_tempest_ray_test.go` (an activated ability with an exhaust cost) and T-0330's `regroup_test.go`. Player 0 controls the Runner and is the active player, unless a case says otherwise. Reuse the existing test helpers (`s.put`, `s.putScratch`, `s.give`, `s.card`, `s.cardWithTrigger`, `exhaustTrigger`, `s.setPool`, `s.script`, `s.asked`, `s.alive`, `s.do`, `s.reject`, `s.deployPaid`, `activate`, `offersActivate`, `assetOf`, `effectEvents`, `targetAsk`, `wantOptions`, `inAssets`, `unit`, `structure`). Set `a.Exhausted = true` directly in setup. Where a case needs the target question asked, give it at least two legal units, so the Single-Option Fast-Path doesn't take the pick.

- `TestCard_TempestRunner_DeploysToEitherZone` (`FR-TRN-003`): with R3 it deploys to the Main Theater, and in another scene to Reserves, as a 3/2 unit, Readied, with the 3 Requisition spent.
- `TestCard_TempestRunner_RegroupsAnotherAlliedUnitInTheSameZone` (`FR-KWD-002n`, `FR-ACT-001`): a Readied Runner and two Exhausted allied units in the Main Theater. Activating it and choosing one leaves the Runner Exhausted (its cost) and the chosen unit Readied; the other is still Exhausted. Exactly one `ready` event is logged from the activation, naming the chosen unit. The pool is unchanged (the ability costs no resources).
- `TestCard_TempestRunner_OffersOnlyOtherAlliedUnitsInItsZone` (`FR-TGT-001`, `SVY-R44`, `SVY-R34`, `FR-ZON-005`): the Runner in the Main Theater, with in the Main Theater an Exhausted allied unit, a Readied allied unit, an allied Scratch Company (`s.putScratch`), an allied structure and an opposing unit; an Exhausted allied unit in player 0's Reserves; and both Headquarters. The target question offers exactly the three allied units in the Main Theater (the Runner itself is not offered). Mirror case (`t.Run`): the Runner in player 0's Reserves, two allied units in player 0's Reserves, one allied unit in the Main Theater and one opposing unit in player 1's Reserves: it offers exactly the two allied units in player 0's Reserves.
- `TestCard_TempestRunner_ReadiedUnitMayBeChosen` (`// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n`): one Readied and one Exhausted allied unit beside the Runner. The target question offers both. Choosing the Readied one leaves it Readied, logs no `ready` event, and still exhausts the Runner. The Exhausted one is still Exhausted.
- `TestCard_TempestRunner_AlliedWardedUnitIsOffered` (`FR-KWD-002h`): an allied Warded unit beside the Runner is offered next to another allied unit (Ward stops only opponents).
- `TestCard_TempestRunner_NeedsAnotherAlliedUnitInItsZone` (`SVY-R36`, `FR-ACT-001`): with the Runner alone in the Main Theater, an allied unit in player 0's Reserves and an opposing unit in the Main Theater, Activate is not offered (`offersActivate`) and `s.reject(activate(r, 0))` leaves the Runner Readied. Once an allied unit is put in the Main Theater, it is offered.
- `TestCard_TempestRunner_NotOfferedWhileExhausted` (`FR-ACT-002`): an Exhausted Runner beside an Exhausted allied unit is not offered Activate, and a rejected Activate readies nothing.
- `TestCard_TempestRunner_MayActivateTheTurnItDeploys` (`FR-SET-004`): a Runner deployed this turn (`s.deployPaid` to the Main Theater, beside an allied unit there) is offered Activate right away.
- `TestCard_TempestRunner_OneLegalUnitIsTakenUnasked` (`FR-MOD-001` §1): with one other allied unit in its zone (Exhausted), no target question is asked of player 0, and that unit ends Readied.
- `TestCard_TempestRunner_TimeoutTakesTheFirstOption` (`FR-MOD-001` §6, `SVY-R16`): with two Exhausted allied units in its zone, an `Answer{Timeout: true}` to the target question readies the first option in fixed order (read it from the asked decision), and the other stays Exhausted.
- `TestCard_TempestRunner_TwoRunnersReadyEachOther` (`FR-KWD-002n`, `FR-ACT-002`; directive #186 (4)): two real Runners A (Readied) and B (Exhausted) in player 0's Main Theater, alone there. A activates, taking B unasked: B is Readied and A Exhausted. B activates, taking A: A is Readied and B Exhausted, and A is offered Activate again. Two `ready` events in all, naming B then A.
- `TestCard_TempestRunner_ZoneLockedWhenTheRunnerMoves` (`SVY-R44`, `FR-TGT-003`): a Runner built with `s.cardWithTrigger("Tempest Runner", exhaustTrigger(ability.Step{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectSelf}))` in the Main Theater, beside an Exhausted allied unit. Activating it puts the move trigger above the ability, so the Runner is in Reserves when the ability resolves (check that first, as a setup `t.Fatalf`). The chosen unit, still in the Main Theater, is Readied: the zone was locked on placement.
- `TestCard_TempestRunner_TargetThatLeftTheZoneIsNotReadied` (`SVY-R44`, `FR-TGT-003`): a Runner built with an exhaust trigger that moves every other allied unit to Reserves (`ability.Step{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectAll, Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}}`), in the Main Theater beside one Exhausted allied unit. When the ability resolves the chosen unit is in Reserves, no longer in the locked zone, so it stays Exhausted and no `ready` event is logged after the activation.
- `TestCard_TempestRunner_SourceGoneStillRegroups` (`FR-TGT-003`, `FR-ZON-004`, `SVY-R44`): a Runner built with an exhaust trigger that kills it (`ability.Step{Op: ability.OpKill, Subject: ability.SubjectSelf}`), beside an Exhausted allied unit in the Main Theater. The Runner is dead before the ability resolves (setup `t.Fatalf`), and the chosen unit is still Readied.

Policy test, appended to `pkg/sim/policy_test.go` (package `sim`; reuse `newScene`, `emptyPool`, `matchRoot` and `defaultRandomPolicy`):
- `TestPolicies_EndATurnOfTwoTempestRunners` (`// Covers: FR-KWD-002n`; directive #186 (4)): for each of `ProgressPolicy` and `defaultRandomPolicy`, and for seeds 1 to 64: a `newScene` with `emptyPool(s, false)`, and two real *Tempest Runners* (from `matchRoot`'s loaded cards) in player 0's Main Theater, the second one Exhausted. Apply the policy's choice from `s.g.LegalActions()` while player 0 is active on Turn 1 and the match isn't over. Every turn ends (the loop exits) within 1,000 actions, with no `Apply` error. For each policy, at least one seed logs two or more `ready` events in that turn, so the two Runners did ready each other.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0332)` commit only): `pkg/engine/cards_concordia_tempest_runner_test.go` (new), `pkg/sim/policy_test.go` (one new test appended)

## Done When
- [ ] The tests above are committed as `test(T-0332): …`, and the card and policy tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_TempestRunner`
- [ ] The policy test passes: `go test ./pkg/sim -run TestPolicies_EndATurnOfTwoTempestRunners`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-11-28 lead-architect (wave B run, session 7): Written in full against `autoloop/m3-wave-b` d029d2fc, with the lead's probes above. No task was queued; this is the next card of the survey's wave B row whose shapes are all `done` (G4 is T-0330's; the other four wave B cards need G5 to G8). `main` has no commits the run branch lacks. Board read (D2.0): #186 (4) is due here; no other directive is (#181, #182, #185, #187, #188 and #189 name other cards' tasks), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no mandatory discard cost (#120: the Runner's cost is exhaust only), no tuck (#142), no turn-boundary or draw hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (`CostExhaustSelf`, `Filter.Other`, `ZoneRefSame` with `sameZoneLock` on activated abilities, `stepReady`), so no kernel change and no duplicate. Status `tests` on `m3/autoloop-wave-b/T-0332-tempest-runner`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Wrote 14 `TestCard_TempestRunner_*` tests in `pkg/engine/cards_concordia_tempest_runner_test.go` (DeploysToEitherZone, RegroupsAnotherAlliedUnitInTheSameZone, OffersOnlyOtherAlliedUnitsInItsZone with a Reserves subtest, ReadiedUnitMayBeChosen, AlliedWardedUnitIsOffered, NeedsAnotherAlliedUnitInItsZone, NotOfferedWhileExhausted, MayActivateTheTurnItDeploys, OneLegalUnitIsTakenUnasked, TimeoutTakesTheFirstOption, TwoRunnersReadyEachOther, ZoneLockedWhenTheRunnerMoves, TargetThatLeftTheZoneIsNotReadied, SourceGoneStillRegroups) and `TestPolicies_EndATurnOfTwoTempestRunners` in `pkg/sim/policy_test.go`. Helpers requested: none (a local `trunUnit`/`trunScene` pair lives in the new test file). Cases left out: none. `go vet` and `cardtown lint rules` pass; the tests fail now ("Tempest Runner has no executable definition"; no ready events in the policy test) until the engineer adds the definition.
- 2026-11-28 lead-architect (D4): tests approved. b64e06c9 adds the 14 tests under Tests in the new `cards_concordia_tempest_runner_test.go`, with two file-local helpers (`trunUnit`, `trunScene`), and appends `TestPolicies_EndATurnOfTwoTempestRunners` to `pkg/sim/policy_test.go`; no existing test changes. Each checks what the text it cites says: `FR-KWD-002n`, `SVY-R57` with `FR-TGT-001` line 413 (a Readied unit is offered, stays Readied, logs no `ready` event, and the cost is still paid), `SVY-R34` (the Runner is never offered), `SVY-R44` (only its zone, locked on placement: a Runner that moves still readies a unit in the old zone, a unit that left the zone is not readied, a dead Runner still readies), `SVY-R36`, `FR-ACT-002`, `FR-SET-004`, `FR-KWD-002h`, `FR-ZON-005`, `FR-MOD-001` §1 and §6 (`SVY-R16`), and directive #186 (4) (two Runners ready each other; both policies end that turn). With the lead's probe Definition all 15 pass, and each of five lead mutants fails 1 to 11 of the card tests (no `Allegiance` 2, no `Kinds` 1, no `Other` 11, no `ZoneRef` 3, `OpHeal` in place of `OpReady` 6). Status `ready`, tier `flash`.

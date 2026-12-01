---
id: T-0354
title: "Dread Manifestation: when it attacks and kills another unit, you may move a chosen Main Theater unit to its controller's Reserves; opposing units in its zone have -2 power (wave C card, #182 (3), flash)"
kind: card
tier: flash
wave: C
status: tests-review
branch: m3/autoloop-wave-c/T-0354-dread-manifestation
depends_on: [T-0344]
claims: [card:Dread Manifestation]
cards: [Dread Manifestation]
requirements: [FR-CBT-002, FR-LAY-001, FR-TGT-001, FR-ZON-002, FR-ZON-004, FR-MOD-001, FR-TRN-003]
---

## Goal
*Dread Manifestation* (Concordia unit, Spirit, Dread, R7 T0, 7/8, Main Theater only, Mythic, one copy in `data/decks/concordia-starter.txt`): *"Whenever this unit attacks and kills another unit, you may move chosen unit in the Main Theater to its controller's Reserves. Opposing units in the same zone have -2 power."* It only combines shapes that are `done`: an optional (`SVY-R9`, `SVY-R47`) `HookCombatKill` trigger whose T-0344 `Trigger.Victim` filter takes units only (survey §3 G11), with one target slot for a unit in the Main Theater, of either allegiance, itself included, and an `OpMoveZone` step to Reserves (the unit's controller's, `SVY-R65`); and a `StaticAura` of `-2` power on opposing units in its current zone (`ZoneRefSame`, `SVY-R44`, as *Animoceps Node*'s `+1`). It leaves `cards.NotYetExecutable`.

It also applies directive #182 part (3) (`SVY-R56`): the generic rule test that a combat-kill trigger still fires and resolves when the attacker dies in the same sweep, and the card's trade tests. Part (2) needs no kernel change, and the lead's probe confirms it (see Log).

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 29): Concordia unit, Requisition 7, Tactics 0, Main Theater, power 7, Health 8, yields 0/0, Mythic, `needsRework` `false`. Two paragraphs of rules text.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 141: triggered + aura; G11; `FR-CBT-002`, `SVY-R56`, `SVY-R19`), §3 G11 (line 65), §2 wave C row (line 37).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-CBT-002` Step 3 (line 628: `EVENT_COMBAT_KILL` after combat damage and the sweep; only the declared attacker; a replaced death is no kill, `SVY-R19`; `SVY-R56`: an attacker destroyed in the same sweep still triggers, its last-known controller chooses, and clauses that change the attacker do nothing; summary at line 29); `SVY-R9` and `SVY-R47` (lines 429, 469: *"you may"* is asked on placement, before targets; declined, the trigger is not placed; a timeout declines it, line 462); `FR-TGT-001` (line 411: *"in the Main Theater"*, *"in the same zone"*); `SVY-R44` (line 421: "the same zone"; a static aura reads its source's current zone, `matchesFromSource`); `FR-ZON-002` and `SVY-R65` (line 26: a move to Reserves goes to the unit's controller's Reserves; each player's Reserves is their own zone, line 273); `FR-LAY-001` (auras in Layer 4, effective power clamps at 0); `FR-ZON-004` (last-known state); `FR-TRN-003` (deployment zones).
- Board directives: #182 part (3) is due here (`open: before` this task); parts (1) and (2) are done. None other is due (#181 is Deliverable 6a's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'; #198 is asked before the *Cathedral of Self* task).
- Ruling outcome: `docs/design/outcomes/2026-11-23-m3-oq4-combat-kill-attacker-dies.md` (`SVY-R56`; its "Tests to pin" bullet is #182 (3)).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` 9da04a31:
  - `ability.Trigger.Victim` ([ability.go](../../../pkg/engine/ability/ability.go), T-0344) and `Trigger.Optional` (line 273); `fireHook`'s victim gate and `fireCombatKill` ([trigger.go](../../../pkg/engine/trigger.go)); `resolveAttack` fires the combat kill before the sweep ([combat.go](../../../pkg/engine/combat.go)), and the trigger is placed after it.
  - Auras: `Game.auras` ([layers.go:66-87](../../../pkg/engine/layers.go)), `matchesFromSource` and `inLocked` ([filter.go:149-162](../../../pkg/engine/filter.go): the Main Theater is one zone; a Reserves matches only its own controller's assets). *Animoceps Node* (`pkg/engine/cards/animus.go:11-24`) is the same shape with `AllegianceAllied` and `+1`.
  - The move: *Tempest City Ray* (`pkg/engine/cards/concordia.go`, `OpMoveZone`, `To: ZoneReserves`, `SubjectTarget`).
  - Existing tests of the generic shapes: `combat_kill_test.go` (T-0080, helpers `combatKillTrigger`), `combat_kill_victim_test.go` (T-0344, `victimTrigger`), `combat_kill_replaced_test.go` (`SVY-R19`).
  - Test helpers: `s.card`, `s.put`, `s.deployPaid`, `s.givePaid`, `s.reject`, `s.do`, `s.attack`, `s.alive`, `s.script` with `yes` and `no` (`optional_upto_test.go:57-58`), `s.asked`, `wantOptions` (`targeting_test.go:68`), `wantPlaced` and `placedOrder` (`trigger_order_test.go:59`), `s.wantScratches`, `scratchN`, `striker`, `unit`, `structure`, `assetOf`, `inAssets`, `eventsOfKind`, `s.g.Power`, the recorder (`s.g.obs = &recorder{onEvent: …}`); `stolen.Inst.Owner = 1` (`activated_test.go:151`) makes a unit its controller doesn't own.

### Definition (the engineer adds it to `concordiaDefs`, after *Consuming Earth* and before *Echoing Nightmare*)
- `"Dread Manifestation"`, `Text`: `[]string{"Whenever this unit attacks and kills another unit, you may move chosen unit in the Main Theater to its controller's Reserves.", "Opposing units in the same zone have -2 power."}`.
- `Triggers`: one, `{Hook: ability.HookCombatKill, Optional: true, Victim: &ability.Filter{Kinds: ability.KindUnit}, Effect: …}`, whose `Effect` has:
  - `Targets`: one, `{Filter: ability.Filter{Kinds: ability.KindUnit, Zone: ability.ZoneMainTheater}}` (no allegiance: either player's unit, itself included).
  - `Steps`: one, `{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectTarget, Target: 0}`.
- `Statics`: one, `{Kind: ability.StaticAura, Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame}, Power: -2}`.

The attacker is never its own defender, so `Kinds: ability.KindUnit` is all *"another unit"* needs. A lead probe with this definition on the run branch at 9da04a31 passed `go tool task check` (every linter `PASS`), `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0, both halves `[PASS]`).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_dread_manifestation_test.go` (one file per Concordia card), from the CSV text, loading the real card (`s.card("Dread Manifestation")`), in the style of `cards_soulless_piston_fist_test.go`. Player 0 controls it and is the active player. Units of other names are synthetic (`unit`, `structure`). Answer the optional with `yes` or `no`, and check the target decision's options with `wantOptions`. Each test names its `// Covers:` line.

1. `TestCard_DreadManifestation_DeploysToTheMainTheaterAsSevenEight` (`FR-TRN-003`): `s.deployPaid(0, c, ZoneMainTheater, 7, 0)` puts a Readied 7/8 unit in the Main Theater, and the pool is empty. With a fresh scene, deploying it to Reserves with R7 is rejected and the card stays in hand.
2. `TestCard_DreadManifestation_OpposingUnitsInTheSameZoneHaveMinusTwoPower` (`FR-LAY-001`, `SVY-R44`):
   (a) It is in the Main Theater. Player 1's units in the Main Theater of power 5 and power 1 have power 3 and 0 (clamped at 0, `FR-LAY-001`); player 1's unit of power 5 in Reserves, player 1's structure of power 5 in the Main Theater, player 1's Headquarters, and player 0's own unit of power 5 in the Main Theater keep their printed power, and so does *Dread Manifestation* (7).
   (b) It is in player 0's Reserves (`s.put(0, ZoneReserves, …)`): player 1's units of power 5 in the Main Theater and in player 1's Reserves both have power 5 (each player's Reserves is their own zone, so neither is in its zone), and player 0's unit of power 5 in Reserves has 5.
3. `TestCard_DreadManifestation_DefenderRetaliatesAtMinusTwo` (`FR-CBT-002`, `FR-LAY-001`): it attacks player 1's unit of power 9 and health 3 in the Main Theater. The defender is destroyed, and *Dread Manifestation* survives with 7 damage (the defender's power is 7 in its zone). Player 0 answers `no` to the optional.
4. `TestCard_DreadManifestation_KillMovesAChosenOpposingUnitToItsControllersReserves` (`FR-CBT-002`, `FR-ZON-002`, `SVY-R65`, `SVY-R9`): it attacks player 1's unit of power 2 and health 7 in the Main Theater, which is killed. Player 0 also has a unit of power 1 in the Main Theater, and player 1 a unit of power 4 and health 9 in the Main Theater and one in Reserves. Player 0 is asked the optional first, then the target, whose options are exactly *Dread Manifestation*, player 0's Main Theater unit and player 1's Main Theater unit (not the Reserves unit, not the destroyed defender). Choosing player 1's Main Theater unit moves it to player 1's Reserves, where its power is 4 again; *Dread Manifestation* and player 0's unit stay in the Main Theater. Player 1 is asked nothing.
5. `TestCard_DreadManifestation_MayMoveItselfToReserves` (`FR-CBT-002`, `SVY-R44`): as test 4, but player 0 chooses *Dread Manifestation*: it is in player 0's Reserves, still Exhausted from its attack, and player 1's unit of power 4 still in the Main Theater has power 4 (the aura reads its source's current zone).
6. `TestCard_DreadManifestation_DeclinedOrTimedOutMovesNothing` (`SVY-R9`, `FR-MOD-001`): as test 4's kill, two cases: player 0 answers `no`, and player 0's answer is `Answer{Timeout: true}`. In both, player 0 is asked exactly one decision (the optional, never the target), and no `EventMove` is logged.
7. `TestCard_DreadManifestation_KillingAStructureDoesNotTrigger` (`FR-CBT-002`, survey G11): it attacks player 1's structure of power 0 and health 5 in the Main Theater, which is destroyed. Player 0's chooser (`s.script(0)` with no answers) is asked nothing, and no `EventMove` is logged.
8. `TestCard_DreadManifestation_KilledInATradeStillMovesItsChosenUnit` (#182 (3), `SVY-R56`, `FR-ZON-004`): it attacks player 1's unit of printed power 10 and health 7 in the Main Theater (power 8 in its zone), so both are destroyed. Player 0 has a unit of power 1 and health 5 in the Main Theater, and player 1 a unit of power 3 and health 9 in the Main Theater. Player 0 answers `yes`; the target options are exactly the two survivors. Two cases: (a) choosing player 0's unit moves it to player 0's Reserves; (b) choosing player 1's unit moves it to player 1's Reserves. In both, player 1's surviving unit has power 3 once *Dread Manifestation* has left, and *Dread Manifestation* is in player 0's discard pile.

In `pkg/engine/combat_kill_test.go`, add after `TestFR_TRG_003_CombatKillTriggerAndTheDefendersDeathTriggerAreAPNAP` (a new test, no existing test changes):

9. `TestFR_CBT_002_CombatKillTriggerFiresWhenTheAttackerDiesInTheSameSweep` (`// Covers: SVY-R56, FR-CBT-002, FR-ZON-004`), synthetic: player 0 controls a 3/3 `striker` that player 1 owns (`att.Inst.Owner = 1`), whose combat-kill trigger has one target slot `{Filter: ability.Filter{Kinds: ability.KindUnit}}` and three steps: `OpMoveZone` to Reserves on the target, `OpMoveZone` to Reserves on `SubjectSelf`, and `scratchN(1)`. It attacks player 1's unit of power 3 and health 3, and they destroy each other. Player 0 has a unit of power 1 and health 5 in the Main Theater, and player 1 one of power 1 and health 5. Check: when the trigger is placed (a recorder on `EventPlace` with the attacker as source; the Attack itself is placed from it too, earlier), neither the attacker nor the defender is on the battlefield (placed after the sweep, `FR-TRG-004`); player 0, its last-known controller, is asked the target (player 1's chooser, `s.script(1)`, is asked nothing); choosing player 0's unit moves it to player 0's Reserves; the attacker's own move does nothing (it stays in player 1's discard pile, its owner's); and player 0 Scratches 1 (`s.wantScratches(0, 1, …)`, player 1 0).

- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0354)` commit only): `pkg/engine/cards_concordia_dread_manifestation_test.go` (new), `pkg/engine/combat_kill_test.go` (test 9 only, added)

## Done When
- [ ] The tests above are committed as `test(T-0354): …`, and the card tests fail before the implementation (test 9 passes before it: the kernel already follows `SVY-R56`)
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_DreadManifestation`
- [ ] `go test ./pkg/engine -run TestFR_CBT_002_CombatKillTriggerFiresWhenTheAttackerDiesInTheSameSweep` passes
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 15's session): Written in full against `autoloop/m3-wave-c` 9da04a31, the next wave C card in the order the last row gave (*Cathedral of Self* waits on #198's ruling, asked before its task). `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): #182 (3) is due here and applied in this task's tests 8 and 9; no other directive is due (#181, #185 (4), #188, #189 name other tasks; #198 is asked before the *Cathedral of Self* task), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2): `HookCombatKill` is a combat hook), no pile round trip (#183 (2): the card moves a battlefield unit to Reserves, never out of a pile), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan*, no Current Health filter and no strict or source-read bound (#197, #199), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (T-0344's `Trigger.Victim`, `Trigger.Optional`, `OpMoveZone` to Reserves on a target as *Tempest City Ray*, a `ZoneRefSame` `StaticAura` as *Animoceps Node*), so no kernel change and no duplicate. #182 (2) holds: a lead probe (removed) with this definition and a synthetic taken attacker found the trigger placed after the sweep that destroyed both, the last-known controller (player 0, not the owner) asked the target, the self move doing nothing, and the other clauses resolving; the trade with the real card moved the chosen allied unit to player 0's Reserves and the aura ended with it. Status `tests` on `m3/autoloop-wave-c/T-0354-dread-manifestation`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Tests written and committed (`test(T-0354)`). New file `pkg/engine/cards_concordia_dread_manifestation_test.go`: `TestCard_DreadManifestation_DeploysToTheMainTheaterAsSevenEight`, `_OpposingUnitsInTheSameZoneHaveMinusTwoPower`, `_DefenderRetaliatesAtMinusTwo`, `_KillMovesAChosenOpposingUnitToItsControllersReserves`, `_MayMoveItselfToReserves`, `_DeclinedOrTimedOutMovesNothing`, `_KillingAStructureDoesNotTrigger`, `_KilledInATradeStillMovesItsChosenUnit` (own and opposing choice as two cases in one test). Added to `combat_kill_test.go`: `TestFR_CBT_002_CombatKillTriggerFiresWhenTheAttackerDiesInTheSameSweep` (passes now, as expected). Helpers requested: none (used `scriptPlan`/`pick` for the optional-then-target answers). Cases left out: none. Before implementation every card test fails except the structure test, which passes vacuously (nothing triggers yet); `go vet` is clean.

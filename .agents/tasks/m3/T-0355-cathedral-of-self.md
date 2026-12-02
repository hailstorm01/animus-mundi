---
id: T-0355
title: "Cathedral of Self: T1, exhaust: deal damage equal to its Current Health to a chosen unit; a damage amount below 0 counts as 0 (wave C card, #200 (1), flash)"
kind: card
tier: flash
wave: C
status: tests
branch: m3/autoloop-wave-c/T-0355-cathedral-of-self
depends_on: [T-0342]
claims: [card:Cathedral of Self]
cards: [Cathedral of Self]
requirements: [FR-ACT-001, FR-ACT-002, FR-TGT-001, FR-LAY-002, FR-ZON-004, FR-REP-004, FR-TRN-003]
---

## Goal
*Cathedral of Self* (Concordia structure, Ego, Tower, R4 T0, 0/7, yields 2/2, Main Theater only, Rare, in `data/decks/concordia-starter.txt`): *"T1, exhaust: Deal damage equal to this structure's current Health to chosen unit."* It combines shapes that are `done`: an activated ability with a 1-Tactics cost and an exhaust cost (as *Tempest City Ray*), one target slot for any unit, and an `OpDealDamage` step whose amount is T-0342's `ValueSourceHealth` (survey §3 G9). It leaves `cards.NotYetExecutable`, the last of wave C's six cards.

It also applies directive #200 part (1) (`SVY-R66`, the answer to #198): a damage amount below 0 counts as 0. `dealDamage` clamps the amount it is given at 0 before Stage 2, so negative Resistant still amplifies it. This is one line of kernel code, a rule the directive puts in this task, not a new shape. `ValueSourceHealth` is not clamped: Current Health itself still reads below 0 (`FR-LAY-002`), only a damage amount counts as 0. Part (2), a heal amount below 0, stays `waiting` (see the board).

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- The clamp in `dealDamage` (`pkg/engine/damage.go`), as under Kernel change below.

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 19): Concordia structure, Requisition 4, Tactics 0, Main Theater, power 0, Health 7, yields 2/2, Rare, `needsRework` `false`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 140: activated; `SVY-R10`, `SVY-R66`; G9), §3 G9 (line 63), §2 wave C row (line 37), §4 R66 (line 100).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`, v3.33): `SVY-R66` (line 18: a damage or heal amount below 0 counts as 0; damage never heals, healing never deals damage); `FR-REP-004` Stage 2 (line 588: `max(0, rawDamage − Resistant)`, negative Resistant amplifies even 0 raw damage); `SVY-R10` and `FR-ZON-004` (a value read from the source is read as the step resolves, or as last known once the source has left); `FR-LAY-002` (Current Health = Effective Maximum Health − Accumulated Damage, not clamped); `FR-ACT-001` and `FR-ACT-002` (an activated ability's costs, paid on declaration, the active controller only, an empty stack); `FR-TGT-001` (*"chosen unit"*: a unit of either player in either battlefield zone); `FR-TRN-003` (deployment zones).
- Board directives: #200 part (1) is `open: before` this task and applied here; part (2) waits (see the board). #198 is closed as answered by #200. No other directive is due (#181 is Deliverable 6a's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'), and no waiting trigger fires (see Log).
- Ruling outcome: `docs/design/outcomes/2026-12-01-m3-damage-amount-below-zero.md` (`Status: applied: FRD 01 v3.33`).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`, `pkg/engine`), Deliverable 5 (wave C), Open Question 7 (answered, closed).
- The code, at `autoloop/m3-wave-c` adb70589:
  - `ability.ValueSourceHealth` ([ability.go:544](../../../pkg/engine/ability/ability.go)) and `Game.value` ([effects.go:465-497](../../../pkg/engine/effects.go)): the source's Current Health, or its last-known Effective Maximum Health minus the damage it had as it left; not clamped.
  - `stepDealDamage` ([effects.go:238-257](../../../pkg/engine/effects.go)) passes the value to `dealDamage` ([damage.go:23-68](../../../pkg/engine/damage.go)), which today takes the raw amount as it is (`DamageResult.Raw`, the event's `Raw` and the log line all show it).
  - The definition's shape: *Tempest City Ray* (`pkg/engine/cards/concordia.go`, `CostResources` `Tac: 2` and `CostExhaustSelf`) and *Dolus Macrocannon* (`pkg/engine/cards/soulless.go`, an `OpDealDamage` on a target slot).
  - Existing tests of the generic shape: `health_value_test.go` (T-0342: `healthScene`, `healthDamageStep`, `wantHealthDamage`).
  - Test helpers: `s.card`, `s.put`, `s.deployPaid`, `s.setPool`, `s.reject`, `s.do`, `s.alive`, `s.wantDamage`, `s.script`, `wantOptions` (`targeting_test.go`), `activate` and `offersActivate` (`activated_test.go`), `effectEvents`, `unit`, `structure`, `inAssets`, `inHand`, `assetOf`, the recorder (`s.g.obs = &recorder{onEvent: …}`).

### Definition (the engineer adds it to `concordiaDefs`, first, before *Consuming Earth*)
- `"Cathedral of Self"`, `Text`: `[]string{"T1, exhaust: Deal damage equal to this structure's current Health to chosen unit."}`.
- `Activated`: one, whose `Costs` are `{Kind: ability.CostResources, Tac: 1}` and `{Kind: ability.CostExhaustSelf}`, and whose `Effect` has:
  - `Targets`: one, `{Filter: ability.Filter{Kinds: ability.KindUnit}}` (no allegiance, no zone: either player's unit in either zone).
  - `Steps`: one, `{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourceHealth}, Subject: ability.SubjectTarget, Target: 0}`.

### Kernel change (`pkg/engine/damage.go`, directive #200 (1))
- `dealDamage` clamps `raw` at 0 as its first statement, before `DamageResult{Raw: raw}`: `raw = max(0, raw)`, with a comment citing `SVY-R66`. The result's `Raw`, the event's `Raw` and the log line then show the amount as it counts (0). Its doc comment says an amount below 0 counts as 0 (`SVY-R66`). Nothing else changes: not `Game.value`, not `ValueSourceHealth`, not `stepDealDamage`, not combat (combat power already clamps at 0).

A lead probe with this definition and this clamp on the run branch at adb70589 passed `go tool task check` (every linter `PASS`), `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0, both halves `[PASS]`). In the probe, a Cathedral given 9 damage at its ability's `place` event was still on the battlefield, at Current Health −2, when the ability resolved (no sweep runs between placing an ability and resolving it: the log reads `place`, `damage`, `destroy`), was destroyed by the sweep after it, and dealt 1 to a unit with `Resistant -1`, 0 to a unit with none and 3 to one with `Resistant -3`; without the clamp, 0 and 1.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_cathedral_test.go` (one file per Concordia card), from the CSV text, loading the real card (`s.card("Cathedral of Self")`), in the style of `cards_concordia_tempest_ray_test.go`. Player 0 controls it in the Main Theater and is the active player, with pool R0 T1 unless a test says otherwise. Units of other names are synthetic (`unit`, `structure`); a unit's Resistant is its card's `ability.Keywords{Resistant: n}`. When only one unit is on the battlefield, the target is chosen without asking (`FR-MOD-001` §1); otherwise script the pick. Check the damage on the unit (`s.wantDamage`) and the damage event's `Raw`, `Amount` and `Source`, not only that something was dealt. Each test names its `// Covers:` line.

1. `TestCard_CathedralOfSelf_DeploysToTheMainTheaterAsZeroSeven` (`FR-TRN-003`): `s.deployPaid(0, c, ZoneMainTheater, 4, 0)` puts a Readied 0/7 structure in the Main Theater, and the pool is empty. With a fresh scene, deploying it to Reserves with R4 is rejected and the card stays in hand.
2. `TestCard_CathedralOfSelf_DealsItsCurrentHealthToAChosenUnit` (`FR-ACT-001`, `FR-TGT-001`, `FR-LAY-002`, `SVY-R10`): the Cathedral has 3 damage. Player 1 has a 1/20 unit in the Main Theater and a 1/20 unit in player 1's Reserves, player 0 a 1/20 unit in the Main Theater, and player 1 a 0/20 structure in the Main Theater. The target options are exactly the three units (either player's, either zone; not the structure, not either Headquarters, not the Cathedral). Cases, one per unit chosen: the chosen unit has 4 damage (Current Health, not the printed 7), the other two have none, and there is one damage event, from the Cathedral, `Raw` 4. In each, player 0's Tactics are spent (T0), and the Cathedral is on the battlefield, Exhausted, with its 3 damage.
3. `TestCard_CathedralOfSelf_CostsOneTacticsAndExhausts` (`FR-ACT-001`, `FR-ACT-002`): with a 1/20 opposing unit in the Main Theater: (a) with pool R5 T0 the ability is not offered (`offersActivate` false) and `activate` is rejected; (b) with T1 but the Cathedral Exhausted it is not offered; (c) with T2, after one activation resolves, it is not offered again that turn (it is Exhausted) and T1 is left.
4. `TestCard_CathedralOfSelf_ReadsItsHealthAsTheAbilityResolves` (`SVY-R10`): the Cathedral is undamaged when activated; at the ability's `place` event (a recorder; the first `place` with the Cathedral as source), 2 damage is added to it (`Damage += 2`). It is still on the battlefield after resolution, and the only opposing unit, 1/20, takes 5, not 7.
5. `TestCard_CathedralOfSelf_AtZeroHealthDealsZero` (`FR-LAY-002`, `FR-REP-004`): as test 4, but at the `place` event its `Damage` is set to 7, so it is at Current Health 0 when the ability resolves, and the sweep after it destroys it (the damage event comes before its destroy event in the log; no sweep runs between placing the ability and resolving it). Cases: a 1/20 unit with no Resistant and 2 damage takes 0 and still has 2 damage (the event's `Raw` 0, `Amount` 0); a 1/20 unit with `Resistant -1` takes 1 (`Raw` 0, `Amount` 1: negative Resistant amplifies 0, `FR-REP-004` Stage 2). The event's source is the Cathedral's ID, and the Cathedral is in player 0's discard pile.
6. `TestCard_CathedralOfSelf_HealthBelowZeroCountsAsZero` (#200 (1), `SVY-R66`, `FR-REP-004`, `FR-LAY-002`): as test 5, but its `Damage` is set to 9, so its Current Health is −2 when the ability resolves. Cases: a 1/20 unit with `Resistant -1` takes 1, not 0 (the amount counts as 0 before Stage 2); a 1/20 unit with no Resistant and 2 damage takes 0 and still has 2 damage (damage never heals); a 1/20 unit with `Resistant -3` takes 3, not 1. In each the event's `Raw` is 0 and its source is the Cathedral's ID.

In `pkg/engine/health_value_test.go`, add after `TestFR_ZON_004_HealthValueIsTheSourcesNotTheTargets` (a new test; no existing test or helper changes):

7. `TestFR_REP_004_DamageAmountBelowZeroCountsAsZero` (`// Covers: SVY-R66, FR-REP-004, FR-LAY-002`), synthetic: a "Test Cathedral" built as `healthScene` builds it, whose ability has two steps: `{Op: ability.OpDealDamage, Amount: ability.Value{N: 9}, Subject: ability.SubjectSelf}`, then `healthDamageStep`. The first step leaves it on the battlefield (deaths wait for the item's sweep) at Current Health −2 when the second reads it. The victim is the only unit, 1/20, built inline when it needs a Resistant. Cases: `Resistant -1` takes 1; no Resistant, with 2 damage beforehand, keeps 2; `Resistant -3` takes 3; and the last-known path (`SVY-R10`, `FR-ZON-004`): three steps, `selfNine`, then `{Op: ability.OpKill, Subject: ability.SubjectSelf}`, then `healthDamageStep`, so the structure is destroyed inline before the third step reads its last-known Current Health of −2, and a `Resistant -1` victim takes 1. In each, the damage event naming the victim has `Raw` 0, and after resolution the structure is not on the battlefield.

- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`, and T-0342's `health_value_test.go` tests (no amount there is below 0).

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- `pkg/engine/damage.go` (the clamp and its doc comment)
- Tests (the `test(T-0355)` commit only): `pkg/engine/cards_concordia_cathedral_test.go` (new), `pkg/engine/health_value_test.go` (test 7 only, added)

## Done When
- [ ] The tests above are committed as `test(T-0355): …`, and the card tests fail before the implementation (test 7 fails in every case before the clamp: its damage event's `Raw` is below 0)
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_CathedralOfSelf`
- [ ] `go test ./pkg/engine -run TestFR_REP_004_DamageAmountBelowZeroCountsAsZero` passes
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 16's session): Written in full against `autoloop/m3-wave-c` adb70589, wave C's last card. At the start, `main` had five commits the run branch lacked (#198's ruling: the outcome, `SVY-R66` in FRD 01 v3.33, the survey, the design note's Open Question 7 and the product summary); merged as adb70589, resolving one `BOARD.md` conflict (the header counters, and the run branch's archived #182, #187 and #196 beside `main`'s new #200). Board read (D2.0, and again before this commit): #200's trigger fired (the outcome reads `Status: applied: FRD 01 v3.33`), so it is `open: before` this task, part (1) applied here and part (2), a heal amount below 0, `waiting` on the first heal read from a value; #198 is closed as answered by #200 and archived. No other directive is due (#181, #185 (4), #188, #189 name other tasks), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan*, no Current Health filter (the card reads Current Health as a value, not a filter) and no strict or source-read bound (#197, #199), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (T-0342's `ValueSourceHealth`, an exhaust-and-Tactics activated ability as *Tempest City Ray*, a damage step on a target as *Dolus Macrocannon*); the clamp is #200's rule, in the one place every damage amount passes (`dealDamage`), so no duplicate. Status `tests` on `m3/autoloop-wave-c/T-0355-cathedral-of-self`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote tests 1-6 in `pkg/engine/cards_concordia_cathedral_test.go` (`TestCard_CathedralOfSelf_DeploysToTheMainTheaterAsZeroSeven`, `_DealsItsCurrentHealthToAChosenUnit` (3 cases), `_CostsOneTacticsAndExhausts` (3 cases), `_ReadsItsHealthAsTheAbilityResolves`, `_DestroyedInResponseAtZeroHealthDealsZero` (2 cases), `_HealthBelowZeroCountsAsZero` (3 cases)) and test 7 `TestFR_REP_004_DamageAmountBelowZeroCountsAsZero` (3 cases) appended to `health_value_test.go`. Helpers requested: none (local helpers `cathScene`, `cathOnPlace`, `cathOneDamage`, `cathDestroyedBefore` are in the new file). Nothing left out. Note: test 7's no-Resistant case also fails before the clamp, because it checks the event's `Raw` is 0 as the task specifies (the event shows -2 until `dealDamage` clamps); the damage itself already stays at 2. Tests 5 and 6 rely on the death sweep between place and resolution, as instructed. `cardtown lint rules` run; the card tests fail now on the name still being in `NotYetExecutable`.
- 2026-12-01 lead-architect (D4): tests returned (round 1), status `tests`. dd81a838 checks what the task asked, but the task's tests 5 and 6 rested on a premise the lead got wrong: the engine runs no death sweep between placing an ability and resolving it (a probe's log reads `place`, the Cathedral's `damage`, then its `destroy`), so a Cathedral damaged at the `place` event is still on the battlefield when its step reads its Current Health, and the sweep destroys it after. With the lead's probe Definition and clamp, every test passes but the destroy-before-damage checks (7 failures, all in `cathDestroyedBefore`). Tests 5 to 7 above are corrected. Notes:
  1. Tests 5 and 6 (`cathDestroyedBefore`): assert the damage event comes **before** the Cathedral's destroy event (it reads its Current Health on the battlefield, `FR-LAY-002`), and that it is in player 0's discard pile after resolution; rename the helper to match. Rename test 5 to `TestCard_CathedralOfSelf_AtZeroHealthDealsZero`, and fix both `// Covers:` lines as the task now gives them (`FR-ZON-004` out, `FR-LAY-002` in). Keep every case's numbers.
  2. Test 7: add the last-known case the task now lists (`selfNine`, an `OpKill` on `SubjectSelf`, then `healthDamageStep`; a `Resistant -1` victim takes 1, the damage event's `Raw` 0), and add `SVY-R10` and `FR-ZON-004` to its `// Covers:` line. The lead's probe: with the clamp the victim takes 1, without it 0.
  3. Test 2: drop the `s.script(0, Answer{Picks: []int{0}})` line, which the custom chooser replaces right after.
  4. Note on Done When: test 7's no-Resistant case fails before the clamp too, because it asserts `Raw` 0 (the event showed −2), as the test author reported. That is right; the Done When line is updated.

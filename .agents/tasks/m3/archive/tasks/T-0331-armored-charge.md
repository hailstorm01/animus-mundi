---
id: T-0331
title: "Armored Charge: regroup chosen allied Mechanized unit, it heals 5 and gains 2 armor (wave B card, flash)"
kind: card
tier: flash
wave: B
status: done
branch: m3/autoloop-wave-b/T-0331-armored-charge
depends_on: [T-0330]
claims: [card:Armored Charge]
cards: [Armored Charge]
requirements: [FR-KWD-002n, FR-KWD-002d, FR-KWD-002k, FR-LAY-002, FR-TGT-001, FR-TGT-003, FR-MNV-001, FR-MOD-001]
---

## Goal
*Armored Charge* (Soulless Maneuver, 0 Requisition / 3 Tactics, one copy in `data/decks/soulless-starter.txt`): *"Regroup chosen allied Mechanized unit. It heals 5 and gains 2 armor."* It only combines shapes that are `done`: one target slot, an allied Mechanized unit (*Inspired Salvage*'s `Subtypes: []string{"Mechanized"}` with *Colossus Platform*'s allied-unit filter), with no readiness criterion (`SVY-R57`), and three steps on it in printed order: T-0330's `OpReady`, `OpHeal` 5 (*MAX-8 Autonomous Warsuit*) and `OpAddArmor` 2 (*Colossus Platform*). A Readied unit may be chosen, stays Readied, and still heals and gains armor (`FR-TGT-001` line 413). It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Directive #186 (2), its card half: an *Armored Charge* card test on a Readied unit (`TestCard_ArmoredCharge_ReadiedUnitMayBeChosenAndStillHealsAndArmors`).

## Inputs
- Card (`data/cards/maneuvers-soulless.csv` line 14): Soulless Maneuver, Requisition cost 0, Tactics cost 3.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 181: G4, `SVY-R57`), §3 G4 (line 58), §2 wave B row (line 36), and `SVY-R57` (line 91).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `SVY-R57` (line 18) and `FR-TGT-001`'s Only Stated Criteria Count (line 413: "*Armored Charge* on a Readied unit still heals it and gives it armor"); `FR-KWD-002n` Regroup (line 654); `FR-KWD-002d` Heal (line 644: never below 0 damage); `FR-KWD-002k` Armor (line 651: effects may grant Armor, and it never expires at end of turn); `FR-KWD-002h` Ward (line 648: it stops only opponents); `FR-TRN-003a` and `FR-MNV-001` (line 393 on), with `SVY-R29` (line 395: a Maneuver needs a legal entity in its one target slot); `FR-TGT-003` (line 435 on: a target gone at resolution); `FR-MOD-001` (line 448 on: §1 Single-Option Fast-Path, line 449; §6 timeouts, line 456, `SVY-R16`); `FR-ZON-005` (line 288: a Scratch Company's subtypes are Infantry and Scratch Company, so it is never Mechanized); `FR-ENT-103` (a unit turned face down is a Scratch Company).
- Board directive #186: (1) applied in T-0330 (`OpReady` takes no readiness filter); (2) its card half here. (3) and (4) go with *All-Out War* and *Tempest Runner*.
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave B).
- The code, at `autoloop/m3-wave-b` e1bc3556: `OpReady` and `stepReady` (T-0330; `ability.go:465`, `effects.go`), which skips a Readied asset and logs one `ready` event per asset it readies; `stepHeal` (`heal` event); `stepAddArmor` (`armor` event); the `Subtypes` filter (*Inspired Salvage*, `soulless.go`). Real Mechanized units: *Sentinel Warsuit Core* (R3, Reserves, 4/3, Armor 2) and *Brass Adjutant* (R1, Main Theater, 2/1, Armor 2) in `data/cards/units-and-structures-soulless.csv`. No Mechanized structure exists in the CSVs.

### Definition (the engineer adds it to `soullessDefs`, before *Bring It Down*, keeping the map in name order)
- `"Armored Charge"`, `Text`: `[]string{"Regroup chosen allied Mechanized unit. It heals 5 and gains 2 armor."}` (one string: `TestDefs_MatchRulesText` reads the CSV text as one line).
- `Effect`:
  - `Targets`: one slot, `Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Subtypes: []string{"Mechanized"}}`.
  - `Steps`, in this order, each with `Subject: ability.SubjectTarget, Target: 0`: `{Op: ability.OpReady}`, then `{Op: ability.OpHeal, Amount: ability.Value{N: 5}}`, then `{Op: ability.OpAddArmor, Amount: ability.Value{N: 2}}`.

A lead probe with this definition on the run branch at e1bc3556, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
Add to `pkg/engine/cards_soulless_maneuvers_test.go`, after the *Bring It Down* tests (new tests and file-local helpers only; no existing test changes), from the CSV text, loading the real card (`s.card("Armored Charge")`), in the style of the *Bring It Down* tests in that file and T-0330's `regroup_test.go`. Player 0 enacts with exactly R0 T3 and is the active player, unless a case says otherwise. Reuse the existing test helpers (`s.setPool`, `s.put`, `s.putScratch`, `s.give`, `s.card`, `s.script`, `s.asked`, `s.alive`, `s.wantDamage`, `s.endTurn`, `stormKill`, `recorder`, `enactAction`, `offersEnact`, `inDiscardPile`, `effectEvents`, `targetAsk`, `wantOptions`, `chooseAsset`, `hasAction`, `unit`, `structure`, `maneuver`). A synthetic Mechanized unit is a `unit(...)` whose card's `Subtypes` the test sets to `[]string{"Mechanized"}`. Set `a.Exhausted = true` or `a.Damage` directly in setup. Every unit has enough health that no damage in a case kills it. Where a case needs the target question asked, give it at least two legal units, so the Single-Option Fast-Path doesn't take the pick.

- `TestCard_ArmoredCharge_RegroupsHealsAndArmorsTheChosenUnit` (`FR-KWD-002n`, `FR-KWD-002d`, `FR-KWD-002k`, `FR-MNV-001`): two allied Mechanized units in the Main Theater, both Exhausted. The chosen one (health 8, 6 damage, Armor 0) ends Readied with 1 damage and Armor 2; the other is still Exhausted with its damage and Armor unchanged. Exactly one `ready` event is logged from the enact, naming the chosen unit. The T3 is paid (pool R0 T0), and *Armored Charge* is in player 0's discard pile.
- `TestCard_ArmoredCharge_ReadiedUnitMayBeChosenAndStillHealsAndArmors` (`// Covers: SVY-R57, FR-TGT-001, FR-KWD-002n`; directive #186 (2)): one Readied and one Exhausted allied Mechanized unit. The target question offers both. Choosing the Readied one (3 damage) leaves it Readied with 0 damage and Armor 2, and no `ready` event is logged from the enact. The Exhausted one is still Exhausted.
- `TestCard_ArmoredCharge_OffersOnlyAlliedMechanizedUnits` (`FR-TGT-001`, `FR-ZON-005`): on the battlefield are an allied Mechanized unit in Reserves and one in the Main Theater, an allied non-Mechanized unit, an allied structure whose card has subtype Mechanized, an opposing Mechanized unit, an allied and an opposing Scratch Company (`s.putScratch`), and both Headquarters. The target question offers exactly the two allied Mechanized units.
- `TestCard_ArmoredCharge_UnitTurnedFaceDownNotOffered` (`FR-ENT-103`, `FR-TGT-001`): an allied Mechanized unit turned face down (by a local zero-cost Maneuver with one allied-unit slot and an `ability.OpMorphScratch` step on it, in the style of `morphManeuver` in `morph_scratch_test.go`) is a Scratch Company, so it is not offered. Two face-up allied Mechanized units beside it are.
- `TestCard_ArmoredCharge_NeedsAnAlliedMechanizedUnit` (`SVY-R29`, `FR-MNV-001`): with only an allied non-Mechanized unit, an opposing Mechanized unit and an allied Scratch Company on the battlefield, the Enact is not offered (`offersEnact`), even with R0 T3. Once an allied Mechanized unit is put in, it is.
- `TestCard_ArmoredCharge_OneLegalUnitIsTakenUnasked` (`FR-MOD-001` §1): with one allied Mechanized unit (Exhausted, 2 damage), no target question is asked of player 0, and the unit ends Readied with 0 damage and Armor 2.
- `TestCard_ArmoredCharge_AlliedWardedUnitIsOffered` (`FR-KWD-002h`): an allied Warded Mechanized unit is offered beside another allied Mechanized unit (Ward stops only opponents).
- `TestCard_ArmoredCharge_HealNeverGoesBelowZero` (`FR-KWD-002d`): a chosen unit with 2 damage ends with 0 damage. A chosen undamaged unit (a second enact, with the pool set again) ends with 0 damage and still gains Armor 2.
- `TestCard_ArmoredCharge_ArmorAddsToPrintedArmorAndLasts` (`FR-KWD-002k`, `FR-LAY-002`): the real *Sentinel Warsuit Core* (`s.card("Sentinel Warsuit Core")`, printed Armor 2) in player 0's Reserves, beside another allied Mechanized unit, is chosen and ends with Armor 4. After `s.endTurn()`, it still has Armor 4.
- `TestCard_ArmoredCharge_RegroupedUnitMayAttack` (`FR-KWD-002n`): player 0's Exhausted Mechanized unit in the Main Theater, which could attack player 1's Headquarters, is not offered `ActAttack` in `s.g.LegalActions()`. After *Armored Charge* resolves on it, it is (as `TestFR_KWD_002n_RegroupedUnitMayAttackAgain` checks).
- `TestCard_ArmoredCharge_TargetGoneDoesNothing` (`FR-TGT-003`): the chosen unit is removed between the Maneuver's placement and its resolution, through a `recorder` whose `onEvent` calls `stormKill` on the `place` event for *Armored Charge* (as `TestCard_BringItDown_TargetGoneDealsNothing` does). The other allied Mechanized unit (Exhausted, 2 damage, Armor 0) is unchanged, no `ready`, `heal` or `armor` event is logged after the placement, and *Armored Charge* is in player 0's discard pile.
- `TestCard_ArmoredCharge_TimeoutTakesTheFirstOption` (`FR-MOD-001` §6, `SVY-R16`): with two allied Mechanized units, each with 2 damage, an `Answer{Timeout: true}` to the target question takes its first option in fixed order: that unit ends with 0 damage and Armor 2, and the other is unchanged.
- `TestCard_ArmoredCharge_PaysThreeTactics` (`FR-MNV-001`): with R5 T2 the Enact is not offered (Requisition doesn't pay a Tactics cost); with R0 T3 it is, and the pool is empty after it resolves.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/soulless.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0331)` commit only): `pkg/engine/cards_soulless_maneuvers_test.go` (new tests appended)

## Done When
- [x] The tests above are committed as `test(T-0331): …`, and the card tests fail before the implementation
- [x] The card tests pass: `go test ./pkg/engine -run TestCard_ArmoredCharge`
- [x] `go test ./pkg/cardcheck` passes with the name removed
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-11-27 lead-architect (wave B run, session 4): Queued with T-0329 and T-0330, as the first card of G4 (it needs no shape but G4: heal, armor and the Mechanized subtype filter exist).
- 2026-11-27 lead-architect (wave B run, session 6): Written in full against `autoloop/m3-wave-b` e1bc3556, which has T-0330's `OpReady`, with the lead's probe above. `main` has no commits the run branch lacks. Board read (D2.0): #186 (2)'s card test is due here; no other directive is (#181, #182, #185, #187, #188 and #189 name other cards' tasks), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no mandatory discard cost (#120), no tuck (#142), no turn-boundary or draw hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (`stepReady`, `stepHeal`, `stepAddArmor`, the `Subtypes` filter), so no kernel change and no duplicate. Status `tests` on `m3/autoloop-wave-b/T-0331-armored-charge`, from `autoloop/m3-wave-b`.
- 2026-11-27 rules-test-author: Wrote the 13 tests in `pkg/engine/cards_soulless_maneuvers_test.go` (new local helpers `acMech`, `acEnact`, `acAsk`): TestCard_ArmoredCharge_ RegroupsHealsAndArmorsTheChosenUnit, ReadiedUnitMayBeChosenAndStillHealsAndArmors, OffersOnlyAlliedMechanizedUnits, UnitTurnedFaceDownNotOffered, NeedsAnAlliedMechanizedUnit, OneLegalUnitIsTakenUnasked, AlliedWardedUnitIsOffered, HealNeverGoesBelowZero, ArmorAddsToPrintedArmorAndLasts, RegroupedUnitMayAttack, TargetGoneDoesNothing, TimeoutTakesTheFirstOption, PaysThreeTactics. All 13 fail now (the Enact is rejected: the card needs rules the kernel does not implement yet). `go vet` clean, `cardtown lint rules` passes. Helpers requested: none. Cases left out: none. Note: the timeout test reads which unit is the first option from the asked decision rather than assuming an order.
- 2026-11-27 lead-architect (D4): tests approved. 028b1ec5 appends the 13 tests under Tests and three file-local helpers (`acMech`, `acEnact`, `acAsk`) to `cards_soulless_maneuvers_test.go`, and changes no existing test. Each checks what the text it cites says: `SVY-R57` with `FR-TGT-001` line 413 (a Readied unit is offered, stays Readied, logs no `ready` event, and still heals and gains armor), `FR-KWD-002n` (readied, and offered an attack again), `FR-KWD-002d` (never below 0), `FR-KWD-002k` (adds to printed Armor and lasts past the turn), `FR-KWD-002h`, `FR-ENT-103` and `FR-ZON-005` (a face-down unit is not Mechanized), `SVY-R29`, `FR-TGT-003`, `FR-MOD-001` §1 and §6 (`SVY-R16`). With the lead's probe Definition all 13 pass, and each of six lead mutants fails 1 to 6 of them (no `Subtypes`, no `Kinds`, no `Allegiance`, no `OpReady` step, heal 4, armor 1). Status `ready`, tier `flash`.
- 2026-11-27 kernel-engineer: Defined "Armored Charge" in soullessDefs before "Bring It Down" (Filter: AllegianceAllied, KindUnit, Subtypes: ["Mechanized"]; Steps: OpReady, OpHeal 5, OpAddArmor 2, each targeting slot 0), and removed "Armored Charge" from NotYetExecutable in cards.go. Reused OpReady, OpHeal, OpAddArmor, and the Subtypes filter pattern. Verified: all 13 TestCard_ArmoredCharge_* tests pass, pkg/cardcheck passes, task check passes (gofmt, vet, test, linter), task sim passes clean (P0 58.5% / P1 39.5% / draws 2.0%), and task sim-matrix (starter & stress) passes clean (exit 0). Status review.
- 2026-11-27 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as df296535, status `done`.
  - Scope: 66b718e3 changes only the two Allowed Files: the Definition in `soullessDefs` before *Bring It Down*, identical to the lead's probe, and the one name off `NotYetExecutable`. The test file changed only in 028b1ec5, before the implementation. No new shape, no card name in engine code, no duplicate: the slot is *Inspired Salvage*'s `Subtypes` filter with *Colossus Platform*'s allied-unit filter, and the steps are `stepReady` (T-0330), `stepHeal` and `stepAddArmor`.
  - Gates, re-run by the reviewer in a scratch worktree of the task branch, all exit 0: `go test ./pkg/engine -run TestCard_ArmoredCharge` (13 pass), `go test ./pkg/cardcheck`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-matrix`. The merge's `pkg/` tree is the reviewed branch's.
  - Directive #186 (2) is now applied in full (T-0330's rules test and this card test). Its row stays on the board for (3) (*All-Out War*) and (4) (*Tempest Runner*). The Flash run (`agy` conversation `55f810d6-4222-478d-853b-647061896ef1`) had no `denied_actions`, and no resume was needed.

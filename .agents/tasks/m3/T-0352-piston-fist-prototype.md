---
id: T-0352
title: "Piston Fist Prototype: Aggressive 9, and after it attacks it moves to your Reserves (wave C card, flash)"
kind: card
tier: flash
wave: C
status: in-progress
branch: m3/autoloop-wave-c/T-0352-piston-fist-prototype
depends_on: [T-0345]
claims: [card:Piston Fist Prototype]
cards: [Piston Fist Prototype]
requirements: [FR-TRN-003, FR-SET-004, FR-CAP-001, FR-CBT-001, FR-CBT-002, FR-KWD-002f, FR-ZON-002, FR-ZON-004]
---

## Goal
*Piston Fist Prototype* (Soulless unit, Mechanized, R3 T3, 1/9, deploys to Reserves only, one copy in `data/decks/soulless-starter.txt`): `Aggressive 9` / *"After this unit attacks, move this unit to your Reserves."* It only combines shapes that are `done`: the `Aggressive 9` keyword line, which the card loader already parses into `Keywords.Aggressive` (`FR-KWD-002f`: +9 power until end of turn at Step 2, before Step 3's damage), and a `HookAfterAttack` trigger (T-0345, survey §3 G12: fired at the end of combat Step 3 once combat damage is exchanged, before the death sweep) whose one step moves its source to its controller's Reserves (`OpMoveZone` on `SubjectSelf`, `SVY-R65`). It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/units-and-structures-soulless.csv` lines 24-25): Soulless unit, subtype Mechanized; Requisition 3, Tactics 3; deployment zones `RESERVES`; power 1, Health 9; yields R1 T2. Its rules text is two lines: the keyword line `Aggressive 9` (parsed at load, never in `Text`) and the ability line.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 184: G12), §3 G12 (line 66), §4 *"Noted but unreachable"* (lines 102-103: no after-attack trigger on a fizzled Attack; destroyed in its own Attack, the trigger fires and its only clause does nothing), §2 wave C row (line 37).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 365 (Attack: Main Theater units only, not from Reserves; the attacker exhausts upfront); `FR-CBT-001` (line 598); `FR-CBT-002` (line 613 on: Step 2, line 619, attack triggers such as Aggressive N resolve before Step 3; Step 3, line 628, post-attack triggers, naming *Piston Fist Prototype*); `FR-KWD-002f` (line 646: *"Whenever this unit attacks, it gets +N power until end of turn"*); `FR-ZON-002` (line 273: an effect moves a unit between Reserves and the Main Theater, naming this card; one that moves a unit to Reserves moves it to its controller's Reserves, whoever owns it, `SVY-R65`); `FR-ZON-004` (line 278 on: a move between battlefield zones keeps damage, readiness and modifiers; an asset that left the battlefield is a new object, so the clause that moves it does nothing); `FR-TRN-003` (deployment zones and costs); `FR-SET-004` (a unit deploys Readied).
- Board directives: none due here (#181 is Deliverable 6a's; #182 the *Dread Manifestation* task's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'; #198 is asked before the *Cathedral of Self* task).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` dc05b3ec: `HookAfterAttack` ([ability.go:211](../../../pkg/engine/ability/ability.go)); `fireAfterAttack` ([trigger.go:121-126](../../../pkg/engine/trigger.go)), called from `resolveAttack` after both `dealDamage` calls ([combat.go:108-112](../../../pkg/engine/combat.go)); `fireAttacks` and the Aggressive keyword trigger (trigger.go:213-220, `ability.Aggressive`); `stepMoveZone` ([effects.go:165-185](../../../pkg/engine/effects.go): the controller's battlefield, state kept). Existing cards with the same parts: *Redlined Brawler* and *Echoing Nightmare* (`OpMoveZone` on `SubjectSelf`), *Visionary's Eye* (`soulless.go`, a printed attack trigger). Existing tests of the generic rules: `after_attack_test.go` (T-0345); `cards_concordia_tempest_ray_test.go` (`TestCard_TempestCityRay_ControlledUnitGoesToItsControllersReserves`, the *Rhapsody's Hollow* setup for a unit its owner doesn't control).

### Definition (the engineer adds it to `soullessDefs`, between *Mobile Armory* and *Redlined Brawler*)
- `"Piston Fist Prototype"`, `Text`: `[]string{"After this unit attacks, move this unit to your Reserves."}` (the `Aggressive 9` line is a keyword line, parsed from the CSV; it is not in `Text`).
- `Triggers`: one, with
  - `Hook`: `ability.HookAfterAttack` (not `Optional`).
  - `Effect.Steps`: one, no `Targets`: `{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectSelf}`.

A lead probe with this definition on the run branch at dc05b3ec, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0). A throwaway probe test, also removed, saw every outcome the tests below expect: 10 damage to the defender, the Prototype in its controller's Reserves, Exhausted, at power 10 until end of turn and 1 after; destroyed by 9 retaliation, in the discard pile; controlled through *Rhapsody's Hollow*, in player 1's Reserves.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_soulless_piston_fist_test.go` (one file per Soulless card), from the CSV text, loading the real card (`s.card("Piston Fist Prototype")`), in the style of `cards_soulless_eye_test.go` and `cards_soulless_brawler_test.go`. Player 0 controls the Prototype and is the active player unless a case says otherwise. The Prototype is put Readied into player 0's Main Theater with `s.put` unless a case deploys it. Reuse the existing test helpers (`s.card`, `s.put`, `s.give`, `s.setPool`, `s.deployPaid`, `s.reject`, `s.do`, `s.attack`, `s.endTurn`, `s.alive`, `s.script`, `activate`, `unit`, `assetOf`, `inHand`, `inAssets`, `inDiscardPile`, `eventsOfKind`); `s.g.Power` and `s.g.Keywords` read its effective power and keywords.

- `TestCard_PistonFistPrototype_DeploysToReservesAsOneNine` (`FR-TRN-003`, `FR-SET-004`, `FR-KWD-002f`): deployed from hand with R3 T3 to Reserves, it is a 1/9 unit in player 0's Reserves, Readied, with `Aggressive` 9 among its keywords, and the pool is empty. A deploy to the Main Theater is rejected and the card stays in hand.
- `TestCard_PistonFistPrototype_CannotAttackFromReserves` (`FR-CBT-001`, `FR-CAP-001`): in player 0's Reserves, an attack on player 1's Headquarters is rejected; the Prototype stays in Reserves, Readied, and the Headquarters has no damage.
- `TestCard_PistonFistPrototype_AttacksAtTenThenMovesToReserves` (`FR-KWD-002f`, `FR-CBT-002`, `FR-ZON-002`, `FR-ZON-004`): the defender is player 1's unit (power 0, Health 20) in the Main Theater; player 0 also has another Readied unit in the Main Theater and one in Reserves (vanilla `unit`s, put there before the attack). After the attack: the defender has 10 damage (Aggressive 9 resolved before Step 3, and the Attack wasn't fizzled by an early move); the Prototype is the same asset, in player 0's Reserves and not the Main Theater, Exhausted (it exhausted to attack, and the move keeps it), at effective power 10. In the log the one `EventMove` names the Prototype and comes after the `EventCombat`; both other allied units stay where they are (*"move this unit"* moves only its source). After player 0 ends the turn, its effective power is 1 (the +9 lasted until end of turn).
- `TestCard_PistonFistPrototype_MovesWhetherOrNotTheDefenderDies` (`FR-CBT-002`): (a) the defender is a unit of power 0 and Health 5: it is destroyed, and the Prototype is in player 0's Reserves; (b) the attack targets player 1's Headquarters: the Headquarters has 10 damage, and the Prototype is in player 0's Reserves.
- `TestCard_PistonFistPrototype_DestroyedInItsAttackDoesNotMove` (`FR-CBT-002`, `FR-ZON-004`; survey line 103): the defender is a unit of power 9 and Health 20. The defender has 10 damage; the Prototype took 9, is destroyed, its card is in player 0's discard pile, it is in neither player's Reserves nor the Main Theater, and no `EventMove` is logged (the trigger fires, and its only clause, which moves its gone source, does nothing).
- `TestCard_PistonFistPrototype_ControlledUnitGoesToItsControllersReserves` (`SVY-R65`, `FR-ZON-002`): as `TestCard_TempestCityRay_ControlledUnitGoesToItsControllersReserves`: the Prototype is player 0's, Readied in the Main Theater; player 0 ends the turn; player 1 puts *Rhapsody's Hollow* (`s.card("Rhapsody's Hollow")`) into its Main Theater and, with T3, activates it on the Prototype, gaining control of it (setup check: controller 1, still in the Main Theater, still Readied). Player 1 attacks player 0's Headquarters with it. The Headquarters has 10 damage, and the Prototype is in player 1's Reserves, not player 0's; its owner is still player 0 and its controller player 1.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/soulless.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0352)` commit only): `pkg/engine/cards_soulless_piston_fist_test.go` (new)

## Done When
- [ ] The tests above are committed as `test(T-0352): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_PistonFistPrototype`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 13's session): Written in full against `autoloop/m3-wave-c` dc05b3ec, the next wave C card in the order the last row gave. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185 (4), #188 and #189 name other tasks; #198 is asked before the *Cathedral of Self* task), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2): `HookAfterAttack` is a combat hook), no pile round trip (#183 (2)), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan* (#197, #199), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (the Aggressive keyword line, T-0345's `HookAfterAttack`, `OpMoveZone` on `SubjectSelf` into the controller's Reserves), so no kernel change and no duplicate. Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` all exit 0. Status `tests` on `m3/autoloop-wave-c/T-0352-piston-fist-prototype`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote `pkg/engine/cards_soulless_piston_fist_test.go` (six tests: `TestCard_PistonFistPrototype_DeploysToReservesAsOneNine`, `_CannotAttackFromReserves`, `_AttacksAtTenThenMovesToReserves`, `_MovesWhetherOrNotTheDefenderDies`, `_DestroyedInItsAttackDoesNotMove`, `_ControlledUnitGoesToItsControllersReserves`). Helpers requested: none. Cases left out: none. Before the implementation, four fail (deploy rejected as not executable, and no move to Reserves); `_CannotAttackFromReserves` and `_DestroyedInItsAttackDoesNotMove` pass already because they pin negatives the kernel already honors. `go vet ./pkg/engine` is clean; `cardtown lint rules` passes. Status `tests-review`.
- 2026-12-01 lead-architect (D4): tests approved (round 1), status `ready`, tier `flash`. 79b2e87f adds the six tests under Tests, with two file-local helpers (`pistonInMain`, `pistonMoves`); no existing test changed. Each checks what the text it cites says: R3 T3, Reserves only, 1/9, Readied, Aggressive 9 (`FR-TRN-003`, `FR-SET-004`, `FR-KWD-002f`); no attack from Reserves (`FR-CBT-001`); 10 combat damage, then the one move into its controller's Reserves after combat, Exhausted, +9 until end of turn, other allied units unmoved (`FR-CBT-002` Step 3, `FR-ZON-002`, `FR-ZON-004`); kill or not, a Headquarters included; destroyed by retaliation, no move (`FR-ZON-004`); controlled through *Rhapsody's Hollow*, into player 1's Reserves (`SVY-R65`). All six pass with the lead's probe Definition; four fail before it, and the two negative ones (`_CannotAttackFromReserves`, `_DestroyedInItsAttackDoesNotMove`) pass before it, as the kernel already refuses both. Four lead mutants caught: `HookAttacks` for `HookAfterAttack` fails 4 (the early move fizzles the Attack), `To: ZoneMainTheater` 3, every allied unit for `SubjectSelf` 1, `Optional` 2.

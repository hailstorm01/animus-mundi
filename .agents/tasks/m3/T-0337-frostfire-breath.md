---
id: T-0337
title: "Frostfire Breath: 2 damage to a chosen exhausted non-Scratch unit; if it is killed this way, draw a card (wave B card, flash)"
kind: card
tier: flash
wave: B
status: tests-review
branch: m3/autoloop-wave-b/T-0337-frostfire-breath
depends_on: [T-0333, T-0336]
claims: [card:Frostfire Breath]
cards: [Frostfire Breath]
requirements: [FR-LAY-002, FR-TGT-001, FR-TGT-003, FR-MNV-001, FR-MOD-001, FR-REP-004]
---

## Goal
*Frostfire Breath* (Concordia Maneuver, 0 Requisition / 2 Tactics, three copies in `data/decks/concordia-starter.txt`): *"Deal 2 damage to chosen exhausted non-Scratch unit. If the chosen unit is killed this way, draw a card."* It only combines shapes that are `done`: one exactly-one slot whose filter is a unit of either player (no allegiance is printed, `SVY-R57`), `ScratchExcluded` and T-0333's `ReadinessExhausted`; a damage step on it; and a draw of one with T-0336's `IfKilled`. Its *"the chosen unit"* is its one target (`SVY-R35`), and the draw is its controller's. It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/maneuvers-concordia.csv` line 6): Concordia Maneuver, Requisition cost 0, Tactics cost 2.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 137: G5, G7, `FR-LAY-002`), §3 G5 and G7 (lines 59 and 61), §2 wave B row (line 36), and `SVY-R57`.
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-LAY-002` (line 534 on: Current Health, line 535; "killed this way" is lethal damage, read before the post-resolution death sweep, which then destroys the asset, line 536, naming *Frostfire Breath*; Armor absorbs damage, line 538); `FR-TGT-001` (line 407 on: readiness is a stated criterion; only stated criteria count, `SVY-R57`, line 413; separate clauses and "the chosen unit", `SVY-R35`, line 432); `FR-TGT-003` (line 435 on: a target illegal or gone at the second check is skipped; a step that applies only if something was done doesn't apply; the Maneuver still goes to the discard pile); `FR-MNV-001` with `SVY-R29` (line 395: an exactly-one slot needs a legal entity to enact); `FR-MOD-001` (line 448 on: §1 Single-Option Fast-Path, an exactly-one slot with one legal option is picked without asking); `FR-REP-004` (line 562 on: Stage 1 redirection moves the damage to another asset, Stage 4 Armor absorbs it).
- Board directives: none due here (#181, #182, #185, #187, #188 and #189 name other cards' tasks; #186 (3) is *All-Out War*'s).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave B).
- The code, at `autoloop/m3-wave-b` 99c6c2f1: `Step.IfKilled` (T-0336; `ability/ability.go:510`), read in `stepRuns` (`effects.go:86`) from `resolution.lethal`, which `stepDealDamage` (`effects.go:233-253`) counts through `IsLethal` before and after `dealDamage` on the asset the step acts on, so redirected damage doesn't count; `LoadCards` accepts `IfKilled` only right after an `OpDealDamage` step (`cardload.go:111`). `Filter.Readiness` and `ReadinessExhausted` (T-0333; `ability.go`, `filter.go`). Existing tests of the generic rules: `if_killed_test.go` (T-0336: lethal, survivor, earlier damage, Armor, replacement, redirection, target gone) and `TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped` (`filter_readiness_test.go:109`). Existing exactly-one "chosen unit" damage card: *Stormbolt Ray* (`concordia.go:180`).

### Definition (the engineer adds it to `concordiaDefs`, between *Echoing Nightmare* and *Growing Legion*)
- `"Frostfire Breath"`, `Text`: `[]string{"Deal 2 damage to chosen exhausted non-Scratch unit. If the chosen unit is killed this way, draw a card."}`.
- `Effect`:
  - `Targets`: one slot, `{Filter: ability.Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchExcluded, Readiness: ability.ReadinessExhausted}}`.
  - `Steps`: two, `{Op: ability.OpDealDamage, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0}` then `{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}`.

A lead probe with this definition on the run branch at 99c6c2f1, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` and `go tool task sim-matrix` (results in the Log).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_frostfire_test.go` (one file per Concordia card, as `cards_concordia_enclave_test.go` and `cards_concordia_tempest_runner_test.go` are), from the CSV text, loading the real card (`s.card("Frostfire Breath")`), in the style of `if_killed_test.go` and the *Stormbolt Ray* tests. Player 0 enacts with exactly R0 T2 and is the active player, unless a case says otherwise. Put a known card on top of player 0's deck (`s.onTop`) wherever a case checks the draw, and check hand and deck sizes as `if_killed_test.go`'s `wantDrew` does (file-local helpers are fine). Reuse the existing test helpers (`s.setPool`, `s.put`, `s.putScratch`, `s.give`, `s.card`, `s.onTop`, `s.alive`, `s.wantDamage`, `s.asked`, `s.script`, `stormKill`, `recorder`, `enactAction`, `offersEnact`, `inDiscardPile`, `inHand`, `effectEvents`, `eventsOfKind`, `targetAsk`, `wantOptions`, `chooseAsset`, `exhausted`, `redirector`, `unit`, `structure`). A Headquarters is `s.g.Players[p].HQ`. Set `a.Exhausted = true` in setup (or `exhausted(a)`), and Armor through the asset's `Armor` field. Where only one unit is legal, the target is picked without asking (`FR-MOD-001` §1): don't script an answer there, or give the case a second legal unit.

- `TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws` (`FR-LAY-002`, `FR-MNV-001`): player 1's Exhausted unit with Maximum Health 2 in the Main Theater, and a second Exhausted unit of player 1 with more Health (so the target question is asked). Choosing the first: it takes 2 damage, is destroyed after resolution and is in player 1's discard pile; player 0 drew the top card; the top card is already in player 0's hand when the unit's `destroy` event is logged (the clause reads lethality before the sweep, line 536; an ordinary draw logs no event, so check it through a `recorder`); the other unit has no damage; the pool is empty (R0 T0); *Frostfire Breath* is in player 0's discard pile.
- `TestCard_FrostfireBreath_KillsAnExhaustedAlliedUnitAndDraws` (`SVY-R57`, `FR-TGT-001`): no allegiance is printed, so player 0's own Exhausted unit with Maximum Health 2 may be chosen. It is destroyed, into player 0's discard pile, and player 0 draws.
- `TestCard_FrostfireBreath_OffersOnlyExhaustedNonScratchUnits` (`// Covers: SVY-R57, FR-TGT-001`): on the battlefield are, for each player, an Exhausted unit in the Main Theater, an Exhausted unit in Reserves, a Readied unit, an Exhausted Scratch Company (`s.putScratch`), an Exhausted structure and the Exhausted Headquarters. The target question offers exactly the four Exhausted non-Scratch units, both players', with Min 1 and Max 1.
- `TestCard_FrostfireBreath_NotEnactableWithoutAnExhaustedNonScratchUnit` (`SVY-R29`, `FR-MNV-001`): with R0 T2, and on the battlefield only Readied units of both players, an Exhausted Scratch Company of each player, an Exhausted structure and both Exhausted Headquarters, the Enact is not offered (`offersEnact`). After one of player 1's units is exhausted, it is.
- `TestCard_FrostfireBreath_SurvivorDrawsNothing` (`FR-LAY-002`): the only legal unit, Exhausted with Maximum Health 3, takes 2 damage and is still on the battlefield. Player 0 draws nothing (hand lost only the Maneuver, deck unchanged), and the card is in player 0's discard pile.
- `TestCard_FrostfireBreath_EarlierDamageCountsTowardTheKill` (`FR-LAY-002`): the only legal unit, Exhausted with Maximum Health 3 and 1 damage already on it, takes 2 and is destroyed after resolution, and player 0 draws.
- `TestCard_FrostfireBreath_ArmorAbsorbsSoNothingIsDrawn` (`FR-REP-004` Stage 4, `FR-LAY-002`): the only legal unit, Exhausted with Maximum Health 2 and 1 Armor, loses the Armor, takes 1 damage, survives, and player 0 draws nothing.
- `TestCard_FrostfireBreath_RedirectedDamageDrawsNothing` (`FR-REP-004` Stage 1, `FR-LAY-002`): player 1's Exhausted unit with Maximum Health 1 is the only legal unit, and player 1's `redirector` structure with Maximum Health 2 is in the same zone. The chosen unit takes no damage and survives; the redirector takes the 2 and is destroyed after resolution; player 0 draws nothing.
- `TestCard_FrostfireBreath_TargetReadiedBeforeResolutionIsSkipped` (`FR-TGT-003`, `SVY-R57`): the chosen unit (Exhausted, Maximum Health 2) is readied between the Maneuver's placement and its resolution, through a `recorder` whose `onEvent` sets `Exhausted = false` on the `place` event for *Frostfire Breath* (as `TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped` does). It takes no damage, no `damage` event is logged after the placement, player 0 draws nothing, and the card is in player 0's discard pile.
- `TestCard_FrostfireBreath_TargetGoneDoesNothing` (`FR-TGT-003`): the chosen unit is removed between the placement and the resolution, through a `recorder` whose `onEvent` calls `stormKill` on the `place` event for *Frostfire Breath*. No `damage` event is logged after the placement, player 0 draws nothing, and the card is in player 0's discard pile.
- `TestCard_FrostfireBreath_PaysZeroRequisitionAndTwoTactics` (`FR-MNV-001`): with one Exhausted unit of player 1 on the battlefield, the Enact is not offered with R5 T1; with R0 T2 it is, and the pool is empty after it resolves.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0337)` commit only): `pkg/engine/cards_concordia_frostfire_test.go` (new)

## Done When
- [ ] The tests above are committed as `test(T-0337): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_FrostfireBreath`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-11-28 lead-architect (wave B run, session 11): Queued with T-0336, split off from it (D2.4) by the size rule (the shape and the card together touch six non-test files) and by tier: the gate is `sonnet` and needs rules tests, the card is `flash` and only combines it with T-0333's readiness filter. The next wave B task after T-0336.
- 2026-11-28 lead-architect (wave B run, row 12's session): Written in full against `autoloop/m3-wave-b` 99c6c2f1, which has T-0333's `Filter.Readiness` and T-0336's `Step.IfKilled`. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185, #187, #188 and #189 name other cards' tasks; #186 (3) is *All-Out War*'s), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no turn-boundary or draw hook (#15 (2); a draw step is not a draw hook), no pile round trip (#183 (2)), no `needsRework` row (#184), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (`stepDealDamage` with its lethal count, `IfKilled`, `Filter.Readiness`, `ScratchExcluded`), so no kernel change and no duplicate. The test file is new, one per Concordia card, in place of the queued note's `cards_concordia_maneuvers_test.go` (which holds only *Growing Legion*). Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` all exit 0. Left out on purpose: a lethal hit with an empty deck (the empty-deck draw is the draw step's rule, pinned by its own tests, not this card's). Status `tests` on `m3/autoloop-wave-b/T-0337-frostfire-breath`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Wrote `pkg/engine/cards_concordia_frostfire_test.go` with the 11 `TestCard_FrostfireBreath_*` tests listed under Tests (KillsAnExhaustedEnemyUnitAndDraws, KillsAnExhaustedAlliedUnitAndDraws, OffersOnlyExhaustedNonScratchUnits, NotEnactableWithoutAnExhaustedNonScratchUnit, SurvivorDrawsNothing, EarlierDamageCountsTowardTheKill, ArmorAbsorbsSoNothingIsDrawn, RedirectedDamageDrawsNothing, TargetReadiedBeforeResolutionIsSkipped, TargetGoneDoesNothing, PaysZeroRequisitionAndTwoTactics). All fail now because the card is not yet executable (`s.card` refuses it). `go vet ./pkg/engine` and gofmt are clean and `cardtown lint rules` passes. Helpers requested: none (file-local `fbScene`, `fbEnact`, `fbDiscarded`, `fbDestroyEvent`; reuses `wantDrew` from `if_killed_test.go`). Cases left out: none beyond the task's own note (empty-deck draw). Status `tests-review`.
- 2026-11-28 lead-architect (D4): tests returned, status `tests`. With the lead's probe Definition, ten of the eleven pass and one fails. Seven lead mutants (no `Readiness`, no `Scratch`, no `Kinds`, `AllegianceOpposing`, damage 3, damage 1, no `IfKilled`) are each caught by tests other than the failing one. Note:
  1. `TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws` fails against a correct Definition with "0 draws, destroy logged true". An ordinary draw logs no `draw` event: `EventDraw` is logged only for a draw from an empty deck (`zones.go:31`), because draws stay secret (`events.go:286`). The lead's Tests bullet asked for a `draw` event, which was wrong; it now reads: the top card is already in player 0's hand when the unit's `destroy` event is logged. Check the order through a `recorder` whose `onEvent`, on the `destroy` event for the victim, records whether the top card is in player 0's hand (`inHand`), and assert that it was. Keep the rest of the test as it is. This is an edit of your own test inside this task's `test(T-0337)` work: make it in a new `test(T-0337): …` commit.
- 2026-11-28 rules-test-author (D4 round 1 fix): Note 1 done. `TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws` no longer looks for a `draw` event: a `recorder` whose `onEvent`, on the victim's `destroy` event, records `inHand(player 0, top card)`, and the test asserts it was true (rest unchanged). `go vet`, gofmt and `cardtown lint rules` clean. The only failures now are the card's not being executable yet. Helpers requested: none. Status `tests-review`.

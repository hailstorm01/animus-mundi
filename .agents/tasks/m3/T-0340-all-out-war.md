---
id: T-0340
title: "All-Out War: discard your hand, then a chosen allied asset gets +X power, Scratch X, and Regroup every allied Scratch Company in Reserves (wave B card, flash)"
kind: card
tier: flash
wave: B
status: tests-review
branch: m3/autoloop-wave-b/T-0340-all-out-war
depends_on: [T-0338, T-0339]
claims: [card:All-Out War]
cards: [All-Out War]
requirements: [FR-MOD-001, FR-LAY-001, FR-LAY-003, FR-KWD-002m, FR-KWD-002n, FR-ZON-005, FR-TGT-001, FR-TGT-003, FR-MNV-001]
---

## Goal
*All-Out War* (Soulless Maneuver, 3 Requisition / 3 Tactics, `data/cards/maneuvers-soulless.csv` lines 10 to 13, one copy in `data/decks/soulless-starter.txt`): *"Discard your hand. Then: - Chosen allied asset gets +X power until end of turn, where X is the number of cards discarded this way. - Scratch X. - Regroup all Scratch Company units in your Reserves."* The three bullets after "Then:" all happen, in order; it is not modal. It only combines shapes that are `done`: T-0338's `ValueSourceHandSize` discard and `ValueSourceDone` values, `OpModifyStat` on one exactly-one allied slot of any asset kind, `OpScratch`, and T-0330's `OpReady` over `SubjectAll` allied Scratch Company units in Reserves, which finds the new Scratch Companies itself (survey G8). T-0339 fixed the sim's entry-state monitor for Scratch Companies readied before the state settles. It leaves `cards.NotYetExecutable`. Directive #186 (3) is applied here: *All-Out War* adds power, a Layer 5 modifier (`SVY-R58`).

Covers:
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/maneuvers-soulless.csv` lines 10 to 13): Soulless Maneuver, Requisition cost 3, Tactics cost 3, rarity MYTHIC, not `needsRework`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 182: G4, G8, `SVY-R58`, "Only the targeted clause can fizzle"), §3 G4 and G8 (lines 58 and 62), §2 wave B row (line 36), and `SVY-R58` (line 92).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `SVY-R58` (line 19: it adds power); `FR-LAY-001` (line 528 on: Layer 5 temporary modifiers, line 522; one-shot snapshot locking, line 532); `FR-LAY-003` (line 540 on) with `FR-TRN-001` Sub-Phase 4c (line 338: "until end of turn" expires); `FR-KWD-002m` (line 653: Scratch N, N times in sequence) with `FR-ZON-005` (line 288: face-down, Exhausted, top card of the deck, into Reserves); `FR-KWD-002n` (line 654: each asset it names becomes Readied; a Readied one stays Readied, `SVY-R57`); `FR-TGT-001` (line 407 on: "Chosen allied asset" has no kind criterion, so a Headquarters, a structure and a Scratch Company may be chosen; untargeted "all" clauses, `SVY-R3`, line 420: the Regroup clause picks among what matches when it resolves, after the earlier clauses); `FR-TGT-003` (line 435 on: a gone target is skipped, the other clauses resolve, the card still goes to the discard pile); `FR-MNV-001` (line 393 on: the declared Maneuver is on the Resolution Stack, not in hand, while its costs are paid and it resolves, line 394; an exactly-one slot needs a legal entity, `SVY-R29`, line 395, which the Headquarters always is); `FR-MOD-001` §1 (line 448 on: a discard of exactly the hand's size asks nothing).
- Board directives: #186 (3) is applied here (`SVY-R58`, Layer 5). No other is due (#181, #182, #185, #187, #188 and #189 name other cards' tasks). No waiting trigger fires: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2)), nothing leaves a pile (#183 (2)), no `needsRework` row (#184), mode `serial` (#6, #7).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave B).
- The code, at `autoloop/m3-wave-b` b7feab5c: `ValueSourceDone` with `Value.Back` and `ValueSourceHandSize` (T-0338; `ability/ability.go:525-537`), read by `Game.value`; `stepDiscard` (`effects.go:349`) through `chooseHandCards`, which takes a hand of exactly n cards without asking; `stepModifyStat` (`effects.go:323`, `Until` zero is until end of turn); `stepScratch` (`effects.go:290`); `stepReady` (`effects.go:202-206`); `ScratchOnly` (`ability.go:450`, `filter.go:121`). Existing generic tests: `done_value_test.go` (T-0338: whole-hand discard unasked, empty hand, X added and expiring, `Back`, skipped step, target gone). Existing `OpScratch` definition: *Animoceps Spores* (`animus.go:66`); `OpModifyStat` on a target: *Allshan's Battle Trance* (`path.go:38`).

### Definition (the engineer adds it to `soullessDefs`, first, before *Armored Charge*)
- `"All-Out War"`, `Text`: four lines, `"Discard your hand. Then:"`, `"- Chosen allied asset gets +X power until end of turn, where X is the number of cards discarded this way."`, `"- Scratch X."`, `"- Regroup all Scratch Company units in your Reserves."`.
- `Effect`:
  - `Targets`: one slot, `{Filter: ability.Filter{Allegiance: ability.AllegianceAllied}}`.
  - `Steps`: four, in order:
    1. `{Op: ability.OpDiscard, Amount: ability.Value{From: ability.ValueSourceHandSize}}`
    2. `{Op: ability.OpModifyStat, Amount: ability.Value{From: ability.ValueSourceDone, Back: 1}, Subject: ability.SubjectTarget, Target: 0}`
    3. `{Op: ability.OpScratch, Amount: ability.Value{From: ability.ValueSourceDone, Back: 2}}`
    4. `{Op: ability.OpReady, Subject: ability.SubjectAll, Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Scratch: ability.ScratchOnly, Zone: ability.ZoneReserves}}`

A lead probe with this definition on the run branch at b7feab5c, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` and `go tool task sim-matrix` (results in the Log).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_soulless_all_out_war_test.go` (one file per card, as `cards_soulless_eye_test.go` and `cards_concordia_frostfire_test.go` are), from the CSV text, loading the real card (`s.card("All-Out War")`), in the style of `done_value_test.go` and the *Frostfire Breath* tests. Player 0 enacts with exactly R3 T3 and is the active player, unless a case says otherwise. Give player 0's hand known cards (empty `Hand` first, as `dvHand` does; file-local helpers are fine), and put known cards on top of player 0's deck (`s.onTop`) wherever a case checks the scratch. Reuse the existing test helpers (`s.setPool`, `s.put`, `s.putScratch`, `s.give`, `s.card`, `s.onTop`, `s.alive`, `s.wantPower`, `s.endTurn`, `s.script`, `askedKind`, `stormKill`, `recorder`, `enactAction`, `offersEnact`, `inDiscardPile`, `inHand`, `scratched`, `effectEvents`, `eventsOfKind`, `targetAsk`, `wantOptions`, `chooseAsset`, `exhausted`, `unit`, `structure`, `vanilla`). A Headquarters is `s.g.Players[p].HQ` (power 3 in `newScene`). Set `a.Exhausted = true` in setup (or `exhausted(a)`). The Headquarters is always a legal target, so with any other allied asset on the battlefield the target question is asked: script it (`chooseAsset`).

- `TestCard_AllOutWar_DiscardsTheHandAndAddsThatMuchPower` (`// Covers: SVY-R58, FR-LAY-001, FR-LAY-003, FR-MOD-001, FR-MNV-001`): player 0's hand is *All-Out War* and three known cards; an allied unit with power 2 in the Main Theater is chosen. After it resolves: the hand is empty and each of the three cards is in player 0's discard pile, as is *All-Out War*; no hand decision was put to player 0 (`askedKind(s, 0, DecideHand)`); the unit's power is 5 (X is 3: the Maneuver itself, on the stack, is not discarded or counted); the pool is empty (R0 T0). After `s.endTurn()` its power is 2 again (Sub-Phase 4c).
- `TestCard_AllOutWar_ScratchesXAndRegroupsThem` (`// Covers: FR-KWD-002m, FR-ZON-005, FR-KWD-002n, SVY-R3`): two known cards in hand besides *All-Out War*, three known cards on top of player 0's deck, and no Scratch Company on the battlefield. After it resolves: exactly two new face-down Scratch Companies are in player 0's Reserves, made from the top two cards (`scratched`), both Readied; the deck lost exactly two cards and the third known card is now on top; one `ready` event is logged for each of the two.
- `TestCard_AllOutWar_RegroupsOnlyAlliedScratchCompaniesInReserves` (`// Covers: FR-KWD-002n, SVY-R57, FR-TGT-001`): an empty hand besides *All-Out War* (X is 0). On the battlefield: two Exhausted Scratch Companies in player 0's Reserves (`s.putScratch(0)`), a Readied Scratch Company in player 0's Reserves, an Exhausted Scratch Company of player 0 moved to the Main Theater, an Exhausted face-up allied unit in player 0's Reserves, and an Exhausted Scratch Company in player 1's Reserves; the chosen target is player 0's Headquarters. After it resolves: both Exhausted Scratch Companies in player 0's Reserves are Readied, and exactly two `ready` events are logged during the resolution; the Readied one stays Readied (and logs nothing); the one in the Main Theater, the face-up unit and player 1's Scratch Company are still Exhausted.
- `TestCard_AllOutWar_EmptyHandAddsNothingAndScratchesNothing` (`// Covers: FR-MOD-001, FR-MNV-001, SVY-R58`): *All-Out War* is player 0's only card in hand and there is no Scratch Company on the battlefield. The Enact is offered (`offersEnact`). An allied unit with power 2 is chosen. After it resolves: its power is still 2; player 0's deck and Reserves are unchanged; *All-Out War* is the only card in player 0's discard pile; no hand decision was put to player 0.
- `TestCard_AllOutWar_OffersEveryAlliedAssetAndAHeadquartersMayBeChosen` (`// Covers: FR-TGT-001, SVY-R58`): on the battlefield for each player are a unit in the Main Theater, an Exhausted unit in Reserves, a structure and an Exhausted Scratch Company. The target question offers exactly player 0's Headquarters, unit in the Main Theater, unit in Reserves, structure and Scratch Company, with Min 1 and Max 1 (`wantOptions`). With two known cards in hand besides *All-Out War*, choosing the Headquarters gives it power 5 (3 + 2).
- `TestCard_AllOutWar_TargetGoneSkipsOnlyThePowerClause` (`// Covers: FR-TGT-003`): two known cards in hand besides *All-Out War*, an allied unit with power 2 in the Main Theater is chosen and is removed between the placement and the resolution, through a `recorder` whose `onEvent` calls `stormKill` on the `place` event for *All-Out War* (as `TestCard_FrostfireBreath_TargetGoneDoesNothing` does). After it resolves: no `power` event is logged after the placement; the hand is discarded; two new Scratch Companies are in player 0's Reserves, both Readied; *All-Out War* is in player 0's discard pile.
- `TestCard_AllOutWar_PaysThreeRequisitionAndThreeTactics` (`// Covers: FR-MNV-001`): the Enact is not offered with R2 T3 nor with R3 T2; with R3 T3 it is, and the pool is empty after it resolves.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/soulless.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0340)` commit only): `pkg/engine/cards_soulless_all_out_war_test.go` (new)

## Done When
- [ ] The tests above are committed as `test(T-0340): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_AllOutWar`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-11-28 lead-architect (wave B run, session 13): Queued with T-0338 (D2.4). Written in full after T-0338 and T-0339 are `done`.
- 2026-11-28 lead-architect (wave B run, row 15's session): Written in full against `autoloop/m3-wave-b` b7feab5c, which has T-0338's `ValueSourceDone` and `ValueSourceHandSize` and T-0339's entry-state monitor fix; both `depends_on` are `done`. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): #186 (3) is applied here; no other directive is due, and no waiting trigger has fired (listed under Inputs). Searched `pkg/engine` and the task archive: every part of the Definition exists, so no kernel change and no duplicate. Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged; it plays Animus and Path) and `go tool task sim-matrix` (which plays the Soulless starter deck, with this card) all exit 0. Left out on purpose: a Scratch X larger than the deck (the scratch step's rule, `FR-ZON-005`, not this card's) and enter-discard triggers on the discarded cards (the discard step's). Status `tests` on `m3/autoloop-wave-b/T-0340-all-out-war`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Wrote pkg/engine/cards_soulless_all_out_war_test.go: TestCard_AllOutWar_{DiscardsTheHandAndAddsThatMuchPower, ScratchesXAndRegroupsThem, RegroupsOnlyAlliedScratchCompaniesInReserves, EmptyHandAddsNothingAndScratchesNothing, OffersEveryAlliedAssetAndAHeadquartersMayBeChosen, TargetGoneSkipsOnlyThePowerClause, PaysThreeRequisitionAndThreeTactics}. Helpers requested: none (file-local aow* helpers). go vet clean; all seven fail now as the card is in NotYetExecutable. Left out: nothing beyond the task's own exclusions. Status tests-review.

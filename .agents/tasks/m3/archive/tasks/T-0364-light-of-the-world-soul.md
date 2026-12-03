---
id: T-0364
title: "Light of the World Soul: look at the top 7, deploy up to 2 unit cards for free, up to 1 of the others into your hand, the rest on the bottom in any order (SVY-R61, directive #188 (3); wave D card, flash)"
kind: card
tier: flash
wave: D
status: done
branch: m3/autoloop-wave-d/T-0364-light-of-the-world-soul
depends_on: [T-0359]
claims: [card:Light of the World Soul]
cards: [Light of the World Soul]
requirements: [FR-MOD-001, FR-TRN-003a, FR-ACT-001, FR-ZON-004]
---

## Goal
*Light of the World Soul* (Concordia Maneuver, Requisition 0, Tactics 5, Mythic, 1 copy in `data/decks/concordia-starter.txt`) executes: *"Look at the top 7 cards of your deck. You may deploy up to 2 unit cards from among them for free, and put up to 1 of the other cards into your hand. Put the rest on the bottom of your deck in any order."* It combines shapes that are `done`: T-0359's look (`Step.Look`, ADR 0010) with three parts in printed order: deploy for free (up to 2, unit cards), into your hand (up to 1, any card not deployed, `SVY-R61`) and the bottom of your deck (the rest, in the order named). No kernel change. It leaves `cards.NotYetExecutable`, and it is the last card of wave D's `Cards`.

It also applies directive #188 (3) (`SVY-R61`): the hand pick offers every looked-at card not deployed, unit cards included (test 4).

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), between *Leyline Regrowth* and *Samsara, Living Tempest*.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/maneuvers-concordia.csv` line 14): Concordia Maneuver, `requisitionCost` 0, `tacticsCost` 5, Mythic, `needsRework` `false`; 1 copy in `data/decks/concordia-starter.txt`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 146: look 7: up to 2 units deployed free, up to 1 to hand, rest bottom; `FR-MOD-001` §4, `SVY-R41` to `SVY-R43`; G15, `SVY-R61`, the structured decision), §3 G15 (line 69), §2 wave D row (line 38), §4 R61 (line 95).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`, v3.33): `FR-MOD-001` §1 (no fast path for a deck inspection), §4 (line 455: one prompt partitions the looked cards, each free deploy's zone in it; line 457, `SVY-R61`: the card for the hand is any looked-at card not deployed; `SVY-R60`: with too few cards, the destinations fill in printed order), §6 (line 460, `SVY-R41`, `SVY-R42`: a timeout takes no card for an optional pick, and the rest go to the bottom in the order seen; line 462, `SVY-R43`: a free deploy that may enter either zone times out to Reserves); `FR-TRN-003a` (lines 400-401: a free deploy with no stated zone goes to one of the card's printed Deployment Zones; deploy triggers fire, `SVY-R1`); `FR-ACT-001` (paying the Maneuver's cost); `FR-ZON-004` (a resolved Maneuver goes to its owner's discard pile).
- Decision record: [ADR 0010](../../../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md) (one `DecideLook`, one option per card and destination, `Decision.Parts`; answers, timeout).
- Board directives: #188 is `open: before` this task; its part (3) is applied here (test 4), and with it #188 is fully applied. No other directive is due, and no waiting trigger fires (see Log).
- Ruling outcome: `docs/design/outcomes/2026-11-24-m3-survey-rulings-r57-r65.md` (`Status: applied: FRD 01 v3.32`).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (deck-card waves).
- The code, at `autoloop/m3-wave-d` 8c7283da:
  - `stepLookTop` ([freedeploy.go:76](../../../../../pkg/engine/freedeploy.go)): parts' limits in printed order (a part with `UpTo` N > 0 has `Min` 0 and `Max` min(N, the cards it may take, the cards left); the last part has `Min` n − the others' `Max` sum and `Max` n − their `Min` sum); options per card from the top, then per part in printed order, then per deploy zone (Reserves first). Option labels `Card <k>, <name>: deploy to <zone>` (`Zone.String()`: `Reserves`, `Main Theater`), `Card <k>, <name>: into your hand`, `Card <k>, <name>: bottom of your deck`; part labels `Deploy for free`, `Into your hand`, `Bottom of your deck` (`lookLabels`, line 176).
  - The definition's shape: *Devilhorn Scouting Party* (`pkg/engine/cards/path.go`, a Maneuver whose look deploys), *Hourglass Diviner* (`concordia.go`, a look with a hand part).
  - Existing tests of the generic shapes: `look_top_test.go` (`ltEligible`, a unit printing both zones; `ltOther`, a Maneuver; `ltLooks`, `ltOneLook`, `ltLookEvent`, `ltWantDeck`, `ltAsset`), `look_parts_test.go` (`lpParts`, `lpInHand`, `lpInDiscard`), `cards_path_scouting_party_test.go` (`sctDeploy`, `sctBottom`, `sctScript` (answers a look by option labels), `sctNoZoneAsked`, `sctScene`: a Maneuver enacted with `s.give`, `s.setPool` and `s.do(enactAction(man))`).
  - Test helpers: `s.card`, `s.give`, `s.setPool`, `s.onTop`, `s.put`, `s.reject`, `s.asked`, `unit`, `structure`, `maneuver`, `enactAction`.

### Definition (the engineer adds it to `concordiaDefs`, between *Leyline Regrowth* and *Samsara, Living Tempest*)
- `"Light of the World Soul"`, `Text`: `[]string{"Look at the top 7 cards of your deck. You may deploy up to 2 unit cards from among them for free, and put up to 1 of the other cards into your hand. Put the rest on the bottom of your deck in any order."}`.
- `Effect`, no targets, one step: `{Op: ability.OpLookTop, Amount: ability.Value{N: 7}, Look: []ability.LookPart{{To: ability.LookDeploy, UpTo: 2, Filter: ability.Filter{Kinds: ability.KindUnit}}, {To: ability.LookHand, UpTo: 1}, {To: ability.LookBottom}}}`.

A lead probe with this definition and the name off `NotYetExecutable`, on the run branch at 8c7283da, passed `go test ./pkg/...`.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_light_test.go`, from the CSV text, loading the real card (`s.card("Light of the World Soul")`), in the style of `cards_path_scouting_party_test.go`. Reuse its `sctDeploy`, `sctBottom` and `sctScript`, and the `lt…`/`lp…` helpers; a setup helper local to this card (for example `lwScene`: player 0's deck set to exactly the cards given, first on top, then *Light of the World Soul* given to player 0 with a pool of exactly R0 T5 and enacted) lives in the test file, and an into-your-hand label helper beside it if needed. Unless a test says otherwise: player 0 is the active player (`newScene`); U1, U2, U3 are `ltEligible` units (both zones printed), M1 to M5 are `ltOther` Maneuvers; the deck is U1, M1, U2, M2, U3, M3, M4, M5 (M5, the eighth, is never looked at). Check where each card ends (an asset and its zone with `ltAsset`, `lpInHand`, `ltWantDeck`), not only counts. Each test names its `// Covers:` line.

1. `TestCard_LightOfTheWorldSoul_CostsFiveTactics` (`FR-ACT-001`, `FR-ZON-004`): with R0 T5 it resolves, the pool ends R0 T0, and the card is in player 0's discard pile. With a fresh scene and R5 T4, enacting it is rejected (`s.reject`) and the card stays in hand.
2. `TestCard_LightOfTheWorldSoul_OneLookOfSevenInThreeParts` (`FR-MOD-001` §1, §4, ADR 0010, `SVY-R43`): exactly one `DecideLook`, `Hidden`, `Min` = `Max` = 7, `Parts` `[{Deploy for free 0 2} {Into your hand 0 1} {Bottom of your deck 4 7}]` (`lpParts`), with exactly these 20 options in this order: for each of U1, U2, U3 (cards 1, 3, 5): deploy to Reserves, deploy to Main Theater, into your hand, bottom of your deck; for each of M1, M2, M3, M4 (cards 2, 4, 6, 7): into your hand, bottom of your deck. M5 is not offered. No `DecideZone` is asked (`sctNoZoneAsked`).
3. `TestCard_LightOfTheWorldSoul_DeploysTwoForFreeOneIntoHandRestInTheOrderNamed` (`FR-MOD-001` §4, `FR-TRN-003a` 1): answer U1 deploy to Reserves, U2 deploy to Main Theater, M2 into your hand, then the bottom in the order M4, U3, M1, M3. U1 is an asset controlled by player 0 in Reserves and U2 in the Main Theater, M2 is in hand, the deck is M5, M4, U3, M1, M3 (top first; the first named ends highest), the pool ends R0 T0 (the deploys cost nothing), and *Light of the World Soul* is in player 0's discard pile.
4. `TestCard_LightOfTheWorldSoul_HandTakesAnyCardNotDeployed` (#188 (3), `SVY-R61`): every one of the 7 looked cards has an *into your hand* option, the units included (from test 2's decision, or checked again here). Cases: (a) `UnitAfterTwoDeployed`: U1 and U2 deployed (Reserves), U3 into your hand, the rest on the bottom: U3 is in hand, not an asset; (b) `UnitWithNoDeploy`: U1 into your hand, nothing deployed, the other 6 on the bottom: U1 is in hand, player 0 has no new asset.
5. `TestCard_LightOfTheWorldSoul_OnlyUnitCardsDeploy` (`FR-MOD-001` §4, `FR-TRN-003a` 1): deck U1, S (a `structure` card), M1, the real *Samsara, Living Tempest* (a unit printing only the Main Theater), M2, M3, M4. S and every Maneuver have no deploy option, only *into your hand* and *bottom of your deck*; *Samsara* has exactly one deploy option, `deploy to Main Theater`. Answer *Samsara* deploy to Main Theater and S bottom (with the rest): *Samsara* is an asset in player 0's Main Theater, and its R6 is not paid (pool R0 T0).
6. `TestCard_LightOfTheWorldSoul_TimeoutDeploysNothingKeepsOrderSeen` (`SVY-R41`, `SVY-R42`, `FR-MOD-001` §6): the look times out. Nothing is deployed (player 0 has no new asset), nothing goes into hand (player 0's hand is as before, *Light* aside), and the deck is M5, U1, M1, U2, M2, U3, M3, M4.
7. `TestCard_LightOfTheWorldSoul_OverItsLimitsFallsBack` (ADR 0010, `FR-MOD-001` §6): cases (a) `ThreeDeploys`: U1, U2, U3 deployed to Reserves and the other 4 on the bottom; (b) `TwoIntoHand`: M1 and M2 into your hand and the other 5 on the bottom. Each is not a valid answer, so the look ends as test 6's timeout does (nothing deployed, nothing into hand, the deck in the order seen).
8. `TestCard_LightOfTheWorldSoul_FewerThanSevenCards` (`SVY-R60`, `FR-MOD-001` §4): deck U1, M1 only. The one `DecideLook` has `Min` = `Max` = 2, `Parts` `[{Deploy for free 0 1} {Into your hand 0 1} {Bottom of your deck 0 2}]`, and exactly the options U1 deploy to Reserves, U1 deploy to Main Theater, U1 into your hand, U1 bottom of your deck, M1 into your hand, M1 bottom of your deck, in that order. Answer U1 deploy to Main Theater and M1 into your hand: U1 is in the Main Theater, M1 in hand, the deck is empty, and the game is not over.
9. `TestCard_LightOfTheWorldSoul_EmptyDeckAsksNothing` (`FR-MOD-001` §4): player 0's deck is empty. No `DecideLook` is asked, *Light* resolves into player 0's discard pile, and the game is not over.
10. `TestCard_LightOfTheWorldSoul_DeployTriggerFires` (`SVY-R1`, `FR-TRN-003a`): deck: the real *Hourglass Diviner* (prints only Reserves), M1, M2, M3, M4, M5, M6, then A and B (`ltOther`, the eighth and ninth). Answer the Diviner deploy to Reserves and M1 to M6 on the bottom in the order seen. The Diviner's deploy trigger asks a second `DecideLook` at A and B; answer A into your hand and B on the bottom. The Diviner is an asset in player 0's Reserves, A is in hand, and the deck is M1, M2, M3, M4, M5, M6, B.

- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0364)` commit only): `pkg/engine/cards_concordia_light_test.go` (new)

## Done When
- [x] The tests above are committed as `test(T-0364): …`, and the card tests fail before the implementation (the card is not executable yet)
- [x] The card tests pass: `go test ./pkg/engine -run TestCard_LightOfTheWorldSoul`
- [x] `go test ./pkg/cardcheck` passes with the name removed
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)
- [x] The card loads with no unsupported lines

## Log
- 2026-12-02 lead-architect (wave D run, session 8): Written against `autoloop/m3-wave-d` at 8c7283da. Directives first (D2.0): #188 is `open: before` this task, and its part (3) is test 4 here. `main` had no commits to sync. No waiting trigger has fired (#6, #7 (mode `serial`), #15 (2) (no draw or end-of-turn hook), #71, #91 (2), #106 (a look, not a deck search), #142, #183 (2) (nothing leaves a discard pile), #184 (no `needsRework` `true` row), #197, #199, #200 (2)). No shape is added (a card task, D2.2), and no existing equivalent is kept (D2.3): the definition reuses T-0359's look. T-0360 (harness) stays `queued`. Probe as above. Status `tests`.
- 2026-12-02 rules-test-author: Wrote `pkg/engine/cards_concordia_light_test.go`: TestCard_LightOfTheWorldSoul_{CostsFiveTactics, OneLookOfSevenInThreeParts, DeploysTwoForFreeOneIntoHandRestInTheOrderNamed, HandTakesAnyCardNotDeployed (3 subtests), OnlyUnitCardsDeploy, TimeoutDeploysNothingKeepsOrderSeen, OverItsLimitsFallsBack (2 subtests), FewerThanSevenCards, EmptyDeckAsksNothing, DeployTriggerFires}. Tests 1-10 of the task, none left out. Helpers requested: none (local `lwPlay`, `lwScript`, `lwHand` live in the test file; `lwScript` answers the n-th DecideLook separately, for test 10). `go vet` clean, `cardtown lint rules` passes; all 10 fail now (card not executable). Status `tests-review`.
- 2026-12-02 lead-architect (D4, tests round 1): `ready`. The ten tests match the task and FRD 01 (`FR-MOD-001` §1, §4, §6; `SVY-R41` to `SVY-R43`, `SVY-R60`, `SVY-R61`; `FR-TRN-003a`; `FR-ACT-001`; `FR-ZON-004`; ADR 0010); #188 (3) is test 4. All ten pass against the lead's probe (the Definition above) at 8c7283da, and fail before it. A hand part written as exactly one fails test 2's parts, a deploy part with no unit filter fails test 5, and `UpTo: 3` fails test 7. The branch changes only the test file and this task file. Engineer: add the Definition and remove the name from `NotYetExecutable`, exactly as given; nothing else.
- 2026-12-02 kernel-engineer: Added `"Light of the World Soul"` to `concordiaDefs` in `pkg/engine/cards/concordia.go` (between `"Leyline Regrowth"` and `"Samsara, Living Tempest"`) and removed `"Light of the World Soul"` from `NotYetExecutable` in `pkg/engine/cards/cards.go`. Reuse search: `stepLookTop` (`pkg/engine/freedeploy.go`) already implements partitioned deck inspections via `ability.OpLookTop` and `[]ability.LookPart` (`LookDeploy` with `UpTo: 2` and `Filter{Kinds: KindUnit}`, `LookHand` with `UpTo: 1` offering any non-deployed card per `SVY-R61` / #188 (3), and `LookBottom`), matching *Devilhorn Scouting Party* (`path.go`) and *Hourglass Diviner* (`concordia.go`); no kernel or `scenario_test.go` changes needed. Verification: confirmed `go test ./pkg/engine -run TestCard_LightOfTheWorldSoul` failed before implementation; after implementation, `go test ./pkg/engine -run TestCard_LightOfTheWorldSoul` passed (all 10 tests and subtests), `go test ./pkg/cardcheck` passed, `go tool task check` passed (gofmt, `go vet`, all tests, `cardtown lint --all`), `go tool task sim` passed (200/200 starter games clean), and `go tool task sim-matrix` exited 0 (24/24 starter runs and 24/24 stress runs clean). Status `review`.
- 2026-12-02 lead-architect (D5, code round 1): approved, merged into `autoloop/m3-wave-d` as e2f3ab65. Scope: only `concordia.go` and `cards.go` changed after the test commit, and the test file is unchanged since `test(T-0364)` (ccbd52fc). Both changes match the lead's probe byte for byte. Fences: no card name in engine code, no new shape. Reuse: T-0359's look. Gates: `go tool task check` exit 0 on the task branch, whose code is the merged run branch's (every linter `PASS`); on the merged run branch, `go tool task sim` P0 61.0% / P1 38.0% / draws 1.0% (unchanged: Animus vs Path has no Concordia card), no monitor violation, `go tool task sim-matrix` exit 0 (both halves `[PASS]`). Directive #188 (3) applied (test 4), so #188 is fully applied and archived. Status `done`.

---
id: T-0351
title: "Redlined Brawler: when it deploys, you may discard 2 cards; if you do, it moves to the Main Theater (wave C card, flash)"
kind: card
tier: flash
wave: C
status: in-progress
branch: m3/autoloop-wave-c/T-0351-redlined-brawler
depends_on: [T-0346, T-0347]
claims: [card:Redlined Brawler]
cards: [Redlined Brawler]
requirements: [FR-TRN-003, FR-SET-004, FR-TGT-001, FR-MOD-001, FR-TRG-005, FR-ZON-002, FR-ZON-004]
---

## Goal
*Redlined Brawler* (Soulless unit, Specialist, R6 T0, 7/6, deploys to Reserves only, one copy in `data/decks/soulless-starter.txt`): *"When this unit deploys, you may discard 2 cards. If you do, move this unit to the Main Theater."* It only combines shapes that are `done`: an optional `HookDeploy` trigger (`SVY-R9`), whose first step is a discard X of 2 cards from its controller's own hand and whose second step moves its source to the Main Theater with `IfDone` (`SVY-R14`). T-0346 made that discard X all or nothing on resolution and not asked, nor placed, with fewer than 2 cards in hand (`SVY-R63`, `couldDoNothing`'s `discardXShort`); T-0347 made a timed-out or invalid hand choice for it discard nothing. It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/units-and-structures-soulless.csv` line 29): Soulless unit, subtype Specialist; Requisition 6, Tactics 0; deployment zones `RESERVES`; power 7, Health 6; yields R1 T2.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 185: G13, `SVY-R63`), §3 G13 (line 67), §1 R63 (line 97), §2 wave C row (line 37).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 24 (`SVY-R63` summary); line 122 (`SVY-R9`: a *"you may"* trigger is asked as it is placed); `FR-TGT-001` line 423 (*"You May X. If You Do, Y"*, `SVY-R14`: X is an untargeted selection carried out on resolution, not a cost; Y applies only if X was carried out; X not answered in time is not carried out; *Blind Defile*'s reading, `SVY-R49`: if Y's asset has left, X is still carried out and Y does nothing; its last three sentences, `SVY-R63`); `FR-MOD-001` (line 448 on: §1 the Single-Option Fast-Path, a choice from your own hand of exactly N is not asked; §6 line 462, an optional trigger's timeout declines it; §7 line 470, `SVY-R48` and its last sentence, `SVY-R63`); `FR-TRG-005` (line 497: X is not a cost); `FR-ZON-002` (line 271 on: a unit moves between Reserves and the Main Theater by effect); `FR-ZON-004` (line 278 on: a move between battlefield zones keeps readiness and state; an asset that left the battlefield is no longer the one the ability names); `FR-TRN-003` (line 393 on: deployment zones and costs); `FR-SET-004` (line 201: a unit deploys Readied).
- Board directives: none due here (#181 is Deliverable 6a's; #182 the *Dread Manifestation* task's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'; #198 is asked before the *Cathedral of Self* task). #187, which built this card's shapes, is applied and archived.
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` bdbb2964: `discardX` ([effects.go:352](../../../pkg/engine/effects.go)) and `stepDiscard` (effects.go:362 on); `couldDoNothing` and `discardXShort` ([placement.go:285-334](../../../pkg/engine/placement.go)), read for an optional trigger at [trigger.go:286](../../../pkg/engine/trigger.go); `handPick` and `Decision.NoneOnTimeout` (T-0347; `zones.go`, `choice.go`); `stepMoveZone` (`effects.go`). Existing cards with the same parts: *Echoing Nightmare* (`concordia.go`: a `HookDeploy` trigger whose `IfDone` step moves its source to the Main Theater), *Infested Apostle* (`animus.go`: an optional deploy trigger of the *"you may X. If you do, Y"* form) and *Dolus Refiner* (`soulless.go`: a mandatory discard of 2, no X). Existing tests of the generic rules: `discard_x_test.go` (T-0346, T-0347).

### Definition (the engineer adds it to `soullessDefs`, between *Mobile Armory* and *Visionary's Eye*)
- `"Redlined Brawler"`, `Text`: `[]string{"When this unit deploys, you may discard 2 cards. If you do, move this unit to the Main Theater."}`.
- `Triggers`: one, with
  - `Hook`: `ability.HookDeploy`, `Optional`: `true`.
  - `Effect.Steps`: two, no `Targets`:
    1. `{Op: ability.OpDiscard, Amount: ability.Value{N: 2}}` (its controller's own hand; `Subject` left zero).
    2. `{Op: ability.OpMoveZone, To: ability.ZoneMainTheater, Subject: ability.SubjectSelf, IfDone: true}`.

A lead probe with this definition on the run branch at bdbb2964, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` (exit 0). A throwaway probe test, also removed, deployed the real card and saw every outcome the tests below expect, the gone-source case included.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_soulless_brawler_test.go` (one file per Soulless card), from the CSV text, loading the real card (`s.card("Redlined Brawler")`), in the style of `cards_soulless_conscript_test.go`, `cards_concordia_nightmare_test.go` and `discard_x_test.go`. Player 0 deploys the Brawler from hand to Reserves with R6 T0 (`s.deployPaid(0, c, ZoneReserves, 6, 0)`) and is the active player. The hand a case names is set with `s.handOf(0, n)` before the Brawler is given, so it doesn't count the Brawler, which has left the hand when its trigger is placed. Reuse the existing test helpers (`s.handOf`, `s.givePaid`, `s.deployPaid`, `s.card`, `s.reject`, `s.script`, `s.asked`, `s.alive`, `yes`, `kindsOf`, `assetOf`, `inHand`, `inDiscardPile`, `discardNames`, `placedOrder`, `eventsOfKind`, `effectEvents`, `recorder`, `stormKill`). The Main Theater is `s.g.Theater`.

- `TestCard_RedlinedBrawler_DeploysToReservesAsSevenSix` (`FR-TRN-003`, `FR-SET-004`): with an empty hand besides the Brawler, deployed with R6 T0 to Reserves, it is a 7/6 unit in player 0's Reserves, Readied, and the pool is empty. A deploy to the Main Theater is rejected and the card stays in hand.
- `TestCard_RedlinedBrawler_DiscardsTwoAndMovesToTheMainTheater` (`SVY-R14`, `SVY-R63`, `SVY-R9`, `FR-MOD-001` §1, `FR-ZON-002`, `FR-ZON-004`): a hand of exactly 2 other cards; player 0 accepts. Player 0 was asked exactly one decision, a `DecideOptional` (the hand of exactly 2 is picked without asking, §1). Both cards are in player 0's discard pile and the hand is empty. The Brawler is the same asset, in the Main Theater and not in Reserves, still Readied. In the log, both `EventDiscard` events come before the one `EventMove`, which names the Brawler. Player 0 also has another Readied unit in Reserves (a vanilla `unit`, put there before the deploy) and one in the Main Theater: both stay where they are, and the one `EventMove` is the Brawler's (*"move this unit"* moves only its source).
- `TestCard_RedlinedBrawler_ChoosesWhichTwoToDiscard` (`SVY-R63`, `FR-MOD-001` §1): a hand of 3 cards; player 0 accepts, then picks the first and third. The decisions are a `DecideOptional` then a `DecideHand` with `Min` 2 and `Max` 2. Those two cards are discarded, the second stays in hand, and the Brawler is in the Main Theater.
- `TestCard_RedlinedBrawler_NotAskedWithFewerThanTwoCards` (`SVY-R63`, `SVY-R48`, `FR-MOD-001` §7): (a) a hand of 1 card; (b) an empty hand. Player 0 is asked nothing, no trigger from the Brawler is placed (`placedOrder` with `len == 0`), the hand is unchanged, the discard pile is empty, and the Brawler stays in Reserves.
- `TestCard_RedlinedBrawler_DecliningKeepsItInReserves` (`SVY-R9`, `FR-MOD-001` §6): a hand of 2 cards; (a) player 0 declines (an answer with no picks); (b) the *"you may"* times out. Nothing is discarded, both cards stay in hand, no `EventMove` is logged, and the Brawler stays in Reserves.
- `TestCard_RedlinedBrawler_HandChoiceTimeoutDiscardsNothing` (`SVY-R14`, `SVY-R63`, `FR-MOD-001` §6): a hand of 3 cards; player 0 accepts, and the hand decision times out. All three cards stay in hand, the discard pile is empty, and the Brawler stays in Reserves.
- `TestCard_RedlinedBrawler_TooFewCardsOnResolutionDiscardsNothing` (`SVY-R63`): a hand of 2 cards; player 0 accepts. A `recorder` whose `onEvent`, on the `EventPlace` whose `Source` is the Brawler's asset ID, takes one card out of player 0's hand into the discard pile (the test's own setup, standing in for an effect that resolves above the trigger). On resolution the remaining card stays in hand, nothing else is discarded (the discard pile holds only the card the setup moved), no `EventMove` is logged, and the Brawler stays in Reserves.
- `TestCard_RedlinedBrawler_GoneBrawlerStillDiscards` (`SVY-R14`, `SVY-R49`, `FR-ZON-004`, `FR-TRG-005`): a hand of 2 cards; player 0 accepts. A `recorder` whose `onEvent` calls `stormKill` on the Brawler on the `EventPlace` whose `Source` is its asset ID. On resolution both hand cards are still discarded (X does not need its source, and was carried out), and nothing moves: no `EventMove` is logged and the Brawler is not on the battlefield (Y does nothing, as *Blind Defile*'s gone attacker in line 423).
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/soulless.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0351)` commit only): `pkg/engine/cards_soulless_brawler_test.go` (new)

## Done When
- [x] The tests above are committed as `test(T-0351): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_RedlinedBrawler`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 12's session): Written in full against `autoloop/m3-wave-c` bdbb2964, where every wave C shape (G9 to G14) is `done`, in the order the last row gave. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185 (4), #188 and #189 name other tasks; #198 is asked before the *Cathedral of Self* task), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2)), no pile round trip (#183 (2): the card only puts cards into a pile), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan* (#197, #199), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (the optional `HookDeploy` trigger, T-0346's discard X with its placement check, T-0347's timeout, `OpMoveZone` on `SubjectSelf` with `IfDone` as *Echoing Nightmare* has it), so no kernel change and no duplicate. Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` all exit 0. Status `tests` on `m3/autoloop-wave-c/T-0351-redlined-brawler`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote `pkg/engine/cards_soulless_brawler_test.go`: TestCard_RedlinedBrawler_DeploysToReservesAsSevenSix, _DiscardsTwoAndMovesToTheMainTheater, _ChoosesWhichTwoToDiscard, _NotAskedWithFewerThanTwoCards (1 card, empty hand), _DecliningKeepsItInReserves (decline, timeout), _HandChoiceTimeoutDiscardsNothing, _TooFewCardsOnResolutionDiscardsNothing, _GoneBrawlerStillDiscards. Helpers requested: none (reused existing ones; file-local helpers rbStays, rbHandKept, rbOnPlace). Cases left out: none. `go vet ./pkg/engine` clean, gofmt clean, `cardtown lint rules` passes; all 8 tests fail now with "needs rules the kernel does not implement yet", as expected before the definition. Status `tests-review`.
- 2026-12-01 lead-architect (D4): tests returned (round 1), status `tests`. 0d2a18ad adds the eight tests under Tests; each checks what the text it cites says, and all eight pass with the lead's probe Definition, and fail before it. Four of five lead mutants are caught (no `IfDone` fails 4, not `Optional` 4, a discard of 1 5, `To: ZoneReserves` 2). Notes:
  1. A mutant moving every allied unit (`Subject: SubjectAll` with an allied-unit `Filter`) in place of `SubjectSelf` passes all eight, because no test has another allied unit on the battlefield. In `TestCard_RedlinedBrawler_DiscardsTwoAndMovesToTheMainTheater`, give player 0 another Readied unit in Reserves and one in the Main Theater before the deploy, and check that both stay where they are and that the one `EventMove` is the Brawler's (the Tests line above now says so). Change nothing else.
- 2026-12-01 rules-test-author (round 2): Note 1 fixed. `TestCard_RedlinedBrawler_DiscardsTwoAndMovesToTheMainTheater` now puts another Readied vanilla unit in player 0's Reserves and one in the Main Theater before the deploy, and checks both stay in their zones, Readied (the one `EventMove` check is unchanged). Nothing else changed. `go vet`, gofmt and `cardtown lint rules` clean; all 8 tests still fail before the definition. Helpers requested: none. Status `tests-review`.
- 2026-12-01 lead-architect (D4): tests approved (round 2), status `ready`, tier `flash`. 9cf2905a changes only `TestCard_RedlinedBrawler_DiscardsTwoAndMovesToTheMainTheater`, as note 1 asked: another Readied allied unit in Reserves and one in the Main Theater stay where they are. The round 1 mutant moving every allied unit now fails it, and all eight tests pass with the lead's probe Definition and fail before it. Each test checks what the text it cites says: `SVY-R9` (asked on placement; declined or timed out, nothing happens), `SVY-R14` (X on resolution, Y only if X was done, X not answered in time not done), `SVY-R63` (all or nothing on resolution, not asked or placed with fewer than 2 cards), `SVY-R49` with `FR-ZON-004` (a gone Brawler: X still done, Y does nothing), `FR-MOD-001` §1 (a hand of exactly 2 isn't asked) and `FR-TRN-003`, `FR-SET-004` (R6 T0, Reserves only, Readied).

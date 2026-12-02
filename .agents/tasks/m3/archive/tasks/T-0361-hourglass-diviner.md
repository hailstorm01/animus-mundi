---
id: T-0361
title: "Hourglass Diviner: when it deploys, look at the top 2, one into your hand and the other on the bottom (SVY-R41, SVY-R60; wave D card, flash)"
kind: card
tier: flash
wave: D
status: done
branch: m3/autoloop-wave-d/T-0361-hourglass-diviner
depends_on: [T-0359]
claims: [card:Hourglass Diviner]
cards: [Hourglass Diviner]
requirements: [FR-MOD-001, FR-TRN-003]
---

## Goal
*Hourglass Diviner* (Concordia unit, Sands, Mage, R2 T0, 1/3, Reserves only, yields 1/1, Uncommon, 3 copies in `data/decks/concordia-starter.txt`) executes: *"When this unit deploys, look at the top 2 cards of your deck. Put one into your hand and the other on the bottom of your deck."* It combines shapes that are `done`: a `HookDeploy` trigger (as *Hurricane Outrigger*) whose one step is T-0359's look (`Step.Look`) with the parts *into your hand* (exactly one, `UpTo` 0) and *bottom of your deck* (the rest). No kernel change. It leaves `cards.NotYetExecutable`, the first of wave D's three cards.

It also applies directive #188 (2), the *Hourglass Diviner* half (`SVY-R60`): with one card left in the deck, it goes into hand, and the look is still asked (`FR-MOD-001` §1: a deck inspection takes no fast path). The *Samsara* half stays with that card's task, and (3) with *Light of the World Soul*'s.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 9): Concordia unit, Sands, Mage, Requisition 2, Tactics 0, Reserves, power 1, Health 3, yields 1/1, Uncommon, `needsRework` `false`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 144: triggered, deploy → look 2: 1 hand, 1 bottom; `SVY-R41`; G15, `SVY-R60`), §3 G15 (line 69), §2 wave D row (line 38), §4 R60 (line 94).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`, v3.33): `FR-MOD-001` §1 (line 452: no fast path when inspecting hidden cards in a deck), §4 (line 455: one prompt partitions the looked cards; line 456, `SVY-R60`: with too few cards the destinations fill in printed order, so with one card left *Hourglass Diviner* puts it into hand), §6 (line 460, `SVY-R41`, `SVY-R42`: a timeout takes the first eligible card for a required pick, so *Hourglass Diviner* puts the top card into hand, and the rest go to the bottom in the order seen, top first); `FR-TRN-003` (line 396: deployment zones and costs).
- Decision record: [ADR 0010](../../../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md) (a look is one `DecideLook` with one option per card and destination, `Decision.Parts`).
- Board directives: #188 is `open: before T-0361`; its part (2)'s *Hourglass Diviner* half is applied here (test 4). No other directive is due, and no waiting trigger fires (see Log).
- Ruling outcome: `docs/design/outcomes/2026-11-24-m3-survey-rulings-r57-r65.md` (`Status: applied: FRD 01 v3.32`).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (deck-card waves).
- The code, at `autoloop/m3-wave-d` 06d19342:
  - `ability.LookPart` and `ability.LookDest` ([ability.go:508-523](../../../../../pkg/engine/ability/ability.go)): `UpTo` 0 is exactly one card when one can go there; the last part takes the rest.
  - `stepLookTop` ([freedeploy.go:75](../../../../../pkg/engine/freedeploy.go)): looks at `min(amount, deck size)` cards and returns without asking when that is 0; one `DecideLook` (`Hidden`, `Min` = `Max` = cards looked at), options card by card from the top, and within a card part by part, labelled `Card <k>, <name>: into your hand` and `Card <k>, <name>: bottom of your deck`; part labels `Into your hand` and `Bottom of your deck`.
  - The definition's shape: *Hurricane Outrigger* (`concordia.go`, a `HookDeploy` trigger) and *Devilhorn Scouting Party* (`pkg/engine/cards/path.go`, an `OpLookTop` with `Look`).
  - Existing tests of the generic shape: `look_parts_test.go` (T-0359: `lpParts`, `lpInHand`, `lpHandOne`, `lpBottom`, `TestFR_MOD_001_LookTooFewCardsFillsPartsInPrintedOrder`), `look_top_test.go` (`ltLooks`, `ltLookEvent`, `ltWantDeck`, `ltOther`, `TestFR_MOD_001_LookTopIsHiddenSoNoFastPath`).
  - Test helpers: `s.card`, `s.onTop`, `s.give`, `s.setPool`, `s.deployPaid`, `s.reject`, `s.script`, `s.asked`, `assetOf`, `inHand`.

### Definition (the engineer adds it to `concordiaDefs`, between *Growing Legion* and *Hurricane Outrigger*)
- `"Hourglass Diviner"`, `Text`: `[]string{"When this unit deploys, look at the top 2 cards of your deck. Put one into your hand and the other on the bottom of your deck."}`.
- `Triggers`: one, `Hook: ability.HookDeploy` (not optional), whose `Effect` has one step: `{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{{To: ability.LookHand}, {To: ability.LookBottom}}}`.

A lead probe with this definition, and the name off `NotYetExecutable`, on the run branch at 06d19342 passed `go tool task check` (every linter `PASS`), `go tool task sim` (P0 61.0% / P1 38.0% / draws 1.0%, unchanged: Animus vs Path has no Concordia card) and `go tool task sim-matrix` (exit 0, both halves `[PASS]`).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_hourglass_test.go` (one file per Concordia card), from the CSV text, loading the real card (`s.card("Hourglass Diviner")`), in the style of `cards_concordia_outrigger_test.go`. Player 0 deploys it to Reserves with pool R2 T0 and is the active player. Unless a test says otherwise, player 0's deck is set to exactly the cards listed (`s.g.Players[0].Deck = nil`, then `s.onTop(0, …)`, the first listed on top), synthetic cards that do nothing (`ltOther`). Script player 0's answer before deploying. Check where each looked card ends (`lpInHand`, `ltWantDeck`), not only the hand size. Each test names its `// Covers:` line.

1. `TestCard_HourglassDiviner_DeploysToReservesAsOneThree` (`FR-TRN-003`): with a deck of two cards and a scripted timeout, `s.deployPaid(0, c, ZoneReserves, 2, 0)` puts a Readied 1/3 unit in player 0's Reserves, and the pool is empty. With fresh scenes, deploying it to the Main Theater with R2 is rejected, and deploying it to Reserves with R1 is rejected; in both the card stays in hand.
2. `TestCard_HourglassDiviner_PutsTheChosenCardIntoHand` (`FR-MOD-001` §4, ADR 0010): deck A, B, C. Player 0 is asked exactly one `DecideLook` (`ltLooks`): `Hidden`, `Min` = `Max` = 2, `Parts` `[{Into your hand 1 1} {Bottom of your deck 1 1}]` (`lpParts`), and exactly the options `Card 1, A: into your hand` (part 0), `Card 1, A: bottom of your deck` (part 1), `Card 2, B: into your hand` (part 0), `Card 2, B: bottom of your deck` (part 1), in that order. C is not offered. Cases: (a) B into hand, A on the bottom (picks 1, 2): B is in player 0's hand, A is not, and the deck is C, A; (b) A into hand, B on the bottom (picks 0, 3): A is in hand, B is not, and the deck is C, B. In each, the Diviner is on the battlefield and player 1's deck is unchanged (the look is its controller's).
3. `TestCard_HourglassDiviner_TimeoutPutsTheTopCardIntoHand` (`SVY-R41`, `SVY-R42`): deck A, B, C, and a timeout: A is in hand, and the deck is C, B.
4. `TestCard_HourglassDiviner_OneCardLeftGoesIntoHand` (#188 (2), `SVY-R60`, `FR-MOD-001` §1): deck A only. The one `DecideLook` has `Parts` `[{Into your hand 1 1} {Bottom of your deck 0 0}]` and exactly one option, `Card 1, A: into your hand`. Cases: (a) answered (picks 0): its decision record (`ltLookEvent`) has `How` `answer`, not a fast path, because a deck inspection is hidden; A is in hand and the deck is empty; (b) a timeout: A is in hand and the deck is empty.
5. `TestCard_HourglassDiviner_EmptyDeckAsksNothing` (`FR-MOD-001` §4): player 0's deck is empty. The Diviner deploys to Reserves, player 0 is asked no `DecideLook`, nothing is added to the hand (only the Diviner left it), and the deck is still empty.

- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`, and T-0359's `look_parts_test.go` tests.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0361)` commit only): `pkg/engine/cards_concordia_hourglass_test.go` (new)

## Done When
- [x] The tests above are committed as `test(T-0361): …`, and the card tests fail before the implementation (the card is not executable yet)
- [x] The card tests pass: `go test ./pkg/engine -run TestCard_HourglassDiviner`
- [x] `go test ./pkg/cardcheck` passes with the name removed
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)
- [x] The card loads with no unsupported lines

## Log
- 2026-12-02 lead-architect (wave D run, session 4): Split off T-0359 (D2.4): the shape's three files and its two reference updates leave no room for the card's two. Holds #188 (2)'s *Hourglass Diviner* half.
- 2026-12-02 lead-architect (wave D run, session 5): Written against `autoloop/m3-wave-d` at 06d19342. Directives first (D2.0): #188 is `open: before T-0361`, and its part (2)'s *Hourglass Diviner* half is test 4 here. `main` had no commits to sync. No waiting trigger has fired (#6, #7 (mode `serial`), #15 (2) (a deploy hook, not a draw or end-of-turn one), #71, #91 (2), #106, #142, #183 (2) (the look moves cards out of the deck, not out of a discard pile and back), #184 (no `needsRework` `true` row), #197, #199, #200 (2)). No shape is added (a card task, D2.2), and no existing equivalent is kept (D2.3): the definition reuses T-0359's look. Probe as above. Status `tests`.
- 2026-12-02 rules-test-author: Wrote `pkg/engine/cards_concordia_hourglass_test.go`: `TestCard_HourglassDiviner_DeploysToReservesAsOneThree`, `_PutsTheChosenCardIntoHand` (subtests BIntoHand, AIntoHand), `_TimeoutPutsTheTopCardIntoHand`, `_OneCardLeftGoesIntoHand` (Answered, TimedOut; applies #188 (2) Hourglass Diviner half), `_EmptyDeckAsksNothing`. Local helper `hdDeploy` lives in the test file. Helpers requested: none. Cases left out: none. `go vet` clean, `cardtown lint rules` PASS; the card tests fail now with "needs rules the kernel does not implement yet". Status `tests-review`.
- 2026-12-02 lead-architect (D4, tests round 1): `tests`. The lead ran the tests against the probe definition (Definition above, name off `NotYetExecutable`) in a scratch worktree of 01c8cd07: tests 1 to 4 pass, test 5 fails. Notes:
  1. `TestCard_HourglassDiviner_EmptyDeckAsksNothing` asserts `len(s.g.Players[0].Hand) == 0`, but `newScene` deals player 0 a hand (6 cards remain after the Diviner leaves it), so the test fails against a correct implementation. Compare with the hand as it was: record the hand size after `s.give` and before the deploy (or `len(Hand)` before `hdDeploy`'s deploy, minus the Diviner), and assert it changed by exactly −1, or that the hand holds exactly the cards it held before the Diviner was given. Keep the other three checks. The test must still fail before the implementation (it does: the deploy is rejected).
  No other change: tests 1 to 4 match the task and FRD 01 (`FR-MOD-001` §1, §4, §6; `SVY-R41`, `SVY-R42`, `SVY-R60`).
- 2026-12-02 rules-test-author (round 1): Fixed note 1: `TestCard_HourglassDiviner_EmptyDeckAsksNothing` now records the hand size after `s.card` (Diviner included) and asserts it is exactly one less after the deploy, instead of asserting an empty hand. It does not use `hdDeploy` any more (inline scene). No other change; helpers requested: none. gofmt, `go vet` and `cardtown lint rules` clean; the test still fails before the implementation (deploy rejected). Status `tests-review`.
- 2026-12-02 lead-architect (D4, tests round 2): `tests`. Against the probe definition at 5ffc08c7, tests 1 to 4 pass and test 5 still fails: `nothing is added to the hand (only the Diviner left it): 6 cards, want 5`. Note:
  1. `s.card` only loads the card (`scenario_test.go:194`); it does not put it into hand. `deployPaid` gives it (`givePaid`) and then deploys it, so `before`, taken after `s.card`, does not include the Diviner, and the hand after the deploy is `before`, not `before-1`. Assert `len(Hand) == before`, and fix the comment (`// the Diviner is not in hand yet: deployPaid gives it, and the deploy takes it out again`). Then run the five tests against the Definition in this task (in a scratch worktree, discarded afterwards, as the lead did) and confirm they all pass with it, and that each fails without it.
- 2026-12-02 rules-test-author (round 2): Fixed note 1: `TestCard_HourglassDiviner_EmptyDeckAsksNothing` now asserts `len(Hand) == before` with the comment the note gave (`s.card` does not put the card into hand; `deployPaid` gives it and the deploy takes it out again). Checked in a scratch worktree with the Definition applied (uncommitted, discarded): all five tests pass (test 2 and 4 with their subtests); without it, all five fail with the deploy rejected ("needs rules the kernel does not implement yet"). gofmt clean. No non-test file committed. Helpers requested: none. Status `tests-review`.
- 2026-12-02 lead-architect (D4, tests round 3): `ready`. The five tests match the task and FRD 01 (`FR-MOD-001` §1, §4, §6; `FR-TRN-003`; `SVY-R41`, `SVY-R42`, `SVY-R60`; #188 (2)'s *Hourglass Diviner* half is test 4). The branch changes only the test file and this task file. Engineer: add the Definition above and remove the name from `NotYetExecutable`; nothing else.
- 2026-12-02 kernel-engineer: Added `"Hourglass Diviner"` to `concordiaDefs` in `pkg/engine/cards/concordia.go` (between *Growing Legion* and *Hurricane Outrigger*) and removed `"Hourglass Diviner"` from `cards.NotYetExecutable` in `pkg/engine/cards/cards.go` (`bab93b80`). Reused `ability.HookDeploy` (as on *Hurricane Outrigger* in `concordia.go`) and T-0359's partitioned look (`ability.OpLookTop` with `Step.Look` parts `{To: ability.LookHand}` and `{To: ability.LookBottom}`, resolved by `stepLookTop` in `pkg/engine/freedeploy.go`); no kernel changes and no helpers added to `scenario_test.go`. Confirmed the five card tests failed before the implementation, then ran: `go test -v ./pkg/engine -run TestCard_HourglassDiviner` (PASS, all 5 tests and subtests), `go test -v ./pkg/cardcheck` (PASS, including `TestCards_Executable`, `TestDefs_MatchRulesText` and `TestDecks_StarterDecksValidate`), `go tool task check` (PASS: gofmt, `go vet`, all tests, `cardtown lint --all`), `go tool task sim` (PASS: P0 61.0% / P1 38.0% / draws 1.0%), and `go tool task sim-matrix` (PASS, exit 0 on all 24 starter runs and all 24 stress runs). Nothing unusual to flag for review. Status `review`.
- 2026-12-02 lead-architect (D5, code round 1): approved, merged into `autoloop/m3-wave-d` as 316e74a6. Scope: only `concordia.go` and `cards.go` changed after the test commits, and the definition matches the lead's probe line for line. Fences: no card name in engine code, no new shape. Reuse: the look is T-0359's. Gates re-run by the lead in a scratch worktree of 5cb78451: `go tool task check` exit 0 (every linter `PASS`), `go tool task sim` P0 61.0% / P1 38.0% / draws 1.0% (unchanged), no monitor violation, `go tool task sim-matrix` exit 0 (both halves `[PASS]`). Directive #188 (2)'s *Hourglass Diviner* half applied (test 4); its *Samsara* half and (3) stay with those cards' tasks. Status `done`.

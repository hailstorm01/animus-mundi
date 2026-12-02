---
id: T-0358
title: "A look is one partitioned DecideLook: Decision.Parts, one option per card and destination, its timeout and random answers; Devilhorn Scouting Party moves to it (wave D shape G15, ADR 0010, sonnet)"
kind: shape
tier: sonnet
wave: D
status: review
branch: m3/autoloop-wave-d/T-0358-partitioned-look
depends_on: []
claims: [shape:Decision.Parts (a partitioned decision, ADR 0010; Part, Option.Part, the partition rule in Decision.Valid), shape:partitionPicks (the FR-MOD-001 §6 fallback of a partition, SVY-R41, SVY-R42, SVY-R43), shape:randomPartition (RandomChooser's answer to a partition), shape:stepLookTop builds one partition (deploy for free, bottom of your deck)]
cards: []
requirements: [FR-MOD-001, FR-TRN-003a]
---

## Goal
A look at the top cards is one `DecideLook` that partitions the looked cards into destinations, with one option per card and destination ([ADR 0010](../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md)), in place of one option per whole outcome. `Decision` gains `Parts`, `Option` gains `Part`, and `Decision.Valid` checks a partition answer: one option per card, each part within its limits. A timeout fills each part's Min from the top in printed order and puts the rest in the last part in the order seen (`SVY-R41`, `SVY-R42`, `SVY-R43`). `RandomChooser` draws a valid partition. `stepLookTop` builds the decision with two parts, *Deploy for free* and *Bottom of your deck*, so *Devilhorn Scouting Party* (the one look today) moves to it, and the whole-outcome listing is deleted (ADR 0007). The behavior of the look doesn't change: only how its answer is asked.

Not this task:
- The hand and discard destinations, the printed-order limits with too few cards (`SVY-R60`, directive #188 (1)) and *Hourglass Diviner*: T-0359, queued in this commit.
- `cardtown play`'s hint for a partition answer: T-0360, queued in this commit. Until it lands, `cardtown play` lists a partition's options and takes them with its existing multi-pick prompt (`Choose 3-3 options`), which `Decision.Valid` checks.
- *Samsara, Living Tempest* (its gate on the discarded card) and *Light of the World Soul* (`SVY-R61`): their own tasks, wave D (run file header).

## Inputs
- ADR 0010 (this commit): the form, the timeout and the random answer. ADR 0003: the `Chooser` contract, `Decision.Valid` as the one answer rule.
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-MOD-001` §1 (line 450: a deck inspection has no fast path), §4 (line 455: one prompt assigns the inspected cards to their destinations, the bottom in the chosen order, and the zone of each free deploy, `SVY-R43`), §6 (line 460: `SVY-R41`, `SVY-R42`; line 462: `SVY-R43`); `FR-TRN-003a` (line 401: a free deploy enters a printed Deployment Zone).
- Card text, `data/cards/maneuvers-path.csv`: *Devilhorn Scouting Party*, *"Look at the top 3 cards of your deck. You may deploy a unit card with Requisition cost 3 or less from among them for free. Put the rest on the bottom of your deck in any order. Then, Scratch 1."*
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G15 (line 69), §2 row D (line 38).
- The code, at `autoloop/m3-wave-d` (this task's base):
  - [choice.go](../../../pkg/engine/choice.go): `DecideLook` (line 23), `Option` (line 31), `Decision` (line 37), `Decision.Valid` (line 68), `fallbackPicks` (line 158; `DecideLook` takes the first listed today), `RandomChooser` (line 266).
  - [freedeploy.go](../../../pkg/engine/freedeploy.go): `stepLookTop` (line 81) and the whole-outcome helpers `lookOutcome`, `combinations`, `permutations`, `zoneAssignments` and `lookLabel` (nothing else uses them: `git grep` finds no other caller); `freeDeployZones` (Reserves listed first) and `deployCard` stay.
  - `putCard(inst, ZoneDeck, true)` puts a card on the bottom, so cards put in turn keep the first highest.
  - `doc.go` line 39 (the `DecideLook` mention).
  - Tests that pin the whole-outcome form: every test in `look_top_test.go` (T-0222) and `cards_path_scouting_party_test.go` (T-0223) picks or counts whole outcomes. `decision_source_trigger_test.go:116` counts one `DecideLook`, which still holds. `cmd/cardtown/play_distinct_test.go` builds its own `DecideLook` with `Max` 1, which still holds. `pkg/eventlog/replay_test.go:594` checks only `Hidden`, which still holds.
- *Devilhorn Scouting Party* is in the Path starter deck, and `RandomChooser` draws its answers differently, so the starter and stress sim results change once: `sim-compare` is not a gate of this task.

## Shape
- `pkg/engine/choice.go`:
  - A new type after `Option`:
    ```go
    // Part is one destination of a partitioned decision (Decision.Parts,
    // ADR 0010): the label a client shows, and how many cards it takes.
    type Part struct {
    	Label    string
    	Min, Max int
    }
    ```
  - `Option` gains `Part int // in a partition (Decision.Parts), the index of the part this option puts its card (Ref) into`.
  - `Decision` gains `Parts []Part`, commented: *"non-empty makes d a partition (ADR 0010): the destinations in printed order, the last taking the rest. Every option names a card (Ref) and a part (Part). A valid answer picks one option per card, each part takes Min to Max cards, and the order of the picks within a part is the order the cards go there (on the bottom of a deck, the first named ends highest)."*
  - `Valid`, after its existing checks: for a partition, no two picks name the same card (`Ref`), the picks name every card that has an option (so `len(picks)` equals the number of distinct `Ref`s), and each part's count of picks is within its `Min` and `Max`. Its doc comment says so.
  - `fallbackPicks`: after the `NoneOnTimeout` check, a partition returns `partitionPicks(d)` whatever its kind.
  - A new `partitionPicks(d Decision) []int`: the cards in look order are the `Ref`s in order of first appearance in `Options`. Each part but the last, in printed order, takes its `Min` cards not yet taken that have an option in it, top first, each with its first option in that part; then the last part takes every card left, in look order, each with its first option there. The picks are grouped by part in printed order. It draws nothing from `g.rng` (no receiver needed).
  - `RandomChooser`: after the `satisfiable` check, a partition returns `randomPartition(r, d)`.
  - A new `randomPartition(r *rand.Rand, d Decision) []int`: each part but the last, in printed order, takes a count drawn uniformly from its `Min` to `min(Max, the cards left that have an option in it)` of those cards, chosen at random, each with one of its options in that part chosen at random; the last part takes every card left, in a random order, each with a random one of its options there. If the result is not `d.Valid`, it returns `partitionPicks(d)`. It draws only from `r`.
  - `DecideLook`'s comment: *"a look at the top cards of your own deck (FR-MOD-001 §4): a partition (Decision.Parts, ADR 0010), one option per card and destination; a deck inspection, so no fast path; the fallback is partitionPicks (SVY-R41, SVY-R42, SVY-R43)"*.
- `pkg/engine/freedeploy.go`, `stepLookTop`:
  - The eligible cards stay as today (`cardMeets` on `st.Filter` and a free deploy zone). The deploy limits are `0` to `min(st.UpTo, eligible)` when `st.UpTo > 0`, else both `min(1, eligible)`.
  - `Parts` is `{Label: "Deploy for free", Min: lo, Max: hi}`, then `{Label: "Bottom of your deck", Min: n - hi, Max: n - lo}`, where `n` is the number of cards looked at. The deploy part is listed even when no card may be deployed (`Min` and `Max` 0, no option).
  - Options, in look order, card by card: an eligible card has one option per `freeDeployZones` zone (Reserves first), labelled `Card <k>, <name>: deploy to <zone>`, then every card has `Card <k>, <name>: bottom of your deck`, where `k` is its 1-based position from the top and `<zone>` is `Zone.String()` (`Reserves`, `Main Theater`). `Ref` is the card's instance ID, `Part` 0 for a deploy and 1 for the bottom. The kernel keeps each option's zone beside the list.
  - The decision is `Decision{Player: ctl, Kind: DecideLook, Prompt: "Look at the top <n> cards of your deck", Options, Min: n, Max: n, Hidden: true, Parts}`, asked through `g.choose`.
  - Carrying it out: take every looked card from the deck, then, part by part in printed order, the picks of that part in answer order: a deploy through `deployCard` into its option's zone, a bottom card through `putCard(inst, ZoneDeck, true)`. It returns how many cards it deployed. Its doc comment says this and cites ADR 0010.
  - Delete `lookOutcome`, `combinations`, `permutations`, `zoneAssignments` and `lookLabel`.
- `pkg/engine/doc.go` line 39: *"… and a look at the top cards of your own deck, one partition of the looked cards into their destinations (DecideLook, Decision.Parts, ADR 0010; SVY-R41–SVY-R43)."*
- No card definition, `ability` type or other client changes.

## Tests
New tests go in `pkg/engine/partition_test.go` (tests 1 to 3) and `pkg/engine/look_top_test.go` (tests 4 to 6). Each names its `// Covers:` line. The existing tests listed after them are authorized edits, in the `test(T-0358)` commit.

Tests 1 to 3 use one synthetic decision **D** (kind `DecideLook`, player 0, `Hidden`, `Min` = `Max` = 3) over three cards with `Ref`s 1, 2, 3 and parts 0 *First* {Min 1, Max 1}, 1 *Second* {Min 0, Max 1}, 2 *Rest* {Min 1, Max 2}. Its options, in this order: 0 = card 1 to First; 1 = card 1 to Second; 2 = card 1 to Rest; 3 = card 2 to First (a first zone); 4 = card 2 to First (a second zone); 5 = card 2 to Rest; 6 = card 3 to Second; 7 = card 3 to Rest.

1. `TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard` (`// Covers: FR-MOD-001`): a table on `D.Valid`. Valid: `[0 5 7]`; `[3 6 2]`; `[4 7 2]`; `[7 0 5]` (any order). Invalid: `[3 4 7]` (card 2 twice, card 1 missing); `[1 5 7]` (First under its Min); `[0 3 7]` (First over its Max); `[0 0 7]` (a repeated index); `[0 5]` (too few picks); `[0 5 8]` (an index out of range).
2. `TestFR_MOD_001_PartitionTimeoutFillsPartsInPrintedOrder` (`// Covers: SVY-R41, SVY-R42, SVY-R43`): through `g.choose` with seat 0 timing out. (a) `D` gives `[0 5 7]`: First takes the top card, Second (optional) takes none, Rest takes cards 2 and 3 in the order seen. (b) A decision **E** whose top card has no option in First: cards 1, 2, 3, parts *First* {1, 1} and *Rest* {2, 2}, options 0 = card 1 to Rest; 1 = card 2 to First (Reserves); 2 = card 2 to First (Main Theater); 3 = card 2 to Rest; 4 = card 3 to First; 5 = card 3 to Rest. A timeout gives `[1 0 5]`: card 2's first option, then cards 1 and 3 in the order seen. (c) An invalid answer to `D` (`[3 4 7]`) gets the same `[0 5 7]`, and the decision is recorded with `How` `invalid`.
3. `TestRandomChooser_PartitionAnswersAreValid` (`// Covers: FR-MOD-001`): for seeds 1 to 300, `RandomChooser(seed)(nil, x)` answers `D` and a look-of-seven decision **L** validly (`x.Valid`), and the same seed gives the same answer twice. **L**: cards 1 to 7, parts *Deploy* {0, 2}, *Hand* {0, 1}, *Rest* {4, 7}; cards 1, 3, 5 and 6 have two Deploy options each (two zones), every card has one Hand option and one Rest option, listed card by card. Over the 300 seeds on L, some answer deploys 2 cards, some deploys none, and some puts a card in Hand (it isn't stuck on one form).
4. `TestFR_MOD_001_LookTopOneOptionPerCardAndDestination` (`// Covers: FR-MOD-001, SVY-R43`): the deck is A (`ltOther`), B (`ltEligible`, both zones), C (`ltEligible` with `DeployZones` set to Reserves only), D; a look at 3 with `UpTo` 1, answered with a timeout. The one `DecideLook` has `Min` = `Max` = 3, `Hidden`, `Parts` exactly `[{Deploy for free 0 1} {Bottom of your deck 2 3}]`, and exactly these option labels in this order: `Card 1, A: bottom of your deck`; `Card 2, B: deploy to Reserves`; `Card 2, B: deploy to Main Theater`; `Card 2, B: bottom of your deck`; `Card 3, C: deploy to Reserves`; `Card 3, C: bottom of your deck`, with `Ref` the card's instance ID and `Part` 1, 0, 0, 1, 0, 1.
5. `TestFR_MOD_001_LookTopCopiesAreDistinctOptions` (`// Covers: FR-MOD-001`): the deck is three `ltEligible("Twin")` copies and a fourth card; the answer deploys the **second** copy (`Card 2, Twin: deploy to Reserves`) and puts copies 3 then 1 on the bottom. The second copy's instance is an asset in Reserves, the first and third are not, and the deck is 4th, 3rd, 1st.
6. `TestFR_MOD_001_LookTopInvalidAnswerFallsBack` (`// Covers: FR-MOD-001, SVY-R41, SVY-R42`): deck A, B, C, D all `ltEligible`, a look at 3 with `UpTo` 1, answered by deploying A and B to Reserves and C on the bottom (two deploys, over the limit). The decision is recorded with `How` `invalid`, no looked card is deployed, and the bottom is A, B, C in the order seen.

Authorized edits to existing tests (in `look_top_test.go`, keep each name, `// Covers:` line and what it checks; only the answers and the option checks change; the option layout is test 4's):
- The file's header comment describes the partition form (ADR 0010) in place of *"Each option is a whole outcome …"*.
- `ltOneLook(t, s, wantOptions)` becomes `ltOneLook(t, s, looked, wantOptions int)`: one `DecideLook` for player 0, `Hidden`, `Min` = `Max` = `looked`, two `Parts` labelled *Deploy for free* and *Bottom of your deck*, and `wantOptions` options. Every caller passes the number of cards looked at. Helpers that answer by option label are allowed.
- `TestFR_MOD_001_LookTopTimeoutDeploysNothingKeepsOrderSeen`: 9 options (3 cards, each with 2 zones and the bottom); the recorded picks are the three bottom options in look order, `[2 5 8]`.
- `TestFR_MOD_001_LookTopKeepsThePlayersBottomOrder`: the answer puts C, A, B on the bottom (`[8 2 5]`); 9 options.
- `TestFR_MOD_001_LookTopZoneChosenInTheSamePrompt`: 5 options; the answer deploys B to the Main Theater and puts C then A on the bottom.
- `TestFR_MOD_001_LookTopOffersOnlyEligibleCards`: 3 options, all bottom (`Part` 1), deploy part `{0, 0}`; the answer puts C, B, A on the bottom.
- `TestFR_MOD_001_LookTopRequiredPickTimesOutToTheFirstEligible`: 7 options, deploy part `{1, 1}`, bottom part `{2, 2}`.
- `TestFR_MOD_001_LookTopShortDeckLooksAtWhatIsThere`, `TwoCards`: 6 options, `Min` = `Max` = 2.
- `TestFR_MOD_001_LookTopIsHiddenSoNoFastPath`: 1 option (the bottom), answered `[0]`.
- `TestFR_TRN_003a_LookTopDeployCountsForIfDone` and `TestFR_TRN_003a_LookTopDeployFiresDeployTriggers`: "deploy none" is `[2 3 4]` and "A (or Triggered) to Reserves" is `[0 3 4]` (A has options 0 to 2, B is 3, C is 4).

Authorized edits in `cards_path_scouting_party_test.go` (keep each name, `// Covers:` line and what it checks):
- The header's `sctLabel` and `sctScript` answer with a list of option labels in test 4's form, each picked in the order given (an empty list is a timeout); a label that no option has is an error, as today.
- `…_DeploysAUnitCostingThreeForFree`: the answer is the Irregulars to Reserves, then the Guerrillas and the Sanction to the bottom; `ltOneLook(t, s, 3, 4)` (the Irregulars print only Reserves).
- `…_OnlyUnitsCostingThreeOrLessAreOffered`: `ltOneLook(t, s, 3, 4)`; the only deploy option is `Card 3, Chainbreaker Sneak: deploy to Main Theater`, every other option is a bottom.
- `…_NothingEligibleStillAsks`: `ltOneLook(t, s, 3, 3)`; every option is a bottom; the answer puts Steel Rain, the Guerrillas, the Sanction on the bottom.
- `…_TimeoutDeploysNothingAndStillScratches`: `ltOneLook(t, s, 3, 5)` (the Irregulars and the Sneak each have one zone; the Guerrillas cost 4).
- `…_ChosenBottomOrderKept`: `ltOneLook(t, s, 3, 3)`; the answer puts the Sanction, Steel Rain, the Guerrillas on the bottom.
- `…_ZoneIsPartOfTheLook`: `ltOneLook(t, s, 3, 5)`; options `Card 1, Twin: deploy to Reserves` and `… deploy to Main Theater` are both there; the answer deploys Twin to the Main Theater, then M1, M2 to the bottom.
- `…_DeployTriggerFires`: the answer deploys the Saboteur to Reserves, then M1, M2 to the bottom.

Authorized edit in `decision_source_trigger_test.go` (added in D4 round 1): `TestDecisionSource_ResolvingLook` (line 115) passes `nil` in place of `""` for `sctScene`'s new `look []string` parameter. Nothing else in it changes.

Before the implementation, the new and edited tests fail to compile only on the missing `Part`, `Decision.Parts` and `Option.Part` names.

## Allowed Files
- `pkg/engine/choice.go`, `pkg/engine/freedeploy.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0358)` commit only): `pkg/engine/partition_test.go` (new), `pkg/engine/look_top_test.go`, `pkg/engine/cards_path_scouting_party_test.go`, `pkg/engine/decision_source_trigger_test.go` (the one call above).

## Done When
- [ ] The tests above are committed as `test(T-0358): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0358)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes (its numbers change, because *Devilhorn Scouting Party*'s random answers draw differently)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-12-02 lead-architect (wave D run, session 3): Wave D's decision record, ADR 0010, is written in this commit: a partitioned look is one `DecideLook` with one option per card and destination. Board directives first (D2.0): #201 to #204 are applied (T-0356, T-0357). #188 was `open: before wave D's decision record`: its part (1), the parts filling in printed order (`SVY-R60`), is in ADR 0010's form (each part's limits set in printed order), and the kernel's limits with too few cards are T-0359's, with (2)'s *Hourglass Diviner* test; (2)'s *Samsara* half and (3) go in those cards' tasks. #188's status says so in this commit. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search with criteria; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*; #200 (2): no heal read from a value). No existing equivalent to keep: the whole-outcome listing is the one look form, and this task replaces it and deletes its helpers. Split off in this commit (D2.4): T-0359 (the hand and discard destinations, `SVY-R60`, *Hourglass Diviner*) and T-0360 (`cardtown play`'s partition hint), both `queued`. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-d/T-0358-partitioned-look`, from `autoloop/m3-wave-d`.
- 2026-12-02 rules-test-author: tests written, status `tests-review`. New in `pkg/engine/partition_test.go`: `TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard`, `TestFR_MOD_001_PartitionTimeoutFillsPartsInPrintedOrder` (subtests TopCardFirst, TopCardHasNoOptionInFirst, InvalidAnswer), `TestRandomChooser_PartitionAnswersAreValid`. New in `look_top_test.go`: `TestFR_MOD_001_LookTopOneOptionPerCardAndDestination`, `TestFR_MOD_001_LookTopCopiesAreDistinctOptions`, `TestFR_MOD_001_LookTopInvalidAnswerFallsBack`. Edited as authorized: `look_top_test.go` (header, `ltOneLook(t, s, looked, wantOptions)`, the listed tests' answers and option counts) and `cards_path_scouting_party_test.go` (`sctDeploy`/`sctBottom` labels, `sctScript` takes a label list, the seven card tests). Helpers requested: none. `go vet` fails only on `Option.Part` (and `Part`, `Decision.Parts`); `cardtown lint rules` passes. Left out: nothing. Note: in the copies test the closing Scratch takes the 4th card, so the deck checked is 3rd, 1st.
- 2026-12-02 lead-architect (D4, round 1): changes to the tests. The lead probed the Shape on top of f35a7da8 (its own `partitionValid`, `partitionPicks`, `randomPartition` and `stepLookTop`). `go vet ./pkg/engine` fails on a test, not on a missing name: `decision_source_trigger_test.go:115` (`TestDecisionSource_ResolvingLook`) still passes `""` to `sctScene`, whose `look` is now `[]string`. The task didn't list that file, the lead's oversight. With that one call changed, the whole `pkg/engine` suite passes on the probe, and these mutants each fail tests: the old first-listed fallback (8 tests), `RandomChooser` answering with the fallback (1), cards put on top instead of the bottom (11), pick order ignored within a part (6), the fallback filling each part's Max (6), a required deploy made optional (1), part limits not checked (2). One mutant survives: `Valid` letting a card be named twice. The only such case, `[3 4 7]`, also puts two cards in First, over its Max, so the limits reject it either way. Notes:
  1. `decision_source_trigger_test.go`: in `TestDecisionSource_ResolvingLook`, pass `nil` in place of `""` to `sctScene` (now listed under Tests and Allowed Files). Nothing else in that file changes.
  2. `TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard`: add the invalid case `[3 5 6]`: card 2 named twice (First and Rest), card 3 in Second, card 1 left out. Every part is within its limits (First 1, Second 1, Rest 1), so only the one-option-per-card rule rejects it. Keep `[3 4 7]`.
  Nothing else changes.
- 2026-12-02 rules-test-author (D4, round 1): both notes done, status `tests-review`. (1) `decision_source_trigger_test.go:115`: `TestDecisionSource_ResolvingLook` passes `nil` in place of `""` to `sctScene`. (2) `TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard`: added the invalid case `[3 5 6]` (card 2 named twice, card 1 left out, every part within its limits); `[3 4 7]` kept. Nothing else changed. Helpers requested: none.
- 2026-12-02 lead-architect (D4, round 2): tests approved. efbd78c9 applies both round 1 notes and nothing else (`git diff 43102994 efbd78c9 -- pkg`). Each test checks what ADR 0010 and the cited rules say: one option per card and destination in look order, Reserves first (`SVY-R43`); a valid answer names each card once with every part within its limits; a timeout fills each part's Min from the top in printed order, takes no optional card (`SVY-R41`) and puts the rest in the order seen (`SVY-R42`); an invalid answer gets the same fallback; random answers are valid, repeatable for a seed, and varied; copies of a card are distinct options; and the existing look and *Devilhorn Scouting Party* tests keep what they check. The whole `pkg/engine` suite passes on the lead's probe of the Shape, and the duplicate-card mutant that survived round 1 now fails `TestFR_MOD_001_PartitionAnswerIsOneOptionPerCard`. Status `ready`, tier `sonnet`.
- 2026-12-02 kernel-engineer: implemented, status `review`. Tests were already committed by rules-test-author (efbd78c9), untouched. `choice.go`: `Part`, `Option.Part`, `Decision.Parts`; `Valid` calls new `validPartition` (one option per Ref, every card named, each part's count within Min/Max); `fallbackPicks` returns new `partitionPicks` for any partition (after `NoneOnTimeout`); `RandomChooser` returns new `randomPartition` (falls back to `partitionPicks` if not valid; draws only from `r`); both share `partitionOrder` (Refs in order of first appearance, option indexes by part). `freedeploy.go`: `stepLookTop` builds the two-part decision (options card by card, deploy zones Reserves first, then bottom), then takes every looked card and carries the picks out part by part; deleted `lookOutcome`, `combinations`, `permutations`, `zoneAssignments`, `lookLabel` (and the `strings` import). `doc.go` line 39 updated. Reuse: `freeDeployZones`, `cardMeets`, `deployCard`, `putCard`, `listedOrder` pattern; no other look form existed. Ran: `go tool task check` pass; `go tool task sim` pass; `go tool task sim-matrix` pass. Reviewer: in `stepLookTop` the zones slice holds `ZoneDeck` as a placeholder for bottom options (unused); `partitionPicks` last part skips a card with no option in it (cannot happen for the look).

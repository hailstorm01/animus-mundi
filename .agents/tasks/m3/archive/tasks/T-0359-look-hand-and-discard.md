---
id: T-0359
title: "A look lists its destinations in printed order (Step.Look): deploy for free, hand, discard pile, bottom, the last taking the rest, limits set in printed order (SVY-R60); Devilhorn Scouting Party moves to it (wave D shape G15, sonnet)"
kind: shape
tier: sonnet
wave: D
status: done
branch: m3/autoloop-wave-d/T-0359-look-hand-and-discard
depends_on: [T-0358]
claims: [shape:look destinations (ability.LookPart, ability.LookDest, Step.Look: a look step lists its parts in printed order, deploy for free, hand, discard pile, bottom of your deck, the last taking the rest), shape:look limits in printed order (SVY-R60, directive #188 (1)), shape:the loader's look checks (checkStepReads)]
cards: []
requirements: [FR-MOD-001, FR-ZON-004]
---

## Goal
A look at the top cards names its destinations in printed order, as `Step.Look`, a list of `ability.LookPart`: deploy for free, into your hand, into your discard pile, or the bottom of your deck, the last part taking the rest (survey §3 G15: *"Partition destinations: hand, discard pile, bottom"*). `stepLookTop` builds T-0358's partitioned `DecideLook` ([ADR 0010](../../../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md)) from those parts and sets each part's limits in printed order, so with too few cards the earlier destinations fill first (`SVY-R60`, directive #188 (1)). A hand card goes into its owner's hand, and a discard card into its owner's discard pile, where its enter-discard triggers fire (`FR-ZON-004`). `Step.Look` replaces `Step.UpTo`, `Step.Filter` and `Step.To` on a look, so *Devilhorn Scouting Party*'s definition moves to it, and there is one way to write a look (ADR 0007, D2.0). `LoadCards` rejects a look written any other way.

Not this task:
- *Hourglass Diviner*: T-0361 (card, flash), queued in this commit, with directive #188 (2)'s *Hourglass Diviner* half. It was in this task's first plan; the card's two files would take this task past four non-test files (D2.4).
- *Samsara, Living Tempest* (its gate on the discarded card, its target locked on placement) and *Light of the World Soul* (`SVY-R61`, directive #188 (3)): their own tasks, wave D (run file header).
- `cardtown play`'s partition hint: T-0360.

## Inputs
- ADR 0010: the partition form, its timeout and random answers; *"The kernel sets each part's limits in printed order, so with too few cards the earlier destinations fill first (`SVY-R60`)"*. ADR 0007: a move updates every reference.
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-MOD-001` §1 (line 452: a deck inspection has no fast path), §4 (line 455: one prompt assigns the looked cards to deploy, hand and bottom; line 456: `SVY-R60`, too few cards fill the destinations in printed order), §6 (line 460: `SVY-R41`, a required pick times out to the first eligible card from the top, an optional one takes none; `SVY-R42`, the rest go to the bottom in the order seen); `FR-ZON-004` (line 287: enter-discard triggers fire on a card put into the discard pile by any route).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G15 (line 69), §6 lines 144 to 146 (the three G15 cards: *Hourglass Diviner* 1 hand, 1 bottom; *Samsara* 1 hand, 1 discard; *Light of the World Soul* up to 2 units deployed, up to 1 to hand, the rest on the bottom).
- Directive #188 (1) (`BOARD.md`): the kernel's limits with too few cards are this task's.
- The code, at `autoloop/m3-wave-d` (this task's base, after T-0358):
  - [ability.go](../../../../../pkg/engine/ability/ability.go): `OpLookTop` (line 489), `Step.Filter` (line 515), `Step.UpTo` (line 516) and `Step.To` (line 518), whose comments give each an `OpLookTop` meaning today. The enum rules at the top of the file (lines 16 to 23): an enum with no default starts at `iota + 1`.
  - [freedeploy.go](../../../../../pkg/engine/freedeploy.go): `stepLookTop` (line 73) builds two parts, *Deploy for free* (limits from `st.UpTo`: `0` to `min(UpTo, eligible)`, or both `min(1, eligible)` when `UpTo` is 0) and *Bottom of your deck*, and reads `st.Filter` and `st.To` (`freeDeployZones(inst.Card, st.To)`). `freeDeployZones` (line 49) and `deployCard` stay.
  - [zones.go](../../../../../pkg/engine/zones.go): `putCard(inst, ZoneHand, false)` puts a card into its owner's hand; `putCard(inst, ZoneDiscard, false)` into its owner's discard pile, and is the one place that fires enter-discard triggers (line 158).
  - [cardload.go](../../../../../pkg/engine/cardload.go): `checkShapeReads` and `checkStepReads` (lines 60 to 132) reject a field set where no code reads it.
  - [cards/path.go](../../../../../pkg/engine/cards/path.go) line 473: *Devilhorn Scouting Party*, the one look definition (`Amount` 3, `UpTo` 1, `Filter` a unit costing 3 or less).
  - [doc.go](../../../../../pkg/engine/doc.go) line 45: `OpLookTop (a look at the top cards with free deploys and a bottom order, FR-MOD-001 §4)`.
  - Tests that build a look step: `look_top_test.go` lines 45, 260 and 285 (`Filter: ltFilter, UpTo: …`). `git grep OpLookTop` finds no other test, and no package outside `pkg/engine` builds one.
- Nothing reads the deploy-zone override `Step.To` on a look today (*Devilhorn Scouting Party* doesn't set it, and no G15 card prints a zone), so it goes with the move rather than into `LookPart`.

## Shape
- `pkg/engine/ability/ability.go`:
  - A new enum and type, beside `Step`:
    ```go
    // LookDest is where one part of a look puts its cards (OpLookTop, Step.Look; FR-MOD-001 §4).
    type LookDest int

    const (
    	LookDeploy  LookDest = iota + 1 // deployed for free under the look's controller, into a printed Deployment Zone chosen in the same prompt (FR-TRN-003a 1, SVY-R43); deploy triggers fire (SVY-R1)
    	LookHand                        // into its owner's hand
    	LookDiscard                     // into its owner's discard pile, where its enter-discard triggers fire (FR-ZON-004)
    	LookBottom                      // on the bottom of its owner's deck, in the order the player names them, the first ending highest
    )

    // LookPart is one destination of a look, in printed order (Step.Look).
    type LookPart struct {
    	To     LookDest
    	UpTo   int    // 0: exactly one card, when one can go there ("put one into your hand"); N > 0: up to N, possibly none ("you may deploy up to 2"). The last part takes the rest and has no UpTo
    	Filter Filter // LookDeploy only: the card-level criteria a deployed card meets ("a unit card with Requisition cost 3 or less")
    }
    ```
  - `Step` gains `Look []LookPart // OpLookTop only: the look's destinations in printed order, the last taking every card left (FR-MOD-001 §4). LoadCards rejects it anywhere else`.
  - `OpLookTop`'s comment: *"its controller looks at the top Amount cards of their deck and, in one hidden prompt, puts each into one of Step.Look's destinations, the zone of each free deploy and the order of the bottom included (FR-MOD-001 §4, SVY-R41-SVY-R43, SVY-R60)"*.
  - `Step.Filter`, `Step.UpTo` and `Step.To` lose their `OpLookTop` clauses.
- `pkg/engine/freedeploy.go`, `stepLookTop`:
  - A part may take a looked card if the part is `LookDeploy` and the card has a free deploy zone (`freeDeployZones(inst.Card, ability.ZoneAny)`) and meets the part's `Filter` (`cardMeets`), or if the part is any other destination.
  - **Limits in printed order** (`SVY-R60`), with `n` the number of cards looked at and `left` starting at `n`: each part but the last, in printed order, has `avail = min(the looked cards it may take, left)`; with `UpTo` 0 its `Min` and `Max` are both `min(1, avail)`, otherwise `Min` is 0 and `Max` is `min(UpTo, avail)`; then `left -= Min`. The last part has `Min = max(0, n - the sum of the other parts' Max)` and `Max = n - the sum of their Min`. For a *Devilhorn Scouting Party* look this gives today's limits.
  - Part labels by destination: `Deploy for free`, `Into your hand`, `Into your discard pile`, `Bottom of your deck`.
  - **Options**, in look order, card by card, and each card's options in part order: a part whose `Max` is 0 gets none (`Options` holds only legal options), and neither does a card the part can't take. A deploy gives one option per free deploy zone, Reserves first, labelled `Card <k>, <name>: deploy to <zone>`; the others give one, labelled `Card <k>, <name>: into your hand`, `Card <k>, <name>: into your discard pile` and `Card <k>, <name>: bottom of your deck`. `Ref` is the card's instance ID, and `Part` is the index of its part in `Step.Look`. The decision is otherwise as today (`DecideLook`, `Min` = `Max` = `n`, `Hidden`, the same prompt).
  - **Carrying it out:** take every looked card from the deck, then part by part in printed order, that part's picks in answer order: a deploy through `deployCard` into its option's zone, a hand card through `putCard(inst, ZoneHand, false)`, a discard card through `putCard(inst, ZoneDiscard, false)`, a bottom card through `putCard(inst, ZoneDeck, true)`. It still returns how many cards it deployed. Its doc comment says this, cites `SVY-R60`, and no longer names `st.UpTo` or `st.Filter`.
- `pkg/engine/cardload.go`, `checkStepReads` (and `checkShapeReads`' doc comment): an error naming `Step.Look` for a `Step.Look` on a step that isn't `OpLookTop`; an `OpLookTop` step with fewer than two parts; a part whose `To` is not a `LookDest` member; a last part with an `UpTo` or a `Filter`; a `Filter` on a part that isn't `LookDeploy`. An error naming `Step.UpTo`, `Step.Filter` or `Step.To` for that field set on an `OpLookTop` step (the old way to write a look). A `Filter` counts as set when it differs from the zero `ability.Filter` (it holds a slice, so compare with `reflect.DeepEqual` or field by field, in `cardload.go`).
- `pkg/engine/cards/path.go`, *Devilhorn Scouting Party*: `Look: []ability.LookPart{{To: ability.LookDeploy, UpTo: 1, Filter: <its filter>}, {To: ability.LookBottom}}` in place of `UpTo` and `Filter`. Its behavior doesn't change: `go tool task sim-compare` passes.
- `pkg/engine/doc.go` line 45: `OpLookTop (a look at the top cards that puts each into one of its destinations in printed order: deploy for free, hand, discard pile, bottom, FR-MOD-001 §4)`.

## Tests
New tests go in `pkg/engine/look_parts_test.go` (tests 1 to 4) and `pkg/engine/card_test.go` (test 5). Each names its `// Covers:` line. Cards are synthetic (`ltEligible`, `ltOther`, `edMonk`); player 0 enacts a costless Maneuver whose one step is the look, as `ltScene` does, with a helper of the new file that takes the parts. The existing tests listed after them are authorized edits, in the `test(T-0359)` commit.

1. `TestFR_MOD_001_LookPartsListedInPrintedOrder` (`// Covers: FR-MOD-001, SVY-R41, SVY-R42`): deck A (`ltEligible`, both zones), B (`ltOther`), C (`ltOther`), D; a look at 3 with parts deploy up to 1 (`ltFilter`), hand exactly one (`UpTo` 0), bottom. The one `DecideLook` has `Min` = `Max` = 3, `Hidden`, `Parts` exactly `[{Deploy for free 0 1} {Into your hand 1 1} {Bottom of your deck 1 2}]`, and exactly these labels in this order, with `Part` 0, 0, 1, 2, 1, 2, 1, 2: `Card 1, A: deploy to Reserves`; `Card 1, A: deploy to Main Theater`; `Card 1, A: into your hand`; `Card 1, A: bottom of your deck`; `Card 2, B: into your hand`; `Card 2, B: bottom of your deck`; `Card 3, C: into your hand`; `Card 3, C: bottom of your deck`. Subtests: (a) the answer A to the Main Theater, B into hand, C on the bottom: A is an asset in the Main Theater, B is in player 0's hand, the deck is D, C; (b) a timeout: no card is deployed (optional), A goes into hand (the required pick takes the top card it may), and the deck is D, B, C (the rest in the order seen).
2. `TestFR_ZON_004_LookPutsACardIntoTheDiscardPile` (`// Covers: FR-ZON-004, FR-MOD-001`): deck B (`ltOther`), A (`edMonk`, its enter-discard trigger draws 1), D; a look at 2 with parts hand exactly one, discard. The parts are `[{Into your hand 1 1} {Into your discard pile 1 1}]`. The answer puts B into hand and A into the discard pile: B is in player 0's hand, A is in player 0's discard pile, and A's trigger drew D (D is in hand, the deck is empty).
3. `TestFR_MOD_001_LookTooFewCardsFillsPartsInPrintedOrder` (`// Covers: SVY-R60, SVY-R41`), subtests, each deck exactly the cards named:
   - (a) parts hand exactly one, bottom; deck A (`ltOther`) only, a look at 2: `Parts` `[{Into your hand 1 1} {Bottom of your deck 0 0}]`, exactly one option, `Card 1, A: into your hand`. Answered `[0]`, the decision is recorded with `How` `answer` (no fast path, `FR-MOD-001` §1, as `TestFR_MOD_001_LookTopIsHiddenSoNoFastPath`), and A is in hand.
   - (b) the same, timed out: A is in hand.
   - (c) parts hand exactly one, discard; deck A (`edMonk`) only, a look at 2, timed out: `Parts` `[{Into your hand 1 1} {Into your discard pile 0 0}]`, A is in hand, and no looked card entered player 0's discard pile (A's trigger didn't fire: player 0 drew nothing).
   - (d) parts hand exactly one, discard exactly one, bottom; deck A, B (`ltOther`), a look at 2, timed out: `Parts` `[{Into your hand 1 1} {Into your discard pile 1 1} {Bottom of your deck 0 0}]`; A is in hand and B in the discard pile.
   - (e) the parts of (d), deck A only: `Parts` `[{Into your hand 1 1} {Into your discard pile 0 0} {Bottom of your deck 0 0}]`, and A is in hand.
4. `TestFR_MOD_001_LookOptionalPartsTimeOutTakingNone` (`// Covers: SVY-R41, SVY-R42`): deck A, B (`ltEligible`), C (`ltOther`), D; a look at 3 with parts deploy up to 2 (`ltFilter`), hand up to 1, bottom. `Parts` `[{Deploy for free 0 2} {Into your hand 0 1} {Bottom of your deck 0 3}]`, 10 options (A and B: two zones, hand, bottom; C: hand, bottom). Subtests: (a) a timeout deploys nothing, puts nothing into hand, and the deck is D, A, B, C; (b) the answer A to Reserves, B to the Main Theater, C into hand is carried out (A and B assets in those zones, C in hand, the deck is D).
5. `TestLoadCards_LookShapeRejected` (in `card_test.go`, beside the T-0278 tests, through `shapeDef` and `wantLoadError`): a table, one load error per row, the error naming the field: `Step.Look` on an `OpDraw` step (`Step.Look`); an `OpLookTop` with no `Look` (`Step.Look`); with one part (`Step.Look`); a part with `To` 0 (`Step.Look`); a last part with `UpTo` 1 (`Step.Look`); a last part with a `Filter` (`Step.Look`); a `Filter` on a `LookHand` part (`Step.Look`); an `OpLookTop` with a valid `Look` and `Step.UpTo` 1 (`Step.UpTo`), with `Step.Filter` `{Kinds: KindUnit}` (`Step.Filter`), with `Step.To` `ZoneReserves` (`Step.To`).

Authorized edits to existing tests, in `look_top_test.go` (keep each test's name, `// Covers:` line and what it checks):
- A helper `ltLook(amount, upTo int) ability.Step` returns the look `{Op: ability.OpLookTop, Amount: ability.Value{N: amount}, Look: []ability.LookPart{{To: ability.LookDeploy, UpTo: upTo, Filter: ltFilter}, {To: ability.LookBottom}}}`, and the three look literals (lines 45, 260 and 285) call it.
- The header comment (lines 11 to 13) says the look's parts are deploy for free (up to `UpTo`, each meeting the part's `Filter`) and the bottom, in place of *"(up to UpTo, each meeting Filter)"*.
Nothing else in the file changes. `cards_path_scouting_party_test.go` doesn't change: it plays the real card.

Before the implementation, the new and edited tests fail to compile only on the missing `ability.LookPart`, `ability.LookDest` members and `Step.Look`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/freedeploy.go`, `pkg/engine/cardload.go`.
- Reference updates only (ADR 0007, outside the four-file count): `pkg/engine/cards/path.go` (*Devilhorn Scouting Party*'s definition), `pkg/engine/doc.go` (line 45).
- Tests (the `test(T-0359)` commit only): `pkg/engine/look_parts_test.go` (new), `pkg/engine/card_test.go` (test 5, added), `pkg/engine/look_top_test.go` (the edits above).

## Done When
- [x] The tests above are committed as `test(T-0359): …` and fail before the implementation
- [x] The implementation is committed as `feat(engine): … (T-0359)`, and every test passes: `go test ./pkg/engine -run 'TestFR_MOD_001_Look|TestFR_ZON_004_Look|TestLoadCards_Look|TestCard_DevilhornScoutingParty|TestFR_TRN_003a_LookTop'`
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-compare -- autoloop/m3-wave-d` passes (*Devilhorn Scouting Party*'s new definition builds the same decision, so the starter and stress sims are byte-identical)
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-02 lead-architect (wave D run, session 3): Queued by T-0358's plan (D2.4): the hand and discard destinations, `SVY-R60`'s limits and the first card that needs them. Inputs, Tests and Allowed Files are written against the code of the day once T-0358 is `done`.
- 2026-12-02 lead-architect (wave D run, session 4): Written against `autoloop/m3-wave-d` at 6bbfc25b. Directives first (D2.0): #188 is `open: before T-0359`, and its part (1) (the kernel's limits with too few cards) is this task's tests 3 and 4. No waiting trigger has fired (#6, #7, #15 (2), #71, #91 (2), #106, #142, #183 (2), #184, #197, #199, #200 (2)). Size (D2.4): the shape needs `ability.go`, `freedeploy.go` and `cardload.go`; *Devilhorn Scouting Party*'s definition and `doc.go` change only as references to the new look form (ADR 0007). *Hourglass Diviner*'s `concordia.go` and `cards.go` would make five non-test files, so the card splits off to T-0361 (card, flash), queued in this commit, with #188 (2)'s *Hourglass Diviner* half. Reuse (D2.3): the destinations go through `putCard` and `deployCard`, the one way a card enters a hand, a discard pile, the bottom of a deck or the battlefield for free. `Step.Look` replaces `Step.UpTo`, `Step.Filter` and `Step.To` on a look, and the loader rejects the old form, so a look is written one way. Placement: `LookPart` and `LookDest` are card-definition types, `ability`'s. Status `tests`.
- 2026-12-02 rules-test-author: Tests written, status `tests-review`. `look_parts_test.go`: TestFR_MOD_001_LookPartsListedInPrintedOrder (Answered, TimedOut), TestFR_ZON_004_LookPutsACardIntoTheDiscardPile, TestFR_MOD_001_LookTooFewCardsFillsPartsInPrintedOrder (cases a to e), TestFR_MOD_001_LookOptionalPartsTimeOutTakingNone (TimedOut, Answered). `card_test.go`: TestLoadCards_LookShapeRejected (10 rows). `look_top_test.go`: `ltLook` helper, three literals and header comment edited as authorized. Helpers requested: none (new helpers are in the new test file). Cases left out: none. `go vet` fails only on the missing `ability.LookPart`, `LookDest` members and `Step.Look`; `cardtown lint rules` passes.
- 2026-12-02 lead-architect (D4, round 1): Tests approved. Each of tests 1 to 5 checks what the Tests section and FRD 01 say (`FR-MOD-001` §1, §4, §6, `SVY-R60`, `SVY-R41`, `SVY-R42`, `FR-ZON-004`): the parts' labels and limits, each option's label and part, the destinations carried out, and the loader's ten rejections. The `look_top_test.go` edits are the authorized ones only (`ltLook`, its three callers, the header comment). `go vet ./pkg/engine` fails only on the missing `ability.LookPart`, `LookDest` members and `Step.Look`; gofmt clean. Status `ready`.
- 2026-12-02 kernel-engineer: Implemented. Reuse: putCard, deployCard, freeDeployZones, cardMeets, the existing Part/DecideLook form. ability.go: LookDest, LookPart, Step.Look; Step.Filter/UpTo/To lost their OpLookTop clauses. freedeploy.go: stepLookTop builds parts from st.Look, limits in printed order (SVY-R60), options per part, carries out deploy/hand/discard/bottom. cardload.go: checkLookReads (called from checkStepReads) with the ten rejections. path.go: Devilhorn Scouting Party on Step.Look; doc.go line updated. Non-deploy parts use a placeholder zone slice (ZoneDeck) only so len>0 marks a card as takable. Ran: targeted go test (ok), go tool task check (pass), sim, sim-compare -- autoloop/m3-wave-d (byte-identical), sim-matrix (exit 0).
- 2026-12-02 lead-architect (D5, round 1): Approved, merged into `autoloop/m3-wave-d` as 0010e5b8. Scope: only the Allowed Files changed after the test commit, and no test. Rules fidelity: the limits follow the Shape's printed-order rule for any parts, not only the tested ones; a part with `Max` 0 lists no option; each destination goes through `deployCard` or `putCard`. Reuse: `freeDeployZones`, `cardMeets`, `putCard`, `deployCard`; `git grep` finds no look written with `Step.UpTo`, `Step.Filter` or `Step.To`, and the loader rejects one. Gates re-run in a review worktree: `go tool task check` exit 0; `go tool task sim-compare -- autoloop/m3-wave-d` `[PASS]` (byte-identical); `go tool task sim` P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation; `go tool task sim-matrix` exit 0. Nits, not changes: non-deploy parts keep a placeholder zone list (`[]Zone{ZoneDeck}`) so one slice answers "may this part take the card"; the destination is switched on in three places (`lookLabels`, the option verb, the carrying out), each saying a different thing about it.

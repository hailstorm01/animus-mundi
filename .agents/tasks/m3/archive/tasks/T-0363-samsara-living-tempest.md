---
id: T-0363
title: "Samsara, Living Tempest: whenever it attacks, look at the top 2, one into your hand and the other into your discard pile; a maneuver discarded deals 2 to the chosen asset (FR-TGT-001, SVY-R60, directive #188 (2); wave D card, flash)"
kind: card
tier: flash
wave: D
status: done
branch: m3/autoloop-wave-d/T-0363-samsara-living-tempest
depends_on: [T-0362]
claims: [card:Samsara, Living Tempest]
cards: [Samsara, Living Tempest]
requirements: [FR-TGT-001, FR-MOD-001, FR-ZON-004, FR-CBT-002, FR-TRN-003]
---

## Goal
*Samsara, Living Tempest* (Concordia unit, Elemental, Tempest, R6 T0, 6/7, Main Theater only, yields 0/2, Mythic, 1 copy in `data/decks/concordia-starter.txt`) executes: *"Whenever this unit attacks, look at the top 2 cards of your deck. Put one into your hand and the other into your discard pile. If the card put into your discard pile this way was a maneuver card, deal 2 damage to chosen asset."* It combines shapes that are `done` once T-0362 merges: a `HookAttacks` trigger with one target slot matching any asset, chosen on placement (`FR-TGT-001` line 417), whose steps are T-0359's look (`Step.Look` parts *into your hand*, exactly one, and *into your discard pile*, the rest) and a 2-damage step on the slot gated by T-0362's `IfDiscarded` (`&ability.Filter{Kinds: ability.KindManeuver}`). No kernel change. It leaves `cards.NotYetExecutable`.

It also applies directive #188 (2), the *Samsara* half (`SVY-R60`): with one card left in the deck, it goes into hand, the look is still asked, and *Samsara* deals no damage.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), between *Leyline Regrowth* and *Sandstorm Lightbringer*.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- `pkg/engine/doc.go`'s step-gate sentence (lines 49-53) gains T-0362's gate, after the `IfKilled` clause: "and a step with IfDiscarded runs only if the look before it put a matching card into the discard pile ("if the card put into your discard pile this way was a maneuver card", FR-MOD-001 §4)", keeping the sentence's form (split off T-0362 under D2.4's file limit).

## Inputs
- Card (`data/cards/units-and-structures-concordia.csv` line 27): Concordia unit, Elemental, Tempest, Requisition 6, Tactics 0, Main Theater, power 6, Health 7, yields 0/2, Mythic, `needsRework` `false`; 1 copy in `data/decks/concordia-starter.txt`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 145: triggered, attack → look 2: 1 hand, 1 discard; if a Maneuver card, 2 to the chosen asset; G15, `SVY-R60`, target locked on placement, fires enter-discard), §3 G15 (line 69), §2 wave D row (line 38), §4 R60 (line 94).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`, v3.33): `FR-TGT-001` (line 417: *Samsara*'s *chosen asset* is selected when the trigger is placed; if the condition is not met on resolution, the clause does nothing; `SVY-R57`, line 21: only stated criteria count, so any asset is legal, its own source and either Headquarters included); `FR-CBT-002` (line 622: an attack trigger goes on the stack on top of the Attack action); `FR-MOD-001` §1 (line 452: no fast path for a deck inspection), §4 (line 455: one prompt partitions the looked cards; line 456, `SVY-R60`: with one card left *Samsara* puts it into hand, puts no card into the discard pile, and deals no damage), §6 (line 460, `SVY-R41`: a timeout takes the first eligible card for a required pick); `FR-ZON-004` (line 281: a card put into a discard pile fires its enter-discard triggers); `FR-TRN-003` (line 396: deployment zones and costs).
- Decision record: [ADR 0010](../../../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md) (a look is one `DecideLook` with one option per card and destination, `Decision.Parts`).
- Board directives: #188 is `open: before T-0363`; its part (2)'s *Samsara* half is applied here (test 5). No other directive is due, and no waiting trigger fires (see Log).
- Ruling outcome: `docs/design/outcomes/2026-11-24-m3-survey-rulings-r57-r65.md` (`Status: applied: FRD 01 v3.32`).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (deck-card waves).
- The code, at `autoloop/m3-wave-d` 9f810f55:
  - `Step.IfDiscarded` ([ability.go:546](../../../../../pkg/engine/ability/ability.go)), read in `effects.go` (line 100) with `cardMeets`; `stepLookTop` ([freedeploy.go:76](../../../../../pkg/engine/freedeploy.go)) fills `resolution.discarded`. Option labels `Card <k>, <name>: into your hand` and `Card <k>, <name>: into your discard pile`; part labels `Into your hand` and `Into your discard pile`.
  - The definition's shape: *Colossus Platform* (`pkg/engine/cards/soulless.go`, a `HookAttacks` trigger with a target slot), *Hourglass Diviner* (`concordia.go`, a look with `Step.Look`).
  - Existing tests of the generic shapes: `if_discarded_test.go` (T-0362: `ifdUnit`, and the gate's timeout, too-few-cards and placement cases), `look_parts_test.go` (`lpParts`, `lpInHand`, `lpInDiscard`, `TestFR_ZON_004_LookPutsACardIntoTheDiscardPile`), `look_top_test.go` (`ltOther`, a Maneuver; `ltLooks`, `ltLookEvent`, `ltWantDeck`), `enters_discard_test.go` (`edMonk`, a unit whose enter-discard trigger draws 1).
  - Test helpers: `s.card`, `s.put`, `s.onTop`, `s.deployPaid`, `s.reject`, `s.attack`, `s.script`, `s.scriptRefs`, `s.asked`, `wantOptions`, `s.wantDamage`, `s.wantSettled`, `cards_soulless_colossus_test.go` (an attack-trigger card test with a target).

### Definition (the engineer adds it to `concordiaDefs`, between *Leyline Regrowth* and *Sandstorm Lightbringer*)
- `"Samsara, Living Tempest"`, `Text`: `[]string{"Whenever this unit attacks, look at the top 2 cards of your deck. Put one into your hand and the other into your discard pile. If the card put into your discard pile this way was a maneuver card, deal 2 damage to chosen asset."}`.
- `Triggers`: one, `Hook: ability.HookAttacks` (not optional), whose `Effect` has `Targets: []ability.Target{{}}` (any asset) and two steps:
  1. `{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{{To: ability.LookHand}, {To: ability.LookDiscard}}}`;
  2. `{Op: ability.OpDealDamage, Amount: ability.Value{N: 2}, Subject: ability.SubjectTarget, Target: 0, IfDiscarded: &ability.Filter{Kinds: ability.KindManeuver}}`.

### `doc.go` (line 52)
Replace `IfKilled runs only if the damage step before it made an asset lethal ("killed this way", FR-LAY-002). A damage` with these three comment lines, keeping the `//     ` indent, so the next line (`step with Step.Dealer …`) is unchanged:
```
//     IfKilled runs only if the damage step before it made an asset lethal ("killed this way", FR-LAY-002), and a step with
//     IfDiscarded runs only if the look before it put a matching card into the discard pile ("if the card put
//     into your discard pile this way was a maneuver card", FR-MOD-001 §4). A damage
```

A lead probe with the Definition, the name off `NotYetExecutable` and this `doc.go` edit, on the run branch at 9f810f55, passed `go test ./pkg/...`.

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_samsara_test.go`, from the CSV text, loading the real card (`s.card("Samsara, Living Tempest")`), in the style of `cards_concordia_hourglass_test.go` and `cards_soulless_colossus_test.go`. Unless a test says otherwise: player 0 is the active player (`newScene`); *Samsara* is `s.put` Readied in player 0's Main Theater; a bystander unit X (player 1, Main Theater, power 1, Health 5) is the target the test chooses; *Samsara* attacks player 1's Headquarters (`s.do(s.attack(sam, s.g.Players[1].HQ))`); and player 0's deck is set to exactly the cards listed (`s.g.Players[0].Deck = nil`, then `s.onTop(0, …)`, the first listed on top). Use `ltOther` for a maneuver card, `ifdUnit` for a unit card, and `edMonk` for a unit with an enter-discard trigger. Check where each looked card ends (`lpInHand`, `lpInDiscard`, `ltWantDeck`), not only counts. Each test names its `// Covers:` line.

1. `TestCard_Samsara_DeploysToTheMainTheaterAsSixSeven` (`FR-TRN-003`): `s.deployPaid(0, c, ZoneMainTheater, 6, 0)` puts a 6/7 unit in player 0's Main Theater, and the pool is empty; no decision is asked (no deploy trigger). With fresh scenes, deploying it to Reserves with R6 is rejected, and to the Main Theater with R5 is rejected; in both the card stays in hand.
2. `TestCard_Samsara_AttackAsksTheTargetOnPlacementThenTheLook` (`FR-TGT-001`, `FR-CBT-002`, `SVY-R57`, `FR-MOD-001` §4, ADR 0010): deck A (maneuver), B (unit), C. Player 0 is asked exactly two decisions, in order: a `DecideTarget` whose options are exactly every asset on the battlefield (`wantOptions`: *Samsara* itself, X and both Headquarters, in the kernel's option order), then one `DecideLook` (`Hidden`, `Min` = `Max` = 2, `Parts` `[{Into your hand 1 1} {Into your discard pile 1 1}]`, `lpParts`) with exactly the options `Card 1, A: into your hand`, `Card 1, A: into your discard pile`, `Card 2, B: into your hand`, `Card 2, B: into your discard pile`, in that order (C is not offered). Answer X, then picks 1, 2 (A discard, B hand). B is in player 0's hand, A in player 0's discard pile, the deck is C, X has 2 damage, player 1's Headquarters has 6 damage (the attack went through), player 1's deck is unchanged, and the stack is settled (`s.wantSettled`).
3. `TestCard_Samsara_OnlyADiscardedManeuverDealsDamage` (`FR-TGT-001`, `FR-MOD-001` §4): deck A (maneuver), B (unit), C. Cases: (a) `UnitDiscarded`: target X, picks 0, 3 (A hand, B discard): A is in hand, B in the discard pile, and X has 0 damage (the clause does nothing; the target was still chosen); (b) `AlliedTarget`: target player 0's own Headquarters, picks 1, 2 (A discard): player 0's Headquarters has 2 damage and X has 0 (*chosen asset* has no allegiance, `SVY-R57`).
4. `TestCard_Samsara_TimeoutPutsTheTopCardIntoHand` (`SVY-R41`, `FR-MOD-001` §6): target X answered, the look times out. Cases: (a) `ManeuverOnTop`: deck A (maneuver), B (unit): A is in hand, B in the discard pile, X has 0 damage; (b) `UnitOnTop`: deck B (unit), A (maneuver): B is in hand, A in the discard pile, X has 2 damage.
5. `TestCard_Samsara_OneCardLeftGoesIntoHandAndDealsNothing` (#188 (2), `SVY-R60`, `FR-MOD-001` §1): deck A (maneuver) only, target X. The one `DecideLook` has `Parts` `[{Into your hand 1 1} {Into your discard pile 0 0}]` and exactly one option, `Card 1, A: into your hand`. Cases: (a) answered (picks 0): its decision record (`ltLookEvent`) has `How` `answer`, not a fast path; A is in hand, the deck is empty, player 0's discard pile is as it was before the attack, and X has 0 damage; (b) a timeout: the same end state.
6. `TestCard_Samsara_EmptyDeckAsksNoLookAndDealsNothing` (`FR-MOD-001` §4, `FR-TGT-001`): player 0's deck is empty. Player 0 is asked the `DecideTarget` (the target is still chosen on placement) and no `DecideLook`; X has 0 damage, player 0's hand and discard pile are as they were before the attack, and the attack goes through (player 1's Headquarters has 6 damage).
7. `TestCard_Samsara_DiscardedCardFiresItsEnterDiscardTrigger` (`FR-ZON-004`): deck B (maneuver), A (`edMonk`), D. Target X; picks 0, 3 (B hand, A discard): B is in hand, A in the discard pile, A's enter-discard trigger draws D (D is in hand, the deck is empty), and X has 0 damage (A is a unit).

- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`, and T-0362's `if_discarded_test.go` tests.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected. A setup helper local to this card (for example `smScene`) lives in the test file.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- `pkg/engine/doc.go` (the gate sentence above, comment only)
- Tests (the `test(T-0363)` commit only): `pkg/engine/cards_concordia_samsara_test.go` (new)

## Done When
- [x] The tests above are committed as `test(T-0363): …`, and the card tests fail before the implementation (the card is not executable yet)
- [x] The card tests pass: `go test ./pkg/engine -run TestCard_Samsara`
- [x] `go test ./pkg/cardcheck` passes with the name removed
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)
- [x] The card loads with no unsupported lines

## Log
- 2026-12-02 lead-architect (wave D run, session 6): Split off T-0362 (D2.4): the shape's four files leave no room for the card's two or `doc.go`'s gate sentence. Holds #188 (2)'s *Samsara* half. The lead's probe of T-0362 included this definition (`Targets: [{Filter: {}}]`, steps: the look at 2 with parts `{To: LookHand}`, `{To: LookDiscard}`, then `{Op: OpDealDamage, Amount: {N: 2}, Subject: SubjectTarget, Target: 0, IfDiscarded: &Filter{Kinds: KindManeuver}}`) and passed `check`, `sim` and `sim-matrix`.
- 2026-12-02 lead-architect (wave D run, session 7): Written against `autoloop/m3-wave-d` at 9f810f55. Directives first (D2.0): #188 is `open: before T-0363`, and its part (2)'s *Samsara* half is test 5 here. `main` had no commits to sync. No waiting trigger has fired (#6, #7 (mode `serial`), #15 (2) (an attack hook, not a draw or end-of-turn one), #71, #91 (2), #106, #142, #183 (2) (the look puts a card into a discard pile; nothing takes it out and back), #184 (no `needsRework` `true` row), #197, #199, #200 (2)). No shape is added (a card task, D2.2), and no existing equivalent is kept (D2.3): the definition reuses T-0359's look and T-0362's gate. Probe as above. Status `tests`.
- 2026-12-02 rules-test-author (wave D run): Wrote `pkg/engine/cards_concordia_samsara_test.go` (local helper `smSetup`; no scenario_test.go helpers needed). Tests: `TestCard_Samsara_DeploysToTheMainTheaterAsSixSeven`, `_AttackAsksTheTargetOnPlacementThenTheLook`, `_OnlyADiscardedManeuverDealsDamage` (UnitDiscarded, AlliedTarget), `_TimeoutPutsTheTopCardIntoHand` (ManeuverOnTop, UnitOnTop), `_OneCardLeftGoesIntoHandAndDealsNothing` (Answered, TimedOut), `_EmptyDeckAsksNoLookAndDealsNothing`, `_DiscardedCardFiresItsEnterDiscardTrigger`. `go vet ./pkg/engine` clean, `cardtown lint rules` passes, the tests fail now (card not executable). Notes: target options are checked with `wantOptions` (any order), the label order is checked for the look only. Nothing deliberately left out. Helpers requested: none. Status `tests-review`.
- 2026-12-02 lead-architect (D4, tests round 1): `ready`. The seven tests match the task and FRD 01 (`FR-TGT-001` line 417, `SVY-R57`; `FR-CBT-002`; `FR-MOD-001` §1, §4, §6; `SVY-R41`, `SVY-R60`; `FR-ZON-004`; `FR-TRN-003`); #188 (2)'s *Samsara* half is test 5. All seven pass against the lead's probe (the Definition and `doc.go` edit above) at 9f810f55, and each fails before it. Mutants: a gate with no kind filter fails 5 tests, an opposing-only target slot fails 3. `wantOptions` compares the target options as a set, which is enough for "every asset". The branch changes only the test file and this task file. Engineer: add the Definition, remove the name from `NotYetExecutable`, and make the `doc.go` edit exactly as given; nothing else.
- 2026-12-02 kernel-engineer (wave D run): Implemented `Samsara, Living Tempest` (`0f9d9739`). Changed: added `"Samsara, Living Tempest"` to `concordiaDefs` in `pkg/engine/cards/concordia.go` (between `Leyline Regrowth` and `Sandstorm Lightbringer`), removed `"Samsara, Living Tempest"` from `NotYetExecutable` in `pkg/engine/cards/cards.go`, and added the `IfDiscarded` step-gate clause to `pkg/engine/doc.go` (lines 52-54). Reused: `ability.HookAttacks` trigger with one unrestricted `ability.Target{}` chosen on placement (`FR-TGT-001`, `SVY-R57`), `ability.OpLookTop` (`Amount: 2`, `LookHand` then `LookDiscard`, ADR 0010, `SVY-R60`), and `ability.OpDealDamage` (`Amount: 2`, `SubjectTarget`, `Target: 0`, `IfDiscarded: &ability.Filter{Kinds: ability.KindManeuver}`); no kernel or `scenario_test.go` changes needed. Gates: confirmed `go test ./pkg/engine -run TestCard_Samsara` failed before implementation (all 7 tests); after implementation, `go test ./pkg/engine -run TestCard_Samsara` passed, `go test ./pkg/cardcheck` passed, `go tool task check` passed (gofmt, vet, all tests, `cardtown lint --all`), `go tool task sim` passed (200 games, all invariants holding), and `go tool task sim-matrix` exited 0 (24 starter + 24 stress runs, all invariants and rule monitors clean). Reviewer focus: confirm `concordiaDefs` alphabetical placement and the `doc.go` comment line wrap. Status `review`.
- 2026-12-02 lead-architect (D5, code round 1): approved, merged into `autoloop/m3-wave-d` as f9ec07fe. Scope: only `concordia.go`, `cards.go` and `doc.go` changed after the test commits, and the test file is unchanged since `test(T-0363)` (3ad24788). All four blobs match the lead's probe byte for byte. Fences: no card name in engine code, no new shape; `doc.go` changes a comment only. Reuse: T-0359's look and T-0362's gate. Gates: `go tool task check` exit 0 on the probe tree, whose code is byte-identical to this branch's (every linter `PASS`); on the merged run branch, `go tool task sim` P0 61.0% / P1 38.0% / draws 1.0% (unchanged: Animus vs Path has no Concordia card), no monitor violation, `go tool task sim-matrix` exit 0 (both halves `[PASS]`). Directive #188 (2)'s *Samsara* half applied (test 5); (3) stays with the *Light of the World Soul* task. Status `done`.

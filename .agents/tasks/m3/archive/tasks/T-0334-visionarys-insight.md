---
id: T-0334
title: "Visionary's Insight: regroup up to one chosen exhausted allied asset (wave B card, flash)"
kind: card
tier: flash
wave: B
status: done
branch: m3/autoloop-wave-b/T-0334-visionarys-insight
depends_on: [T-0330, T-0333]
claims: [card:Visionary's Insight]
cards: [Visionary's Insight]
requirements: [FR-KWD-002n, FR-TGT-001, FR-TGT-002, FR-TGT-003, FR-MNV-001, FR-MOD-001]
---

## Goal
*Visionary's Insight* (Soulless Maneuver, 1 Requisition / 1 Tactics, two copies in `data/decks/soulless-starter.txt`): *"Regroup up to one chosen exhausted allied asset."* It only combines shapes that are `done`: one "up to one" slot (`Target.UpTo` 1, `SVY-R11`, as *Tactical Withdrawal* and *Leyline Regrowth* have) whose filter is allied with T-0333's `ReadinessExhausted` and no kind (an asset: a unit, a structure or a Headquarters, `FR-TGT-001`, `FR-ZON-003`), and T-0330's `OpReady` on it. Unlike *Armored Charge* and *Tempest Runner*, its text prints "exhausted", so a Readied asset is not offered (`FR-KWD-002n`, `SVY-R57`). Being an "up to" slot, it never stops the enact (`SVY-R29` counts only exactly-one slots). It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `soullessDefs` (`pkg/engine/cards/soulless.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/maneuvers-soulless.csv` line 5): Soulless Maneuver, Requisition cost 1, Tactics cost 1.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 180: G4, G5), §3 G4 and G5 (lines 58 and 59), §2 wave B row (line 36), and `SVY-R57` (line 91).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-KWD-002n` Regroup (line 654: "Text that needs an Exhausted target says so (\"chosen exhausted allied asset\", *Visionary's Insight*)"); `FR-TGT-001` (line 408 on: readiness is a stated criterion, line 412; an asset is any unit, structure or Headquarters on the battlefield, line 410; `SVY-R57`, line 413); `FR-TGT-002` with `SVY-R11` (line 124: "up to N" picks distinct entities, possibly none); `FR-TGT-003` (line 435 on: a target illegal or gone at resolution, and a Maneuver whose targets are all gone still goes to the discard pile); `FR-MNV-001` with `SVY-R29` (line 395: only exactly-one slots need a legal entity); `FR-MOD-001` (line 448 on: §1 Single-Option Fast-Path, which an "up to" decision never takes because its Min is 0; §6 timeouts: an "up to" timeout picks none, `SVY-R11`).
- Board directives: none due here. #186 (1) holds: G5's filter is set only because the text prints "exhausted".
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave B).
- The code, at `autoloop/m3-wave-b` 6374f3c4: `OpReady` and `stepReady` (T-0330; `effects.go:197`), which readies each Exhausted asset through `ready` (`state.go:339`) and logs one `ready` event per asset; `Filter.Readiness` and `readinessMatches` (T-0333; `ability.go:354`, `filter.go:173`); "up to" slots in `chooseTargets` and `targetDecision` (`targeting.go:29-100`: no legal option asks nothing; `pickBounds` gives Min 0, Max min(N, options)). Existing "up to one" card definitions: *Tactical Withdrawal* (`path.go:904`) and *Leyline Regrowth* (`concordia.go:99`). Existing tests of the generic "up to" rules: `TestFR_TGT_002_UpToWithOneLegalOptionIsStillAsked` and `TestFR_MOD_001_UpToTimeoutAndNoChooserPickNone` (`optional_upto_test.go`).

### Definition (the engineer adds it to `soullessDefs`, after *Visionary's Eye*, keeping the map in name order)
- `"Visionary's Insight"`, `Text`: `[]string{"Regroup up to one chosen exhausted allied asset."}`.
- `Effect`:
  - `Targets`: one slot, `Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessExhausted}`, `UpTo: 1`.
  - `Steps`: one, `{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}`.

A lead probe with this definition on the run branch at 6374f3c4, since reverted, passed `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` and `go tool task sim-matrix` (results in the Log).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
Append to `pkg/engine/cards_soulless_maneuvers_test.go`, after the *Armored Charge* tests (new tests and file-local helpers only; no existing test changes), from the CSV text, loading the real card (`s.card("Visionary's Insight")`), in the style of the *Armored Charge* tests in that file and T-0333's `filter_readiness_test.go`. Player 0 enacts with exactly R1 T1 and is the active player, unless a case says otherwise. Reuse the existing test helpers (`s.setPool`, `s.put`, `s.putScratch`, `s.give`, `s.card`, `s.script`, `s.asked`, `s.alive`, `stormKill`, `recorder`, `enactAction`, `offersEnact`, `inDiscardPile`, `effectEvents`, `targetAsk`, `wantOptions`, `chooseAsset`, `exhausted`, `unit`, `structure`). A Headquarters is `s.g.Players[p].HQ`. Set `a.Exhausted = true` directly in setup (or `exhausted(a)`). "Choosing none" is an answer with no picks to the target question.

- `TestCard_VisionarysInsight_ReadiesTheChosenExhaustedAsset` (`FR-KWD-002n`, `FR-MNV-001`): two Exhausted allied units in the Main Theater. The chosen one ends Readied; the other is still Exhausted. Exactly one `ready` event is logged from the enact, naming the chosen unit. The pool is empty (R0 T0), and *Visionary's Insight* is in player 0's discard pile.
- `TestCard_VisionarysInsight_OffersOnlyExhaustedAlliedAssets` (`// Covers: SVY-R57, FR-TGT-001, FR-ZON-003`): on the battlefield are, for player 0, an Exhausted unit in Reserves, an Exhausted unit in the Main Theater, an Exhausted structure, an Exhausted Scratch Company (`s.putScratch`), the Exhausted Headquarters, and a Readied unit and a Readied structure; for player 1, an Exhausted unit, an Exhausted structure and the Exhausted Headquarters. The target question offers exactly player 0's five Exhausted assets.
- `TestCard_VisionarysInsight_ReadiesAnExhaustedStructureOrHeadquarters` (`FR-KWD-002n`, `FR-TGT-001`): with an Exhausted allied structure and the Exhausted allied Headquarters, choosing the structure readies it, and a second enact (pool set again, a second copy given) choosing the Headquarters readies it.
- `TestCard_VisionarysInsight_OneOptionIsStillAsked` (`FR-MOD-001` §1, `SVY-R11`): with one Exhausted allied unit, the target question is still asked of player 0, with Min 0 and Max 1, offering only that unit. Choosing it readies it.
- `TestCard_VisionarysInsight_ChoosingNoneReadiesNothing` (`FR-TGT-002`, `SVY-R11`): with two Exhausted allied units, choosing none leaves both Exhausted, logs no `ready` event from the enact and no invalid answer, pays R1 T1, and puts *Visionary's Insight* in player 0's discard pile.
- `TestCard_VisionarysInsight_EnactableWithNoExhaustedAllyAndAsksNothing` (`SVY-R29`, `FR-MNV-001`): with only Readied allied assets and an Exhausted opposing unit on the battlefield, the Enact is offered with R1 T1 (`offersEnact`). Enacting it asks player 0 no target question, readies nothing (the opposing unit is still Exhausted), and puts the card in player 0's discard pile.
- `TestCard_VisionarysInsight_TimeoutPicksNone` (`FR-MOD-001` §6, `SVY-R11`): with two Exhausted allied units, an `Answer{Timeout: true}` to the target question readies neither, and the card is in player 0's discard pile.
- `TestCard_VisionarysInsight_TargetGoneDoesNothing` (`FR-TGT-003`): the chosen unit is removed between the Maneuver's placement and its resolution, through a `recorder` whose `onEvent` calls `stormKill` on the `place` event for *Visionary's Insight* (as `TestCard_ArmoredCharge_TargetGoneDoesNothing` does). The other Exhausted allied unit is still Exhausted, no `ready` event is logged after the placement, and the card is in player 0's discard pile.
- `TestCard_VisionarysInsight_RegroupedUnitMayAttack` (`FR-KWD-002n`): player 0's Exhausted unit in the Main Theater, which could attack player 1's Headquarters, is not offered `ActAttack` in `s.g.LegalActions()`. After *Visionary's Insight* resolves on it, it is (as `TestCard_ArmoredCharge_RegroupedUnitMayAttack` checks).
- `TestCard_VisionarysInsight_PaysOneRequisitionAndOneTactics` (`FR-MNV-001`): with R0 T5 the Enact is not offered, nor with R5 T0; with R1 T1 it is, and the pool is empty after it resolves.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/soulless.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0334)` commit only): `pkg/engine/cards_soulless_maneuvers_test.go` (new tests appended)

## Done When
- [x] The tests above are committed as `test(T-0334): …`, and the card tests fail before the implementation
- [x] The card tests pass: `go test ./pkg/engine -run TestCard_VisionarysInsight`
- [x] `go test ./pkg/cardcheck` passes with the name removed
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` runs clean on the starter decks
- [x] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-11-28 lead-architect (wave B run, session 8): Queued with T-0333, split off from it (D2.4) by tier and test author: the shape is `sonnet` and needs the rules tests of a new criterion, the card is `flash` and only combines it with `OpReady`, as T-0330 and T-0331 were split. The next wave B task after T-0333.
- 2026-11-28 lead-architect (wave B run, session 9): Written in full against `autoloop/m3-wave-b` 6374f3c4, which has T-0330's `OpReady` and T-0333's `Filter.Readiness`. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185, #187, #188 and #189 name other cards' tasks; #186 (3) is *All-Out War*'s), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no mandatory discard cost (#120), no tuck (#142), no turn-boundary or draw hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (`stepReady`, `Filter.Readiness`, "up to" slots), so no kernel change and no duplicate. Lead probe of the Definition, since reverted: `go test ./pkg/cardcheck ./pkg/engine/cards`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged) and `go tool task sim-matrix` all exit 0. Left out on purpose: a "target readied before resolution" case, because a Readied asset is left alone by `stepReady` either way, so no outcome tells it apart from the illegal-target path (T-0333's `TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped` pins that with a second step). Status `tests` on `m3/autoloop-wave-b/T-0334-visionarys-insight`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Wrote the ten card tests under Tests in pkg/engine/cards_soulless_maneuvers_test.go (TestCard_VisionarysInsight_ReadiesTheChosenExhaustedAsset, _OffersOnlyExhaustedAlliedAssets, _ReadiesAnExhaustedStructureOrHeadquarters, _OneOptionIsStillAsked, _ChoosingNoneReadiesNothing, _EnactableWithNoExhaustedAllyAndAsksNothing, _TimeoutPicksNone, _TargetGoneDoesNothing, _RegroupedUnitMayAttack, _PaysOneRequisitionAndOneTactics). Helpers requested: none (file-local viEnact and viAsk only). Cases left out: none beyond the lead's own omission. go vet ./pkg/engine is clean; all ten fail now because the card is not yet executable. Status tests-review.
- 2026-11-28 lead-architect (D4): tests returned, status `tests`. With the lead's probe Definition, nine of the ten pass and one fails; mutants (no `Readiness`, no `Allegiance`, `UpTo` 0, `Kinds: KindUnit`, `OpHeal` in place of `OpReady`) are each caught by tests other than the failing one, except `UpTo` 2. Notes:
  1. `TestCard_VisionarysInsight_PaysOneRequisitionAndOneTactics` fails against a correct Definition: `s.script(0)` scripts no answer, but unit "A" is an Exhausted allied unit, so the "up to 1" target question is asked (an "up to" decision is always asked, `SVY-R11`), and the scripted chooser reports "asked past the end of its script". Script an answer for it (for example `Answer{}` to choose none, or `chooseAsset(s, a)`), or leave the unit out, so the test checks only the cost. This is an edit of your own uncommitted-to-`done` test, inside this task's `test(T-0334)` work: amend it in a new `test(T-0334): …` commit.
  2. No test tells "up to one" from "up to two": with `UpTo: 2` only the failing test above fails. In `TestCard_VisionarysInsight_OffersOnlyExhaustedAlliedAssets` (five options), also assert `d.Min == 0` and `d.Max == 1` (the text's "up to one", `FR-TGT-002`, `SVY-R11`).
- 2026-11-28 rules-test-author: Fixed both D4 notes. (1) PaysOneRequisitionAndOneTactics now scripts Answer{} for the up-to target question. (2) OffersOnlyExhaustedAlliedAssets also asserts Min 0, Max 1. go vet clean; tests still fail only because the card is not yet executable. No helpers requested. Status tests-review.
- 2026-11-28 lead-architect (D4): tests approved (round 2). e5005b5f appends the ten tests under Tests and two file-local helpers (`viEnact`, `viAsk`) to `cards_soulless_maneuvers_test.go`, and 658cb92b fixes both round 1 notes (the pay test scripts an answer to the "up to" question; the offers test asserts Min 0, Max 1). No existing test changed. Each checks what the text it cites says: `SVY-R57` with `FR-TGT-001` (only Exhausted allied assets, Headquarters, structures and a Scratch Company included), `FR-KWD-002n` (readied, and offered an attack again), `FR-TGT-002` and `SVY-R11` (none may be chosen; one option is still asked; a timeout picks none, `FR-MOD-001` §6), `SVY-R29` (an "up to" slot never stops the enact), `FR-TGT-003` and `FR-MNV-001`. With the lead's probe Definition all ten pass, and each of six lead mutants fails 1 to 5 of them (no `Readiness`, no `Allegiance`, `UpTo` 0, `UpTo` 2, `Kinds: KindUnit`, `OpHeal` in place of `OpReady`). Status `ready`, tier `flash`.
- 2026-11-28 kernel-engineer: Implemented Visionary's Insight definition in soullessDefs (pkg/engine/cards/soulless.go) with UpTo: 1, Filter with AllegianceAllied and ReadinessExhausted, and OpReady targeting slot 0. Removed card name from NotYetExecutable (pkg/engine/cards/cards.go). Reused OpReady (T-0330) and Filter.Readiness (T-0333) with UpTo slots (SVY-R11). Confirmed tests failed prior to implementation. All ten card tests pass: go test ./pkg/engine -run TestCard_VisionarysInsight. Verified go test ./pkg/cardcheck, go tool task check, go tool task sim (P0 58.5% / P1 39.5% / draws 2.0%), and go tool task sim-matrix (24 runs each for starter and stress decks passed cleanly). Status review.
- 2026-11-28 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as ce033b35, status `done`.
  - Scope: 2fd45cb1 changes only the two Allowed Files: the Definition in `soullessDefs` after *Visionary's Eye*, identical to the lead's probe, and the one name off `NotYetExecutable`. The test file changed only in e5005b5f and 658cb92b, before the implementation. No new shape, no card name in engine code, no duplicate: the slot is *Tactical Withdrawal*'s "up to one" allied slot with T-0333's `ReadinessExhausted`, and the step is T-0330's `stepReady`.
  - Gates, re-run by the reviewer in a scratch worktree of the task branch, all exit 0: `go test ./pkg/engine -run TestCard_VisionarysInsight` (ten pass), `go test ./pkg/cardcheck`, `go tool task check`, `go tool task sim` (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-matrix`. The merge's `pkg/` tree is the reviewed branch's.
  - The Flash run (`agy` conversation `86708351-ae6a-4776-b9ec-f73bf0580290`) had no `denied_actions`, and no resume was needed.

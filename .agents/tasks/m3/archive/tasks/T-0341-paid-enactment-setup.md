---
id: T-0341
title: "`givePaid`, `enactAsk` and `handOf` replace the per-Maneuver paid-enactment wrappers, and `trunUnit` gives way to `exhausted` (directive #196; wave C harness, flash)"
kind: harness
tier: flash
wave: C (board directive #196, open before the *Consuming Earth* card task; design note Deliverable 5)
status: done
branch: m3/autoloop-wave-c/T-0341-paid-enactment-setup
depends_on: []
claims: [func:scene.givePaid, func:enactAsk, func:scene.handOf]
cards: []
requirements: []
---

## Goal
A card test that gives a real Maneuver and pays for it has one helper, as a paid deploy has `deployPaid`. After this task `scenario_test.go` has `(s *scene) givePaid(p PlayerID, c *Card, req, tac int) *Instance` (give and set the pool, no enact) and `(s *scene) handOf(p PlayerID, n int) []*Instance` (the old `dvHand`, for any player), `deployPaid` calls `givePaid`, and `cards_path_fleshshaper_test.go` has `enactAsk(t *testing.T, s *scene, inst *Instance, a Answer) Decision` beside `targetAsk`. The six `…Enact` wrappers, the three `…Ask` wrappers, `aowHand`, `dvHand`, `fbDiscarded`, `aowDiscarded` and `trunUnit` are deleted with no old name kept (ADR 0007), and their callers use the shared helpers. Only test files change: the same 1833 test names pass, and the sims are byte-identical.

## Inputs
- Board directive #196 (structural review 18, finding 1), approved by the user 2026-11-30, `open: before the *Consuming Earth* card task`. The user put it in wave C ahead of that card. Later Maneuver card tests (*Consuming Earth* here, *Light of the World Soul* in wave D, *Rage's Wake* in wave E) call these helpers instead of writing their own.
- The code, at `autoloop/m3-wave-c` 575a131f (all in `pkg/engine`):
  - `deployPaid` at `scenario_test.go:105-113`; `give` at `:98-103`; `setPool` at `activated_test.go:63`; `targetAsk` at `cards_path_fleshshaper_test.go:48-60`; `exhausted` at `filter_readiness_test.go:27-31`; `inDiscardPile` at `cards_animus_test.go:548`.
  - The wrappers: `glEnact` (`cards_concordia_maneuvers_test.go:14-19`; 7 callers, 4 there and one each in `cards_concordia_nightmare_test.go:340`, `cards_concordia_outrigger_test.go:184` and `cards_concordia_willbreaker_test.go:315`), `ffeEnact` (`cards_soulless_fire_for_effect_test.go:17-23`, 5 callers in that file, one inside `ffeResolve`), `isEnact` (`cards_soulless_salvage_test.go:12-18`, 7), and in `cards_soulless_maneuvers_test.go` `bidEnact` / `bidAsk` (`:15-31`, 10 and 3 callers), `acEnact` / `acAsk` (`:229-245`, 13 and 3) and `viEnact` / `viAsk` (`:534-550`, 10 and 1).
  - `fbScene` and `fbDiscarded` (`cards_concordia_frostfire_test.go:16-42`, `fbDiscarded` has 4 callers); `aowScene`, `aowHand` and `aowDiscarded` (`cards_soulless_all_out_war_test.go:18-43`, 7, 5 and 2 callers); `dvHand` (`done_value_test.go:38-46`, 7 callers); `readinessOptions` (`filter_readiness_test.go:33-41`); `trunUnit` (`cards_concordia_tempest_runner_test.go:14-19`, 21 callers there and 13 in `cards_concordia_enclave_test.go`: 29 with `true`, 5 with `false`).
- **Lead decisions beyond the directive's text:**
  - **`deployPaid` calls `givePaid`.** Its `give` / `setPool` pair is the same pair `givePaid` holds, so leaving it would keep the scheme in two places.
  - **`aowScene` takes the hand size.** `aowHand` gave cards *besides* the Maneuver, after `aowScene` had put it in hand; `handOf` empties the hand first, so a literal swap would throw the Maneuver away. Instead `aowScene(t, n)` calls `s.handOf(0, n)` first, then `givePaid` for the Maneuver, and returns the n cards. The hand then holds the known cards before the Maneuver instead of after it, and the Maneuver leaves the hand when enacted, so the hand the discard step reads is the same. The test that put assets on the board before `aowHand` now creates the hand cards first; instance IDs shift, and no test reads them by number.
  - `exhausted` stays where it is (`filter_readiness_test.go`), as the directive doesn't move it.
- Old names under `.agents/` (the board's #196 row, the structural review, archived task files) are history and stay as written.
- Rulings that apply: none. No behavior changes, and no non-test file changes.
- **Expected output difference:** none. `go tool task sim-compare -- autoloop/m3-wave-c` passes, and `go test -list . ./pkg/engine/...` still gives 1833 names.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at 575a131f: `gofmt -l` clean, `go vet` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, 1833 tests. Lead mutant: `givePaid` setting the pool's Tactics to 0 fails 76 tests. Resulting blobs (`git hash-object`, first seven characters): `scenario_test.go` 328f990, `cards_path_fleshshaper_test.go` 2c06722, `cards_concordia_maneuvers_test.go` 2ae476a, `cards_concordia_nightmare_test.go` 22754c9, `cards_concordia_outrigger_test.go` 1379771, `cards_concordia_willbreaker_test.go` 6b58b00, `cards_soulless_fire_for_effect_test.go` ac241ac, `cards_soulless_salvage_test.go` ee829d0, `cards_soulless_maneuvers_test.go` a579bc3, `filter_readiness_test.go` c811dc8, `cards_concordia_frostfire_test.go` e425413, `cards_soulless_all_out_war_test.go` 2174621, `done_value_test.go` c0f3df1, `cards_concordia_tempest_runner_test.go` 6b0d6ba, `cards_concordia_enclave_test.go` c182538.

## Tests
No test is added or removed. These 83 existing tests are authorized edits (D2.4). Each changes only by the Edits below: a call to a deleted helper becomes a call to a shared helper with the same card, player, pool and answer, or the deleted discard-pile check is written inline with the same message.
- `pkg/engine/cards_concordia_enclave_test.go` (6): `TestCard_Enclave_CantBeActivatedWithAnEmptyHand`, `TestCard_Enclave_ChosenReadiedUnitStaysReadied`, `TestCard_Enclave_CostDiscardTriggerResolvesBeforeTheRegroup`, `TestCard_Enclave_DiscardsExhaustsAndRegroupsTwoChosenAlliedUnits`, `TestCard_Enclave_OffersOnlyAlliedUnits`, `TestCard_Enclave_UpToTwoMeansTwoDistinctUnits`
- `pkg/engine/cards_concordia_frostfire_test.go` (4): `TestCard_FrostfireBreath_KillsAnExhaustedEnemyUnitAndDraws`, `TestCard_FrostfireBreath_SurvivorDrawsNothing`, `TestCard_FrostfireBreath_TargetGoneDoesNothing`, `TestCard_FrostfireBreath_TargetReadiedBeforeResolutionIsSkipped`
- `pkg/engine/cards_concordia_maneuvers_test.go` (4): `TestCard_GrowingLegion_DoesNotUseTheHeadquarters`, `TestCard_GrowingLegion_EmptyDeckScratchesNothingAndDoesNotLose`, `TestCard_GrowingLegion_EnactableWithAnExhaustedHeadquarters`, `TestCard_GrowingLegion_ScratchesOne`
- `pkg/engine/cards_concordia_nightmare_test.go` (1): `TestCard_EchoingNightmare_FaceDownScratchDoesNothing`
- `pkg/engine/cards_concordia_outrigger_test.go` (1): `TestCard_HurricaneOutrigger_FaceDownScratchDoesNothing`
- `pkg/engine/cards_concordia_tempest_runner_test.go` (12): `TestCard_TempestRunner_AlliedWardedUnitIsOffered`, `TestCard_TempestRunner_MayActivateTheTurnItDeploys`, `TestCard_TempestRunner_NeedsAnotherAlliedUnitInItsZone`, `TestCard_TempestRunner_NotOfferedWhileExhausted`, `TestCard_TempestRunner_OffersOnlyOtherAlliedUnitsInItsZone`, `TestCard_TempestRunner_OneLegalUnitIsTakenUnasked`, `TestCard_TempestRunner_ReadiedUnitMayBeChosen`, `TestCard_TempestRunner_RegroupsAnotherAlliedUnitInTheSameZone`, `TestCard_TempestRunner_SourceGoneStillRegroups`, `TestCard_TempestRunner_TargetThatLeftTheZoneIsNotReadied`, `TestCard_TempestRunner_TimeoutTakesTheFirstOption`, `TestCard_TempestRunner_ZoneLockedWhenTheRunnerMoves`
- `pkg/engine/cards_concordia_willbreaker_test.go` (1): `TestCard_WillBreaker_FaceDownScratchDoesNothing`
- `pkg/engine/cards_soulless_all_out_war_test.go` (7): `TestCard_AllOutWar_DiscardsTheHandAndAddsThatMuchPower`, `TestCard_AllOutWar_EmptyHandAddsNothingAndScratchesNothing`, `TestCard_AllOutWar_OffersEveryAlliedAssetAndAHeadquartersMayBeChosen`, `TestCard_AllOutWar_PaysThreeRequisitionAndThreeTactics`, `TestCard_AllOutWar_RegroupsOnlyAlliedScratchCompaniesInReserves`, `TestCard_AllOutWar_ScratchesXAndRegroupsThem`, `TestCard_AllOutWar_TargetGoneSkipsOnlyThePowerClause`
- `pkg/engine/cards_soulless_fire_for_effect_test.go` (4): `TestCard_FireForEffect_NotEnactableWithAnEmptyMainTheater`, `TestCard_FireForEffect_OneLegalTargetAsksNothing`, `TestCard_FireForEffect_TargetGoneStillGrants`, `TestCard_FireForEffect_TimeoutTakesTheFirstOption`
- `pkg/engine/cards_soulless_maneuvers_test.go` (30): `TestCard_ArmoredCharge_AlliedWardedUnitIsOffered`, `TestCard_ArmoredCharge_ArmorAddsToPrintedArmorAndLasts`, `TestCard_ArmoredCharge_HealNeverGoesBelowZero`, `TestCard_ArmoredCharge_NeedsAnAlliedMechanizedUnit`, `TestCard_ArmoredCharge_OffersOnlyAlliedMechanizedUnits`, `TestCard_ArmoredCharge_OneLegalUnitIsTakenUnasked`, `TestCard_ArmoredCharge_ReadiedUnitMayBeChosenAndStillHealsAndArmors`, `TestCard_ArmoredCharge_RegroupedUnitMayAttack`, `TestCard_ArmoredCharge_RegroupsHealsAndArmorsTheChosenUnit`, `TestCard_ArmoredCharge_TargetGoneDoesNothing`, `TestCard_ArmoredCharge_TimeoutTakesTheFirstOption`, `TestCard_ArmoredCharge_UnitTurnedFaceDownNotOffered`, `TestCard_BringItDown_DamagesTheOpposingHeadquarters`, `TestCard_BringItDown_DealsTwoToTheChosenAsset`, `TestCard_BringItDown_EnactableWithOnlyHeadquarters`, `TestCard_BringItDown_LethalDamageKills`, `TestCard_BringItDown_OffersEveryNonScratchAsset`, `TestCard_BringItDown_ResistantAndArmorApply`, `TestCard_BringItDown_TargetGoneDealsNothing`, `TestCard_BringItDown_UnitTurnedFaceDownNotOffered`, `TestCard_BringItDown_WardedOpposingAssetNotOffered`, `TestCard_VisionarysInsight_ChoosingNoneReadiesNothing`, `TestCard_VisionarysInsight_EnactableWithNoExhaustedAllyAndAsksNothing`, `TestCard_VisionarysInsight_OffersOnlyExhaustedAlliedAssets`, `TestCard_VisionarysInsight_OneOptionIsStillAsked`, `TestCard_VisionarysInsight_ReadiesAnExhaustedStructureOrHeadquarters`, `TestCard_VisionarysInsight_ReadiesTheChosenExhaustedAsset`, `TestCard_VisionarysInsight_RegroupedUnitMayAttack`, `TestCard_VisionarysInsight_TargetGoneDoesNothing`, `TestCard_VisionarysInsight_TimeoutPicksNone`
- `pkg/engine/cards_soulless_salvage_test.go` (7): `TestCard_InspiredSalvage_ChoosingNoneReturnsNothing`, `TestCard_InspiredSalvage_ChoosingOneReturnsOne`, `TestCard_InspiredSalvage_EnactableWithNoMechanizedCard`, `TestCard_InspiredSalvage_OneTargetLeftThePileTheOtherStillReturns`, `TestCard_InspiredSalvage_OnlyOwnMechanizedCardsOffered`, `TestCard_InspiredSalvage_ReturnsTwoChosenMechanizedCards`, `TestCard_InspiredSalvage_SameCardCannotBeChosenTwice`
- `pkg/engine/done_value_test.go` (6): `TestFR_KWD_002m_DoneValueReadsTheStepItNamesBack`, `TestFR_LAY_001_DoneValueAddsThatMuchPower`, `TestFR_MNV_001_DoneValueOfASkippedStepIsZero`, `TestFR_MOD_001_DiscardHandSizeDiscardsTheWholeHandUnasked`, `TestFR_MOD_001_DiscardHandSizeWithAnEmptyHandDiscardsNothing`, `TestFR_TGT_003_DoneValueStillCountsWhenTheTargetIsGone`

Five setup functions that are not tests change the same way: `deployPaid`, `fbScene`, `aowScene`, `ffeResolve` and `readinessOptions`. Every other test must pass unchanged.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
Edit with the file tool, file by file. "Every `X` becomes `Y`" means every occurrence in that file (a replace-all).

1. **`scenario_test.go`:** replace the whole `deployPaid` block (its two doc-comment lines through its closing `}`) with this, keeping the blank line after it:
   ```go
   // givePaid gives p the card c, sets p's pool to req Requisition and tac
   // Tactics, and returns its hand instance. It doesn't enact or deploy, so a test
   // can script its choices first.
   func (s *scene) givePaid(p PlayerID, c *Card, req, tac int) *Instance {
   	s.t.Helper()
   	inst := s.give(p, c)
   	s.setPool(p, req, tac)
   	return inst
   }

   // deployPaid gives p the card c, sets p's pool to req Requisition and tac
   // Tactics, deploys it from hand to zone z, and returns its hand instance.
   func (s *scene) deployPaid(p PlayerID, c *Card, z Zone, req, tac int) *Instance {
   	s.t.Helper()
   	inst := s.givePaid(p, c, req, tac)
   	s.do(Action{Kind: ActDeploy, Player: p, Card: inst.ID, Zone: z})
   	return inst
   }

   // handOf empties p's hand and gives p n known vanilla cards.
   func (s *scene) handOf(p PlayerID, n int) []*Instance {
   	s.g.Players[p].Hand = nil
   	out := make([]*Instance, n)
   	for i := range out {
   		out[i] = s.give(p, unit("Hand Card", 1, 1, ability.Keywords{}))
   	}
   	return out
   }
   ```
2. **`cards_path_fleshshaper_test.go`:** after `targetAsk`'s closing `}`, add a blank line and:
   ```go
   // enactAsk scripts a for player 0, enacts inst, and returns the one target
   // question put to seat 0.
   func enactAsk(t *testing.T, s *scene, inst *Instance, a Answer) Decision {
   	t.Helper()
   	s.script(0, a)
   	s.do(enactAction(inst))
   	return targetAsk(t, s)
   }
   ```
   so one blank line separates it from what followed `targetAsk`.
3. **Delete each wrapper below with its doc comment and the one blank line after its closing `}`**, then make the replace-all in each file it lists. In each `X becomes Y`, `s` stays `s` (one call reads `bidEnact(s2)`; see 3d).
   - a. `glEnact` in `cards_concordia_maneuvers_test.go`. Every `glEnact(s)` becomes `s.givePaid(0, s.card("Growing Legion"), 0, 1)`, in `cards_concordia_maneuvers_test.go`, `cards_concordia_nightmare_test.go`, `cards_concordia_outrigger_test.go` and `cards_concordia_willbreaker_test.go`.
   - b. `ffeEnact` in `cards_soulless_fire_for_effect_test.go`. Every `ffeEnact(s)` there (`ffeResolve`'s included) becomes `s.givePaid(0, s.card("Fire for Effect"), 0, 4)`.
   - c. `isEnact` in `cards_soulless_salvage_test.go`. Every `isEnact(s)` becomes `s.givePaid(0, s.card("Inspired Salvage"), 2, 2)`.
   - d. In `cards_soulless_maneuvers_test.go`, delete `bidEnact`, `bidAsk`, `acEnact`, `acAsk`, `viEnact` and `viAsk`, each with its doc comment and following blank line. Then, in that file:
     - `bidEnact(s2)` (one call) becomes `s2.givePaid(0, s2.card("Bring It Down"), 0, 1)`; every `bidEnact(s)` becomes `s.givePaid(0, s.card("Bring It Down"), 0, 1)`.
     - Every `acEnact(s)` becomes `s.givePaid(0, s.card("Armored Charge"), 0, 3)`.
     - Every `viEnact(s)` becomes `s.givePaid(0, s.card("Visionary's Insight"), 1, 1)`.
     - The three `d := bidAsk(t, s, inst)` become `d := enactAsk(t, s, inst, Answer{Picks: []int{0}})`.
     - The three `acAsk(t, s, acEnact(s))` calls become `d := enactAsk(t, s, s.givePaid(0, s.card("Armored Charge"), 0, 3), Answer{Picks: []int{0}})` (each line reads `d := acAsk(t, s, acEnact(s))` before the edit).
     - The one `d := viAsk(t, s, viEnact(s))` becomes `d := enactAsk(t, s, s.givePaid(0, s.card("Visionary's Insight"), 1, 1), Answer{})`.
4. **`filter_readiness_test.go`, `readinessOptions`:** its last three lines, `s.script(0, Answer{Picks: []int{0}})`, `s.do(enactAction(inst))` and `return targetAsk(t, s)`, become the one line `return enactAsk(t, s, inst, Answer{Picks: []int{0}})`. Its doc comment and the `inst := …` line stay.
5. **`cards_concordia_frostfire_test.go`:**
   - In `fbScene`, the two lines `m = s.give(0, s.card(fbName))` and `s.setPool(0, 0, 2)` become `m = s.givePaid(0, s.card(fbName), 0, 2)`.
   - Delete `fbDiscarded` (no doc comment) and the blank line after it.
   - Each of its 4 call lines, `fbDiscarded(t, s, m)` (one tab), becomes these three lines at the same indent:
     ```go
     	if !inDiscardPile(s.g.Players[0], m) {
     		t.Errorf("Frostfire Breath goes to its owner's discard pile after resolving (FR-MNV-001)")
     	}
     ```
6. **`cards_soulless_all_out_war_test.go`:**
   - Replace `aowScene`, `aowHand` and `aowDiscarded` (from `// aowScene has the real Maneuver…` through `aowDiscarded`'s closing `}`) with:
     ```go
     // aowScene gives player 0 a hand of n known cards, then the real Maneuver, and
     // sets the pool at R3 T3. It returns the n known cards.
     func aowScene(t *testing.T, n int) (s *scene, m *Instance, hand []*Instance) {
     	t.Helper()
     	s = newScene(t)
     	hand = s.handOf(0, n)
     	m = s.givePaid(0, s.card(aowName), 3, 3)
     	return s, m, hand
     }
     ```
     keeping the blank line before `func aowNoHandAsk`.
   - The callers (line numbers at 575a131f, before any edit):

     | Test | `aowScene` line becomes | Line deleted |
     | :--- | :--- | :--- |
     | `…DiscardsTheHandAndAddsThatMuchPower` (76) | `s, m, hand := aowScene(t, 3)` | 78 `hand := aowHand(s, 3)` |
     | `…ScratchesXAndRegroupsThem` (102) | `s, m, _ := aowScene(t, 2)` | 103 `aowHand(s, 2)` |
     | `…RegroupsOnlyAlliedScratchCompaniesInReserves` (147) | `s, m, _ := aowScene(t, 0)` | none |
     | `…EmptyHandAddsNothingAndScratchesNothing` (188) | `s, m, _ := aowScene(t, 0)` | none |
     | `…OffersEveryAlliedAssetAndAHeadquartersMayBeChosen` (209) | `s, m, _ := aowScene(t, 2)` | 220 `aowHand(s, 2)` |
     | `…TargetGoneSkipsOnlyThePowerClause` (234) | `s, m, hand := aowScene(t, 2)` | 236 `hand := aowHand(s, 2)` |
     | `…PaysThreeRequisitionAndThreeTactics` (275) | `s, m, _ := aowScene(t, 0)` | none |
   - Each of the 2 call lines `aowDiscarded(t, s, m)` (one tab) becomes these three lines:
     ```go
     	if !inDiscardPile(s.g.Players[0], m) {
     		t.Errorf("All-Out War goes to its owner's discard pile after resolving (FR-MNV-001)")
     	}
     ```
7. **`done_value_test.go`:** delete `dvHand` with its doc comment and the blank line after it. Every `dvHand(s, ` becomes `s.handOf(0, ` (7 calls; the rest of each call stays).
8. **`trunUnit`:** delete it from `cards_concordia_tempest_runner_test.go` with its doc comment and the blank line after it. Then, in that file and in `cards_concordia_enclave_test.go`:
   - every `trunUnit(s, Z, "N", true)` becomes `exhausted(s.put(0, Z, unit("N", 1, 5, ability.Keywords{})))` (29 calls: 19 in the runner file, 10 in the enclave file);
   - every `trunUnit(s, Z, "N", false)` becomes `s.put(0, Z, unit("N", 1, 5, ability.Keywords{}))` (5 calls: 2 and 3);

   keeping each call's zone `Z`, name `"N"` and any `x :=` before it.

Then run `go -C <worktree> tool task fmt`, and check every blob against the Inputs with `git -C <worktree> hash-object pkg/engine/<file>`. A blob that differs means an edit was missed or doubled; `git -C <worktree> diff -- pkg/engine/<file>` shows where.

## Commits
1. `test(T-0341): givePaid, enactAsk and handOf replace the per-Maneuver paid-enactment wrappers, for directive 196`, with Edits 1-8. It is the only commit besides the status commits, as in T-0326 and T-0328: every change is test code, so there is no implementation commit. No double quotes and no `#` in the message.

## Acceptance Cases (harness tasks only; written by the lead)
1. **No old helper is left in the code:** `git -C <worktree> grep -n -w -E 'glEnact|ffeEnact|bidEnact|isEnact|acEnact|viEnact|bidAsk|acAsk|viAsk|aowHand|dvHand|fbDiscarded|aowDiscarded|trunUnit' -- pkg cmd docs` finds nothing. Exit code 1 with no output is the pass.
2. **The shared helpers are used:** `git -C <worktree> grep -n -w -e givePaid -- pkg/engine` finds 57 lines; with `-e enactAsk`, 10 lines; with `-e handOf`, 10 lines.
3. **The same tests pass:** `go -C <worktree> test -list . ./pkg/engine/...` gives 1833 test names, as on the run branch, and `go -C <worktree> test ./...` passes.
4. `git -C <worktree> diff --stat autoloop/m3-wave-c HEAD` lists only the 15 files under Allowed Files and this task file.
5. `go -C <worktree> tool task sim-compare -- autoloop/m3-wave-c` passes.
6. `go -C <worktree> tool task check` passes.

## Allowed Files
- Tests, all in `pkg/engine` (no non-test file changes): `scenario_test.go`, `cards_path_fleshshaper_test.go`, `cards_concordia_maneuvers_test.go`, `cards_concordia_nightmare_test.go`, `cards_concordia_outrigger_test.go`, `cards_concordia_willbreaker_test.go`, `cards_soulless_fire_for_effect_test.go`, `cards_soulless_salvage_test.go`, `cards_soulless_maneuvers_test.go`, `filter_readiness_test.go`, `cards_concordia_frostfire_test.go`, `cards_soulless_all_out_war_test.go`, `done_value_test.go`, `cards_concordia_tempest_runner_test.go`, `cards_concordia_enclave_test.go`. The card test files change only to delete a helper and update the references to it, so under the D2.4 move exception they don't count toward the four-file limit.

## Done When
- [x] Edits 1-8 are committed as the one `test(T-0341): …` commit, and all 15 blobs match the Inputs
- [x] Cases 1-5 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-c` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-11-30 lead-architect: Wrote the task from board directive #196 (structural review 18, finding 1), which the user put first in wave C, before the *Consuming Earth* card task. Harness, tier flash: three shared helpers in place of fourteen per-card ones, in 15 test files, with no non-test change. The lead dry-ran the edits (Inputs) and recorded the two decisions the directive's text leaves open (`deployPaid` calls `givePaid`; `aowScene` takes the hand size). Status `ready` on `m3/autoloop-wave-c/T-0341-paid-enactment-setup`, from `autoloop/m3-wave-c`. Once this task is `done`, #196 is `applied` and wave C's shape tasks begin (survey §2 row C: G9 to G14; #182 and #187 apply in their cards' tasks).
- 2026-11-30 kernel-engineer: Applied Edits 1-8 across all 15 test files in `pkg/engine`:
  - `scenario_test.go`: added `givePaid` and `handOf`, refactored `deployPaid` to call `givePaid`.
  - `cards_path_fleshshaper_test.go`: added `enactAsk`.
  - Deleted `glEnact` in `cards_concordia_maneuvers_test.go` and migrated callers across 4 files to `givePaid`.
  - Deleted `ffeEnact` in `cards_soulless_fire_for_effect_test.go` and migrated callers to `givePaid`.
  - Deleted `isEnact` in `cards_soulless_salvage_test.go` and migrated callers to `givePaid`.
  - Deleted `bidEnact`, `bidAsk`, `acEnact`, `acAsk`, `viEnact`, `viAsk` in `cards_soulless_maneuvers_test.go` and migrated callers to `givePaid` and `enactAsk`.
  - In `filter_readiness_test.go`, migrated `readinessOptions` to `enactAsk`.
  - In `cards_concordia_frostfire_test.go`, migrated `fbScene` to `givePaid`, deleted `fbDiscarded`, and inlined the discard-pile assertions.
  - In `cards_soulless_all_out_war_test.go`, updated `aowScene` to accept hand size and call `handOf` + `givePaid`, deleted `aowHand` and `aowDiscarded`, and inlined discard assertions.
  - In `done_value_test.go`, deleted `dvHand` and migrated callers to `handOf`.
  - Deleted `trunUnit` in `cards_concordia_tempest_runner_test.go` and migrated 34 callers in that file and `cards_concordia_enclave_test.go` to `exhausted(s.put(...))` or `s.put(...)`.
  - All 15 blob hashes match the Inputs byte-for-byte: `scenario_test.go` (328f990), `cards_path_fleshshaper_test.go` (2c06722), `cards_concordia_maneuvers_test.go` (2ae476a), `cards_concordia_nightmare_test.go` (22754c9), `cards_concordia_outrigger_test.go` (1379771), `cards_concordia_willbreaker_test.go` (6b58b00), `cards_soulless_fire_for_effect_test.go` (ac241ac), `cards_soulless_salvage_test.go` (ee829d0), `cards_soulless_maneuvers_test.go` (a579bc3), `filter_readiness_test.go` (c811dc8), `cards_concordia_frostfire_test.go` (e425413), `cards_soulless_all_out_war_test.go` (2174621), `done_value_test.go` (c0f3df1), `cards_concordia_tempest_runner_test.go` (6b0d6ba), `cards_concordia_enclave_test.go` (c182538).
  - Committed edits as `test(T-0341): givePaid, enactAsk and handOf replace the per-Maneuver paid-enactment wrappers, for directive 196` (15a1a708).
  - Acceptance Cases & Done When verification:
    - Case 1: `git grep -n -w -E 'glEnact|ffeEnact|bidEnact|isEnact|acEnact|viEnact|bidAsk|acAsk|viAsk|aowHand|dvHand|fbDiscarded|aowDiscarded|trunUnit' -- pkg cmd docs` exited with code 1 and no output (pass).
    - Case 2: `git grep -n -w -e givePaid -- pkg/engine` returned 57 lines; `-e enactAsk` returned 10 lines; `-e handOf` returned 10 lines (pass).
    - Case 3: `go test -list . ./pkg/engine/...` returned 1833 test names, matching the run branch. `go test ./...` passed.
    - Case 4: `git diff --stat autoloop/m3-wave-c HEAD` lists only the 15 Allowed Files and the task file (16 files).
    - Case 5: `go tool task sim-compare -- autoloop/m3-wave-c` passed with `[PASS] starter and stress sims match autoloop/m3-wave-c byte for byte, exit codes included`.
    - Case 6: `go tool task check` passed cleanly (fmt-check, vet, all tests, cardtown lint --all).
  - Status moved to `review`.
- 2026-11-30 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-c` as 6970534c, status `done`. Directive #196 is `applied`.
  - Scope: 0055f4d9 and 941fc63c change only this file. 15a1a708 (`test(T-0341)`, the only code commit, as Commits asks) changes only the 15 test files under Allowed Files, and all 15 blobs are the lead's dry-run blobs. No non-test file changes. Case 1's grep for the fourteen old names exits 1 with no output: no alias or wrapper keeps one.
  - Checks, re-run in a scratch worktree of the task branch: `go test -list . ./pkg/engine/...` gives 1833 tests, as on the run branch. The dry run's lead mutant (`givePaid` setting Tactics to 0) fails 76 tests on the same blobs.
  - Gates: `go tool task check` exit 0; `go tool task sim` exit 0; `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`.

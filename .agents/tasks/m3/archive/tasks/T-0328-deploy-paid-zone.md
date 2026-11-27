---
id: T-0328
title: "`deployPaid` takes a zone, and replaces `hoDeploy`, `stormDeployCard` and the inline paid deploys (directive #195; wave B harness, flash)"
kind: harness
tier: flash
wave: B (board directive #195, after #194; design note Deliverable 5a)
status: done
branch: m3/autoloop-wave-b/T-0328-deploy-paid-zone
depends_on: [T-0327]
claims: [func:scene.deployPaid]
cards: []
requirements: []
---

## Goal
A card test that gives a card, sets the pool and deploys it has one helper, for either zone. After this task, `(s *scene) deployPaid(p PlayerID, c *Card, z Zone, req, tac int) *Instance` in `scenario_test.go` deploys to `z`. Its 69 callers pass `ZoneReserves` (ADR 0007: no second name). `hoDeploy` and `stormDeployCard` are deleted, and their callers use `deployPaid`. `stormDeploy` keeps its name and calls `deployPaid`. The 13 inline `give` / `setPool` / `ActDeploy` sequences that end in `s.do` become `deployPaid` calls. *Echoing Nightmare*'s `watcher` closure becomes `cardWithTrigger`, and *Mobile Armory*'s inline choose-then-activate pair becomes `activateChoosing`. Only test files change: the same 1726 test names pass, and the sims are byte-identical.

## Inputs
- Board directive #195 (structural review 17, finding 2), approved by the user 2026-11-27, `open: before the next Deliverables task`; the user put it in wave B after #194 (T-0327, `done`) and before the first wave B shape task (#186). Design note `docs/architecture/m3-full-catalog.md` Deliverable 5a.
- The code, at `autoloop/m3-wave-b` fea871b2 (all in `pkg/engine`):
  - `deployPaid` at `scenario_test.go:105-113`, deploying to `ZoneReserves`.
  - `hoDeploy` at `cards_concordia_outrigger_test.go:14-23`, with 4 callers: lines 28 and 68 (`c := hoDeploy(s, 2)`), 102 and 120 (`hoDeploy(s, 2)`).
  - `stormDeploy` at `cards_concordia_stormbolt_test.go:35-40` calls `stormDeployCard` (lines 42-50), which has one other caller, line 154.
  - The `watcher` closure at `cards_concordia_nightmare_test.go:312-322`, used at lines 327 and 339; `cardWithTrigger` at `scenario_test.go:188-198` has the same body.
  - The inline pair `chooseAsset(s, m)` / `s.do(activate(m, 0))` at `cards_soulless_armory_test.go:143-144`; `activateChoosing` at `cards_path_maneuvers_test.go:37-41`.
- **Inline sequences left as they are (lead decisions):**
  - Every sequence that ends in `s.reject(...)` (about 25 in the wave A card test files): `deployPaid` calls `s.do`, which fails the test on a rejected action, so those tests need the hand instance for the rejected action.
  - `TestCard_HurricaneOutrigger_TwoDeploysStack` (`cards_concordia_outrigger_test.go:130-134`): it gives both cards and then pays one pool of R4 for both deploys, which is not one paid deploy.
  - `TestCard_StormboltRay_RedeployedIsNew` (`cards_concordia_stormbolt_test.go:410-411`): the card is already in hand from the activation, with no `give`.
  - `deployFromHand` (`trigger_test.go`) and `deployTo` (`heal_armor_test.go`) and their callers, as the directive says.
- Old names under `.agents/` (the board's #195 row, archived task files, the structural reviews) are history and stay as written.
- Rulings that apply: none. No behavior changes, and no non-test file changes.
- **Expected output difference:** none. `go tool task sim-compare -- autoloop/m3-wave-b` passes, and `go test -list . ./pkg/engine/...` still gives 1726 names.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at fea871b2: `gofmt -l` clean, `go vet` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`, 1726 tests. Lead mutant: `deployPaid` ignoring `z` (always `ZoneReserves`) fails 19 tests. Resulting blobs (`git hash-object`, first seven characters): `scenario_test.go` 7b683d8, `cards_concordia_nightmare_test.go` 6e11086, `cards_concordia_outrigger_test.go` b36bbf3, `cards_concordia_stormbolt_test.go` 3941ab3, `cards_concordia_tempest_ray_test.go` df504af, `cards_concordia_willbreaker_test.go` 903bb6f, `cards_soulless_armory_test.go` f275c38, `cards_soulless_conscript_test.go` 1ec86f4, `cards_soulless_culverin_test.go` b08f216, `cards_soulless_earthshaker_test.go` daa14c0, `cards_soulless_eye_test.go` 6eaf903, `cards_soulless_hellfire_test.go` 0a2f6dc, `cards_soulless_macrocannon_test.go` 76fc6d6, `cards_soulless_max8_test.go` 66f1069, `cards_soulless_refiner_test.go` 31198f2.

## Tests
No test is added or removed. These 80 existing tests are authorized edits (D2.4). Each changes only by the Edits below: a call gains a zone argument, or a deleted helper, closure or inline sequence becomes a call to a shared helper with the same card, zone and pool.
- `pkg/engine/cards_concordia_nightmare_test.go` (11): `TestCard_EchoingNightmare_ControlledUnitGoesToItsOwnersHand`, `TestCard_EchoingNightmare_EntersReservesAsSixTwo`, `TestCard_EchoingNightmare_MoveFiresMovesHooks`, `TestCard_EchoingNightmare_MovedNightmareMayAttack`, `TestCard_EchoingNightmare_NoTargetStaysInReserves`, `TestCard_EchoingNightmare_OnlyOpposingMainTheaterUnitsOffered`, `TestCard_EchoingNightmare_ReturnsTheUnitAndMoves`, `TestCard_EchoingNightmare_SourceGoneStillReturns`, `TestCard_EchoingNightmare_TargetGoneNoMove`, `TestCard_EchoingNightmare_TargetLeftTheMainTheaterNoMove`, `TestCard_EchoingNightmare_WardedUnitNotOffered`
- `pkg/engine/cards_concordia_outrigger_test.go` (6): `TestCard_HurricaneOutrigger_EntersReservesAsTwoOne`, `TestCard_HurricaneOutrigger_ExpiresAtEndOfTurn`, `TestCard_HurricaneOutrigger_HeadquartersAttacksForFour`, `TestCard_HurricaneOutrigger_HeadquartersGetsOnePower`, `TestCard_HurricaneOutrigger_OpponentsOutriggerBoostsTheirHeadquarters`, `TestCard_HurricaneOutrigger_SourceGoneStillBoosts`
- `pkg/engine/cards_concordia_stormbolt_test.go` (2): `TestCard_StormboltRay_DealsThreeToEachKind`, `TestCard_StormboltRay_SourceGoneStillDeals`
- `pkg/engine/cards_concordia_tempest_ray_test.go` (2): `TestCard_TempestCityRay_EntersMainTheaterAsZeroEight`, `TestCard_TempestCityRay_MayActivateTheTurnItDeploys`
- `pkg/engine/cards_concordia_willbreaker_test.go` (1): `TestCard_WillBreaker_SourceGoneStillKills`
- `pkg/engine/cards_soulless_armory_test.go` (3): `TestCard_MobileArmory_AloneInItsZoneBuffsItselfWithoutAsking`, `TestCard_MobileArmory_EntersEitherZoneAsOneThree`, `TestCard_MobileArmory_MayActivateTheTurnItDeploys`
- `pkg/engine/cards_soulless_conscript_test.go` (10): `TestCard_ConscriptRifles_AloneDealsOneToItself`, `TestCard_ConscriptRifles_DealsOneToTheChosenUnit`, `TestCard_ConscriptRifles_EntersReservesAsTwoTwo`, `TestCard_ConscriptRifles_LethalDamageKills`, `TestCard_ConscriptRifles_OffersEveryNonScratchUnit`, `TestCard_ConscriptRifles_ResistantAndArmorApply`, `TestCard_ConscriptRifles_SourceGoneStillDeals`, `TestCard_ConscriptRifles_TargetGoneDealsNothing`, `TestCard_ConscriptRifles_UnitTurnedFaceDownNotOffered`, `TestCard_ConscriptRifles_WardedOpposingUnitNotOffered`
- `pkg/engine/cards_soulless_culverin_test.go` (12): `TestCard_CulverinBrigade_ArmorAbsorbs`, `TestCard_CulverinBrigade_DealsOneToEachOfTwoChosen`, `TestCard_CulverinBrigade_EntersReservesAsFiveFour`, `TestCard_CulverinBrigade_LethalDamageKills`, `TestCard_CulverinBrigade_MayChooseNone`, `TestCard_CulverinBrigade_MayChooseOne`, `TestCard_CulverinBrigade_OffersEveryOpposingAsset`, `TestCard_CulverinBrigade_OneTargetGoneTheOtherStillTakesOne`, `TestCard_CulverinBrigade_OnlyTheHeadquartersStillAsks`, `TestCard_CulverinBrigade_SourceGoneStillDeals`, `TestCard_CulverinBrigade_TargetGainsWardDealsNothingToIt`, `TestCard_CulverinBrigade_TimeoutChoosesNone`
- `pkg/engine/cards_soulless_earthshaker_test.go` (12): `TestCard_EarthshakerColossus_AloneStillAsks`, `TestCard_EarthshakerColossus_ArmorAbsorbs`, `TestCard_EarthshakerColossus_DefendingDoesNotTrigger`, `TestCard_EarthshakerColossus_DeployDamagesTheOpposingHeadquarters`, `TestCard_EarthshakerColossus_DeployDealsTwoToTheChosenAsset`, `TestCard_EarthshakerColossus_DeployOffersEveryNonScratchAsset`, `TestCard_EarthshakerColossus_EntersReservesAsSixSeven`, `TestCard_EarthshakerColossus_LethalDamageKills`, `TestCard_EarthshakerColossus_SourceGoneStillDeals`, `TestCard_EarthshakerColossus_TargetGoneDealsNothing`, `TestCard_EarthshakerColossus_TimeoutTakesTheFirstOption`, `TestCard_EarthshakerColossus_UnitTurnedFaceDownNotOffered`
- `pkg/engine/cards_soulless_eye_test.go` (2): `TestCard_VisionarysEye_EntersReservesAsOneOne`, `TestCard_VisionarysEye_MarchesThenAttacksAndDraws`
- `pkg/engine/cards_soulless_hellfire_test.go` (1): `TestCard_HellfireArmorers_HasWard`
- `pkg/engine/cards_soulless_macrocannon_test.go` (2): `TestCard_DolusMacrocannon_EntersMainTheaterAsTwoSix`, `TestCard_DolusMacrocannon_MayActivateTheTurnItDeploys`
- `pkg/engine/cards_soulless_max8_test.go` (14): `TestCard_MAX8AutonomousWarsuit_AlliedWardedUnitIsOffered`, `TestCard_MAX8AutonomousWarsuit_ArmorAbsorbsAndHealLeavesArmor`, `TestCard_MAX8AutonomousWarsuit_AsksTwoSlotsDamageFirst`, `TestCard_MAX8AutonomousWarsuit_CanDamageItself`, `TestCard_MAX8AutonomousWarsuit_CanHealAHeadquarters`, `TestCard_MAX8AutonomousWarsuit_DamageTargetGoneStillHeals`, `TestCard_MAX8AutonomousWarsuit_EntersReservesAsFourSeven`, `TestCard_MAX8AutonomousWarsuit_HealNeverGoesBelowZero`, `TestCard_MAX8AutonomousWarsuit_HealTargetGoneStillDamages`, `TestCard_MAX8AutonomousWarsuit_HealsAnotherAssetLethallyDamagedOneDies`, `TestCard_MAX8AutonomousWarsuit_SameAssetForBothTakesTwoThenHealsTwo`, `TestCard_MAX8AutonomousWarsuit_ScratchCompanyCanBeKilled`, `TestCard_MAX8AutonomousWarsuit_SourceGoneStillResolves`, `TestCard_MAX8AutonomousWarsuit_TimeoutTakesTheFirstOptionForEach`
- `pkg/engine/cards_soulless_refiner_test.go` (2): `TestCard_DolusRefiner_EntersMainTheaterAsZeroNine`, `TestCard_DolusRefiner_MayActivateTheTurnItDeploys`

Three setup functions that are not tests change the same way: `stormDeploy` (`cards_concordia_stormbolt_test.go`), `wbDeploy` (`cards_concordia_willbreaker_test.go`) and `ecAttackScene` (`cards_soulless_earthshaker_test.go`). Every other test must pass unchanged.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
1. **`pkg/engine/scenario_test.go`, `deployPaid`:** in its doc comment, `deploys it from hand to Reserves,` becomes `deploys it from hand to zone z,`. The signature becomes `func (s *scene) deployPaid(p PlayerID, c *Card, z Zone, req, tac int) *Instance {`, and its `s.do` line becomes `s.do(Action{Kind: ActDeploy, Player: p, Card: inst.ID, Zone: z})`. Nothing else in the file changes.
2. **Every existing call gains `ZoneReserves`:** `X.deployPaid(P, C, R, T)` becomes `X.deployPaid(P, C, ZoneReserves, R, T)`, keeping each call's receiver (`s` or `s2`), card argument and any assignment as written. There are 69 calls: nightmare 13, willbreaker 2, conscript 12, culverin 12, earthshaker 13, hellfire 1, max8 16.
3. **`pkg/engine/cards_concordia_outrigger_test.go`:** delete `hoDeploy` with its two doc-comment lines and the blank line after its closing `}`. Its callers become:
   - `c := hoDeploy(s, 2)` (lines 28 and 68) becomes two lines: `c := s.card("Hurricane Outrigger")`, then `s.deployPaid(0, c, ZoneReserves, 2, 0)`.
   - `hoDeploy(s, 2)` (lines 102 and 120) becomes `s.deployPaid(0, s.card("Hurricane Outrigger"), ZoneReserves, 2, 0)`.
4. **`pkg/engine/cards_concordia_stormbolt_test.go`:** `stormDeploy`'s line `return stormDeployCard(s, s.card("Stormbolt Ray"), req, tac, zone)` becomes two lines: `c := s.card("Stormbolt Ray")`, then `return c, s.deployPaid(0, c, zone, req, tac)`. Its doc comment and signature stay. Delete `stormDeployCard` with its two doc-comment lines and the blank line before them (the one after `stormDeploy`'s closing `}`), so one blank line separates `stormDeploy` from the `// stormRay is …` comment. Line 154, `stormDeployCard(s, c, 3, 0, ZoneMainTheater)`, becomes `s.deployPaid(0, c, ZoneMainTheater, 3, 0)`.
5. **The 13 inline paid deploys.** Each is three lines in this form, at the line given for its `give`:
   ```go
   inst := X.give(P, C)
   X.setPool(P, R, T)
   X.do(Action{Kind: ActDeploy, Player: P, Card: inst.ID, Zone: Z})
   ```
   and becomes the one line `X.deployPaid(P, C, Z, R, T)`. Only `cards_concordia_outrigger_test.go:179` keeps the assignment, as `inst := s.deployPaid(0, c, ZoneReserves, 2, 0)`, because its test reads `inst` later. In the other 12, `inst` is not read again, and keeping `inst :=` fails `go vet` with `declared and not used`.

   | File:line (`give`) | New line |
   | :--- | :--- |
   | `cards_concordia_outrigger_test.go:145` | `s.deployPaid(1, c, ZoneReserves, 2, 0)` |
   | `cards_concordia_outrigger_test.go:179` | `inst := s.deployPaid(0, c, ZoneReserves, 2, 0)` |
   | `cards_concordia_stormbolt_test.go:301` | `s.deployPaid(0, c, ZoneMainTheater, 3, 0)` |
   | `cards_concordia_tempest_ray_test.go:48` | `s.deployPaid(0, c, ZoneMainTheater, 5, 0)` |
   | `cards_concordia_tempest_ray_test.go:305` | `s.deployPaid(0, c, ZoneMainTheater, 5, 2)` |
   | `cards_soulless_armory_test.go:36` (two tabs, inside the `for` loop) | `s.deployPaid(0, c, z, 3, 0)` |
   | `cards_soulless_armory_test.go:208` | `s.deployPaid(0, c, ZoneMainTheater, 3, 0)` |
   | `cards_soulless_eye_test.go:40` | `s.deployPaid(0, c, ZoneReserves, 1, 0)` |
   | `cards_soulless_eye_test.go:92` | `s.deployPaid(0, c, ZoneReserves, 1, 0)` |
   | `cards_soulless_macrocannon_test.go:29` | `s.deployPaid(0, c, ZoneMainTheater, 4, 0)` |
   | `cards_soulless_macrocannon_test.go:249` | `s.deployPaid(0, c, ZoneMainTheater, 5, 0)` |
   | `cards_soulless_refiner_test.go:54` | `s.deployPaid(0, c, ZoneMainTheater, 4, 0)` |
   | `cards_soulless_refiner_test.go:294` | `s.deployPaid(0, c, ZoneMainTheater, 4, 0)` |

   Line numbers are at fea871b2, before any edit; edit each file from the bottom up, or find each sequence by its test name in the Tests list.
6. **`pkg/engine/cards_concordia_nightmare_test.go`, `TestCard_EchoingNightmare_MoveFiresMovesHooks`:** delete the `watcher := func(s *scene) *Card {` closure (lines 312-322) and the blank line after it, so `// Covers: SVY-R1, FR-ZON-002` is followed directly by `s := newScene(t)`. `c := watcher(s)` becomes `c := s.cardWithTrigger("Echoing Nightmare", ability.Trigger{Hook: ability.HookMoves, Effect: steps(armorSelf(1))})`, and `c2 := watcher(s2)` becomes `c2 := s2.cardWithTrigger("Echoing Nightmare", ability.Trigger{Hook: ability.HookMoves, Effect: steps(armorSelf(1))})`. The `deployPaid` lines after them change only by Edit 2.
7. **`pkg/engine/cards_soulless_armory_test.go`, `TestCard_MobileArmory_AloneInItsZoneBuffsItselfWithoutAsking`:** the two lines `chooseAsset(s, m)` and `s.do(activate(m, 0))` (lines 143-144) become the one line `activateChoosing(s, m, m)`.

Edit with the file tool, file by file. Then run `go -C <worktree> tool task fmt`, and check every blob against the Inputs with `git -C <worktree> hash-object pkg/engine/<file>`. A blob that differs means an edit was missed or doubled; `git -C <worktree> diff -- pkg/engine/<file>` shows where.

## Commits
1. `test(T-0328): deployPaid takes a zone and replaces hoDeploy and stormDeployCard, for directive 195`, with Edits 1-7. It is the only commit besides the status commits, as in T-0326: every change is test code, so there is no implementation commit. No double quotes and no `#` in the message.

## Acceptance Cases (harness tasks only; written by the lead)
1. **No old helper is left in the code:** `git -C <worktree> grep -n -w -e hoDeploy -e stormDeployCard -- pkg cmd docs` finds nothing. Exit code 1 with no output is the pass.
2. **The shared helpers are used:** `git -C <worktree> grep -n -w -e deployPaid -- pkg/engine` finds 90 lines (the doc comment, the `func` line and 88 calls); with `-e cardWithTrigger`, 14 lines; with `-e activateChoosing`, 22 lines.
3. **Every call names a zone:** `git -C <worktree> grep -n -E 'deployPaid\([0-9], [^,]+, [0-9]+, [0-9]+\)' -- pkg/engine` finds nothing (exit code 1). On the run branch it finds the 69 old calls.
4. **The same tests pass:** `go -C <worktree> test -list . ./pkg/engine/...` gives 1726 test names, as on the run branch, and `go -C <worktree> test ./...` passes.
5. `git -C <worktree> diff --stat autoloop/m3-wave-b HEAD` lists only the 15 files under Allowed Files and this task file.
6. `go -C <worktree> tool task sim-compare -- autoloop/m3-wave-b` passes.
7. `go -C <worktree> tool task check` passes.

## Allowed Files
- Tests, all in `pkg/engine` (no non-test file changes): `scenario_test.go`, `cards_concordia_nightmare_test.go`, `cards_concordia_outrigger_test.go`, `cards_concordia_stormbolt_test.go`, `cards_concordia_tempest_ray_test.go`, `cards_concordia_willbreaker_test.go`, `cards_soulless_armory_test.go`, `cards_soulless_conscript_test.go`, `cards_soulless_culverin_test.go`, `cards_soulless_earthshaker_test.go`, `cards_soulless_eye_test.go`, `cards_soulless_hellfire_test.go`, `cards_soulless_macrocannon_test.go`, `cards_soulless_max8_test.go`, `cards_soulless_refiner_test.go`. The card test files change only to update references to `deployPaid`'s new signature or to delete a helper and update the references to it, so under the D2.4 move exception they don't count toward the four-file limit.

## Done When
- [x] Edits 1-7 are committed as the one `test(T-0328): …` commit
- [x] Cases 1-6 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-b` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-11-27 lead-architect: Wrote the task from board directive #195 (structural review 17, finding 2), the second of the two directives the user put first in wave B (design note Deliverable 5a). Harness, tier flash: `deployPaid` gains a zone, two helpers, a closure and 13 inline sequences give way to the shared helpers, in 15 test files, with no non-test change. The lead dry-ran the edits (Inputs) and recorded which inline sequences stay and why. Status `ready` on `m3/autoloop-wave-b/T-0328-deploy-paid-zone`, from `autoloop/m3-wave-b`. Once this task is `done`, #186 is the next directive, `open: before` the first wave B shape task.
- 2026-11-27 kernel-engineer: Implemented directive #195 harness edits across 15 test files:
  - `(s *scene) deployPaid(p PlayerID, c *Card, z Zone, req, tac int) *Instance` takes zone `z` and deploys to `z`.
  - All 69 existing calls updated to pass `ZoneReserves`.
  - Deleted `hoDeploy` in `cards_concordia_outrigger_test.go` and replaced its 4 callers with `deployPaid`.
  - `stormDeploy` calls `deployPaid`; deleted `stormDeployCard` and updated line 154 to call `deployPaid`.
  - 13 inline give/setPool/ActDeploy sequences replaced with `deployPaid` calls (keeping `inst :=` only where used at outrigger line 179).
  - Replaced `watcher` closure in `cards_concordia_nightmare_test.go` with `cardWithTrigger`.
  - Replaced inline choose/activate pair in `cards_soulless_armory_test.go` with `activateChoosing`.
  - Confirmed all 15 git object hashes match the lead dry-run blobs:
    scenario_test.go (7b683d8), cards_concordia_nightmare_test.go (6e11086), cards_concordia_outrigger_test.go (b36bbf3), cards_concordia_stormbolt_test.go (3941ab3), cards_concordia_tempest_ray_test.go (df504af), cards_concordia_willbreaker_test.go (903bb6f), cards_soulless_armory_test.go (f275c38), cards_soulless_conscript_test.go (1ec86f4), cards_soulless_culverin_test.go (b08f216), cards_soulless_earthshaker_test.go (daa14c0), cards_soulless_eye_test.go (6eaf903), cards_soulless_hellfire_test.go (0a2f6dc), cards_soulless_macrocannon_test.go (76fc6d6), cards_soulless_max8_test.go (66f1069), cards_soulless_refiner_test.go (31198f2).
  - Committed as `test(T-0328): deployPaid takes a zone and replaces hoDeploy and stormDeployCard, for directive 195` (commit d71c3f9d).
  - Acceptance verification:
    - Case 1: `git grep -n -w -e hoDeploy -e stormDeployCard -- pkg cmd docs` -> exit code 1 (no matches).
    - Case 2: `git grep -c -w -e deployPaid -- pkg/engine` -> 90 lines; `-e cardWithTrigger` -> 14 lines; `-e activateChoosing` -> 22 lines.
    - Case 3: `git grep -n -E 'deployPaid\([0-9], [^,]+, [0-9]+, [0-9]+\)' -- pkg/engine` -> exit code 1 (no matches).
    - Case 4: `go test -list . ./pkg/engine/...` -> 1726 tests, all passed.
    - Case 5: `git diff --stat autoloop/m3-wave-b HEAD` -> only 15 allowed test files and task file modified.
    - Case 6: `go tool task sim-compare -- autoloop/m3-wave-b` -> `[PASS]` starter and stress sims match autoloop/m3-wave-b byte for byte.
    - Gate: `go tool task check` -> exit 0 (gofmt, go vet, all package tests, cardtown lint --all passed cleanly).
  Status moved to `review`.
- 2026-11-27 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as 1fd23006, status `done`. Directive #195 is `applied`.
  - Scope: 78ec95cc and 1bc68f89 change only this file. d71c3f9d (`test(T-0328)`, the only code commit, as Commits asks) changes only the 15 test files under Allowed Files, and all 15 blobs are the lead's dry-run blobs. No non-test file changes. `hoDeploy` and `stormDeployCard` are gone with no alias or wrapper: case 1's grep exits 1 with no output.
  - Checks, re-run in a scratch worktree of the task branch: `go test -list . ./pkg/engine/...` gives 1726 tests, as on the run branch. The dry run's lead mutant (`deployPaid` ignoring `z`) fails 19 tests on the same blobs.
  - Gates: `go tool task check` exit 0; `go tool task sim` clean (P0 58.5% / P1 39.5% / draws 2.0%, unchanged); `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`.

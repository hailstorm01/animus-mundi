---
id: T-0357
title: "`atPlace` is the one way a test acts at a placement; `cathOnPlace`, `rbOnPlace` and `dreadMoves` go (directive #204; wave C cleanup harness, flash)"
kind: harness
tier: flash
wave: D (board directive #204, wave C cleanup, open before the next Deliverables task; design note Deliverable 5)
status: done
branch: m3/autoloop-wave-d/T-0357-at-place
depends_on: [T-0356]
claims: [func:scene.atPlace]
cards: []
requirements: []
---

## Goal
A test that destroys, moves or changes something "in response", once an item is placed on the stack and before it resolves, has one helper: `(s *scene) atPlace(match func(Event) bool, f func())` in `scenario_test.go`. It makes the game's observer a recorder that runs `f` once, at the first place event that `match` accepts (a nil `match` accepts any). The 27 inline copies and per-card helpers below call it, and `cathOnPlace`, `rbOnPlace` and `dreadMoves` are deleted with no old name kept (ADR 0007). Only test files change: the same 1914 test names pass, and the sims are byte-identical.

## Inputs
- Board directive #204 (structural review 19, finding 4), approved by the user 2026-12-02: wave C cleanup, after #203 (T-0356, done), before wave D's first task. Wave D's *Light of the World Soul* and wave E's *Rage's Wake* have destroyed-in-response cases and call `atPlace` instead of writing their own.
- The code, at `autoloop/m3-wave-d` 9087fed0, all in `pkg/engine`: `recorder` at `events_test.go:20-39`; `eventsOfKind` at `events_test.go:137`; `EventPlace` (`"place"`) at `events.go:263`; `stormKill` at `cards_concordia_stormbolt_test.go:53`.
- **Lead decisions beyond the directive's text:**
  - **Five more copies.** The review's list missed five exact copies of the same two forms, which a later test would copy as readily: form (a) in `grant_keyword_test.go:248` and `health_value_test.go:99` (wave C, T-0342), form (b) in `done_value_test.go:162`, `filter_bound_test.go:134` (wave C, T-0343) and `if_killed_test.go:187`. They change the same way.
  - **`rbOnPlace` becomes `rbSourced`, a matcher.** The Brawler's place events are its trigger's, matched by source while the Brawler is on the battlefield; that lookup is the Brawler tests' own, not the shared act-once scheme, so it stays in its file as a `func(Event) bool` that `atPlace` takes.
  - **The `s.alive(u)` guards go.** In form (b) the guard only made the action happen once; `atPlace` runs `f` once.
  - Left as they are, as the directive says, or because they act at *every* matching place rather than once, or record rather than act: `activated_test.go`, `deploy_cost_test.go`, `combat_kill_test.go:144`, `cards_animus_veil_test.go`, `cards_animus_apostle_test.go:146`, `aggressive_item_test.go`, `cards_path_dancers_test.go`, `cards_path_phalanx_test.go`, `pile_target_test.go`'s `ptPlaceHook`, `cards_concordia_frostfire_test.go:201`, `cards_concordia_soulwhip_test.go:148`, `filter_readiness_test.go:117`, and the loops that read the log after the fact.
- Old names under `.agents/` (the board's #204 row, the structural review, archived task files) are history and stay as written.
- Rulings that apply: none. No behavior changes, and no non-test file changes.
- **Expected output difference:** none. `go tool task sim-compare -- autoloop/m3-wave-d` passes, and `go test -list . ./pkg/engine/...` still gives 1914 names.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at 9087fed0: `gofmt -l` clean, `go vet` clean, `go tool task check` exit 0, `go test ./...` exit 0, `go tool task sim-compare -- autoloop/m3-wave-d` `[PASS]`, 1914 tests. Lead mutants: `atPlace` never calling `f` fails 27 tests; ignoring `match` fails `TestCard_RedlinedBrawler_GoneBrawlerStillDiscards`. Resulting blobs (`git hash-object`, first seven characters): `scenario_test.go` 8d34686, `cards_concordia_cathedral_test.go` 1388451, `cards_soulless_brawler_test.go` 85e072d, `cards_concordia_dread_manifestation_test.go` 6af8c04, `cards_concordia_consuming_earth_test.go` be78662, `cards_concordia_lightbringer_test.go` 1fd8fdf, `cards_concordia_frostfire_test.go` d3fc64a, `cards_soulless_all_out_war_test.go` 4e6ab10, `cards_soulless_fire_for_effect_test.go` 7d30032, `cards_soulless_maneuvers_test.go` ba816dd, `cards_concordia_soulwhip_test.go` b927b7a, `dealer_test.go` 5c0022a, `done_value_test.go` a1ca78c, `filter_bound_test.go` 47fa389, `if_killed_test.go` 8059d84, `cards_animus_mutation_swell_test.go` a61fd39, `cards_animus_rhapsodys_hollow_test.go` c163ee6, `cards_concordia_regrowth_test.go` 96cbf1d, `cards_path_battle_trance_test.go` 984707a, `cards_soulless_salvage_test.go` 1807c18, `deploy_free_test.go` 1388331, `grant_keyword_test.go` 95b272e, `health_value_test.go` dd39a7e.

## Tests
No test is added or removed. These 26 existing tests are authorized edits (D2.4). Each changes only by the Edits below: its own recorder becomes an `atPlace` call with the same match and the same action, or a `dreadMoves(s)` call becomes `eventsOfKind(s.g.Log, EventMove)`.
- `cards_animus_mutation_swell_test.go`: `TestCard_MutationSwell_GoneTargetSkippedOtherDeploys`
- `cards_animus_rhapsodys_hollow_test.go`: `TestCard_RhapsodysHollow_TargetLeftMainTheaterBeforeResolution`
- `cards_concordia_cathedral_test.go`: `TestCard_CathedralOfSelf_ReadsItsHealthAsTheAbilityResolves` (and the setup function `cathDamagedAtPlace`)
- `cards_concordia_consuming_earth_test.go`: `TestCard_ConsumingEarth_TargetIllegalWhenTheYieldDropsBeforeResolution`
- `cards_concordia_dread_manifestation_test.go`: `TestCard_DreadManifestation_DeclinedOrTimedOutMovesNothing`, `TestCard_DreadManifestation_KillingAStructureDoesNotTrigger`
- `cards_concordia_frostfire_test.go`: `TestCard_FrostfireBreath_TargetGoneDoesNothing`
- `cards_concordia_lightbringer_test.go`: `TestCard_SandstormLightbringer_TargetGoneMovesNothing`
- `cards_concordia_regrowth_test.go`: `TestCard_LeylineRegrowth_TargetLeftThePileStillDraws`
- `cards_concordia_soulwhip_test.go`: `TestCard_SoulWhip_DealerGoneDealsNothing`, `TestCard_SoulWhip_TargetGoneDealsNothing`
- `cards_path_battle_trance_test.go`: `TestCard_AllshansBattleTrance_TargetLeftThePile`
- `cards_soulless_all_out_war_test.go`: `TestCard_AllOutWar_TargetGoneSkipsOnlyThePowerClause`
- `cards_soulless_brawler_test.go`: `TestCard_RedlinedBrawler_TooFewCardsOnResolutionDiscardsNothing`, `TestCard_RedlinedBrawler_GoneBrawlerStillDiscards`
- `cards_soulless_fire_for_effect_test.go`: `TestCard_FireForEffect_TargetGoneStillGrants`
- `cards_soulless_maneuvers_test.go`: `TestCard_BringItDown_TargetGoneDealsNothing`, `TestCard_ArmoredCharge_TargetGoneDoesNothing`, `TestCard_VisionarysInsight_TargetGoneDoesNothing`
- `cards_soulless_salvage_test.go`: `TestCard_InspiredSalvage_OneTargetLeftThePileTheOtherStillReturns`
- `dealer_test.go`: `TestFR_TGT_003_DealerGoneBeforeResolutionDealsNothing`
- `deploy_free_test.go`: `TestFR_TGT_003_DeployFreeTargetLeftPileDeploysNothing`
- `done_value_test.go`: `TestFR_TGT_003_DoneValueStillCountsWhenTheTargetIsGone`
- `filter_bound_test.go`: `TestFR_TGT_003_YieldBoundIsReadAgainOnResolution`
- `grant_keyword_test.go`: `TestFR_TGT_003_LaterStepWithoutTheDeployDoesNothing`
- `health_value_test.go`: `TestFR_ZON_004_HealthValueIsReadWhenTheStepResolves`
- `if_killed_test.go`: `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone`

Every other test must pass unchanged.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
Edit with the file tool, file by file. All files are in `pkg/engine`. Line numbers are at 9087fed0, before any edit.

1. **`scenario_test.go`:** after `handOf`'s closing `}` (line 132), and before the blank line and `func (s *scene) do(a Action) {`, insert a blank line and:
   ```go
   // atPlace makes the game's observer a recorder that runs f once, at the first
   // place event that match accepts (a nil match accepts any): the moment an item
   // goes on the stack, so f acts in response, before the item resolves.
   func (s *scene) atPlace(match func(Event) bool, f func()) {
   	done := false
   	s.g.obs = &recorder{onEvent: func(e Event) {
   		if done || e.Kind != EventPlace || (match != nil && !match(e)) {
   			return
   		}
   		done = true
   		f()
   	}}
   }
   ```
2. **`cards_concordia_cathedral_test.go`:**
   - Delete `cathOnPlace` (lines 27-39: its doc comment through its closing `}`) and the blank line after it.
   - Line 174, `done := cathOnPlace(s, func() { cat.Damage += 2 })`, becomes the two lines `placed := false` and `s.atPlace(nil, func() { placed = true; cat.Damage += 2 })`.
   - Line 200, `done := cathOnPlace(s, func() { cat.Damage = dmg })`, becomes `placed := false` and `s.atPlace(nil, func() { placed = true; cat.Damage = dmg })`.
   - Both `if !*done {` lines become `if !placed {`.
3. **`cards_soulless_brawler_test.go`:**
   - Replace `rbOnPlace` (lines 44-54: its doc comment through its closing `}}` and `}`) with:
     ```go
     // rbSourced accepts a place event whose source is the Brawler on the battlefield.
     func rbSourced(s *scene, c *Card) func(Event) bool {
     	return func(e Event) bool {
     		a := assetOf(s.g, c)
     		return a != nil && e.Source == a.ID
     	}
     }
     ```
   - Line 232, `rbOnPlace(s, c, func(*Asset) {`, becomes `s.atPlace(rbSourced(s, c), func() {` (its body and closing `})` stay).
   - Lines 258-261 become:
     ```go
     	s.atPlace(rbSourced(s, c), func() {
     		killed = true
     		stormKill(s, assetOf(s.g, c))
     	})
     ```
4. **`cards_concordia_dread_manifestation_test.go`:** delete line 18, `func dreadMoves(s *scene) []Event { return eventsOfKind(s.g.Log, EventMove) }`, and the blank line after it. Both `len(dreadMoves(s))` become `len(eventsOfKind(s.g.Log, EventMove))`.
5. **Form (b), act once at *X*'s place.** Each site below is seven lines at indent *I* (the tabs before `r := &recorder{}`):
   ```go
   r := &recorder{}
   r.onEvent = func(e Event) {
   	if e.Kind == <K> && e.Card == <C> && <S>.alive(<U>) {
   		<ACTION>
   	}
   }
   <S>.g.obs = r
   ```
   Replace all seven with the one line, at indent *I*:
   ```go
   <S>.atPlace(func(e Event) bool { return e.Card == <C> }, func() { <ACTION> })
   ```
   keeping `<C>` and `<ACTION>` exactly as they were.

   | File | Line of `r := &recorder{}` | `<S>` | `<C>` | `<ACTION>` |
   | :--- | :---: | :--- | :--- | :--- |
   | `cards_concordia_consuming_earth_test.go` | 144 (indent 3 tabs) | `s` | `"Consuming Earth"` | `s.g.removeFromBattlefield(lost)` |
   | `cards_concordia_frostfire_test.go` | 226 | `s` | `fbName` | `stormKill(s, u)` |
   | `cards_soulless_all_out_war_test.go` | 222 | `s` | `aowName` | `stormKill(s, u)` |
   | `cards_soulless_fire_for_effect_test.go` | 258 | `s` | `"Fire for Effect"` | `stormKill(s, foe)` |
   | `cards_soulless_maneuvers_test.go` | 161 | `s` | `"Bring It Down"` | `stormKill(s, foe)` |
   | `cards_soulless_maneuvers_test.go` | 416 | `s` | `"Armored Charge"` | `stormKill(s, gone)` |
   | `cards_soulless_maneuvers_test.go` | 661 | `s` | `"Visionary's Insight"` | `stormKill(s, gone)` |
   | `cards_concordia_soulwhip_test.go` | 165 | `b.s` | `"Soul Whip"` | `b.s.g.removeFromBattlefield(b.ally)` |
   | `cards_concordia_soulwhip_test.go` | 190 | `b.s` | `"Soul Whip"` | `b.s.g.removeFromBattlefield(b.foe)` |
   | `done_value_test.go` | 162 | `s` | `"Total War"` | `s.g.removeFromBattlefield(u)` |
   | `filter_bound_test.go` | 134 (indent 3 tabs) | `s` | `boundMarker` | `s.g.removeFromBattlefield(lost)` |
   | `if_killed_test.go` | 187 | `s` | `"Killing Blow"` | `s.g.removeFromBattlefield(u)` |

   Indent is one tab unless the table says otherwise. Leave `cards_concordia_soulwhip_test.go:148` (`TestCard_SoulWhip_PowerReadOnResolution`) as it is.
6. **The two form (b) sites that differ:**
   - `dealer_test.go` lines 150-157 (`r := &recorder{}` through `b.s.g.obs = r`, with the comment line inside the function) become the two lines:
     ```go
     	// After the Maneuver is placed and before it resolves, X leaves.
     	b.s.atPlace(func(e Event) bool { return e.Card == "Ambush" }, func() { b.s.g.removeFromBattlefield(b.x) })
     ```
   - `cards_concordia_lightbringer_test.go` lines 235-241 (`r := &recorder{}` through `s.g.obs = r`; its condition has no card check) become the one line `	s.atPlace(nil, func() { stormKill(s, b) })`.
7. **Form (a), once at the first place, with a flag.** Each site has a flag `<F>` (`moved`, or `done` in `health_value_test.go`) declared `<F> := false`, a recorder whose `onEvent` reads `if e.Kind == "place" && !<F> {`, then `<F> = true`, then a body, and installs it on `s.g.obs`. The whole block, from the first of the `<F> := false` and `r := &recorder{}` lines through `s.g.obs = r` (or through the closing `}}` of `s.g.obs = &recorder{onEvent: …}`), becomes, at the same indent *I*:
   ```go
   <F> := false
   s.atPlace(nil, func() {
   	<F> = true
   	<BODY>
   })
   ```
   where `<BODY>` is the old body lines (the ones after `<F> = true` inside the `if`), moved out two tabs, unchanged otherwise.

   | File | Block lines | Indent | `<F>` | `<BODY>` |
   | :--- | :---: | :---: | :--- | :--- |
   | `cards_animus_mutation_swell_test.go` | 203-213 | 1 | `moved` | `if s.g.takeCard(pile[0]) {` / `s.g.putCard(pile[0], ZoneHand, false)` / `}` |
   | `cards_animus_rhapsodys_hollow_test.go` | 141-147 | 1 | `moved` | `s.moveTo(foe, ZoneReserves)` |
   | `cards_concordia_regrowth_test.go` | 147-155 | 1 | `moved` | `if s.g.takeCard(chosen) {` / `s.g.putCard(chosen, ZoneDeck, true)` / `}` |
   | `cards_path_battle_trance_test.go` | 196-204 | 1 | `moved` | `if s.g.takeCard(inst) {` / `s.g.putCard(inst, ZoneHand, false)` / `}` |
   | `cards_soulless_salvage_test.go` | 236-244 | 1 | `moved` | `if s.g.takeCard(leaves) {` / `s.g.putCard(leaves, ZoneDeck, true)` / `}` |
   | `deploy_free_test.go` | 199-209 | 1 | `moved` | `if s.g.takeCard(inst) {` / `s.g.putCard(inst, ZoneHand, false)` / `}` |
   | `grant_keyword_test.go` | 247-255 | 2 | `moved` | `if s.g.takeCard(inst) {` / `s.g.putCard(inst, ZoneHand, false)` / `}` |
   | `health_value_test.go` | 98-106 | 1 | `done` | `cat.Damage += 2` |

   In `deploy_free_test.go` the comment line above the block (`// Once the Maneuver is placed with its target chosen, the card goes to hand.`) stays. Each test's later `if !<F> {` check stays.

Then run `go -C <worktree> tool task fmt`, and check every blob against the Inputs with `git -C <worktree> hash-object pkg/engine/<file>`. A blob that differs means an edit was missed or doubled; `git -C <worktree> diff -- pkg/engine/<file>` shows where.

## Commits
1. `test(T-0357): atPlace is the one way a test acts at a placement, for directive 204`, with Edits 1-7. It is the only commit besides the status commits, as in T-0341: every change is test code, so there is no implementation commit. No double quotes and no `#` in the message.

## Acceptance Cases (harness tasks only; written by the lead)
1. **No old helper is left in the code:** `git -C <worktree> grep -n -w -E 'cathOnPlace|rbOnPlace|dreadMoves' -- pkg cmd docs` finds nothing. Exit code 1 with no output is the pass.
2. **The shared helper is used:** `git -C <worktree> grep -n -e 'atPlace(' -- pkg/engine` finds 27 lines (the declaration and 26 calls); `git -C <worktree> grep -n -w -e rbSourced -- pkg/engine` finds 4.
3. **No listed file matches the place event in its own observer:** `git -C <worktree> grep -n -E 'Kind (==|!=) (.place.|EventPlace)' -- pkg/engine/cards_concordia_cathedral_test.go pkg/engine/cards_soulless_brawler_test.go pkg/engine/cards_concordia_consuming_earth_test.go pkg/engine/cards_concordia_lightbringer_test.go pkg/engine/cards_animus_mutation_swell_test.go pkg/engine/cards_animus_rhapsodys_hollow_test.go pkg/engine/cards_concordia_regrowth_test.go pkg/engine/cards_path_battle_trance_test.go pkg/engine/cards_soulless_salvage_test.go pkg/engine/deploy_free_test.go pkg/engine/cards_soulless_all_out_war_test.go pkg/engine/cards_soulless_fire_for_effect_test.go pkg/engine/dealer_test.go pkg/engine/done_value_test.go pkg/engine/filter_bound_test.go pkg/engine/grant_keyword_test.go pkg/engine/health_value_test.go pkg/engine/if_killed_test.go` finds nothing. The three files left out keep lines the Inputs leave alone (`cards_concordia_frostfire_test.go:203`, `cards_concordia_soulwhip_test.go:151`, and `cards_soulless_maneuvers_test.go`'s two log loops).
4. **The same tests pass:** `go -C <worktree> test -list . ./pkg/engine/...` gives 1914 test names, as on the run branch, and `go -C <worktree> test ./...` passes.
5. `git -C <worktree> diff --stat autoloop/m3-wave-d HEAD` lists only the 23 files under Allowed Files and this task file.
6. `go -C <worktree> tool task sim-compare -- autoloop/m3-wave-d` passes.
7. `go -C <worktree> tool task check` passes.

## Allowed Files
- Tests, all in `pkg/engine` (no non-test file changes): `scenario_test.go`, `cards_concordia_cathedral_test.go`, `cards_soulless_brawler_test.go`, `cards_concordia_dread_manifestation_test.go`, `cards_concordia_consuming_earth_test.go`, `cards_concordia_lightbringer_test.go`, `cards_concordia_frostfire_test.go`, `cards_soulless_all_out_war_test.go`, `cards_soulless_fire_for_effect_test.go`, `cards_soulless_maneuvers_test.go`, `cards_concordia_soulwhip_test.go`, `dealer_test.go`, `done_value_test.go`, `filter_bound_test.go`, `if_killed_test.go`, `cards_animus_mutation_swell_test.go`, `cards_animus_rhapsodys_hollow_test.go`, `cards_concordia_regrowth_test.go`, `cards_path_battle_trance_test.go`, `cards_soulless_salvage_test.go`, `deploy_free_test.go`, `grant_keyword_test.go`, `health_value_test.go`. Every file but `scenario_test.go` changes only to delete a helper or a copy and call the shared one, so under the D2.4 move exception they don't count toward the four-file limit.

## Done When
- [x] Edits 1-7 are committed as the one `test(T-0357): …` commit, and all 23 blobs match the Inputs
- [x] Cases 1-6 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-02 lead-architect: Wrote the task from board directive #204 (structural review 19, finding 4), the last wave C cleanup directive, which the user put before wave D's first task. Harness, tier flash: one shared helper in place of 27 copies in 23 test files, with no non-test change. The lead dry-ran the edits (Inputs) and recorded the decisions the directive's text leaves open (five more copies; `rbSourced`; the dropped `alive` guards). Status `ready` on `m3/autoloop-wave-d/T-0357-at-place`, from `autoloop/m3-wave-d`. Once this task is `done`, #204 is `applied`, and the next Deliverables work is #188 and wave D's decision record on how a partitioned look is presented (survey G15).
- 2026-12-02 kernel-engineer: Applied Edits 1-7 in commit `926078b3` (`test(T-0357): atPlace is the one way a test acts at a placement, for directive 204`, 23 files changed, +84/-194): added `(s *scene) atPlace(match func(Event) bool, f func())` in `pkg/engine/scenario_test.go` (`8d34686`); deleted `cathOnPlace` in `cards_concordia_cathedral_test.go` (`1388451`) and `dreadMoves` in `cards_concordia_dread_manifestation_test.go` (`6af8c04`); replaced `rbOnPlace` with matcher `rbSourced` in `cards_soulless_brawler_test.go` (`85e072d`); converted all 14 form-(b) sites (dropping `alive` guards) and 8 form-(a) sites to `atPlace` across the remaining 19 test files. Verified via `git diff` index headers after `go tool task fmt` that all 23 file blobs match the 7-character hashes in Inputs (`8d34686`, `1388451`, `85e072d`, `6af8c04`, `be78662`, `1fd8fdf`, `d3fc64a`, `4e6ab10`, `7d30032`, `ba816dd`, `b927b7a`, `5c0022a`, `a1ca78c`, `47fa389`, `8059d84`, `a61fd39`, `c163ee6`, `96cbf1d`, `984707a`, `1807c18`, `1388331`, `95b272e`, `dd39a7e`). Reuse search (`git grep -n -e onEvent -- pkg/engine`): confirmed no existing act-once placement helper on `*scene`; reused `recorder` (`events_test.go:20-39`), `EventPlace` (`events.go:263`), `eventsOfKind` (`events_test.go:137`), `EventMove` (`events.go:266`), and `stormKill` (`cards_concordia_stormbolt_test.go:53`). Verification commands and results: Case 1 `git grep -n -w -E "cathOnPlace|rbOnPlace|dreadMoves" -- pkg cmd docs` -> exit 1, no output; Case 2 `git grep -n -e "atPlace(" -- pkg/engine` -> exit 0, 27 lines (1 declaration + 26 calls), and `git grep -n -w -e rbSourced -- pkg/engine` -> exit 0, 4 lines; Case 3 `git grep -n -E "Kind (==|!=) (.place.|EventPlace)" -- <18 listed files>` -> exit 1, no output; Case 4 `go test -list . ./pkg/engine/...` -> exit 0, 1914 test names (1913 in `pkg/engine` + 1 in `pkg/engine/cards`); Case 5 `git diff --stat autoloop/m3-wave-d HEAD` -> exit 0, only the 23 Allowed Files plus `.agents/tasks/m3/T-0357-at-place.md`; Case 6 `go tool task sim-compare -- autoloop/m3-wave-d` -> exit 0, `[PASS] starter and stress sims match autoloop/m3-wave-d byte for byte, exit codes included`; Case 7 `go tool task check` -> exit 0 (`fmt-check`, `vet`, `go test ./... ./.agents/scripts/...`, and `cardtown lint --all` all `[PASS]`). Reviewer note: check that the excluded observers in `cards_concordia_frostfire_test.go:201`, `cards_concordia_soulwhip_test.go:148`, and `cards_soulless_maneuvers_test.go`'s log loops stayed untouched as specified. Status `review`.
- 2026-12-02 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-d` as 5a9c036c, status `done`. Directive #204 is `applied`.
  - Scope: c5431319 and 09376f7d change only this file. 926078b3 (`test(T-0357)`, the only code commit, as Commits asks) changes only the 23 test files under Allowed Files, and all 23 blobs are the lead's dry-run blobs, so the dry run's mutants (27 tests fail when `f` never runs; the Brawler's gone-source test fails when `match` is ignored) hold for this commit. No non-test file changes. Case 1's grep exits 1 with no output: no alias or wrapper keeps an old name.
  - Checks, re-run in a scratch worktree of the task branch: `go test -list . ./pkg/engine/...` gives 1914 tests, as on the run branch. The observers the Inputs leave alone (`cards_concordia_frostfire_test.go:201`, `cards_concordia_soulwhip_test.go:148`, the log loops in `cards_soulless_maneuvers_test.go`) are unchanged in the diff.
  - Gates: `go tool task check` exit 0; `go tool task sim` exit 0 (Animus vs Path: P0 58.5%, P1 39.5%, draws 2.0%; no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d` `[PASS]`.

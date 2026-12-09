---
id: T-0371
title: "Rule scenario tests move to pkg/engine/ruletests, and the docs follow (#214, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.1
status: in-progress
branch: m3/autoloop-wave-d.1/T-0371-ruletests
depends_on: [T-0370]
claims: [package:pkg/engine/ruletests, every pkg/engine/*_test.go except export_test.go and harness_whitebox_test.go, new enginetest helpers AlliedHorrorSame ResistAuraHorror SnapOf FallbackTrigger WantOnlyDamaged GainControlStep GainOpposing MdChosenMove PtOpt PtD OrderDecision OpposingUnits WatchTrigger KillWatched WatcherStructure]
cards: []
requirements: []
---

## Goal
Board directive #214 (ADR 0011, step 6), the last of wave D.1: every test in `pkg/engine` that calls no `export_test.go` name, directly or through a helper, moves by `git mv` to `pkg/engine/ruletests/` under the same file name, in `package ruletests`, beside a new `doc.go`. A file with both kinds is split by function, and its white-box functions stay in `pkg/engine` under the old name. The docs that name the old layout follow. A pure move: the same 1956 tests run, and the sims are byte-identical.

## Inputs
- Board directive #214 in `.agents/tasks/m3/BOARD.md` (on this branch): the finding and the acceptance checks.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): the layout table, "Imports" (test files dot-import `engine` and `enginetest`; a dot import goes nowhere else, so `enginetest`'s own files write `engine.X`) and "Where a new test goes" (a helper that a second test file needs moves to `enginetest`).
- ADR 0007 (`docs/architecture/decisions/0007-moves-update-every-reference.md`): every reference to a moved or renamed name or file is updated in this task, comments included, and no old name is kept (no alias, no forwarding wrapper).
- `cardtown lint rules` (T-0366) already reads `TestFR_*` from every `_test.go` under `pkg/engine`, subfolders included, and `cardtown lint fences` (T-0366) already allows `ruletests` test files to import `engine` and `enginetest`. The fence's card-name check reads every line of `enginetest`'s non-test files, comments included. None of case 2's helpers names a card (the lead checked their string literals, `"Take Over"`, `"Horror"`, against `data/cards/`), so keep it that way.
- `T-0370` already emptied `harness_cards_test.go` (it is now `cardtests/helpers_test.go`), so the directive's sentence about it has nothing left to apply.
- **The lead's survey at `5fb84d6c`** (a throwaway `go/types` program over the `engine_test` package with `export_test.go` compiled in, transitive through helpers; not committed). A declaration is white-box when it uses an `export_test.go` name or a white-box declaration. In the 114 `engine_test` files:
  - **86 files have no white-box declaration** and move whole (case 1): `activated_test.go`, `after_attack_test.go`, `aggressive_item_test.go`, `another_target_test.go`, `attack_reverify_test.go`, `attack_trigger_test.go`, `aura_cornered_test.go`, `choice_valid_test.go`, `combat_kill_replaced_test.go`, `combat_kill_test.go`, `combat_kill_victim_test.go`, `cornered_keywords_test.go`, `cornered_test.go`, `dealer_test.go`, `death_trigger_test.go`, `deck_load_test.go`, `deck_test.go`, `dek_rep_inline_test.go`, `deploy_cost_test.go`, `deploy_discard_test.go`, `deploy_free_test.go`, `discard_cost_mandatory_test.go`, `discard_cost_test.go`, `discard_deploy_cost_test.go`, `discard_order_test.go`, `discard_test.go`, `discard_x_test.go`, `done_value_test.go`, `enters_discard_test.go`, `event_facts_test.go`, `eventkinds_test.go`, `exhaust_hook_test.go`, `filter_bound_test.go`, `filter_readiness_test.go`, `filter_subtypes_test.go`, `foundation_test.go`, `grant_keyword_test.go`, `hand_empty_test.go`, `heal_armor_test.go`, `health_value_test.go`, `if_discarded_test.go`, `if_killed_test.go`, `if_you_do_test.go`, `keywords_test.go`, `kill_cost_test.go`, `kill_count_cost_test.go`, `look_parts_test.go`, `look_top_test.go`, `maneuver_test.go`, `max_health_test.go`, `max_per_turn_test.go`, `modal_test.go`, `modify_max_health_test.go`, `morph_scratch_test.go`, `move_hook_test.go`, `move_zone_test.go`, `opponent_turn_duration_test.go`, `optional_nothing_test.go`, `optional_upto_test.go`, `per_discard_test.go`, `per_kill_target_test.go`, `pile_pick_test.go`, `pile_target_test.go`, `pile_trigger_test.go`, `play_cost_test.go`, `pool_test.go`, `power_at_most_test.go`, `redirect_test.go`, `regroup_test.go`, `relocate_test.go`, `removed_target_test.go`, `replacement_kill_test.go`, `replacement_once_test.go`, `replacement_test.go`, `requisition_at_most_test.go`, `revealed_hand_test.go`, `search_deck_test.go`, `self_tracking_test.go`, `source_power_test.go`, `targeting_test.go`, `trigger_order_test.go`, `turn_start_trigger_test.go`, `unbowed_lethal_test.go`, `unbowed_test.go`, `zone_filter_test.go`, `zones_test.go`.
  - **6 files have only white-box tests** and stay whole: `cards_path_armorer_test.go`, `cards_path_defile_test.go`, `locked_zone_test.go`, `pick_prompt_test.go`, `same_zone_test.go`, `that_zone_test.go`. `harness_whitebox_test.go` stays too. (`same_zone_test.go` and `that_zone_test.go` have non-white-box helpers, but only white-box tests use them.)
  - **21 files have both kinds** and split (case 3; table there).
  - Across files, test declarations are used only through `enginetest` and `harness_whitebox_test.go` (whose four helpers have only white-box users). So no file that moves uses a declaration of another `pkg/engine` test file, except case 2's helpers within its own split file.
  - Stays: 117 `Test*` functions in `pkg/engine`. Moves: 904 to `ruletests`. `cardtests` keeps its own. Together, with the other packages under `pkg/engine/...`, they are the 1956 names below.
  - None has a `TestMain` or `init`. **Five moving files read `data/` by a path relative to `pkg/engine`**, which is one folder too shallow from `ruletests` (case 4).

## Acceptance Cases
No new test: every case is checked by a grep, the build, the test list, the coverage line or `sim-compare`. Write no `test(T-0371)` commit.

1. **`ruletests`.** `git mv` each of the 86 files of the first survey list to `pkg/engine/ruletests/<same name>`, and change its package clause to `package ruletests`. Imports stay as they are (the two dot imports, `ability` and so on), less any the file no longer uses. A new `pkg/engine/ruletests/doc.go` (`package ruletests`) holds the package doc comment: the rule scenario tests (`TestFR_*`, and the other tests that aren't card tests), written from FRD 01 on the public API, `Fixture` and `enginetest`; test files only besides this one; a rule test that must call an unexported kernel declaration stays in `pkg/engine` as a white-box test (ADR 0011). Word it like `cardtests/doc.go`. → `go vet ./pkg/engine/...` passes; `go test ./pkg/engine/ruletests` passes.
2. **Helpers both halves of a split file use go to `enginetest`.** Each moves with its doc comment, exported by upper-casing its first letter, and nothing in it changes except `engine.` qualifiers on the kernel's names (as T-0369 did) and the new names of the other helpers in this list. Every caller in `pkg/engine` and `ruletests` uses the new name.

   | Old (file) | New | `enginetest` file |
   | :--- | :--- | :--- |
   | `alliedHorrorSame`, `resistAuraHorror` (`aura_keywords_test.go`) | `AlliedHorrorSame`, `ResistAuraHorror` | `combat.go`, after `HorrorUnit` |
   | `snapOf` (`effective_keywords_test.go`) | `SnapOf` | `events.go` |
   | `fallbackTrigger`, `wantOnlyDamaged` (`fallback_order_test.go`) | `FallbackTrigger`, `WantOnlyDamaged` | `targeting.go` |
   | `gainControlStep`, `gainOpposing` (`gain_control_test.go`) | `GainControlStep`, `GainOpposing` | `maneuvers.go` |
   | `mdChosenMove` (`move_destination_test.go`) | `MdChosenMove` | `targeting.go` |
   | `ptOpt`, `ptD` (`partition_test.go`) | `PtOpt`, `PtD` | `choosers.go` |
   | `orderDecision` (`trigger_test.go`) | `OrderDecision` | `choosers.go` |
   | `opposingUnits`, `watchTrigger`, `killWatched`, `watcherStructure` (`watch_trigger_test.go`) | `OpposingUnits`, `WatchTrigger`, `KillWatched`, `WatcherStructure` | `triggers.go` |

   None of the 15 new names is declared in `engine` or `enginetest` today (the lead checked). A file-level comment above a moved helper ("This file does not compile until …") is not the helper's doc comment and stays in its file. → `git grep -n -w -E 'alliedHorrorSame|resistAuraHorror|snapOf|fallbackTrigger|wantOnlyDamaged|gainControlStep|gainOpposing|mdChosenMove|ptOpt|ptD|orderDecision|opposingUnits|watchTrigger|killWatched|watcherStructure' -- pkg` finds nothing.
3. **Files with both kinds split by function.** For each file below, `pkg/engine/<name>` keeps exactly the listed declarations (white-box tests, and the helpers only they use), each with its doc comment and `// Covers:` line, byte for byte apart from case 2's renamed calls. `pkg/engine/ruletests/<name>` holds every other declaration of the file except case 2's, in the same order, and the file's leading comments. The staying file gets a new file comment, after the imports: its other tests are in `ruletests/<name>`, and these call `export_test.go` names, directly or through `harness_whitebox_test.go`, so they are white-box and stay in `pkg/engine` (ADR 0011). Git finds the rename by content, so which half you `git mv` doesn't matter.

   | File | Stays in `pkg/engine` | Also |
   | :--- | :--- | :--- |
   | `aura_keywords_test.go` | `TestFR_LAY_001_AuraResistantFollowsSourcesZone`, `TestFR_ZON_004_SweepRecordsAuraResistantBeforeAnyLeaves` | to `enginetest` (case 2): `alliedHorrorSame`, `resistAuraHorror` |
   | `aura_test.go` | `TestFR_LAY_001_AuraEndsWhenSourceLeaves`, `TestFR_ZON_004_SweepRecordsAuraPowerBeforeAnyLeaves` |  |
   | `card_test.go` | `defsFor`, `equalStrings`, `TestLoadCards_NoDefs`, `TestLoadCards_PartialCover`, `TestLoadCards_FullCover`, `TestLoadCards_ManeuverStaysUnsupported`, `TestLoadCards_LineNotOnCard`, `TestLoadCards_CaseAndApostropheExact`, `TestLoadCards_KeywordLineRejected`, `TestLoadCards_LineClaimedTwice`, `TestLoadCards_DuplicatePrintedLine`, `TestLoadCards_UnknownDefIgnored`, `TestLoadCards_FirstErrorStable`, `badSplit`, `TestLoadCards_WatchesOffAttacksRejected`, `TestLoadCards_VictimOffCombatKillRejected`, `TestLoadCards_SplitOffAddArmorRejected`, `TestLoadCards_SplitWithUpToRejected`, `TestLoadCards_SplitOffPickRejected`, `TestLoadCards_SplitOverPileRejected`, `TestLoadCards_ControllerChoosesOffDiscardRejected`, `TestLoadCards_AuraFilterStatRejected`, `TestLoadCards_ShapeCheckReachesEveryStep`, `TestLoadCards_ShapeReadsWhereReadLoad`, `TestLoadCards_IfKilledOnTheFirstStepRejected`, `TestLoadCards_IfKilledAfterANonDamageStepRejected`, `TestLoadCards_DoneValueOnTheFirstStepRejected`, `TestLoadCards_DoneValueOutsideItsStepListRejected`, `TestLoadCards_BackWithAnotherSourceRejected`, `TestLoadCards_HandSizeOnAnOpponentsStepRejected`, `TestLoadCards_LookShapeRejected`, `TestLoadCards_IfDiscardedOnTheFirstStepRejected`, `TestLoadCards_IfDiscardedAfterAStepThatPutsNoCardIntoADiscardPileRejected` |  |
   | `cardload_sheet_test.go` | `sheetDir`, `assetRow`, `maneuverRow`, `okNums`, `sheetProblems`, `wantProblems`, `TestLoadCards_DuplicateNameAcrossSheets`, `TestLoadCards_DuplicateNameInOneSheet`, `TestLoadCards_NonNumericCell`, `TestLoadCards_EmptyNumericCell`, `TestLoadCards_ManeuverNumericCells`, `TestLoadCards_HeadquartersNumericCells`, `TestLoadCards_DeployableWithNoZone`, `TestLoadCards_AllProblemsTogetherInOrder` |  |
   | `choice_test.go` | `sorted`, `TestFR_MOD_001_FastPathSoleTargetNotAsked`, `TestFR_MOD_001_FastPathTakeEverythingNotAsked`, `TestFR_MOD_001_FastPathRepeatsSingleOptionNotAsked`, `TestFR_MOD_001_MultipleOptionsAskedAndAnswerUsed`, `TestFR_MOD_001_FastPathNotTakenWhenHidden`, `TestFR_MOD_001_OptionalAlwaysAsked`, `TestFR_MOD_001_OptionalDeclineAnswerHonoured`, `TestFR_MOD_001_NoLegalAnswerReturnsNothingAndAsksNoOne`, `TestFR_MOD_001_DistinctModesRepeatedPickIsInvalid`, `TestFR_MOD_001_RepeatedModeAllowedWhenCardSaysSo`, `TestFR_MOD_001_ModeFallbackOnTimeoutPicksFirstListed`, `TestFR_MOD_001_ModeFallbackWithNoChooserPicksFirstListed`, `TestFR_MOD_001_OptionalFallbackOnTimeoutDeclines`, `TestFR_MOD_001_OptionalFallbackWithNoChooserDeclines`, `TestFR_MOD_001_TargetFallbackOnTimeoutPicksLegalDistinctTargets`, `TestFR_MOD_001_TargetFallbackWithNoChooserPicksLegalTarget`, `TestFR_MOD_001_TargetFallbackPicksFirstInFixedOrder`, `TestFR_MOD_001_InvalidAnswerFallsBackAndIsLogged`, `TestFR_MOD_001_InvalidOptionalAnswerDeclines`, `TestFR_TRG_002_InactivePlayerIsAskedOwnChooser`, `TestFR_TRG_002_InactivePlayerFastPathsSoleOption`, `TestFR_TRG_002_InactivePlayerHiddenInspectionStillAsked` |  |
   | `cornered_power_test.go` | `TestFR_ZON_004_SweepRecordsCorneredPowerBeforeAnyLeaves` |  |
   | `decision_source_test.go` | `TestDecisionSource_ManeuverTargets`, `TestDecisionSource_ScopesNestAndAnExplicitSourceStays`, `TestSourceCard` |  |
   | `decision_source_trigger_test.go` | `TestDecisionSource_FlushInsideAScopeOrdersWithNone` |  |
   | `effect_events_test.go` | `TestEffectEvents_CardNoLongerInTheDiscardPileLogsNothing` |  |
   | `effective_keywords_test.go` | `TestEffectiveKeywords_Case2_FaceDownDiffersFromTheCard`, `TestEffectiveKeywords_Case3_JSON` | to `enginetest` (case 2): `snapOf` |
   | `events_test.go` | `TestEvents_Case5_NoSatisfiableOptionsEmitsNothing`, `TestEvent_ActionKind` |  |
   | `exhaust_cost_test.go` | `TestFR_CAP_001_ExhaustingAnExhaustedAssetDoesNothing` |  |
   | `fallback_order_test.go` | `TestFR_MOD_001_TargetTimeoutOrderIsRelativeToTheChoosingPlayer`, `repeatFallbacks`, `TestFR_MOD_001_RepeatedTargetTimeoutConcentrates`, `TestFR_MOD_001_RepeatedTargetTimeoutTakesOwnHeadquartersFirst`, `TestFR_MOD_001_RepeatedModeTimeoutTakesFirstListed`, `TestFR_MOD_001_NonRepeatedFallbackUnchanged` | to `enginetest` (case 2): `fallbackTrigger`, `wantOnlyDamaged` |
   | `gain_control_test.go` | `TestFR_KWD_002e_GainedUnitCountsForNewController` | to `enginetest` (case 2): `gainControlStep`, `gainOpposing` |
   | `move_destination_test.go` | `TestLoadCards_ChooseToIsReadOnlyOnAMove` | to `enginetest` (case 2): `mdChosenMove` |
   | `partition_test.go` | `ptE`, `ptRecord`, `TestFR_MOD_001_PartitionTimeoutFillsPartsInPrintedOrder` | to `enginetest` (case 2): `ptOpt`, `ptD` |
   | `pick_decision_test.go` | `TestFR_MOD_001_PickDecisionTimeoutMinOneTakesFirstOption`, `TestFR_MOD_001_PickDecisionTimeoutMinZeroTakesNone` |  |
   | `rules_test.go` | `TestFR_CBT_002_CommittedAttackIgnoresLaterGuardianAndEthereal`, `TestFR_WIN_001_EmptyDeckLossWaitsForTheDeathSweep`, `TestFR_CBT_003_HeadquartersDefeatAndEmptyDeckAtOneSweepIsMatchDraw` |  |
   | `stack_label_test.go` | `TestStackLabel_FaceDownSourceShowsOnlyTheScratchFace`, `TestStackLabel_FaceUpSourcePlaceEventNamesItsInstance` |  |
   | `trigger_test.go` | `TestFR_TRG_003_OrderDecisionWithManyOptionsIsNeverFastPathed`, `TestFR_TRG_003_OrderDecisionFallbackIsCollectionOrder` | to `enginetest` (case 2): `orderDecision` |
   | `watch_trigger_test.go` | `TestFR_TGT_001_WatchedSubjectGoneDoesNothing` | to `enginetest` (case 2): `opposingUnits`, `watchTrigger`, `killWatched`, `watcherStructure` |

   → `git grep -c '^func Test' -- ':(glob)pkg/engine/*_test.go'` sums to 117, and `-- ':(glob)pkg/engine/ruletests/*_test.go'` to 904; `go test -list '.*' ./pkg/engine` lists 117 `Test` lines and `./pkg/engine/ruletests` 904.
4. **Paths to `data/` go one folder up.** A test in `ruletests` runs in `pkg/engine/ruletests`, so each relative path to the repository's `data/` gains one `..`, and nothing else in the line changes: `cardload_sheet_test.go:159` (`"../../data/cards"` → `"../../../data/cards"`, in `TestLoadCards_RealSheetsHaveNoDataErrors`, which moves), `deck_load_test.go:209, 213, 237, 241, 265, 318, 330`, `events_test.go:29, 35` and `foundation_test.go:96` (each `filepath.Join("..", "..", "data", …)` → `filepath.Join("..", "..", "..", "data", …)`). `foundation_test.go:96` globs, so a wrong path would find no file rather than fail: check that it still finds the CSVs. → `git grep -n -E '"\.\.", "\.\.", "data"|"\.\./\.\./data' -- pkg/engine` finds nothing; `git grep -c -E '"\.\.", "\.\.", "\.\.", "data"|"\.\./\.\./\.\./data' -- pkg/engine/ruletests` gives 1, 7, 2 and 1 for those four files.
5. **Comments that name a moved file follow it (ADR 0007),** and those that say a helper comes from a test file name `enginetest`, where it lives since T-0369. Rewrap a comment only if `gofmt` needs it.
   - `cardtests/animus_test.go:878-880`: «Uses DeployPath, ColossusCycle and WantOptions from enginetest, and ScriptPlan, pick, yes, no, WantDealt and KindsOf from optional_upto_test.go.» → «Uses DeployPath, ColossusCycle, WantOptions, ScriptPlan, Pick, Yes, No, WantDealt and KindsOf from enginetest.»
   - `cardtests/animus_mutation_swell_test.go:18-19`: `The count and target helpers are those of per_kill_target_test.go.` → `The count and target helpers come from enginetest.`
   - `cardtests/path_armorer_test.go:19`: `(that_zone_test.go)` → `(enginetest)`.
   - `cardtests/path_bivouac_test.go:12`: `are in pool_test.go.` → `are in ruletests/pool_test.go.`
   - `cardload_sheet_test.go:14` (it stays with `sheetDir` and the other staying helpers; if case 3 puts the comment in `ruletests` too, change it there as well): `come from card_test.go.` → `come from enginetest.`
   - `discard_order_test.go:15` (moves): `(discard_cost_test.go)` → `(enginetest)`.
   - `pkg/sim/helpers_test.go:13-14`: `(pkg/engine/enginetest, deck_test.go and deck_load_test.go)` → `(pkg/engine/enginetest, and deck_test.go and deck_load_test.go in pkg/engine/ruletests)`.

   Comments in moving files that name another moving file (`combat_kill_replaced_test.go`, `filter_subtypes_test.go`, `optional_nothing_test.go`, `replacement_kill_test.go`) stay as they are, and so does `kill_cost_test.go:16`'s `cardtests/animus_maneuvers_test.go`. → `git grep -n -E 'from (optional_upto|card)_test\.go|those of per_kill_target_test\.go|\((that_zone|discard_cost)_test\.go\)|in pool_test\.go|, deck_test\.go and' -- pkg` finds nothing.
6. **The docs follow (ADR 0007).**
   - `pkg/engine/doc.go`: after the first paragraph (which ends «settles which.»), a new comment paragraph: «The scenario tests live in pkg/engine/ruletests (rules) and pkg/engine/cardtests (cards), on the harness in pkg/engine/enginetest. The tests in this folder are the white-box ones, which reach unexported declarations through export_test.go (ADR 0011).»
   - `docs/architecture/m2-ability-model.md:17`: «That lets package-`engine` scenario tests use real card definitions without an import cycle.» → «That lets the engine's scenario tests (`pkg/engine/ruletests`, `pkg/engine/cardtests` and the white-box tests in `pkg/engine`, ADR 0011) use real card definitions without an import cycle.»
   - `docs/architecture/m3-full-catalog.md:85`: «moves into harness files beside `scenario_test.go`, still in `package engine`» → «moves into harness test files, still in `package engine`».
   - `docs/AGENTS.md:6`: «with scenario tests named `TestFR_<DOM>_<NNN>_*`.» → «with scenario tests named `TestFR_<DOM>_<NNN>_*` in `../pkg/engine/ruletests` (ADR 0011).»
   - `docs/AGENTS.md:25`: «`go test ./pkg/engine` runs the scenario tests,» → «`go test ./pkg/engine/...` runs the scenario tests (`ruletests`, `cardtests` and the white-box tests in `pkg/engine`),»
   - `docs/architecture/engine-structs.md` names no test file (its `fixture.go` row says "Test setup" only), so it doesn't change.

   → `git grep -n 'scenario_test.go' -- pkg docs/architecture/m2-ability-model.md docs/architecture/m3-full-catalog.md docs/AGENTS.md` finds nothing; `go run ./cmd/cardtown lint frd docs/architecture/m2-ability-model.md docs/architecture/m3-full-catalog.md docs/AGENTS.md` passes.
7. **Nothing else moves or changes behavior.** No kernel non-test file other than `doc.go`'s comment, and no `enginetest` declaration other than case 2's additions. No `Test*` function changes beyond case 2's renamed calls, case 4's paths and the move itself, and no test is added or removed. `go test -list '.*' ./pkg/engine/...`, keeping the lines that start with `Test`, sorted, gives the same 1956 names as `autoloop/m3-wave-d.1` at `5fb84d6c`. `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` `go tool task sim-compare -- autoloop/m3-wave-d.1` passes.

## Allowed Files
- `pkg/engine/ruletests/*_test.go` (the 86 moved files and the 21 split halves) and `pkg/engine/ruletests/doc.go` (new)
- `pkg/engine/*_test.go`: the 21 split files (case 3), and caller updates for case 2 in the staying files; not `export_test.go` or `harness_whitebox_test.go`
- `pkg/engine/enginetest/combat.go`, `events.go`, `targeting.go`, `maneuvers.go`, `choosers.go`, `triggers.go` (case 2 only)
- `pkg/engine/doc.go` (case 6's paragraph only)
- `pkg/engine/cardtests/animus_test.go`, `animus_mutation_swell_test.go`, `path_armorer_test.go`, `path_bivouac_test.go`, `pkg/sim/helpers_test.go` (case 5's comment lines only)
- `docs/architecture/m2-ability-model.md`, `docs/architecture/m3-full-catalog.md`, `docs/AGENTS.md` (case 6's lines only)
- This task file (status and Log)

The move exception applies (D2.4, ADR 0007): files that change only to follow the move don't count toward the four.

## Done When
- [ ] The greps of cases 2, 4, 5 and 6 and the counts of cases 3 and 4 give what they say
- [ ] Every `_test.go` left in `pkg/engine` other than `export_test.go` calls an `export_test.go` name, directly or through `harness_whitebox_test.go` (the Log lists the 28 files)
- [ ] `git diff --stat autoloop/m3-wave-d.1...HEAD` lists only the Allowed Files
- [ ] `go test -list '.*' ./pkg/engine/...`, `Test` lines sorted, matches the run branch at `5fb84d6c` (1956 names)
- [ ] `go test ./pkg/engine/ruletests` passes
- [ ] `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [ ] `go run ./cmd/cardtown lint fences` passes
- [ ] `go run ./cmd/cardtown lint frd docs/architecture/m2-ability-model.md docs/architecture/m3-full-catalog.md docs/AGENTS.md` passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-09 lead-architect (wave D.1 run, session 7): Written from directive #214; `ready` (a harness task skips `tests`), sonnet tier as the directive says. The directive left the sorting to the task; the lead's `go/types` survey (Inputs) fixed it. Beyond the directive's text, with the same intent: 15 helpers that both halves of a split file use go to `enginetest` under ADR 0011's "a helper that a second test file needs" (case 2), so neither half keeps a copy; five moving files' `data/` paths gain one `..` (case 4); and seven comment lines that name a moved file, or a test file a helper left in T-0369, follow (case 5). Suggested order, so the tree compiles at each step: (a) in `pkg/engine`, move case 2's helpers to `enginetest` and rename every caller; (b) `git mv` the 86 whole files, change their package clauses, fix case 4's paths, add `doc.go`, and drop imports `go vet` reports unused; (c) split the 21 files of case 3; (d) cases 5 and 6. Save the sorted test-name list before you start, to compare at the end.

---
id: T-0377
title: "Harness names say what they do, with a doc comment each (#221, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.2
status: done
branch: m3/autoloop-wave-d.2/T-0377-harness-names
depends_on: [T-0376]
claims: [enginetest:names, enginetest:doc-comments]
cards: []
requirements: []
---

## Goal
Board directive #221 (structural review 21, finding 6): a test author reads `go doc ./pkg/engine/enginetest` and finds the helper they need, because no name there keeps the prefix of the test file it was first written in, and every exported declaration says in one line what it does. No test checks anything different.

## Inputs
- Board directive #221 in `.agents/tasks/m3/BOARD.md` (on this branch).
- ADR 0007 (a rename updates every reference, with no alias or forwarding wrapper), ADR 0011 (`docs/architecture/decisions/`).

## Acceptance Cases
No new test: the existing tests are the check, and this task edits them only as listed here. Write no `test(T-0377)` commit. Make all the edits in one `feat(engine): … (T-0377)` commit. Rename by script, whole words only, over every `.go` file in `pkg`, comments included (about 94 files change). No new name exists yet, except as marked, and no old name is part of a string or a test name.

1. **These names change** (old → new). `Scene` methods stay methods.

   | File | Renames |
   | :--- | :--- |
   | `scene.go` | `RrScene` → `CardInHandScene`; `RrGuerrillas` → `DeployFromPileScene` |
   | `choosers.go` | `PtOpt` → `PartOption`; `PtD` → `PartitionDecision`; `Tpick` → `AssetPick` |
   | `events.go` | `FsSub` → `WithSubtypes`; `MhWant` → `WantHealth`; `MhEventsNaming` → `CountEventsTargeting` |
   | `maneuvers.go` | `ActExhaust` → `ExhaustSelfCost`; `ActKill` → `KillSelfCost`; `ActAbility` → `ActivatedAbility`; `ActUnit` → `ActivatedUnit`; `ActHQDamage` → `DamageOpposingHQ`; `ActNotOffered` → `WantAbilityNotOffered`; `DcDeployToReserves` → `DeployToReservesAction`; `DdUnit` → `DiscardDeployUnit`; `DdDeploy` → `DeployFromDiscardAction`; `DdOffers` → `CountDiscardDeploys`; `ddPermission` → `discardDeployPermission`; `DfManeuver` → `FreeDeployManeuver`; `DfUnit` → `UnitDeployingTo`; `KcScript` → `ScriptTargetAndPayer`; `PdScript` → `ScriptDiscardsAndTargets` |
   | `piles.go` | `LpParts` → `WantLookParts`; `LpDeployOne` → `DeployOnePart`; `LpHandOne` → `HandOnePart`; `LpDiscOne` → `DiscardOnePart`; `LpBottom` → `BottomPart`; `LtFilter` → `UnitUpToCost3`; `LtEligible` → `Cost3Unit`; `LtOther` → `BlankManeuver`; `ltDeck` → `deckIndexes`; `LtWantDeck` → `WantDeckOrder`; `LtOneLook` → `WantOneLook`; `LtLookEvent` → `LookRecord`; `PpAllyUnitCards` → `UnitInDiscard`; `PpOppHQ` → `OneOpposingHQ`; `PpPick` → `PickStep`; `PpScript` → `ScriptPicks`; `PtSlot` → `UnitInDiscardTarget`; `PtStep` → `TargetStep`; `PtPlaceHook` → `OnAbilityPlaced`; `PtLast` → `LastInstance`; `SctScript` → `ScriptLook`; `SctScene` → `LookScene`; `SctReal` → `RealDeck` |
   | `replacement.go` | `AlliedUnits` → `OtherAlliedUnits` (its filter says `Other`, unlike `AlliedUnitFilter`) |
   | `targeting.go` | `MdChooser` → `ScriptTargetsAndZones`; `MdReserves` → `ChooseReserves`; `MdMain` → `ChooseMainTheater`; `MdChosenMove` → `MoveToChosenZone`; `MzAllAssets` → `AnyAsset`; `RlStep` → `SubjectStep`; `Tboard` → `TargetBoard` (the method `Scene.TargetBoard`, which returns it, keeps its name); `tzField` → `ZoneBoard` (exported, so `go doc` shows its fields); `TzScene` → `NewZoneBoard`; `TzScript` → `ScriptTargetIDs`; `TzOffered` → `OfferedIDs`; `TzWantOffered` → `WantOfferedAssets`; `TzWantArmor` → `WantArmor` |
   | `triggers.go` | `EdMonk` → `DrawOnDiscardUnit`; `IfdUnit` → `VanillaUnit`; `IydOneOpp` → `OneOpposingUnit`; `IydPick` → `KillPicked`; `IydIfDone` → `IfYouDo`; `IydTrigger` → `DeployTriggerWith`; `IydDeploy` → `DeploySource`; `IydWantAlive` → `WantAlive`; `PkCard` → `ReservesUnit`; `PkScript` → `ScriptKillCount`; `PkPick` → `PickInstances`; `PkDeployed` → `IsDeployed`; `PkAlive` → `CountAlive` |

2. **These names go,** because the name they would get belongs to an equal helper. The declaration is deleted and every use becomes the kept name.

   | Deleted | Every use becomes |
   | :--- | :--- |
   | `MzAlliedUnits` (`targeting.go`), `alliedUnitsOnly` (`replacement.go`) | `AlliedUnitFilter` (`maneuvers.go`) |
   | `IydEnemy`, `OpposingUnits` (`triggers.go`) | `OpposingUnit` (`choosers.go`) |
   | `IydAlly` (`triggers.go`) | `OtherAlliedUnits` (case 1) |
   | `RlEnemyTarget` (`targeting.go`) | `OneOpposingUnit` (case 1) |
   | `PkAsks(s, k)` (`triggers.go`) | `AskedKind(s, 0, k)` |
   | `HqPing()` (`maneuvers.go`) | `DamageOpposingHQ(1)` |
   | the local closure `hqDamage` in `ruletests/exhaust_cost_test.go`, `kill_cost_test.go` and `kill_count_cost_test.go` | `DamageOpposingHQ` |

   A `var ( … )` block left with one name becomes a plain `var`.

3. **Every exported declaration in `enginetest` has its own doc comment:** functions, methods, types, and each name in a `var` or `const` block (a comment above the name; a trailing one is fine for a short value). It starts with the name and is one line where one line is enough. Write it from the body, not from the name: say what it sets up, returns or checks, for which player when that is fixed (many are player 0 only), and what it does beyond the obvious (empties a hand, times out when nothing matches). About 120 have none today. Quote card text in the form the existing comments use: `KillStep is "kill each asset matching f".` Name no real card (the card-name fence).

   These existing comments also change, because they are wrong or lean on the old name:
   - `DiscardScene`: its last sentence describes `RunDiscardSource`, so it moves there.
   - `HealSelf`'s comment also describes `ArmorSelf`: each gets its own.
   - `LineA`, `LineB`, `LineM`: "A carries an apostrophe so case 6 can swap it" names a case no reader can find. Say what each line is for in `FixtureDir`.
   - `Arena`: "the board of every scene" isn't true. Say what `NewArena` builds.
   - `PartitionDecision`: drop "decision D".
   - `BlankManeuver`: a costless Maneuver with no effect, which no unit filter matches.
   - `Cost3Unit`: drop "eligible", and say it is a 2/2 that `UnitUpToCost3` matches.
   - `IfYouDo`: `step s, run only if the step before it did something ("if you do")`.

   `DeployTrigger`, `TargetTrigger` and `DeployTriggerWith` build the same trigger with more options each, and so do `AttackTrigger`, `TargetedAttack` and `AttackTrig`. Each one's comment says which options it takes, so a reader can pick.

Rewrap a comment only where a rename pushed it well past its neighbors' width. Change no body other than as cases 1 and 2 say, move no declaration, and rename nothing else: the exported names in `cardtests/helpers_test.go` are not part of #221. If you find another equal pair, don't fix it: name it in the Log.

## Allowed Files
- The nine files of `pkg/engine/enginetest` that declare helpers (`doc.go` stays as it is)
- Test files: any `_test.go` in `pkg/engine`, `pkg/engine/cardtests` or `pkg/engine/ruletests` that uses a name of case 1 or 2 (91), only for those edits
- This task file (status and Log)

More than four non-test files, because it is a rename (Runbook D2.4).

## Done When
- [x] This finds nothing: `git grep -nwE "(Rr|Pt|Fs|Mh|Act|Dc|Dd|Df|Kc|Pd|Lp|Lt|Pp|Sct|Md|Mz|Rl|Tz|Ed|Ifd|Iyd|Pk|Pa|Cr|Vr|Hq)[A-Z][A-Za-z]*|Tpick|Tboard|tzField|ltDeck|ddPermission|alliedUnitsOnly|OpposingUnits|AlliedUnits" -- pkg/engine/enginetest`, except for `HqScene` and the engine's own `Act…` action kinds (`engine.ActDeploy` and so on)
- [x] No deleted or renamed name of cases 1 and 2 is left in `pkg`
- [x] No exported declaration in `pkg/engine/enginetest` is without a doc comment (check with a throwaway `go/ast` program outside the repository, names in `var` and `const` blocks and methods included)
- [x] `go test -list ".*" ./pkg/engine/...` lists the same 1956 test names
- [x] `go run ./cmd/cardtown lint fences` passes
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte-identical to the run branch)

`go tool task check` and `sim-compare` take several minutes each: use a timeout above the two-minute default, and wait for each in the foreground.

## Log
- 2026-12-16 lead-architect (wave D.2 run, session 6): Written from directive #221, first in board order after #220; `ready` (a harness task skips `tests`). Sonnet: it edits about 100 files by script, which a headless Flash run isn't suited to. The lead listed every exported name with its uses (326, of which 127 have no doc comment) and dry-ran cases 1 and 2 in a scratch worktree, not committed: `go vet ./...` and `go test ./pkg/...` pass. Choices the directive leaves open: (a) `Act…` counts as a prefix, because `ActKill` and `ActUnit` read like the engine's `ActionKind` constants; `Tpick` and `Tboard` go with their family; `Tgt`, `TgtZone`, `DmgTo`, `Hq` and `Ids` are short words, not file prefixes, and stay; (b) case 2 merges the pairs that renaming shows to be equal, instead of giving one value two clear names, which #220 would then have to undo. The prefixed exported names in `cardtests/helpers_test.go` (`RrUnit`, `SctDeploy`, `SctBottom`, `SctNoZoneAsked`, `VrHQ`, `CrOneQuestion`) are outside #221, whose row covers the names still in `enginetest` after #219.
- 2026-12-16 kernel-engineer (sonnet): Case 1 and 2 renames by a whole-word script over every `.go` file in `pkg` (101 files changed in all), comments included. Case 2: deleted `MzAlliedUnits`, `alliedUnitsOnly`, `IydEnemy`, `OpposingUnits`, `IydAlly`, `RlEnemyTarget`, `PkAsks`, `HqPing` and the three `hqDamage` closures, and their uses became the kept names (`PkAsks(s, k)` is `AskedKind(s, 0, k)`, `HqPing()` is `DamageOpposingHQ(1)`); the three `var ( … )` blocks left with one name (`AnyAsset`, `redirectEvent`, `OneOpposingUnit`) are plain `var`. Reused: `AlliedUnitFilter` (maneuvers.go), `OpposingUnit` (choosers.go), `OtherAlliedUnits` (replacement.go), `OneOpposingUnit` (triggers.go), `AskedKind`. `gofmt -w` also re-aligned some var blocks and broke one long one-line func literal in `ruletests/look_parts_test.go` over lines (no body change). Case 3: a doc comment on every exported declaration of `enginetest` (checked with a throwaway `go/ast` program that counts a name in a `var`/`const` block as documented only by its own comment: 0 missing), each written from the body; the listed wrong comments fixed (`DiscardScene`/`RunDiscardSource`, `HealSelf`/`ArmorSelf`, `LineA/B/M`, `FixtureDir`, `Arena`, `PartitionDecision`, `BlankManeuver`, `Cost3Unit`, `IfYouDo`), and the trigger families now say which options each takes (`DeployTrigger`/`TargetTrigger`/`DeployTriggerWith`, `AttackTrigger`/`TargetedAttack`/`AttackTrig`). Also corrected from the body: `ScriptPicks` (it takes the first option of any other question, not only targets), `ScriptRefs` (every non-order decision takes the next wanted asset), `ZoneBoard`, `TargetBoard`, `CardInHandScene`, `DeployFromPileScene`, `DealToAlliedUnits` (empties the hand via `EnactWith`), `DiscardCostManeuver`, `Sweeper` (no answers scripted), `MidStack`.
- Commands: Done When grep over `pkg/engine/enginetest` finds only `HqScene` and `engine.Act…` kinds; no case 1 or 2 old name is left in `pkg` (`git grep -w`); `go test -list ".*" ./pkg/engine/...` is identical to its output before (1956 `Test…` names); `go run ./cmd/cardtown lint fences` passes; `go tool task check` passes; `go tool task sim-compare -- autoloop/m3-wave-d.2` passes (starter and stress sims byte for byte, exit codes included).
- Other equal pairs, not fixed (for a later directive): `Striker` (combat.go) and `Mortal` (combat.go) have the same body (a unit with `Def{Triggers: trigs}`); `AnyUnitSlot()` (triggers.go) is `[]ability.Target{AnyUnit()}` (replacement.go).
- 2026-12-16 lead-architect (D5, round 1): **Changes.** The rest is right: comments aside, every other file equals the lead's dry run, the doc comments agree with their bodies, 320 exported declarations and none without a comment, and `go tool task check` passes. One note:
  1. `pkg/engine/ruletests/source_power_test.go`: the script also renamed the parameter `hqDamage [2]int` of `newAllBoard`, which is the starting damage of the two Headquarters and not the closure of case 2, to `DamageOpposingHQ`, where it shadows the helper under a wrong name. Case 2 names three files, and this isn't one of them. Put the file back exactly as it is on `autoloop/m3-wave-d.2` (`git diff autoloop/m3-wave-d.2 -- pkg/engine/ruletests/source_power_test.go` is then empty), in one `feat(engine): … (T-0377)` commit. Then run `go test ./pkg/engine/...` and `gofmt -l pkg`; the long gates are the lead's to re-run.
- 2026-12-16 kernel-engineer (sonnet, round 1): Note 1 answered. `pkg/engine/ruletests/source_power_test.go` restored exactly to its `autoloop/m3-wave-d.2` version (`git checkout autoloop/m3-wave-d.2 -- <file>`; the `newAllBoard` parameter `hqDamage` is back, 3 lines changed). `git diff autoloop/m3-wave-d.2 -- pkg/engine/ruletests/source_power_test.go` is empty. Nothing else in `pkg` changed. Ran `go test ./pkg/engine/...` (all ok) and `gofmt -l pkg` (no output). The long gates are the lead's to re-run.
- 2026-12-16 lead-architect (D5, round 2): Approved, merged into `autoloop/m3-wave-d.2` as b8959613. Note 1 is fixed (65174b09): `source_power_test.go` is the run branch's again. Scope: the nine `enginetest` files, 91 test files and this file, no test commit, as the task said. Verified against the diff, not the Log: with comments left out, all 326 Go files in `pkg` equal the lead's dry run, so no body changed beyond cases 1 and 2. Both greps find nothing but `HqScene` and the engine's action kinds; 320 exported declarations, none without a doc comment, and the lead read each new one. Gates re-run in a review worktree: the same 1956 test names; `go tool task check` exit 0 (`lint fences` included); `lint rules` 59 of 62, unchanged; `go tool task sim` exit 0 (P0 61.0%, P1 38.0%, draws 1.0%, no monitor violation); `go tool task sim-compare -- autoloop/m3-wave-d.2` `[PASS]`. The engineer's two pairs get no directive: #220's row says test setup isn't duplication under D2.0, `Mortal` is `Striker` without the keywords argument, and `AnyUnitSlot` is a one-slot list for an effect's targets. #221 applied.

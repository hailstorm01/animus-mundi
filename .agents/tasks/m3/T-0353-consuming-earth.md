---
id: T-0353
title: "Consuming Earth: kill chosen opposing unit with power up to your structures' total Requisition yield (wave C card, flash)"
kind: card
tier: flash
wave: C
status: tests-review
branch: m3/autoloop-wave-c/T-0353-consuming-earth
depends_on: [T-0343]
claims: [card:Consuming Earth]
cards: [Consuming Earth]
requirements: [FR-MNV-001, FR-TGT-001, FR-TGT-003, FR-CBT-003, FR-KWD-002h]
---

## Goal
*Consuming Earth* (Concordia Maneuver, R0 T3, two copies in `data/decks/concordia-starter.txt`): *"Kill chosen opposing unit with power less than or equal to the total Requisition yield of all structures you control."* It only combines shapes that are `done`: one opposing-unit target slot whose filter reads `StatPower` against T-0343's `Filter.Bound` `BoundRequisitionYield` (survey §3 G10: the total printed Requisition yield of the structures the ability's controller controls, read at every filter check, so again on resolution, `FR-TGT-003`), and an `OpKill` step on that target. It leaves `cards.NotYetExecutable`.

Covers:
- The definition in `concordiaDefs` (`pkg/engine/cards/concordia.go`), as under Definition below.
- The name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).

## Inputs
- Card (`data/cards/maneuvers-concordia.csv` line 10): Concordia Maneuver, Requisition 0, Tactics 3, Rare, `needsRework` `false`.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §6 row (line 139: `OpKill` chosen opposing unit, power ≤ the sum of own structures' Requisition yields, `FR-TGT-003`, G10), §3 G10 (line 64), §2 wave C row (line 37).
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-MNV-001` (line 394: enacting a Maneuver, paying its cost) and `SVY-R29` (line 395: a Maneuver can be enacted only if its exactly-one target slots have a legal target); `FR-TGT-001` (line 408: a chosen target meets every stated criterion; `SVY-R57`, line 413, only stated criteria count, so a unit in Reserves and an Exhausted one are legal); `FR-TGT-003` (line 436: verified again on resolution; a target that no longer meets a dynamic stat criterion, naming *Consuming Earth* when allied structures are destroyed before resolution, is illegal); `FR-KWD-002h` (an opposing Ward unit is never a legal target); `FR-CBT-003` and `SVY-R55` (a kill never affects a Headquarters; here the slot takes units only).
- Board directives: none due here (#181 is Deliverable 6a's; #182 the *Dread Manifestation* task's; #185 (4) the *Awaken Nightmare* task's; #188, #189 later waves'; #198 is asked before the *Cathedral of Self* task).
- Design note: `docs/architecture/m3-full-catalog.md`, Boundaries (`pkg/engine/cards`), Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` a3255508: `Filter.Bound` and `BoundRequisitionYield` ([ability.go:358-382](../../../pkg/engine/ability/ability.go)); `Game.withinStat` and `Game.statBound` ([filter.go:46-66](../../../pkg/engine/filter.go): structures the controller controls, Readied or Exhausted, in any zone; units and Headquarters don't count; inclusive); `assetStat` ([filter.go:86-96](../../../pkg/engine/filter.go): `StatPower` is effective power, `Game.Power`). Existing tests of the generic shape, with a synthetic Maneuver of the same definition: `filter_bound_test.go` (T-0343: options up to the bound, inclusive; only structures you control count, an Exhausted one and a taken one included; no structures is 0, and no legal target means no Enact; the bound read again on resolution). Their helpers `yieldStructure`, `boundDestroyed` and the recorder setup are in the same package, as are `enactAsk`, `wantOptions`, `chooseAsset` and `enactAction`.

### Definition (the engineer adds it to `concordiaDefs`, first in the map, before *Echoing Nightmare*)
- `"Consuming Earth"`, `Text`: `[]string{"Kill chosen opposing unit with power less than or equal to the total Requisition yield of all structures you control."}`.
- `Effect.Targets`: one, `{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit, Stat: ability.StatPower, Bound: ability.BoundRequisitionYield}}` (no `AtMost`, no zone: either battlefield zone).
- `Effect.Steps`: one, `{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}`.

A lead probe with this definition on the run branch at a3255508 (written by the session cut off at its usage limit, runner record `20261201-102907-5.json`; this session read its saved outputs, then removed it) passed `go tool task check` (every linter `PASS`) and `go tool task sim-matrix` (both halves `[PASS]`; starter ANIMUS v PATH, the `go tool task sim` pairing, P0 58.5% / P1 39.5% / draws 2.0%, unchanged).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
A new file, `pkg/engine/cards_concordia_consuming_earth_test.go` (one file per Concordia card), from the CSV text, loading the real card (`s.card("Consuming Earth")`), in the style of `cards_concordia_seismic_test.go`. Player 0 enacts it and is the active player. Give it with `s.givePaid(0, card, 0, 3)` unless a case says otherwise. Use `yieldStructure` (from `filter_bound_test.go`) for structures with a given Requisition yield, and reuse the existing helpers (`s.put`, `s.putScratch`, `s.reject`, `s.do`, `s.alive`, `enactAsk`, `enactAction`, `wantOptions`, `chooseAsset`, `inHand`, `inDiscardPile`, `unit`, `structure`, `boundDestroyed`, the recorder as `TestFR_TGT_003_YieldBoundIsReadAgainOnResolution` sets it).

- `TestCard_ConsumingEarth_KillsChosenOpposingUnitUpToTheTotalYield` (`FR-MNV-001`, `FR-TGT-001`, `SVY-R57`): player 0 controls a structure of yield 2 (Exhausted) and one of yield 1, plus an allied unit of power 0; player 1 controls units of power 3 in the Main Theater, power 3 in Reserves (Exhausted) and power 4 in the Main Theater, and a structure of power 0. The enact's target decision offers exactly the two power 3 units (inclusive bound 3; not the power 4 unit, the allied unit, the opposing structure or either Headquarters). Choosing the Main Theater power 3 unit kills it: it is no longer on the battlefield and its card is in player 1's discard pile; every other asset stays; player 0's pool is empty, and *Consuming Earth* is in player 0's discard pile.
- `TestCard_ConsumingEarth_ReadsEffectivePower` (`FR-TGT-001`): player 0 controls a structure of yield 2. Player 1's unit of printed power 1 with a Layer 5 `+2` power modifier (effective 3) is not offered; player 1's unit of printed power 4 with a Layer 5 `-2` power modifier (effective 2) and an unmodified unit of power 2 are offered (two options, so the choice is asked: a single legal option takes the fast path, `FR-MOD-001` §1, FRD 01 line 449, and is never asked). The modified unit, put first so it is option 0, is chosen and killed; the other two stay.
- `TestCard_ConsumingEarth_NeedsALegalTarget` (`FR-MNV-001`, `SVY-R29`): (a) player 0 controls no structure, and player 1 has only a unit of power 1: the enact is rejected, the card stays in hand, and player 0 still has T3; (b) player 0 controls a structure of yield 1, and player 1 has a unit of power 2 and a face-down Scratch Company (`s.putScratch(1)`), which is a 1/1 unit (`FR-ZON-005`, `scratchFace` in `card.go:84-95`): it is enacted (the Scratch Company is the one legal target, taken by the fast path), the Scratch Company is no longer on the battlefield, and the power 2 unit stays.
- `TestCard_ConsumingEarth_CostsThreeTactics` (`FR-MNV-001`): with a legal target (a yield 1 structure for player 0, a power 1 opposing unit), a pool of R9 T2 rejects the enact and the card stays in hand.
- `TestCard_ConsumingEarth_WardUnitIsNotOffered` (`FR-KWD-002h`): player 0 controls a structure of yield 5; player 1's power 1 unit with Ward (`ability.Keywords{Ward: true}`) is not offered, and player 1's two other power 1 units are (two options, so the choice is asked, `FR-MOD-001` §1).
- `TestCard_ConsumingEarth_TargetIllegalWhenTheYieldDropsBeforeResolution` (`FR-TGT-003`, line 436): player 0 controls structures of yield 2 and yield 3, player 1 a unit of power 5, which player 0 chooses. When *Consuming Earth* is placed (a recorder on the `place` event of the card named `"Consuming Earth"`), the yield 3 structure leaves the battlefield. On resolution the target is illegal: it is still on the battlefield, `boundDestroyed` finds no destroy event for it, and *Consuming Earth* is in player 0's discard pile. A second case where the unit has power 2 (still within the new bound 2) kills it.
- **Existing tests:** every other test passes unchanged, including `TestCards_Executable` and `TestDefs_MatchRulesText` with the name removed from `NotYetExecutable`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/cards/concordia.go` (the definition)
- `pkg/engine/cards/cards.go` (remove the name from `NotYetExecutable`)
- Tests (the `test(T-0353)` commit only): `pkg/engine/cards_concordia_consuming_earth_test.go` (new)

## Done When
- [ ] The tests above are committed as `test(T-0353): …`, and the card tests fail before the implementation
- [ ] The card tests pass: `go test ./pkg/engine -run TestCard_ConsumingEarth`
- [ ] `go test ./pkg/cardcheck` passes with the name removed
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` runs clean on the starter decks
- [ ] `go tool task sim-matrix` exits 0 (just over two minutes: use a timeout above the two-minute default)

## Log
- 2026-12-01 lead-architect (wave C run, row 14's session): Written in full against `autoloop/m3-wave-c` a3255508, the next wave C card in the order the last row gave. The session before this one (runner record `20261201-102907-5.json`) ended on a usage limit (`api_error` 429, `usage_limit_reached`) after probing this Definition and before writing the task; this session read its saved probe outputs (`check` and `sim-matrix` both pass), then removed its worktree and files. `main` has no commits the run branch lacks. Board read (D2.0, and again before this commit): no directive is due here (#181, #182, #185 (4), #188 and #189 name other tasks; #198 is asked before the *Cathedral of Self* task), and no waiting trigger has fired: no each-player effect (#71), no cost on a mode (#91 (2)), no deck search (#106), no tuck (#142), no draw or end-of-turn hook (#15 (2)), no pile round trip (#183 (2)), no `needsRework` row (#184; `git grep -i '"true"' data/cards` finds none), no *Gemstone Titan* and no strict or source-read bound (#197, #199: this bound is `BoundRequisitionYield`, *"or less"*), and the mode is still `serial` (#6, #7). Searched `pkg/engine` and the task archive: every part of the Definition exists (T-0343's `Filter.Bound` with `BoundRequisitionYield`, `OpKill` on a target), and `filter_bound_test.go` already pins the generic shape with a synthetic copy of this Definition, so the card tests check the real card. No kernel change and no duplicate. Status `tests` on `m3/autoloop-wave-c/T-0353-consuming-earth`, from `autoloop/m3-wave-c`.
- 2026-12-01 rules-test-author: Wrote `pkg/engine/cards_concordia_consuming_earth_test.go`, committed as `test(T-0353)`. Tests: `TestCard_ConsumingEarth_KillsChosenOpposingUnitUpToTheTotalYield`, `_ReadsEffectivePower`, `_NeedsALegalTarget` (two subtests), `_CostsThreeTactics`, `_WardUnitIsNotOffered`, `_TargetIllegalWhenTheYieldDropsBeforeResolution` (two cases). They fail now (card not yet executable); `go vet` clean, `cardtown lint rules` PASS. Helpers requested: none. Cases left out: none.
- 2026-12-01 lead-architect (D4): tests returned (round 1), status `tests`. With the lead's probe Definition, three tests still fail for reasons in the tests (two of them from the lead's own task text, now corrected above):
  1. `TestCard_ConsumingEarth_ReadsEffectivePower` (line 58, *"asked 0"*): only one unit is legal, so the kernel takes the single-option fast path (`FR-MOD-001` §1, FRD 01 line 449) and asks nothing, and `enactAsk` finds no target question. Add an unmodified opposing unit of power 2, put after the `-2` unit, so two units are offered; check `wantOptions` lists both, the `-2` unit (option 0) is killed, and the `+2` unit and the power 2 unit stay.
  2. `TestCard_ConsumingEarth_NeedsALegalTarget`, subtest (b) (line 87, *"Enact rejected"*): a face-down Scratch Company is a 1/1 unit (`FR-ZON-005`, `scratchFace` at `card.go:84-95`); `SVY-R59` makes only its costs 0. The task said power 0, which was wrong. As the corrected bullet says: player 0 controls a yield 1 structure, player 1 has a power 2 unit and the face-down Scratch Company; it is enacted (fast path), the Scratch Company is killed and the power 2 unit stays. Rename the subtest to match (power 1, not power 0).
  3. `TestCard_ConsumingEarth_WardUnitIsNotOffered` (line 116, *"asked 0"*): the same fast path as note 1. Add a second plain power 1 opposing unit, and `wantOptions` lists the two plain units.
  Everything else stands: the other three tests and subtest (a) check what `FR-MNV-001`, `SVY-R29`, `FR-TGT-001`, `SVY-R57` and `FR-TGT-003` say, and pass with the probe Definition. Edit only these three in the `test(T-0353)` commit's file, as a new commit on the task branch before the implementation (the tests are not yet protected: no engineer has run).
- 2026-12-01 rules-test-author (round 2): Fixed the three lead notes in `cards_concordia_consuming_earth_test.go`: (1) `ReadsEffectivePower` adds an unmodified power 2 unit, two options offered, the -2 unit chosen and killed; (2) `NeedsALegalTarget` (b) now has a yield 1 structure, a power 2 unit and the 1/1 face-down Scratch Company, which is killed by the fast path while the power 2 unit stays; (3) `WardUnitIsNotOffered` adds a second plain power 1 unit. No other change; vet clean, tests still fail until the card is implemented. Helpers requested: none.

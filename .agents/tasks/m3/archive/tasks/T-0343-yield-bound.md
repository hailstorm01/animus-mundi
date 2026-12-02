---
id: T-0343
title: "Filter.Bound: a stat bound computed whenever the filter is checked, first the total Requisition yield of your structures (wave C shape G10, sonnet)"
kind: shape
tier: sonnet
wave: C
status: done
branch: m3/autoloop-wave-c/T-0343-yield-bound
depends_on: []
claims: [shape:Filter.Bound (where a filter's stat bound comes from; BoundFixed, the zero value, is Filter.AtMost), shape:BoundRequisitionYield (the total printed Requisition yield of the structures the ability's controller controls, read whenever the filter is checked, so at both verification stages)]
cards: []
requirements: [FR-TGT-001, FR-TGT-003]
---

## Goal
A filter's stat bound can be computed instead of a constant (survey §3 G10: *"`Filter.AtMost` is a constant"*). `ability.Filter` gains `Bound`, which says where the bound of `Stat` comes from: `BoundFixed`, the zero value, is `AtMost` as today, and `BoundRequisitionYield` is the total Requisition yield of the structures the ability's controller controls. The bound is read every time the filter is checked, so a target is checked against the bound of that moment at both verification stages (`FR-TGT-003`, whose text names this case: *"Consuming Earth when allied structures are destroyed before resolution"*). This is *Consuming Earth*'s *"Kill chosen opposing unit with power less than or equal to the total Requisition yield of all structures you control"*.

Not this task:
- *Consuming Earth*'s definition: its card task (wave C).
- G10's other half, *Gemstone Titan*'s strict bound read from its source (*"with Current Health less than this unit's power"*, wave G): directive #199, waiting for that card's task, on the board in this commit (D2.4).

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-TGT-001` (line 412, *Dynamic Stats*: a stat comparison against current effective stats; line 410: *"structure or Headquarters"* are separate entity classes, so a Headquarters is not a structure); `FR-TGT-003` (line 436: legality checked at placement and again before resolution, and a target that *"no longer satisfies dynamic stat/filter criteria (e.g., Consuming Earth when allied structures are destroyed before resolution)"* becomes illegal); line 241 (*Requisition Yield*, a printed stat); line 233 (card types are mutually exclusive).
- Card text, `data/cards/maneuvers-concordia.csv` line 10: *Consuming Earth*, 0 Requisition / 3 Tactics, *"Kill chosen opposing unit with power less than or equal to the total Requisition yield of all structures you control."*
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G10 (line 64), §2 wave C row (line 37), §6 *Consuming Earth* row (line 139).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 309, the `Stat`, `AtMost` row of the `Filter` table. It gains `Bound` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 39 (the `Filter` line, which the lead updates in this task's commit).
- The code, at `autoloop/m3-wave-c` 73ecfd60:
  - `ability.Filter`, [ability.go:343-355](../../../../../pkg/engine/ability/ability.go): `Stat` and `AtMost` (lines 352-353), and `ability.Stat` after it.
  - [filter.go](../../../../../pkg/engine/filter.go): `withinStat` (lines 46-50) is the one comparison, called by `cardMeets` (line 40, cards in piles and the deck) and `matchesFilterAt` (line 165, battlefield assets). Every filter check goes through one of those two: targeting at placement (`targeting.go:99`, `legalTarget`) and again at resolution (`effects.go:50`), "all" steps, picks, costs and watching triggers.
  - `Game.Assets` ([state.go:230](../../../../../pkg/engine/state.go)), every battlefield asset; `Asset.Printed()`; `Card.ReqYield`. Generating Requisition reads `as.Printed().ReqYield` ([resources.go:33-36](../../../../../pkg/engine/resources.go)): no layer changes a yield.
  - Test helpers: `maneuver`, `enactAction`, `s.give`, `s.put`, `s.script`, `s.reject`, `s.alive`, `targetAsk` (`cards_path_fleshshaper_test.go:49`), `wantOptions`, `structure` (Requisition yield 2), `hq` (Requisition yield 1), `unit`; the `readinessManeuver` / `readinessOptions` pattern (`filter_readiness_test.go`); the change-at-`place` pattern of `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` (`if_killed_test.go:183`: a `recorder` on `s.g.obs`, `s.g.removeFromBattlefield`); `effectEvents`.
- No definition sets `Bound`, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/ability/ability.go`:
  - A new type after `Stat`'s constants:
    ```go
    // Bound is where a filter's stat bound comes from (Filter.Bound). It is read
    // every time the filter is checked, so at both verification stages (FR-TGT-003).
    type Bound int

    const (
    	BoundFixed            Bound = iota // the zero value: Filter.AtMost
    	BoundRequisitionYield              // the total printed Requisition yield of the structures the ability's controller controls ("the total Requisition yield of all structures you control"); a Headquarters is not a structure; AtMost is ignored
    )
    ```
  - `Filter` gains `Bound Bound` right after `AtMost`, commented `// where the bound of Stat comes from: BoundFixed (zero) is AtMost; means nothing while Stat is StatNone`. `Stat`'s comment ends *"must be the bound (Bound) or less"* in place of *"must be AtMost or less"*, and `AtMost`'s reads *"the bound of Stat while Bound is BoundFixed"*.
- `pkg/engine/filter.go`:
  - `withinStat(f, v)` becomes the method `(g *Game) withinStat(ctl PlayerID, f ability.Filter, v int) bool`: true when `f.Stat` is `StatNone`, else `v <= g.statBound(ctl, f)`. Its two callers pass the `ctl` they already have. The free function is deleted (ADR 0007: no wrapper keeps it).
  - A new `(g *Game) statBound(ctl PlayerID, f ability.Filter) int`: `f.AtMost` for `BoundFixed`; for `BoundRequisitionYield`, the sum of `a.Printed().ReqYield` over `g.Assets()` with `a.Controller == ctl` and `a.Printed().Type == TypeStructure` (readied or exhausted, any zone; units and Headquarters don't count).
  - The doc comments of `withinStat`, `cardMeets` and `matchesFilterAt` say *"the bound"* where they say *"AtMost"* (only where they do).
- Nothing else: no load rule (as with `AtMost`, `Bound` means nothing without a `Stat`, and an aura's filter has no `Stat`: `checkShapeReads` already rejects one), no card definition.

## Tests
New scenario tests go in `pkg/engine/filter_bound_test.go`. Cards are synthetic. Player 0 is the active player and enacts a free Maneuver, "Test Earth" (`maneuver`, 0/0), with one target slot, `ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit, Stat: ability.StatPower, Bound: ability.BoundRequisitionYield}}`, and one step, `{Op: ability.OpKill, Subject: ability.SubjectTarget, Target: 0}`. A structure's Requisition yield is set on its card (`c := structure(...); c.ReqYield = n`). Check the offered options with `wantOptions` (exactly those, not only that one is there). Each test names its `// Covers:` line.

1. `TestFR_TGT_001_YieldBoundOffersUnitsUpToTheTotalYield` (`// Covers: FR-TGT-001`): player 0 controls two structures with Requisition yields 2 and 3 (a total of 5). Player 1 controls units of power 4, 5 and 6 in the Main Theater and one of power 1 in Reserves, and a structure of power 0. The target question offers exactly the power 1, 4 and 5 units (the bound is inclusive, and kind and allegiance still apply). Picking the power 5 unit kills it.
2. `TestFR_TGT_001_YieldBoundCountsOnlyTheStructuresYouControl` (`// Covers: FR-TGT-001`): player 0 controls an exhausted structure with yield 2, a readied structure with yield 1, two units (yield 1 each) and its Headquarters (yield 1), and also controls a structure with yield 1 that player 1 owns (put for player 1, then its `Controller` set to 0, as a control change leaves it). Player 1 controls a structure with yield 4. The bound is 4 (2 + 1 + 1: units, Headquarters and player 1's structure don't count; an exhausted structure does). Player 1's units of power 4 and 5: only the power 4 unit is offered.
3. `TestFR_TGT_001_YieldBoundWithNoStructuresIsZero` (`// Covers: FR-TGT-001, FR-MNV-001`): player 0 controls no structure. Cases: (a) player 1 controls units of power 0 and 1: only the power 0 unit is offered; (b) player 1 controls only a unit of power 1: the Maneuver can't be enacted (`s.reject(enactAction(inst))`), and the card stays in player 0's hand.
4. `TestFR_TGT_003_YieldBoundIsReadAgainOnResolution` (`// Covers: FR-TGT-003`): player 0 controls structures with yields 2 and 3 (a bound of 5) and enacts the Maneuver. At its `place` event (a `recorder` on `s.g.obs`), the yield 3 structure leaves the battlefield (`s.g.removeFromBattlefield`), so the bound is 2 when the Maneuver resolves. Cases: (a) the chosen target is a power 5 unit: it is illegal on resolution and is not killed (still on the battlefield, no kill or destroy event for it); (b) the chosen target is a power 2 unit: still legal, and it is killed.

No existing test changes. Before the implementation, the new tests fail to compile only on the missing `ability.Bound` names.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/filter.go`.
- Tests (the `test(T-0343)` commit only): `pkg/engine/filter_bound_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0343): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0343)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition sets `Bound`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 3): Written in full against `autoloop/m3-wave-c` 73ecfd60, wave C's second shape task (survey §2 row C, G10; G9 is T-0342, done). Board directives first (D2.0): nothing is `open: before` this task; #182 and #187 are the *Dread Manifestation*, *Sandstorm Lightbringer* and *Redlined Brawler* card tasks', and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197: no *Gemstone Titan*). No existing equivalent: the one stat comparison is `withinStat`, which this task widens in place, and nothing sums yields (generating Requisition reads one asset's `Printed().ReqYield`, as the bound does). G10's strict bound read from the source (*Gemstone Titan*, wave G) is directive #199, in this commit (D2.4). FRD 02 line 309 gains `Bound` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7). The M2 design note's `Filter` line is updated in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0343-yield-bound`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Wrote `pkg/engine/filter_bound_test.go` (committed `test(T-0343)`): `TestFR_TGT_001_YieldBoundOffersUnitsUpToTheTotalYield`, `TestFR_TGT_001_YieldBoundCountsOnlyTheStructuresYouControl`, `TestFR_TGT_001_YieldBoundWithNoStructuresIsZero` (two subtests), `TestFR_TGT_003_YieldBoundIsReadAgainOnResolution` (two subtests). Helpers requested: none (local helpers `earthManeuver`, `yieldStructure`, `boundDestroyed` live in the test file). `go vet` fails only on the missing `ability.Bound`/`BoundRequisitionYield`/`Filter.Bound`; `cardtown lint rules` passes. Cases left out: none.
- 2026-11-30 lead-architect (D4, round 1): changes to the tests. Against the lead's probe of the Shape, tests 1 and 4 pass, and two fail for a reason in the tests, not the Shape: with exactly one legal target, the target is chosen without asking (`FR-MOD-001`'s single-option fast path), so `enactAsk` finds no target question (`asked 0`). Notes:
  1. `TestFR_TGT_001_YieldBoundCountsOnlyTheStructuresYouControl`: give player 1 units of power 3, 4 and 5 (in place of 4 and 5), so the bound of 4 offers exactly the power 3 and 4 units, not the power 5 one. Every other part of the setup stays: each wrong count (the Headquarters, the units, the opposing structure, leaving out the exhausted or the taken structure) still changes the options.
  2. `TestFR_TGT_001_YieldBoundWithNoStructuresIsZero`, case (a): give player 1 two units of power 0 and one of power 1, so the bound of 0 offers exactly the two power 0 units. Case (b) stays.
  Nothing else changes.
- 2026-11-30 rules-test-author (D4 round 1 fix): applied notes 1 and 2 in `pkg/engine/filter_bound_test.go` (committed `test(T-0343)`). Note 1: player 1's units are now power 3, 4 and 5; the bound of 4 offers exactly the power 3 and 4 units. Note 2: case (a) now has two power 0 units (Main Theater and Reserves) and one power 1; the bound of 0 offers exactly the two power 0 units. Nothing else changed; `go vet` fails only on the missing `ability.Bound` names. Helpers requested: none.
- 2026-11-30 lead-architect (D4, round 2): tests approved. 84eb196d adds tests 1 to 4 in the new `filter_bound_test.go`; aad4aaed applies the round 1 notes (two legal targets in test 2 and case 3 (a), so the target question is asked). Each checks what the Goal and the cited rules say: an inclusive bound equal to the total printed Requisition yield of the structures the controller controls (`FR-TGT-001`; a Headquarters is not a structure, line 410), exhausted and taken structures included, units, the Headquarters and opposing structures not; a bound of 0 with no structure, and no Enact with no legal target (`FR-MNV-001`); and the bound read again on resolution (`FR-TGT-003`, line 436's own *Consuming Earth* example). Against the lead's probe of the Shape all pass, with the whole `pkg/engine` suite; each of five lead mutants fails 1 to 5 of them (the Headquarters counted: 5; units counted: 5; the owner in place of the controller: 1; exhausted structures left out: 1; both players' structures: 2). Status `ready`, tier `sonnet`.
- 2026-11-30 kernel-engineer: Implemented per Shape. `ability.Bound` (BoundFixed, BoundRequisitionYield) and `Filter.Bound` in ability.go, comments of Stat/AtMost updated. In filter.go the free `withinStat` became `(g *Game) withinStat(ctl, f, v)` (both callers pass their ctl; old name deleted, no wrapper) and new `(g *Game) statBound` sums `Printed().ReqYield` over `g.Assets()` controlled by ctl with Type TypeStructure. Reuse search: no existing yield summing or bound helper; Assets/Printed reused. Commands: YieldBound tests pass; `go tool task check` pass (after `task fmt` fixed ability.go alignment); `task sim` pass; `task sim-compare -- autoloop/m3-wave-c` pass (byte-identical); `task sim-matrix` exit 0. Reviewer: the bound is recomputed per check (iterates all assets), so cost scales with filter checks, only for Bound set.
- 2026-11-30 lead-architect (D5, wave C run, session 3): approved and merged into `autoloop/m3-wave-c` (merge a1c99e99). Scope: only the two `Allowed Files` and the task file changed after the approval commit 939cc9a6, and no test changed after the `test(T-0343)` commit aad4aaed. Fences: no card name, and no definition sets `Bound`. Reuse: the one stat comparison, `withinStat`, became the method `Game.withinStat` in place, both callers updated and the free function deleted with no wrapper (ADR 0007, `git grep` finds no old call); `statBound` reads `Game.Assets` and `Printed().ReqYield`, as generating Requisition does; no duplicate. Rules fidelity: an inclusive bound, the total printed Requisition yield of the structures the controller controls in any state and zone, read at every filter check, so again on resolution (`FR-TGT-001`, `FR-TGT-003`). Gates re-run in a review worktree of the task branch: `go tool task check` exit 0, `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, `go tool task sim-matrix` exit 0. FRD 02 line 309 gains `Bound` by sync handoff to `pm-frd-drafter`, noted in the run-file row (not dispatched in a wave run, D7.7).

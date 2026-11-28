---
id: T-0333
title: "Filter.Readiness: a filter's readiness criterion, Readied or Exhausted (`FR-TGT-001`; wave B shape G5, sonnet)"
kind: shape
tier: sonnet
wave: B
status: tests-review
branch: m3/autoloop-wave-b/T-0333-filter-readiness
depends_on: [T-0330]
claims: [shape:Filter.Readiness (ability.Readiness with ReadinessAny, the zero value, ReadinessReadied and ReadinessExhausted; read for battlefield assets by matchesFilterAt, so by targets, untargeted steps, costs, auras, replacements and watchers alike)]
cards: []
requirements: [FR-TGT-001, FR-TGT-003, FR-MNV-001]
---

## Goal
A filter can require a readiness state (survey §3 G5, `FR-TGT-001` "Readiness, Subtypes & Dynamic Stats": "Any required readiness state (*Readied* or *Exhausted*)"): `ability.Filter` gains `Readiness`, whose zero value `ReadinessAny` means any state, and `ReadinessReadied` or `ReadinessExhausted` admit only battlefield assets in that state. `matchesFilterAt` reads it, so every reader of a battlefield filter (target slots, untargeted steps, cost choices, auras, replacements, watchers) gets it at once. Only printed text sets it ("chosen exhausted allied asset", *Visionary's Insight*; "chosen exhausted non-Scratch unit", *Frostfire Breath*): Regroup takes none (`SVY-R57`, directive #186 (1)), so *Armored Charge* and *Tempest Runner* stay as they are. No card uses it in this task; *Visionary's Insight* is T-0334, queued, and *Frostfire Breath* also needs G7.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-TGT-001` Conjunction Eligibility (lines 407-412; line 412 lists the readiness state) and Only Stated Criteria Count (line 413, `SVY-R57`, line 18: a criterion is applied only when the text prints it); `FR-ZON-003` Readiness State (line 251: every battlefield Asset is Readied or Exhausted); `FR-MNV-001` with `SVY-R29` (line 395: a Maneuver needs a legal entity in each exactly-one slot; an "up to N" slot never stops it); `FR-TGT-003` (a target that becomes illegal before resolution is skipped, and the card still goes to the Discard pile, line 395); `FR-ZON-005` (a face-down Scratch Company Deploys Exhausted); `FR-KWD-002n` (line 654: "Text that needs an Exhausted target says so").
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G5 (line 59: "A readiness field on `Filter`, whose zero value means any"), §2 wave B row (line 36), §6 rows for *Frostfire Breath* (line 137) and *Visionary's Insight* (line 180).
- Board directive #186 (1): "G5's filter is only for printed criteria." No card definition gains `Readiness` here.
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B); `docs/architecture/m2-ability-model.md` line 39, the `Filter` vocabulary, which said "Readiness is not a filter criterion" and is updated by the lead in this task's commit.
- The code, at `autoloop/m3-wave-b` d15ecef6:
  - `ability.Filter`, [ability.go:344-354](../../../pkg/engine/ability/ability.go); `Stat` and `AtMost` are its last fields. `ScratchCompany` ([ability.go:434-442](../../../pkg/engine/ability/ability.go)) is the enum form to copy: a type, a doc comment, and a const block whose zero value means no criterion.
  - `matchesFilterAt`, [filter.go:147-165](../../../pkg/engine/filter.go): the one battlefield matcher, called by `legalTarget` (targets, with Ward on top), `matchesFromSource` (auras and replacements), `stepAssets` (untargeted steps) and `costDecision` (cost choices). `cardMeets` and `matchesCard` (`filter.go:21-45`) read a card in a pile or a deck, which has no readiness.
  - `costDecision`, [costs.go:66-69](../../../pkg/engine/costs.go): an exhaust cost leaves out an Exhausted asset itself, whatever its filter says (`FR-TRN-003a`, `SVY-R17`). It stays: it is the cost's rule, not a printed criterion (*Funeral Fungus* prints "a readied allied unit", and its `CostExhaust` filter needs no `Readiness`).
  - `Asset.Exhausted` ([state.go:71](../../../pkg/engine/state.go)); `exhaust` and `ready` (`state.go:324-345`) are the one writers. A Headquarters is an `*Asset` (`Player.HQ`, `state.go:103`) and can be Exhausted.
  - Test helpers: `maneuver`, `enactAction`, `offersEnact` (`maneuver_test.go:21-33`), `tgt` and `wantOptions` (`targeting_test.go:20`, `:68`), `targetAsk` (`cards_path_fleshshaper_test.go:49`), `recorder` (`events_test.go:20`), `effectSource` and `effectEvents` (`effect_events_test.go:15`), `activate` (`activated_test.go`), `s.put`, `s.putScratch`, `s.give`, `s.do`, `s.script`, `s.asked`, `s.wantDamage` (`scenario_test.go`).
- No definition sets the field, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-b`).

## Shape
- `pkg/engine/ability/ability.go`:
  - `Filter` gains a last field, `Readiness Readiness`, commented: `ReadinessAny` (zero) means any; else only battlefield assets in that state ("chosen exhausted unit", `FR-TGT-001`). A card in a pile or a deck has no readiness, so this criterion is never read for one.
  - A new type after the `Filter` methods and before `ScratchCompany`: `// Readiness is a filter's readiness criterion: the state a battlefield asset must be in (FR-TGT-001). Only printed text sets it: Regroup takes none (SVY-R57), and an exhaust cost needs a Readied asset whatever its filter says.` with `type Readiness int` and a const block: `ReadinessAny Readiness = iota` (the zero value: Readied or Exhausted), `ReadinessReadied` (only Readied assets, "readied"), `ReadinessExhausted` (only Exhausted assets, "exhausted").
- `pkg/engine/filter.go`:
  - `matchesFilterAt` checks it right after the zone check (`f.InPile() || !zoneMatches(...)`) and before the stat check, through a new `readinessMatches(r ability.Readiness, a *Asset) bool` at the end of the file: `ReadinessReadied` is `!a.Exhausted`, `ReadinessExhausted` is `a.Exhausted`, anything else `true`. Add "Readiness: its current state" to `matchesFilterAt`'s doc comment list.
  - `cardMeets`' doc comment ("It reads no zone criterion") becomes "It reads no zone or readiness criterion".
  - Nothing else: `costDecision`'s exhaust rule, `CostExhaustSelf` and the actions' readiness checks stay as they are. No card definition changes.

## Tests
New tests go in `pkg/engine/filter_readiness_test.go`. Cards are synthetic (`unit`, `structure`, `maneuver`). Player 0 is the active player. A slot with a readiness criterion is a `ability.Target{Filter: ability.Filter{...}}` written out (not `tgt`, which takes no readiness). Set `a.Exhausted = true` directly in setup to exhaust an asset, including a Headquarters (`s.g.Players[p].HQ`, or however the scene exposes it). Where a case reads the target question, give it at least two legal assets so the Single-Option Fast-Path (`FR-MOD-001` §1) doesn't take the pick. Use a zero-cost Maneuver whose one step is harmless to the assets it might hit (a heal of 1, or damage below every health), so nothing dies.

1. `TestFR_TGT_001_ExhaustedCriterionOffersOnlyExhaustedAssets`: a slot `Filter{Allegiance: ability.AllegianceAllied, Readiness: ability.ReadinessExhausted}` (Kinds zero: any asset). On the battlefield: an Exhausted allied unit in the Main Theater and one in Reserves, a Readied allied unit, an Exhausted allied structure, an allied Scratch Company (`s.putScratch(0)`, which enters Exhausted), player 0's Headquarters Exhausted, player 1's Exhausted unit and player 1's Headquarters Exhausted. The target question offers exactly the two Exhausted allied units, the structure, the Scratch Company and player 0's Headquarters.
2. `TestFR_TGT_001_ReadiedCriterionOffersOnlyReadiedAssets`: the mirror, with `ReadinessReadied`: two Readied allied units, an Exhausted allied unit, a Readied allied structure, an allied Scratch Company (Exhausted), player 0's Headquarters Readied, and player 1's Readied unit. The question offers exactly the two Readied allied units, the structure and player 0's Headquarters.
3. `TestFR_TGT_001_NoReadinessCriterionOffersEitherState`: the zero value: a slot `Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}` offers both a Readied and an Exhausted allied unit.
4. `TestFR_TGT_001_ReadinessAndOtherCriteriaAreAConjunction` (*Frostfire Breath*'s slot, synthetic): `Filter{Kinds: ability.KindUnit, Scratch: ability.ScratchExcluded, Readiness: ability.ReadinessExhausted}` offers an Exhausted face-up unit of each player, and not a Readied face-up unit, an Exhausted Scratch Company, or an Exhausted structure.
5. `TestFR_MNV_001_ExhaustedSlotNeedsAnExhaustedAsset` (`// Covers: SVY-R29`): a Maneuver whose one exactly-one slot is `Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}` is not offered (`offersEnact`) while player 0's only units are Readied. Once one of them is Exhausted, it is.
6. `TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped`: the slot of test 5 with a step dealing 1 damage to it, over two Exhausted allied units. The chosen one is readied after the Maneuver's placement and before its resolution, through a `recorder` whose `onEvent` sets `Exhausted = false` on it at the Maneuver's `place` event (as `TestCard_BringItDown_TargetGoneDealsNothing` kills a target there). It takes no damage, no `damage` event is logged after the placement, and the Maneuver is in player 0's discard pile.
7. `TestFR_TGT_001_ReadinessCriterionOnAnUntargetedStep`: an `effectSource` ability whose step is `{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll, Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Readiness: ability.ReadinessExhausted}}`, over two Exhausted allied units and one Readied allied unit, activated with `activate(src, 0)` (the source is Readied after a free activation, so it isn't hit). Each Exhausted unit has 1 damage, and the Readied one and the source have none.

No existing test changes. Before the implementation, the new tests fail to compile only on the missing `ability.Readiness`, `ability.ReadinessAny`, `ability.ReadinessReadied`, `ability.ReadinessExhausted` and `Filter.Readiness`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/filter.go`.
- Tests (the `test(T-0333)` commit only): `pkg/engine/filter_readiness_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0333): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0333)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-b` passes (no definition sets `Readiness`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-28 lead-architect (wave B run, session 8): Written in full against `autoloop/m3-wave-b` d15ecef6, the first G5 task. Board directives first (D2.0): nothing is `open: before` a wave B task but #186 (3), which is the *All-Out War* task's; #186 (1)'s "G5's filter is only for printed criteria" holds here (no definition changes). No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #120: no mandatory discard cost; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row). No existing equivalent: `ability.Filter` has no readiness field, and the only readiness reads in `pkg/engine` are rules, not printed criteria (`costDecision`'s exhaust cost, `otherCostsPayable`'s `CostExhaustSelf`, the actions' Exhausted checks), so keeping them is no duplicate. Two non-test files. A lead probe of the Shape, plus T-0334's *Visionary's Insight* definition, on the run branch at d15ecef6, since reverted, passed `go tool task check`, `go tool task sim` and `go tool task sim-matrix`. *Visionary's Insight* is split off as T-0334, `queued`, in this commit (D2.4). The M2 design note's `Filter` vocabulary (line 39) is updated in this commit. FRD 02 `FR-ABL-007`'s filter table gains `Readiness`, and its invariant (line 312) drops "readiness" from the options not in the vocabulary, by sync handoff to `pm-frd-drafter` once this merges, which a wave run doesn't dispatch (noted in the run-file row). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-b/T-0333-filter-readiness`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Wrote pkg/engine/filter_readiness_test.go: TestFR_TGT_001_ExhaustedCriterionOffersOnlyExhaustedAssets, TestFR_TGT_001_ReadiedCriterionOffersOnlyReadiedAssets, TestFR_TGT_001_NoReadinessCriterionOffersEitherState, TestFR_TGT_001_ReadinessAndOtherCriteriaAreAConjunction, TestFR_MNV_001_ExhaustedSlotNeedsAnExhaustedAsset, TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped, TestFR_TGT_001_ReadinessCriterionOnAnUntargetedStep. Helpers requested: none (file-local helpers only). Cases left out: none. go vet fails only on the missing ability.Readiness* symbols; cardtown lint rules passes. Status tests-review.

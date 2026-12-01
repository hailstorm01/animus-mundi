---
id: T-0344
title: "Trigger.Victim: a combat-kill trigger fires only when the asset it killed matches a filter (wave C shape G11, sonnet)"
kind: shape
tier: sonnet
wave: C
status: done
branch: m3/autoloop-wave-c/T-0344-combat-kill-victim
depends_on: []
claims: [shape:Trigger.Victim (HookCombatKill only: the filter the killed defender must match, judged against the trigger's controller and source when the attacker's combat damage leaves the defender lethal; nil fires on any kill)]
cards: []
requirements: [FR-CBT-002, FR-TRN-001]
---

## Goal
A combat-kill trigger can say what it must have killed (survey §3 G11: *"`HookCombatKill` doesn't say what was killed"*). `ability.Trigger` gains `Victim *Filter`, read only for `HookCombatKill`: nil, the zero value, fires on any kill as today; set, the trigger fires only if the defender the attacker's combat damage left lethal matches it. It is an enqueue gate, like `Watch` and `Cornered`: judged when the event happens, through the one battlefield filter check (`matchesFilterAt`, against the trigger's controller and source), and before the `MaxPerTurn` counter, so a kill that doesn't match never counts as a firing. This is *Dread Manifestation*'s *"Whenever this unit attacks and kills another unit"* (`FR-CBT-002` Step 3, FRD 01 line 628: the combat-kill event carries `victim_asset_id`).

Not this task:
- *Dread Manifestation*'s definition, its aura, and #182 (3)'s trade tests: its card task (wave C). #182 stays `open: before` that task.
- *Eternal Watchman* is unchanged (survey §3 G11): its *"an opposing unit or structure"* is every defender it can kill without ending the match, so its definition keeps a nil `Victim`.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-CBT-002` Step 3 (line 628: post-attack and combat-kill triggers, `EVENT_COMBAT_KILL` with `killer_asset_id` and `victim_asset_id`, only the declared attacker, a replaced death is no kill, `SVY-R19`); `FR-TRN-001` (the `MaxPerTurn` limit counts firings).
- Card text, `data/cards/units-and-structures-concordia.csv` line 29: *Dread Manifestation*, *"Whenever this unit attacks and kills another unit, you may move chosen unit in the Main Theater to its controller's Reserves. Opposing units in the same zone have -2 power."*
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G11 (line 65), §2 wave C row (line 37), §6 *Dread Manifestation* row (line 140).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 173 (`HookCombatKill`) and line 199 (`Watches`, `Watch`), the trigger fields table. It gains `Victim` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 32 (the `Trigger` line) and line 50 (`checkShapeReads`' list), which the lead updates in this task's commit.
- The code, at `autoloop/m3-wave-c` 3fd90f9f:
  - `ability.Trigger`, [ability.go:264-285](../../../../../pkg/engine/ability/ability.go): `Watches` and `Watch` (lines 274-279) are the pattern for a filter on another asset of the event.
  - [trigger.go](../../../../../pkg/engine/trigger.go): `fireCombatKill(att, def)` (lines 121-128) calls `fireHook(assetSource(att), ability.HookCombatKill, nil)` and sets `awaits` on what it added; `fireHook(src, hook, watched)` (lines 141-188) is the one place a trigger's gates are checked (the `Watch` check at line 158, then `ToZone`, `Cornered`, and the `MaxPerTurn` counter at lines 169-178). Its callers: trigger.go lines 86, 92, 97, 103, 112, 116, 119, 125, 209, 211 and 220, and one test, `TestDecisionSource_FlushInsideAScopeOrdersWithNone` (`decision_source_trigger_test.go:145`).
  - [combat.go:110-115](../../../../../pkg/engine/combat.go): `resolveAttack` calls `fireCombatKill(att, def)` when `g.IsLethal(def)`, before the sweep, so `def` is still on the battlefield.
  - [filter.go](../../../../../pkg/engine/filter.go) `matchesFilterAt(ctl, src, lock, f, a)`: the one battlefield filter check, as the `Watch` gate calls it (a nil lock).
  - [cardload.go:59-97](../../../../../pkg/engine/cardload.go) `checkShapeReads`: its doc comment lists each field and where it is read, and line 75 rejects `Watches` off `HookAttacks`.
  - [doc.go:27-31](../../../../../pkg/engine/doc.go): the package doc's sentence on watching triggers.
  - Test helpers: `striker` (`attack_trigger_test.go:20`), `scratchN` (`trigger_test.go:14`), `s.wantScratches` (`unbowed_test.go:48`), `s.attack` (`scenario_test.go:148`), `s.put`, `s.do`, `s.alive`, `unit`, `structure`; the pattern of `combat_kill_test.go`; `shapeDef` and `wantLoadError` (`card_test.go:237`, `TestLoadCards_WatchesOffAttacksRejected` at line 248).
- No definition sets `Victim`, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/ability/ability.go`: `Trigger` gains, after `Watch`:
  ```go
  // Victim, read only for HookCombatKill, is what the kill must have destroyed: nil,
  // the zero value, fires on any kill; set, the trigger fires only if the defender
  // matches it, judged against the trigger's controller and source when the
  // attacker's combat damage leaves the defender lethal (FR-CBT-002 Step 3).
  Victim *Filter
  ```
  `Watches`' comment is unchanged.
- `pkg/engine/trigger.go`:
  - `fireHook(src, hook, watched)` becomes `fireHook(src triggerSource, hook ability.Hook, watched, victim *Asset) []pendingTrigger`. Right after the `Watch` check, and so before `ToZone`, `Cornered` and the `MaxPerTurn` counter: a trigger with a non-nil `Victim` is skipped unless `victim != nil && g.matchesFilterAt(src.controller, src.id, nil, *t.Victim, victim)`. Its doc comment says what `victim` is (the defender a combat kill left lethal; nil for every other event).
  - `fireCombatKill(att, def)` passes `def` as `victim`; every other caller passes `nil`. No second firing function, and no wrapper keeps the three-argument form (ADR 0007).
- `pkg/engine/cardload.go`: `checkShapeReads` rejects a trigger with a non-nil `Victim` and a hook other than `HookCombatKill`, with an error naming `Trigger.Victim`, beside the `Watches` rule; its doc comment lists `Trigger.Victim only for HookCombatKill (fireHook)`.
- `pkg/engine/doc.go`: the watching-trigger sentence (lines 27-31) gains *"A combat-kill trigger may name what it must have killed (Trigger.Victim, FR-CBT-002)."*
- Nothing else: no card definition, no new hook, no change to `awaits` or to `SVY-R19`'s wait on the destruction.

## Tests
New scenario tests go in `pkg/engine/combat_kill_victim_test.go`. Cards are synthetic, built as in `combat_kill_test.go`: player 0's attacker is a `striker` (power 3, health 9) whose combat-kill trigger Scratches 1 (`scratchN(1)`), with `Victim` set as each test says, observed with `s.wantScratches`. Each test names its `// Covers:` line.

1. `TestFR_CBT_002_CombatKillVictimFilterFiresOnAMatchingKill` (`// Covers: FR-CBT-002`): `Victim: &ability.Filter{Kinds: ability.KindUnit}`. The attacker attacks and kills an opposing unit (power 0, health 3): player 0 Scratches 1.
2. `TestFR_CBT_002_CombatKillVictimFilterSkipsAKillItDoesNotMatch` (`// Covers: FR-CBT-002`): the attacker has two combat-kill triggers, the first with `Victim: &ability.Filter{Kinds: ability.KindUnit}`, the second with a nil `Victim`. It attacks and kills an opposing structure (power 0, health 3). The structure is destroyed, and player 0 Scratches exactly 1 (only the second trigger fired).
3. `TestFR_CBT_002_CombatKillVictimFilterReadsTheDefendersStats` (`// Covers: FR-CBT-002`): `Victim: &ability.Filter{Kinds: ability.KindUnit, Stat: ability.StatPower, AtMost: 2}`. Cases: (a) the defender is a unit of power 2 and health 3: it is killed, and player 0 Scratches 1; (b) the defender is a unit of power 3 and health 3: it is killed, and player 0 Scratches 0.
4. `TestFR_CBT_002_CombatKillVictimAllegianceIsRelativeToTheTriggersController` (`// Covers: FR-CBT-002`): `Victim: &ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}`. The attacker kills an opposing unit: player 0 Scratches 0.
5. `TestFR_TRN_001_CombatKillVictimMismatchDoesNotCountTowardMaxPerTurn` (`// Covers: FR-TRN-001, FR-CBT-002`): the trigger has `MaxPerTurn: 1` and `Victim: &ability.Filter{Kinds: ability.KindUnit}`. In one turn, the attacker attacks and kills an opposing structure (player 0 Scratches 0), is readied by the test (`att.Exhausted = false`), then attacks and kills an opposing unit: player 0 Scratches 1 in all, because the first kill didn't fire the trigger, so it used none of its one firing.

In `pkg/engine/card_test.go`, add after `TestLoadCards_WatchesOffAttacksRejected`:

6. `TestLoadCards_VictimOffCombatKillRejected`: `wantLoadError(t, shapeDef(ability.Def{Triggers: []ability.Trigger{{Hook: ability.HookAttacks, Victim: &ability.Filter{Kinds: ability.KindUnit}}}}), "Test Unit", "Trigger.Victim")`.

**Authorized edit to an existing test** (in the `test(T-0344)` commit): `TestDecisionSource_FlushInsideAScopeOrdersWithNone` (`pkg/engine/decision_source_trigger_test.go:145`): `s.g.fireHook(assetSource(src), ability.HookDeploy, nil)` becomes `s.g.fireHook(assetSource(src), ability.HookDeploy, nil, nil)`. Nothing else in that test changes.

No other existing test changes. Before the implementation, the test files fail to compile only on the missing `Trigger.Victim` field and `fireHook`'s fourth argument.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/trigger.go`, `pkg/engine/cardload.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0344)` commit only): `pkg/engine/combat_kill_victim_test.go` (new), `pkg/engine/card_test.go` (test 6 only), `pkg/engine/decision_source_trigger_test.go` (the authorized edit only).

## Done When
- [ ] The tests above are committed as `test(T-0344): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0344)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition sets `Victim`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 4): Written in full against `autoloop/m3-wave-c` 3fd90f9f, wave C's third shape task (survey §2 row C, G11; G9 and G10 are T-0342 and T-0343, done). Board directives first (D2.0): nothing is `open: before` this task; #182 and #187 are the *Dread Manifestation*, *Sandstorm Lightbringer* and *Redlined Brawler* card tasks', and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). No existing equivalent: no trigger reads the combat-kill defender, and the gate reuses `matchesFilterAt` as the `Watch` gate does, inside the one `fireHook`, so no second gate path. `Victim` is a pointer so that `checkShapeReads` can tell it is set (a `Filter` holds a slice and can't be compared with its zero value). FRD 02 lines 173 and 199 gain `Victim` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7). The M2 design note's `Trigger` and `checkShapeReads` lines are updated in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0344-combat-kill-victim`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Wrote tests 1-6 as specified. New file pkg/engine/combat_kill_victim_test.go: TestFR_CBT_002_CombatKillVictimFilterFiresOnAMatchingKill, ...SkipsAKillItDoesNotMatch, ...ReadsTheDefendersStats (two subtests), ...AllegianceIsRelativeToTheTriggersController, TestFR_TRN_001_CombatKillVictimMismatchDoesNotCountTowardMaxPerTurn. card_test.go: TestLoadCards_VictimOffCombatKillRejected. Authorized edit: decision_source_trigger_test.go fireHook call gains a fourth nil. Helpers requested: none. Cases left out: none. go vet fails only on the missing Trigger.Victim field; cardtown lint rules passes. Status tests-review.
- 2026-11-30 lead-architect (D4, round 1): tests approved. 6d6c9193 adds tests 1 to 5 in the new `combat_kill_victim_test.go`, test 6 in `card_test.go`, and the authorized fourth `nil` in `TestDecisionSource_FlushInsideAScopeOrdersWithNone` (nothing else in that test changed). Each checks what the Goal and `FR-CBT-002` Step 3 say: a combat-kill trigger with a victim filter fires only on a defender that matches it, through the whole filter (kind, a stat bound, allegiance relative to the trigger's controller), an unfiltered trigger beside it still fires, and a kill that doesn't match is no firing for `MaxPerTurn` (`FR-TRN-001`). Against the lead's probe of the Shape all pass, with the whole `pkg/engine` suite; each of four lead mutants fails 1 to 5 of them (the defender not passed to `fireHook`: 4; the gate ignored: 5; the opponent as the filter's controller: 1; the gate after the `MaxPerTurn` counter: 1). Status `ready`, tier `sonnet`.
- 2026-11-30 kernel-engineer: Implemented in a scratch worktree. Reuse: `matchesFilterAt` (the `Watch` gate's check) inside the one `fireHook`; no existing combat-kill victim reader found. Changes: `ability.Trigger.Victim *Filter`; `fireHook` takes a fourth `victim *Asset` argument and skips a trigger with a non-nil `Victim` unless victim matches, right after the `Watch` check and before `ToZone`, `Cornered` and `MaxPerTurn`; `fireCombatKill` passes `def`, every other caller passes nil (no wrapper kept); `checkShapeReads` rejects `Victim` off `HookCombatKill` and its doc comment lists it; `doc.go` sentence added. Tests untouched. Ran: `go tool task check` pass; `go tool task sim` pass; `go tool task sim-compare -- autoloop/m3-wave-c` pass (byte-identical); `go tool task sim-matrix` pass. The M2 design note lines are the lead's to update.
- 2026-11-30 lead-architect (D5, wave C run, session 4): approved and merged into `autoloop/m3-wave-c` (merge 6bacadbc). Scope: only the four `Allowed Files` and the task file changed after the approval commit 9d5c8dc4, and no test changed after the `test(T-0344)` commit 6d6c9193. Fences: no card name, and no definition sets `Victim`. Reuse: the gate reads the victim through `matchesFilterAt`, as the `Watch` gate does, inside the one `fireHook`; `fireHook`'s fourth argument reaches every caller, and no wrapper keeps the three-argument form (ADR 0007). Rules fidelity: an enqueue gate judged when the attacker's combat damage leaves the defender lethal, against the trigger's controller and source, before `ToZone`, `Cornered` and the `MaxPerTurn` counter (`FR-CBT-002` Step 3, `FR-TRN-001`); `checkShapeReads` rejects `Victim` off `HookCombatKill`. The engineer's Log leaves the M2 design note lines to the lead: they were updated in the task's commit 3c1bf330. Gates re-run in a review worktree of the task branch: `go tool task check` exit 0, `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, `go tool task sim-matrix` exit 0. FRD 02 lines 173 and 199 gain `Victim` by sync handoff to `pm-frd-drafter`, noted in the run-file row (not dispatched in a wave run, D7.7).

---
id: T-0336
title: "Step.IfKilled: a step that runs only if the damage step before it made an asset lethal (`FR-LAY-002`; wave B shape G7, sonnet)"
kind: shape
tier: sonnet
wave: B
status: tests
branch: m3/autoloop-wave-b/T-0336-if-killed
depends_on: []
claims: [shape:Step.IfKilled (a step gate: runs only if the OpDealDamage step just before it made at least one asset it acted on lethal; resolution.lethal counts it per step beside done; LoadCards rejects it anywhere else)]
cards: []
requirements: [FR-LAY-002, FR-REP-004, FR-REP-001, FR-TGT-003, FR-ABL-014]
---

## Goal
A step can run only if the damage step just before it killed something "this way" (survey §3 G7; `FR-LAY-002` line 536: *"When an effect contains a conditional clause checking whether an entity was killed by that effect (e.g., *Frostfire Breath*: "If the chosen unit is killed this way, draw a card"), the condition evaluates whether the damage dealt by the effect reduced the asset's current health to 0 or below (lethal damage); if lethal, the asset is flagged for post-resolution state-based destruction and the conditional clause executes."*). `ability.Step` gains `IfKilled`, a gate beside `IfDone` and `IfHandEmpty`. `stepDealDamage` counts, per step, the assets it acted on that its damage made lethal (lethal after their damage instance and not before it), and `stepRuns` skips an `IfKilled` step when the step before it counted none. The gate reads lethality at once, as the step resolves: the death sweep comes later, so a destruction replacement that then saves the asset doesn't undo the clause. Damage redirected away from an asset (`FR-REP-004` Stage 1) doesn't make that asset lethal. `LoadCards` rejects `IfKilled` on a first step or on a step whose previous step is not `OpDealDamage` (`FR-ABL-014`). No card uses it in this task: *Frostfire Breath* is T-0337, queued.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-LAY-002` State-Based Death Sweep Timing (line 536, quoted above: the sweep runs only after the item finishes, and a "killed this way" clause reads lethal damage at once); `FR-ZON-002` Destruction (line 276: Current Health at 0 or below is destroyed at the sweep); `FR-REP-004` (the damage pipeline: Stage 1 redirection, Stage 4 Armor absorbs, Stage 5 commits to Health); `FR-REP-001` (a destruction replacement applies in the sweep); `FR-TGT-003` (a target that became illegal before resolution is skipped, and the card still goes to the discard pile).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G7 (line 61: "A step gate that reads lethality as `FR-LAY-002` defines it"), §2 wave B row (line 36), §6 *Frostfire Breath* row (line 137).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 276 lists a step's parameters and says loading rejects one set where nothing reads it (`FR-ABL-014`); line 277 says `IfDone` and `IfHandEmpty` are the only conditions between steps; line 315 lists how an effect may refer back to what happened earlier. All three gain `IfKilled` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B); `docs/architecture/m2-ability-model.md` line 40 (the `Step` vocabulary, updated by the lead in this task's commit) and line 57 (each `step<Op>` returns how many things it did, and `resolution` records it per step).
- The code, at `autoloop/m3-wave-b` b0aa1e34:
  - `ability.Step`, [ability.go:493-510](../../../pkg/engine/ability/ability.go): `IfDone` (line 504) and `IfHandEmpty` (line 509, the last field) are the two gates.
  - `resolution`, [effects.go:14-27](../../../pkg/engine/effects.go): `done []int` holds, per step, how many things it did. `runSteps` (`effects.go:58-66`) appends to it after each step; it runs both a resolving ability's steps (`resolveAbility`) and an inline replacement's (`replace.go:115`). `stepRuns` (`effects.go:68-80`) reads the gates.
  - `stepDealDamage`, [effects.go:223-237](../../../pkg/engine/effects.go): one `dealDamage` per asset of `stepAssets`, and it returns `len(as)`, which `IfDone` reads and this task leaves as it is.
  - `dealDamage` ([damage.go:23](../../../pkg/engine/damage.go)) redirects in Stage 1 (`redirectDamage`, `replace.go:149`) and never destroys; `IsLethal` ([layers.go:153](../../../pkg/engine/layers.go)) is the sweep's own test (Maximum Health or Current Health at 0 or below).
  - `checkShapeReads` and `checkStepReads`, [cardload.go:60-118](../../../pkg/engine/cardload.go): the load-time rule for each field read only in some contexts (`Step.Split`, `Step.ControllerChooses`). `checkStepReads` gets each step list once: an effect's, each mode's, and each replacement's.
  - `pkg/engine/doc.go` lines 47-50 describe the step gates.
  - Test helpers: `maneuver`, `steps`, `enactAction` (`maneuver_test.go:21-33`); `enactWith` (`pile_trigger_test.go:111`); `allDamage` (`source_power_test.go:31`); `tgt`, `dmgTo` (`targeting_test.go:20`, `:29`); `redirector` (`redirect_test.go:28`, a structure redirecting damage dealt to allied units in its zone); `recorder` (`events_test.go:20`); `shapeDef`, `wantLoadError`, `mustLoad` (`card_test.go`); `s.put`, `s.onTop`, `s.give`, `s.do`, `s.alive`, `s.wantDamage`, `inDiscardPile` (`scenario_test.go`, `cards_animus_test.go:548`).
- No definition sets the field, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-b`).

## Shape
- `pkg/engine/ability/ability.go`: `Step` gains a last field, after `IfHandEmpty`: `IfKilled bool // runs only if the step just before it, an OpDealDamage step, made at least one asset it acted on lethal: its damage reduced that asset's Current Health to 0 or below, whether or not the death sweep then destroys it ("if the chosen unit is killed this way", FR-LAY-002). LoadCards rejects it anywhere else`.
- `pkg/engine/effects.go`:
  - `resolution` gains `lethal []int` after `done`, commented: how many assets each step made lethal so far, one entry per step (`IfKilled`, `FR-LAY-002`); only a damage step counts any. The `resolution` doc comment's last sentence names it with `done`.
  - `runSteps` appends a 0 to `r.lethal` before it checks and runs each step, so the running step's entry is `r.lethal[len(r.lethal)-1]`, and a skipped step's is 0.
  - `stepRuns` gains a third gate after `IfHandEmpty`: `if st.IfKilled && (i == 0 || r.lethal[i-1] == 0) { return false }`, with a one-line comment (`"If the chosen unit is killed this way": the damage step just before it must have made an asset lethal.`).
  - `stepDealDamage`: for each asset `a`, it reads `g.IsLethal(a)` before `dealDamage` and again after it, and adds 1 to the running step's `lethal` entry when `a` was not lethal before and is after. It reads `a`, the asset the step acts on, not the asset the damage was redirected to. Its return value doesn't change. Its doc comment adds that it also counts the assets its damage made lethal (`IfKilled`).
- `pkg/engine/cardload.go`: `checkStepReads` ranges with the index and returns `Step.IfKilled is read only on a step right after an OpDealDamage step` when a step sets `IfKilled` and is the first step or follows a step whose `Op` is not `ability.OpDealDamage`. `checkShapeReads`' doc comment adds "Step.IfKilled only right after an OpDealDamage step (stepDealDamage)" to its list of rules.
- `pkg/engine/doc.go`: lines 47-50 add, after the `IfHandEmpty` clause, "and a step with IfKilled runs only if the damage step before it made an asset lethal ("killed this way", FR-LAY-002)", keeping the sentence's form.
- Nothing else: `IfDone`, `IfHandEmpty`, `dealDamage`, the sweep and replacements stay as they are. No card definition changes.

## Tests
New scenario tests go in `pkg/engine/if_killed_test.go`. Cards are synthetic (`unit`, `structure`, `maneuver`). Player 0 is the active player and enacts a zero-cost Maneuver whose steps are a damage step and then `{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}` (player 0 draws one). Put known cards on top of player 0's deck (`s.onTop`) so a draw is visible, and check the hand and the deck size, not only a count. A Maneuver with one target slot uses a slot that matches every unit (for example `tgt(ability.AllegianceAny, ability.KindUnit, false)`, or a written-out `ability.Target`) and a step `dmgTo(n, 0)`. Where the target question is asked, script the pick, or leave one legal unit so the fast path takes it. Each test names `// Covers: FR-LAY-002` unless it says otherwise.

1. `TestFR_LAY_002_IfKilledRunsWhenTheDamageIsLethal`: 2 damage to an opposing unit with Health 2. Player 0 draws the top card, and after the Maneuver resolves the unit is in its owner's discard pile.
2. `TestFR_LAY_002_IfKilledSkipsWhenTheUnitSurvives`: 2 damage to an opposing unit with Health 3. Player 0 draws nothing (hand and deck unchanged, the Maneuver aside), and the unit is alive with 2 damage.
3. `TestFR_LAY_002_IfKilledCountsEarlierDamage`: 2 damage to an opposing unit with Health 4 that already has 2 damage (`a.Damage = 2` in setup). Its Current Health reaches 0, so player 0 draws.
4. `TestFR_LAY_002_IfKilledSkipsWhenArmorAbsorbsTheKill` (`// Covers: FR-LAY-002, FR-REP-004`): 2 damage to an opposing unit with Health 2 and 1 Armor (`a.Armor = 1`). One damage is absorbed, the unit survives with 1 damage, and player 0 draws nothing.
5. `TestFR_LAY_002_IfKilledRunsEvenWhenAReplacementSavesTheUnit` (`// Covers: FR-LAY-002, FR-REP-001`): the lethal case of test 1, with a synthetic structure of player 1 whose `WouldBeDestroyed` replacement for allied units returns the unit to its owner's hand (`ability.Replacement{Event: ability.WouldBeDestroyed, Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, Steps: []ability.Step{{Op: ability.OpReturnToHand, Subject: ability.SubjectReplaced}}}`). The unit ends in player 1's hand, not the discard pile, and player 0 still drew.
6. `TestFR_LAY_002_IfKilledSkipsWhenTheDamageIsRedirected` (`// Covers: FR-LAY-002, FR-REP-004`): player 0's own unit with Health 1 is the chosen target, and player 0's `redirector` with Health 2 is in the same zone. The 2 damage goes to the redirector, which is lethal and destroyed after resolution; the chosen unit takes none, and player 0 draws nothing: the chosen unit was not killed this way.
7. `TestFR_LAY_002_IfKilledRunsOnceWhenOneOfSeveralIsLethal`: an untargeted step `allDamage(2, ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit})` (through `enactWith`) over two opposing units with Health 2 and one with Health 5. Player 0 draws exactly one card (the draw's `Amount` is 1, however many died), and the two Health 2 units are destroyed. With all three at Health 5, a second case draws nothing.
8. `TestFR_LAY_002_IfKilledNeedsTheStepJustBeforeToMakeItLethal`: two damage steps on the same chosen unit, then the draw. (a) Health 3: 1 damage then 2 damage, so the second step makes it lethal and player 0 draws. (b) Health 2: 2 damage then 1 damage, so the first step made it lethal, the second didn't, and player 0 draws nothing. The unit is destroyed after resolution in both cases.
9. `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone`: the Maneuver of test 1, whose target is killed after placement and before resolution (a `recorder` whose `onEvent` removes or kills it at the Maneuver's `place` event, as `TestFR_TGT_003_ExhaustedTargetReadiedBeforeResolutionIsSkipped` readies its target there). No damage event is logged after the placement, player 0 draws nothing, and the Maneuver is in player 0's discard pile.

In `pkg/engine/card_test.go`:

10. `TestLoadCards_IfKilledOnTheFirstStepRejected`: `wantLoadError(t, shapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}}}}), "Test Unit", "Step.IfKilled")`.
11. `TestLoadCards_IfKilledAfterANonDamageStepRejected`: the same with a first step `{Op: ability.OpHeal, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll}` before the draw. Also a row for a replacement's steps (`ability.Def{Replacements: []ability.Replacement{{Steps: ...}}}`), so the rule reaches every step list.
12. **Authorized edit** of `TestLoadCards_ShapeReadsWhereReadLoad` (`card_test.go:311`): append two steps to its `Effect.Steps`, after the `OpDiscard` step: `{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectAll}` and `{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfKilled: true}`. Nothing else in it changes.

No other existing test changes. Before the implementation, the new tests and the edited one fail to compile only on the missing `Step.IfKilled`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/effects.go`, `pkg/engine/cardload.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0336)` commit only): `pkg/engine/if_killed_test.go` (new); `pkg/engine/card_test.go` (tests 10 and 11 appended, and the authorized edit 12).

## Done When
- [ ] The tests above are committed as `test(T-0336): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0336)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-b` passes (no definition sets `IfKilled`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-28 lead-architect (wave B run, session 11): Written in full against `autoloop/m3-wave-b` b0aa1e34, the G7 task. Board directives first (D2.0): nothing is `open: before` a wave B task but #186 (3), which is the *All-Out War* task's (G8). No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row). No existing equivalent: `IfDone` reads `r.done`, which counts the assets a damage step hit, not the ones it made lethal, and nothing else in `pkg/engine` reads lethality during a resolution (`IsLethal` is read by the sweep, `combat.go:113`'s combat-kill check and the invariants); `IsLethal` is reused, not copied. Four non-test files. A lead probe of the Shape, plus T-0337's *Frostfire Breath* definition, on the run branch at b0aa1e34, since reverted, passed `go tool task check`, `go tool task sim` and `go tool task sim-matrix`. *Frostfire Breath* is split off as T-0337, `queued`, in this commit (D2.4): with it the task would touch six non-test files, and the card is `flash`. The M2 design note's `Step` vocabulary (line 40) is updated in this commit. FRD 02 lines 276, 277 and 315 gain `IfKilled` by sync handoff to `pm-frd-drafter` once this merges, which a wave run doesn't dispatch (noted in the run-file row). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-b/T-0336-if-killed`, from `autoloop/m3-wave-b`.

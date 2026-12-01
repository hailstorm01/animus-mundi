---
id: T-0345
title: "HookAfterAttack: an asset's trigger fires after its own Attack exchanges combat damage (wave C shape G12, sonnet)"
kind: shape
tier: sonnet
wave: C
status: done
branch: m3/autoloop-wave-c/T-0345-after-attack-hook
depends_on: []
claims: [shape:ability.HookAfterAttack (a self hook fired from the declared attacker at the end of combat Step 3, after both combat damage instances and before the death sweep; never on a fizzled Attack)]
cards: []
requirements: [FR-CBT-002, FR-TRG-003, FR-TRG-004]
---

## Goal
An asset can have a trigger that fires after it attacks (survey §3 G12: *"No hook after an Attack resolves"*). `ability.Hook` gains `HookAfterAttack`: a self hook of the declared attacker, fired at the end of combat Step 3 once both combat damage instances are dealt, and placed with the combat-kill triggers (`FR-CBT-002` Step 3, FRD 01 line 628: *"Post-attack abilities (*"After this unit attacks"*, *Piston Fist Prototype*) and combat-kill abilities … trigger and enqueue onto the Resolution Stack in APNAP order"*). Like every trigger it is buffered and placed after the death sweep (`FR-TRG-004`). This is *Piston Fist Prototype*'s *"After this unit attacks, move this unit to your Reserves."*

Readings this task fixes (no ruling needed):
- **A fizzled Attack fires nothing.** If the Step 3 target check fails, no combat damage is exchanged and the hook doesn't fire. This is the survey's default, §4 *"Noted but unreachable"* (line 102): *Piston Fist Prototype*, when its Attack fizzles and it survives, gets no after-attack trigger.
- **An attacker destroyed in its own Attack still fires**, as combat-kill triggers (`SVY-R56`), Overkill and Unbowed do: the hook fires before the sweep, from the attacker as it stands. When the trigger resolves after the attacker has left, clauses that change the attacker do nothing and the rest resolve (`FR-ZON-004`, `FR-TGT-003`). No card can tell: *Piston Fist Prototype*'s only clause moves itself. The lead adds this line to the survey's *"Noted but unreachable"* list in this task's commit.
- **Only the declared attacker fires.** The defender's after-attack triggers don't fire: it was attacked, it didn't attack.

Not this task:
- *Piston Fist Prototype*'s definition (Aggressive 9 and the self move): its card task (wave C).
- The relative order of an attacker's after-attack and combat-kill triggers is its player's choice on placement (`FR-TRG-003`); this task buffers after-attack triggers first, and no card has both.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-CBT-002` Step 3 (line 623, the Combatant Target Check: a fizzled Attack deals no combat damage; line 628, post-attack and combat-kill triggers, APNAP); `FR-TRG-003` (APNAP placement); `FR-TRG-004` (placed after the resolving item and its sweep).
- Card text, `data/cards/units-and-structures-soulless.csv` line 24: *Piston Fist Prototype*, `Aggressive 9` / *"After this unit attacks, move this unit to your Reserves."*
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G12 (line 66), §2 wave C row (line 37), §4 *"Noted but unreachable"* (line 102), §6 *Piston Fist Prototype* row (line 183).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): the hook table near line 173 (`HookCombatKill`). It gains `HookAfterAttack` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 33 (the `Hook` line), which the lead updates in this task's commit.
- The code, at `autoloop/m3-wave-c` 5bad3515:
  - `ability.Hook`, [ability.go:197-211](../../../../../pkg/engine/ability/ability.go): the constants, each with a one-line comment; `HookEntersDiscard` is the last.
  - [combat.go:132-162](../../../../../pkg/engine/combat.go) `resolveAttack`: the two fizzle returns, then `dealDamage` both ways, then `fireCombatKill(att, def)` when `g.IsLethal(def)`. `att` is still on the battlefield there; the sweep comes after the item.
  - [trigger.go](../../../../../pkg/engine/trigger.go): `fireCombatKill(att, def)` (lines 121-128) and the one-line firers above it (`fireDamaged`, `fireExhausted`), each `g.fireHook(assetSource(a), <hook>, nil, nil)`; `fireHook` (lines 141-197) is the one place a trigger's gates are checked (`Turn`, `ActiveZone`, `Cornered`, `MaxPerTurn`), so the new hook gets them all.
  - [doc.go:18-21](../../../../../pkg/engine/doc.go): the package doc's list of self hooks.
  - Test helpers: `striker` and `attackTrigger` (`attack_trigger_test.go:15-24`), `scratchN` and `drawN` (`trigger_test.go:14-17`), `allDamage` (`source_power_test.go:31`), `mortal` and `killedTrigger` (`death_trigger_test.go:17-26`), `wantPlaced` (`trigger_order_test.go:59`), `s.wantScratches` (`unbowed_test.go:48`), `s.attack`, `s.put`, `s.do`, `s.alive`, `unit`; the pattern of `combat_kill_test.go`, whose fizzle and APNAP tests (lines 88-122) the new ones mirror.
- No definition uses the hook, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/ability/ability.go`: after `HookEntersDiscard`, append
  ```go
  HookAfterAttack // this asset was the declared attacker and its Attack exchanged combat damage: fired at the end of combat Step 3, before the death sweep, so an attacker destroyed in the exchange still fires; a fizzled Attack fires nothing (FR-CBT-002 Step 3)
  ```
  Appended last, so no existing constant changes value.
- `pkg/engine/trigger.go`: `fireAfterAttack(att *Asset)`, a one-liner beside `fireCombatKill`: `g.fireHook(assetSource(att), ability.HookAfterAttack, nil, nil)`, with a doc comment (resolveAttack calls it after both combat damage instances; the controller is att's controller now, kept if att then dies).
- `pkg/engine/combat.go` `resolveAttack`: after the two `dealDamage` calls and before the `IsLethal(def)` check, `g.fireAfterAttack(att)`. Neither fizzle return reaches it. The comment above the combat-kill check stays; add one line saying after-attack triggers fire on every Attack that exchanged damage.
- `pkg/engine/doc.go`: the self-hook list gains `HookAfterAttack`.
- Nothing else: no new `Trigger` field, no `checkShapeReads` rule (no field is read off its hook), no card definition, no event kind.

## Tests
New scenario tests go in `pkg/engine/after_attack_test.go`, with one helper in that file: `afterAttackTrigger(steps ...ability.Step) ability.Trigger`, a `HookAfterAttack` trigger with those steps (as `combatKillTrigger` is built). Cards are synthetic. `moveSelfToReserves` below means `ability.Step{Op: ability.OpMoveZone, Subject: ability.SubjectSelf, To: ability.ZoneReserves}`. Each test names its `// Covers:` line.

1. `TestFR_CBT_002_AfterAttackTriggerResolvesAfterCombatDamage` (`// Covers: FR-CBT-002`): player 0's attacker is a `striker` (power 3, health 9) with `afterAttackTrigger(moveSelfToReserves)`; the defender is an opposing unit (power 1, health 5), both in the Main Theater. After the attack: the defender has 3 damage and the attacker 1 (combat damage was exchanged, so the trigger didn't move the attacker before Step 3, which would have fizzled the Attack), and the attacker is in player 0's Reserves.
2. `TestFR_CBT_002_AfterAttackTriggerFiresWhetherOrNotTheDefenderDies` (`// Covers: FR-CBT-002`): the attacker is a `striker` (power 3, health 9) with `afterAttackTrigger(scratchN(1))`. Cases: (a) the defender is a unit of power 0 and health 3: it is destroyed, and player 0 Scratches 1; (b) the defender is a unit of power 0 and health 5: it survives, and player 0 Scratches 1.
3. `TestFR_CBT_002_AfterAttackTriggerDoesNotFireWhenTheAttackFizzles` (`// Covers: FR-CBT-002`): as `TestFR_CBT_002_CombatKillTriggerDoesNotFireWhenTheAttackFizzles`: the attacker (`striker`, power 3, health 9) has `attackTrigger(allDamage(99, opposing units))` and `afterAttackTrigger(scratchN(1))`; the defender (power 0, health 3) is destroyed at Step 2. The attacker is still on the battlefield, and player 0 Scratches 0.
4. `TestFR_CBT_002_AfterAttackTriggerDoesNotFireForTheDefender` (`// Covers: FR-CBT-002`): player 0's attacker is a plain unit (power 1, health 9); player 1's defender is a `striker` (power 0, health 9) with `afterAttackTrigger(scratchN(1))`. Both survive the exchange, and player 1 Scratches 0.
5. `TestFR_CBT_002_AfterAttackTriggerFiresWhenTheAttackerDiesInTheExchange` (`// Covers: FR-CBT-002, FR-ZON-004`): the attacker is a `striker` (power 1, health 1) with `afterAttackTrigger(moveSelfToReserves, scratchN(1))`; the defender is a unit (power 3, health 9). The attacker is destroyed by retaliation, its card is in player 0's discard pile, and player 0 Scratches 1 (the clause that moves the attacker does nothing; the other resolves).
6. `TestFR_TRG_003_AfterAttackTriggerAndTheDefendersDeathTriggerAreAPNAP` (`// Covers: FR-TRG-003, FR-TRG-004`): as `TestFR_TRG_003_CombatKillTriggerAndTheDefendersDeathTriggerAreAPNAP`, with `afterAttackTrigger(drawN(1))` on the attacker (`striker`, power 3, health 9) in place of the combat-kill trigger: both decks empty, the defender `mortal` (power 0, health 3) with `killedTrigger(drawN(1))`. `wantPlaced` shows the attacker's trigger placed before the defender's, and player 1, whose trigger resolves first, loses.

No existing test changes. Before the implementation, the new test file fails to compile only on the missing `ability.HookAfterAttack`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/trigger.go`, `pkg/engine/combat.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0345)` commit only): `pkg/engine/after_attack_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0345): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0345)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition uses the hook, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 5): Written in full against `autoloop/m3-wave-c` 5bad3515, wave C's fourth shape task (survey §2 row C, G12; G9 to G11 are T-0342 to T-0344, done). Board directives first (D2.0): nothing is `open: before` this task; #182 and #187 are the *Dread Manifestation*, *Sandstorm Lightbringer* and *Redlined Brawler* card tasks', and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). No existing equivalent: no hook fires after an Attack's Step 3 (`HookAttacks` is Step 2, `HookCombatKill` only on a kill), and the new firer goes through the one `fireHook`, so no second gate path. *Piston Fist Prototype*'s definition stays in its card task: with it, `Allowed Files` would exceed four non-test files (D2.4). The survey's *"Noted but unreachable"* list gains the attacker-dies reading, and the M2 design note's `Hook` line gains the hook, in this commit. FRD 02's hook table gains `HookAfterAttack` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0345-after-attack-hook`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Wrote `pkg/engine/after_attack_test.go` with the six tests the Tests section names: `TestFR_CBT_002_AfterAttackTriggerResolvesAfterCombatDamage`, `..._FiresWhetherOrNotTheDefenderDies` (two subtests), `..._DoesNotFireWhenTheAttackFizzles`, `..._DoesNotFireForTheDefender`, `..._FiresWhenTheAttackerDiesInTheExchange`, and `TestFR_TRG_003_AfterAttackTriggerAndTheDefendersDeathTriggerAreAPNAP`. Also the file-local helper `afterAttackTrigger` and var `moveSelfToReserves`. Helpers requested: none. Cases left out: none. `go vet` fails only on the missing `ability.HookAfterAttack`; `cardtown lint rules` passes. Status `tests-review`.
- 2026-11-30 lead-architect (D4, round 1): tests approved. 71222efb adds tests 1 to 6 in the new `after_attack_test.go`, with the `afterAttackTrigger` helper and a `moveSelfToReserves` step; no existing test changed. Each checks what the Goal and `FR-CBT-002` Step 3 say: the attacker's after-attack trigger resolves after combat damage is exchanged, kill or not, not on a fizzled Attack, not for the defender, still when the attacker dies in the exchange (its self clause doing nothing, `FR-ZON-004`), and in APNAP order with the defender's death trigger (`FR-TRG-003`, `FR-TRG-004`). Against the lead's probe of the Shape all pass, with the whole `pkg/engine` suite; each of five lead mutants fails 1 to 4 of them (fired at Step 2: 4; fired on a fizzle too: 1; only when the attacker survives: 1; the defender fires too: 1; only on a kill: 4). Status `ready`, tier `sonnet`.
- 2026-11-30 kernel-engineer: Implemented the Shape. Added `HookAfterAttack` (last constant) in `ability.go`; `fireAfterAttack(att)` beside `fireCombatKill` in `trigger.go` (one `fireHook` call, so all gates apply); `resolveAttack` calls it after the two `dealDamage` calls and before the `IsLethal` check, so neither fizzle return reaches it; `doc.go` self-hook list gains it. Reuse: `fireHook`/`assetSource`, no second gate path. Survey "Noted but unreachable" line and the M2 note's `Hook` line are outside Allowed Files and left to the lead. Ran: `go tool task check` pass; the six `AfterAttack` tests pass; `sim` pass; `sim-compare -- autoloop/m3-wave-c` byte-identical; `sim-matrix` exit 0.
- 2026-11-30 lead-architect (D5, wave C run, session 5): approved and merged into `autoloop/m3-wave-c` (merge 350d5f0b). Scope: only the four `Allowed Files` and the task file changed after the approval commit a630e9ba, and no test changed after the `test(T-0345)` commit 71222efb. Fences: no card name, and no definition uses the hook. Reuse: `fireAfterAttack` is a one-line firer through the one `fireHook`, so the hook gets every existing gate; no second gate path. Rules fidelity: fired from the declared attacker after both combat damage instances and before the sweep, never from either fizzle return, never for the defender (`FR-CBT-002` Step 3, `FR-TRG-003`, `FR-TRG-004`). The survey's *"Noted but unreachable"* line and the M2 design note's `Hook` line, which the engineer's Log names as the lead's, were made in the task's commit 495c1f74. Gates re-run in a review worktree of the task branch: `go tool task check` exit 0, `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, `go tool task sim-matrix` exit 0. FRD 02's hook table gains `HookAfterAttack` by sync handoff to `pm-frd-drafter`, noted in the run-file row (not dispatched in a wave run, D7.7).

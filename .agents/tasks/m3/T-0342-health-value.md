---
id: T-0342
title: "ValueSourceHealth: a value that reads its source's Current Health, last-known once it has left (wave C shape G9, sonnet)"
kind: shape
tier: sonnet
wave: C
status: tests
branch: m3/autoloop-wave-c/T-0342-health-value
depends_on: []
claims: [shape:ValueSourceHealth (a Value reading the ability source's Current Health as the step resolves, Effective Maximum Health minus accumulated damage, not clamped; once the source has left the battlefield, its last-known Effective Maximum Health minus the damage it had as it left; 0 for a source that was never an asset)]
cards: []
requirements: [FR-LAY-001, FR-LAY-002, FR-ZON-004, FR-ACT-001, FR-ABL-007]
---

## Goal
A step's number can be its source's Current Health (survey §3 G9: *"No `Value` or `Stat` reads Current Health"*). One new `ability.ValueSource` member, `ValueSourceHealth`: the source's Current Health (`Effective Maximum Health − Accumulated Damage`, `FR-LAY-002`) read as the step resolves, not when the item was placed. Once the source has left the battlefield, the step reads its last-known Current Health from immediately before it left: the last-known Effective Maximum Health minus the damage it had then (`SVY-R10`, `FR-ZON-004`, which give the same rule for power). This is *Cathedral of Self*'s *"Deal damage equal to this structure's current Health to chosen unit"*.

Not this task, each on the board in this commit (D2.4):
- `StatHealth`, the filter half of G9 (*Gemstone Titan*, wave G, with G10's strict bound): directive #197, waiting for that card's task.
- What a damage step does with an amount below 0. Current Health doesn't clamp (`FR-LAY-002`, line 531), so a source destroyed by lethal damage while its ability waits on the stack has a last-known Current Health of 0 or less. FRD 01 settles 0 (`FR-REP-004` Stage 2 amplifies 0 raw damage through negative Resistant, line 585) but not an amount below 0. That is a ruling question, directive #198, asked before the *Cathedral of Self* card task. This task's value returns the number as it is, and no test here pins a negative amount.
- *Cathedral of Self*'s definition: its card task, after #198's ruling.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `SVY-R10` (line 123, and line 283 *Values Read From the Source*: the source's current effective value when the step resolves, or its last-known effective value from immediately before it departed, `FR-ZON-004`; only the effect's own source); `FR-LAY-002` (line 535: `Current Health = Effective Maximum Health − Accumulated Damage`; line 531: Current Health doesn't clamp); `FR-LAY-001` (Layer 5 temporary Maximum Health modifiers, line 537); line 412 (*Cathedral of Self* reads Current Health, not Maximum Health); `FR-ACT-001` (an activated ability is paid and targeted on declaration and resolves as a stack item).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G9 (line 63), §2 wave C row (line 37), §6 *Cathedral of Self* row (line 138).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 311 (`FR-ABL-007`) lists the `Value` sources. It gains `ValueSourceHealth` (and T-0338's two sources) by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C); `docs/architecture/m2-ability-model.md` line 41 (the `Value` line, which the lead updates in this task's commit).
- The code, at `autoloop/m3-wave-c` 493b366a:
  - `ability.ValueSource` and `ability.Value`, [ability.go:519-538](../../../pkg/engine/ability/ability.go): `ValueSourceFixed`, `ValueSourcePower`, `ValueSourceDone`, `ValueSourceHandSize`.
  - `Game.value`, [effects.go:444-472](../../../pkg/engine/effects.go): the non-power sources return from the switch; `ValueSourcePower` falls through to the source-power code after it (a chosen dealer's power, else the source's effective power, else `LastKnownEffective(source).Power`, else 0).
  - `Game.CurrentHealth` and `Game.MaxHealth`, [layers.go:88-104](../../../pkg/engine/layers.go).
  - `Game.LastKnown` (the raw copy of the asset as it left, with its `Damage`) and `Game.LastKnownEffective` (its `EffectiveState`, with `MaxHealth`), [state.go:168-186](../../../pkg/engine/state.go); both are recorded by `leaveBattlefield` ([zones.go:200-206](../../../pkg/engine/zones.go)), which every departure but `removeFromBattlefield` alone goes through, and the death sweep takes each dying asset's state before any leaves.
  - `stepDealDamage`, [effects.go:234-252](../../../pkg/engine/effects.go): with no chosen dealer the source (or its last-known record) deals the damage.
  - `pkg/engine/doc.go` line 43 lists the value sources among the step features.
  - Test helpers: `structure`, `unit`, `s.put`, `s.do`, `s.alive`, `s.wantDamage`, `s.script` (`scenario_test.go`); `actAbility`, `actExhaust`, `activate` (`activated_test.go`); `activateChoosing`, `chooseAsset` (`cards_path_maneuvers_test.go`); `recorder` (`events_test.go`) and the change-at-`place` pattern of `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` (`if_killed_test.go:183`); `effectEvents` for damage events; `s.g.kill([]*Asset{a})` ([sweep.go:31](../../../pkg/engine/sweep.go)) kills inline and records last-known state.
- No definition uses the source, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-c`).

## Shape
- `pkg/engine/ability/ability.go`: `ValueSource` gains one member after `ValueSourceHandSize`:
  `ValueSourceHealth // the Current Health of the ability's source when the step resolves (FR-LAY-002, not clamped): its last-known Current Health once it has left the battlefield (SVY-R10, FR-ZON-004); a chosen dealer (Step.Dealer) doesn't change whose Health is read; N is ignored`
- `pkg/engine/effects.go`: `value` gains a case `ability.ValueSourceHealth`, returning from the switch like the other non-power sources: `g.CurrentHealth(a)` when the source is on the battlefield (`g.Asset(r.it.Source)`), else `LastKnownEffective(source).MaxHealth − LastKnown(source).Damage` when the source has a last-known record, else 0. The number is returned as it is, never clamped. `value`'s doc comment names the new source. Nothing else in `effects.go` changes.
- `pkg/engine/doc.go`: line 43's "values that read what an earlier step did (ValueSourceDone) or the controller's hand size (ValueSourceHandSize)" becomes "values that read what an earlier step did (ValueSourceDone), the controller's hand size (ValueSourceHandSize) or the source's Current Health (ValueSourceHealth)", keeping the sentence's form.
- Nothing else: no load rule (like the other sources, `N` is simply ignored), no change to `dealDamage`, `CurrentHealth`, `EffectiveState` or the last-known record, and no card definition.

## Tests
New scenario tests go in `pkg/engine/health_value_test.go`. Cards are synthetic. Player 0 is the active player and controls a structure, "Test Cathedral", power 0, Health 7 (`structure`), in the Main Theater, printing one activated ability: `actAbility([]ability.Cost{actExhaust}, step)`, whose effect has one target slot, "chosen unit" (`ability.Target{Filter: ability.Filter{Kinds: ability.KindUnit}}`), and whose step is `{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourceHealth}, Subject: ability.SubjectTarget, Target: 0}`. Player 1 controls one unit, power 1, Health 20, in the Main Theater, the only unit on the battlefield, so the target is chosen without asking (or script the pick with `activateChoosing`). Damage on the structure is set directly (`a.Damage = n`) before activating, unless a test says otherwise. Check the damage on player 1's unit (`s.wantDamage`) and the damage event's raw amount (`Raw`), not only that something was dealt. Each test names its `// Covers:` line.

1. `TestFR_LAY_002_HealthValueReadsCurrentHealth` (`// Covers: FR-LAY-002, FR-ACT-001`): cases: (a) the structure undamaged deals 7; (b) with 3 damage it deals 4 (Current Health, not Maximum Health: not 7); (c) with 6 damage it deals 1. In each, player 1's unit has exactly that much damage after the ability resolves, and the damage event's source is the structure.
2. `TestFR_LAY_001_HealthValueCountsMaxHealthModifiers` (`// Covers: FR-LAY-001, FR-LAY-002`): the structure has 3 damage and a Layer 5 Maximum Health modifier, added before activating as `OpModifyStat` with `Stat: ability.StatMaxHealth` would add it (a `Modifier` with `Layer: 5`, `MaxHealth: n` appended to `a.Modifiers`). With +2 it deals 6; with −2 it deals 2.
3. `TestFR_ZON_004_HealthValueIsReadWhenTheStepResolves` (`// Covers: SVY-R10, FR-ZON-004`): the structure is undamaged when the ability is activated. At the ability's `place` event (a `recorder` on `s.g.obs`), 2 damage is added to the structure (`a.Damage += 2`), so it is still on the battlefield, at 5 Current Health, when the ability resolves. Player 1's unit takes 5, not 7.
4. `TestFR_ZON_004_HealthValueUsesLastKnownCurrentHealth` (`// Covers: SVY-R10, FR-ZON-004`): the structure has 2 damage when the ability is activated. At the ability's `place` event it is killed inline (`s.g.kill([]*Asset{a})`), so it is in its owner's discard pile when the ability resolves. Cases: (a) as is, player 1's unit takes 5 (its last-known Current Health: 7 − 2); (b) with a Layer 5 +2 Maximum Health modifier on the structure as it left, the unit takes 7 (9 − 2: the last-known Effective Maximum Health, not the printed Health). In both, the structure is not on the battlefield after resolution, and the damage event's source is the structure's ID.
5. `TestFR_ZON_004_HealthValueIsTheSourcesNotTheTargets` (`// Covers: SVY-R10`): the structure has 1 damage and player 1's unit is a 1/9 with 4 damage. The unit takes 6 (the structure's Current Health), not 5 (the unit's).

No existing test changes. Before the implementation, the new tests fail to compile only on the missing `ValueSourceHealth`.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/effects.go`, `pkg/engine/doc.go`.
- Tests (the `test(T-0342)` commit only): `pkg/engine/health_value_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0342): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0342)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-c` passes (no definition uses the source, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-30 lead-architect (wave C run, session 2): Written in full against `autoloop/m3-wave-c` 493b366a, wave C's first shape task (survey §2 row C: G9 to G14, shapes before the cards that use them). Board directives first (D2.0): nothing is `open: before` this task; #182 and #187 are the *Dread Manifestation*, *Sandstorm Lightbringer* and *Redlined Brawler* card tasks'. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row). No existing equivalent: no `Value` source reads Health (`ValueSourcePower` reads power, through the same last-known record), and `Game.CurrentHealth` is the one Current Health reader, which the value calls. G9 is split, each half on the board in this commit (D2.4): `StatHealth` is directive #197 (waiting for *Gemstone Titan*), and the amount below 0 that a source destroyed by lethal damage would read is ruling question #198, asked before the *Cathedral of Self* card task, so the card waits and the other wave C shapes go on meanwhile. FRD 02 line 311 gains the source by sync handoff to `pm-frd-drafter` once this merges, noted in the run-file row (not dispatched in a wave run, D7.7). The M2 design note's `Value` line is updated in this commit. `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-c/T-0342-health-value`, from `autoloop/m3-wave-c`.
- 2026-11-30 rules-test-author: Wrote `pkg/engine/health_value_test.go`: TestFR_LAY_002_HealthValueReadsCurrentHealth (3 cases), TestFR_LAY_001_HealthValueCountsMaxHealthModifiers (2), TestFR_ZON_004_HealthValueIsReadWhenTheStepResolves, TestFR_ZON_004_HealthValueUsesLastKnownCurrentHealth (2), TestFR_ZON_004_HealthValueIsTheSourcesNotTheTargets. Helpers requested: none. `go vet` fails only on the missing `ability.ValueSourceHealth`; `cardtown lint rules` passes. Notes: the place-event hooks fire on the first "place" event (once) rather than matching a card name; test 5 (victim 1/9 with 4 damage takes 6 and dies) checks the damage event's raw amount and target, not the unit's final Damage, since the unit dies. Nothing left out.
- 2026-11-30 lead-architect (D4, round 1): changes to the tests. Against the lead's probe of the Shape, tests 1, 2, 3 and 5 pass, and test 4 panics in both cases: a nil-pointer dereference in `Game.exhaust` from `payCosts` (`placement.go` `declare`: the item is pushed, which logs `place`, and the costs are paid after it, `FR-ACT-001`), because the structure was killed at `place`, before its exhaust cost was paid. Notes:
  1. Test 4 (`TestFR_ZON_004_HealthValueUsesLastKnownCurrentHealth`): don't kill the structure from a `place` hook. Make the source leave during the ability's own resolution instead: the ability's steps are `{Op: ability.OpKill, Subject: ability.SubjectSelf}` and then the `ValueSourceHealth` damage step, so the kill step destroys it inline and the damage step reads its last-known Current Health. Keep both cases (as is: 5; with a Layer 5 +2 Maximum Health modifier as it left: 7) and every check (the structure is not on the battlefield after resolution, one damage event, raw `want`, the structure's ID as its source, the unit's damage). Let `healthScene` (or a sibling) take the ability's steps so the other tests keep the single damage step. Nothing else changes.

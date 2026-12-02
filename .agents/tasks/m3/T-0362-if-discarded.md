---
id: T-0362
title: "Step.IfDiscarded: a step that runs only if the look just before it put a matching card into the discard pile (FR-MOD-001 §4, FR-TGT-001; wave D shape G15, sonnet)"
kind: shape
tier: sonnet
wave: D
status: tests-review
branch: m3/autoloop-wave-d/T-0362-if-discarded
depends_on: [T-0359]
claims: [shape:Step.IfDiscarded (a step gate: runs only if the OpLookTop step just before it put at least one card meeting the gate's filter into the discard pile; resolution.discarded records it per step beside done and lethal; LoadCards rejects it anywhere else)]
cards: []
requirements: [FR-MOD-001, FR-TGT-001, FR-TGT-003, FR-ZON-004, SVY-R60, FR-ABL-014]
---

## Goal
A step can run only if the look just before it put a card of a given kind into the discard pile: *Samsara, Living Tempest*'s *"Put one into your hand and the other into your discard pile. If the card put into your discard pile this way was a maneuver card, deal 2 damage to chosen asset."* (survey §3 G15: *"Samsara also needs a gate on what was discarded, with its target locked on placement"*). `ability.Step` gains `IfDiscarded *Filter`, a gate beside `IfDone`, `IfHandEmpty` and `IfKilled`. `stepLookTop` records, per step, the cards it put into the discard pile, and `stepRuns` skips an `IfDiscarded` step when the step before it recorded none that meets the gate's card-level criteria (read with `cardMeets`, the reader a look's deploy part already uses). `LoadCards` rejects `IfDiscarded` on a first step, or on a step whose previous step is not an `OpLookTop` with a `LookDiscard` part (`FR-ABL-014`).

The target of the gated step is an ordinary target slot, chosen on placement and verified at resolution as any other (`FR-TGT-001` line 417, *"Upfront Target Selection for Conditional Triggers"*, which names *Samsara*; `FR-TGT-003`): nothing in this task changes targeting. No card uses the gate in this task: *Samsara, Living Tempest* is T-0363, queued (D2.4: with its two files this task would touch six non-test files).

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`, v3.33):
  - `FR-TGT-001` line 417 (*Upfront Target Selection for Conditional Triggers*): the target of a conditional clause is chosen when the ability is placed; at resolution, if the condition is met, the effect applies to that target, and if not, the clause does nothing.
  - `FR-MOD-001` §4 (line 455: one prompt partitions the looked cards; line 456, `SVY-R60`: with too few cards the destinations fill in printed order, so with one card left *Samsara* puts it into hand, *"puts no card into the discard pile, so it deals no damage"*), §6 (`SVY-R41`, `SVY-R42`: a timeout puts the top card into the required first part).
  - `FR-TGT-003` line 444 (*Complete Target Invalidation & Composite Clauses*): a targeted clause whose targets are all illegal at resolution fizzles, and the effect's non-targeted clauses still resolve.
  - `FR-ZON-004` (line 281): a card that enters a discard pile fires its enter-discard triggers (the look already does this, T-0359).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G15 (line 69), §2 wave D row (line 38), §6 *Samsara* row (line 145: *"G15. `SVY-R60`. Target locked on placement. Fires enter-discard"*), §4 R60 (line 94).
- FRD 02 (`docs/frd/02_Card_Data_Pipeline_FRD.md`, read-only): line 276 lists a step's parameters, line 277 says `IfDone` and `IfHandEmpty` are the only conditions between steps, line 315 lists how an effect may refer back to what happened earlier. These (and `IfKilled`, T-0336, which they also lack) gain `IfDiscarded` by sync handoff to `pm-frd-drafter` once this merges (not dispatched in a wave run, D7.7).
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (deck-card waves); `docs/architecture/m2-ability-model.md` line 40 (the `Step` vocabulary, updated by the lead in this task's commit); [ADR 0010](../../../docs/architecture/decisions/0010-partitioned-looks-are-one-decision.md) (a look is one partitioned `DecideLook`).
- The code, at `autoloop/m3-wave-d` 61d9ebb2:
  - `ability.Step`, [ability.go:526-546](../../../pkg/engine/ability/ability.go): the gates `IfDone` (line 537), `IfHandEmpty` (line 542), `IfKilled` (line 543); `ChooseTo` (line 545) is the last field. `Trigger.Victim *Filter` (line 285) is the precedent for an optional filter held by pointer.
  - `resolution`, [effects.go:19-37](../../../pkg/engine/effects.go): `done` and `lethal` hold one entry per step; `runSteps` (`effects.go:67-77`) appends to `lethal` before each step and to `done` after it, and runs both a resolving ability's steps and an inline replacement's. `stepRuns` (`effects.go:82-96`) reads the gates; `r.at` is the running step.
  - `stepLookTop`, [freedeploy.go:75-171](../../../pkg/engine/freedeploy.go): a `LookDiscard` pick goes through `g.putCard(inst, ZoneDiscard, false)` (in the final `switch` over `lp.To`).
  - `cardMeets`, [filter.go:36-44](../../../pkg/engine/filter.go): every card-level criterion of a filter (Other, Stat, allegiance by owner, Kinds, Subtypes, Scratch) for a card wherever it is; `kindOf` maps `TypeManeuver` to `ability.KindManeuver`.
  - `checkShapeReads`, `checkStepReads` and `checkLookReads`, [cardload.go:61-180](../../../pkg/engine/cardload.go): the load-time rule for each field read only in some contexts.
  - `pkg/engine/doc.go` lines 49-53 describe the step gates.
  - Test helpers: `maneuver`, `enactAction` (`maneuver_test.go`); `unit`, `newScene`, `s.onTop`, `s.give`, `s.put`, `s.script`, `s.asked`, `s.do` (`scenario_test.go`); `tgt`, `dmgTo`, `s.scriptRefs` (`targeting_test.go`); `ltOther` (a synthetic Maneuver card), `ltLooks`, `ltWantDeck` (`look_top_test.go`); `lpInHand`, `lpInDiscard`, `lpParts`, `lpHandOne`, `lpDiscOne`, `lpBottom` (`look_parts_test.go`); `shapeDef`, `wantLoadError`, `mustLoad` (`card_test.go`); `recorder` (`events_test.go`) and `removeFromBattlefield` (as `if_killed_test.go`'s `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` uses them).
- No definition sets the field, so every starter and stress log is byte-identical (`go tool task sim-compare -- autoloop/m3-wave-d`).

## Shape
- `pkg/engine/ability/ability.go`: `Step` gains a last field, after `ChooseTo`: `IfDiscarded *Filter // runs only if the step just before it, an OpLookTop step with a LookDiscard part, put at least one card meeting this filter's card-level criteria into the discard pile ("if the card put into your discard pile this way was a maneuver card", FR-MOD-001 §4). Nil: no gate. LoadCards rejects it anywhere else`.
- `pkg/engine/effects.go`:
  - `resolution` gains `discarded [][]*Instance` after `lethal`, commented: the cards each step put into a discard pile so far, one entry per step (`IfDiscarded`); only a look step records any.
  - `runSteps` appends a `nil` entry to `r.discarded` beside the `r.lethal` one, before it checks and runs each step.
  - `stepRuns` gains a fourth gate after `IfKilled`: when `st.IfDiscarded != nil`, the step runs only if `i > 0` and `r.discarded[i-1]` holds a card for which `g.cardMeets(r.it.Controller, r.it.Inst, *st.IfDiscarded, inst)` is true, with a one-line comment (`"If the card put into your discard pile this way was a maneuver card": the look just before it must have put a matching card there.`).
- `pkg/engine/freedeploy.go`: in `stepLookTop`, the `LookDiscard` case appends each card it puts into the discard pile to `r.discarded[r.at]`, after `putCard`. Its doc comment adds that it records the cards it put into the discard pile (`IfDiscarded`). Nothing else in it changes.
- `pkg/engine/cardload.go`: `checkStepReads` returns `Step.IfDiscarded is read only on a step right after an OpLookTop step with a LookDiscard part` when a step sets `IfDiscarded` and is the first step, or follows a step that is not an `OpLookTop` with a part whose `To` is `ability.LookDiscard`. `checkShapeReads`' doc comment adds "Step.IfDiscarded only right after an OpLookTop step with a LookDiscard part (stepLookTop)" to its list of rules.
- `pkg/engine/doc.go` is not changed here (the five-file rule, D2.4): T-0363 adds the gate to its step-gate sentence.
- Nothing else: the other gates, targeting, `putCard` and the look's decision stay as they are. No card definition changes.

A lead probe of this Shape (and of T-0363's definition), on the run branch at 61d9ebb2, passed `go test ./pkg/...`, `go tool task check` (every linter `PASS`), `go tool task sim` and `go tool task sim-matrix` (exit 0).

## Tests (shape and card tasks: written by rules-test-author; engineers never edit these)
New scenario tests go in `pkg/engine/if_discarded_test.go`. Cards are synthetic. Player 0 is the active player and enacts a zero-cost Maneuver (`maneuver`, `enactAction`) with one target slot matching every unit (`tgt(ability.AllegianceAny, ability.KindUnit, false)`) and two steps: a look at 2 with the parts *into your hand* (exactly one) and *into your discard pile* (the rest), `{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{lpHandOne, lpDiscOne}}`, then `dmgTo(2, 0)` with `IfDiscarded: &ability.Filter{Kinds: ability.KindManeuver}` (the gate filter differs only where a test says). Player 1 has one unit with Health 3 in the Main Theater, the only unit unless a test says otherwise, so the target fast path takes it. Player 0's deck is set to exactly the cards listed (`s.g.Players[0].Deck = nil`, then `s.onTop(0, …)`, the first listed on top): `M` a synthetic Maneuver card (`ltOther`) and `U` a synthetic unit card. Script player 0's look answer (option order: card 1 into hand, card 1 into discard pile, card 2 into hand, card 2 into discard pile). Check where each looked card ends (`lpInHand`, `lpInDiscard`), and the target's damage (`Damage`), not only a count. Each test names its `// Covers:` line.

1. `TestFR_MOD_001_IfDiscardedRunsWhenTheDiscardedCardMatches` (`// Covers: FR-MOD-001, FR-TGT-001`): deck U, M; U into hand and M into the discard pile (picks 0, 3). M is in player 0's discard pile, U in hand, and player 1's unit has 2 damage.
2. `TestFR_MOD_001_IfDiscardedSkipsWhenTheDiscardedCardDoesNotMatch` (`// Covers: FR-MOD-001, FR-TGT-001`): deck U, M; M into hand and U into the discard pile (picks 1, 2). U is in the discard pile, M in hand, and player 1's unit has no damage. A second case with the gate `&ability.Filter{Kinds: ability.KindUnit}` and the same answer: the unit is dealt 2 damage (the gate reads its filter, not a fixed kind).
3. `TestFR_MOD_001_IfDiscardedTimeoutFollowsThePrintedOrder` (`// Covers: SVY-R41, SVY-R42, FR-MOD-001`): a scripted timeout puts the top card into hand and the other into the discard pile. (a) Deck M, U: M is in hand, U in the discard pile, and no damage. (b) Deck U, M: U is in hand, M in the discard pile, and 2 damage.
4. `TestFR_MOD_001_IfDiscardedSkipsWhenNothingIsDiscarded` (`// Covers: SVY-R60, FR-MOD-001`): (a) deck M only: the one `DecideLook` has `Parts` `[{Into your hand 1 1} {Into your discard pile 0 0}]` (`lpParts`), M goes into hand (answered with pick 0), the discard pile holds only the enacted Maneuver, and player 1's unit has no damage; (b) player 0's deck is empty: player 0 is asked no `DecideLook`, and the unit has no damage.
5. `TestFR_TGT_001_IfDiscardedTargetIsChosenOnPlacement` (`// Covers: FR-TGT-001`): player 1 has two units with Health 3 (A, then B), and the deck is U, M with U into hand and M into the discard pile. Player 0 picks B as the target (`s.scriptRefs` or an equivalent scripted target answer) and then answers the look. The target decision is asked before the `DecideLook` (compare their positions in `s.asked(0)`), B has 2 damage and A none.
6. `TestFR_TGT_003_IfDiscardedTargetGoneTheLookStillResolves` (`// Covers: FR-TGT-003, FR-TGT-001`): the scene of test 1, whose target is removed from the battlefield after placement and before resolution (a `recorder` whose `onEvent` calls `removeFromBattlefield` at the Maneuver's `place` event, as `TestFR_TGT_003_IfKilledSkipsWhenTheTargetIsGone` does). The look is still asked and carried out (U in hand, M in the discard pile: the look is not a targeted clause), and no damage event is logged after the placement.
7. `TestFR_MOD_001_IfDiscardedReadsOnlyTheLookJustBeforeIt` (`// Covers: FR-MOD-001`): two looks in one effect, each `{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{lpHandOne, lpDiscOne}}`, then the gated damage step. Deck M, U, U2, U3 (U2 and U3 synthetic units). The first look puts M into the discard pile and U into hand; the second puts U2 into hand and U3 into the discard pile. Player 1's unit has no damage: the gate reads only the second look. (Each look asks its own `DecideLook`; script both answers.)

In `pkg/engine/card_test.go`:

8. `TestLoadCards_IfDiscardedOnTheFirstStepRejected`: `wantLoadError(t, shapeDef(ability.Def{Effect: ability.Effect{Steps: []ability.Step{{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfDiscarded: &ability.Filter{}}}}}), "Test Unit", "Step.IfDiscarded")`.
9. `TestLoadCards_IfDiscardedAfterAStepThatPutsNoCardIntoADiscardPileRejected`: the gated draw after (a) an `OpDiscard` step (`{Op: ability.OpDiscard, Amount: ability.Value{N: 1}}`), (b) a look with no discard part (`{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{lpHandOne, lpBottom}}`); each in an effect row and a replacement row (`ability.Def{Replacements: []ability.Replacement{{Steps: ...}}}`), so the rule reaches every step list. Each is rejected naming `Step.IfDiscarded`.
10. **Authorized edit** of `TestLoadCards_ShapeReadsWhereReadLoad` (`card_test.go:317`): append two steps to its `Effect.Steps`, after the `OpScratch` step: `{Op: ability.OpLookTop, Amount: ability.Value{N: 2}, Look: []ability.LookPart{{To: ability.LookHand}, {To: ability.LookDiscard}}}` and `{Op: ability.OpDraw, Amount: ability.Value{N: 1}, IfDiscarded: &ability.Filter{Kinds: ability.KindManeuver}}`. Nothing else in it changes.

No other existing test changes. Before the implementation, the new tests and the edited one fail to compile only on the missing `Step.IfDiscarded`.

## Helpers Needed (engineer adds these to pkg/engine/scenario_test.go)
- None expected.

## Allowed Files
- `pkg/engine/ability/ability.go`, `pkg/engine/effects.go`, `pkg/engine/freedeploy.go`, `pkg/engine/cardload.go`.
- Tests (the `test(T-0362)` commit only): `pkg/engine/if_discarded_test.go` (new); `pkg/engine/card_test.go` (tests 8 and 9 appended, and the authorized edit 10).

## Done When
- [ ] The tests above are committed as `test(T-0362): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0362)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d` passes (no definition sets `IfDiscarded`, so every log is byte-identical)
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-12-02 lead-architect (wave D run, session 6): Written in full against `autoloop/m3-wave-d` 61d9ebb2, the gate wave D's *Samsara, Living Tempest* needs (survey G15). Board directives first (D2.0): #188 is `open: before` the *Samsara, Living Tempest* and *Light of the World Soul* tasks; its part (2)'s *Samsara* half is a card test, so it goes into T-0363 (queued here), and this shape task carries test 4 (`SVY-R60`) as the gate's own case. `main` had no commits to sync. No waiting trigger has fired (#6, #7 (mode `serial`), #15 (2) (an attack hook, not a draw or end-of-turn one), #71, #91 (2), #106, #142, #183 (2) (the look moves cards into a discard pile, never out of one and back), #184 (no `needsRework` `true` row), #197, #199, #200 (2)). No existing equivalent (D2.3): `IfDone` reads `r.done`, which for a look counts the cards it deployed, `IfKilled` reads lethality, `Trigger.Victim` filters the asset a combat kill killed, and nothing in `pkg/engine` records which cards a step put into a discard pile; `cardMeets` is reused, not copied. Four non-test files. *Samsara, Living Tempest* is split off as T-0363, `queued`, in this commit (D2.4), with `doc.go`'s gate sentence. The M2 design note's `Step` vocabulary (line 40) is updated in this commit. FRD 02 lines 276, 277 and 315 gain `IfDiscarded` by sync handoff to `pm-frd-drafter` once this merges (noted in the run-file row). Status `tests` on `m3/autoloop-wave-d/T-0362-if-discarded`, from `autoloop/m3-wave-d`.
- 2026-12-02 rules-test-author: Tests written and committed (`test(T-0362)`). `pkg/engine/if_discarded_test.go`: `TestFR_MOD_001_IfDiscardedRunsWhenTheDiscardedCardMatches`, `..SkipsWhenTheDiscardedCardDoesNotMatch` (maneuver gate and unit gate), `..TimeoutFollowsThePrintedOrder` (a, b), `..SkipsWhenNothingIsDiscarded` (one card left, empty deck), `TestFR_TGT_001_IfDiscardedTargetIsChosenOnPlacement`, `TestFR_TGT_003_IfDiscardedTargetGoneTheLookStillResolves`, `TestFR_MOD_001_IfDiscardedReadsOnlyTheLookJustBeforeIt`. `card_test.go`: `TestLoadCards_IfDiscardedOnTheFirstStepRejected`, `TestLoadCards_IfDiscardedAfterAStepThatPutsNoCardIntoADiscardPileRejected` (effect and replacement rows), and the authorized edit of `TestLoadCards_ShapeReadsWhereReadLoad`. Helpers requested: none (test-local `ifdScene`, `ifdGate`, `ifdUnit` live in the new file). Cases left out: none. `go vet` fails only on the missing `Step.IfDiscarded`; `cardtown lint rules` passes.

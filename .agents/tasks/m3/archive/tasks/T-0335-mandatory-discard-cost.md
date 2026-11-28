---
id: T-0335
title: "A mandatory discard cost, \"Discard a card\" (`CostDiscard` with `UpTo` 0), and *Enclave* (`FR-TRN-003a`, `FR-ACT-001`; wave B shape G6, sonnet; directive #120)"
kind: shape
tier: sonnet
wave: B
status: done
branch: m3/autoloop-wave-b/T-0335-mandatory-discard-cost
depends_on: [T-0330]
claims: [shape:CostDiscard mandatory form (Cost.UpTo 0 discards exactly one card of the payer's choice, which can't be declined and needs a card in hand other than the card being declared; read by chooseCostDiscards and otherCostsPayable)]
cards: [Enclave]
requirements: [FR-TRN-003a, FR-ACT-001, FR-ACT-002, FR-MOD-001, FR-KWD-002n]
---

## Goal
A cost can discard a card that the payer can't decline (survey §3 G6, board directive #120): today `CostDiscard` always means "up to `UpTo`, possibly none" ([ability.go:145](../../../../../pkg/engine/ability/ability.go)), so it is always payable ([costs.go:228-229](../../../../../pkg/engine/costs.go)). "Discard a card, exhaust:" (*Enclave*, and in wave F *Command Barge*, *Rift* and *Encampment*) needs a discard of exactly one card, chosen by the payer from their own hand, which an empty hand can't pay. Following `Target.UpTo` and `Step.UpTo` (0 is exactly one, N > 0 up to N), `Cost.UpTo` 0 on a `CostDiscard` becomes the mandatory one-card form; `UpTo` N > 0 stays "up to N, possibly none" (*Steel Rain*, unchanged). The same task builds *Enclave*, the Concordia starter Headquarters, the first card with the form (#120: "The first such card's task adds the mandatory form").

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`):
  - `FR-ACT-001` (line 389): costs are paid on declaration, with the targets; `SVY-R36` (line 390): an ability that can't be activated pays nothing, and an "up to N" slot never stops it. `FR-ACT-002` (line 391): an ability may be activated "as long as the player can pay its costs".
  - `FR-TRN-003a` (line 396): a discard cost is paid on declaration, and the triggers paying it causes go on the stack above the declared ability. `FR-TRN-003` (line 394): the declared card moves to the Resolution Stack upon declaration, before its costs are paid, so a Maneuver can't pay its own discard cost.
  - `FR-MOD-001` §1 (line 449, `SVY-R16`): choosing from your own hand is not an inspection, so a hand of one card is picked unasked. §6 (lines 456-463, `SVY-R16`): a timed-out choice from a hand selects the card most recently added; an "up to N" selection selects none.
  - `FR-KWD-002n` and `SVY-R57` (line 18): Regroup readies the chosen Exhausted assets, may choose a Readied one and does nothing to it. `SVY-R11`: "up to N chosen" picks distinct entities, possibly none.
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §2 wave B row (line 36), §3 G6 (line 60: "The mandatory form. `costsPayable` needs the cards in hand. `chooseCostDiscards` already chooses them before the targets"), §6 *Enclave* row (line 136).
- Board directive #120 (this task applies it in full).
- Card text (`data/cards/units-and-structures-HQ.csv` line 6): *Enclave*, Headquarters, Concordia: "Discard a card, exhaust: Regroup up to 2 chosen allied units." It is the HQ of `data/decks/concordia-starter.txt`.
- Design notes: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B); `docs/architecture/m2-ability-model.md` line 35, the `Cost` vocabulary, updated by the lead in this task's commit.
- The code, at `autoloop/m3-wave-b` fb90ff9d:
  - `ability.CostDiscard` and `ability.Cost` ([ability.go:145](../../../../../pkg/engine/ability/ability.go), `:150-168`): `UpTo` "is the most cards the discard cost discards (UpTo > 0)".
  - `chooseCostDiscards` ([costs.go:128-147](../../../../../pkg/engine/costs.go)): picks the discard cost's cards before the modes and targets, through `chooseHandCards(pl.controller, pl.controller, c.UpTo, true)`.
  - `otherCostsPayable` ([costs.go:218-249](../../../../../pkg/engine/costs.go)): `case ability.CostDiscard, ability.CostKillSelf: continue`. It judges activation (`placeable` through `costsPayable`, [placement.go:224](../../../../../pkg/engine/placement.go)), `ActivatedCost` and `DiscardDeployCost`. `payCosts` (`costs.go:262`) moves `pl.discards` through `discardCards` and needs no change.
  - `chooseHandCards` ([zones.go:77-111](../../../../../pkg/engine/zones.go)): with `upTo` false, `Min` = `Max` = n, a hand of exactly n is picked unasked (`SVY-R16`), and the §6 fallback takes the card most recently added. Every hand-discard decision is built there; reuse it.
  - `placement.inst` is the declared card: a Maneuver is still in its owner's hand while `LegalActions` and `check` judge it (`actions.go:159`), and has left it by `declare` (`payAndTake`, `actions.go:228-234`).
  - *Tempest Runner* (`pkg/engine/cards/concordia.go:251-279`) is the activated-ability Regroup to copy; *Visionary's Insight* (`soulless.go:359-379`) is an "up to one" Regroup slot. Headquarters definitions live in `pkg/engine/cards/headquarters.go`, sorted by name; `cards.NotYetExecutable` is in `pkg/engine/cards/cards.go`.
  - Test helpers: `actUnit`, `actAbility`, `actExhaust`, `actHQDamage`, `activate`, `offersActivate` (`activated_test.go:20-60`); `maneuver`, `enactAction`, `offersEnact` (`maneuver_test.go`); `discardCostScene`, `pingCount`, `hqPing` (`discard_cost_test.go`, synthetic "up to" Maneuvers); `inHand`, `inDiscard`; `hqScene(t, hq0, hq1)` (`cards_headquarters_test.go:24`, real Headquarters in both seats); `remnantChooser` and `remnantExhaustedInReserves` (`cards_path_remnant_test.go`, *Eerie Remnant*'s discarded-from-hand trigger); `s.put`, `s.putScratch`, `s.give`, `s.card`, `s.do`, `s.reject`, `s.script`, `s.asked`, `s.wantDamage` (`scenario_test.go`).
- A lead probe of the Shape and the Definition below, on the run branch at fb90ff9d, since reverted, passed `go tool task check`, `go tool task sim` and `go tool task sim-matrix`. *Enclave* only plays in the Concordia pairings, so the starter sim (Animus v Path) is byte-identical, and the matrix's Concordia rows change.

## Shape
- `pkg/engine/ability/ability.go` (comments only):
  - `CostDiscard`'s line comment: `// discard cards of the payer's choice from their own hand (FR-TRN-003a): with Cost.UpTo 0 exactly one, which needs a card in hand ("Discard a card"); with UpTo N > 0 up to N, possibly none`.
  - `Cost`'s doc comment: "UpTo is the most cards the discard cost discards (UpTo > 0); no other cost reads it." becomes "UpTo is the discard cost's count, as `Target.UpTo`'s: 0 discards exactly one card, which can't be declined, and N > 0 up to N cards, possibly none; no other cost reads it."
- `pkg/engine/costs.go`:
  - `chooseCostDiscards`: with `c.UpTo` 0, `chooseHandCards(pl.controller, pl.controller, 1, false)`; otherwise as today (`c.UpTo, true`). Its doc comment says so.
  - `otherCostsPayable`: `CostDiscard` and `CostKillSelf` get separate cases. A `CostDiscard` with `UpTo` 0 needs at least one card in its payer's hand other than `pl.inst` (the declared card, which is on the stack by the time the cost is paid, `FR-TRN-003`); with `UpTo` > 0 it is always payable. Count through a new unexported `handCardsBesides(p *Player, inst *Instance) int` at the end of the file. The doc comment's "A discard cost is always payable, because discarding none pays it" becomes "An up-to discard cost is always payable, because discarding none pays it; a one-card discard cost needs a card in hand besides the declared card".
  - `payCosts` and `costDecision`'s doc comments stay as they are.
- `pkg/engine/cards/headquarters.go`: *Enclave*, between *Animoceps Rager* and *Eternal Watchman*:
  ```go
  "Enclave": {
  	Text: []string{"Discard a card, exhaust: Regroup up to 2 chosen allied units."},
  	Activated: []ability.Activated{{
  		Costs:  []ability.Cost{{Kind: ability.CostDiscard}, {Kind: ability.CostExhaustSelf}},
  		Effect: ability.Effect{
  			Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, UpTo: 2}},
  			Steps:   []ability.Step{{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}},
  		},
  	}},
  },
  ```
  (laid out one field per line, as the file's other definitions are). No readiness criterion (`SVY-R57`, #186 (1)).
- `pkg/engine/cards/cards.go`: remove `"Enclave"` from `NotYetExecutable`.
- Nothing else: `payCosts`, `chooseHandCards`, `discardCards` and *Steel Rain* stay as they are.

## Tests
Player 0 is the active player. Shape tests go in a new `pkg/engine/discard_cost_mandatory_test.go`, with synthetic cards: an activated ability `actUnit("Engine", nil, actAbility([]ability.Cost{{Kind: ability.CostDiscard}}, actHQDamage(1)))` in the Main Theater (no exhaust cost, so it may be activated again), and for test 6 a zero-cost `maneuver` whose `Ability.ExtraCosts` is `[]ability.Cost{{Kind: ability.CostDiscard}}` and whose one step is `hqPing()`. Give player 0's hand only the cards each test names (`p.Hand = nil` first).

1. `TestFR_TRN_003a_MandatoryDiscardCostDiscardsOneChosenCard`: three cards in hand. Activating asks one `DecideHand` decision with `Min` 1, `Max` 1 and the three cards as options; picking the second discards it (in player 0's discard pile, a `discard` event logged before the ability's damage event), the other two stay in hand, and the ability resolves (1 damage to player 1's Headquarters).
2. `TestFR_ACT_001_MandatoryDiscardCostNeedsACardInHand` (`// Covers: FR-ACT-002, SVY-R36`): with an empty hand the ability is not offered (`offersActivate`), `ActivatedCost` reports `ok` false, and `s.reject` refuses the activation with nothing changed. Once one card is in hand, it is offered and `ActivatedCost` reports `ok` true.
3. `TestFR_MOD_001_MandatoryDiscardCostTakesTheOnlyCardUnasked` (`// Covers: SVY-R16`): one card in hand; activating asks nothing and discards it.
4. `TestFR_MOD_001_MandatoryDiscardCostTimeoutDiscardsTheNewestCard` (`// Covers: SVY-R16`): two cards given in order A then B; a timed-out hand decision (`Answer{Timeout: true}`) discards B, the card most recently added, and A stays in hand.
5. `TestFR_TRN_003a_MandatoryDiscardCostIsChosenBeforeTheTargets` (`// Covers: SVY-R4`): the activated ability's effect gets one exactly-one target slot (an allied unit) and a step that deals no lethal damage; with two cards in hand and two allied units, player 0's `DecideHand` decision is asked before its `DecideTarget` decision.
6. `TestFR_TRN_003_ManeuverCantPayItsOwnMandatoryDiscard`: with only the Maneuver in hand it is not offered (`offersEnact`); with one other card in hand it is, and enacting it discards that card unasked and resolves (`pingCount` 1).
7. `TestFR_TRN_003a_UpToDiscardCostStillPaysWithNone`: a regression check of the other form on an activated ability: `actAbility([]ability.Cost{{Kind: ability.CostDiscard, UpTo: 1}}, actHQDamage(1))` is offered and resolves with an empty hand.

Card tests go in a new `pkg/engine/cards_concordia_enclave_test.go`, on `hqScene(t, "Enclave", <any executable Headquarters>)`, player 0's *Enclave* being `s.g.Players[0].HQ`. Use real or synthetic units as needed; where a case reads the target question, give it at least two legal units.

8. `TestCard_Enclave_DiscardsExhaustsAndRegroupsTwoChosenAlliedUnits` (`// Covers: FR-KWD-002n, FR-TRN-003a`): two Exhausted allied units (one in Reserves, one in the Main Theater) and two cards in hand. Activating it asks the hand decision before the target decision; with one card and both units chosen, both units are Readied, *Enclave* is Exhausted, the chosen card is in the discard pile and the other in hand.
9. `TestCard_Enclave_CantBeActivatedWithAnEmptyHand` (`// Covers: FR-ACT-002`): Readied, with an Exhausted allied unit but no card in hand, it is not offered.
10. `TestCard_Enclave_CantBeActivatedWhileExhausted` (`// Covers: FR-ACT-002`): Exhausted, with a card in hand, it is not offered.
11. `TestCard_Enclave_MayBeActivatedWithNoUnitToChoose` (`// Covers: SVY-R36, SVY-R11`): with no allied unit on the battlefield and one card in hand, it is offered; activating it discards the card, exhausts *Enclave* and readies nothing (no `ready` event).
12. `TestCard_Enclave_OffersOnlyAlliedUnits` (`// Covers: FR-TGT-001, SVY-R57`): the target question offers exactly the allied units, Readied and Exhausted, a Scratch Company included, in both zones; not an allied structure, *Enclave* itself, or an opposing unit.
13. `TestCard_Enclave_ChosenReadiedUnitStaysReadied` (`// Covers: SVY-R57`): choosing one Readied and one Exhausted allied unit readies the Exhausted one; the Readied one stays Readied, and only one `ready` event is logged.
14. `TestCard_Enclave_UpToTwoMeansTwoDistinctUnits` (`// Covers: SVY-R11`): with three Exhausted allied units, the target decision's `Max` is 2 and `Min` is 0.
15. `TestCard_Enclave_CostDiscardTriggerResolvesBeforeTheRegroup` (`// Covers: FR-TRN-003a, FR-TRG-002`): *Eerie Remnant* is the only card in hand; activating *Enclave* discards it unasked, its discarded-from-hand trigger deploys it Exhausted in Reserves (`remnantChooser`, as `TestCard_EerieRemnant_SteelRainCostDiscardFiresAboveTheManeuver` does), and that deploy is logged before *Enclave*'s `ready` event on its chosen Exhausted allied unit.

No existing test changes. Before the implementation, the shape tests 2, 3, 4, 6 and the card tests fail on assertions (no new symbol is needed, so everything compiles): today a `CostDiscard` with `UpTo` 0 picks nothing, and *Enclave* has no definition.

## Allowed Files
- `pkg/engine/ability/ability.go` (comments only), `pkg/engine/costs.go`, `pkg/engine/cards/headquarters.go`, `pkg/engine/cards/cards.go`.
- Tests (the `test(T-0335)` commit only): `pkg/engine/discard_cost_mandatory_test.go` (new), `pkg/engine/cards_concordia_enclave_test.go` (new).

## Done When
- [ ] The tests above are committed as `test(T-0335): …` and fail before the implementation
- [ ] The implementation is committed as `feat(engine): … (T-0335)`, and every test passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim` passes
- [ ] `go tool task sim-matrix` passes (takes over two minutes; run it with a longer timeout)

## Log
- 2026-11-28 lead-architect (wave B run, session 10): Written in full against `autoloop/m3-wave-b` fb90ff9d, the G6 task. Board directives first (D2.0): nothing is `open: before` a wave B task but #186 (3), which is the *All-Out War* task's. Waiting triggers checked: #120's fires with this task (its `cards:` include *Enclave*, a mandatory discard in an activated ability's cost), so it is `open` and applied here in full; no other has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row). No existing equivalent: no cost discards a card the payer can't decline, and the hand choice reuses `chooseHandCards`, every hand-discard decision's one builder, so nothing is duplicated. *Enclave* stays in this task, as #120 says the first such card's task adds the form, and the four non-test files are within the D2 size rule. A lead probe of the Shape and the Definition, on the run branch at fb90ff9d, since reverted, passed `go tool task check`, `go tool task sim` and `go tool task sim-matrix`. The M2 design note's `Cost` vocabulary (line 35) is updated in this commit. FRD 02 `FR-ABL-009`'s cost table (line 239, "`CostDiscard`: discard up to `UpTo` cards from hand, possibly none") gains the `UpTo` 0 form, by sync handoff to `pm-frd-drafter` once this merges, which a wave run doesn't dispatch (noted in the run-file row). `main` has no commits the run branch lacks. Status `tests` on `m3/autoloop-wave-b/T-0335-mandatory-discard-cost`, from `autoloop/m3-wave-b`.
- 2026-11-28 rules-test-author: Tests written and committed (`test(T-0335)`), in `pkg/engine/discard_cost_mandatory_test.go` (shape tests 1-7: `TestFR_TRN_003a_MandatoryDiscardCostDiscardsOneChosenCard`, `TestFR_ACT_001_MandatoryDiscardCostNeedsACardInHand`, `TestFR_MOD_001_MandatoryDiscardCostTakesTheOnlyCardUnasked`, `TestFR_MOD_001_MandatoryDiscardCostTimeoutDiscardsTheNewestCard`, `TestFR_TRN_003a_MandatoryDiscardCostIsChosenBeforeTheTargets`, `TestFR_TRN_003_ManeuverCantPayItsOwnMandatoryDiscard`, `TestFR_TRN_003a_UpToDiscardCostStillPaysWithNone`) and `pkg/engine/cards_concordia_enclave_test.go` (card tests 8-15: `TestCard_Enclave_DiscardsExhaustsAndRegroupsTwoChosenAlliedUnits`, `_CantBeActivatedWithAnEmptyHand`, `_CantBeActivatedWhileExhausted`, `_MayBeActivatedWithNoUnitToChoose`, `_OffersOnlyAlliedUnits`, `_ChosenReadiedUnitStaysReadied`, `_UpToTwoMeansTwoDistinctUnits`, `_CostDiscardTriggerResolvesBeforeTheRegroup`). Helpers requested: none (new local helpers `mandScene`, `handDiscardSeq`, `enclaveScene`, `enclaveCard`, `pickAllTargets` live in the new test files). Cases left out: none. `go vet ./pkg/engine` is clean and `cardtown lint rules` passes. Before the implementation 12 tests fail (the three that pass trivially are the up-to regression, and the empty-hand and Exhausted Enclave "not offered" cases, which hold whether or not Enclave exists). Status `tests-review`.
- 2026-11-28 lead-architect (D4): tests approved. b732e57c adds the 15 tests under Tests, with file-local helpers (`mandScene`, `handDiscardSeq`, `enclaveScene`, `enclaveCard`, `pickAllTargets`), in the two new files, and changes no existing test. Each checks what the text it cites says: `FR-TRN-003a` (the discard is paid on declaration, chosen before the targets, and its triggers go above the ability), `FR-ACT-002` and `SVY-R36` (an empty hand can't pay it, nothing changes, an "up to" slot never stops it), `FR-TRN-003` (a Maneuver is on the stack when its cost is paid, so it can't discard itself), `SVY-R16` (one card is taken unasked, a timeout takes the newest card), `SVY-R11` and `SVY-R57` (up to two distinct allied units, Readied ones included, and only an Exhausted one logs a ready). Against the lead's probe of the Shape and the Definition, all 15 pass with every `pkg/...` test; each of five lead mutants fails 1 to 7 of them (the payable check counting the declared card: `TestFR_TRN_003_ManeuverCantPayItsOwnMandatoryDiscard`; the one-card form as "up to 1": seven tests; the form always payable: three; *Enclave*'s slot up to one: three; *Enclave*'s slot needing Exhausted units: `TestCard_Enclave_OffersOnlyAlliedUnits`). Tests 7, 9 and 10 pass before the implementation, as a regression check and two "not offered" cases, which mutants 3 and the exhaust cost still pin. Status `ready`, tier `sonnet`.
- 2026-11-28 kernel-engineer: Implemented as the Shape says. `costs.go`: `chooseCostDiscards` uses `chooseHandCards(…, 1, false)` for `UpTo` 0 (else unchanged); `otherCostsPayable` splits `CostDiscard` (UpTo 0 needs `handCardsBesides(controller's player, pl.inst)` > 0) from `CostKillSelf`; new `handCardsBesides` at the end of the file; doc comments updated. `ability.go`: two comments only. `headquarters.go`: *Enclave* between *Animoceps Rager* and *Eternal Watchman*; `cards.go`: removed from `NotYetExecutable`. Reused `chooseHandCards` (no new hand-choice code). Ran `go tool task check` (pass), `go tool task sim` (pass), `go tool task sim-matrix` (pass). Reviewer: check that `g.Players[pl.controller]` is the right player index type.
- 2026-11-28 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as 84a9163d, status `done`. Directive #120 applied in full.
  - Scope: b70b2efc changes only the four Allowed Files, as the Shape says: `CostDiscard`'s and `Cost`'s comments name the `UpTo` 0 form; `chooseCostDiscards` asks `chooseHandCards(…, 1, false)` for it; `otherCostsPayable` splits `CostDiscard` from `CostKillSelf` and needs a hand card other than `pl.inst` through the new `handCardsBesides`; *Enclave*'s definition matches the Shape's, and it leaves `NotYetExecutable`. No test changes after `test(T-0335)` (b732e57c). No card name in engine code, no new package, no duplicate: the hand choice is `chooseHandCards`, the one hand-discard builder. Two nits, not worth a round: *Enclave*'s definition is written compactly rather than one field per line, and the `Cost` doc comment's new sentence isn't wrapped.
  - Gates, re-run in a scratch worktree of the task branch: `go tool task check` exit 0; `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged, as *Enclave* plays only in the Concordia pairings); `go tool task sim-matrix` exit 0; the 15 new tests pass. The merge's `pkg/` tree matches the reviewed branch.
  - Sync handoff for `pm-frd-drafter`: FRD 02 `FR-ABL-009`'s cost table (line 239) gains the `UpTo` 0 form of `CostDiscard` (exactly one card, which can't be declined and needs a card in hand besides the declared card, `FR-TRN-003a`, `FR-ACT-002`); not dispatched in a wave run (D7.7). Next on the board: no task queued; the next session writes the next wave B shape task (G7 for *Frostfire Breath*, G8 for *All-Out War*, where #186 (3) is due).

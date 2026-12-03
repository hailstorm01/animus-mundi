---
id: T-0356
title: "A departed source's Current Health comes from its last-known record, `resolution.at` is the one record of the running step, and `discardXFits` holds the discard X hand-size rule (directives #201, #202, #203; wave C cleanup, flash)"
kind: harness
tier: flash
wave: D (board directives #201 to #203, open before the next Deliverables task; design note Deliverable 5)
status: done
branch: m3/autoloop-wave-d/T-0356-one-reader-each
depends_on: []
claims: [field:EffectiveState.CurrentHealth, func:Game.discardXFits]
cards: []
requirements: []
---

## Goal
Three duplicated rules from structural review 19 get one home each, with no behavior change. (1) `EffectiveState` records Current Health, and `value`'s `ValueSourceHealth` branch for a departed source returns it instead of working out `MaxHealth - Damage` from two records (#201). (2) `ValueSourceDone` and `stepDealDamage`'s `IfKilled` count index from `r.at`, as `stepDiscard` already does (#202). (3) `discardXFits` holds `SVY-R63`'s hand-size comparison, and `stepDiscard` and `discardXShort` both call it (#203). Only `layers.go`, `effects.go` and `placement.go` change: the same 1914 test names pass, and the sims are byte-identical.

## Inputs
- Board directives #201, #202 and #203 (structural review 19, findings 1 to 3), approved by the user 2026-12-02, each `open: before the next Deliverables task`. #203 allows one harness task for all three.
- The code, at `autoloop/m3-wave-d` a9a680e3 (all in `pkg/engine`):
  - `EffectiveState` and `effectiveState` at `layers.go:157-168`; `CurrentHealth` at `layers.go:101-104`. `effectiveState` is the only place an `EffectiveState` is built, and every departure snapshots through it (`effects.go:406`, `sweep.go:14`).
  - `resolution.at` at `effects.go:24-26`, set by `runSteps` (`effects.go:66-74`); the inline replacement path (`replace.go:115`) also goes through `runSteps`.
  - `stepDealDamage`'s `r.lethal[len(r.lethal)-1]++` at `effects.go:254`.
  - `discardX` at `effects.go:349-353`; `stepDiscard`'s hand-size check at `effects.go:370`.
  - `value`'s doc comment and its `ValueSourceDone` and `ValueSourceHealth` branches at `effects.go:464-492`.
  - `discardXShort` at `placement.go:316-334`.
- Rulings that apply: `SVY-R63` (cited by `discardXFits`), `FR-LAY-002`, `FR-ZON-004` (cited unchanged). No behavior changes.
- **Expected output difference:** none. `go tool task sim-compare -- autoloop/m3-wave-d` passes, and the test count stays 1914.
- **Lead dry run:** these exact edits in a throwaway worktree of the run branch at a9a680e3: `gofmt -l` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-d` `[PASS]`, 1914 tests, and the four greps under Done When find what they should. Lead mutants, each caught by existing tests: `effectiveState` recording `g.MaxHealth(a)` as `CurrentHealth` fails 5 tests; `r.lethal[0]++` fails 1; `r.at - v.Back - 1` fails 8; `discardXFits` with `>` fails 5. Resulting blobs (`git hash-object`, first seven characters): `layers.go` 754f470, `effects.go` 596b598, `placement.go` baaee9f.

## Acceptance Cases
No test is added, removed or edited. Every acceptance case is an existing test or a grep:
- The same test names pass, among them `health_value_test.go` (`TestFR_LAY_002_*`), `cards_concordia_cathedral_test.go` (`TestCard_CathedralOfSelf_*`, the destroyed-in-response and below-zero cases included), `done_value_test.go`, `if_killed_test.go`, `discard_x_test.go`, `replacement_test.go`, `replacement_once_test.go` and `cards_soulless_brawler_test.go`.
- `git grep -n -F "MaxHealth - a.Damage" pkg/engine/effects.go` finds nothing (exit 1).
- `git grep -n -F "len(r.done) - " pkg/engine` and `git grep -n -F "len(r.lethal)-1" pkg/engine` find nothing (exit 1).
- `git grep -n -E "Hand\) *[<>]=?" pkg/engine/effects.go pkg/engine/placement.go` finds exactly one line, inside `discardXFits`: `return len(g.Players[pid].Hand) >= n`.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
Edit with the file tool. Each edit replaces one unique block.

1. **`layers.go`**, `EffectiveState`. Replace
   ```go
   // EffectiveState is an asset's effective characteristics at one moment, read
   // through the layer pipeline (FR-LAY-001).
   type EffectiveState struct {
   	Power     int
   	MaxHealth int
   	Keywords  ability.Keywords
   }
   ```
   with
   ```go
   // EffectiveState is an asset's effective characteristics at one moment, read
   // through the layer pipeline (FR-LAY-001), and its Current Health at that
   // moment (CurrentHealth, FR-LAY-002). A reader of a departed asset's Current
   // Health takes CurrentHealth from its last-known record and never works it
   // out again.
   type EffectiveState struct {
   	Power         int
   	MaxHealth     int
   	CurrentHealth int
   	Keywords      ability.Keywords
   }
   ```
2. **`layers.go`**, `effectiveState`'s body becomes
   ```go
   	return EffectiveState{Power: g.Power(a), MaxHealth: g.MaxHealth(a), CurrentHealth: g.CurrentHealth(a), Keywords: g.Keywords(a)}
   ```
3. **`effects.go`**, the `at` field of `resolution`. Replace
   ```go
   	// at is the index of the step running now (set by runSteps), for a step
   	// that reads its neighbours (discardX).
   	at int
   ```
   with
   ```go
   	// at is the index of the step running now, set by runSteps. It is the one
   	// record of the running step: every reader of a step's neighbours or of its
   	// entries in done and lethal (discardX, ValueSourceDone, IfKilled's count)
   	// indexes from it.
   	at int
   ```
4. **`effects.go`**, `stepDealDamage`: `r.lethal[len(r.lethal)-1]++` becomes `r.lethal[r.at]++`.
5. **`effects.go`**, right after `discardX`'s closing `}` (and its blank line), add:
   ```go
   // discardXFits reports whether pid's hand can do a discard X of n cards: a
   // hand with fewer than n cards can't, and its player discards none (SVY-R63).
   // Resolution (stepDiscard) and placement (discardXShort) both read it.
   func (g *Game) discardXFits(pid PlayerID, n int) bool {
   	return len(g.Players[pid].Hand) >= n
   }

   ```
6. **`effects.go`**, `stepDiscard`: `if x && len(g.Players[pid].Hand) < n {` becomes `if x && !g.discardXFits(pid, n) {`.
7. **`effects.go`**, `value`'s doc comment. Replace its first five lines
   ```go
   // value reads v as a step resolves (SVY-R10), in resolution r. ValueSourceDone
   // is the count r.done holds for the step v.Back steps before this one (0 if out
   // of range), and ValueSourceHandSize is the size of the ability controller's
   // hand. ValueSourceHealth is the source's Current Health (FR-LAY-002, not
   // clamped), or its last-known Effective Maximum Health minus the damage it had
   // as it left (FR-ZON-004), else 0. With a nil dealer, source power is the source's effective
   ```
   with
   ```go
   // value reads v as a step resolves (SVY-R10), in resolution r. ValueSourceDone
   // is the count r.done holds for the step v.Back steps before the running one
   // (r.at; 0 if out of range), and ValueSourceHandSize is the size of the ability
   // controller's hand. ValueSourceHealth is the source's Current Health
   // (FR-LAY-002, not clamped), or its last-known Current Health
   // (EffectiveState.CurrentHealth, FR-ZON-004), else 0. With a nil dealer, source power is the source's effective
   ```
   (the rest of the comment stays).
8. **`effects.go`**, `value`'s `ValueSourceDone` branch: `if i := len(r.done) - v.Back; i >= 0 && i < len(r.done) {` becomes `if i := r.at - v.Back; i >= 0 && i < len(r.done) {`.
9. **`effects.go`**, `value`'s `ValueSourceHealth` branch. Replace
   ```go
   		if k, a := g.LastKnownEffective(r.it.Source), g.LastKnown(r.it.Source); k != nil && a != nil {
   			return k.MaxHealth - a.Damage
   		}
   ```
   with
   ```go
   		if k := g.LastKnownEffective(r.it.Source); k != nil {
   			return k.CurrentHealth
   		}
   ```
10. **`placement.go`**, `discardXShort`. Its doc comment's last two lines
    ```go
    // the controller's own hand, every later step has IfDone, and the hand holds
    // fewer than N cards.
    ```
    become
    ```go
    // the controller's own hand, every later step has IfDone, and the hand can't do
    // it (discardXFits). The preconditions decide when placement can predict the
    // outcome; discardXFits holds the hand-size rule.
    ```
    and its last line `return len(g.Players[pl.controller].Hand) < st.Amount.N` becomes `return !g.discardXFits(pl.controller, st.Amount.N)`.

## Allowed Files
- `pkg/engine/layers.go`
- `pkg/engine/effects.go`
- `pkg/engine/placement.go`

## Done When
- [ ] `gofmt -l pkg/engine` prints nothing
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d` passes (starter and stress sims byte-identical to the run branch)
- [ ] `git grep -n -F "MaxHealth - a.Damage" pkg/engine/effects.go` finds nothing
- [ ] `git grep -n -F "len(r.done) - " pkg/engine` finds nothing
- [ ] `git grep -n -F "len(r.lethal)-1" pkg/engine` finds nothing
- [ ] `git grep -n -E "Hand\) *[<>]=?" pkg/engine/effects.go pkg/engine/placement.go` finds one line, inside `discardXFits`

## Log
- 2026-12-02 lead-architect: written in wave D session 1 for directives #201 to #203 (one task, as #203 allows), status `ready` (harness: no test step, and no test changes, so no `test(T-0356)` commit). Dry-run results and blobs are under Inputs. #204 (`atPlace`, test code only) is the next task; then #188 and wave D's decision record. No waiting trigger has fired.
- 2026-12-02 kernel-engineer: implemented in commit `e4895ce5` (`layers.go` blob `754f470`, `effects.go` blob `596b598`, `placement.go` blob `baaee9f`, matching lead dry run), status `review`.
  - **Changed:** (1) `pkg/engine/layers.go`: added `CurrentHealth int` to `EffectiveState` with updated doc comment (`FR-LAY-002`) and populated `CurrentHealth: g.CurrentHealth(a)` in `effectiveState` (#201). (2) `pkg/engine/effects.go`: updated `resolution.at` doc comment; indexed `stepDealDamage` lethal count as `r.lethal[r.at]++` and `value`'s `ValueSourceDone` as `r.at - v.Back` (#202); added `(*Game).discardXFits(pid PlayerID, n int) bool` (`len(g.Players[pid].Hand) >= n`) and switched `stepDiscard` to `!g.discardXFits(pid, n)` (#203); updated `value` doc comment and changed `ValueSourceHealth`'s departed-source branch to read `k.CurrentHealth` from `g.LastKnownEffective(r.it.Source)` (#201). (3) `pkg/engine/placement.go`: updated `discardXShort` doc comment and switched its return to `!g.discardXFits(pl.controller, st.Amount.N)` (#203). No test files added or edited.
  - **Reused:** `Game.CurrentHealth` (`layers.go`), `Game.effectiveState` (`layers.go`, sole constructor of `EffectiveState` for `effects.go:stepRelocate` and `sweep.go:destroyAll`), `Game.LastKnownEffective` (`state.go`), `resolution.at` (`effects.go`, set in `runSteps` for stack and inline replacement resolutions), and `discardX` (`effects.go`). Searched `pkg/engine` for existing hand-size helpers (`costs.go:handCardsBesides` excludes the declared card for `CostDiscard`, so `discardXFits` is new).
  - **Verified:** `gofmt -l pkg/engine` -> empty (exit 0); `go tool task check` -> exit 0 (fmt-check, `go vet`, all Go tests, `cardtown lint --all` PASS); `go tool task sim-compare -- autoloop/m3-wave-d` -> `[PASS] starter and stress sims match autoloop/m3-wave-d byte for byte, exit codes included` (exit 0); `git grep -n -F "MaxHealth - a.Damage" pkg/engine/effects.go` -> exit 1 (no matches); `git grep -n -F "len(r.done) - " pkg/engine` -> exit 1 (no matches); `git grep -n -F "len(r.lethal)-1" pkg/engine` -> exit 1 (no matches); `git grep -n -E 'Hand\) *[<>]=?' pkg/engine/effects.go pkg/engine/placement.go` -> 1 match (`pkg/engine/effects.go:362:	return len(g.Players[pid].Hand) >= n`).
- 2026-12-02 lead-architect: approved in round 1 and merged into `autoloop/m3-wave-d` (merge ced070e2). Verified against the diff: only the three Allowed Files changed (plus this file), and their blobs (754f470, 596b598, baaee9f) are the lead dry run's. No test added, removed or edited. Re-ran in a review worktree of the task branch: `go tool task check` exit 0, `go tool task sim` exit 0 (Animus vs Path, P0 58.5%, P1 39.5%, draws 2.0%, no monitor violation), `go tool task sim-compare -- autoloop/m3-wave-d` `[PASS]`; the four greps as the task's Done When gives. Directives #201, #202 and #203 applied and archived. Next: #204 (`atPlace`), then #188 and wave D's decision record.

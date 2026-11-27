---
id: T-0329
title: "One `ready` beside `exhaust` is the one place an Exhausted asset becomes Readied, and the Ready Phase calls it (wave B harness, flash)"
kind: harness
tier: flash
wave: B (ahead of G4, the first wave B shape, T-0330)
status: done
branch: m3/autoloop-wave-b/T-0329-one-ready
depends_on: [T-0328]
claims: [func:engine.ready]
cards: []
requirements: []
---

## Goal
Readying has one home before a second caller arrives. Today the Ready Phase clears `a.Exhausted` inline ([turn.go:11](../../../../../pkg/engine/turn.go)), while its opposite, `exhaust` ([state.go:324-333](../../../../../pkg/engine/state.go)), is already "the one place a Readied asset becomes Exhausted". G4, the Regroup step (`FR-KWD-002n`, T-0330), is the next thing that readies an asset. If it cleared the flag itself, "an asset becomes Readied" would be written twice, and a later rule about readying would need both spots (D2.0). After this task, `(g *Game) ready(a *Asset) bool`, right after `exhaust` in `state.go`, readies an Exhausted asset and reports whether it changed anything. The Ready Phase calls it. Nothing else changes: no test changes and the sims are byte-identical.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-TRN-001` (line 322), its Ready Phase (`:325`); `FR-KWD-002n` Regroup N (`:654`: "Each asset it names changes from Exhausted to Readied. An asset that is already Readied may be chosen and stays Readied (`SVY-R57`)"); `SVY-R57` (`:18`); `FR-ZON-*` Readiness State (`:251`).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G4 (`:58`), wave B row (`:36`).
- Design note: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave B) and Boundaries (`:27`, "Regroup (`FR-KWD-002n`)").
- Rulings that apply: `SVY-R57` (readying a Readied asset does nothing), for the doc comment only. No behavior changes.
- The code, at `autoloop/m3-wave-b` 02ee5801:
  - `exhaust`, [state.go:324-333](../../../../../pkg/engine/state.go); the file's last declaration.
  - The Ready Phase loop, [turn.go:9-13](../../../../../pkg/engine/turn.go): `a.Exhausted = false` for each asset its controller is the active player.
  - `git grep -n "Exhausted = " -- pkg` (non-test files) finds three lines: `state.go:331` (`exhaust`), `turn.go:11` (this one) and `zones.go:238` (the entry state, `kw.DeploysExhausted`, which is not a ready and stays).
- **Expected output difference:** none. The Ready Phase ignores `ready`'s result, and readying already-Readied assets changed nothing before either, so `go tool task sim-compare -- autoloop/m3-wave-b` passes.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at 02ee5801: `gofmt -l pkg cmd` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`, 1726 tests before and after. A lead mutant (`ready` that never clears the flag) fails 35 tests, among them `TestCard_SpoilForestColossus_HealsAgainEachTimeItAttacks`. Resulting blobs (`git hash-object`): `state.go` 505540a, `turn.go` 21d97ac.

## Tests
No test is added, removed or edited. The existing Ready Phase tests pin the behavior and must pass unchanged: `TestFR_TRN_001_ReadyPhaseReadiesOnlyActivePlayer` (`pkg/engine/rules_test.go:206`), `TestFR_CAP_001_ReadyingAtTurnStartDoesNotFireTheExhaustTrigger` (`exhaust_hook_test.go:182`), `TestFR_TRN_001_GainedUnitReadiesInNewControllersReadyPhase` (`gain_control_test.go:144`) and the Scratch Company case in `rules_test.go:112`. `ready`'s result is first read by T-0330's step, whose tests pin it.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
1. **`pkg/engine/state.go`:** after the closing `}` of `exhaust` (the file's last line), add one blank line and then:
   ```go
   // ready is the one place an Exhausted asset becomes Readied, for any reason
   // (FR-TRN-001, FR-KWD-002n). Entering the battlefield Readied is not a ready.
   // Readying an asset that is already Readied changes nothing (SVY-R57). It
   // reports whether a changed.
   func (g *Game) ready(a *Asset) bool {
   	if !a.Exhausted {
   		return false
   	}
   	a.Exhausted = false
   	return true
   }
   ```
   The file still ends with one newline.
2. **`pkg/engine/turn.go`:** line 11, `			a.Exhausted = false` (three tabs), becomes `			g.ready(a)` (three tabs). Nothing else in the file changes.

Run `gofmt -w pkg/engine/state.go pkg/engine/turn.go`, then check both blobs against the Inputs with `git hash-object pkg/engine/state.go pkg/engine/turn.go`.

## Commits
1. `refactor(engine): one ready beside exhaust, which the Ready Phase calls (T-0329)` with Edits 1 and 2 (no double quotes and no `#` in the message). No test changes, so there is no `test(T-0329)` commit.

## Acceptance Cases (harness tasks only; written by the lead)
These are checks recorded in the Log, and the reviewer re-runs them. No new tests.
1. `go test -list . ./pkg/engine/...` gives the same test names before and after (1726), and `go test ./pkg/engine/...` passes.
2. `git grep -n "Exhausted = false" -- pkg/engine/state.go pkg/engine/turn.go pkg/engine/zones.go` finds exactly one line, in `state.go` (inside `ready`).
3. `git grep -n "g.ready(" -- pkg` finds exactly one line, in `turn.go`.
4. `git diff --stat autoloop/m3-wave-b HEAD` lists only `pkg/engine/state.go`, `pkg/engine/turn.go` and this task file.
5. `go tool task sim-compare -- autoloop/m3-wave-b` passes.
6. `go tool task check` passes.

## Allowed Files
- `pkg/engine/state.go` (Edit 1 only), `pkg/engine/turn.go` (Edit 2 only).
- No test file.

## Done When
- [x] Edits 1 and 2 are committed as `refactor(engine): … (T-0329)`
- [x] Cases 1-5 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-b` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-11-27 lead-architect (wave B run, session 4): Wrote the task. Board directives first: #194 and #195 are applied (T-0327, T-0328); #186 is `open: before the first wave B shape task`, which is T-0330 (G4, Regroup), queued in this commit. This harness task goes ahead of it so that T-0330 doesn't write readying a second time: `exhaust` already has one home, and the Ready Phase is today the only code that readies. Split from the shape under the D2 size rule: shape and helper together would touch six non-test files (`ability.go`, `effects.go`, `events.go`, `doc.go`, `state.go`, `turn.go`). Harness, tier flash: a pure move with no shape change. The lead dry-ran the edits (Inputs). T-0330 (the `OpReady` step, `EventReady`, #186 (1) and the first test of (2)) and T-0331 (*Armored Charge*, the rest of #186 (2)) are queued in this commit. No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2), #106, #120, #142, #183 (2): no card or shape of theirs here; #184: no `needsRework` row). `main` has no commits the run branch lacks. Status `ready` on `m3/autoloop-wave-b/T-0329-one-ready`, from `autoloop/m3-wave-b`.
- 2026-11-27 kernel-engineer: Implemented T-0329.
  - Search for reuse: verified no existing `ready` helper existed in `pkg/engine`. Checked all occurrences of `Exhausted = false`: in non-test engine code, only `turn.go:11` cleared it directly.
  - Changes: in `pkg/engine/state.go`, added `(g *Game) ready(a *Asset) bool` right after `exhaust`. In `pkg/engine/turn.go`, replaced inline `a.Exhausted = false` with `g.ready(a)`. Resulting blob hashes: `state.go` 505540a, `turn.go` 21d97ac (matching task Inputs).
  - Committed as `refactor(engine): one ready beside exhaust, which the Ready Phase calls (T-0329)` (commit `047aa0de`).
  - Acceptance Cases:
    1. `go test -list . ./pkg/engine/...`: 1726 tests before and after edits. `go test ./pkg/engine/...` passed.
    2. `git grep -n "Exhausted = false" -- pkg/engine/state.go pkg/engine/turn.go pkg/engine/zones.go`: found exactly one line, in `pkg/engine/state.go:343` inside `ready`.
    3. `git grep -n "g.ready(" -- pkg`: found exactly one line, in `pkg/engine/turn.go:11`.
    4. `git diff --stat autoloop/m3-wave-b HEAD`: only `pkg/engine/state.go`, `pkg/engine/turn.go`, and `.agents/tasks/m3/T-0329-one-ready.md`.
    5. `go tool task sim-compare -- autoloop/m3-wave-b`: `[PASS] starter and stress sims match autoloop/m3-wave-b byte for byte, exit codes included`.
    6. `go tool task check`: passed (gofmt, `go vet`, all tests, and `cardtown lint --all` passed cleanly).
  - Status moved to `review`.
- 2026-11-27 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as ee41c3e9, status `done`.
  - Scope: c00e229c and 26cc0934 change only this file (status, Done When boxes, Log). 047aa0de changes only `pkg/engine/state.go` and `pkg/engine/turn.go`, and its blobs are the lead's dry-run blobs (`state.go` 505540a, `turn.go` 21d97ac). No test file changes. `ready` sits right after `exhaust`, and no other readiness assignment changed (`zones.go:238`'s entry state stays).
  - Checks, re-run in a scratch worktree of the task branch: 1726 tests, as on the run branch; case 2's grep finds only `state.go:343`; case 3's finds only `turn.go:11`. The lead's dry-run mutant (`ready` that never clears the flag) failed 35 tests.
  - Gates: `go tool task check` exit 0; `go tool task sim` clean (P0 58.5% / P1 39.5% / draws 2.0%, unchanged); `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`. `sim-matrix` is not this harness task's gate (D5.5). Next on the board: T-0330 (`OpReady`, G4), the first wave B shape task, which applies #186 (1) and (2)'s first test; written in full against the code of the day before it leaves `queued`.

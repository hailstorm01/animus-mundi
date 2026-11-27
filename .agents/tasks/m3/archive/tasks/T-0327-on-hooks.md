---
id: T-0327
title: "One `onHooks` builds a printed ability that fires on two hooks, in place of `deploysOrAttacks` (directive #194; wave B harness, flash)"
kind: harness
tier: flash
wave: B (board directive #194, first in the wave; design note Deliverable 5a)
status: done
branch: m3/autoloop-wave-b/T-0327-on-hooks
depends_on: [T-0324]
claims: [func:cards.onHooks]
cards: []
requirements: []
---

## Goal
"One printed ability, two triggers that differ only in `Hook`" has one helper. Today `deploysOrAttacks` ([cards.go:24-33](../../../../../pkg/engine/cards/cards.go)) builds it for the deploy-or-attack pair only, and *Fungal Evangelist* ("When this unit deploys or is killed, Scratch 2.") still writes its `Effect` twice, on `HookDeploy` and `HookKilled`. After this task, `onHooks(t ability.Trigger, hooks ...ability.Hook) []ability.Trigger` in `cards.go` returns one copy of `t` per hook, in the order given. The three Colossi and *Fungal Evangelist* call it, `deploysOrAttacks` is gone (ADR 0007: no wrapper, no alias), and the design note no longer names it. The four definitions are unchanged in value, no test changes, and the sims are byte-identical.

## Inputs
- Board directive #194 (structural review 17, finding 1), approved by the user 2026-11-27, `open: before the next Deliverables task`; the user put it first in wave B, ahead of #195 and the first wave B shape task (#186). Design note `docs/architecture/m3-full-catalog.md` Deliverable 5a.
- The code, at `autoloop/m3-wave-b` 1889b6e2:
  - `deploysOrAttacks`, [cards.go:24-33](../../../../../pkg/engine/cards/cards.go), and its three callers: *Spoil Forest Colossus* [animus.go:703](../../../../../pkg/engine/cards/animus.go), *Ironclad Colossus* [path.go:590](../../../../../pkg/engine/cards/path.go), *Earthshaker Colossus* [soulless.go:161](../../../../../pkg/engine/cards/soulless.go). Each call closes on the line `		}),` (two tabs), the only such line in the three files.
  - *Fungal Evangelist*, [animus.go:420-446](../../../../../pkg/engine/cards/animus.go): two `Trigger` literals, `HookDeploy` then `HookKilled`, each with one `OpScratch` step, `Amount: ability.Value{N: 2}`.
  - The design note names `deploysOrAttacks` twice: line 73 (the #191 bullet) and line 77 (the #194 sentence).
- Structural review 17's probe found no other `Defs` entry with two triggers equal but for `Hook`.
- Not a `Hooks []Hook` field on `Trigger`: that changes the shape (directive #191's reason).
- The copies may share `t`'s `Effect` slices: definitions are read-only package values (#191; structural review 17 checked that `joinModes` starts from a nil `Effect`).
- Rulings that apply: none. No behavior changes.
- **Expected output difference:** none. `onHooks` keeps each card's hook order (deploy first), so the four `Defs` entries are equal in value to the old ones and `go tool task sim-compare -- autoloop/m3-wave-b` passes.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at 1889b6e2: `gofmt -l pkg cmd` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`, 1726 tests before and after. A throwaway test dumping the four `Defs` entries (JSON and `%#v`) printed the same bytes before and after. Resulting blobs (`git hash-object`): `cards.go` e8051f0, `animus.go` a6a6bb0, `path.go` 0f3bc64, `soulless.go` 42ba8ec, `m3-full-catalog.md` 91c6cba.

## Tests
No test is added, removed or edited. The existing card tests pin the behavior and must pass unchanged: every `TestCard_FungalEvangelist_*` (`pkg/engine/cards_animus_test.go`, deploy and death cases), `TestCard_SpoilForestColossus_*` (`cards_animus_test.go`), `TestCard_IroncladColossus_*` (`cards_path_test.go`) and `TestCard_EarthshakerColossus_*` (`cards_soulless_earthshaker_test.go`).

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
1. **`pkg/engine/cards/cards.go`:** replace the whole `deploysOrAttacks` declaration (its four comment lines and the function, lines 24-33) with:
   ```go
   // onHooks builds one printed ability that fires on more than one hook, such as
   // "Whenever this unit deploys or attacks" (HookDeploy, HookAttacks) or "When
   // this unit deploys or is killed" (HookDeploy, HookKilled). It returns one copy
   // of t per hook, in the order given, each with that Hook; t's own Hook is not
   // used. The copies share t's Effect slices, which is safe because definitions
   // are read-only package values.
   func onHooks(t ability.Trigger, hooks ...ability.Hook) []ability.Trigger {
   	triggers := make([]ability.Trigger, len(hooks))
   	for i, h := range hooks {
   		triggers[i] = t
   		triggers[i].Hook = h
   	}
   	return triggers
   }
   ```
   The blank lines before and after stay as they are.
2. **The three Colossi** (`animus.go` *Spoil Forest Colossus*, `path.go` *Ironclad Colossus*, `soulless.go` *Earthshaker Colossus*). In each, change two lines and nothing else:
   - `		Triggers: deploysOrAttacks(ability.Trigger{` becomes `		Triggers: onHooks(ability.Trigger{`;
   - its closing `		}),` becomes `		}, ability.HookDeploy, ability.HookAttacks),`.
3. ***Fungal Evangelist*** (`animus.go`). Replace its whole `Triggers: []ability.Trigger{ … },` value, both literals, so the entry reads, in full:
   ```go
   	"Fungal Evangelist": {
   		Text: []string{"When this unit deploys or is killed, Scratch 2."},
   		Triggers: onHooks(ability.Trigger{
   			Effect: ability.Effect{
   				Steps: []ability.Step{
   					{
   						Op:     ability.OpScratch,
   						Amount: ability.Value{N: 2},
   					},
   				},
   			},
   		}, ability.HookDeploy, ability.HookKilled),
   	},
   ```
4. **`docs/architecture/m3-full-catalog.md`** (two edits, nothing else):
   - line 73: ``   - #191: `deploysOrAttacks` builds the "Whenever this unit deploys or attacks" pair of triggers, for the three Colossi now and *Stardust Colossus* in wave F.`` becomes ``   - #191: one helper builds the "Whenever this unit deploys or attacks" pair of triggers, for the three Colossi now and *Stardust Colossus* in wave F. #194 widened it to `onHooks` (below).``
   - line 77: ``#194 replaces `deploysOrAttacks` with `onHooks`, which`` becomes ``#194 widens #191's helper into `onHooks`, which`` (the rest of the line unchanged).

Run `gofmt -w` on the four Go files, then check all five blobs against the Inputs.

## Commits
1. `refactor(engine): one onHooks builds a printed ability on several hooks, for directive 194 (T-0327)` with Edits 1-4 (no double quotes and no `#` in the message). No test changes, so there is no `test(T-0327)` commit.

## Acceptance Cases (harness tasks only; written by the lead)
These are checks recorded in the Log, and the reviewer re-runs them. No new tests.
1. `go test -list . ./pkg/engine/...` gives the same test names before and after (1726), and `go test ./pkg/engine/...` passes.
2. `git grep -n deploysOrAttacks -- pkg docs/architecture` finds nothing (exit 1).
3. `git grep -n onHooks -- pkg` finds exactly six lines: in `cards.go`, the doc comment's first line and the `func onHooks(` line; two `Triggers: onHooks(` lines in `animus.go`; one in each of `path.go` and `soulless.go`.
4. `git grep -c ability.HookDeploy -- pkg/engine/cards/animus.go pkg/engine/cards/path.go pkg/engine/cards/soulless.go` and the same for `ability.HookAttacks` each show one more line per file than `git grep -c ability.HookDeploy autoloop/m3-wave-b -- <the same files>` (HookDeploy 4, 4, 3 before; HookAttacks 2, 2, 2 before), and `ability.HookKilled` shows the same counts as on `autoloop/m3-wave-b` (`animus.go` 7, `path.go` 1).
5. `git diff --stat autoloop/m3-wave-b HEAD` lists only the five files under Allowed Files and this task file.
6. `go tool task sim-compare -- autoloop/m3-wave-b` passes.
7. `go tool task check` passes.

## Allowed Files
- `pkg/engine/cards/cards.go`, `pkg/engine/cards/animus.go`, `pkg/engine/cards/path.go`, `pkg/engine/cards/soulless.go`.
- `docs/architecture/m3-full-catalog.md` (Edit 4 only; ADR 0007 has the rename update its mention).
- No test file.

## Done When
- [x] Edits 1-4 are committed as `refactor(engine): … (T-0327)`
- [x] Cases 1-6 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-b` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-11-27 lead-architect: Wrote the task from board directive #194, the first of wave B's work (the user put #194, then #195, ahead of the first wave B shape task). Harness, tier flash: a pure move inside `pkg/engine/cards`, one helper widened and renamed, four definitions, and the design note's two mentions, with no shape change. The lead dry-ran the edits (Inputs). Status `ready` on `m3/autoloop-wave-b/T-0327-on-hooks`, from `autoloop/m3-wave-b`. #195 follows, as its own task.
- 2026-11-27 kernel-engineer: Implemented directive #194 per Edits 1-4.
  - Replaced `deploysOrAttacks` in `pkg/engine/cards/cards.go` with `onHooks(t ability.Trigger, hooks ...ability.Hook) []ability.Trigger`.
  - Updated *Spoil Forest Colossus* (`animus.go`), *Ironclad Colossus* (`path.go`), and *Earthshaker Colossus* (`soulless.go`) to call `onHooks` with `HookDeploy, HookAttacks`.
  - Replaced duplicate trigger literals in *Fungal Evangelist* (`animus.go`) with `onHooks(..., HookDeploy, HookKilled)`.
  - Updated mentions in `docs/architecture/m3-full-catalog.md` (lines 73 and 77).
  - All blob hashes match the lead dry-run blobs (`cards.go` e8051f0, `animus.go` a6a6bb0, `path.go` 0f3bc64, `soulless.go` 42ba8ec, `m3-full-catalog.md` 91c6cba).
  - Verification & Acceptance Cases:
    - Case 1: `go test ./pkg/engine/...` passed (1726 tests).
    - Case 2: `git grep -n deploysOrAttacks -- pkg docs/architecture` returned exit code 1 (nothing found).
    - Case 3: `git grep -n onHooks -- pkg` returned exactly 6 lines (2 in `cards.go`, 2 in `animus.go`, 1 in `path.go`, 1 in `soulless.go`).
    - Case 4: Hook counts: `HookDeploy` 5, 5, 4 (one more each); `HookAttacks` 3, 3, 3 (one more each); `HookKilled` 7, 1 (unchanged).
    - Case 5: `git diff --stat autoloop/m3-wave-b HEAD` lists only the 5 allowed files and the task file.
    - Case 6: `go tool task sim-compare -- autoloop/m3-wave-b` passed (`[PASS] starter and stress sims match autoloop/m3-wave-b byte for byte, exit codes included`).
    - Case 7: `go tool task check` passed cleanly (fmt, vet, tests across all packages, linters: FRD, traceability, card sheets, syntax, fences).
  - Committed as `eb87e01f`. Status `review`.
- 2026-11-27 lead-architect: Review: **approved**, merged into `autoloop/m3-wave-b` as 36fa256c, status `done`. Directive #194 is `applied`.
  - Scope: 1c248043 and 51531bf8 change only this file. eb87e01f changes only the five files under Allowed Files, and its blobs are the lead's dry-run blobs (`cards.go` e8051f0, `animus.go` a6a6bb0, `path.go` 0f3bc64, `soulless.go` 42ba8ec, `m3-full-catalog.md` 91c6cba). No test file changes. `onHooks` copies `t` and sets only `Hook`, so it adds no shape, and `deploysOrAttacks` is gone with no alias or wrapper.
  - Checks, re-run in a scratch worktree of the task branch: `go test -list . ./pkg/engine/...` gives 1726 tests, as on the run branch; case 2's grep exits 1; case 3 finds the six lines; case 4's counts are HookDeploy 5, 5, 4, HookAttacks 3, 3, 3 and HookKilled 7, 1. The four `Defs` entries are equal in value to the old ones (the dry run's JSON and `%#v` dump, same blobs). A lead mutant (`onHooks` returning only its first trigger) fails ten tests, the attack tests of all three Colossi and both *Fungal Evangelist* death tests, among them `TestCard_FungalEvangelist_DeathScratchesTwoOnItsControllersTurn` and `TestCard_EarthshakerColossus_AttackDealsTwoToTheChosenAsset`.
  - Gates: `go tool task check` exit 0; `go tool task sim` clean (P0 58.5% / P1 39.5% / draws 2.0%, unchanged); `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`. `sim-matrix` is not this harness task's gate (D5.5). Next on the board: #195 (`deployPaid` with a zone).

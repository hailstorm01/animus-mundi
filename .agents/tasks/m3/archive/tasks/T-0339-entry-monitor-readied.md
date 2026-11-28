---
id: T-0339
title: "Entry-state monitor: a unit readied before the state settles still entered Exhausted (wave B harness, flash)"
kind: harness
tier: flash
wave: B (ahead of T-0340, All-Out War)
status: done
branch: m3/autoloop-wave-b/T-0339-entry-monitor-readied
depends_on: []
claims: [harness:pkg/sim entry-state monitor readiness check (skipped when an EventReady on the entered asset follows its entry before the next settled snapshot)]
cards: []
requirements: [FR-ZON-005, FR-KWD-002l, FR-SET-004, FR-KWD-002n]
---

## Goal
The sim's entry-state monitor (`pkg/sim/monitor_entry.go`) checks a deployed or scratched asset's readiness at the next settled snapshot, not at its entry event. When the same resolution readies it first, the monitor reports a violation that isn't one. *All-Out War* (T-0340) does this: "Scratch X. Regroup all Scratch Company units in your Reserves." The Scratch Companies enter Exhausted (`FR-ZON-005`) and its Regroup readies them (`FR-KWD-002n`) before the state settles.

After this task, a pending check also records whether an `EventReady` after its event targeted its asset (`pendingCheck.readied`, set where `targeted` is) and passes it to `run`. `watchEntry` then skips only the readiness part: the scratch's `Exhausted` criterion, and a deploy's `Exhausted` check against `DeploysExhausted` with its `FR-KWD-002l` / `FR-SET-004` count. Zone, controller, face-down and Armor are checked as before. Another event that targets the asset (a heal, a damage) still leaves the readiness part on, and so does an `EventReady` on another asset.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): `FR-ZON-005` (a Scratch Company enters Exhausted), `FR-KWD-002l` (Deploys Exhausted), `FR-SET-004` (a deployed asset enters Readied), `FR-KWD-002n` (Regroup readies an Exhausted asset).
- The engine logs one `EventReady` (`"ready"`, `pkg/engine/events.go:285`) with `Target` set to the asset each time a step readies an Exhausted asset (`pkg/engine/effects.go:212`), and none for an asset already Readied. The monitor sees only events and settled snapshots (ADR 0005), so that event is the only sign of a ready.
- The code, at `autoloop/m3-wave-b` 25ee9102:
  - `pendingCheck`, `pkg/sim/monitor.go:73-79`; its `targeted` flag is set in `Event` at `monitor.go:140-144` and passed to `run` in `Settled` at `monitor.go:184`.
  - `watchEntry`, `pkg/sim/monitor_entry.go` (the whole file, 44 lines).
  - The two other pending checks, `pkg/sim/monitor_resources.go:76` (`checkGenerate`) and `:102` (`checkConvert`), which ignore the flag.
  - `TestMonitor_Case1_EntryState`, `pkg/sim/monitor_test.go:185-229`, with the `feed`, `snapAsset`, `baseSnap`, `wantClean`, `wantViolation` and `wantCounts` helpers above it (lines 58-139). The monitor's test pool has `Vanilla` and `Slowpoke` (Deploys Exhausted), `monitor_test.go:29-43`.
- **Why now:** session 13's probe of T-0338's shape with *All-Out War*'s definition (T-0338's Log) failed `go tool task check` in `pkg/sim` and `pkg/eventlog`. The lead re-ran it in this session: without this fix, `go test ./pkg/sim ./pkg/eventlog` fails with `ProgressPolicy, stress decks: rule monitor entry-state (…) broke in game 4, seed 4, at event 530: Scratch Company 138 entered as zone Reserves, controller 0, face-down true, Exhausted false; want Reserves, controller 0, face-down, Exhausted`. With it, `go tool task check` and `go tool task sim-matrix` exit 0 (the probe card since reverted; it is T-0340's).
- **Expected output difference:** none. No card definition on the run branch readies an asset in the resolution that deployed or scratched it, and the coverage counts change only for such an asset, so `go tool task sim-compare -- autoloop/m3-wave-b` passes.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at 25ee9102: `gofmt -l pkg/sim` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`. `go test -list . ./pkg/sim` gives 63 tests before, 64 after. The new test fails against the old monitor (two of its cases) and passes against the new one. Three lead mutants each fail it: `readied` set by any event that targets the asset (the heal case), the scratch check always failing when readied, and the whole scratch check skipped when readied. Resulting blobs (`git hash-object`): `monitor.go` 2d5090ab, `monitor_entry.go` 469db0c7, `monitor_resources.go` 5c9e1d3e, `monitor_test.go` bd790305.

## Tests
One new test, `TestMonitor_EntryStateReadiedBeforeItSettles`, in `pkg/sim/monitor_test.go`, right after `TestMonitor_Case1_EntryState` (Acceptance Case 1). No existing test is edited. Every existing `pkg/sim` and `pkg/eventlog` test passes unchanged.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
1. **`pkg/sim/monitor_test.go`** (the `test(T-0339)` commit): after the closing `}` of `TestMonitor_Case1_EntryState` (line 229, right after `wantCounts(t, "Plated", f.m, "entry-state", "FR-KWD-002k")`), add one blank line and then:
   ```go
   // T-0339: an effect that readies an asset after its entry event, before the
   // state settles (FR-KWD-002n), voids only the entry check's readiness part.
   func TestMonitor_EntryStateReadiedBeforeItSettles(t *testing.T) {
   	// entryFeed sends entry, then later, then a settled snapshot holding a.
   	entryFeed := func(entry engine.Event, later []engine.Event, a engine.AssetSnap) (*feed, int) {
   		f := newFeed()
   		f.settle(baseSnap(0, 0))
   		seq := f.event(entry)
   		for _, e := range later {
   			f.event(e)
   		}
   		f.settle(baseSnap(0, 0, a))
   		return f, seq
   	}
   	scratch := engine.Event{Kind: "scratch", Player: 0, Source: 30}
   	readied := snapAsset(30, "Vanilla", 0, zRes)
   	readied.FaceDown = true
   	faceUp := snapAsset(30, "Vanilla", 0, zRes)
   	ready30 := engine.Event{Kind: "ready", Player: -1, Target: 30}

   	f, _ := entryFeed(scratch, []engine.Event{ready30}, readied)
   	wantClean(t, "Scratch Company readied by an effect", f.m)
   	wantCounts(t, "Scratch Company readied by an effect", f.m, "entry-state", "FR-ZON-005")

   	f, seq := entryFeed(scratch, nil, readied)
   	wantViolation(t, "Scratch Company readied with no ready event", f.m, "entry-state", entryRules, seq)
   	f, seq = entryFeed(scratch, []engine.Event{{Kind: "heal", Player: -1, Target: 30}}, readied)
   	wantViolation(t, "Scratch Company readied after a heal event", f.m, "entry-state", entryRules, seq)
   	f, seq = entryFeed(scratch, []engine.Event{{Kind: "ready", Player: -1, Target: 31}}, readied)
   	wantViolation(t, "Scratch Company readied after another asset's ready event", f.m, "entry-state", entryRules, seq)
   	f, seq = entryFeed(scratch, []engine.Event{ready30}, faceUp)
   	wantViolation(t, "face-up Scratch Company readied by an effect", f.m, "entry-state", entryRules, seq)

   	slowpoke := snapAsset(30, "Slowpoke", 0, zMT)
   	f, _ = entryFeed(engine.Event{Kind: "deploy", Player: 0, Card: "Slowpoke", Source: 30, Zone: zMT}, []engine.Event{ready30}, slowpoke)
   	wantClean(t, "Deploys Exhausted unit readied by an effect", f.m)
   }
   ```
   The blank lines inside the function are empty lines (no tabs). The file still ends with one newline.
2. **`pkg/sim/monitor.go`:**
   - Lines 76-78, the `asset`, `targeted` and `run` fields of `pendingCheck`, become these four lines (one tab each; `gofmt` aligns them):
     ```go
     	asset    int  // the asset whose Target events set targeted and readied
     	targeted bool // an event after seq had asset as its Target
     	readied  bool // an EventReady after seq had asset as its Target
     	run      func(after engine.Snapshot, targeted, readied bool)
     ```
   - In `Event`, after line 142, `			p.targeted = true` (three tabs), add `			p.readied = p.readied || e.Kind == engine.EventReady` (three tabs).
   - In `Settled`, line 184, `		p.run(s, p.targeted)` (two tabs) becomes `		p.run(s, p.targeted, p.readied)`.
3. **`pkg/sim/monitor_resources.go`:** on lines 76 and 102, `run: func(after engine.Snapshot, _ bool) {` becomes `run: func(after engine.Snapshot, _, _ bool) {`. Nothing else changes.
4. **`pkg/sim/monitor_entry.go`:** replace the whole file with:
   ```go
   package sim

   import "animus-mundi/pkg/engine"

   // watchEntry queues the entry-state check for a deploy or scratch event. Its
   // readiness part is skipped when an EventReady on the asset follows the entry
   // before the state settles: an effect readied it (FR-KWD-002n), so its entry
   // state can't be read from the snapshot.
   func (m *Monitors) watchEntry(e engine.Event) {
   	const mon = monEntry
   	m.pending = append(m.pending, pendingCheck{seq: e.Seq, asset: e.Source, run: func(after engine.Snapshot, targeted, readied bool) {
   		a := find(after, e.Source)
   		if a == nil {
   			return // left the battlefield before the state settled: skip
   		}
   		if e.Kind == engine.EventScratch {
   			m.count(mon, "FR-ZON-005")
   			if a.Zone != engine.ZoneReserves.String() || a.Controller != e.Player || !a.FaceDown || (!a.Exhausted && !readied) {
   				m.fail(mon, e.Seq, "Scratch Company %d entered as zone %s, controller %d, face-down %t, Exhausted %t; want Reserves, controller %d, face-down, Exhausted",
   					a.ID, a.Zone, a.Controller, a.FaceDown, a.Exhausted, e.Player)
   			}
   			return
   		}
   		c := m.card(*a)
   		if c == nil {
   			m.fail(mon, e.Seq, "%s is not in its owner's decklist", a.Card)
   			return
   		}
   		if a.FaceDown || a.Zone != e.Zone {
   			m.fail(mon, e.Seq, "%s#%d entered face-down %t in %s, want face-up in %s", a.Card, a.ID, a.FaceDown, a.Zone, e.Zone)
   		}
   		if !readied {
   			if c.Keywords.DeploysExhausted {
   				m.count(mon, "FR-KWD-002l")
   			} else {
   				m.count(mon, "FR-SET-004")
   			}
   			if a.Exhausted != c.Keywords.DeploysExhausted {
   				m.fail(mon, e.Seq, "%s#%d entered with Exhausted %t, want %t", a.Card, a.ID, a.Exhausted, c.Keywords.DeploysExhausted)
   			}
   		}
   		if n := c.Keywords.Armor; n > 0 && !targeted {
   			m.count(mon, "FR-KWD-002k")
   			if a.Armor != n {
   				m.fail(mon, e.Seq, "%s#%d entered with Armor %d, want its printed Armor %d", a.Card, a.ID, a.Armor, n)
   			}
   		}
   	}})
   }
   ```

Run `gofmt -w pkg/sim/monitor.go pkg/sim/monitor_entry.go pkg/sim/monitor_resources.go pkg/sim/monitor_test.go`, then check the four blobs against the Inputs with `git hash-object pkg/sim/monitor.go pkg/sim/monitor_entry.go pkg/sim/monitor_resources.go pkg/sim/monitor_test.go`.

## Commits
1. `test(T-0339): entry-state monitor test for an asset readied before the state settles` with Edit 1 only. Before committing, run `go test ./pkg/sim -run TestMonitor_EntryStateReadiedBeforeItSettles` and record in the Log that it fails (the two `wantClean` cases).
2. `fix(sim): the entry-state monitor skips readiness for an asset an effect readied before the state settled (T-0339)` with Edits 2 to 4 (no double quotes and no `#` in either message).

## Acceptance Cases (harness tasks only; written by the lead)
Case 1 is the test in Edit 1. The rest are checks recorded in the Log, and the reviewer re-runs them.
1. `TestMonitor_EntryStateReadiedBeforeItSettles`, after asset 30's entry event and before the next settled snapshot:
   - a scratch, then an `EventReady` on 30, settling a face-down Readied Scratch Company in Reserves: no violation, and `FR-ZON-005` is counted;
   - the same with no `EventReady`: a violation at the scratch's Seq;
   - the same with a heal event on 30 instead: a violation;
   - the same with an `EventReady` on another asset (31) instead: a violation;
   - a scratch, then an `EventReady` on 30, settling it face-up: a violation;
   - a *Slowpoke* (Deploys Exhausted) deploy, then an `EventReady` on 30, settling it Readied in the Main Theater: no violation.
   It fails at the `test(T-0339)` commit and passes after the `fix(sim)` commit.
2. `go test -list . ./pkg/sim` lists 64 tests (63 before), and `go test ./pkg/sim ./pkg/eventlog` passes.
3. `git diff --stat autoloop/m3-wave-b HEAD` lists only the four `pkg/sim` files of the Edits and this task file.
4. `go tool task sim-compare -- autoloop/m3-wave-b` passes.
5. `go tool task check` passes.

## Allowed Files
- `pkg/sim/monitor.go` (Edit 2), `pkg/sim/monitor_entry.go` (Edit 4), `pkg/sim/monitor_resources.go` (Edit 3).
- Test file: `pkg/sim/monitor_test.go` (Edit 1 only).

## Done When
- [x] Edit 1 is committed as `test(T-0339): …`, and the new test failed there
- [x] Edits 2 to 4 are committed as `fix(sim): … (T-0339)`, and the four blobs match the Inputs
- [x] Cases 1-5 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim` passes
- [x] `go tool task sim-compare -- autoloop/m3-wave-b` passes (starter and stress sims byte-identical to the run branch)
- [x] `go tool task sim-matrix` passes

## Log
- 2026-11-28 lead-architect (wave B run, session 13): Queued with T-0338 (D2.4), from the lead probe in T-0338's Log. It goes before T-0340 (*All-Out War*), the first card that readies a Scratch Company in the resolution that deployed it.
- 2026-11-28 lead-architect (wave B run, session 14): Wrote the task in full against the run branch at 25ee9102. Board directives first: none is `open: before` this task (#186 (3) is T-0340's, and #181, #182, #185, #187, #188 and #189 block later waves' tasks). No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2), #106, #142, #183 (2): no card or shape of theirs here; #184: no `needsRework` row). `main` has no commits the run branch lacks. Harness, tier flash: test and monitor code in `pkg/sim` only, with every line given. The lead dry-ran the edits and re-ran the *All-Out War* probe with and without them (Inputs). A note on the design: the readiness skip reads only `EventReady`, because a heal or damage event targeting the asset doesn't ready it, and the Armor part keeps its wider `targeted` skip. Status `ready` on `m3/autoloop-wave-b/T-0339-entry-monitor-readied`, from `autoloop/m3-wave-b`.
- 2026-11-28 kernel-engineer (wave B run, session 14): Implemented T-0339 on `m3/autoloop-wave-b/T-0339-entry-monitor-readied`.
  - Moved status to in-progress (`2c8ffaaa`).
  - Applied Edit 1 to `pkg/sim/monitor_test.go` (`TestMonitor_EntryStateReadiedBeforeItSettles`). Ran `go test ./pkg/sim -run TestMonitor_EntryStateReadiedBeforeItSettles` and confirmed it failed on the two `wantClean` assertions (Scratch Company and Slowpoke readied before settled).
  - Committed Edit 1 as `test(T-0339): entry-state monitor test for an asset readied before the state settles` (`5c734b44`).
  - Applied Edits 2-4:
    - `pkg/sim/monitor.go`: added `readied` bool field to `pendingCheck`, updated on `engine.EventReady` targeting the asset in `Event`, passed to `p.run` in `Settled`.
    - `pkg/sim/monitor_resources.go`: updated `pendingCheck.run` signatures in `checkGenerate` and `checkConvert` to accept `_, _ bool`.
    - `pkg/sim/monitor_entry.go`: updated `watchEntry` to skip readiness checks (for scratch and deploy) when `readied` is true.
  - Ran `gofmt -w pkg/sim/monitor.go pkg/sim/monitor_entry.go pkg/sim/monitor_resources.go pkg/sim/monitor_test.go`.
  - Verified blob hashes against Inputs with `git hash-object`:
    - `monitor.go`: `2d5090ab0c4dd34f6b662b99192ff8d7ce4c4568`
    - `monitor_entry.go`: `469db0c7050fb27c3376c4eb80589e1da2399f7f`
    - `monitor_resources.go`: `5c9e1d3ec83ec6c8deb72913ad0a8ebe66ddc09e`
    - `monitor_test.go`: `bd790305ddbfc6974a3c34027f92119a438615dc`
  - Ran `go test ./pkg/sim -run TestMonitor_EntryStateReadiedBeforeItSettles`: PASS.
  - Committed Edits 2-4 as `fix(sim): the entry-state monitor skips readiness for an asset an effect readied before the state settled (T-0339)` (`2b1de93b`).
  - Verified Acceptance Cases:
    - Case 1: `TestMonitor_EntryStateReadiedBeforeItSettles` passed.
    - Case 2: `go test -list . ./pkg/sim` lists 64 tests; `go test ./pkg/sim ./pkg/eventlog` passed (109.4s / 10.4s).
    - Case 3: `git diff --stat autoloop/m3-wave-b HEAD` lists only the four `pkg/sim` files and the task file.
    - Case 4: `go tool task sim-compare -- autoloop/m3-wave-b` [PASS] starter and stress sims match byte for byte.
    - Case 5: `go tool task check` passed (fmt-check, vet, test, build, lint --all).
  - Also verified `go tool task sim` and `go tool task sim-matrix` pass exit 0 with all invariants holding across 24 starter and 24 stress runs.
  - Status set to `review`.
- 2026-11-28 lead-architect (wave B run, session 14): Reviewed `git diff autoloop/m3-wave-b...m3/autoloop-wave-b/T-0339-entry-monitor-readied` in a scratch worktree. Scope: only the four `pkg/sim` files of the Edits and this task file; the `test(T-0339)` commit (5c734b44) holds only Edit 1, and `monitor_test.go` doesn't change after it. All four blobs match the lead's dry run (2d5090ab, 469db0c7, 5c9e1d3e, bd790305). With the three non-test files reset to the run branch, `go test ./pkg/sim -run TestMonitor_EntryStateReadiedBeforeItSettles` fails; with the fix it passes. Fences: no card name, no engine change. Re-ran the gates: `go tool task check` exit 0, `go tool task sim` exit 0 (P0 58.5% / P1 39.5% / draws 2.0%, unchanged), `go tool task sim-compare -- autoloop/m3-wave-b` `[PASS]`, `go tool task sim-matrix` exit 0. Approved and merged into `autoloop/m3-wave-b` (a0eb7e7e). `agy` conversation `a090413f-536f-458c-a4c0-5e68616f5b9e`, no `denied_actions`, no resume. Next: T-0340 (*All-Out War*), queued, to be written in full against the code of the day.

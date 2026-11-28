---
id: T-0339
title: "Entry-state monitor: a unit readied before the state settles still entered Exhausted (wave B harness, flash)"
kind: harness
tier: flash
wave: B
status: queued
branch: m3/autoloop-wave-b/T-0339-entry-monitor-readied
depends_on: []
claims: [harness:pkg/sim entry-state monitor readiness check (skipped when an EventReady on the entered asset follows its entry before the next settled snapshot)]
cards: []
requirements: [FR-ZON-005, FR-KWD-002l, FR-SET-004, FR-KWD-002n]
---

## Goal
The sim's entry-state monitor (`pkg/sim/monitor_entry.go`) checks a deployed or scratched asset's readiness at the next settled snapshot, not at its entry event. When the same resolution readies it first, the monitor reports a violation that isn't one. *All-Out War* (T-0340) does this: "Scratch X. Regroup all Scratch Company units in your Reserves." The Scratch Companies enter Exhausted (`FR-ZON-005`) and its Regroup readies them (`FR-KWD-002n`) before the state settles. A lead probe of T-0338's shape with *All-Out War*'s definition (T-0338's Log) failed `go tool task check` in `pkg/sim` and `pkg/eventlog` with `Scratch Company 114 entered as zone Reserves, controller 0, face-down true, Exhausted false; want Reserves, controller 0, face-down, Exhausted`.

The fix skips only the readiness part of the check, and only when an `EventReady` targeting the entered asset follows its entry event before the snapshot, as the Armor part is skipped today when any event targets the asset (`targeted`). Zone, controller and face-down are still checked.

Covers (written in full, Acceptance Cases included, before it leaves `queued`):
- `pendingCheck` (`pkg/sim/monitor.go:73-79`) records whether an `EventReady` after the check's event targeted its asset, set where `targeted` is (`monitor.go:140-144`), and passes it to `run`.
- `watchEntry` (`monitor_entry.go`) skips the scratch's `Exhausted` check, and a deploy's `Exhausted` check against `DeploysExhausted`, when that flag is set.
- `monitor_resources.go`'s two pending checks follow the `run` signature, ignoring the flag.
- Acceptance Cases in `pkg/sim/monitor_test.go`, beside `TestMonitor_Case1_EntryState` (line 185): a scratch followed by an `EventReady` on it passes; a scratch readied with no `EventReady` logged still fails; a scratch followed by another event targeting it (a damage event) that ends Readied still fails; a Deploys Exhausted unit readied by a logged `EventReady` passes.
- Gates: `go tool task check`, `go tool task sim`, `go tool task sim-compare -- autoloop/m3-wave-b` (no definition readies a unit it just deployed, so every log is byte-identical), `go tool task sim-matrix`.

## Log
- 2026-11-28 lead-architect (wave B run, session 13): Queued with T-0338 (D2.4), from the lead probe in T-0338's Log. It goes before T-0340 (*All-Out War*), the first card that readies a Scratch Company in the resolution that deployed it.

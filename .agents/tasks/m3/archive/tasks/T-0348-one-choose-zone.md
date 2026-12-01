---
id: T-0348
title: "One `chooseZone` asks a choice between battlefield zones, and the free deploy calls it (wave C harness, flash)"
kind: harness
tier: flash
wave: C (ahead of G14, the chosen move destination, T-0349)
status: done
branch: m3/autoloop-wave-c/T-0348-one-choose-zone
depends_on: []
claims: [func:engine.chooseZone]
cards: []
requirements: []
---

## Goal
A choice between Reserves and the Main Theater has one home before a second caller arrives. Today the free deploy builds its `DecideZone` inline ([freedeploy.go:29-36](../../../../../pkg/engine/freedeploy.go)): two options in listed order, Reserves first, so the fallback's first listed option takes Reserves (`SVY-R43`), and a pick of index 1 takes the second zone. G14 (T-0349, `SVY-R62`: *Sandstorm Lightbringer*'s *"Move chosen allied unit to the Main Theater or Reserves"*, chosen on placement, a timeout takes Reserves) is the next thing that asks for a zone. If it built the same decision itself, "a player chooses a battlefield zone" would be written twice (D2.0). After this task, `(g *Game) chooseZone(p PlayerID, prompt string, zones []Zone) Zone`, right after `battlefieldZone` in `zones.go`, takes a single zone unasked, else asks a `DecideZone` over the zones in listed order and returns the picked one. `stepDeployFree` calls it. Nothing else changes: no test changes and the sims are byte-identical.

## Inputs
- FRD 01 (`docs/frd/01_Game_Rules_FRD.md`): line 460 (`FR-MOD-001` §6, *Destination Zone (`SVY-R62`)*: a choice between Reserves and the Main Theater takes Reserves); `SVY-R43` (a free deploy's zone, Reserves on a timeout); line 431 (`SVY-R62`, for T-0349).
- Survey: `docs/design/survey/m3_full_catalog_ability_survey.md` §3 G14 (line 68).
- Design note: `docs/architecture/m3-full-catalog.md` Deliverable 5 (wave C).
- The code, at `autoloop/m3-wave-c` f0dcb85f:
  - `stepDeployFree`, [freedeploy.go:13-48](../../../../../pkg/engine/freedeploy.go): lines 29-36 build and ask the decision; lines 16-20 are its doc comment.
  - `battlefieldZone`, [zones.go:286-296](../../../../../pkg/engine/zones.go), followed by `remove`.
  - `DecideZone`'s comment, [choice.go:22](../../../../../pkg/engine/choice.go).
  - `choose` ([choice.go:122-155](../../../../../pkg/engine/choice.go)) never returns an empty answer for a satisfiable `DecideZone`: the fallback takes the first listed option.
  - `git grep -n "DecideZone" -- pkg/engine` (non-test files) finds `choice.go` (its declaration and the `fallbackPicks` case), `doc.go:39` (its mention, which stays) and `freedeploy.go:31`, the only decision of that kind.
- **Expected output difference:** none. The options, their labels, their order, the prompt and the fast path for one zone are as before, so `go tool task sim-compare -- autoloop/m3-wave-c` passes.
- The lead dry-ran these exact edits in a throwaway worktree of the run branch at f0dcb85f: `gofmt -l pkg cmd` clean, `go tool task check` exit 0, `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`, 1861 tests before and after. A lead mutant (`chooseZone` taking the other zone than the one picked) fails 5 tests: `TestCard_MutationSwell_Timeout`, `TestCard_ReaversRush_GuerrillasZoneTimeoutEntersReserves`, `TestCard_ReaversRush_GuerrillasMainTheaterFiresDeployTrigger`, `TestFR_TRN_003a_DeployFreeAsksZoneWhenBothPrinted` and `TestFR_MOD_001_DeployFreeZoneTimeoutEntersReserves`. Resulting blobs (`git hash-object`): `zones.go` 91296f2, `freedeploy.go` 36799a2, `choice.go` a27ed93.

## Tests
No test is added, removed or edited. The existing free-deploy zone tests pin the behavior and must pass unchanged: the five above, and the one-zone and explicit-zone cases that ask no `DecideZone` (`TestCard_ReaversRush_DeploysChosenUnitCardForFree`, `TestCard_AllshansBattleTrance_DeploysToTheMainTheater`). `chooseZone`'s second caller is T-0349, whose tests pin it there.

## Edits (lead decisions; copy exactly, tabs as in the surrounding code)
1. **`pkg/engine/zones.go`:** after the closing `}` of `battlefieldZone` (line 296) and its following blank line, before `func remove[T comparable]`, add:
   ```go
   // chooseZone is the one place a player chooses a battlefield zone: p picks one
   // of zones, in the order listed, as a DecideZone. A single zone is taken
   // unasked, and a timeout or an invalid answer takes the first listed, so a
   // caller lists Reserves first when a timeout takes Reserves (SVY-R43). zones
   // must not be empty.
   func (g *Game) chooseZone(p PlayerID, prompt string, zones []Zone) Zone {
   	if len(zones) == 1 {
   		return zones[0]
   	}
   	d := Decision{Player: p, Kind: DecideZone, Prompt: prompt, Min: 1, Max: 1}
   	for _, z := range zones {
   		d.Options = append(d.Options, Option{Label: z.String()})
   	}
   	if picks := g.choose(d); len(picks) > 0 {
   		return zones[picks[0]]
   	}
   	return zones[0]
   }
   ```
   followed by one blank line, so `func remove` keeps a blank line above it.
2. **`pkg/engine/freedeploy.go`:**
   - Lines 29-36 (from `		zone := zones[0]` through the `		}` that closes `if len(zones) == 2 {`) become the one line `		zone := g.chooseZone(r.it.Controller, "Choose the zone to deploy "+c.Name+" into", zones)` (two tabs). `g.takeCard(inst)` follows it directly.
   - In the doc comment, lines 18-19 become these two lines (lines 17 and 20 are unchanged):
     ```go
     // both printed the controller chooses (chooseZone), Reserves listed first, and
     // a timeout takes Reserves (SVY-R43). A card printing neither is skipped. It enters
     ```
3. **`pkg/engine/choice.go`:** line 22's comment becomes `// choose a battlefield zone through chooseZone, such as the zone a free-deployed card enters (FR-TRN-003a 1): fallback takes the first listed, which each caller lists as Reserves (SVY-R43)`, with the alignment before `//` unchanged.

Run `gofmt -w pkg/engine/zones.go pkg/engine/freedeploy.go pkg/engine/choice.go`, then check the three blobs against the Inputs with `git hash-object pkg/engine/zones.go pkg/engine/freedeploy.go pkg/engine/choice.go`.

## Commits
1. `refactor(engine): one chooseZone asks a battlefield zone, and the free deploy calls it (T-0348)` with Edits 1 to 3 (no double quotes and no `#` in the message). No test changes, so there is no `test(T-0348)` commit.

## Acceptance Cases (harness tasks only; written by the lead)
These are checks recorded in the Log, and the reviewer re-runs them. No new tests.
1. `go test -list . ./pkg/engine/...` gives the same number of test names before and after (1861), and `go test ./pkg/engine/...` passes.
2. `git grep -n "Kind: DecideZone" -- pkg/engine/zones.go pkg/engine/freedeploy.go` finds exactly one line, in `zones.go` (inside `chooseZone`).
3. `git grep -n "g.chooseZone(" -- pkg` finds exactly one line, in `freedeploy.go`.
4. `git diff --stat autoloop/m3-wave-c HEAD` lists only `pkg/engine/zones.go`, `pkg/engine/freedeploy.go`, `pkg/engine/choice.go` and this task file.
5. `go tool task sim-compare -- autoloop/m3-wave-c` passes.
6. `go tool task check` passes.

## Allowed Files
- `pkg/engine/zones.go` (Edit 1 only), `pkg/engine/freedeploy.go` (Edit 2 only), `pkg/engine/choice.go` (Edit 3 only).
- No test file.

## Done When
- [x] Edits 1 to 3 are committed as `refactor(engine): … (T-0348)`
- [x] Cases 1-5 hold, with their commands and results in the Log
- [x] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [x] `go tool task sim-compare -- autoloop/m3-wave-c` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-11-30 lead-architect (wave C run, session 8): Wrote the task. Board directives first (D2.0): #187 is `open: before` the *Sandstorm Lightbringer* and *Redlined Brawler* tasks, and only (1), G14, is left of it, which T-0349 (queued in this commit) applies. #182 is the *Dread Manifestation* card task's, and #198 (a ruling, asked before the *Cathedral of Self* card task) is not reached. This harness task goes ahead of T-0349 so that G14 doesn't write a zone choice a second time, as T-0329 went ahead of G4. Split from the shape under the D2 size rule: shape and helper together would touch five non-test files (`ability.go`, `cardload.go`, `placement.go`, `doc.go`, and `zones.go` with `freedeploy.go`). Harness, tier flash: a pure move with no shape change. The lead dry-ran the edits (Inputs). No waiting trigger has fired (#6, #7: mode `serial`; #15 (2): no draw or end-of-turn hook; #71: no each-player effect; #91 (2): no cost on a mode; #106: no deck search; #142: no tuck; #183 (2): no pile round trip; #184: no `needsRework` row; #197, #199: no *Gemstone Titan*). `main` has no commits the run branch lacks. Status `ready` on `m3/autoloop-wave-c/T-0348-one-choose-zone`, from `autoloop/m3-wave-c`.
- 2026-11-30 kernel-engineer: Implemented T-0348.
  - Search for reuse: verified no `chooseZone` helper existed in `pkg/engine` (`git grep -n "chooseZone" -- pkg` returned no matches). Checked `DecideZone` across `pkg/engine`: only `freedeploy.go:31` constructed a `DecideZone` decision (`choice.go` holds the declaration and `fallbackPicks` case; `doc.go:39` mentions it). Reused `(g *Game) choose` (`choice.go:122`) and `Zone.String()`.
  - Changes: in `pkg/engine/zones.go`, added `(g *Game) chooseZone(p PlayerID, prompt string, zones []Zone) Zone` right after `battlefieldZone` and before `remove`. In `pkg/engine/freedeploy.go`, replaced the inline `DecideZone` decision in `stepDeployFree` with `g.chooseZone(r.it.Controller, "Choose the zone to deploy "+c.Name+" into", zones)` and updated `stepDeployFree`'s doc comment. In `pkg/engine/choice.go`, updated `DecideZone`'s comment on line 22. Resulting blob hashes match task `Inputs`: `zones.go` `91296f2`, `freedeploy.go` `36799a2`, `choice.go` `a27ed93`.
  - Committed as `refactor(engine): one chooseZone asks a battlefield zone, and the free deploy calls it (T-0348)` (commit `a4644cc9`).
  - Acceptance Cases:
    1. `go test -list . ./pkg/engine/...`: 1861 test names before and after edits (`1860` in `pkg/engine` + `1` in `pkg/engine/cards`); `go test ./pkg/engine/...` passed.
    2. `git grep -n "Kind: DecideZone" -- pkg/engine/zones.go pkg/engine/freedeploy.go`: found 1 line, `pkg/engine/zones.go:307` inside `chooseZone`.
    3. `git grep -n "g.chooseZone(" -- pkg`: found 1 line, `pkg/engine/freedeploy.go:29`.
    4. `git diff --stat autoloop/m3-wave-c HEAD`: listed only `.agents/tasks/m3/T-0348-one-choose-zone.md`, `pkg/engine/choice.go`, `pkg/engine/freedeploy.go`, and `pkg/engine/zones.go`.
    5. `go tool task sim-compare -- autoloop/m3-wave-c`: `[PASS] starter and stress sims match autoloop/m3-wave-c byte for byte, exit codes included`.
    6. `go tool task check`: passed (gofmt, `go vet`, all tests, and `cardtown lint --all` passed cleanly).
  - Status moved to `review`.
- 2026-11-30 lead-architect (wave C run, session 9): Approved and merged into `autoloop/m3-wave-c` (merge 247ef3b1, whose tree matches the reviewed head 57290962). Checked against the diff, not the Log: only the three Allowed Files and this task file changed, and their blobs are the dry run's (`zones.go` 91296f2, `freedeploy.go` 36799a2, `choice.go` a27ed93). Cases re-run in a review worktree: (1) 1861 test names; (2) one `Kind: DecideZone`, `zones.go:307`; (3) one `g.chooseZone(`, `freedeploy.go:29`; (4) only the four files; (5) `go tool task sim-compare -- autoloop/m3-wave-c` `[PASS]`; (6) `go tool task check` exit 0. `go tool task sim` exit 0, starter P0 58.5% / P1 39.5% / draws 2.0% (unchanged). Lead mutant (`zones[1-picks[0]]`) fails 5 tests, as in the dry run. No duplicate left: `stepDeployFree` builds no decision of its own. `agy` conversation `b6408c76-69b0-4da0-a1b1-f9aa982377a6`, `SUCCESS`, no `denied_actions`, no resume. Done.

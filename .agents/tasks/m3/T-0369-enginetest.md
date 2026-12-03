---
id: T-0369
title: "The harness becomes pkg/engine/enginetest, and engine tests become engine_test (#212, harness, sonnet)"
kind: harness
tier: sonnet
wave: D.1
status: review
branch: m3/autoloop-wave-d.1/T-0369-enginetest
depends_on: [T-0368]
claims: [package:pkg/engine/enginetest, file:pkg/engine/export_test.go, file:pkg/engine/harness_whitebox_test.go, package clause and imports of every pkg/engine/*_test.go, names of the scenario harness]
cards: []
requirements: []
---

## Goal
Board directive #212 (ADR 0011, step 4): the scenario harness (`scenario_test.go` and every `harness_*_test.go` except `harness_cards_test.go`) moves into non-test files of a new package `pkg/engine/enginetest`, with the names other packages use exported. Every `_test.go` in `pkg/engine` becomes `package engine_test`, dot-imports `animus-mundi/pkg/engine` and `animus-mundi/pkg/engine/enginetest`, and reaches unexported kernel code only through a new `export_test.go`. A pure move: the same 1956 tests run, and the sims are byte-identical.

## Inputs
- Board directive #212 in `.agents/tasks/m3/BOARD.md` (on this branch): the finding and the acceptance greps.
- ADR 0011 (`docs/architecture/decisions/0011-engine-tests-in-their-own-packages.md`): the layout table, "Imports" (a dot import goes nowhere else) and "The setup handle" (`export_test.go`, like `Fixture`, is an access gate, so ADR 0007's ban on forwarding wrappers and aliases doesn't apply to it).
- ADR 0007 (`docs/architecture/decisions/0007-moves-update-every-reference.md`): every reference to a renamed harness name is renamed in this task, comments included, and no old name is kept (no alias, no wrapper, outside `export_test.go`).
- `cardtown lint fences` (T-0366) already allows `enginetest` to import `pkg/engine`, `pkg/engine/ability` and `pkg/engine/internal/access`, and its card-name fence covers `enginetest`'s non-test files. The lead copied the 11 harness files into `enginetest` as non-test files in a throwaway tree and ran the fence: no violation.
- **The lead's survey at `fe60ad78`** (a throwaway `go/types` program over `pkg/engine` with its test files; not committed):
  - The harness files use exactly six unexported kernel names, in four helpers: `flushedItems` (`flushTriggers`) and `mustLoad`, `wantLoadError` (`loadCards`) in `harness_events_test.go`, and `(*scene).declareThen` (`check`, `declareAttack`, `resolveStack`) in `harness_targeting_test.go`. Those four are white-box: they can't go to `enginetest`, which can't see `export_test.go` (case 3).
  - The harness uses no declaration of any other test file, `harness_cards_test.go` included.
  - The other test files use 24 more unexported kernel names (61 uses in 28 files), all listed in case 2's table.
  - No harness name, upper-cased, equals an exported name of `engine`, and no test file declares a top-level exported name other than `Test*`. So the two dot imports don't clash, as long as the names you pick in case 4 keep it so.
- `pkg/sim/helpers_test.go:13-15` says its copies exist because the engine helpers are unexported test code in `package engine` (case 7).

## Acceptance Cases
No new test: every case is checked by a grep, the build, the test list, the coverage line or `sim-compare`. Write no `test(T-0369)` commit.

1. **`enginetest`.** `git mv` each harness file to `pkg/engine/enginetest`, as a non-test file in `package enginetest`: `scenario_test.go` → `scene.go`, and `harness_<topic>_test.go` → `<topic>.go` (`choosers.go`, `combat.go`, `events.go`, `factions.go`, `maneuvers.go`, `path.go`, `piles.go`, `replacement.go`, `targeting.go`, `triggers.go`). A new `enginetest/doc.go` holds the package doc comment: the scenario harness for engine tests (the scene, card builders, real-card loading, the scripted chooser, the recorder and the helpers more than one test file uses), setup only, no card names (the card-name fence covers it), test support like `net/http/httptest`, ADR 0011. `enginetest` imports `engine` and `ability` by their names, never with a dot. Its setup goes through `Fixture` as today (`NewScene` opens it with `access.Key{}`). `RealCard` finds `data/cards` from its own source file (`runtime.Caller(0)`, then up to the repository root), not from the test's working directory. → `go build ./pkg/engine/enginetest` and `go vet ./pkg/engine/...` pass; `go run ./cmd/cardtown lint fences` passes.
2. **`export_test.go`.** A new `pkg/engine/export_test.go`, `package engine`, whose doc comment says it exposes to `engine_test` the unexported kernel declarations that white-box tests call, and nothing else, and cites ADR 0011. It holds exactly these declarations, each function body one statement:

   | Declaration | Body |
   | :--- | :--- |
   | `func (g *Game) AskFor(c *Card) (restore func())` | `return g.askFor(c)` |
   | `func (g *Game) Asking() *Card` | `return g.asking` |
   | `func (g *Game) Check(a Action) error` | `return g.check(a)` |
   | `func (g *Game) Choose(d Decision) []int` | `return g.choose(d)` |
   | `func (g *Game) Cornered(p PlayerID) bool` | `return g.cornered(p)` |
   | `func (g *Game) DealDamage(source, target *Asset, raw int, combat bool) DamageResult` | `return g.dealDamage(source, target, raw, combat)` |
   | `func (g *Game) DeathSweep()` | `g.deathSweep()` |
   | `func (g *Game) DeclareAttack(a Action)` | `g.declareAttack(a)` |
   | `func (g *Game) DeployCard(inst *Instance, controller PlayerID, zone Zone) *Asset` | `return g.deployCard(inst, controller, zone)` |
   | `func (g *Game) Draw(pid PlayerID, n int)` | `g.draw(pid, n)` |
   | `func (g *Game) EffectiveState(a *Asset) EffectiveState` | `return g.effectiveState(a)` |
   | `func (g *Game) EmitAction(a Action)` | `g.emitAction(a)` |
   | `func (g *Game) Exhaust(a *Asset)` | `g.exhaust(a)` |
   | `func (g *Game) FireHook(src triggerSource, hook ability.Hook, watched, victim *Asset) []pendingTrigger` | `return g.fireHook(src, hook, watched, victim)` |
   | `func (g *Game) FlushTriggers()` | `g.flushTriggers()` |
   | `func (g *Game) LeaveBattlefield(a *Asset, eff EffectiveState)` | `g.leaveBattlefield(a, eff)` |
   | `func (g *Game) Push(item *StackItem)` | `g.push(item)` |
   | `func (g *Game) ResolveStack()` | `g.resolveStack()` |
   | `func (g *Game) RunStep(r *resolution, st ability.Step) int` | `return g.runStep(r, st)` |
   | `func AssetSource(a *Asset) triggerSource` | `return assetSource(a)` |
   | `func LoadCardsWithDefs(dir string, defs map[string]*ability.Def) (map[string]*Card, error)` | `return loadCards(dir, defs)` |
   | `func NewResolution(it *StackItem, cards [][]*Instance) *resolution` | `return &resolution{it: it, cards: cards}` |
   | `func ScratchFaceCard() *Card` | `return scratchFace` (`ScratchFace` is taken by `card.go`'s copy-returning function) |
   | `type SheetErrors = sheetErrors` | (a test function's result type in `cardload_sheet_test.go`; `cardtown lint fences`' alias check reads non-test files only) |

   Each method's or function's doc comment names the kernel declaration it reaches. Every declaration has at least one caller in a `pkg/engine/*_test.go`. No kernel non-test file changes. → `git diff --stat autoloop/m3-wave-d.1...HEAD -- 'pkg/engine/*.go' ':!pkg/engine/*_test.go'` is empty.
3. **The white-box helpers stay in `pkg/engine`.** `flushedItems`, `mustLoad`, `wantLoadError` and `declareThen` move, under their names, to a new `pkg/engine/harness_whitebox_test.go` (`package engine_test`), whose file comment says they call `export_test.go` names, so a test that uses one is white-box (ADR 0011; #213 and #214 sort the test files by this). Their bodies call the `export_test.go` names. `declareThen` was a method of `scene`, and a package can't add methods to `enginetest.Scene`, so it becomes `func declareThen(s *Scene, a Action, between func())`, and each call `X.declareThen(a, f)` becomes `declareThen(X, a, f)`.
4. **Names.** Every harness declaration that a file outside `enginetest` uses (a function, type, variable, constant, method or field) is exported by upper-casing its first letter: `scene` → `Scene` with fields `T`, `G` and `Fx`, `newScene` → `NewScene`, `s.put` → `s.Put`, `unit` → `Unit`, `inHand` → `InHand`, `realCard` → `RealCard`, `fixtureDir` → `FixtureDir`, `recorder` → `Recorder`, and so on. A declaration that only `enginetest` uses stays unexported. Where upper-casing would clash (with an exported name of `engine`, with a name already in `enginetest`, or with a method or field of the same type, for example a field `settled` beside a method `Settled`), pick another name and list each such pair in your Log. Rename through type information (`gopls rename`, or a throwaway `go/types` program in your scratch folder, not committed), never by text substitution: test files hold local variables that share a harness name (a regex rename of `unit` would rewrite them too). Every reference is renamed, in code and in comments (a moved declaration's doc comment starts with its new name), and no old name is kept (ADR 0007). → `git grep -n -E '\bnewScene\b|\*scene\b|\bs\.(g|t|fx)\b' -- pkg/engine` finds nothing.
5. **Every engine test is `engine_test`.** Every `pkg/engine/*_test.go` except `export_test.go` has `package engine_test` and imports `. "animus-mundi/pkg/engine"` and `. "animus-mundi/pkg/engine/enginetest"`, each only where the file uses a name from it (Go rejects an unused import). Each use of a case 2 kernel name is rewritten to its `export_test.go` form, with the same arguments: `X.flushTriggers()` → `X.FlushTriggers()` and likewise for the other methods; `X.asking` → `X.Asking()`; `&resolution{it: A, cards: B}` → `NewResolution(A, B)`; `assetSource(` → `AssetSource(`; `loadCards(` → `LoadCardsWithDefs(`; `scratchFace` → `ScratchFaceCard()`; `sheetErrors` → `SheetErrors`. `harness_cards_test.go` stays in `pkg/engine` (#213 and #214 place it), as `engine_test`, with its own names unexported. No `Test*` function changes beyond case 4's renames, this case's rewrites and case 3's `declareThen` calls, and no test is added or removed. → `git grep -l '^package engine$' -- 'pkg/engine/*_test.go'` lists only `pkg/engine/export_test.go`; `git grep -n -E '^\s*(import )?\. "' -- pkg cmd tools` lists only `pkg/engine/*_test.go` lines naming `animus-mundi/pkg/engine` or `animus-mundi/pkg/engine/enginetest`; `git grep -n 'internal/access' -- 'pkg/engine/*_test.go'` finds nothing.
6. **Nothing else moves or changes behavior.** `git ls-files 'pkg/engine/scenario_test.go' 'pkg/engine/harness_*_test.go'` lists only `harness_cards_test.go` and `harness_whitebox_test.go`. `go test -list '.*' ./pkg/engine/...`, keeping the lines that start with `Test`, sorted, gives the same 1956 names as `autoloop/m3-wave-d.1` at `fe60ad78`. `go run ./cmd/cardtown lint rules` still says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.` `go tool task sim-compare -- autoloop/m3-wave-d.1` passes.
7. **`pkg/sim`'s comment follows (ADR 0007).** In `pkg/sim/helpers_test.go`, lines 13 to 15, `scenario_test.go` becomes `pkg/engine/enginetest`, and the sentence "Those are unexported test code in package engine, so another package cannot import them." becomes "They were copied while those helpers were unexported test code in package engine." Nothing else in `pkg/sim` changes.

## Allowed Files
- `pkg/engine/enginetest/*.go` (new: `doc.go` and the 11 moved files of case 1)
- `pkg/engine/export_test.go` (new)
- `pkg/engine/harness_whitebox_test.go` (new)
- `pkg/engine/*_test.go`: only the package clause, imports, case 4's renames, case 5's rewrites and case 3's `declareThen` calls. The move exception applies (D2.4, ADR 0007): files that change only to follow the move don't count toward the four.
- `pkg/sim/helpers_test.go` (lines 13 to 15 only, case 7)
- This task file (status and Log)

## Done When
- [ ] The greps of cases 4 and 5 give what they say, and case 6's `git ls-files` lists the two files
- [ ] `git diff --stat autoloop/m3-wave-d.1...HEAD` lists only the Allowed Files, and no kernel non-test file
- [ ] `go test -list '.*' ./pkg/engine/...`, `Test` lines sorted, matches the run branch at `fe60ad78` (1956 names)
- [ ] `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`
- [ ] `go run ./cmd/cardtown lint fences` passes
- [ ] `go tool task check` passes (gofmt, `go vet`, every test, `cardtown lint --all`)
- [ ] `go tool task sim-compare -- autoloop/m3-wave-d.1` passes (starter and stress sims byte-identical to the run branch)

## Log
- 2026-12-03 lead-architect (wave D.1 run, session 5): Written from directive #212; `ready` (a harness task skips `tests`), sonnet tier as the directive says. The directive left `export_test.go`'s contents and the white-box helpers to the task; the lead's `go/types` survey (Inputs) fixed both: 24 kernel names in case 2's table (two of them, `loadCards` and `scratchFace`, under other names, because `LoadCards` and `ScratchFace` exist), and four harness helpers that can't leave `pkg/engine` (case 3). The harness files' names in `enginetest` (case 1), the rule that a name only `enginetest` uses stays unexported (case 4) and `pkg/sim/helpers_test.go`'s comment (case 7, which names `scenario_test.go`) go beyond the directive's text with the same intent. `pkg/sim` and `pkg/view` keep their own scene copies: test setup that looks alike isn't a duplicate under D2.0. Suggested order, so the tree compiles at each step: (a) in `package engine` still, add `export_test.go`, move the four white-box helpers to `harness_whitebox_test.go`, rewrite case 5's kernel uses, and rename the harness names (case 4) through `go/types`, all in one package; (b) `git mv` the harness files to `enginetest`, qualify their kernel names with `engine.` and `ability.` (type-aware too); (c) switch every test file to `engine_test` with the dot imports.
- 2026-12-03 kernel-engineer (sonnet, wave D.1): Done, `review`. Moves and renames were made with three throwaway `go/types` programs (in the scratch folder, not committed); no text substitution on code. (1) Case 2 and 3 in `package engine`: added `export_test.go` with exactly the 24 declarations of the table; rewrote every test use of those kernel names type-aware (`declareThen` call sites too); `&resolution{...}` in `effect_events_test.go` became `NewResolution(...)` by hand (the only such literal); moved `mustLoad`, `wantLoadError`, `flushedItems` and `declareThen` (now `func declareThen(s *Scene, a Action, between func())`) into `harness_whitebox_test.go`. (2) Case 4: 396 harness declarations (top-level names, `scene`/`arena`/... methods, struct fields) were candidates; 384 are used outside `enginetest` and are exported by upper-casing, 12 stay unexported (`alliedUnitsOnly`, `ddPermission`, `guardianReplacement`, `ltDeck`, `morphOpposingUnit`, `realCards`, `realCardsErr`, `realCardsOnce`, `redirectEvent`, `tpick.assets`, `tpick.timeout`, `tzField`). The only clash was field `recorder.settled` against method `Recorder.Settled`; the field is now `SettledSnaps`. Comments: a declaration's own doc comment and camelCase mentions (not names shared with the kernel or other test code) were renamed by the program; the `s.card`/`s.asks`/`scene.putScratch`-style mentions in comments, the two `realCard` error strings and the embedded-field uses `sm.scene` / `{scene: s}` in `cards_concordia_samsara_test.go` were fixed by hand. (3) Cases 1 and 5: `git mv` of the 11 harness files, package clause `enginetest`, `engine.` prefix on every kernel package-level name the harness uses (type-aware, no dot import), `enginetest/doc.go`, `RealCard` finds `data/cards` from `runtime.Caller(0)`; every other `pkg/engine/*_test.go` is `package engine_test` with `. "animus-mundi/pkg/engine"` and `. "animus-mundi/pkg/engine/enginetest"` added only where used. Case 7: the three-line comment in `pkg/sim/helpers_test.go`. Reuse: nothing new in the kernel; `export_test.go` is the access gate ADR 0011 allows. Verification: `go vet ./pkg/engine/...` clean; `go tool task check` exit 0; `go run ./cmd/cardtown lint rules` says `59 of 62 active FRD 01 requirements have a TestFR_* scenario test.`; `lint fences` passes; `go test -list '.*' ./pkg/engine/...` Test lines sorted: 1956 names, identical to `autoloop/m3-wave-d.1` (diffed); `go tool task sim-compare -- autoloop/m3-wave-d.1` passes; `git grep '^package engine$' -- 'pkg/engine/*_test.go'` lists only `export_test.go`; the dot-import grep lists only `pkg/engine/*_test.go`; `git grep internal/access -- 'pkg/engine/*_test.go'` is empty; the case 4 grep finds nothing; `git ls-files` for the old harness names lists `harness_cards_test.go` and `harness_whitebox_test.go`. For the reviewer: most exported harness names have no doc comment, as before (they were unexported and mostly undocumented); I added none beyond renaming existing ones. The `mustLoad` failure message still says `loadCards:` (unchanged behavior).

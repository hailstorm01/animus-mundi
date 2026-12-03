# Wave Run: m3 wave D.1

- **Run branch:** `autoloop/m3-wave-d.1`, from `main` at `0acfe1cf`
- **Started:** 2026-12-03
- **Cards:** none
- **Deferred:** none
- **Kept:** none

Wave D.1, design note Deliverable 5b (`docs/architecture/m3-full-catalog.md`; ADR 0011): wave D's cleanup from structural review 20 and the engine test layout, after wave D and before wave E. It has no survey row and no cards. Its work is board directives #205 to #214, in board order: #205 to #208 (one `pickBounds`, `look.go`, one table of look destinations, `engine-structs.md`; one harness task may apply all four), #209 (the linters know the new layout), #210 (shared test helpers into harness files), #211 (`Game.Fixture` and `access.Key`), #212 (`enginetest`, and engine tests become `engine_test`), #213 (`cardtests`) and #214 (`ruletests`, and the docs follow). #215 is `workflow-steward`'s, before wave E's first task, and is not this wave's work. Each task is a move with no behavior change: the same sorted test names (`go test -list '.*' ./pkg/engine/...`, 1956 at `0acfe1cf`), the same `cardtown lint rules` coverage line (59 of 62), and a passing `go tool task sim-compare`. The wave is complete when #205 to #214 are `applied` and `go tool task check`, `go tool task sim` and `go tool task sim-matrix` pass on the run branch.

| # | Date | Task | Status | Merge | Review rounds | Directives added | Sim (starter) | Signal |
| :---: | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |

# Wave Run: m3 wave D.2

- **Run branch:** `autoloop/m3-wave-d.2`, from `main` at `8c7cdf03`
- **Started:** 2026-12-16
- **Cards:** none
- **Deferred:** none
- **Kept:** none

Wave D.2, design note Deliverable 5c (`docs/architecture/m3-full-catalog.md`; ADR 0011): cleanup from structural review 21, after wave D.1 and before wave E. It has no survey row and no cards. Its work is board directives #216 to #223, in board order (#222 and #223 may share a task with another), then T-0360 (`cardtown play` says what a partition answer is). #216 to #223 change no behavior: the same sorted test names under `pkg/engine/...` (1956) and `pkg/sim` (64 at `8c7cdf03`), except the one test #223 renames, the same `cardtown lint rules` coverage line (59 of 62), and a passing `go tool task sim-compare` in every task whose row asks for it. #224 (`pkg/view`'s copy of the scene, added by this run's session 1 as a duplicate a plan keeps) also counts before the wave is complete (D7.6's exception). The wave is complete when #216 to #224 are `applied`, T-0360 is `done`, and `go tool task check`, `go tool task sim` and `go tool task sim-matrix` pass on the run branch.

| # | Date | Task | Status | Merge | Review rounds | Directives added | Sim (starter) | Signal |
| :---: | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |

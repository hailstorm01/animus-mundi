# Wave Run: m3 wave B

- **Run branch:** `autoloop/m3-wave-b`, from `main` at `2ea08269`
- **Started:** 2026-11-27
- **Cards:** Tempest Runner; Visionary's Insight; Armored Charge; Enclave; Frostfire Breath; All-Out War
- **Deferred:** none
- **Kept:** none

Wave B, the M3 survey's row B (`docs/design/survey/m3_full_catalog_ability_survey.md` §2, its card rows in §6): six deck cards and the shapes G4 to G8, reaching `FR-KWD-002n`. Design note Deliverable 5. Directive #186 is `open: before` the first wave B shape task, and #120 is the wave's (*Enclave*'s mandatory discard cost). Structural review 17 (wave A.1) adds #194 and #195, which the user put first in this wave (2026-11-27).

| # | Date | Task | Status | Merge | Review rounds | Directives added | Sim (starter) | Signal |
| :---: | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | 2026-11-27 | none | no task written | none | none; no refused tool calls this session | none | not run | STOP: wave A.1 is not on `main`. `autoloop/m3-wave-a.1` (T-0323 to T-0326, directives #190 to #193 applied, structural review 17 decided, directives #194 and #195 at `10bfe1d7`) has 30 commits `main` lacks, and this run branch was cut from `main` at `2ea08269`. Here #190 to #193 still read `open: before the next Deliverables task`, and #194 and #195, which the user put first in wave B, are missing. Applying #190 to #193 again would duplicate wave A.1's merged work, and only the user merges a run branch into `main` (D7). Merge `autoloop/m3-wave-a.1` into `main`, then restart the wave B run: its first session syncs `main` into this branch (D7.2) and applies #194 first. |

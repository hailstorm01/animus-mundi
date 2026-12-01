Status: open (lead-architect, 2026-12-01)
Task / Directive: none written yet (the *Cathedral of Self* card task, wave C) / #198 (branch: autoloop/m3-wave-c)
Cards: Cathedral of Self; Fire for Effect

### ❓ Open Ruling Question: A damage amount below 0 (2026-12-01)

- **Question:** An effect deals damage *"equal to"* a number read when it resolves, and that number is below 0. What is the raw damage?
  1. Is the amount used as it is (for example −2)? Then `FR-REP-004` Stage 2 subtracts Resistant from it (`max(0, raw − Resistant)`), so −2 against `Resistant -1` deals 0.
  2. Or is an amount below 0 read as 0 first? Then Stage 2 makes 0 against `Resistant -1` deal 1, as FRD 01 already says for 0 raw damage.
- **Source:** board directive #198 (Plan of T-0342, 2026-11-30: `waiting: a user ruling, asked before the Cathedral of Self card task`). *Cathedral of Self* is the last card of wave C, so its task is next. M3 design note Open Question 7.
- **Cards affected:**
  - *Cathedral of Self* (Concordia structure, R4 T0, 0/7, Main Theater; `data/cards/units-and-structures-concordia.csv` line 19): *"T1, exhaust: Deal damage equal to this structure's current Health to chosen unit."* In M3, wave C. Two copies in `data/decks/concordia-starter.txt`. The case arises when it is destroyed by damage in response, with its ability still on the stack. Its last-known Current Health is then 0 or less (`SVY-R10`, `FR-ZON-004`), for example −2 after taking 9 damage.
  - *Fire for Effect* (Soulless Maneuver, R0 T4; `data/cards/maneuvers-soulless.csv` line 16): *"Opposing assets in the Main Theater gain Resistant -1 until end of turn."* Already executable. Two copies in `data/decks/soulless-starter.txt`. It is the deck card that gives a unit negative Resistant, which is where the two readings differ.
  - No other card in `data/cards/` deals damage equal to a number that can go below 0 (survey §3 G9: only *Cathedral of Self* reads Current Health as a value).
- **Current FRD 01 & engine state:**
  - FRD 01:
    - `FR-LAY-002` and `FR-LAY-001` (line 531): Current Health does not clamp at 0, and Combat Power is the only stat that clamps.
    - `SVY-R10` and `FR-ZON-004`: a value read from a source that has left the battlefield uses its last-known value.
    - `FR-REP-004` Stage 2 (line 585): `damage = max(0, rawDamage − Resistant)`, and negative Resistant amplifies even 0 raw damage.
    - Nothing says what a raw amount below 0 is.
  - Engine, on `autoloop/m3-wave-c` at d7b25e26:
    - `value` (`pkg/engine/effects.go:483-490`, T-0342's `ValueSourceHealth`) returns the source's Current Health, or its last-known Effective Maximum Health minus the damage it had as it left. It does not clamp either one.
    - `dealDamage` (`pkg/engine/damage.go:23-35`) takes the raw amount as it is: `max(0, raw - kw.Resistant)`.
    - So the engine follows reading 1 today. No card reaches it yet, because *Cathedral of Self* has no definition.
- **Lead's recommendation:** Read an amount below 0 as 0 (reading 2). Combat Power already clamps at 0 the same way (`FR-LAY-001`), and FRD 01 already settles 0 raw damage against negative Resistant. With reading 1, a source that took more damage would deal less to an amplified target than one at exactly 0, which players would not expect. If ruled so, `dealDamage` (or the value it is given) clamps the raw amount at 0 before Stage 2, and the *Cathedral of Self* task pins it with a card test: destroyed in response with Current Health −2, it deals 1 to a unit with `Resistant -1`, and 0 to a unit with no Resistant.

Status: applied: FRD 01 v3.33, 2026-12-01
Directive: #200
Rulings: SVY-R66

### 🎲 Design Outcome: A damage or heal amount below 0 counts as 0 (2026-12-01)

- **Question:** When an effect deals damage *"equal to"* a number read on resolution and that number is below 0, what is the raw damage? Raised by `lead-architect` as M3 design note Open Question 7 (board directive #198 on `autoloop/m3-wave-c`, Plan of T-0342), before the *Cathedral of Self* card task in wave C.
- **Rulings:**

  | Ruling | Settles | Cards |
  | :--- | :--- | :--- |
  | `SVY-R66` | A damage amount below 0 counts as 0 before `FR-REP-004` Stage 2, so negative Resistant still amplifies it as it does 0 raw damage. A heal amount below 0 counts as 0 (`FR-KWD-002d`). Damage never heals, and healing never deals damage. | Cathedral of Self; Fire for Effect |

- **Decisions (user, 2026-12-01):** "clamps to 0. Negative damage != healing, and negative healing != damage."
- **Cards affected:**
  - *Cathedral of Self* (Concordia structure, M3 wave C, 2 copies in `concordia-starter.txt`): destroyed in response with last-known Current Health −2, it deals 0 raw damage. That is 1 to a unit with `Resistant -1` and 0 to a unit with no Resistant.
  - *Fire for Effect* (Soulless maneuver, M3, 2 copies in `soulless-starter.txt`): no change. It gives Resistant −1 to the caster's opponents' assets, so in Concordia vs Soulless this case comes up only when *Cathedral* targets an allied unit. Concordia has no payoff for damaging its own units, so it is rare.
  - Healing: every heal printed in `data/cards/` today is a fixed number (*Conversion Spike*, *Dolus Infusion*, *Armored Charge*, *Tidal Leviathan*, *Animoceps Shambler*, *Spoil Forest Colossus*, *Macabre Dancers*, *Solarheart Monk*), so the heal half has no card yet. It settles the first variable heal.
- **Alternatives rejected:**
  - Use the amount as it is (what the engine does today): a more badly damaged source would deal less to an amplified target than one at exactly 0.
  - An amount of 0 or less deals no damage at all: this reverses `FR-REP-004`'s settled rule that 0 raw damage against Resistant −1 deals 1.

#### → `pm-frd-drafter` (FRD 01 and the ruling register)
- **Superseded wording:** None. FRD 01 is silent on amounts below 0.
- **FRD 01 changes** (v3.32 → v3.33):
  - `FR-REP-004`, Stage 2 (line 585): after the sentence on 0 raw damage, add: *"**An Amount Below 0 (`SVY-R66`)**: A raw damage amount below 0, such as a last-known Current Health below 0 read under `SVY-R10` (*Cathedral of Self*), counts as `0` before Stage 2, so negative Resistant still amplifies it (`0 - (-1) = 1`). Damage never heals."*
  - `FR-KWD-002d` Heal N (line 644): append: *"A heal amount below 0 counts as `0` and does nothing. Healing never deals damage (`SVY-R66`)."*
  - Revision summary line: *"v3.32 → v3.33 (2026-12-01): `SVY-R66`: a damage or heal amount below 0 counts as 0. Damage never heals, and healing never deals damage (`FR-REP-004` Stage 2, `FR-KWD-002d`)."*
- **Register rows:**
  - `docs/design/survey/m3_full_catalog_ability_survey.md` Ruling Questions table: add row **R66**. Question: *"Deal damage equal to"* a number below 0 (a last-known Current Health): is it dealt as it is, or read as 0 before Resistant? Cards: Cathedral of Self; Fire for Effect. Status: **Ruled (user, 2026-12-01).** A damage or heal amount below 0 counts as 0. Damage never heals, and healing never deals damage. Recorded in FRD 01 v3.33 as `SVY-R66`.
  - Survey card row *Cathedral of Self* (line 138): rulings cell `SVY-R10` → `SVY-R10`, `SVY-R66`.
  - `docs/architecture/m3-full-catalog.md` Open Question 7: mark it answered (user, 2026-12-01, `SVY-R66`, FRD 01 v3.33, this outcome, directive #200), and closed.
- **Card text:** None.
- **Prompt to run:** `@pm-frd-drafter apply Design Outcome docs/design/outcomes/2026-12-01-m3-damage-amount-below-zero.md`

#### → `lead-architect` (build board directive)
- **Directive row:**
  | 200 | **A damage or heal amount below 0 counts as 0 (`SVY-R66`; answers #198).** Close #198 on `autoloop/m3-wave-c` as answered by this row. `dealDamage` ([damage.go:23-35](../../../pkg/engine/damage.go)) clamps the raw amount at 0 before Stage 2 (`max(0, raw)`, then `max(0, raw - Resistant)`). Clamp the amount passed in, not `ValueSourceHealth` (T-0342), because a filter or other reader of Current Health must still see the value below 0. The *Cathedral of Self* card task pins it: destroyed in response with last-known Current Health −2, it deals 1 to a unit with `Resistant -1` (*Fire for Effect*) and 0 to a unit with no Resistant. A heal amount below 0 does nothing (`FR-KWD-002d`). Every printed heal is fixed today, so the first task that builds a heal read from a value adds that test. No merged code or test contradicts it: `dealDamage` takes the raw amount as it is, but no card definition reaches an amount below 0, and a grep of `pkg/**/*_test.go` on `autoloop/m3-wave-c` found no test of a negative raw amount. The `*HealNeverGoesBelowZero` tests pin the accumulated-damage floor, which still holds. | User via game-designer, 2026-12-01 ([outcome](../../../docs/design/outcomes/2026-12-01-m3-damage-amount-below-zero.md)) | waiting: docs/design/outcomes/2026-12-01-m3-damage-amount-below-zero.md applied (then open: before the *Cathedral of Self* card task) |

#### → `pm-lead` (portfolio)
- **Milestone or scope impact:** None.

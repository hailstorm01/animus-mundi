# 0010. A partitioned look is one Decision with one option per card and destination

- **Status:** Accepted
- **Date:** 2026-12-02

## Context

`FR-MOD-001` §4 has the player assign the looked-at cards to their destinations (deployed for free, into hand, into the discard pile, on the bottom in a chosen order) "within a single choice prompt". The zone of each free deploy is part of that prompt (`SVY-R43`). A timeout does what the printed text says (`SVY-R41`), and the bottom keeps the order seen (`SVY-R42`). With too few cards, the destinations fill in printed order (`SVY-R60`). A deck inspection has no fast path (`FR-MOD-001` §1).

Since T-0222 (M2, *Devilhorn Scouting Party*), `DecideLook` lists every whole outcome as one option: each deploy set, its zones and each bottom order. That works for a look of 3 with one deploy. *Light of the World Soul* (M3 wave D, survey G15) looks at 7: up to 2 unit cards deployed, up to 1 card into hand (any not deployed, `SVY-R61`), the rest on the bottom in any order. That is 25,200 outcomes before zone choices. No menu can show that many, and listing them costs as much as the look.

Three forms were considered:

- **Whole outcomes** (today): doesn't scale, as above.
- **A sequence of decisions** (deploy set, zones, hand card, bottom order): each fits today's `Decision`, but it is several prompts, against `FR-MOD-001` §4 and `SVY-R43`, and a timeout partway through would mix chosen parts with fallback ones.
- **A new answer type** (a destination per card): every `Chooser`, the event record and the replayer would change, though an index list can already carry the same answer.

## Decision

A look that partitions cards is one `Decision` of kind `DecideLook` that lists its destinations as **parts**. The `Chooser` signature, `Answer` and the decision record stay as they are, and `Decision.Valid` stays the one answer rule (ADR 0003).

- **Parts.** `Decision.Parts` lists the destinations in printed order, each with a label and the Min to Max cards it takes. The last part is "the rest" (*"the other"*, *"the rest"*). The kernel sets each part's limits in printed order, so with too few cards the earlier destinations fill first (`SVY-R60`, board directive #188 (1)).
- **Options.** One option per looked card and part that may take it, in look order (top first), each card's options in part order. `Option.Ref` is the card's instance ID and `Option.Part` its part. A deploy part with a choice of zone gives that card one option per zone, Reserves first (`SVY-R43`). A card a part can't take (a card that is not a unit, for a deploy of a unit card) has no option there. Each label names the card's position from the top, so two copies stay distinct.
- **Answers.** `Min` and `Max` are the number of looked cards. A valid answer picks exactly one option per card, and each part's count is within its limits. The order of the picks within a part is the order the cards go there. On the bottom, the first named ends highest.
- **Carrying it out.** The kernel moves the cards part by part, in printed order. Deploys go through `deployCard`, so deploy triggers fire (`SVY-R1`).
- **Timeout** (`FR-MOD-001` §6). Each part but the last, in printed order, takes its Min, the first cards from the top that it may take, with each card's first option. A part that the card makes optional takes none (`SVY-R41`). The last part takes every card left, in the order seen (`SVY-R42`). A deploy takes Reserves when it may (`SVY-R43`).
- **Random answers.** `RandomChooser` draws a valid partition: each part but the last, in printed order, takes a random count within its limits of random cards it may take, and the last takes the rest in a random order.
- **No fast path.** The look is still `Hidden`, so even a one-card look is asked (`FR-MOD-001` §1).

*Devilhorn Scouting Party* moves to this form in the same task. The whole-outcome listing and its helpers are deleted (ADR 0007).

## Consequences

- A look of 7 has at most 28 options (7 cards, each with two deploy zones, the hand and the bottom). A `Chooser` that picks n distinct options at random would fail `Valid`, so `RandomChooser` and `cardtown play` handle partitions. `cardtown play` lists the options with its existing multi-pick prompt and needs a hint that says what a partition answer is (a harness task).
- *Devilhorn Scouting Party*'s answers draw differently from `RandomChooser`, so the starter and stress sim results change once.
- A server client (M5) can show a partition as cards dragged to destinations and still return an index list.
- Revisit this if a partition needs a constraint across parts that per-part limits can't express (none in the catalog, checked 2026-12-02: the three G15 cards and *Devilhorn Scouting Party*), or if M5's protocol needs a structured answer.

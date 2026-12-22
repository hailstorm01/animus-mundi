# M3 Build Board — Done Tasks Archive

Completed task rows moved from [`../../BOARD.md`](../../BOARD.md). Each task's file (`T-NNNN-<slug>.md`) sits alongside this index in `.agents/tasks/m3/archive/tasks/`.

| id | title | status |
| :--- | :--- | :--- |
| T-0294 | Directive #180: the missing-deck sim test stops depending on which decks `data/decks/` holds | done |
| T-0295 | Coverage checkers move to `pkg/cardcheck` and cover the whole catalog; `NotYetExecutable` holds the 67 cards; every starter deck validates (Deliverable 1 (a)) | done |
| T-0296 | `LoadCards` reports duplicate names, non-numeric or empty numeric cells, and Units or Structures with no zone (Deliverable 1 (b)) | done |
| T-0297 | `cardtown sim -matrix` plays every pairing of the starter decks or the stress decks, both seat orders, both policies, with one coverage table (Deliverable 3) | done |
| T-0298 | The M2 survey and the ability shapes write-up move to `docs/design/survey/`, and the fences linter reads every survey there (Deliverable 3a) | done |
| T-0299 | Make *Growing Legion* executable (wave A, first Concordia card, #185 (2)) | done |
| T-0300 | Make *Icewind Regent* executable (wave A) | done |
| T-0301 | Make *Leyline Regrowth* executable (wave A) | done |
| T-0302 | Make *Seismic Instability* executable (wave A) | done |
| T-0303 | Make *Soul Whip* executable (wave A) | done |
| T-0304 | Make *Stormbolt Ray* executable (wave A) | done |
| T-0305 | Make *Swirling Dustdevil* executable (wave A) | done |
| T-0306 | Make *Tempest City Ray* executable (wave A, #185 (4)) | done |
| T-0307 | Make *Hurricane Outrigger* executable (wave A) | done |
| T-0308 | Make *Echoing Nightmare* executable (wave A) | done |
| T-0309 | Make *Will Breaker* executable (wave A) | done |
| T-0310 | Make *Bring It Down* executable (wave A) | done |
| T-0311 | Make *Conscript Rifles* executable (wave A) | done |
| T-0312 | Make *Colossus Platform* executable (wave A) | done |
| T-0313 | Make *Culverin Brigade* executable (wave A) | done |
| T-0314 | Make *Dolus Macrocannon* executable (wave A) | done |
| T-0315 | Make *Dolus Refiner* executable (wave A) | done |
| T-0316 | Make *Earthshaker Colossus* executable (wave A) | done |
| T-0317 | Make *Fire for Effect* executable (wave A) | done |
| T-0318 | Make *Hellfire Armorers* executable (wave A) | done |
| T-0319 | Make *Inspired Salvage* executable (wave A) | done |
| T-0320 | Make *MAX-8 Autonomous Warsuit* executable (wave A) | done |
| T-0321 | Make *Mobile Armory* executable (wave A) | done |
| T-0322 | Make *Visionary's Eye* executable (wave A) | done |
| T-0323 | One `wantOptions` check for card tests (directive #190, wave A.1) | done |
| T-0324 | One `deploysOrAttacks` for the deploy-or-attack trigger pair (directive #191, wave A.1) | done |
| T-0325 | One `register` copies each definition file into `Defs` and refuses a repeat (directive #192, wave A.1) | done |
| T-0326 | Shared test setup: `cardWithTrigger`, `deployPaid` and `activateChoosing` replace twelve per-card helpers (directive #193, wave A.1) | done |
| T-0327 | One `onHooks` for a printed ability on two hooks, in place of `deploysOrAttacks` (directive #194, wave B) | done |
| T-0328 | `deployPaid` takes a zone, and replaces `hoDeploy`, `stormDeployCard` and the inline paid deploys (directive #195, wave B) | done |
| T-0329 | One `ready` beside `exhaust`, which the Ready Phase calls (wave B harness, ahead of G4) | done |
| T-0330 | `OpReady`: a step readies each Subject asset that is Exhausted, with a ready event (wave B shape G4, directive #186 (1), (2)) | done |
| T-0331 | *Armored Charge*: regroup chosen allied Mechanized unit, it heals 5 and gains 2 armor (wave B card, directive #186 (2)) | done |
| T-0332 | *Tempest Runner*: exhaust to regroup another chosen allied unit in the same zone (wave B card, directive #186 (4)) | done |
| T-0333 | `Filter.Readiness`: a filter's readiness criterion, Readied or Exhausted (wave B shape G5) | done |
| T-0334 | *Visionary's Insight*: regroup up to one chosen exhausted allied asset (wave B card) | done |
| T-0335 | A mandatory discard cost (`CostDiscard` with `UpTo` 0) and *Enclave* (wave B shape G6, #120) | done |
| T-0336 | `Step.IfKilled`: a step that runs only if the damage step before it made an asset lethal (wave B shape G7) | done |
| T-0337 | *Frostfire Breath*: 2 damage to a chosen exhausted non-Scratch unit; if killed this way, draw a card (wave B card) | done |
| T-0338 | `ValueSourceDone` and `ValueSourceHandSize`: a value that reads what an earlier step did, and a discard of the whole hand (wave B shape G8) | done |
| T-0339 | Entry-state monitor: a unit readied before the state settles still entered Exhausted (wave B harness) | done |
| T-0340 | *All-Out War*: discard your hand, then +X power to a chosen allied asset, Scratch X, and Regroup every allied Scratch Company in Reserves (wave B card, #186 (3)) | done |
| T-0341 | `givePaid`, `enactAsk` and `handOf` replace the per-Maneuver paid-enactment wrappers, and `trunUnit` gives way to `exhausted` (directive #196, wave C harness) | done |
| T-0342 | `ValueSourceHealth`: a value that reads its source's Current Health, last-known once it has left (wave C shape G9) | done |
| T-0343 | `Filter.Bound`: a stat bound computed at each filter check, first the total Requisition yield of your structures (wave C shape G10) | done |
| T-0344 | `Trigger.Victim`: a combat-kill trigger fires only when the asset it killed matches a filter (wave C shape G11) | done |
| T-0345 | `HookAfterAttack`: an asset's trigger fires after its own Attack exchanges combat damage (wave C shape G12) | done |
| T-0346 | A discard X is all or nothing: "you may discard N. If you do" discards nothing with fewer than N cards, and isn't asked then (wave C shape G13, part 1) | done |
| T-0347 | A timed-out discard X choice discards nothing: `Decision.NoneOnTimeout` and `handPick` (wave C shape G13, part 2) | done |
| T-0348 | One `chooseZone` asks a choice between battlefield zones, and the free deploy calls it (wave C harness) | done |
| T-0349 | A move's destination chosen on placement with the target (wave C shape G14, sonnet) | done |
| T-0350 | *Sandstorm Lightbringer*: exhaust to move a chosen allied unit to the Main Theater or Reserves, the zone chosen on placement (wave C card) | done |
| T-0351 | *Redlined Brawler*: when it deploys, you may discard 2 cards; if you do, it moves to the Main Theater (wave C card) | done |
| T-0352 | *Piston Fist Prototype*: Aggressive 9, and after it attacks it moves to your Reserves (wave C card) | done |
| T-0353 | *Consuming Earth*: kill chosen opposing unit with power up to your structures' total Requisition yield (wave C card) | done |
| T-0354 | *Dread Manifestation*: when it attacks and kills another unit, you may move a chosen Main Theater unit to its controller's Reserves; opposing units in its zone have -2 power (wave C card, #182 (3)) | done |
| T-0355 | *Cathedral of Self*: T1, exhaust: deal damage equal to its Current Health to a chosen unit; a damage amount below 0 counts as 0 (wave C card, #200 (1)) | done |
| T-0356 | A departed source's Current Health from its last-known record, `resolution.at` as the one record of the running step, and `discardXFits` (#201 to #203; wave C cleanup, flash) | done |
| T-0357 | `atPlace` is the one way a test acts at a placement; `cathOnPlace`, `rbOnPlace` and `dreadMoves` go (#204; wave C cleanup, flash) | done |
| T-0358 | A look is one partitioned DecideLook (wave D shape G15, ADR 0010, sonnet) | done |
| T-0359 | A look lists its destinations in printed order (`Step.Look`): deploy, hand, discard pile, bottom; limits in printed order (SVY-R60); Devilhorn Scouting Party moves to it (wave D shape G15, sonnet) | done |
| T-0361 | Hourglass Diviner: when it deploys, look at the top 2, one into hand, the other on the bottom (SVY-R41, SVY-R60, #188 (2); wave D card, flash) | done |
| T-0362 | `Step.IfDiscarded`: a step runs only if the look just before it put a matching card into the discard pile (wave D shape G15, sonnet) | done |
| T-0363 | Samsara, Living Tempest: whenever it attacks, look at the top 2, one into hand, the other into the discard pile; a discarded maneuver deals 2 to the chosen asset (FR-TGT-001, SVY-R60, #188 (2); wave D card, flash) | done |
| T-0364 | Light of the World Soul: look at the top 7, deploy up to 2 unit cards for free, up to 1 of the others into hand, the rest on the bottom (SVY-R61, #188 (3); wave D card, flash) | done |
| T-0365 | The look takes its bounds from `pickBounds` and its destinations from one table, and moves to `look.go`; `engine-structs.md` follows (#205–#208; wave D.1 harness, flash) | done |
| T-0366 | The rules linter reads every engine test file, and the fences know the new test packages (#209; wave D.1 harness, flash) | done |
| T-0367 | Shared engine test helpers move into harness files, and the scene's stray methods follow (#210; wave D.1 harness, sonnet) | done |
| T-0368 | Tests set a match up through Game.Fixture, gated by access.Key (#211; wave D.1 harness, sonnet) | done |
| T-0369 | The harness becomes pkg/engine/enginetest, and engine tests become engine_test (#212; wave D.1 harness, sonnet) | done |
| T-0370 | Card tests move to pkg/engine/cardtests (#213; wave D.1 harness, sonnet) | done |
| T-0371 | Rule scenario tests move to pkg/engine/ruletests, and the docs follow (#214; wave D.1 harness, sonnet) | done |
| T-0372 | `pkg/sim`'s tests use `enginetest`, and their copy of the engine harness goes (#216; wave D.2 harness, flash) | done |
| T-0373 | `Fixture.Move` goes: a move that fires triggers is a rule step (#217; wave D.2 harness, flash) | done |
| T-0374 | The `takeCard` and `putCard` unit tests go back to `pkg/engine` (#218; wave D.2 harness, sonnet) | done |
| T-0375 | Card-only helpers leave `enginetest`, `path.go` and `factions.go` split by topic, and the package doc says what is true (#219, #222; wave D.2 harness, sonnet) | done |
| T-0376 | One name for each harness helper written twice (#220; wave D.2 harness, sonnet) | done |
| T-0377 | Harness names say what they do, with a doc comment each (#221; wave D.2 harness, sonnet) | done |
| T-0378 | Rule tests in `ruletests`, card tests in `cardtests` (#223; wave D.2 harness, sonnet) | done |
| T-0379 | `pkg/view`'s tests use `enginetest`'s scene, and their copy of it goes (#224; wave D.2 harness, flash) | done |
| T-0360 | `cardtown play` says what a partition answer is (wave D.2 harness, flash) | done |

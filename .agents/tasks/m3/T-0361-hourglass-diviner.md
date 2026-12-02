---
id: T-0361
title: "Hourglass Diviner: when it deploys, look at the top 2, one into your hand and the other on the bottom (SVY-R41, SVY-R60; wave D card, flash)"
kind: card
tier: flash
wave: D
status: queued
branch: m3/autoloop-wave-d/T-0361-hourglass-diviner
depends_on: [T-0359]
claims: [card:Hourglass Diviner]
cards: [Hourglass Diviner]
requirements: [FR-MOD-001]
---

## Goal
*Hourglass Diviner* executes: *"When this unit deploys, look at the top 2 cards of your deck. Put one into your hand and the other on the bottom of your deck."* (`data/cards/units-and-structures-concordia.csv`), a deploy trigger whose one step is T-0359's look with parts *into your hand* (exactly one) and *bottom of your deck* (the rest).

Covers (Inputs, Tests and Allowed Files written against the code of the day before it leaves `queued`):
- Its definition in `pkg/engine/cards/concordia.go`, and its name off `cards.NotYetExecutable` (`pkg/engine/cards/cards.go`).
- Card tests: the player's choice is carried out (one card into hand, the other on the bottom); a timeout puts the top card into hand and the other on the bottom (`SVY-R41`); directive #188 (2), the *Hourglass Diviner* half: with one card left in the deck, it goes into hand, and the look is still asked (`TestFR_MOD_001_LookTopIsHiddenSoNoFastPath` still applies, `FR-MOD-001` §1); with an empty deck nothing is asked.

## Log
- 2026-12-02 lead-architect (wave D run, session 4): Split off T-0359 (D2.4): the shape's three files and its two reference updates leave no room for the card's two. Holds #188 (2)'s *Hourglass Diviner* half.

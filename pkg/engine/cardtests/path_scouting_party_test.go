package cardtests

import (
	. "animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	. "animus-mundi/pkg/engine/enginetest"
	"strings"
	"testing"
)

// Tests for T-0223: Devilhorn Scouting Party (Path Maneuver, R0 T2): "Look at
// the top 3 cards of your deck. You may deploy a unit card with Requisition
// cost 3 or less from among them for free. Put the rest on the bottom of your
// deck in any order. Then, Scratch 1." (FR-MOD-001 4 and 6, FR-TRN-003a,
// FR-KWD-002m, FR-ZON-004, SVY-R41, SVY-R42, SVY-R43, directive #140 (3)).

func sctWantScratch(t *testing.T, s *Scene, inst *Instance, why string) {
	t.Helper()
	a := OnField(s.G, inst)
	if a == nil || a.Controller != 0 || !a.FaceDown || a.Zone != ZoneReserves {
		t.Errorf("%s: want a face-down Scratch Company in player 0's Reserves (FR-KWD-002m), got %v", why, a)
	}
}

func TestCard_DevilhornScoutingParty_DeploysAUnitCostingThreeForFree(t *testing.T) {
	// Covers: FR-MOD-001, FR-TRN-003a, FR-CST-001, FR-SET-004, FR-KWD-002m
	s, insts, man := LookScene(t, "Devilhorn Scouting Party", RealDeck("Chainbreaker Irregulars", "Devilhorn Guerrillas", "Devilhorn Sanction", "X"),
		[]string{SctDeploy(1, "Chainbreaker Irregulars", ZoneReserves), SctBottom(2, "Devilhorn Guerrillas"), SctBottom(3, "Devilhorn Sanction")}, nil)
	// The Irregulars (Reserves only) deploy or bottom, the Guerrillas and the Sanction bottom: 4.
	WantOneLook(t, s, 3, 4)
	SctNoZoneAsked(t, s)
	a := OnField(s.G, insts[0])
	if a == nil || a.Controller != 0 || a.Zone != ZoneReserves || a.FaceDown {
		t.Fatalf("the Irregulars are an asset in player 0's Reserves (FR-TRN-003a): %v", a)
	}
	if a.Exhausted {
		t.Errorf("a newly deployed asset enters Readied (FR-SET-004)")
	}
	if p := s.G.Players[0]; p.Req != 0 || p.Tac != 0 {
		t.Errorf("pool is R0 T0: the Maneuver's T2 paid, the deploy free: R%d T%d (FR-CST-001)", p.Req, p.Tac)
	}
	sctWantScratch(t, s, insts[3], "Scratch 1 takes the deck's new top, X")
	WantDeckOrder(t, s, insts, "the rest go to the bottom as chosen: Guerrillas, Sanction", 1, 2)
	if !InDiscardPile(s.G.Players[0], man) {
		t.Errorf("Scouting Party is in its owner's discard pile once resolved")
	}
}

func TestCard_DevilhornScoutingParty_OnlyUnitsCostingThreeOrLessAreOffered(t *testing.T) {
	// Covers: FR-ZON-004, FR-TRN-003a
	s, _, _ := LookScene(t, "Devilhorn Scouting Party", RealDeck("Devilhorn Guerrillas", "Devilhorn Sanction", "Chainbreaker Sneak", "X"), nil, nil)
	d := WantOneLook(t, s, 3, 4) // the Guerrillas, the Sanction and the Sneak bottom, and the Sneak to the Main Theater
	deploys := 0
	for _, o := range d.Options {
		if o.Part != 0 {
			continue
		}
		deploys++
		if o.Label != SctDeploy(3, "Chainbreaker Sneak", ZoneMainTheater) {
			t.Errorf("option %q deploys a card that is not a unit costing 3 or less (the printed Requisition cost, FR-ZON-004)", o.Label)
		}
	}
	if deploys != 1 {
		t.Errorf("want one deploy option, the Sneak to its only zone, got %d", deploys)
	}
}

func TestCard_DevilhornScoutingParty_NothingEligibleStillAsks(t *testing.T) {
	// Covers: FR-MOD-001
	s, insts, _ := LookScene(t, "Devilhorn Scouting Party", RealDeck("Devilhorn Guerrillas", "Devilhorn Sanction", "Steel Rain", "X"),
		[]string{SctBottom(3, "Steel Rain"), SctBottom(1, "Devilhorn Guerrillas"), SctBottom(2, "Devilhorn Sanction")}, nil)
	d := WantOneLook(t, s, 3, 3) // a deck inspection has no single-option fast path (FR-MOD-001 1)
	for _, o := range d.Options {
		if o.Part != 1 || !strings.HasSuffix(o.Label, ": bottom of your deck") {
			t.Errorf("nothing is eligible, yet option %q is not a bottom", o.Label)
		}
	}
	sctWantScratch(t, s, insts[3], "X is scratched after the look")
	WantDeckOrder(t, s, insts, "the deck is Steel Rain, Guerrillas, Sanction as chosen", 2, 0, 1)
}

func TestCard_DevilhornScoutingParty_TimeoutDeploysNothingAndStillScratches(t *testing.T) {
	// Covers: SVY-R41, SVY-R42, FR-MOD-001
	s, insts, _ := LookScene(t, "Devilhorn Scouting Party", RealDeck("Chainbreaker Irregulars", "Chainbreaker Sneak", "Devilhorn Guerrillas", "X"), nil, nil)
	WantOneLook(t, s, 3, 5) // the Irregulars and the Sneak (1 zone each) deploy or bottom; the Guerrillas (R4) bottom
	for _, i := range []int{0, 1} {
		if a := OnField(s.G, insts[i]); a != nil {
			t.Errorf("a timed-out look deploys nothing, but card %d is on the battlefield (SVY-R41)", i)
		}
	}
	sctWantScratch(t, s, insts[3], "a timed-out Scouting Party still Scratches 1")
	WantDeckOrder(t, s, insts, "the rest go to the bottom in the order seen, top first (SVY-R42)", 0, 1, 2)
}

func TestCard_DevilhornScoutingParty_ChosenBottomOrderKept(t *testing.T) {
	// Covers: FR-MOD-001, FR-KWD-002m
	s, insts, _ := LookScene(t, "Devilhorn Scouting Party", RealDeck("Devilhorn Guerrillas", "Devilhorn Sanction", "Steel Rain"),
		[]string{SctBottom(2, "Devilhorn Sanction"), SctBottom(3, "Steel Rain"), SctBottom(1, "Devilhorn Guerrillas")}, nil)
	WantOneLook(t, s, 3, 3)
	sctWantScratch(t, s, insts[1], "the Sanction, the highest of the chosen bottom order, is scratched")
	WantDeckOrder(t, s, insts, "the deck is Steel Rain, Guerrillas", 2, 0)
}

func TestCard_DevilhornScoutingParty_ZoneIsPartOfTheLook(t *testing.T) {
	// Covers: SVY-R43, FR-TRN-003a
	s, insts, _ := LookScene(t, "Devilhorn Scouting Party", func(*Scene) []*Card {
		return []*Card{Cost3Unit("Twin"), BlankManeuver("M1"), BlankManeuver("M2"), BlankManeuver("X")}
	}, []string{SctDeploy(1, "Twin", ZoneMainTheater), SctBottom(2, "M1"), SctBottom(3, "M2")}, nil)
	d := WantOneLook(t, s, 3, 5) // Twin to 2 zones or the bottom, M1 and M2 bottom
	for _, z := range []Zone{ZoneReserves, ZoneMainTheater} {
		found := false
		for _, o := range d.Options {
			if o.Label == SctDeploy(1, "Twin", z) {
				found = true
			}
		}
		if !found {
			t.Errorf("no option deploys the unit to %v, a printed Deployment Zone (FR-TRN-003a 1)", z)
		}
	}
	SctNoZoneAsked(t, s)
	a := OnField(s.G, insts[0])
	if a == nil || a.Controller != 0 || a.Zone != ZoneMainTheater {
		t.Errorf("the unit is an asset in player 0's Main Theater: %v", a)
	}
}

func TestCard_DevilhornScoutingParty_DeployTriggerFires(t *testing.T) {
	// Covers: SVY-R1
	var enemy *Asset
	s, insts, _ := LookScene(t, "Devilhorn Scouting Party", func(s *Scene) []*Card {
		return []*Card{s.Card("Saboteur"), BlankManeuver("M1"), BlankManeuver("M2"), BlankManeuver("X")}
	}, []string{SctDeploy(1, "Saboteur", ZoneReserves), SctBottom(2, "M1"), SctBottom(3, "M2")}, func(s *Scene) {
		enemy = s.Put(1, ZoneMainTheater, Unit("Enemy", 1, 5, ability.Keywords{}))
		s.Put(0, ZoneReserves, Unit("Ally", 1, 5, ability.Keywords{}))
	})
	sab := OnField(s.G, insts[0])
	if sab == nil || sab.Zone != ZoneReserves {
		t.Fatalf("Saboteur is deployed into Reserves: %v", sab)
	}
	s.WantDamage(enemy, 2)
	// The Scratch Company X becomes is also an allied unit, so the trigger may choose it.
	total := 0
	for _, a := range s.G.Assets() {
		if a.Controller == 0 {
			total += a.Damage
		}
	}
	if total != 1 {
		t.Errorf("its deploy trigger deals 1 damage to one allied unit, whichever it chose: player 0's assets took %d in all (a deploy is not a move, SVY-R1)", total)
	}
}

func TestCard_DevilhornScoutingParty_EmptyDeck(t *testing.T) {
	// Covers: FR-KWD-002m, FR-MOD-001
	s, _, man := LookScene(t, "Devilhorn Scouting Party", RealDeck(), nil, nil)
	if n := len(AskedKind(s, 0, DecideLook)); n != 0 {
		t.Errorf("an empty deck asks no DecideLook, got %d", n)
	}
	for _, a := range s.G.Assets() {
		if a.Controller == 0 && a.FaceDown {
			t.Errorf("Scratch on an empty deck deploys nothing: %v", a)
		}
	}
	if s.G.Outcome.Over {
		t.Errorf("a Scratch on an empty deck is safe, but the game is over: %+v (FR-KWD-002m)", s.G.Outcome)
	}
	if !InDiscardPile(s.G.Players[0], man) {
		t.Errorf("Scouting Party resolves and is in its owner's discard pile")
	}
}

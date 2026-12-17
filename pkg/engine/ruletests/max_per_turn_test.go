package ruletests

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for Trigger.MaxPerTurn (T-0054): a printed trigger limited to a fixed
// number of firings each turn, as on Animoceps Rager ("This ability triggers
// only once each turn"). FR-TRN-001 resets once-per-turn limits at the start of
// every turn, either player's. The limit counts firings (a trigger entering the
// pending buffer), not resolutions, and is kept per asset. Cards are synthetic:
// a damage-taken (HookDamaged) trigger that Scratches 1, observed with
// WantScratches. Damage-taken is FR-REP-004 Stage 5.
//
// This file does not compile until ability.Trigger has a MaxPerTurn int field;
// that is expected until T-0054 is implemented.

// --- the limit within one turn ---

// Covers: FR-REP-004
func TestFR_TRN_001_LimitedTriggerFiresOnceForTwoDamageInstancesInOneTurn(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(2)
	def := s.Put(1, ZoneMainTheater, Striker("Rager", 0, 9, ability.Keywords{}, Limited(1, Unbowed(nil, ScratchN(1)))))
	s.Do(s.Attack(h[0], def))
	s.WantScratches(1, 1, "the first damage instance fires the once-each-turn trigger (FR-REP-004 Stage 5)")
	s.Do(s.Attack(h[1], def))
	s.WantDamage(def, 2)
	s.WantScratches(1, 1, "a second damage instance in the same turn does not fire a trigger limited to once each turn (FR-TRN-001)")
}

func TestFR_TRN_001_UnlimitedTriggerStillFiresEveryTime(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(2)
	def := s.Put(1, ZoneMainTheater, Striker("Bowed", 0, 9, ability.Keywords{}, Limited(0, Unbowed(nil, ScratchN(1)))))
	s.Do(s.Attack(h[0], def))
	s.Do(s.Attack(h[1], def))
	s.WantScratches(1, 2, "MaxPerTurn 0 means no limit: each damage instance fires the trigger")
}

func TestFR_TRN_001_LimitOfTwoAllowsTwoFiringsAndNotAThird(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(3)
	def := s.Put(1, ZoneMainTheater, Striker("Twice", 0, 9, ability.Keywords{}, Limited(2, Unbowed(nil, ScratchN(1)))))
	s.Do(s.Attack(h[0], def))
	s.Do(s.Attack(h[1], def))
	s.WantScratches(1, 2, "MaxPerTurn 2 allows two firings in a turn")
	s.Do(s.Attack(h[2], def))
	s.WantDamage(def, 3)
	s.WantScratches(1, 2, "MaxPerTurn 2 does not allow a third firing in the same turn (FR-TRN-001)")
}

func TestFR_TRN_001_EachAssetHasItsOwnAllowance(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(4)
	trig := Limited(1, Unbowed(nil, ScratchN(1)))
	a := s.Put(1, ZoneMainTheater, Striker("Rager A", 0, 9, ability.Keywords{}, trig))
	b := s.Put(1, ZoneMainTheater, Striker("Rager B", 0, 9, ability.Keywords{}, trig))
	s.Do(s.Attack(h[0], a))
	s.Do(s.Attack(h[1], a))
	s.WantScratches(1, 1, "asset A fired once and is spent for the turn")
	s.Do(s.Attack(h[2], b))
	s.WantScratches(1, 2, "asset B has its own allowance, unaffected by asset A's firing")
	s.Do(s.Attack(h[3], b))
	s.WantScratches(1, 2, "asset B is also limited to one firing this turn")
}

// --- the limit resets every turn (FR-TRN-001) ---

func TestFR_TRN_001_LimitResetsOnTheControllersNextTurn(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(2)
	def := s.Put(1, ZoneMainTheater, Striker("Rager", 0, 9, ability.Keywords{}, Limited(1, Unbowed(nil, ScratchN(1)))))
	s.Do(s.Attack(h[0], def))
	s.WantScratches(1, 1, "fires on turn 1")
	s.EndTurn() // player 1's turn
	s.EndTurn() // player 0's turn again
	s.Do(s.Attack(h[1], def))
	s.WantScratches(1, 2, "once-per-turn limits reset at the start of each turn, so it fires again (FR-TRN-001)")
}

func TestFR_TRN_001_LimitResetsOnTheOpponentsNextTurn(t *testing.T) {
	// Player 0's Rager takes retaliation on player 0's turn, then takes
	// combat damage from player 1's attack on player 1's turn.
	s := NewScene(t)
	rager := s.Put(0, ZoneMainTheater, Striker("Rager", 1, 9, ability.Keywords{}, Limited(1, Unbowed(nil, ScratchN(1)))))
	wall := s.Put(1, ZoneMainTheater, Unit("Wall", 2, 9, ability.Keywords{}))
	s.Do(s.Attack(rager, wall)) // retaliation damages the Rager
	s.WantScratches(0, 1, "fires on player 0's own turn from retaliation")
	s.EndTurn()
	s.Do(s.Attack(wall, rager))
	s.WantScratches(0, 2, "the limit resets for player 1's turn, so damage on the opponent's turn fires it again (FR-TRN-001, every turn not only the controller's)")
}

func TestFR_TRN_001_OneFiringOnTheOpponentsTurnAndOneOnTheControllersNext(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(1)
	def := s.Put(1, ZoneMainTheater, Striker("Rager", 2, 9, ability.Keywords{}, Limited(1, Unbowed(nil, ScratchN(1)))))
	foe := s.Put(0, ZoneMainTheater, Unit("Foe", 1, 9, ability.Keywords{}))
	s.Do(s.Attack(h[0], def)) // opponent's turn (player 0's)
	s.WantScratches(1, 1, "one firing on the opponent's turn")
	s.EndTurn()
	s.Do(s.Attack(def, foe)) // controller's turn: retaliation damages the Rager
	s.WantScratches(1, 2, "one more firing on the controller's own turn (FR-TRN-001)")
}

// --- the limit counts firings, not resolutions ---

// Covers: FR-TGT-003
func TestFR_TRN_001_AFizzledFiringStillUsesTheTurnsAllowance(t *testing.T) {
	// The limited trigger deals 1 damage to a chosen opposing unit. On the
	// first firing the chosen unit leaves the battlefield before the trigger
	// resolves, so it fizzles. A second damage instance in the same turn must
	// not fire it again: the unit left to choose, Spare, takes no damage.
	s := NewScene(t)
	h := s.Hitters(2)
	fragile := s.Put(0, ZoneMainTheater, Unit("Fragile", 1, 1, ability.Keywords{}))
	spare := s.Put(0, ZoneMainTheater, Unit("Spare", 1, 9, ability.Keywords{}))
	trig := Limited(1, Unbowed([]ability.Target{Tgt(ability.AllegianceOpposing, ability.KindUnit, true)}, DmgTo(1, 0)))
	def := s.Put(1, ZoneMainTheater, Striker("Rager", 0, 9, ability.Keywords{}, trig))
	first := true
	s.Fx.SetChooser(1, func(_ *Game, d Decision) Answer {
		if d.Kind == DecideOrder {
			return Answer{}
		}
		want := spare
		if first {
			want = fragile
			first = false
		}
		for i, o := range d.Options {
			if o.Ref == want.ID {
				if want == fragile {
					s.Fx.Remove(fragile) // gone before resolution
				}
				return Answer{Picks: []int{i}}
			}
		}
		t.Errorf("wanted asset %d is not among the options of %q", want.ID, d.Prompt)
		return Answer{Timeout: true}
	})
	s.Do(s.Attack(h[0], def))
	if first {
		t.Fatalf("precondition: the first firing asked for a target")
	}
	s.Do(s.Attack(h[1], def))
	s.WantDamage(spare, 0)
	s.WantDamage(def, 2)
}

// --- Headquarters ---

// Covers: FR-REP-004
func TestFR_TRN_001_HeadquartersLimitedTriggerFiresOnceWhenAttackedTwice(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(2)
	hq1 := s.G.Players[1].HQ
	hq1.Inst.Card.Ability = &ability.Def{Triggers: []ability.Trigger{Limited(1, Unbowed(nil, ScratchN(1)))}}
	s.Do(s.Attack(h[0], hq1))
	s.WantScratches(1, 1, "a Headquarters dealt damage fires its damage-taken trigger (FR-REP-004 Stage 5)")
	s.Do(s.Attack(h[1], hq1))
	s.WantDamage(hq1, 2)
	s.WantScratches(1, 1, "the second attack on the Headquarters in the same turn does not fire the once-each-turn trigger (FR-TRN-001)")
}

// Covers: FR-REP-004
func TestFR_TRN_001_HeadquartersFiresAgainFromItsOwnAttacksRetaliationNextTurn(t *testing.T) {
	s := NewScene(t)
	h := s.Hitters(1)
	foe := s.Put(0, ZoneMainTheater, Unit("Foe", 3, 9, ability.Keywords{}))
	hq1 := s.G.Players[1].HQ
	hq1.Inst.Card.Ability = &ability.Def{Triggers: []ability.Trigger{Limited(1, Unbowed(nil, ScratchN(1)))}}
	s.Do(s.Attack(h[0], hq1))
	s.WantScratches(1, 1, "fires when attacked on turn 1")
	s.EndTurn()
	s.Do(s.Attack(hq1, foe)) // the Headquarters attacks; retaliation damages it
	s.WantScratches(1, 2, "the limit resets for the new turn, so retaliation damage to the attacking Headquarters fires it again (FR-TRN-001)")
}

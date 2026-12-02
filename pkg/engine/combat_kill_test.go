package engine

import (
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for the combat-kill hook (T-0080): a printed trigger that fires when its
// own asset, as the declared attacker, deals combat damage that leaves the
// defender lethal, so the death sweep after the Attack destroys it (FR-CBT-002
// Step 3, "Post-Attack & Combat-Kill Triggers"). Retaliation kills do not count
// (is_attacker false), and a fizzled Attack deals no combat damage (FR-CBT-002
// Step 3, "Combatant Target Check"). Like every trigger it is placed after the
// sweep, in APNAP order with the defender's death triggers (FR-TRG-003,
// FR-TRG-004).
//
// Cards are synthetic: a combat-kill trigger that Scratches 1, observed with
// wantScratches. Eternal Watchman is a later card task.
//
// This file does not compile until ability has a HookCombatKill constant; that
// is expected until T-0080 is implemented.

// combatKillTrigger is one "Whenever this attacks and kills, <steps>" ability.
func combatKillTrigger(steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookCombatKill, Effect: ability.Effect{Steps: steps}}
}

func TestFR_CBT_002_CombatKillTriggerFiresWhenTheAttackerKillsTheDefender(t *testing.T) {
	s := newScene(t)
	att := s.put(0, ZoneMainTheater, striker("Slayer", 3, 9, ability.Keywords{}, combatKillTrigger(scratchN(1))))
	def := s.put(1, ZoneMainTheater, unit("Victim", 0, 3, ability.Keywords{}))
	s.do(s.attack(att, def))
	if s.alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the combat damage")
	}
	s.wantScratches(0, 1, "the attacker's combat damage destroyed the defender, so its combat-kill trigger fires once and resolves (FR-CBT-002 Step 3)")
	s.wantScratches(1, 0, "the trigger belongs to the attacker's controller (FR-TRG-001)")
}

func TestFR_CBT_002_CombatKillTriggerFiresWhenTheDefenderIsAStructure(t *testing.T) {
	s := newScene(t)
	att := s.put(0, ZoneMainTheater, striker("Wrecker", 3, 9, ability.Keywords{}, combatKillTrigger(scratchN(1))))
	def := s.put(1, ZoneMainTheater, structure("Bunker", 0, 3, ability.Keywords{}))
	s.do(s.attack(att, def))
	if s.alive(def) {
		t.Fatalf("precondition: the structure is destroyed by the combat damage")
	}
	s.wantScratches(0, 1, "destroying a structure defender is a combat kill (FR-CBT-002 Step 3)")
}

func TestFR_CBT_002_CombatKillTriggerFiresFromAHeadquartersAttacker(t *testing.T) {
	s := newScene(t)
	p := s.g.Players[0]
	p.HQ.Inst.Card.Ability = &ability.Def{Triggers: []ability.Trigger{combatKillTrigger(scratchN(1))}}
	def := s.put(1, ZoneMainTheater, unit("Victim", 0, 3, ability.Keywords{}))
	s.do(s.attack(p.HQ, def))
	if s.alive(def) {
		t.Fatalf("precondition: the Headquarters' combat damage (3) destroys the unit")
	}
	s.wantScratches(0, 1, "a Headquarters that attacks and destroys its defender fires its combat-kill trigger (FR-CBT-002 Step 3)")
}

func TestFR_CBT_002_CombatKillTriggerDoesNotFireWhenTheDefenderSurvives(t *testing.T) {
	s := newScene(t)
	att := s.put(0, ZoneMainTheater, striker("Slayer", 2, 9, ability.Keywords{}, combatKillTrigger(scratchN(1))))
	def := s.put(1, ZoneMainTheater, unit("Wall", 0, 5, ability.Keywords{}))
	s.do(s.attack(att, def))
	if !s.alive(def) {
		t.Fatalf("precondition: the defender survives the combat damage")
	}
	s.wantScratches(0, 0, "the defender was not destroyed, so there is no combat kill (FR-CBT-002 Step 3)")
}

func TestFR_CBT_002_CombatKillTriggerDoesNotFireForTheDefender(t *testing.T) {
	// The defender's retaliation destroys the attacker, and the defender survives.
	s := newScene(t)
	att := s.put(0, ZoneMainTheater, unit("Rash Attacker", 1, 1, ability.Keywords{}))
	def := s.put(1, ZoneMainTheater, striker("Avenger", 5, 9, ability.Keywords{}, combatKillTrigger(scratchN(1))))
	s.do(s.attack(att, def))
	if s.alive(att) || !s.alive(def) {
		t.Fatalf("precondition: retaliation destroys the attacker and the defender survives (attacker alive=%v, defender alive=%v)", s.alive(att), s.alive(def))
	}
	s.wantScratches(1, 0, "a retaliation kill is not a combat kill, because the defender did not deal the damage as the declared attacker (FR-CBT-002 Step 3)")
	s.wantScratches(0, 0, "the attacker has no combat-kill trigger")
}

func TestFR_CBT_002_CombatKillTriggerDoesNotFireWhenTheAttackFizzles(t *testing.T) {
	// The attacker's attack trigger destroys the defender at Step 2. The Attack
	// then fizzles and deals no combat damage.
	s := newScene(t)
	opposing := allDamage(99, ability.Filter{Allegiance: ability.AllegianceOpposing, Kinds: ability.KindUnit})
	att := s.put(0, ZoneMainTheater, striker("Sniper", 3, 9, ability.Keywords{}, attackTrigger(opposing), combatKillTrigger(scratchN(1))))
	def := s.put(1, ZoneMainTheater, unit("Victim", 0, 3, ability.Keywords{}))
	s.do(s.attack(att, def))
	if s.alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the attack trigger before the Attack resolves")
	}
	s.wantScratches(0, 0, "a fizzled Attack deals no combat damage, so it kills nothing in combat (FR-CBT-002 Step 3, Combatant Target Check)")
}

func TestFR_TRG_003_CombatKillTriggerAndTheDefendersDeathTriggerAreAPNAP(t *testing.T) {
	// Both decks are empty and both triggers are Draw 1, so whichever resolves
	// first loses at its own sweep. The active player's combat-kill trigger is
	// placed first, the non-active player's death trigger above it, so player 1
	// resolves first and loses.
	s := newScene(t)
	s.g.Players[0].Deck = nil
	s.g.Players[1].Deck = nil
	att := s.put(0, ZoneMainTheater, striker("Slayer", 3, 9, ability.Keywords{}, combatKillTrigger(drawN(1))))
	def := s.put(1, ZoneMainTheater, mortal("Victim", 0, 3, killedTrigger(drawN(1))))
	s.do(s.attack(att, def))
	if s.alive(def) {
		t.Fatalf("precondition: the defender is destroyed by the combat damage")
	}
	wantPlaced(t, s, "the active player's combat-kill trigger is placed before the non-active player's death trigger (APNAP)",
		[]*Asset{att, def}, att, def)
	if o := s.g.Outcome; !o.Over || o.Draw || o.Winner != 0 {
		t.Errorf("the non-active player's death trigger resolves first (FR-TRG-003): player 1 draws from an empty deck and loses, outcome %+v", o)
	}
}

func TestFR_CBT_002_CombatKillTriggerFiresWhenTheAttackerDiesInTheSameSweep(t *testing.T) {
	// Covers: SVY-R56, FR-CBT-002, FR-ZON-004
	s := newScene(t)
	trig := ability.Trigger{Hook: ability.HookCombatKill, Effect: ability.Effect{
		Targets: []ability.Target{{Filter: ability.Filter{Kinds: ability.KindUnit}}},
		Steps: []ability.Step{
			{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectTarget, Target: 0},
			{Op: ability.OpMoveZone, To: ability.ZoneReserves, Subject: ability.SubjectSelf},
			scratchN(1),
		}}}
	att := s.put(0, ZoneMainTheater, striker("Taken", 3, 3, ability.Keywords{}, trig))
	att.Inst.Owner = 1
	def := s.put(1, ZoneMainTheater, unit("Trader", 3, 3, ability.Keywords{}))
	mine := s.put(0, ZoneMainTheater, unit("Mine", 1, 5, ability.Keywords{}))
	theirs := s.put(1, ZoneMainTheater, unit("Theirs", 1, 5, ability.Keywords{}))
	inst := att.Inst
	s.scriptPlan(0, nil, nil, pick(mine))
	s.script(1)
	type seen struct{ att, def bool }
	var placed []seen
	s.g.obs = &recorder{onEvent: func(e Event) {
		if e.Kind == EventPlace && e.Source == att.ID {
			placed = append(placed, seen{s.alive(att), s.alive(def)})
		}
	}}
	s.do(s.attack(att, def))
	if s.alive(att) || s.alive(def) {
		t.Fatalf("precondition: the attacker and the defender destroy each other")
	}
	if len(placed) < 2 {
		t.Fatalf("the combat-kill trigger is placed even though the attacker died in the same sweep (SVY-R56): got %d placements from it", len(placed))
	}
	if last := placed[len(placed)-1]; last.att || last.def {
		t.Errorf("the trigger is placed after the sweep: neither the attacker nor the defender is on the battlefield (FR-TRG-004), got %+v", last)
	}
	if n := len(s.asked(0)); n != 1 {
		t.Errorf("the attacker's last-known controller, player 0, is asked the target, got %d decisions (SVY-R56, FR-ZON-004)", n)
	}
	if n := len(s.asked(1)); n != 0 {
		t.Errorf("player 1 is asked nothing, got %d decisions", n)
	}
	if mine.Zone != ZoneReserves || !inAssets(s.g.Players[0].Reserves, mine) {
		t.Errorf("the chosen unit moves to player 0's Reserves (SVY-R56)")
	}
	if theirs.Zone != ZoneMainTheater {
		t.Errorf("the unchosen unit stays in the Main Theater")
	}
	if !inDiscardPile(s.g.Players[1], inst) {
		t.Errorf("the attacker's own move does nothing: its card stays in its owner's (player 1's) discard pile (SVY-R56)")
	}
	s.wantScratches(0, 1, "the trigger's other clauses still resolve (SVY-R56)")
	s.wantScratches(1, 0, "the Scratch Company goes to the last-known controller")
}

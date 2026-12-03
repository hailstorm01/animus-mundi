package engine

import (
	"animus-mundi/pkg/engine/ability"
	"testing"
)

type dealerBoard struct {
	s       *scene
	x, y, z *Asset
}

func newDealerBoard(t *testing.T) *dealerBoard {
	t.Helper()
	s := newScene(t)
	return &dealerBoard{
		s: s,
		x: s.put(1, ZoneMainTheater, unit("X", 4, 30, ability.Keywords{})),
		y: s.put(1, ZoneMainTheater, unit("Y", 1, 30, ability.Keywords{})),
		z: s.put(1, ZoneMainTheater, unit("Z", 2, 30, ability.Keywords{})),
	}
}

func anyUnit() ability.Target { return tgt(ability.AllegianceAny, ability.KindUnit, false) }

// dealerStep is "the unit chosen for slot dealer deals damage equal to its
// power to the unit chosen for slot target". dealer is the 1-based Step.Dealer.
func dealerStep(dealer, target int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourcePower},
		Subject: ability.SubjectTarget, Target: target, Dealer: dealer}
}

// dealerMode is "Chosen unit deals damage equal to its power to another chosen
// unit": slot 0 deals, slot 1 is dealt to.
func dealerMode() ability.Effect {
	return mode([]ability.Target{anyUnit(), anyUnit()}, dealerStep(1, 1))
}

func returnMode() ability.Effect {
	return mode([]ability.Target{anyUnit()}, ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget})
}

func wantDamageFrom(t *testing.T, g *Game, victim, dealer *Asset, amount int, why string) {
	t.Helper()
	ev := damageTo(g.Log, victim)
	if len(ev) != 1 || ev[0].Amount != amount || ev[0].Source != dealer.ID {
		t.Errorf("%s: damage events to %s = %+v, want one of %d from %s (SVY-R27)", why, victim, ev, amount, dealer)
	}
}

// armorStep is "chosen <slot> gains n armor".
func armorStep(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpAddArmor, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// deployTo deploys c from p's hand into the declared zone and returns its asset.
func (s *scene) deployTo(p PlayerID, c *Card, z Zone) *Asset {
	s.t.Helper()
	inst := s.give(p, c)
	s.do(Action{Kind: ActDeploy, Player: p, Card: inst.ID, Zone: z})
	return assetOf(s.g, c)
}

var (
	alliedUnitsOnly = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}
	redirectEvent   = ability.Replacement{
		Event:  ability.WouldBeDealtDamage,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame},
	}
)

// redirector is a structure printing the redirection above, with the given
// Maximum Health and keywords, and any triggers.
func redirector(name string, health int, kw ability.Keywords, trigs ...ability.Trigger) *Card {
	c := structure(name, 0, health, kw)
	c.Ability = &ability.Def{Triggers: trigs, Replacements: []ability.Replacement{redirectEvent}}
	return c
}

// dealToAlliedUnits has player 0 enact a free Maneuver dealing n damage to
// every allied unit, one damage instance per unit.
func (s *scene) dealToAlliedUnits(n int) { s.enactWith(nil, allDamage(n, alliedUnitsOnly)) }

// killStep is "kill each asset matching f".
func killStep(f ability.Filter) ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectAll, Filter: f}
}

// killer has player p deploy a unit whose deploy trigger runs steps.
func (s *scene) killer(p PlayerID, steps ...ability.Step) {
	s.t.Helper()
	s.deployFromHand(p, trigUnit("Killer", deployTrigger(steps...)))
}

var alliedUnits = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}

func guardianReplacement() ability.Replacement {
	return ability.Replacement{
		Event:  ability.WouldBeDestroyed,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true},
		Steps: []ability.Step{
			{Op: ability.OpReturnToHand, Subject: ability.SubjectReplaced},
			{Op: ability.OpDealDamage, Amount: ability.Value{N: 1}, Subject: ability.SubjectSelf},
		},
	}
}

// guardianStructure is a structure guardian with the given Maximum Health and triggers.
func guardianStructure(health int, trigs ...ability.Trigger) *Card {
	c := structure("Guardian", 1, health, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs, Replacements: []ability.Replacement{guardianReplacement()}}
	return c
}

// guardianUnit is a unit guardian with the given Maximum Health.
func guardianUnit(health int) *Card {
	c := unit("Guardian Unit", 1, health, ability.Keywords{})
	c.Ability = &ability.Def{Replacements: []ability.Replacement{guardianReplacement()}}
	return c
}

// sweep has player p deploy a sweeper that deals 1 damage to each unit matching f.
func (s *scene) sweep(p PlayerID, f ability.Filter) {
	s.t.Helper()
	s.deployFromHand(p, trigUnit("Sweeper", deployTrigger(allDamage(1, f))))
}

// eventSeq returns the Seq of the first event of the kind aimed at asset id, or 0.
func eventSeq(s *scene, kind string, id int) int {
	for _, e := range s.g.Log {
		if e.Kind == kind && e.Target == id {
			return e.Seq
		}
	}
	return 0
}

// replaceTargets returns the replaced asset IDs of the "replace" events, in log order.
func replaceTargets(s *scene) []int {
	var out []int
	for _, e := range eventsOfKind(s.g.Log, "replace") {
		out = append(out, e.Target)
	}
	return out
}

func wantReplaced(t *testing.T, s *scene, want ...*Asset) {
	t.Helper()
	got := replaceTargets(s)
	if len(got) != len(want) {
		t.Fatalf("replaced deaths (replace events' targets) = %v, want %d of them (FR-REP-001, SVY-R20, SVY-R22)", got, len(want))
	}
	for i, a := range want {
		if got[i] != a.ID {
			t.Errorf("replaced death %d = asset %d, want %s (%d) (FR-REP-001, SVY-R20, SVY-R22)", i+1, got[i], a, a.ID)
		}
	}
}

func noOrderAsked(t *testing.T, s *scene, p PlayerID) {
	t.Helper()
	for _, d := range s.asked(p) {
		if d.Kind == DecideOrder {
			t.Errorf("replaced deaths are not ordered by the player, but player %d was asked %q (SVY-R20, SVY-R22)", p, d.Prompt)
		}
	}
}

// replacementAsks returns the DecideReplacement questions (kind "Replacement")
// put to player p, in order. It compares the kind's string so the helper reads
// the decision events' kind the way replay does.
func replacementAsks(s *scene, p PlayerID) []Decision {
	var out []Decision
	for _, d := range s.asked(p) {
		if d.Kind.String() == "Replacement" {
			out = append(out, d)
		}
	}
	return out
}

// replaceSources returns the Source asset IDs of the "replace" events, in log order.
func replaceSources(s *scene) []int {
	var out []int
	for _, e := range eventsOfKind(s.g.Log, "replace") {
		out = append(out, e.Source)
	}
	return out
}

// wantOffered checks that decision d offers exactly the sources with the given IDs, in order.
func wantOffered(t *testing.T, d Decision, ids ...int) {
	t.Helper()
	if len(d.Options) != len(ids) {
		t.Fatalf("replacement question %q offers %d options, want %d (one per applicable replacement) (FR-REP-001, SVY-R23)", d.Prompt, len(d.Options), len(ids))
	}
	for i, id := range ids {
		if d.Options[i].Ref != id {
			t.Errorf("option %d of %q refers to asset %d, want %d (SVY-R11, SVY-R23)", i+1, d.Prompt, d.Options[i].Ref, id)
		}
	}
}

// unbowed is one "Unbowed: <steps>" ability, with chosen targets if any.
func unbowed(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDamaged, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// bowed is a unit printing the given Unbowed triggers.
func bowed(name string, power, health int, kw ability.Keywords, trigs ...ability.Trigger) *Card {
	c := unit(name, power, health, kw)
	c.Ability = &ability.Def{Triggers: trigs}
	return c
}

// healSelf is "this unit heals n". armorSelf is "this unit gains n armor".
func healSelf(n int) ability.Step {
	return ability.Step{Op: ability.OpHeal, Amount: ability.Value{N: n}, Subject: ability.SubjectSelf}
}

func armorSelf(n int) ability.Step {
	return ability.Step{Op: ability.OpAddArmor, Amount: ability.Value{N: n}, Subject: ability.SubjectSelf}
}

// putControlled places a Main Theater asset owned by owner but controlled by ctrl.
func (s *scene) putControlled(owner, ctrl PlayerID, c *Card) *Asset {
	a := s.put(owner, ZoneMainTheater, c)
	a.Controller = ctrl
	return a
}

// wantScratches fails unless p has exactly want face-down Scratch Companies.
func (s *scene) wantScratches(p PlayerID, want int, why string) {
	s.t.Helper()
	if got := faceDownCount(s.g.Players[p]); got != want {
		s.t.Errorf("player %d Scratch Companies = %d, want %d: %s", p, got, want, why)
	}
}

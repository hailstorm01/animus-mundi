package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"testing"
)

// DealerBoard is player 1's units X (power 4), Y (power 1) and Z (power 2), each
// with 30 health, in the Main Theater of a NewScene, for tests of a unit dealing
// damage equal to its power.
type DealerBoard struct {
	S       *Scene
	X, Y, Z *engine.Asset
}

// NewDealerBoard builds the DealerBoard.
func NewDealerBoard(t *testing.T) *DealerBoard {
	t.Helper()
	s := NewScene(t)
	return &DealerBoard{
		S: s,
		X: s.Put(1, engine.ZoneMainTheater, Unit("X", 4, 30, ability.Keywords{})),
		Y: s.Put(1, engine.ZoneMainTheater, Unit("Y", 1, 30, ability.Keywords{})),
		Z: s.Put(1, engine.ZoneMainTheater, Unit("Z", 2, 30, ability.Keywords{})),
	}
}

// AnyUnit is a chosen-target slot for one unit of either side, any zone.
func AnyUnit() ability.Target { return Tgt(ability.AllegianceAny, ability.KindUnit, false) }

// DealerStep is "the unit chosen for slot dealer deals damage equal to its
// power to the unit chosen for slot target". dealer is the 1-based Step.Dealer.
func DealerStep(dealer, target int) ability.Step {
	return ability.Step{Op: ability.OpDealDamage, Amount: ability.Value{From: ability.ValueSourcePower},
		Subject: ability.SubjectTarget, Target: target, Dealer: dealer}
}

// DealerMode is "Chosen unit deals damage equal to its power to another chosen
// unit": slot 0 deals, slot 1 is dealt to.
func DealerMode() ability.Effect {
	return Mode([]ability.Target{AnyUnit(), AnyUnit()}, DealerStep(1, 1))
}

// ReturnMode is a mode that returns one chosen unit of either side to its owner's hand.
func ReturnMode() ability.Effect {
	return Mode([]ability.Target{AnyUnit()}, ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectTarget})
}

// WantDamageFrom fails unless victim took exactly one damage event, of amount and
// dealt by dealer.
func WantDamageFrom(t *testing.T, g *engine.Game, victim, dealer *engine.Asset, amount int, why string) {
	t.Helper()
	ev := DamageTo(g.Log, victim)
	if len(ev) != 1 || ev[0].Amount != amount || ev[0].Source != dealer.ID {
		t.Errorf("%s: damage events to %s = %+v, want one of %d from %s (SVY-R27)", why, victim, ev, amount, dealer)
	}
}

// ArmorStep is "chosen <slot> gains n armor".
func ArmorStep(n, slot int) ability.Step {
	return ability.Step{Op: ability.OpAddArmor, Amount: ability.Value{N: n}, Subject: ability.SubjectTarget, Target: slot}
}

// DeployTo deploys c from p's hand into the declared zone and returns its asset.
func (s *Scene) DeployTo(p engine.PlayerID, c *engine.Card, z engine.Zone) *engine.Asset {
	s.T.Helper()
	inst := s.Give(p, c)
	s.Do(engine.Action{Kind: engine.ActDeploy, Player: p, Card: inst.ID, Zone: z})
	return AssetOf(s.G, c)
}

var redirectEvent = ability.Replacement{
	Event:  ability.WouldBeDealtDamage,
	Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, ZoneRef: ability.ZoneRefSame},
}

// Redirector is a structure printing the redirection above, with the given
// Maximum Health and keywords, and any triggers.
func Redirector(name string, health int, kw ability.Keywords, trigs ...ability.Trigger) *engine.Card {
	c := Structure(name, 0, health, kw)
	c.Ability = &ability.Def{Triggers: trigs, Replacements: []ability.Replacement{redirectEvent}}
	return c
}

// DealToAlliedUnits has player 0 enact a free Maneuver dealing n damage to
// every allied unit, one damage instance per unit. Like EnactWith, it first
// empties player 0's hand.
func (s *Scene) DealToAlliedUnits(n int) { s.EnactWith(nil, AllDamage(n, AlliedUnitFilter)) }

// KillStep is "kill each asset matching f".
func KillStep(f ability.Filter) ability.Step {
	return ability.Step{Op: ability.OpKill, Subject: ability.SubjectAll, Filter: f}
}

// Killer has player p deploy a unit whose deploy trigger runs steps.
func (s *Scene) Killer(p engine.PlayerID, steps ...ability.Step) {
	s.T.Helper()
	s.DeployFromHand(p, TrigUnit("Killer", DeployTrigger(steps...)))
}

// OtherAlliedUnits matches allied units other than the source, unlike AlliedUnitFilter.
var OtherAlliedUnits = ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Other: true}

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

// GuardianStructure is a structure guardian with the given Maximum Health and triggers.
func GuardianStructure(health int, trigs ...ability.Trigger) *engine.Card {
	c := Structure("Guardian", 1, health, ability.Keywords{})
	c.Ability = &ability.Def{Triggers: trigs, Replacements: []ability.Replacement{guardianReplacement()}}
	return c
}

// GuardianUnit is a unit guardian with the given Maximum Health.
func GuardianUnit(health int) *engine.Card {
	c := Unit("Guardian Unit", 1, health, ability.Keywords{})
	c.Ability = &ability.Def{Replacements: []ability.Replacement{guardianReplacement()}}
	return c
}

// Sweep has player p deploy a sweeper that deals 1 damage to each unit matching f.
func (s *Scene) Sweep(p engine.PlayerID, f ability.Filter) {
	s.T.Helper()
	s.DeployFromHand(p, TrigUnit("Sweeper", DeployTrigger(AllDamage(1, f))))
}

// EventSeq returns the Seq of the first event of the kind aimed at asset id, or 0.
func EventSeq(s *Scene, kind string, id int) int {
	for _, e := range s.G.Log {
		if e.Kind == kind && e.Target == id {
			return e.Seq
		}
	}
	return 0
}

// ReplaceTargets returns the replaced asset IDs of the "replace" events, in log order.
func ReplaceTargets(s *Scene) []int {
	var out []int
	for _, e := range EventsOfKind(s.G.Log, "replace") {
		out = append(out, e.Target)
	}
	return out
}

// WantReplaced fails unless the replace events of the log targeted exactly the
// assets in want, in order.
func WantReplaced(t *testing.T, s *Scene, want ...*engine.Asset) {
	t.Helper()
	got := ReplaceTargets(s)
	if len(got) != len(want) {
		t.Fatalf("replaced deaths (replace events' targets) = %v, want %d of them (FR-REP-001, SVY-R20, SVY-R22)", got, len(want))
	}
	for i, a := range want {
		if got[i] != a.ID {
			t.Errorf("replaced death %d = asset %d, want %s (%d) (FR-REP-001, SVY-R20, SVY-R22)", i+1, got[i], a, a.ID)
		}
	}
}

// NoOrderAsked fails if player p was asked a DecideOrder question.
func NoOrderAsked(t *testing.T, s *Scene, p engine.PlayerID) {
	t.Helper()
	for _, d := range s.Asked(p) {
		if d.Kind == engine.DecideOrder {
			t.Errorf("replaced deaths are not ordered by the player, but player %d was asked %q (SVY-R20, SVY-R22)", p, d.Prompt)
		}
	}
}

// ReplacementAsks returns the DecideReplacement questions (kind "Replacement")
// put to player p, in order. It compares the kind's string so the helper reads
// the decision events' kind the way replay does.
func ReplacementAsks(s *Scene, p engine.PlayerID) []engine.Decision {
	var out []engine.Decision
	for _, d := range s.Asked(p) {
		if d.Kind.String() == "Replacement" {
			out = append(out, d)
		}
	}
	return out
}

// ReplaceSources returns the Source asset IDs of the "replace" events, in log order.
func ReplaceSources(s *Scene) []int {
	var out []int
	for _, e := range EventsOfKind(s.G.Log, "replace") {
		out = append(out, e.Source)
	}
	return out
}

// WantOffered checks that decision d offers exactly the sources with the given IDs, in order.
func WantOffered(t *testing.T, d engine.Decision, ids ...int) {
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

// Unbowed is one "Unbowed: <steps>" ability, with chosen targets if any.
func Unbowed(targets []ability.Target, steps ...ability.Step) ability.Trigger {
	return ability.Trigger{Hook: ability.HookDamaged, Effect: ability.Effect{Targets: targets, Steps: steps}}
}

// HealSelf is "this unit heals n".
func HealSelf(n int) ability.Step {
	return ability.Step{Op: ability.OpHeal, Amount: ability.Value{N: n}, Subject: ability.SubjectSelf}
}

// ArmorSelf is "this unit gains n armor".
func ArmorSelf(n int) ability.Step {
	return ability.Step{Op: ability.OpAddArmor, Amount: ability.Value{N: n}, Subject: ability.SubjectSelf}
}

// PutControlled places a Main Theater asset owned by owner but controlled by ctrl.
func (s *Scene) PutControlled(owner, ctrl engine.PlayerID, c *engine.Card) *engine.Asset {
	a := s.Put(owner, engine.ZoneMainTheater, c)
	a.Controller = ctrl
	return a
}

// WantScratches fails unless p has exactly want face-down Scratch Companies.
func (s *Scene) WantScratches(p engine.PlayerID, want int, why string) {
	s.T.Helper()
	if got := FaceDownCount(s.G.Players[p]); got != want {
		s.T.Errorf("player %d Scratch Companies = %d, want %d: %s", p, got, want, why)
	}
}

// WantNoReplace fails if the log holds a replace event: the damage target was
// outside the replacement's filter.
func (s *Scene) WantNoReplace() {
	s.T.Helper()
	if n := len(EventsOfKind(s.G.Log, engine.EventReplace)); n != 0 {
		s.T.Errorf("the damage target is outside the filter, so no replace event; got %d (FR-REP-004 Stage 1)", n)
	}
}

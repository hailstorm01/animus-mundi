package engine_test

import (
	. "animus-mundi/pkg/engine"
	. "animus-mundi/pkg/engine/enginetest"
	"fmt"
	"strings"
	"testing"

	"animus-mundi/pkg/engine/ability"
)

// Tests for T-0191 (directive #129): an effect logs one event per asset or card
// it acts on. Cards are synthetic. Player 0 is the active player.

func TestEffectEvents_HealLogsTheDamageRemoved(t *testing.T) {
	s := NewScene(t)
	src := s.EffectSource(OnAlliedKinds(ability.OpHeal, 2, ability.KindStructure))
	hurt, scratched, whole := s.Wall(), s.Wall(), s.Wall()
	hurt.Damage, scratched.Damage = 3, 1
	from := len(s.G.Log)
	s.Do(Activate(src, 0))
	WantAssetEvents(t, EffectEvents(s.G, from, EventHeal), []*Asset{hurt, scratched, whole}, []int{2, 1, 0}, "%s heals %d")
	if hurt.Damage != 1 || scratched.Damage != 0 || whole.Damage != 0 {
		t.Errorf("damage %d, %d, %d after Heal 2, want 1, 0, 0", hurt.Damage, scratched.Damage, whole.Damage)
	}
}

func TestEffectEvents_ArmorLogsTheArmorAdded(t *testing.T) {
	s := NewScene(t)
	src := s.EffectSource(OnAlliedKinds(ability.OpAddArmor, 2, ability.KindStructure))
	bare, plated := s.Wall(), s.Wall()
	plated.Armor = 3
	from := len(s.G.Log)
	s.Do(Activate(src, 0))
	WantAssetEvents(t, EffectEvents(s.G, from, EventArmor), []*Asset{bare, plated}, []int{2, 2}, "%s gains %d Armor")
	if bare.Armor != 2 || plated.Armor != 5 {
		t.Errorf("Armor %d, %d, want 2, 5", bare.Armor, plated.Armor)
	}
}

func TestEffectEvents_PowerLogsThePowerChange(t *testing.T) {
	for _, n := range []int{2, -1} {
		t.Run(fmt.Sprintf("%+d", n), func(t *testing.T) {
			s := NewScene(t)
			src := s.EffectSource(OnAlliedKinds(ability.OpModifyStat, n, ability.KindStructure))
			a, b := s.Wall(), s.Wall()
			from := len(s.G.Log)
			s.Do(Activate(src, 0))
			WantAssetEvents(t, EffectEvents(s.G, from, EventPower), []*Asset{a, b}, []int{n, n}, "%s gets %+d power until end of turn")
			if a.TempPower() != n || b.TempPower() != n {
				t.Errorf("TempPower %d, %d, want %d", a.TempPower(), b.TempPower(), n)
			}
		})
	}
}

func TestEffectEvents_FaceDownAssetStaysHidden(t *testing.T) {
	for _, c := range []struct {
		op   ability.Op
		kind string
	}{
		{ability.OpHeal, EventHeal},
		{ability.OpAddArmor, EventArmor},
		{ability.OpModifyStat, EventPower},
	} {
		t.Run(c.kind, func(t *testing.T) {
			s := NewScene(t)
			src := s.EffectSource(OnAlliedKinds(c.op, 1, ability.KindUnit))
			fd := s.PutScratch(0)
			from := len(s.G.Log)
			s.Do(Activate(src, 0))
			found := false
			for _, e := range EffectEvents(s.G, from, c.kind) {
				if e.Target != fd.ID {
					continue
				}
				found = true
				if strings.Contains(e.Detail, "Filler") || e.Card != "" || !strings.HasPrefix(e.Detail, fd.String()) {
					t.Errorf("the event names the hidden card: card %q, detail %q", e.Card, e.Detail)
				}
			}
			if !found {
				t.Fatalf("no %s event for the face-down asset", c.kind)
			}
		})
	}
}

func TestEffectEvents_CardMoveNamesTheCardWhileItIsPublic(t *testing.T) {
	pile := ability.Target{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit, Zone: ability.ZoneDiscard}}
	for _, c := range []struct {
		op   ability.Op
		zone Zone
		text string
	}{
		{ability.OpReturnToHand, ZoneHand, "Relic returns to its owner's hand"},
		{ability.OpPutOnDeck, ZoneDeck, "Relic is put into its owner's deck"},
	} {
		t.Run(c.zone.String(), func(t *testing.T) {
			s := NewScene(t)
			inst := s.InDiscard(0, Unit("Relic", 1, 1, ability.Keywords{}))[0]
			a := s.Put(0, ZoneMainTheater, ActUnit("Recaller", nil, ability.Activated{
				Effect: ability.Effect{Targets: []ability.Target{pile}, Steps: []ability.Step{PtStep(c.op, 0)}},
			}))
			s.Script(0, Answer{Picks: []int{0}})
			inPileAtEvent := false
			s.Fx.SetObserver(&Recorder{OnEvent: func(e Event) {
				if e.Kind == EventCardMove {
					inPileAtEvent = InDiscardPile(s.G.Players[0], inst)
				}
			}})
			from := len(s.G.Log)
			s.Do(Activate(a, 0))
			got := EffectEvents(s.G, from, EventCardMove)
			if len(got) != 1 {
				t.Fatalf("%d card-move events, want 1: %+v", len(got), got)
			}
			e := got[0]
			if e.Card != "Relic" || e.Inst != inst.ID || e.Zone != c.zone.String() || e.Player != -1 || e.Detail != c.text {
				t.Errorf("event %+v, want card Relic, inst %d, zone %s, player -1, detail %q", e, inst.ID, c.zone, c.text)
			}
			if !inPileAtEvent {
				t.Errorf("the event was logged after the card left the discard pile")
			}
			if InDiscardPile(s.G.Players[0], inst) {
				t.Errorf("the card is still in the discard pile")
			}
		})
	}
}

// A card an earlier step moved out of the discard pile is gone (FR-TGT-003): the
// step doesn't move it again, doesn't count it and logs nothing, so a later move
// never names a card that went into a hand.
func TestEffectEvents_CardNoLongerInTheDiscardPileLogsNothing(t *testing.T) {
	s := NewScene(t)
	inst := s.Give(0, Unit("Relic", 1, 1, ability.Keywords{}))
	r := NewResolution(&StackItem{Controller: 0}, [][]*Instance{{inst}})
	from := len(s.G.Log)
	if n := s.G.RunStep(r, PtStep(ability.OpPutOnDeck, 0)); n != 0 {
		t.Errorf("the step did %d things, want 0", n)
	}
	if !InHand(s.G.Players[0], inst) {
		t.Errorf("the card left the hand")
	}
	if got := EffectEvents(s.G, from, EventCardMove); len(got) != 0 {
		t.Errorf("card-move events %+v, want none", got)
	}
}

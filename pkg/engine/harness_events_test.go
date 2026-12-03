package engine

import (
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// recordPlaced makes s record a copy of every item at the moment it is placed.
func recordPlaced(s *scene) *[]StackItem {
	var items []StackItem
	r := &recorder{}
	r.onEvent = func(e Event) {
		if e.Kind == "place" {
			items = append(items, *s.g.Stack[len(s.g.Stack)-1])
		}
	}
	s.fx.SetObserver(r)
	return &items
}

// Fixture lines. A carries an apostrophe so case 6 can swap it.
const (
	lineA = "Return chosen unit to its owner's hand."
	lineB = "Whenever you generate Tactics, draw a card."
	lineM = "Draw two cards."
)

const (
	unitHeader     = `"name","cardType","faction","subtypes","requisitionCost","tacticsCost","deploymentZones","rulesText","power","health","requisitionYield","tacticsYield","rarity","needsRework"`
	maneuverHeader = `"name","cardType","faction","requisitionCost","tacticsCost","rulesText","rarity","needsRework"`
)

// fixtureDir writes a data/cards-style directory: a unit "Test Unit" printing
// Ward then unitLines, a unit "Twin Unit" printing A twice, and a Maneuver
// "Test Maneuver" printing M.
func fixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	units := unitHeader + "\n" +
		`"Test Unit","UNIT","PATH","Infantry","1","0","MAIN_THEATER","Ward` + "\n" + lineA + "\n" + lineB + `","1","1","0","0","COMMON","false"` + "\n" +
		`"Twin Unit","UNIT","PATH","Infantry","1","0","MAIN_THEATER","` + lineA + "\n" + lineA + `","1","1","0","0","COMMON","false"` + "\n"
	maneuvers := maneuverHeader + "\n" +
		`"Test Maneuver","MANEUVER","PATH","0","1","` + lineM + `","COMMON","false"` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "units.csv"), []byte(units), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "maneuvers.csv"), []byte(maneuvers), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func mustLoad(t *testing.T, defs map[string]*ability.Def) map[string]*Card {
	t.Helper()
	cs, err := loadCards(fixtureDir(t), defs)
	if err != nil {
		t.Fatalf("loadCards: %v", err)
	}
	return cs
}

func wantLoadError(t *testing.T, defs map[string]*ability.Def, mustName ...string) {
	t.Helper()
	cs, err := loadCards(fixtureDir(t), defs)
	if err == nil {
		t.Fatal("expected an error")
	}
	if cs != nil {
		t.Fatalf("expected nil map, got %d cards", len(cs))
	}
	for _, s := range mustName {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("error %q should mention %q", err, s)
		}
	}
}

// shapeDef is a def on "Test Unit" that claims lineA and carries the given parts.
func shapeDef(d ability.Def) map[string]*ability.Def {
	d.Text = []string{lineA}
	return map[string]*ability.Def{"Test Unit": &d}
}

// opts builds n options labelled A, B, C... with Ref 100+i.
func opts(n int) []Option {
	out := make([]Option, n)
	for i := range out {
		out[i] = Option{Label: string(rune('A' + i)), Ref: 100 + i}
	}
	return out
}

// validPicks reports whether picks is a valid answer to d (FR-MOD-001 §5: no
// repeated option unless the card allows it).
func validPicks(d Decision, picks []int) bool {
	if len(picks) < d.Min || len(picks) > d.Max {
		return false
	}
	seen := map[int]bool{}
	for _, p := range picks {
		if p < 0 || p >= len(d.Options) {
			return false
		}
		if seen[p] && !d.Repeats {
			return false
		}
		seen[p] = true
	}
	return true
}

func invalidLogs(g *Game) []Event {
	var out []Event
	for _, e := range g.Log {
		if e.Kind == "invalid-answer" {
			out = append(out, e)
		}
	}
	return out
}

// wantSources reports every decision in ds whose Source is not want, and an
// empty ds.
func wantSources(t *testing.T, ds []Decision, want *Card) {
	t.Helper()
	if len(ds) == 0 {
		t.Fatalf("no decision was asked")
	}
	for i, d := range ds {
		if d.Source != want {
			t.Errorf("decision %d (%s, %q): Source %v, want %s", i, d.Kind, d.Prompt, d.Source, want.Name)
		}
	}
}

// effectEvents returns the events of kind logged from Log index from on.
func effectEvents(g *Game, from int, kind string) []Event {
	var out []Event
	for _, e := range g.Log[from:] {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// onAlliedKinds is a step acting on every allied asset of the given kinds.
func onAlliedKinds(op ability.Op, n int, kinds ability.Kinds) ability.Step {
	return ability.Step{Op: op, Amount: ability.Value{N: n}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: kinds}}
}

// effectSource is a unit in the Main Theater whose free ability runs step.
func (s *scene) effectSource(step ability.Step) *Asset {
	return s.put(0, ZoneMainTheater, actUnit("Engine", nil, actAbility(nil, step)))
}

func (s *scene) wall() *Asset {
	return s.put(0, ZoneMainTheater, structure("Wall", 0, 9, ability.Keywords{}))
}

// wantAssetEvents checks one event per asset, in order: its target, its amount
// and its line, with no acting player and no card.
func wantAssetEvents(t *testing.T, got []Event, as []*Asset, amounts []int, format string) {
	t.Helper()
	if len(got) != len(as) {
		t.Fatalf("%d events, want one per asset (%d): %+v", len(got), len(as), got)
	}
	for i, a := range as {
		e := got[i]
		if e.Target != a.ID || e.Amount != amounts[i] || e.Player != -1 || e.Card != "" {
			t.Errorf("event %d: target %d, amount %d, player %d, card %q; want target %d, amount %d, player -1, no card",
				i, e.Target, e.Amount, e.Player, e.Card, a.ID, amounts[i])
		}
		if want := fmt.Sprintf(format, a, amounts[i]); e.Detail != want {
			t.Errorf("event %d: detail %q, want %q", i, e.Detail, want)
		}
	}
}

// damageEvents returns the damage events of log, in order.
func damageEvents(log []Event) []Event { return eventsOfKind(log, "damage") }

// recorder is an Observer that keeps everything it is told. The optional hooks
// let a test act on each notification as it arrives.
type recorder struct {
	events    []Event
	settled   []Snapshot
	onEvent   func(e Event)
	onSettled func(s Snapshot)
}

func (r *recorder) Event(e Event) {
	r.events = append(r.events, e)
	if r.onEvent != nil {
		r.onEvent(e)
	}
}

func (r *recorder) Settled(s Snapshot) {
	r.settled = append(r.settled, s)
	if r.onSettled != nil {
		r.onSettled(s)
	}
}

func eventsOfKind(log []Event, kind string) []Event {
	var out []Event
	for _, e := range log {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// yieldStructure puts a structure with Requisition yield n into the Main Theater for p.
func yieldStructure(s *scene, p PlayerID, name string, n int) *Asset {
	c := structure(name, 0, 9, ability.Keywords{})
	c.ReqYield = n
	return s.put(p, ZoneMainTheater, c)
}

// boundDestroyed reports whether the log from index from holds a destroy event for a.
func boundDestroyed(s *scene, from int, a *Asset) bool {
	for _, e := range s.g.Log[from:] {
		if e.Kind == EventDestroy && (e.Source == a.ID || e.Target == a.ID) {
			return true
		}
	}
	return false
}

// exhausted exhausts a and returns it.
func exhausted(a *Asset) *Asset {
	a.Exhausted = true
	return a
}

// fsSub gives c the printed subtypes subs and returns it.
func fsSub(c *Card, subs ...string) *Card {
	c.Subtypes = subs
	return c
}

func inAssets(list []*Asset, a *Asset) bool {
	for _, x := range list {
		if x == a {
			return true
		}
	}
	return false
}

// flushedItems flushes the trigger buffer and returns the items it placed.
func flushedItems(s *scene) []*StackItem {
	s.t.Helper()
	before := len(s.g.Stack)
	s.g.flushTriggers()
	return append([]*StackItem(nil), s.g.Stack[before:]...)
}

func wantLocked(t *testing.T, it *StackItem, zone Zone, p PlayerID, why string) {
	t.Helper()
	if it.Locked == nil {
		t.Fatalf("%s: the item locked no zone, want %v (player %d)", why, zone, p)
	}
	if it.Locked.Zone != zone {
		t.Errorf("%s: locked zone is %v, want %v", why, it.Locked.Zone, zone)
	}
	if zone != ZoneMainTheater && it.Locked.Player != p {
		t.Errorf("%s: locked zone belongs to player %d, want %d (FR-ZON-001)", why, it.Locked.Player, p)
	}
}

func mhWant(t *testing.T, s *scene, a *Asset, maxH, cur, dmg int, when string) {
	t.Helper()
	if got := s.g.MaxHealth(a); got != maxH {
		t.Errorf("%s: Maximum Health %d, want %d (FR-LAY-002)", when, got, maxH)
	}
	if got := s.g.CurrentHealth(a); got != cur {
		t.Errorf("%s: Current Health %d, want %d (FR-LAY-002)", when, got, cur)
	}
	if a.Damage != dmg {
		t.Errorf("%s: Damage %d, want %d (a Maximum Health change adds no damage counters, FR-LAY-002)", when, a.Damage, dmg)
	}
}

func mhEventsNaming(s *scene, from int, kind string, a *Asset) int {
	n := 0
	for _, e := range effectEvents(s.g, from, kind) {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

func returnSelf() ability.Step {
	return ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectSelf}
}

func inZone(list []*Instance, inst *Instance) bool {
	for _, x := range list {
		if x == inst {
			return true
		}
	}
	return false
}

// killOnP1 has a 5/9 hitter of player 0 kill the given card, played by
// player 1. It returns the dead card's instance.
func killOnP1(s *scene, c *Card) *Instance {
	s.t.Helper()
	att := s.put(0, ZoneMainTheater, unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.put(1, ZoneMainTheater, c)
	inst := def.Inst
	s.do(s.attack(att, def))
	if s.alive(def) {
		s.t.Fatalf("precondition: the unit is destroyed by the combat")
	}
	return inst
}

// placedOrder returns the IDs of the given assets in the order their triggers
// were placed on the stack, from the match log. Other triggers are ignored.
func placedOrder(s *scene, of ...*Asset) []int {
	want := map[int]bool{}
	for _, a := range of {
		want[a.ID] = true
	}
	var out []int
	for _, e := range s.g.Log {
		if e.Kind == "place" && strings.Contains(e.Detail, "places ability") && want[e.Source] {
			out = append(out, e.Source)
		}
	}
	return out
}

func wantPlaced(t *testing.T, s *scene, why string, want []*Asset, of ...*Asset) {
	t.Helper()
	ids := make([]int, len(want))
	for i, a := range want {
		ids[i] = a.ID
	}
	if got := placedOrder(s, of...); !reflect.DeepEqual(got, ids) {
		t.Errorf("%s: triggers should be placed in the order of sources %v, got %v (FR-MOD-001 sec. 6, SVY-R7, FR-TRG-003)", why, ids, got)
	}
}

// tgtZone is one "chosen" slot with the given conjunction filter and zone.
func tgtZone(a ability.Allegiance, k ability.Kinds, nonScratch bool, z ability.Zone) ability.Target {
	f := ability.Filter{Allegiance: a, Kinds: k, Zone: z}
	if nonScratch {
		f.Scratch = ability.ScratchExcluded
	}
	return ability.Target{Filter: f}
}

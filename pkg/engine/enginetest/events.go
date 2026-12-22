package enginetest

import (
	"animus-mundi/pkg/engine"
	"animus-mundi/pkg/engine/ability"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// RecordPlaced makes s record a copy of every item at the moment it is placed.
func RecordPlaced(s *Scene) *[]engine.StackItem {
	var items []engine.StackItem
	r := &Recorder{}
	r.OnEvent = func(e engine.Event) {
		if e.Kind == "place" {
			items = append(items, *s.G.Stack[len(s.G.Stack)-1])
		}
	}
	s.Fx.SetObserver(r)
	return &items
}

// AggressiveItems counts the Aggressive keyword items among the placed items (RecordPlaced).
func AggressiveItems(items []engine.StackItem) int {
	n := 0
	for _, it := range items {
		if it.Kind == engine.StackAbility && it.FromKeyword == ability.KeywordTriggerAggressive {
			n++
		}
	}
	return n
}

// The rules-text lines FixtureDir prints on its cards.
const (
	// LineA is a line with an apostrophe in it, printed once by "Test Unit" and twice by "Twin Unit".
	LineA = "Return chosen unit to its owner's hand."
	// LineB is the line "Test Unit" prints after LineA.
	LineB = "Whenever you generate Tactics, draw a card."
	// LineM is the one line "Test Maneuver" prints.
	LineM = "Draw two cards."
)

// The CSV header rows of the files FixtureDir writes.
const (
	// UnitHeader is the header row of units.csv.
	UnitHeader = `"name","cardType","faction","subtypes","requisitionCost","tacticsCost","deploymentZones","rulesText","power","health","requisitionYield","tacticsYield","rarity","needsRework"`
	// ManeuverHeader is the header row of maneuvers.csv.
	ManeuverHeader = `"name","cardType","faction","requisitionCost","tacticsCost","rulesText","rarity","needsRework"`
)

// FixtureDir writes a data/cards-style directory in a temporary folder and
// returns its path. units.csv holds "Test Unit", printing Ward, LineA and
// LineB, and "Twin Unit", printing LineA twice; maneuvers.csv holds "Test
// Maneuver", printing LineM.
func FixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	units := UnitHeader + "\n" +
		`"Test Unit","UNIT","PATH","Infantry","1","0","MAIN_THEATER","Ward` + "\n" + LineA + "\n" + LineB + `","1","1","0","0","COMMON","false"` + "\n" +
		`"Twin Unit","UNIT","PATH","Infantry","1","0","MAIN_THEATER","` + LineA + "\n" + LineA + `","1","1","0","0","COMMON","false"` + "\n"
	maneuvers := ManeuverHeader + "\n" +
		`"Test Maneuver","MANEUVER","PATH","0","1","` + LineM + `","COMMON","false"` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "units.csv"), []byte(units), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "maneuvers.csv"), []byte(maneuvers), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ShapeDef is a def on "Test Unit" that claims LineA and carries the given parts.
func ShapeDef(d ability.Def) map[string]*ability.Def {
	d.Text = []string{LineA}
	return map[string]*ability.Def{"Test Unit": &d}
}

// Opts builds n options labelled A, B, C... with Ref 100+i.
func Opts(n int) []engine.Option {
	out := make([]engine.Option, n)
	for i := range out {
		out[i] = engine.Option{Label: string(rune('A' + i)), Ref: 100 + i}
	}
	return out
}

// ValidPicks reports whether picks is a valid answer to d (FR-MOD-001 §5: no
// repeated option unless the card allows it).
func ValidPicks(d engine.Decision, picks []int) bool {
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

// InvalidLogs returns the invalid-answer events in g's log, in order.
func InvalidLogs(g *engine.Game) []engine.Event {
	var out []engine.Event
	for _, e := range g.Log {
		if e.Kind == "invalid-answer" {
			out = append(out, e)
		}
	}
	return out
}

// WantSources reports every decision in ds whose Source is not want, and an
// empty ds.
func WantSources(t *testing.T, ds []engine.Decision, want *engine.Card) {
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

// EffectEvents returns the events of kind logged from Log index from on.
func EffectEvents(g *engine.Game, from int, kind string) []engine.Event {
	var out []engine.Event
	for _, e := range g.Log[from:] {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// OnAlliedKinds is a step acting on every allied asset of the given kinds.
func OnAlliedKinds(op ability.Op, n int, kinds ability.Kinds) ability.Step {
	return ability.Step{Op: op, Amount: ability.Value{N: n}, Subject: ability.SubjectAll,
		Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: kinds}}
}

// EffectSource is a unit in the Main Theater whose free ability runs step.
func (s *Scene) EffectSource(step ability.Step) *engine.Asset {
	return s.Put(0, engine.ZoneMainTheater, ActivatedUnit("Engine", nil, ActivatedAbility(nil, step)))
}

// Wall puts a 0/9 structure named "Wall" into player 0's Main Theater and returns it.
func (s *Scene) Wall() *engine.Asset {
	return s.Put(0, engine.ZoneMainTheater, Structure("Wall", 0, 9, ability.Keywords{}))
}

// WantAssetEvents checks one event per asset, in order: its target, its amount
// and its line, with no acting player and no card.
func WantAssetEvents(t *testing.T, got []engine.Event, as []*engine.Asset, amounts []int, format string) {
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

// DamageEvents returns the damage events of log, in order.
func DamageEvents(log []engine.Event) []engine.Event { return EventsOfKind(log, "damage") }

// Recorder is an Observer that keeps everything it is told. The optional hooks
// let a test act on each notification as it arrives.
type Recorder struct {
	Events       []engine.Event
	SettledSnaps []engine.Snapshot
	OnEvent      func(e engine.Event)
	OnSettled    func(s engine.Snapshot)
}

// Event keeps e, then calls OnEvent on it if that is set.
func (r *Recorder) Event(e engine.Event) {
	r.Events = append(r.Events, e)
	if r.OnEvent != nil {
		r.OnEvent(e)
	}
}

// Settled keeps the snapshot s, then calls OnSettled on it if that is set.
func (r *Recorder) Settled(s engine.Snapshot) {
	r.SettledSnaps = append(r.SettledSnaps, s)
	if r.OnSettled != nil {
		r.OnSettled(s)
	}
}

// EventsOfKind returns the events of log whose Kind is kind, in order.
func EventsOfKind(log []engine.Event, kind string) []engine.Event {
	var out []engine.Event
	for _, e := range log {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// YieldStructure puts a structure with Requisition yield n into the Main Theater for p.
func YieldStructure(s *Scene, p engine.PlayerID, name string, n int) *engine.Asset {
	c := Structure(name, 0, 9, ability.Keywords{})
	c.ReqYield = n
	return s.Put(p, engine.ZoneMainTheater, c)
}

// BoundDestroyed reports whether the log from index from holds a destroy event for a.
func BoundDestroyed(s *Scene, from int, a *engine.Asset) bool {
	for _, e := range s.G.Log[from:] {
		if e.Kind == engine.EventDestroy && (e.Source == a.ID || e.Target == a.ID) {
			return true
		}
	}
	return false
}

// Exhausted exhausts a and returns it.
func Exhausted(a *engine.Asset) *engine.Asset {
	a.Exhausted = true
	return a
}

// WithSubtypes gives c the printed subtypes subs and returns it.
func WithSubtypes(c *engine.Card, subs ...string) *engine.Card {
	c.Subtypes = subs
	return c
}

// WantLocked fails unless the stack item locked a zone: it must be zone and, unless that is
// the Main Theater, belong to player p.
func WantLocked(t *testing.T, it *engine.StackItem, zone engine.Zone, p engine.PlayerID, why string) {
	t.Helper()
	if it.Locked == nil {
		t.Fatalf("%s: the item locked no zone, want %v (player %d)", why, zone, p)
	}
	if it.Locked.Zone != zone {
		t.Errorf("%s: locked zone is %v, want %v", why, it.Locked.Zone, zone)
	}
	if zone != engine.ZoneMainTheater && it.Locked.Player != p {
		t.Errorf("%s: locked zone belongs to player %d, want %d (FR-ZON-001)", why, it.Locked.Player, p)
	}
}

// WantHealth fails unless a has Maximum Health maxH, Current Health cur and dmg
// damage counters; when names the moment in the failure message.
func WantHealth(t *testing.T, s *Scene, a *engine.Asset, maxH, cur, dmg int, when string) {
	t.Helper()
	if got := s.G.MaxHealth(a); got != maxH {
		t.Errorf("%s: Maximum Health %d, want %d (FR-LAY-002)", when, got, maxH)
	}
	if got := s.G.CurrentHealth(a); got != cur {
		t.Errorf("%s: Current Health %d, want %d (FR-LAY-002)", when, got, cur)
	}
	if a.Damage != dmg {
		t.Errorf("%s: Damage %d, want %d (a Maximum Health change adds no damage counters, FR-LAY-002)", when, a.Damage, dmg)
	}
}

// CountEventsTargeting counts the events of kind logged from Log index from on
// whose Target is a.
func CountEventsTargeting(s *Scene, from int, kind string, a *engine.Asset) int {
	n := 0
	for _, e := range EffectEvents(s.G, from, kind) {
		if e.Target == a.ID {
			n++
		}
	}
	return n
}

// ReturnSelf is a step returning its own source to its owner's hand.
func ReturnSelf() ability.Step {
	return ability.Step{Op: ability.OpReturnToHand, Subject: ability.SubjectSelf}
}

// KillOnP1 has a 5/9 hitter of player 0 kill the given card, played by
// player 1. It returns the dead card's instance.
func KillOnP1(s *Scene, c *engine.Card) *engine.Instance {
	s.T.Helper()
	att := s.Put(0, engine.ZoneMainTheater, Unit("Hitter", 5, 9, ability.Keywords{}))
	def := s.Put(1, engine.ZoneMainTheater, c)
	inst := def.Inst
	s.Do(s.Attack(att, def))
	if s.Alive(def) {
		s.T.Fatalf("precondition: the unit is destroyed by the combat")
	}
	return inst
}

// PlacedOrder returns the IDs of the given assets in the order their triggers
// were placed on the stack, from the match log. Other triggers are ignored.
func PlacedOrder(s *Scene, of ...*engine.Asset) []int {
	want := map[int]bool{}
	for _, a := range of {
		want[a.ID] = true
	}
	var out []int
	for _, e := range s.G.Log {
		if e.Kind == "place" && strings.Contains(e.Detail, "places ability") && want[e.Source] {
			out = append(out, e.Source)
		}
	}
	return out
}

// WantPlaced fails unless the triggers of the assets in of were placed on the
// stack in the order of the sources in want; why names the case in the failure message.
func WantPlaced(t *testing.T, s *Scene, why string, want []*engine.Asset, of ...*engine.Asset) {
	t.Helper()
	ids := make([]int, len(want))
	for i, a := range want {
		ids[i] = a.ID
	}
	if got := PlacedOrder(s, of...); !reflect.DeepEqual(got, ids) {
		t.Errorf("%s: triggers should be placed in the order of sources %v, got %v (FR-MOD-001 sec. 6, SVY-R7, FR-TRG-003)", why, ids, got)
	}
}

// TgtZone is one "chosen" slot with the given conjunction filter and zone.
func TgtZone(a ability.Allegiance, k ability.Kinds, nonScratch bool, z ability.Zone) ability.Target {
	f := ability.Filter{Allegiance: a, Kinds: k, Zone: z}
	if nonScratch {
		f.Scratch = ability.ScratchExcluded
	}
	return ability.Target{Filter: f}
}

// SnapOf returns the asset with id in s's Main Theater.
func SnapOf(t *testing.T, s engine.Snapshot, id int) engine.AssetSnap {
	t.Helper()
	for _, a := range s.Theater {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("no asset %d in the Main Theater of the snapshot", id)
	return engine.AssetSnap{}
}

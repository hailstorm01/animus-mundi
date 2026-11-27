// Package cards holds the card definitions built from ability shapes
// (ADR-0004) and the allowlist of cards that cannot run yet.
// It imports only package ability.
package cards

import "animus-mundi/pkg/engine/ability"

// Defs maps a card name to its ability definition.
var Defs = map[string]*ability.Def{}

// register adds one definition file's map to Defs. It panics, naming the card,
// if a name is already there: Go rejects a repeated key inside one map literal
// but not across files, so a card defined in two files would otherwise compile,
// and whichever init ran last would win.
func register(defs map[string]*ability.Def) {
	for name, def := range defs {
		if _, ok := Defs[name]; ok {
			panic("cards: " + name + " is defined twice")
		}
		Defs[name] = def
	}
}

// onHooks builds one printed ability that fires on more than one hook, such as
// "Whenever this unit deploys or attacks" (HookDeploy, HookAttacks) or "When
// this unit deploys or is killed" (HookDeploy, HookKilled). It returns one copy
// of t per hook, in the order given, each with that Hook; t's own Hook is not
// used. The copies share t's Effect slices, which is safe because definitions
// are read-only package values.
func onHooks(t ability.Trigger, hooks ...ability.Hook) []ability.Trigger {
	triggers := make([]ability.Trigger, len(hooks))
	for i, h := range hooks {
		triggers[i] = t
		triggers[i].Hook = h
	}
	return triggers
}

// NotYetExecutable lists, sorted, every card in data/cards the kernel cannot
// execute yet (pkg/cardcheck's TestCards_Executable). Card tasks remove names
// from it; M3 is done when it is empty.
var NotYetExecutable = []string{
	"All-Out War",
	"Armored Charge",
	"Awaken Nightmare",
	"Cathedral of Self",
	"Command Barge",
	"Comms Relay",
	"Consuming Earth",
	"Dolus Infusion",
	"Dominator Warsuit",
	"Dread Manifestation",
	"Encampment",
	"Enclave",
	"Field Mechanic",
	"Flickering Ember",
	"Forgemaster's Resilience",
	"Frostfire Breath",
	"Gemstone Titan",
	"Hourglass Diviner",
	"Land Fortress",
	"Light of the World Soul",
	"Macrocannon Barrage",
	"Mage Seeker's Inquisition",
	"March of Progress",
	"NO-AH-5",
	"Natural Attunement",
	"Piston Fist",
	"Piston Fist Prototype",
	"Popup Bunker",
	"Rage's Wake",
	"Railway Reinforcements",
	"Redline Infusion",
	"Redlined Brawler",
	"Reverberating Terror",
	"Rift",
	"Samsara, Living Tempest",
	"Sandstorm Lightbringer",
	"Screaming Palisade",
	"Stardust Colossus",
	"Tempest Runner",
	"Tempest Surge",
	"Tidal Leviathan",
	"Visionary's Insight",
	"World Soul Messenger",
}

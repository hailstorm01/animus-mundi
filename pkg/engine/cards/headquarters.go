package cards

import "animus-mundi/pkg/engine/ability"

func init() {
	register(headquartersDefs)
}

// headquartersDefs holds ability definitions for Headquarters cards.
var headquartersDefs = map[string]*ability.Def{
	"Animoceps Rager": {
		Text: []string{"Whenever this Headquarters is dealt damage, Scratch 1. This ability triggers only once each turn."},
		Triggers: []ability.Trigger{
			{
				Hook:       ability.HookDamaged,
				MaxPerTurn: 1,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:     ability.OpScratch,
							Amount: ability.Value{N: 1},
						},
					},
				},
			},
		},
	},
	"Enclave": {
		Text: []string{"Discard a card, exhaust: Regroup up to 2 chosen allied units."},
		Activated: []ability.Activated{{
			Costs: []ability.Cost{{Kind: ability.CostDiscard}, {Kind: ability.CostExhaustSelf}},
			Effect: ability.Effect{
				Targets: []ability.Target{{Filter: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindUnit}, UpTo: 2}},
				Steps:   []ability.Step{{Op: ability.OpReady, Subject: ability.SubjectTarget, Target: 0}},
			},
		}},
	},
	"Eternal Watchman": {
		Text: []string{"Whenever this Headquarters attacks and kills an opposing unit or structure, return chosen unit card from your discard pile to your hand."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookCombatKill,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceAllied,
								Kinds:      ability.KindUnit,
								Zone:       ability.ZoneDiscard,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpReturnToHand,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
}

package cards

import "animus-mundi/pkg/engine/ability"

func init() {
	register(concordiaDefs)
}

// concordiaDefs holds ability definitions for Concordia cards.
var concordiaDefs = map[string]*ability.Def{
	"Cathedral of Self": {
		Text: []string{"T1, exhaust: Deal damage equal to this structure's current Health to chosen unit."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostResources, Tac: 1},
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{Kinds: ability.KindUnit},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpDealDamage,
							Amount:  ability.Value{From: ability.ValueSourceHealth},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Consuming Earth": {
		Text: []string{"Kill chosen opposing unit with power less than or equal to the total Requisition yield of all structures you control."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceOpposing,
						Kinds:      ability.KindUnit,
						Stat:       ability.StatPower,
						Bound:      ability.BoundRequisitionYield,
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpKill,
					Subject: ability.SubjectTarget,
					Target:  0,
				},
			},
		},
	},
	"Dread Manifestation": {
		Text: []string{
			"Whenever this unit attacks and kills another unit, you may move chosen unit in the Main Theater to its controller's Reserves.",
			"Opposing units in the same zone have -2 power.",
		},
		Triggers: []ability.Trigger{
			{
				Hook:     ability.HookCombatKill,
				Optional: true,
				Victim:   &ability.Filter{Kinds: ability.KindUnit},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Kinds: ability.KindUnit,
								Zone:  ability.ZoneMainTheater,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpMoveZone,
							To:      ability.ZoneReserves,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
		Statics: []ability.Static{
			{
				Kind: ability.StaticAura,
				Filter: ability.Filter{
					Allegiance: ability.AllegianceOpposing,
					Kinds:      ability.KindUnit,
					ZoneRef:    ability.ZoneRefSame,
				},
				Power: -2,
			},
		},
	},
	"Echoing Nightmare": {
		Text: []string{"When this unit deploys, return chosen opposing unit in the Main Theater to its owner's hand. If a unit is returned this way, move this unit to the Main Theater."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceOpposing,
								Kinds:      ability.KindUnit,
								Zone:       ability.ZoneMainTheater,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpReturnToHand,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
						{
							Op:      ability.OpMoveZone,
							To:      ability.ZoneMainTheater,
							Subject: ability.SubjectSelf,
							IfDone:  true,
						},
					},
				},
			},
		},
	},
	"Frostfire Breath": {
		Text: []string{"Deal 2 damage to chosen exhausted non-Scratch unit. If the chosen unit is killed this way, draw a card."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Kinds:     ability.KindUnit,
						Scratch:   ability.ScratchExcluded,
						Readiness: ability.ReadinessExhausted,
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpDealDamage,
					Amount:  ability.Value{N: 2},
					Subject: ability.SubjectTarget,
					Target:  0,
				},
				{
					Op:       ability.OpDraw,
					Amount:   ability.Value{N: 1},
					IfKilled: true,
				},
			},
		},
	},
	"Growing Legion": {
		Text: []string{"Scratch 1."},
		Effect: ability.Effect{
			Steps: []ability.Step{
				{
					Op:     ability.OpScratch,
					Amount: ability.Value{N: 1},
				},
			},
		},
	},
	"Hourglass Diviner": {
		Text: []string{"When this unit deploys, look at the top 2 cards of your deck. Put one into your hand and the other on the bottom of your deck."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:     ability.OpLookTop,
							Amount: ability.Value{N: 2},
							Look: []ability.LookPart{
								{To: ability.LookHand},
								{To: ability.LookBottom},
							},
						},
					},
				},
			},
		},
	},
	"Hurricane Outrigger": {
		Text: []string{"When this unit deploys, your Headquarters gets +1 power until the end of your turn."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:      ability.OpModifyStat,
							Amount:  ability.Value{N: 1},
							Subject: ability.SubjectAll,
							Filter: ability.Filter{
								Allegiance: ability.AllegianceAllied,
								Kinds:      ability.KindHeadquarters,
							},
						},
					},
				},
			},
		},
	},
	"Icewind Regent": {
		Text: []string{"Exhaust: Return chosen unit to its owner's hand."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{Kinds: ability.KindUnit},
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
	"Leyline Regrowth": {
		Text: []string{"Return up to one chosen unit card from your discard pile to your hand. Draw a card."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Kinds:      ability.KindUnit,
						Zone:       ability.ZoneDiscard,
					},
					UpTo: 1,
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpReturnToHand,
					Subject: ability.SubjectTarget,
					Target:  0,
				},
				{
					Op:     ability.OpDraw,
					Amount: ability.Value{N: 1},
				},
			},
		},
	},
	"Light of the World Soul": {
		Text: []string{"Look at the top 7 cards of your deck. You may deploy up to 2 unit cards from among them for free, and put up to 1 of the other cards into your hand. Put the rest on the bottom of your deck in any order."},
		Effect: ability.Effect{
			Steps: []ability.Step{
				{
					Op:     ability.OpLookTop,
					Amount: ability.Value{N: 7},
					Look: []ability.LookPart{
						{To: ability.LookDeploy, UpTo: 2, Filter: ability.Filter{Kinds: ability.KindUnit}},
						{To: ability.LookHand, UpTo: 1},
						{To: ability.LookBottom},
					},
				},
			},
		},
	},
	"Samsara, Living Tempest": {
		Text: []string{"Whenever this unit attacks, look at the top 2 cards of your deck. Put one into your hand and the other into your discard pile. If the card put into your discard pile this way was a maneuver card, deal 2 damage to chosen asset."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookAttacks,
				Effect: ability.Effect{
					Targets: []ability.Target{{}},
					Steps: []ability.Step{
						{
							Op:     ability.OpLookTop,
							Amount: ability.Value{N: 2},
							Look: []ability.LookPart{
								{To: ability.LookHand},
								{To: ability.LookDiscard},
							},
						},
						{
							Op:          ability.OpDealDamage,
							Amount:      ability.Value{N: 2},
							Subject:     ability.SubjectTarget,
							Target:      0,
							IfDiscarded: &ability.Filter{Kinds: ability.KindManeuver},
						},
					},
				},
			},
		},
	},
	"Sandstorm Lightbringer": {
		Text: []string{"Exhaust: Move chosen allied unit to the Main Theater or Reserves."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceAllied,
								Kinds:      ability.KindUnit,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:       ability.OpMoveZone,
							Subject:  ability.SubjectTarget,
							Target:   0,
							ChooseTo: true,
						},
					},
				},
			},
		},
	},
	"Seismic Instability": {
		Text: []string{
			"Deal 3 damage to all assets in the Main Theater.",
			"Deal 4 damage to all structures in the Main Theater.",
		},
		Effect: ability.Effect{
			Steps: []ability.Step{
				{
					Op:      ability.OpDealDamage,
					Amount:  ability.Value{N: 3},
					Subject: ability.SubjectAll,
					Filter: ability.Filter{
						Zone: ability.ZoneMainTheater,
					},
				},
				{
					Op:      ability.OpDealDamage,
					Amount:  ability.Value{N: 4},
					Subject: ability.SubjectAll,
					Filter: ability.Filter{
						Kinds: ability.KindStructure,
						Zone:  ability.ZoneMainTheater,
					},
				},
			},
		},
	},
	"Soul Whip": {
		Text: []string{"Chosen allied unit deals damage equal to its power to chosen opposing unit."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Kinds:      ability.KindUnit,
					},
				},
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceOpposing,
						Kinds:      ability.KindUnit,
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpDealDamage,
					Amount:  ability.Value{From: ability.ValueSourcePower},
					Subject: ability.SubjectTarget,
					Target:  1,
					Dealer:  1,
				},
			},
		},
	},
	"Stormbolt Ray": {
		Text: []string{
			"When this structure deploys, deal 3 damage to chosen asset.",
			"T2, exhaust: Return this structure to its owner's hand.",
		},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpDealDamage,
							Amount:  ability.Value{N: 3},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostResources, Tac: 2},
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:      ability.OpReturnToHand,
							Subject: ability.SubjectSelf,
						},
					},
				},
			},
		},
	},
	"Tempest City Ray": {
		Text: []string{"T2, exhaust: Move chosen opposing unit to its controller's Reserves."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostResources, Tac: 2},
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceOpposing,
								Kinds:      ability.KindUnit,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpMoveZone,
							To:      ability.ZoneReserves,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Tempest Runner": {
		Text: []string{"Exhaust: Regroup another chosen allied unit in the same zone."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceAllied,
								Kinds:      ability.KindUnit,
								Other:      true,
								ZoneRef:    ability.ZoneRefSame,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpReady,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Swirling Dustdevil": {
		Text:          []string{"This unit costs R1 less to deploy for each maneuver card in your discard pile."},
		CostReduction: ability.CostReduction{Req: 1, Per: ability.Filter{Allegiance: ability.AllegianceAllied, Kinds: ability.KindManeuver, Zone: ability.ZoneDiscard}},
	},
	"Will Breaker": {
		Text: []string{"When this unit deploys, kill chosen opposing unit with Requisition cost 3 or less."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceOpposing,
								Kinds:      ability.KindUnit,
								Stat:       ability.StatRequisition,
								AtMost:     3,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpKill,
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
}

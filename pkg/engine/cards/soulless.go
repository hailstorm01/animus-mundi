package cards

import "animus-mundi/pkg/engine/ability"

func init() {
	register(soullessDefs)
}

// soullessDefs holds ability definitions for Soulless cards.
var soullessDefs = map[string]*ability.Def{
	"All-Out War": {
		Text: []string{
			"Discard your hand. Then:",
			"- Chosen allied asset gets +X power until end of turn, where X is the number of cards discarded this way.",
			"- Scratch X.",
			"- Regroup all Scratch Company units in your Reserves.",
		},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:     ability.OpDiscard,
					Amount: ability.Value{From: ability.ValueSourceHandSize},
				},
				{
					Op:      ability.OpModifyStat,
					Amount:  ability.Value{From: ability.ValueSourceDone, Back: 1},
					Subject: ability.SubjectTarget,
					Target:  0,
				},
				{
					Op:     ability.OpScratch,
					Amount: ability.Value{From: ability.ValueSourceDone, Back: 2},
				},
				{
					Op:      ability.OpReady,
					Subject: ability.SubjectAll,
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Kinds:      ability.KindUnit,
						Scratch:    ability.ScratchOnly,
						Zone:       ability.ZoneReserves,
					},
				},
			},
		},
	},
	"Armored Charge": {
		Text: []string{"Regroup chosen allied Mechanized unit. It heals 5 and gains 2 armor."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Kinds:      ability.KindUnit,
						Subtypes:   []string{"Mechanized"},
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpReady,
					Subject: ability.SubjectTarget,
					Target:  0,
				},
				{
					Op:      ability.OpHeal,
					Amount:  ability.Value{N: 5},
					Subject: ability.SubjectTarget,
					Target:  0,
				},
				{
					Op:      ability.OpAddArmor,
					Amount:  ability.Value{N: 2},
					Subject: ability.SubjectTarget,
					Target:  0,
				},
			},
		},
	},
	"Bring It Down": {
		Text: []string{"Deal 2 damage to chosen non-Scratch asset."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Scratch: ability.ScratchExcluded,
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
			},
		},
	},
	"Colossus Platform": {
		Text: []string{"Whenever this Headquarters attacks, chosen allied unit gains 1 armor."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookAttacks,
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
							Op:      ability.OpAddArmor,
							Amount:  ability.Value{N: 1},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Conscript Rifles": {
		Text: []string{"When this unit deploys, deal 1 damage to chosen non-Scratch Company unit."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Kinds:   ability.KindUnit,
								Scratch: ability.ScratchExcluded,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpDealDamage,
							Amount:  ability.Value{N: 1},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Culverin Brigade": {
		Text: []string{"When this unit deploys, deal 1 damage to each of up to 2 chosen opposing assets."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Allegiance: ability.AllegianceOpposing,
							},
							UpTo: 2,
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpDealDamage,
							Amount:  ability.Value{N: 1},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Dolus Macrocannon": {
		Text: []string{"R1, exhaust: Deal 2 damage to chosen non-Scratch asset."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostResources, Req: 1},
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{
								Scratch: ability.ScratchExcluded,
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
					},
				},
			},
		},
	},
	"Dolus Refiner": {
		Text: []string{"Exhaust: Draw 2 cards, then discard 2 cards."},
		Activated: []ability.Activated{
			{
				Costs: []ability.Cost{
					{Kind: ability.CostExhaustSelf},
				},
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:     ability.OpDraw,
							Amount: ability.Value{N: 2},
						},
						{
							Op:     ability.OpDiscard,
							Amount: ability.Value{N: 2},
						},
					},
				},
			},
		},
	},
	"Earthshaker Colossus": {
		Text: []string{"Whenever this unit deploys or attacks, deal 2 damage to chosen non-Scratch asset."},
		Triggers: onHooks(ability.Trigger{
			Effect: ability.Effect{
				Targets: []ability.Target{
					{
						Filter: ability.Filter{
							Scratch: ability.ScratchExcluded,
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
				},
			},
		}, ability.HookDeploy, ability.HookAttacks),
	},
	"Fire for Effect": {
		Text: []string{
			"Opposing assets in the Main Theater gain Resistant -1 until end of turn.",
			"Deal 1 damage to chosen asset in the Main Theater.",
		},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Zone: ability.ZoneMainTheater,
					},
				},
			},
			Steps: []ability.Step{
				{
					Op:      ability.OpGrantKeyword,
					Subject: ability.SubjectAll,
					Filter: ability.Filter{
						Allegiance: ability.AllegianceOpposing,
						Zone:       ability.ZoneMainTheater,
					},
					Keywords: ability.Keywords{Resistant: -1},
				},
				{
					Op:      ability.OpDealDamage,
					Amount:  ability.Value{N: 1},
					Subject: ability.SubjectTarget,
					Target:  0,
				},
			},
		},
	},
	"Hellfire Armorers": {
		Text: []string{"Allied units in the same zone have Aggressive 1."},
		Statics: []ability.Static{
			{
				Kind: ability.StaticAura,
				Filter: ability.Filter{
					Allegiance: ability.AllegianceAllied,
					Kinds:      ability.KindUnit,
					ZoneRef:    ability.ZoneRefSame,
				},
				Keywords: ability.Keywords{Aggressive: 1},
			},
		},
	},
	"Inspired Salvage": {
		Text: []string{"Return up to 2 chosen Mechanized cards from your discard pile to your hand."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Subtypes:   []string{"Mechanized"},
						Zone:       ability.ZoneDiscard,
					},
					UpTo: 2,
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
	"MAX-8 Autonomous Warsuit": {
		Text: []string{"When this unit deploys, deal 2 damage to chosen asset. Chosen asset heals 2."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookDeploy,
				Effect: ability.Effect{
					Targets: []ability.Target{
						{
							Filter: ability.Filter{},
						},
						{
							Filter: ability.Filter{},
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
							Op:      ability.OpHeal,
							Amount:  ability.Value{N: 2},
							Subject: ability.SubjectTarget,
							Target:  1,
						},
					},
				},
			},
		},
	},
	"Mobile Armory": {
		Text: []string{"Exhaust: Chosen allied unit in the same zone gets +1 power until end of turn."},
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
								ZoneRef:    ability.ZoneRefSame,
							},
						},
					},
					Steps: []ability.Step{
						{
							Op:      ability.OpModifyStat,
							Amount:  ability.Value{N: 1},
							Subject: ability.SubjectTarget,
							Target:  0,
						},
					},
				},
			},
		},
	},
	"Piston Fist Prototype": {
		Text: []string{"After this unit attacks, move this unit to your Reserves."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookAfterAttack,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:      ability.OpMoveZone,
							To:      ability.ZoneReserves,
							Subject: ability.SubjectSelf,
						},
					},
				},
			},
		},
	},
	"Redlined Brawler": {
		Text: []string{"When this unit deploys, you may discard 2 cards. If you do, move this unit to the Main Theater."},
		Triggers: []ability.Trigger{
			{
				Hook:     ability.HookDeploy,
				Optional: true,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:     ability.OpDiscard,
							Amount: ability.Value{N: 2},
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
	"Visionary's Eye": {
		Text: []string{"Whenever this unit attacks, draw a card."},
		Triggers: []ability.Trigger{
			{
				Hook: ability.HookAttacks,
				Effect: ability.Effect{
					Steps: []ability.Step{
						{
							Op:     ability.OpDraw,
							Amount: ability.Value{N: 1},
						},
					},
				},
			},
		},
	},
	"Visionary's Insight": {
		Text: []string{"Regroup up to one chosen exhausted allied asset."},
		Effect: ability.Effect{
			Targets: []ability.Target{
				{
					Filter: ability.Filter{
						Allegiance: ability.AllegianceAllied,
						Readiness:  ability.ReadinessExhausted,
					},
					UpTo: 1,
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
}

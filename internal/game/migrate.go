package game

import (
	"slices"

	"clidle/internal/lang"
)

// queueV3 holds the purchases v3 queued while the hero was away; v4 dropped the queue.
type queueV3 struct {
	Pending   []*Item
	Upgrades  [NumSlots]int
	BagQueued int
}

// legacy holds the fields older saves had that the current structs dropped.
type legacy struct {
	queueV3
	guildV11
	Config configV5
}

// guildV11 holds what v11 kept in the hero's game and v12 moved to the guild.
type guildV11 struct {
	Gold     int
	Stash    []*Item
	Bell     bool
	CRT      bool
	Nerd     bool
	Effects  Effects
	Lang     string
	SeenNews string
}

// migrate brings an older save up to saveVersion, one version at a time.
func migrate(f *saveFile, old *legacy) {
	if f.Version < 12 {
		v := old.guildV11
		f.Guild = &Guild{Gold: v.Gold, Stash: v.Stash, Bell: v.Bell, CRT: v.CRT, Nerd: v.Nerd, Effects: v.Effects,
			Lang: v.Lang, SeenNews: v.SeenNews, Heroes: []*Game{f.Game}}
		f.Game.Guild = f.Guild
		h := f.Game.Hero
		h.LegacyPoints, h.Legacy = int(NumTraits)*h.Legacy, 0
		h.FreePoints = CreationPoints + h.LegacyPoints
	}
	q := &old.queueV3
	if f.Version < 2 {
		migrateV2(f.Game)
		migrateV2Kinds(f.Game, q)
	}
	if f.Version < 3 {
		migrateV3Rarity(f.Game, q)
	}
	if f.Version < 4 {
		migrateV4Refund(f.Game, q)
	}
	if f.Version < 5 {
		f.Game.Config.KeepLoot = f.Game.Config.ManualEquip
	}
	if f.Version < 6 {
		f.Game.Config.Gambits = classGambits(gambitsV5(old.Config), f.Game.Hero.Class)
	}
	if f.Version < 7 {
		f.Game.Config.Gambits = validGambits(f.Game.Config.Gambits)
		f.Game.TacticsChanged()
	}
	if f.Version < 8 {
		migrateV8Forged(f.Game, q)
	}
	if f.Version < 9 {
		migrateV9Gold(f.Game)
	}
	if f.Version < 10 {
		migrateV10Dungeons(f.Game)
	}
	if f.Version < 11 {
		migrateV11Bless(f.Game)
	}
	if f.Version < 13 {
		migrateV13Bag(f.Guild)
	}
	if f.Version < 14 {
		migrateV14Daggers(f.Guild)
	}
	f.Game = nil
	f.Version = saveVersion
}

// migrateV2 maps the v1 training order (Vigor, Força, Resistência, Agilidade) onto the attributes.
func migrateV2(g *Game) {
	old := g.Hero.Training
	g.Hero.Training = [NumTraits]int{Str: old[1], Dex: old[3], Con: old[0] + old[2]}
}

func savedItems(g *Game, q *queueV3) []*Item {
	items := append(append(append(g.Hero.Equip[:], g.Shop...), q.Pending...), g.Guild.Stash...)
	if e := g.Exp; e != nil {
		items = append(append(items, e.StartEquip[:]...), e.Bag...)
		for _, f := range e.Level.Items {
			items = append(items, f.Item)
		}
	}
	return slices.DeleteFunc(items, func(it *Item) bool { return it == nil })
}

// migrateV2Kinds deduces Item.Kind, which v1 did not have, from the item name.
func migrateV2Kinds(g *Game, q *queueV3) {
	for _, it := range savedItems(g, q) {
		for kind, names := range ItemNames[it.Slot] {
			for _, n := range names {
				if it.Name == n.name || it.Name == lang.In("pt", n.name) {
					it.Kind = kind
				}
			}
		}
	}
}

// migrateV3Rarity moves v2's epic (2) past the new magic rarity.
func migrateV3Rarity(g *Game, q *queueV3) {
	for _, it := range savedItems(g, q) {
		if it.Rarity == 2 {
			it.Rarity = Epic
		}
	}
}

// migrateV4Refund gives back the gold of everything still queued, since purchases now only happen in town.
func migrateV4Refund(g *Game, q *queueV3) {
	for _, it := range q.Pending {
		g.Guild.Gold += ShopPrice(it)
	}
	for s, n := range q.Upgrades {
		it := g.Hero.Equip[s]
		for _, p := range q.Pending {
			if p.Slot == Slot(s) {
				it = p
			}
		}
		for i := range n {
			if it != nil {
				g.Guild.Gold += UpgradeCost(it, it.Upgrade+i)
			}
		}
	}
	for i := range q.BagQueued {
		g.Guild.Gold += BagCost(g.BagLevel + i)
	}
}

// migrateV8Forged keeps the blacksmith bonus v7 computed from the upgrade count, which v8 stores on the item.
func migrateV8Forged(g *Game, q *queueV3) {
	for _, it := range savedItems(g, q) {
		it.Forged = it.Upgrade * max(1, it.Base/10)
	}
}

// migrateV9Gold gives back the gold that wrapped below zero before v9 capped it at MaxGold.
func migrateV9Gold(g *Game) {
	if g.Guild.Gold < 0 {
		g.Guild.Gold = MaxGold
	}
	if g.Exp != nil && g.Exp.Gold < 0 {
		g.Exp.Gold = MaxGold
	}
}

// migrateV10Dungeons moves heroes past floor 100 into the dungeon that holds their deepest floor, with the attribute
// bonus of the dungeons below it; a running expedition keeps its floor inside that dungeon.
func migrateV10Dungeons(g *Game) {
	g.rollDungeonName(g.RNG)
	d := max(0, (g.MaxDepth-DungeonFloors+DungeonStep-1)/DungeonStep)
	if g.Exp != nil {
		d = min(d, dungeonFor(g.Exp.Level.Depth))
	}
	g.Dungeon = d
	g.Hero.Bonus = d * DungeonAttrBonus
	g.Reached = min(DungeonFloors, max(0, g.MaxDepth-g.Offset()))
	var kept []int
	for _, s := range g.Shortcuts {
		if f := g.Floor(s); f > 1 && f <= DungeonFloors && (f-1)%BossEvery == 0 {
			kept = append(kept, s)
		}
	}
	if len(kept) > 0 {
		kept = append([]int{g.Offset() + 1}, kept...)
	}
	g.Shortcuts = kept
}

// migrateV11Bless drops the rules of the old Bless, whose action is now Holy Light, and gives back the default
// Holy Light rule to a hero that already has it.
func migrateV11Bless(g *Game) {
	if g.Hero.Class != Cleric {
		return
	}
	g.Config.Gambits = slices.DeleteFunc(g.Config.Gambits, func(gb Gambit) bool { return gb.Do == ActHolyLight })
	g.TacticsChanged()
	g.unlockGambits(AbilityInfo[HolyLight].Level-1, &round{})
}

// migrateV13Bag gives the guild the biggest bag any hero had; v13 moved the bag and the shop to the guild.
func migrateV13Bag(gd *Guild) {
	for _, h := range gd.Heroes {
		gd.BagLevel = max(gd.BagLevel, h.BagLevel)
		h.BagLevel, h.Shop = 0, nil
	}
}

// offDaggerV13 is the kind the rogue's second dagger had before v14 removed it.
const offDaggerV13 = 2

// migrateV14Daggers turns the second dagger into a plain dagger with twice its base, since the off-hand now takes
// any dagger; the dagger keeps its place, so a dagger in the off-hand stays there.
func migrateV14Daggers(gd *Guild) {
	for _, it := range guildItems(gd) {
		if it.Slot == Shield && it.Kind == offDaggerV13 {
			it.Slot, it.Kind, it.Base = Weapon, Dagger, it.Base*2
			it.Name = nameAt(ItemNames[Weapon][Dagger], it.Floor)
		}
	}
}

// guildItems lists every item the guild holds: the chest, the shop and each hero's gear, bag and expedition.
func guildItems(gd *Guild) []*Item {
	items := append(slices.Clone(gd.Stash), gd.Shop...)
	for _, h := range gd.Heroes {
		items = append(items, h.Hero.Equip[:]...)
		items = append(items, h.Shop...)
		if e := h.Exp; e != nil {
			items = append(items, e.StartEquip[:]...)
			items = append(items, e.Bag...)
			for _, f := range e.Level.Items {
				items = append(items, f.Item)
			}
		}
	}
	return slices.DeleteFunc(items, func(it *Item) bool { return it == nil })
}

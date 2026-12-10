package game

import (
	"fmt"
	"slices"
	"strings"

	"clidle/internal/lang"
)

type Slot int

const (
	Weapon Slot = iota
	Armor
	Boots
	Helmet
	Shield
	NumSlots
)

// Auto lets the game pick where an item goes.
const Auto Slot = -1

const (
	Blade = iota
	Staff
	Dagger
	Mace
)

const (
	PlainShield = iota
	Book
)

const (
	Light = iota
	Medium
	Heavy
)

type Rarity int

const (
	Common Rarity = iota
	Magic
	Rare
	Epic
	Legendary
	NumRarities
)

func (r Rarity) Name() string {
	return lang.T([...]string{"rarity.common", "rarity.magic", "rarity.rare", "rarity.epic", "rarity.legendary"}[r])
}

func (r Rarity) LogKind() LogKind {
	return [...]LogKind{LogLoot, LogMagic, LogRare, LogEpic, LogLegendary}[r]
}

type Effect int

const (
	LifeSteal Effect = iota
	Crit
	Vigor
	GoldFind
	PotionBoost
	XPBoost
	CritDamage
	NumEffects
)

type ItemEffect struct {
	Kind  Effect
	Value int
}

func (f ItemEffect) Label() string {
	return lang.T([...]string{"effect.life_steal", "effect.crit", "effect.vigor", "effect.gold_find", "effect.potion_boost", "effect.xp_boost", "effect.crit_damage"}[f.Kind], f.Value)
}

// EffectValue is how much of effect k the item has.
func (it *Item) EffectValue(k Effect) int {
	n := 0
	for _, f := range it.Effects {
		if f.Kind == k {
			n += f.Value
		}
	}
	return n
}

type Item struct {
	ID      uint64
	Slot    Slot
	Kind    int
	Rarity  Rarity
	Name    string
	Base    int
	Upgrade int
	Forged  int `json:",omitempty"`
	Floor   int `json:",omitempty"`
	Effects []ItemEffect
	Unique  Unique `json:",omitempty"`
}

// Unique marks a one-of-a-kind item with its own power.
type Unique int

const (
	NoUnique Unique = iota
	CandyCane
)

func (it *Item) Bonus() int { return it.Base + it.Forged }

// ForgeBase is the base the item would have as a common, which the blacksmith works from.
func (it *Item) ForgeBase() int {
	if it.Slot == Boots || it.IsBook() {
		return it.Base
	}
	return max(1, int(float64(it.Base)/rarityMult[it.Rarity]+0.5))
}

func (it *Item) UpgradeStep() int { return max(1, it.ForgeBase()/UpgradeDivisor) }

func (it *Item) Value() int {
	piles := float64(ItemValuePiles * (int(it.Rarity) + 1))
	for _, e := range it.Effects {
		piles += EffectValuePiles * float64(e.Value) / float64(EffectRange[e.Kind][1])
	}
	return max(1, goldOf(GoldPerPile(ItemDepth(it.Slot, it.Kind, it.Rarity, it.Base))*piles+0.5))
}

func (it *Item) SellPrice() int {
	spent := 0
	for lvl := range it.Upgrade {
		at := *it
		at.Upgrade = lvl
		spent += UpgradeCost(&at, lvl)
	}
	return max(1, addGold(it.Value(), pctOf(spent, UpgradeRefundPct)))
}

// Label translates the item name; saves from before translation hold the Portuguese name itself.
func (it *Item) Label() string {
	if strings.HasPrefix(it.Name, "item.") {
		return lang.T(it.Name)
	}
	for _, kinds := range ItemNames {
		for _, names := range kinds {
			for _, n := range names {
				if lang.In("pt", n.name) == it.Name {
					return lang.T(n.name)
				}
			}
		}
	}
	return it.Name
}

func (it *Item) Title() string {
	s := it.Label()
	if it.Upgrade > 0 {
		s = fmt.Sprintf("%s +%d", s, it.Upgrade)
	}
	return s + it.ILvl()
}

func (it *Item) ILvl() string {
	if it.Floor == 0 {
		return ""
	}
	return lang.T("item.ilvl", it.Floor)
}

// StatName is the short name of the stat items in the slot raise.
func (s Slot) StatName() string {
	return lang.T([...]string{"stat.atk", "stat.def", "stat.spd", "stat.def", "stat.def"}[s])
}

func (it *Item) StatName() string {
	switch {
	case it.IsStaff():
		return lang.T("stat.spell")
	case it.IsBook():
		return lang.T("stat.int")
	}
	return it.Slot.StatName()
}

// SlotLabel is the stat label of an item in a slot of the hero's gear: a dagger in the off-hand counts half.
func SlotLabel(s Slot, it *Item) string {
	if s == Shield && it.Slot == Weapon {
		return lang.T("stat.offhand", it.StatName(), it.Bonus()/2) + it.extras()
	}
	return it.StatLabel()
}

func (it *Item) IsStaff() bool { return it.Slot == Weapon && it.Kind == Staff }
func (it *Item) IsBook() bool  { return it.Slot == Shield && it.Kind == Book }

func (it *Item) StatLabel() string {
	s := fmt.Sprintf("%s +%d", it.StatName(), it.Bonus())
	if it.Upgrade > 0 {
		s += lang.T("stat.base", it.Base)
	}
	return s + it.extras()
}

// extras are the item's effects, as they follow its stat in a label.
func (it *Item) extras() string {
	s := ""
	for _, f := range it.Effects {
		s += ", " + f.Label()
	}
	if it.Unique == CandyCane {
		s += ", " + lang.T("unique.candy_cane", fmt.Sprintf("%.1f", CaneWipeChance*100))
	}
	return s
}

func (s Slot) Glyph() rune { return [...]rune{')', '[', ']', '^', '}'}[s] }

type FloorItem struct {
	Pos    Pos
	Gold   int
	Potion bool
	Item   *Item
	Gift   bool `json:",omitempty"`
}

func (f *FloorItem) Glyph() rune {
	switch {
	case f.Gift:
		return '*'
	case f.Gold > 0:
		return '$'
	case f.Potion:
		return '!'
	}
	return f.Item.Slot.Glyph()
}

func newItem(rng *RNG, depth int) *Item { return newItemOf(rng, depth, rollRarity(rng, Legendary, 0)) }

// rollRarity picks a rarity up to top, with every chance above common raised by boost percent.
func rollRarity(rng *RNG, top Rarity, boost int) Rarity {
	roll := rng.Float()
	for r := top; r > Common; r-- {
		chance := RarityChance[r]
		if boost != 0 {
			chance *= 1 + float64(boost)/100
		}
		if roll < chance {
			return r
		}
		roll -= chance
	}
	return Common
}

// nameAt is the name of the item kind that an item from the floor gets: the last one the floor reaches.
func nameAt(names []itemName, floor int) string {
	name := names[0].name
	for _, n := range names {
		if n.depth <= floor {
			name = n.name
		}
	}
	return name
}

func newItemOf(rng *RNG, depth int, rarity Rarity) *Item {
	slot := Slot(rng.Intn(int(NumSlots)))
	kind := rng.Intn(len(ItemNames[slot]))
	base := ItemRoll(slot, kind, depth, rarity, rng.Float())
	it := &Item{ID: rng.Uint64(), Slot: slot, Kind: kind, Rarity: rarity, Name: nameAt(ItemNames[slot][kind], depth), Base: base, Floor: depth}
	for len(it.Effects) < EffectCount[rarity] {
		k := Effect(rng.Intn(int(NumEffects)))
		if !slices.ContainsFunc(it.Effects, func(f ItemEffect) bool { return f.Kind == k }) {
			it.Effects = append(it.Effects, ItemEffect{k, rng.Range(EffectRange[k][0], EffectRange[k][1])})
		}
	}
	return it
}

func (l *Level) placeLoot(rng *RNG, startRoom int, nose bool) {
	room := func() int {
		r := rng.Intn(len(l.Rooms) - 1)
		if r >= startRoom {
			r++
		}
		return r
	}
	for range rng.Range(GoldPilesMin, GoldPilesMax) {
		gold := GoldPerPile(l.Depth) * (0.5 + rng.Float())
		if nose {
			gold *= NoseGoldMult
		}
		l.Items = append(l.Items, &FloorItem{Pos: l.RandomFloor(rng, room()), Gold: max(1, goldOf(gold))})
	}
	if rng.Chance(PotionChance) {
		l.Items = append(l.Items, &FloorItem{Pos: l.RandomFloor(rng, room()), Potion: true})
	}
	items := rng.Range(ItemsMin, ItemsMax)
	if nose && rng.Chance(NoseItemChance) {
		items++
	}
	for range items {
		l.Items = append(l.Items, &FloorItem{Pos: l.RandomFloor(rng, room()), Item: newItem(rng, l.Depth)})
	}
}

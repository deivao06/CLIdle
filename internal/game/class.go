package game

import (
	"slices"

	"clidle/internal/lang"
)

type Class int

const (
	Warrior Class = iota
	Mage
	Rogue
	Cleric
	NumClasses
)

var classKeys = [NumClasses]string{"warrior", "mage", "rogue", "cleric"}

func (c Class) Name() string { return lang.T("class." + classKeys[c]) }

func (c Class) Desc() string { return lang.T("class." + classKeys[c] + ".desc") }

// DamageAttr is the attribute added to the hero's melee attack.
func (c Class) DamageAttr() Trait { return [NumClasses]Trait{Str, Str, Dex, Str}[c] }

func (c Class) MainAttr() Trait { return [NumClasses]Trait{Str, Int, Dex, Int}[c] }

func (c Class) CanUse(it *Item) bool {
	gear := ClassGear[c]
	switch it.Slot {
	case Weapon:
		return slices.Contains(gear.Weapon, it.Kind)
	case Armor:
		return slices.Contains(gear.Armor, it.Kind)
	case Shield:
		return slices.Contains(gear.Offhand, it.Kind)
	}
	return true
}

// DualWields says whether the hero can carry a dagger in the off-hand.
func (c Class) DualWields() bool { return ClassGear[c].DualWield }

// ChooseClass picks the hero's class for a brand new game.
func (g *Game) ChooseClass(c Class) {
	if g.ExpNum == 0 {
		name := g.Hero.Name
		g.Hero = NewHero(c)
		g.Hero.Name = name
		g.Config.Gambits = heroGambits(g.Hero)
	}
}

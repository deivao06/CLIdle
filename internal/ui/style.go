package ui

import (
	"time"

	"clidle/internal/game"

	"github.com/charmbracelet/lipgloss"
)

var (
	sDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	sWall   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	sFloor  = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	sDoor   = lipgloss.NewStyle().Foreground(lipgloss.Color("136"))
	sStairs = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Bold(true)
	sHero   = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)
	sDoing  = lipgloss.NewStyle().Foreground(lipgloss.Color("229")).Bold(true)
	sPlain  = lipgloss.NewStyle()
	sBuy    = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))

	sTitle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	sMuted   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	sTabOn   = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("214")).Bold(true)
	sTabOff  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	sWarn    = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	sPanel   = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("238")).PaddingLeft(1)
	sBar     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	sSection = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Bold(true)
	sStats   = lipgloss.NewStyle().Foreground(lipgloss.Color("180"))
	sValue   = lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	sSoft    = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	sXP      = lipgloss.NewStyle().Foreground(lipgloss.Color("87"))
	sMP      = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	sHPGood  = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	sHPMid   = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	sHPLow   = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	sGold    = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	sPotion  = lipgloss.NewStyle().Foreground(lipgloss.Color("207")).Bold(true)
	sGift    = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	sBox     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("214")).Padding(1, 4).Align(lipgloss.Center)
)

var rarityStyles = [...]lipgloss.Style{
	lipgloss.NewStyle().Foreground(lipgloss.Color("255")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("75")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("177")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("202")).Bold(true),
}

func rarityStyle(r game.Rarity) lipgloss.Style { return rarityStyles[r] }

// rainbowColors are what a unique item's name cycles through, one every rainbowMs.
var rainbowColors = []string{"196", "208", "226", "46", "51", "33", "201"}

const rainbowMs = 180

func rainbow() lipgloss.Style {
	c := rainbowColors[time.Now().UnixMilli()/rainbowMs%int64(len(rainbowColors))]
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Bold(true)
}

// itemStyle is the item's rarity color, or the rainbow for a unique item.
func itemStyle(it *game.Item) lipgloss.Style {
	if it.Unique != game.NoUnique {
		return rainbow()
	}
	return rarityStyles[it.Rarity]
}

func logStyle(k game.LogKind) lipgloss.Style {
	if k == game.LogUnique {
		return rainbow()
	}
	return logStyles[k]
}

func floorItemStyle(f *game.FloorItem) *lipgloss.Style {
	switch {
	case f.Gift:
		return &sGift
	case f.Gold > 0:
		return &sGold
	case f.Potion:
		return &sPotion
	}
	st := itemStyle(f.Item)
	return &st
}

var monsterStyles = map[rune]*lipgloss.Style{}

func monsterStyle(k game.MonsterKind) *lipgloss.Style {
	if st, ok := monsterStyles[k.Glyph]; ok {
		return st
	}
	st := lipgloss.NewStyle().Foreground(lipgloss.Color(k.Color)).Bold(true)
	monsterStyles[k.Glyph] = &st
	return &st
}

func hpStyle(hp, maxHP int) lipgloss.Style {
	switch {
	case hp*3 > maxHP*2:
		return sHPGood
	case hp*3 > maxHP:
		return sHPMid
	}
	return sHPLow
}

var logStyles = map[game.LogKind]lipgloss.Style{
	game.LogInfo:      lipgloss.NewStyle().Foreground(lipgloss.Color("250")),
	game.LogGood:      lipgloss.NewStyle().Foreground(lipgloss.Color("114")),
	game.LogBad:       lipgloss.NewStyle().Foreground(lipgloss.Color("203")),
	game.LogLoot:      lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
	game.LogMagic:     lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	game.LogEpic:      lipgloss.NewStyle().Foreground(lipgloss.Color("177")),
	game.LogRare:      lipgloss.NewStyle().Foreground(lipgloss.Color("75")),
	game.LogLegendary: lipgloss.NewStyle().Foreground(lipgloss.Color("202")).Bold(true),
}

func tileStyle(t game.Tile) *lipgloss.Style {
	switch t {
	case game.HWall, game.VWall, game.CaveWall:
		return &sWall
	case game.Door, game.OpenDoor:
		return &sDoor
	case game.StairsDown, game.StairsUp:
		return &sStairs
	case game.Corridor, game.Floor:
		return &sFloor
	}
	return &sPlain
}

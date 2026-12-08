package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"clidle/internal/game"
	"clidle/internal/lang"

	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

const (
	// heroCardMaxW keeps a hero's HP and gold near the name on wide terminals.
	heroCardMaxW = 60
	guildLogMinW = 36
	// placeMinW is the least room worth showing a cut dungeon name in.
	placeMinW      = 6
	corridorStepMs = 333
)

// tabs lists the screens of the current view: the guild's, or the open hero's.
func (m Model) tabs() []int {
	if m.guild {
		return []int{tabGuild, tabShop, tabChest, tabBuildings, tabRecruit, tabSettings}
	}
	if m.g.Guild.Nerd {
		return []int{tabDungeon, tabPrep, tabHero, tabNerd}
	}
	return []int{tabDungeon, tabPrep, tabHero}
}

func (m *Model) openGuild() {
	m.guild, m.tab, m.help = true, tabGuild, false
	m.cursor = max(0, slices.Index(m.g.Guild.Heroes, m.g))
}

func (m *Model) openHero(h *game.Game) {
	m.g, m.guild, m.tab, m.cursor, m.heroTop, m.help = h, false, tabDungeon, 0, 0, false
	h.Events = h.Events[:0]
	m.lastDeaths, m.lastBosses = h.Deaths, h.BossKills
	m.spendFree(h)
}

// spendFree asks for the hero's free attribute points, if any are left.
func (m *Model) spendFree(h *game.Game) {
	if h.Hero.FreePoints > 0 {
		m.alloc, m.cursor = &allocDraft{recruit: -1, name: h.Hero.Name, class: h.Hero.Class, hero: h}, 0
	}
}

func (m Model) guildRows() []prepRow {
	var rows []prepRow
	for _, h := range m.g.Guild.Heroes {
		rows = append(rows, prepRow{section: lang.T("guild.section.heroes"), act: func(m *Model) { m.openHero(h) }})
	}
	return rows
}

// heroCard is the i-th hero's two lines in the guild: who they are, then where they are and the gold they found.
func heroCard(h *game.Game, i, w int, frame int64) []string {
	hero := h.Hero
	where := lang.T("guild.where.town")
	if !h.Auto {
		where = lang.T("guild.where.idle")
	}
	if h.Queue != 0 {
		where = lang.T("guild.where.waiting")
	}
	gold := ""
	goldSt := sGold
	if h.LastGold > 0 {
		gold, goldSt = lang.T("guild.gold.last", game.Group(int64(h.LastGold))), sGold.Faint(true)
	}
	if e := h.Exp; e != nil {
		where = lang.T("guild.where.floor", h.Floor(e.Level.Depth))
		if e.Retreating {
			where = lang.T("guild.where.back", h.Floor(e.Level.Depth))
		}
		gold, goldSt = lang.T("guild.gold.trip", game.Group(int64(e.Gold))), sGold
	}
	who := corridor(h, i, frame) + " " + sTitle.Render(hero.Name) + "  " + sMuted.Render(hero.Class.Name()+" "+lang.T("guild.level", hero.Level))
	hp := hpStyle(hero.HP, hero.MaxHP()).Render(fmt.Sprintf("HP %d/%d", hero.HP, hero.MaxHP()))
	tier := " " + lang.T("guild.tier", h.Dungeon+1)
	head := where + " · "
	room := w - 4 - lipgloss.Width(head+tier) - 1 - lipgloss.Width(gold)
	place := ellipsis(h.DungeonPlace(), room)
	if room < placeMinW {
		place, tier = "", strings.TrimSpace(tier)
	}
	return []string{ends(who, hp, w), "    " + ends(sMuted.Render(head+place+tier), goldSt.Render(gold), w-4)}
}

var sFoe = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)

// corridor is the three cells before a hero's name: the @ walks down a corridor on an expedition, back the
// other way when coming home, fights a † that blinks, sits at a table at home or waits at the door.
func corridor(h *game.Game, i int, frame int64) string {
	at := heroStyle(i).Render("@")
	floor := sMuted.Render(".")
	e := h.Exp
	switch {
	case e != nil && e.Fighting:
		foe := " "
		if frame%2 == 0 {
			foe = sFoe.Render("†")
		}
		return floor + at + foe
	case e != nil:
		pos := int(frame % 3)
		if e.Retreating {
			pos = 2 - pos
		}
		cells := []string{floor, floor, floor}
		cells[pos] = at
		return strings.Join(cells, "")
	case h.Queue != 0:
		return at + sDoor.Render("+") + " "
	case !h.Auto:
		return tableStyle.Render("π") + sResting.Render("@") + " "
	}
	return tableStyle.Render("π") + at + " "
}

// ends puts left and right on the ends of a w-wide line, cutting left when both do not fit.
func ends(left, right string, w int) string {
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		left = ellipsis(left, w-1-lipgloss.Width(right))
		gap = w - lipgloss.Width(left) - lipgloss.Width(right)
	}
	return left + strings.Repeat(" ", max(1, gap)) + right
}

func ellipsis(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	return truncate(s, max(0, w-1)) + "…"
}

// viewGuild is the guild's main screen: the tavern with the guild log beside it, then a card for each hero
// with a peek at their floor. Without room beside the tavern, the log goes under the cards.
func (m Model) viewGuild(h int) string {
	const logMin = 3
	avail := h - 1
	art := m.tavern(nil)
	artW, artH := lipgloss.Width(art), lipgloss.Height(art)
	logW := m.w - artW - 3
	beside := logW >= guildLogMinW
	logTitle := m.guildLogTitle()
	if beside && avail-artH-1 >= 1+heroCardH {
		side := lipgloss.NewStyle().MaxWidth(logW).Render(logTitle + "\n" + m.guildLog(logW, artH-1))
		top := lipgloss.JoinHorizontal(lipgloss.Top, art, "   ", side)
		return top + "\n\n" + m.heroGrid(m.w, avail-artH-1)
	}
	logH := max(1, min(logMin, avail-1-heroCardH-1))
	grid := m.heroGrid(m.w, avail-1-logH)
	return strings.Join([]string{grid, logTitle, m.guildLog(m.w-2, logH)}, "\n")
}

const (
	heroCardMinW = 36
	heroCardGap  = 2
	heroMapH     = 5
	// heroCardH is a card's height with the gap under it: two lines of text and the map.
	heroCardH = 2 + heroMapH + 1
)

// heroGrid lays the hero cards in as many columns as fit w, and keeps the cursor's row in sight.
func (m Model) heroGrid(w, h int) string {
	heroes := m.g.Guild.Heroes
	cols := m.heroCols(w)
	cw := min(heroCardMaxW, (w-heroCardGap*(cols-1))/cols)
	frame := m.lastTick.UnixMilli() / corridorStepMs
	var lines []string
	for row := 0; row*cols < len(heroes); row++ {
		var cards []string
		for i := row * cols; i < min(len(heroes), (row+1)*cols); i++ {
			cards = append(cards, m.heroCell(heroes[i], i, cw, frame))
			if i < (row+1)*cols-1 {
				cards = append(cards, strings.Repeat(" ", heroCardGap))
			}
		}
		lines = append(lines, strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, cards...), "\n")...)
		lines = append(lines, "")
	}
	head := []string{sSection.Render(lang.T("guild.section.heroes"))}
	avail := max(1, h-len(head))
	top := clamp((m.cursor/cols)*heroCardH-avail/2+heroCardH/2, 0, max(0, len(lines)-avail))
	*m.shown = scrolled{top, max(0, len(lines)-avail)}
	lines = lines[top:min(len(lines), top+avail)]
	return strings.Join(append(head, lines...), "\n")
}

// heroCols is how many hero cards fit side by side in w.
func (m Model) heroCols(w int) int {
	return clamp((w+heroCardGap)/(heroCardMinW+heroCardGap), 1, max(1, len(m.g.Guild.Heroes)))
}

// heroCell is the i-th hero's card: the two lines of heroCard, then their floor around them.
func (m Model) heroCell(h *game.Game, i, w int, frame int64) string {
	prefix := "  "
	if i == m.cursor {
		prefix = sTabOn.Render("›") + " "
	}
	text := heroCard(h, i, w-2, frame)
	lines := []string{prefix + text[0], "  " + text[1]}
	if h.Exp != nil {
		for _, l := range strings.Split(m.miniMap(h, i, w-6, heroMapH), "\n") {
			lines = append(lines, "      "+l)
		}
	}
	for len(lines) < heroCardH-1 {
		lines = append(lines, "")
	}
	for j, l := range lines {
		lines[j] = zone.Mark(fmt.Sprintf("row:%d.%d", i, j), l+strings.Repeat(" ", max(0, w-lipgloss.Width(l))))
	}
	return strings.Join(lines, "\n")
}

const guildLogPage = 5

func (m *Model) scrollLog(n int) {
	m.logBack = clamp(m.logBack+n, 0, *m.logMax)
}

// guildLogTitle is the log's title, with how many newer entries are hidden when it is scrolled back.
func (m Model) guildLogTitle() string {
	title := sSection.Render(lang.T("guild.log.title"))
	if m.logBack > 0 {
		title += "  " + sMuted.Render(lang.T("guild.log.back", m.logBack))
	}
	return title
}

// guildLog is the last h entries of the guild log, or older ones when scrolled back, one line each with the
// time it happened.
func (m Model) guildLog(w, h int) string {
	log := m.g.Guild.Log
	if len(log) == 0 {
		return sMuted.Render(lang.T("guild.log.empty"))
	}
	*m.logMax = max(0, len(log)-h)
	back := min(m.logBack, *m.logMax)
	end := len(log) - back
	lines := make([]string, 0, h)
	for _, e := range log[max(0, end-h):end] {
		lines = append(lines, sMuted.Render(m.logTime(e.At))+" "+m.guildLogStyle(e).Render(ellipsis(e.Text, w-6)))
	}
	return zone.Mark("guildlog", strings.Join(lines, "\n"))
}

// guildLogStyle is the color of the hero's @ for their entry in the guild log; deaths stay red and unique items
// keep their rainbow.
func (m Model) guildLogStyle(e game.LogEntry) lipgloss.Style {
	if e.Kind != game.LogBad && e.Kind != game.LogUnique {
		for i, h := range m.g.Guild.Heroes {
			if strings.HasPrefix(e.Text, h.Hero.Name+": ") {
				return heroStyle(i).Bold(false)
			}
		}
	}
	return logStyle(e.Kind)
}

// logTime is when a guild log entry happened: today's show the hour, older ones the day.
func (m Model) logTime(at int64) string {
	if at == 0 {
		return "     "
	}
	t := time.UnixMilli(at)
	if y, mo, d := t.Date(); y == m.lastTick.Year() && mo == m.lastTick.Month() && d == m.lastTick.Day() {
		return t.Format("15:04")
	}
	return t.Format(lang.T("guild.log.date"))
}

// guildAction is what enter does on the open guild tab, for the footer.
func (m Model) guildAction() string {
	switch {
	case m.pick != nil:
		return "footer.act.pick"
	case m.tab == tabShop:
		return "footer.act.shop"
	case m.tab == tabChest:
		return "footer.act.chest"
	case m.tab == tabBuildings:
		return "footer.act.buildings"
	case m.tab == tabRecruit:
		return "footer.act.recruit"
	case m.tab == tabSettings:
		return "footer.act.settings"
	}
	return "footer.act.guild"
}

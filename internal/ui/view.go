package ui

import (
	"fmt"
	"github.com/muesli/termenv"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"clidle/internal/game"
	"clidle/internal/lang"
	"clidle/internal/update"

	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

const (
	minW, minH       = 40, 10
	sideW            = 28
	dungeonLogMinH   = 4
	dungeonMapMinH   = 7
	townListW        = 70
	gapMinH          = 20
	townSceneMinW    = 30
	townListMinH     = 10
	lampRadius       = float64(game.ViewRadius)
	lampFlicker      = 1.2
	campfireFrameMs  = 150
	crtFrameMs       = 100
	crtFlickerChance = 0.02
	crtFlickerSalt   = 7
	crtFlickerDim    = 0.12
	crtDimStep       = 0.05
	crtDesat         = 0.15
	crtTint          = 0.18
	crtGreenLift     = 22.0
	crtDefaultFg     = 204
	crtGrayDiff      = 24
	crtGlitchChance  = 0.01
	crtGlitchSalt    = 11
)

func (m Model) View() string {
	s := zone.Scan(m.view())
	if !m.crt || lipgloss.ColorProfile() == termenv.Ascii {
		return s
	}
	return crt(s, m.lastTick.UnixMilli()/crtFrameMs)
}

func (m Model) view() string {
	if m.w == 0 {
		return ""
	}
	if m.w < minW || m.h < minH {
		msg := sWarn.Render(lang.T("ui.too_small")) + "\n" +
			sMuted.Render(lang.T("ui.too_small_size", minW, minH, m.w, m.h))
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, msg)
	}
	if m.naming && !m.catching {
		return m.viewName()
	}
	if m.choosing {
		return m.viewChoose()
	}
	bodyH := m.bodyH()
	if m.catching {
		f := float64(m.progress.Load()) / 1000
		msg := sTitle.Render(lang.T("ui.simulating")) + "\n\n" +
			bar(int(f*100), 100, min(40, m.w-4), sXP) + "\n" + sMuted.Render(fmt.Sprintf("%.0f%%", f*100))
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, msg)
	}
	var body string
	switch {
	case m.confirmDo != nil:
		title := sTitle.Width(min(lipgloss.Width(m.confirmText), m.w-12)).Render(m.confirmText)
		box := sBox.Render(title + "\n\n" + m.confirmButtons())
		body = lipgloss.Place(m.w, bodyH, lipgloss.Center, lipgloss.Center, box)
	case m.summary != nil:
		block := m.viewSummary()
		block = lipgloss.NewStyle().Width(lipgloss.Width(block)).Render(block)
		body = lipgloss.Place(m.w, bodyH, lipgloss.Center, lipgloss.Center, block)
	case m.help:
		body = m.viewHelp(bodyH)
	case m.alloc != nil:
		body = m.viewRows(nil, m.allocRows(), m.w, bodyH)
	case m.pick != nil:
		body = m.viewRows([]string{sMuted.Render(m.keysHint("pick.keys")), "", m.pickHead()}, m.pickRows(), m.w, bodyH)
	case m.tab == tabShop:
		body = m.viewRows([]string{sMuted.Render(m.keysHint("shop.keys"))}, m.shopRows(), m.w, bodyH)
	case m.tab == tabChest:
		body = m.viewRows([]string{sMuted.Render(m.keysHint("chest.keys"))}, m.chestRows(), m.w, bodyH)
	case m.tab == tabBuildings:
		body = m.viewRows([]string{sMuted.Render(m.keysHint("buildings.keys"))}, m.buildingRows(), m.w, bodyH)
	case m.tab == tabRecruit:
		body = m.viewRows([]string{sMuted.Render(m.keysHint("recruit.keys"))}, m.recruitRows(), m.w, bodyH)
	case m.tab == tabDungeon:
		body = m.viewDungeon(bodyH)
	case m.tab == tabPrep:
		body = m.viewPrep(bodyH)
	case m.tab == tabSettings:
		body = m.viewSettings(bodyH)
	case m.tab == tabNerd:
		body = m.viewNerd(bodyH)
	case m.tab == tabGuild:
		body = m.viewGuild(bodyH)
	case m.tab == tabHero:
		lines := m.heroLines()
		top := clamp(m.heroTop, 0, max(0, len(lines)-bodyH))
		*m.shown = scrolled{top, max(0, len(lines)-bodyH)}
		shown := lines[top:min(len(lines), top+bodyH)]
		if top+bodyH < len(lines) {
			more := "hero.more"
			if m.narrow() {
				more = "hero.more_touch"
			}
			shown[len(shown)-1] = sMuted.Render(lang.T(more))
		}
		body = strings.Join(shown, "\n")
	default:
		body = sMuted.Render(lang.T("ui.soon"))
	}
	body = lipgloss.NewStyle().Width(m.w).Height(bodyH).MaxHeight(bodyH).Render(body)
	if m.narrow() {
		status := truncate(m.updateNotice()+m.statusLine(), m.w)
		if m.h >= gapMinH {
			status += "\n"
		}
		return lipgloss.JoinVertical(lipgloss.Left, status, body, m.viewBar())
	}
	header := m.viewHeader()
	if m.h-2 > bodyH {
		header += "\n"
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, m.viewFooter())
}

// bodyH leaves a blank line under the tabs when the terminal is tall enough.
func (m Model) bodyH() int {
	if m.narrow() {
		if m.h >= gapMinH {
			return m.h - 2 - m.barH()
		}
		return m.h - 1 - m.barH()
	}
	if m.h >= gapMinH {
		return m.h - 3
	}
	return m.h - 2
}

func (m Model) confirmButtons() string {
	btn := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 3)
	yes := btn.BorderForeground(lipgloss.Color("214")).Render(sTitle.Render(lang.T("ui.yes")))
	no := btn.BorderForeground(lipgloss.Color("240")).Render(sMuted.Render(lang.T("ui.no")))
	return lipgloss.JoinHorizontal(lipgloss.Top, zone.Mark("btn:y", yes), "   ", zone.Mark("btn:n", no))
}

func (m Model) viewHeader() string {
	right := m.updateNotice() + m.statusLine()
	var full, brief, short []string
	for i, t := range m.tabs() {
		full, short = append(full, fmt.Sprintf("%d %s", i+1, lang.T(tabKeys[t]))), append(short, fmt.Sprint(i+1))
		brief = append(brief, fmt.Sprintf("%d %s", i+1, lang.T(tabKeys[t]+"_short")))
	}
	at := slices.Index(m.tabs(), m.tab)
	mixed, active := slices.Clone(brief), slices.Clone(short)
	if !m.help && at >= 0 {
		mixed[at], active[at] = full[at], full[at]
	}
	for _, tabs := range [][]string{full, mixed, brief, active, short} {
		var parts []string
		for i, t := range tabs {
			st := sTabOff
			if i == at && !m.help {
				st = sTabOn
			}
			parts = append(parts, zone.Mark(fmt.Sprintf("tab:%d", i), st.Render(" "+t+" ")))
		}
		left := strings.Join(parts, "")
		if gap := m.w - lipgloss.Width(left) - lipgloss.Width(right); gap >= 1 {
			return left + strings.Repeat(" ", gap) + right
		}
	}
	return truncate(right, m.w)
}

func (m Model) statusLine() string {
	g := m.g
	if m.guild {
		key := "guild.status"
		if len(g.Guild.Heroes) == 1 {
			key = "guild.status_one"
		}
		s := sMuted.Render(lang.T(key, len(g.Guild.Heroes))) + sGold.Render(lang.T("status.gold", game.Group(int64(g.Guild.Gold))))
		if g.Guild.Christmas() {
			s += sGift.Render(lang.T("status.ornaments", g.Guild.Ornaments))
		}
		return s
	}
	h := g.Hero
	hp := hpStyle(h.HP, h.MaxHP()).Render(fmt.Sprintf("HP %d/%d", h.HP, h.MaxHP()))
	where := lang.T("status.town")
	if g.Exp != nil {
		where = lang.T("status.floor", g.Floor(g.Exp.Level.Depth))
	}
	return hp + sMuted.Render(lang.T("status.level", h.Level, where)) + sGold.Render(lang.T("status.gold", game.Group(int64(g.Guild.Gold))))
}

func (m Model) viewFooter() string {
	auto := lang.T("prep.off")
	if m.g.Auto {
		auto = lang.T("prep.on")
	}
	tabs := len(m.tabs())
	keys := lang.T("footer.dungeon", tabs, auto)
	switch {
	case m.guild:
		keys = lang.T("footer.guild", tabs, lang.T(m.guildAction()))
	case m.g.InTown():
		keys = lang.T("footer.town", tabs, auto)
	}
	if m.confirmDo != nil {
		return truncate(sMuted.Render(lang.T("footer.confirm")), m.w)
	}
	if m.saveErr != nil {
		return truncate(sWarn.Render(lang.T("footer.save_error", m.saveErr.Error())), m.w)
	}
	if m.updateErr != "" && time.Since(m.updateErrAt) < updateErrShow {
		return truncate(sWarn.Render(m.updateErr), m.w)
	}
	if m.notice != "" && time.Since(m.noticeAt) < noticeShow {
		return truncate(m.noticeStyle().Render(m.notice), m.w)
	}
	for lipgloss.Width(keys) > m.w && strings.Contains(keys, " · ") {
		_, keys, _ = strings.Cut(keys, " · ")
	}
	if gap := m.w - lipgloss.Width(keys) - lipgloss.Width(update.Version); gap >= 2 {
		keys += strings.Repeat(" ", gap) + update.Version
	}
	return truncate(sMuted.Render(keys), m.w)
}

func (m Model) viewDungeon(h int) string {
	g := m.g
	if g.Exp == nil {
		return m.viewTownScreen(h)
	}
	side := m.w >= game.MapW+sideW
	mapW := min(game.MapW, m.w)
	if side {
		mapW = min(game.MapW, m.w-sideW)
	}
	stats := ""
	if !side {
		stats = m.statsLine(mapW)
	}
	mapH := min(game.MapH, h-1-lipgloss.Height(stats)-dungeonLogMinH)
	if side {
		mapH = min(game.MapH, h-1-dungeonLogMinH)
	}
	if mapH < dungeonMapMinH {
		mapH, stats = max(1, h-2), ""
	}
	left := m.renderMap(mapW, mapH)
	logH := h - mapH - 1
	if stats != "" {
		left = lipgloss.JoinVertical(lipgloss.Left, left, stats)
		logH -= lipgloss.Height(stats)
	}
	doingStyle := sDoing
	if g.Exp.Retreating {
		doingStyle = sWarn
	}
	rule := ""
	if n := m.actingRule(); n > 0 {
		rule = lang.T("doing.rule", n)
	}
	doing := doingStyle.Render(truncate("▸ "+rule+g.Doing(), mapW))
	if logH >= 3 {
		doing += "\n"
		logH--
	}
	left = lipgloss.JoinVertical(lipgloss.Left, left, doing, m.renderLog(m.g.Log, mapW, logH))
	if !side {
		return left
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, sPanel.Width(m.w-mapW-1).Height(h).Render(m.heroPanel(min(48, m.w-mapW-3), h, false)))
}

func (m Model) viewTownScreen(h int) string {
	listW := min(townListW, m.w)
	sceneW := m.w - listW
	if sceneW < townSceneMinW {
		art := m.tavern(m.g)
		listH := h - lipgloss.Height(art) - 1
		if listH < townListMinH {
			return m.viewTownList(m.w, h)
		}
		return lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.PlaceHorizontal(m.w, lipgloss.Center, art), "", m.viewTownList(m.w, listH))
	}
	sceneH, logH := game.MapH, h-game.MapH
	if logH < 3 {
		sceneH, logH = h-1, 1
	}
	left := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.Place(sceneW, sceneH, lipgloss.Center, lipgloss.Center, m.viewTown(sceneW-2)),
		m.renderLog(m.g.Log, sceneW, logH))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, sPanel.Width(listW-1).Height(h).Render(m.viewTownList(listW-2, h)))
}

func (m Model) viewSummary() string {
	s := m.summary
	title := lang.T("summary.title", fmtDuration(s.Away))
	var b strings.Builder
	b.WriteString(sTitle.Render(title) + "\n\n")
	for _, h := range s.Heroes {
		line := lang.T("summary.hero", h.Name, h.LevelFrom, h.LevelTo, h.DepthFrom, h.DepthTo, h.Returns, h.Deaths, h.Kills)
		if h.BossKills > 0 {
			line += lang.T("summary.hero_bosses", h.BossKills)
		}
		if h.Dungeons > 0 {
			line += lang.T("summary.hero_dungeons", h.Dungeons)
		}
		b.WriteString(lipgloss.NewStyle().Width(min(m.w-4, 90)).Render(sTitle.Render(h.Name)+strings.TrimPrefix(line, h.Name)) + "\n")
	}
	b.WriteString("\n" + sGold.Render(lang.T("summary.gold", game.Group(int64(s.Gold)))) + "\n")
	if s.Capped {
		b.WriteString("\n" + sMuted.Render(lang.T("summary.capped", fmtDuration(game.OfflineCap))) + "\n")
	}
	key := "summary.any_key"
	if m.narrow() {
		key = "summary.any_key_touch"
	}
	b.WriteString("\n" + sMuted.Render(lang.T(key)))
	return b.String()
}

// hangLine fits a "Label  value  detail" line to w: it breaks at the double spaces first and keeps
// the following lines under the value.
func hangLine(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	i := strings.Index(s, "  ")
	if i < 0 {
		return lipgloss.NewStyle().Width(w).Render(s)
	}
	value := strings.TrimLeft(s[i:], " ")
	label := s[:len(s)-len(value)]
	pad := lipgloss.Width(label)
	if w-pad < 10 {
		return lipgloss.NewStyle().Width(w).Render(s)
	}
	var groups []string
	for _, seg := range strings.Split(value, "  ") {
		toks := []string{seg}
		if lipgloss.Width(seg) > w-pad {
			toks = strings.SplitAfter(seg, ", ")
		}
		for _, t := range toks {
			if t = strings.TrimSpace(t); t == "" {
				continue
			}
			n, sep := len(groups), "  "
			if n > 0 && strings.HasSuffix(groups[n-1], ",") {
				sep = " "
			}
			if n > 0 && lipgloss.Width(groups[n-1]+sep+t) <= w-pad {
				groups[n-1] += sep + t
			} else {
				groups = append(groups, t)
			}
		}
	}
	var lines []string
	for _, g := range groups {
		for _, l := range strings.Split(lipgloss.NewStyle().Width(w-pad).Render(g), "\n") {
			lines = append(lines, strings.Repeat(" ", pad)+strings.TrimRight(l, " "))
		}
	}
	lines[0] = label + lines[0][pad:]
	return strings.Join(lines, "\n")
}

func fmtDuration(d time.Duration) string {
	h, mins := int(d.Hours()), int(d.Minutes())%60
	if h == 0 {
		return fmt.Sprintf("%dmin", mins)
	}
	return fmt.Sprintf("%dh%02d", h, mins)
}

func (m Model) viewTown(w int) string {
	g := m.g
	art := m.tavern(m.g)
	next := sTitle.Render(lang.T("town.press_e"))
	if g.Auto {
		secs := (game.TownWaitMs - g.AccMs + 999) / 1000
		next = sMuted.Render(lang.T("town.next_in", max(0, secs)))
	}
	text := lipgloss.NewStyle().Width(w).Align(lipgloss.Center)
	return lipgloss.JoinVertical(lipgloss.Center, art, "", sTitle.Render(lang.T("town.title")),
		text.Render(lang.T("town.rest")), text.Render(next), text.Render(sMuted.Render(lang.T("town.press_prep"))))
}

var (
	fireColors  = []string{"226", "220", "214", "208", "202", "196"}
	lightColors = []string{"222", "179", "137", "94", "58"}
	lampStyles  = func() []lipgloss.Style {
		var s []lipgloss.Style
		for _, c := range lightColors {
			s = append(s, lipgloss.NewStyle().Foreground(lipgloss.Color(c)))
		}
		return s
	}()
	sDark = lipgloss.NewStyle().Foreground(lipgloss.Color("235"))
)

// flicker is a cheap hash of the animation frame, so the fire moves without touching the game RNG.
func flicker(frame, salt int64) float64 {
	x := uint64(frame)*2654435761 + uint64(salt)*40503
	x ^= x >> 13
	x *= 0x5bd1e995
	x ^= x >> 15
	return float64(x%1000) / 1000
}

func (m Model) statsLine(w int) string {
	h := m.g.Hero
	s := lang.T("stats.line",
		h.Atk(), h.Def(), h.Spd(), h.Potions, h.XP, game.XPToNext(h.Level))
	if h.MaxMP() > 0 {
		s += lang.T("stats.mp", h.MP, h.MaxMP())
	}
	if sp := h.SpellAtk(); sp > 0 {
		s += lang.T("stats.spell", sp)
	}
	if e := m.g.Exp; e != nil {
		s += lang.T("stats.bag", len(e.Bag), m.g.BagCap())
	}
	lines := strings.Split(lipgloss.NewStyle().Width(w).Render(h.Name+" · "+s), "\n")
	for i, l := range lines {
		l = strings.TrimRight(l, " ")
		if rest, ok := strings.CutPrefix(l, h.Name); ok && i == 0 {
			lines[i] = sTitle.Render(h.Name) + sStats.Render(rest)
			continue
		}
		lines[i] = sStats.Render(l)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderMap(w, h int) string {
	g := m.g
	l := g.Exp.Level
	hp := g.Hero.Pos
	cx := clamp(hp.X-w/2, 0, game.MapW-w)
	cy := clamp(hp.Y-h/2, 0, game.MapH-h)
	overlay, flash, shake := m.fxLayers()
	return m.drawMap(l, cx-shake, cy, w, h, overlay, flash, sHero)
}

// miniMap is the part of the i-th hero's floor around them, w by h, for the guild's hero cards.
func (m Model) miniMap(g *game.Game, i, w, h int) string {
	m.g = g
	hp := g.Hero.Pos
	cx := clamp(hp.X-w/2, 0, game.MapW-w)
	cy := clamp(hp.Y-h/2, 0, game.MapH-h)
	return m.drawMap(g.Exp.Level, cx, cy, w, h, nil, m.flashes(g.Exp.Level), heroStyle(i))
}

func (m Model) drawMap(l *game.Level, cx, cy, w, h int, overlay, flash map[game.Pos]fxCell, hero lipgloss.Style) string {
	var sb strings.Builder
	for y := cy; y < cy+h; y++ {
		if y > cy {
			sb.WriteByte('\n')
		}
		var run strings.Builder
		var runStyle *lipgloss.Style
		flush := func() {
			if runStyle != nil && run.Len() > 0 {
				sb.WriteString(runStyle.Render(run.String()))
			}
			run.Reset()
		}
		for x := cx; x < cx+w; x++ {
			p := game.Pos{X: x, Y: y}
			ch, st := m.cell(l, p)
			if p == m.g.Hero.Pos {
				st = &hero
			}
			if o, ok := overlay[p]; ok {
				ch, st = o.r, o.st
			} else if f, ok := flash[p]; ok && ch != ' ' {
				st = f.st
			}
			if runStyle != st {
				flush()
				runStyle = st
			}
			run.WriteRune(ch)
		}
		flush()
	}
	return sb.String()
}

func (m Model) cell(l *game.Level, p game.Pos) (rune, *lipgloss.Style) {
	g := m.g
	if p.Y < 0 || p.Y >= game.MapH || p.X < 0 || p.X >= game.MapW {
		return ' ', &sPlain
	}
	if p == g.Hero.Pos {
		return '@', &sHero
	}
	if !l.IsSeen(p) && !m.seeAll {
		return ' ', &sPlain
	}
	if mon := l.MonsterAt(p); mon != nil && (m.seeAll || l.Visible(g.Hero.Pos, p)) {
		k := mon.Info()
		return k.Glyph, monsterStyle(k)
	}
	visible := l.Visible(g.Hero.Pos, p)
	if i := l.ItemAt(p); i >= 0 {
		f := l.Items[i]
		if !visible {
			return f.Glyph(), &sDim
		}
		return f.Glyph(), floorItemStyle(f)
	}
	t := l.At(p)
	if lit := m.lampLight(l, p, visible); lit >= 0 && t != game.StairsDown && t != game.StairsUp {
		return t.Glyph(), &lampStyles[lit]
	}
	if !visible {
		return t.Glyph(), &sDim
	}
	return t.Glyph(), tileStyle(t)
}

// lampLight returns the warmth level of a tile lit by the hero's lamp, or -1 when it is dark.
// It only lights what the hero sees, so light never goes through walls.
func (m Model) lampLight(l *game.Level, p game.Pos, visible bool) int {
	if m.g.Guild.Effects == game.EffectsOff || !visible {
		return -1
	}
	h := m.g.Hero.Pos
	dx, dy := float64(p.X-h.X), float64(p.Y-h.Y)*2
	radius := lampRadius
	if m.g.Guild.Effects == game.EffectsFull {
		radius += flicker(m.lastTick.UnixMilli()/campfireFrameMs, 2) * lampFlicker
	}
	d := math.Sqrt(dx*dx + dy*dy)
	if d > radius {
		return -1
	}
	return min(len(lampStyles)-1, int(d/radius*float64(len(lampStyles))))
}

func (m Model) renderLog(entries []game.LogEntry, w, h int) string {
	start := max(0, len(entries)-h)
	var lines []string
	for i := len(entries) - 1; i >= start && len(lines) < h; i-- {
		e := entries[i]
		text := e.Text
		if e.Count > 1 {
			text += fmt.Sprintf(" ×%d", e.Count)
		}
		wrapped := strings.Split(logStyle(e.Kind).Width(w).Render(text), "\n")
		if len(lines)+len(wrapped) > h {
			wrapped = []string{logStyle(e.Kind).Render(ellipsis(text, w))}
		}
		lines = append(wrapped, lines...)
	}
	return strings.Join(lines, "\n")
}

const (
	heroColW   = 48
	heroColGap = 4
)

// heroLines is the hero tab: one column on narrow screens, two side by side when both fit.
func (m Model) heroLines() []string {
	w := min(heroColW, m.w-4)
	left := m.heroPanel(w, math.MaxInt/2, true)
	if rw := min(56, m.w-w-heroColGap); rw >= 32 {
		right := strings.TrimPrefix(m.heroSide(rw), "\n")
		s := lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(w+heroColGap).Render(left), right)
		return strings.Split(s, "\n")
	}
	return strings.Split(left+m.heroSide(w), "\n")
}

// heroSide holds what the hero tab adds beyond the panel: abilities and the last death.
func (m Model) heroSide(w int) string {
	s := m.heroAbilities(w)
	if d := m.g.LastDeath; len(d) > 0 {
		s += "\n" + sTitle.Render(lang.T("hero.last_death")) + "\n"
		if sc := m.g.DeathScene; sc != nil {
			s = strings.TrimSuffix(s, "\n") + sMuted.Render(lang.T("hero.death_floor", sc.Depth)) + "\n" + deathScene(sc, w) + "\n"
		}
		for _, e := range d {
			s += logStyle(e.Kind).Width(w).Render(e.Text) + "\n"
		}
	}
	return s
}

// abilityLabel is an ability's name with its unlock level and mana cost.
func abilityLabel(a game.Ability) string {
	info := game.AbilityInfo[a]
	if info.Mana > 0 {
		return lang.T("ability.label_mana", a.Name(), info.Level, info.Mana)
	}
	return lang.T("ability.label", a.Name(), info.Level)
}

// heroAbilities lists every ability of the hero's class, unlocked or not, with what it does.
// deathScene draws the saved map around the hero's corpse, dropping rows the hero never saw.
func deathScene(sc *game.DeathScene, w int) string {
	var rows []string
	for i, glyphs := range sc.Glyphs {
		marks := sc.Marks[i]
		if strings.TrimSpace(marks) == "" {
			continue
		}
		var b strings.Builder
		for j, r := range []rune(glyphs) {
			if j >= w || j >= len(marks) {
				break
			}
			b.WriteString(markStyle(marks[j], r).Render(string(r)))
		}
		rows = append(rows, b.String())
	}
	return strings.Join(rows, "\n")
}

func markStyle(mark byte, r rune) lipgloss.Style {
	switch mark {
	case game.MarkFloor:
		return sFloor
	case game.MarkWall:
		return sWall
	case game.MarkDoor:
		return sDoor
	case game.MarkStairs:
		return sStairs
	case game.MarkDim:
		return sDim
	case game.MarkHero:
		return sWarn
	case game.MarkMonster, game.MarkKiller:
		st := *monsterStyle(kindByGlyph(r))
		return st.Underline(mark == game.MarkKiller)
	case game.MarkGold:
		return sGold
	case game.MarkPotion:
		return sPotion
	case game.MarkGift:
		return sGift
	}
	if mark >= game.MarkItem(game.Common) && mark <= game.MarkItem(game.Legendary) {
		return rarityStyles[mark-game.MarkItem(game.Common)]
	}
	return sPlain
}

func kindByGlyph(r rune) game.MonsterKind {
	for _, k := range append(slices.Concat(game.MonsterKinds, game.BossKinds), game.SnowmanKind, game.KrampusKind) {
		if k.Glyph == r {
			return k
		}
	}
	return game.MonsterKind{Glyph: r}
}

func (m Model) heroAbilities(w int) string {
	h := m.g.Hero
	s := "\n" + sTitle.Render(lang.T("hero.abilities")) + "\n"
	desc := lipgloss.NewStyle().Width(w - 2)
	for _, a := range game.ClassAbilities(h.Class) {
		mark, name, text := "✓ ", sValue.Bold(true), sSoft
		if !h.Has(a) {
			mark, name, text = "· ", sMuted, sMuted
		}
		s += name.Render(mark+abilityLabel(a)) + "\n"
		for _, l := range strings.Split(desc.Render(a.Desc()), "\n") {
			s += "  " + text.Render(l) + "\n"
		}
	}
	return s
}

func (m Model) heroAbilityNames(w int) string {
	var abilities []string
	for a := range game.NumAbilities {
		if m.g.Hero.Has(a) {
			abilities = append(abilities, a.Name())
		}
	}
	if len(abilities) == 0 {
		return ""
	}
	return "\n" + sSection.Render(lang.T("hero.abilities")) + "\n" + lipgloss.NewStyle().Width(w).Render(strings.Join(abilities, ", ")) + "\n"
}

func pct(f float64) int { return int(f*100 + 0.5) }

var verb = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)

// stat renders a text with its words muted and its numbers bright.
func stat(key string, args ...any) string { return statIn([]lipgloss.Style{sValue}, key, args...) }

// statIn colors the i-th number with styles[i], or with the last style when there are fewer styles.
func statIn(styles []lipgloss.Style, key string, args ...any) string {
	tpl := lang.T(key)
	var b strings.Builder
	muted := func(s string) {
		for i, line := range strings.Split(s, "\n") {
			if i > 0 {
				b.WriteString("\n")
			}
			if line != "" {
				b.WriteString(sMuted.Render(line))
			}
		}
	}
	last, n := 0, 0
	for _, loc := range verb.FindAllStringIndex(tpl, -1) {
		muted(tpl[last:loc[0]])
		st := styles[min(max(n-1, 0), len(styles)-1)]
		if v := tpl[loc[0]:loc[1]]; v == "%%" {
			b.WriteString(st.Render("%"))
		} else {
			st = styles[min(n, len(styles)-1)]
			b.WriteString(st.Render(fmt.Sprintf(v, args[n])))
			n++
		}
		last = loc[1]
	}
	muted(tpl[last:])
	return b.String()
}

// typicalDex is the DEX of a common monster on the hero's floor, or on the deepest floor while in town.
func (m Model) typicalDex() int {
	depth := m.g.Deepest()
	if e := m.g.Exp; e != nil {
		depth = e.Level.Depth
	}
	return game.TypicalDex(max(1, depth))
}

// heroCombat lists the numbers that decide a fight, from the same formulas the game uses.
func (m Model) heroCombat() string {
	h := m.g.Hero
	s := "\n" + sTitle.Render(lang.T("hero.combat")) + "\n" + stat("hero.atk", h.Atk()) + stat("hero.def", h.Def())
	if sp := h.SpellAtk(); sp > 0 {
		s += statIn([]lipgloss.Style{sMP}, "hero.spell", sp)
	}
	s += stat("hero.rates", pct(h.MissChance(m.typicalDex())), pct(h.CritChance(m.typicalDex())))
	s += stat("hero.crit_damage", h.CritDamage())
	if d := h.DodgeChance(); d > 0 {
		s += stat("hero.dodge", pct(d))
	}
	s += stat("hero.speed", h.Spd(), game.StepsPerSec(h.Spd()))
	if r := h.ManaPerStep(); r > 0 {
		s += statIn([]lipgloss.Style{sMP}, "hero.mana_regen", r)
	}
	s += statIn([]lipgloss.Style{sPotion, sHPGood}, "hero.potions_heal", h.Potions, m.g.PotionHeal())
	s += statIn([]lipgloss.Style{sGold}, "hero.gold_find", h.Effect(game.GoldFind))
	if h.Has(game.TreasureNose) {
		s += statIn([]lipgloss.Style{sGold}, "hero.gold_nose", game.NoseGoldMult, game.TreasureNose.Name())
	}
	return s
}

func (m Model) heroPanel(w, maxH int, tab bool) string {
	g := m.g
	h := g.Hero
	var b strings.Builder
	if h.Name != "" {
		b.WriteString(sTitle.Render(h.Name) + " · ")
	}
	fmt.Fprintf(&b, "%s %s\n", sSection.Render(h.Class.Name()), lang.T("hero.level", h.Level))
	dungeon := g.DungeonName()
	if g.Prestiges > 0 {
		dungeon += lang.T("hero.prestige", g.Prestiges, h.LegacyPoints)
	}
	b.WriteString(sMuted.Render(dungeon) + "\n")
	wrap := lipgloss.NewStyle().Width(w)
	b.WriteString(wrap.Render(stat("hero.attrs", h.Attr(game.Str), h.Attr(game.Dex), h.Attr(game.Int), h.Attr(game.Con))) + "\n")
	fmt.Fprintf(&b, "HP  %s\n", numBar(h.HP, h.MaxHP(), w-4, hpStyle(h.HP, h.MaxHP())))
	if h.MaxMP() > 0 {
		fmt.Fprintf(&b, "MP  %s\n", numBar(h.MP, h.MaxMP(), w-4, sMP))
	}
	fmt.Fprintf(&b, "XP  %s\n", numBar(h.XP, game.XPToNext(h.Level), w-4, sXP))
	if tab {
		b.WriteString(m.heroCombat())
	} else {
		b.WriteString(stat("hero.atk_def", h.Atk(), h.Def()))
		if sp := h.SpellAtk(); sp > 0 {
			b.WriteString(statIn([]lipgloss.Style{sMP}, "hero.spell", sp))
		}
		b.WriteString(stat("hero.speed", h.Spd(), game.StepsPerSec(h.Spd())))
		b.WriteString(statIn([]lipgloss.Style{sPotion, sGold}, "hero.potions_gold", h.Potions, game.Group(int64(g.Guild.Gold))))
	}
	b.WriteString("\n" + sTitle.Render(lang.T("hero.equipment")) + "\n")
	for s, it := range h.Equip {
		if it == nil {
			b.WriteString(sMuted.Render(truncate(lang.T("hero.no_slot", game.Slot(s).Glyph(), lang.T(slotNames[s])), w)) + "\n")
			continue
		}
		b.WriteString(itemStyle(it).Width(w).Render(fmt.Sprintf("%c %s (%s)", it.Slot.Glyph(), it.Title(), game.SlotLabel(game.Slot(s), it))) + "\n")
	}
	if !tab {
		b.WriteString(m.heroAbilityNames(w))
	}
	if e := g.Exp; e != nil {
		fmt.Fprintf(&b, "\n%s %s", sTitle.Render(lang.T("hero.expedition")), stat("hero.exp_floor", e.Num, g.Floor(e.Level.Depth)))
		b.WriteString(statIn([]lipgloss.Style{sGold, sValue}, "hero.exp_loot", e.Gold, len(e.Bag), g.BagCap()))
		if e.Retreating {
			b.WriteString(sWarn.Render(lang.T("hero.retreating")) + "\n")
		}
	}
	records := "hero.records_line"
	if tab {
		records = "hero.records_tab"
	}
	bottom := "\n" + sTitle.Render(lang.T("hero.records")) + "\n" +
		stat(records, g.Reached, g.BossKills, g.Returns, g.Deaths)
	if e := g.Exp; e != nil {
		avail := maxH - strings.Count(b.String(), "\n") - strings.Count(bottom, "\n")
		shown, used := 0, 0
		for i, it := range e.Bag {
			text := glueGold(lang.T("hero.bag_item", it.Slot.Glyph(), it.Title(), it.StatLabel(), game.Num(it.SellPrice())), it.SellPrice())
			lines := strings.Split(lipgloss.NewStyle().Width(w).Render(text), "\n")
			for j, l := range lines {
				lines[j] = withGold(l, itemStyle(it), it.SellPrice(), sGold)
			}
			line := strings.Join(lines, "\n")
			need := lipgloss.Height(line)
			if i < len(e.Bag)-1 {
				need++
			}
			if used+need > avail {
				break
			}
			b.WriteString(line + "\n")
			used += lipgloss.Height(line)
			shown++
		}
		if rest := len(e.Bag) - shown; rest > 0 {
			b.WriteString(sMuted.Render(lang.T("hero.more_items", rest)) + "\n")
		}
	}
	return b.String() + bottom
}

var helpPages = func() []string {
	p := []string{"help.page.symbols", "help.page.how", "help.page.tactics", "help.page.attrs", "help.page.classes"}
	if game.XmasOn {
		p = append(p, xmasPage)
	}
	return append(p, newsPage)
}()

const xmasPage = "help.page.xmas"

func (m Model) viewHelp(h int) string {
	var tabs []string
	for i, p := range helpPages {
		st := sTabOff
		if i == m.helpPage {
			st = sTabOn
		}
		name := strings.ReplaceAll(lang.T(p), " ", "\u00a0")
		tabs = append(tabs, zone.Mark(fmt.Sprintf("help:%d", i), st.Render(" "+name+" ")))
	}
	head := lipgloss.NewStyle().Width(m.w).Render(strings.Join(tabs, " ")) + "\n\n"
	footKey := "help.footer"
	if m.narrow() {
		footKey = "help.footer_touch"
	}
	foot := "\n" + sMuted.Render(truncate(lang.T(footKey), m.w))
	bodyH := max(1, h-lipgloss.Height(head))
	if m.helpPage == 0 {
		return head + m.viewSymbols(bodyH-1) + foot
	}
	w := min(m.w, 80)
	var lines []string
	text := helpText(helpPages[m.helpPage])
	if helpPages[m.helpPage] == newsPage {
		text = m.newsText()
	}
	for _, p := range strings.Split(text, "\n") {
		if title, ok := strings.CutPrefix(p, "## "); ok {
			lines = append(lines, sTitle.Render(truncate(title, w)))
			continue
		}
		if title, ok := strings.CutPrefix(p, "# "); ok {
			lines = append(lines, sSection.Render(truncate(title, w)))
			continue
		}
		lines = append(lines, hangWrap(p, w)...)
	}
	top := clamp(m.helpTop, 0, max(0, len(lines)-bodyH))
	*m.shown = scrolled{top, max(0, len(lines)-bodyH)}
	lines = lines[top:min(len(lines), top+bodyH)]
	for len(lines) < bodyH {
		lines = append(lines, "")
	}
	return head + strings.Join(lines, "\n") + foot
}

// helpText is a help page; the classes page is built from the ability table so it never goes stale.
func helpText(page string) string {
	if page == newsPage {
		return ""
	}
	if page == xmasPage {
		return xmasHelp()
	}
	if page != "help.page.classes" {
		return lang.T(page + ".text")
	}
	s := lang.T("help.classes.intro")
	for c := range game.NumClasses {
		main := lang.T([...]string{"stat.str", "stat.dex", "stat.int", "stat.con"}[c.MainAttr()])
		desc := []rune(c.Desc() + lang.T("class.main", main) + ".")
		s += "\n\n# " + c.Name() + "\n" + strings.ToUpper(string(desc[:1])) + string(desc[1:])
		for _, a := range game.ClassAbilities(c) {
			s += "\n  " + abilityLabel(a) + "\n    " + a.Desc()
		}
	}
	return s
}

// hangWrap wraps an indented line so continuation lines align with its text column ("  FOR  text...").
func hangWrap(p string, w int) []string {
	body := strings.TrimLeft(p, " ")
	cut := len(p) - len(body)
	if cut > 0 {
		if i := strings.Index(body, "  "); i > 0 {
			rest := strings.TrimLeft(body[i:], " ")
			cut = len(p) - len(rest)
		}
	}
	pad := lipgloss.Width(p[:cut])
	wrapped := strings.Split(lipgloss.NewStyle().Width(max(10, w-pad)).Render(p[cut:]), "\n")
	for i := range wrapped {
		if i == 0 {
			wrapped[i] = p[:cut] + wrapped[i]
		} else {
			wrapped[i] = strings.Repeat(" ", pad) + wrapped[i]
		}
	}
	return wrapped
}

func (m Model) viewSymbols(h int) string {
	rows := [][2]string{
		{sHero.Render("@"), lang.T("help.hero")},
		{sFloor.Render("."), lang.T("help.floor")},
		{sFloor.Render("#"), lang.T("help.corridor")},
		{sDoor.Render("+"), lang.T("help.door")},
		{sDoor.Render("'"), lang.T("help.door_open")},
		{sWall.Render("- |"), lang.T("help.wall")},
		{sStairs.Render(">"), lang.T("help.stairs_down")},
		{sStairs.Render("<"), lang.T("help.stairs_up")},
		{sGold.Render("$"), lang.T("help.gold")},
		{sPotion.Render("!"), lang.T("help.potion")},
		{sPlain.Render(")"), lang.T("slot.weapon")},
		{sPlain.Render("["), lang.T("slot.armor")},
		{sPlain.Render("]"), lang.T("slot.boots")},
		{sPlain.Render("^"), lang.T("slot.helmet")},
		{sPlain.Render("}"), lang.T("slot.shield")},
	}
	if m.g.Guild.Christmas() {
		rows = append(rows, [2]string{sGift.Render("*"), lang.T("help.gift")},
			[2]string{monsterStyle(game.SnowmanKind).Render(string(game.SnowmanKind.Glyph)), lang.T(game.SnowmanKind.Name)},
			[2]string{monsterStyle(game.KrampusKind).Render(string(game.KrampusKind.Glyph)), lang.T("help.boss", lang.T(game.KrampusKind.Name))})
	}
	var unknown [][2]string
	for _, k := range game.MonsterKinds {
		if k.MinDepth > m.g.MaxDepth {
			unknown = append(unknown, [2]string{sMuted.Render("?"), sMuted.Render(lang.T("help.unknown"))})
			break
		}
		rows = append(rows, [2]string{monsterStyle(k).Render(string(k.Glyph)), lang.T(k.Name)})
	}
	for i, k := range game.BossKinds {
		if (i+1)*game.BossEvery > m.g.MaxDepth {
			unknown = append(unknown, [2]string{sMuted.Render("?"), sMuted.Render(lang.T("help.unknown_boss"))})
			break
		}
		rows = append(rows, [2]string{monsterStyle(k).Render(string(k.Glyph)), lang.T("help.boss", lang.T(k.Name))})
	}
	cell := func(r [2]string) string {
		return "  " + r[0] + strings.Repeat(" ", max(1, 4-lipgloss.Width(r[0]))) + r[1]
	}
	cells := make([]string, len(rows))
	for i, r := range rows {
		cells[i] = cell(r)
	}
	var below []string
	for _, r := range unknown {
		below = append(below, hangWrap(cell(r), m.w)...)
	}
	rarity := lipgloss.NewStyle().Width(m.w).Render(lang.T("help.rarity"))
	perCol := max(1, h-1-len(below)-lipgloss.Height(rarity))
	var lines []string
	for n := (len(cells) + perCol - 1) / perCol; n >= 1; n-- {
		lines = symbolColumns(cells, n)
		if n == 1 || slices.IndexFunc(lines, func(l string) bool { return lipgloss.Width(l) > m.w }) < 0 {
			break
		}
	}
	if slices.IndexFunc(lines, func(l string) bool { return lipgloss.Width(l) > m.w }) >= 0 {
		lines = nil
		for _, c := range cells {
			lines = append(lines, hangWrap(c, m.w)...)
		}
	}
	lines = append(append(append(lines, below...), ""), strings.Split(sMuted.Render(rarity), "\n")...)
	top := clamp(m.helpTop, 0, max(0, len(lines)-h))
	*m.shown = scrolled{top, max(0, len(lines)-h)}
	return strings.Join(lines[top:min(len(lines), top+h)], "\n")
}

// symbolColumns lays the symbol cells out top to bottom in n columns, each as wide as its widest cell.
func symbolColumns(cells []string, n int) []string {
	per := (len(cells) + n - 1) / n
	lines := make([]string, per)
	for c := 0; c*per < len(cells); c++ {
		col := cells[c*per : min(len(cells), (c+1)*per)]
		w := 0
		for _, cell := range col {
			w = max(w, lipgloss.Width(cell))
		}
		for i := range per {
			cell := ""
			if i < len(col) {
				cell = col[i]
			}
			if c*per+per < len(cells) {
				cell += strings.Repeat(" ", w-lipgloss.Width(cell)+2)
			}
			lines[i] += cell
		}
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return lines
}

var slotNames = [...]string{"slot.weapon", "slot.armor", "slot.boots", "slot.helmet", "slot.shield"}

func numBar(v, maxV, w int, st lipgloss.Style) string {
	num := fmt.Sprintf(" %9s", fmt.Sprintf("%d/%d", v, maxV))
	return bar(v, maxV, w-len(num), st) + sMuted.Render(num)
}

func bar(v, maxV, w int, st lipgloss.Style) string {
	w = max(w, 4)
	filled := 0
	if maxV > 0 {
		filled = clamp(v*w/maxV, 0, w)
	}
	return st.Render(strings.Repeat("█", filled)) + sDim.Render(strings.Repeat("░", w-filled))
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	return max(lo, min(v, hi))
}

func truncate(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(w).Render(s)
}

// xmasHelp is the Christmas page of the help, built from the event's numbers.
func xmasHelp() string {
	pct := func(v float64) string { return num(v*100) + "%" }
	date := func(md int) string { return fmt.Sprintf("%02d/%02d", md%100, md/100) }
	price := 0
	if len(game.XmasShop) > 0 {
		price = game.XmasShop[0].Price
	}
	return lang.T("help.xmas.text", date(game.XmasStart), date(game.XmasEnd),
		pct(game.GiftChance), game.GiftOrnamentsMin, game.GiftOrnamentsMax, pct(game.GiftGoldChance), game.GiftGoldMult,
		pct(game.GiftPotionChance), pct(1-game.GiftGoldChance-game.GiftPotionChance),
		price, pct(game.SnowmanChance), pct(game.KrampusChance), pct(game.KrampusPower-1),
		game.KrampusOrnamentsMin, game.KrampusOrnamentsMax, pct(game.CaneDropChance), pct(game.CaneWipeChance))
}

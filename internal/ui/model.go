package ui

import (
	"os"
	"sync/atomic"
	"time"

	"clidle/internal/game"
	"clidle/internal/lang"
	"clidle/internal/update"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	tabDungeon = iota
	tabPrep
	tabHero
	tabSettings
	tabNerd
	tabGuild
	tabRecruit
	tabBuildings
	tabShop
	tabChest
)

const (
	tickEvery = 50 * time.Millisecond
	saveEvery = 30 * time.Second
	ruleHold  = 2 * time.Second
)

type tickMsg time.Time

type catchUpDoneMsg game.Summary

type Model struct {
	g        *game.Game
	guild    bool
	alloc    *allocDraft
	pick     *pickDraft
	pickBack int
	w, h     int
	tab      int
	help     bool
	helpPage int
	helpTop  int
	cursor   int
	edit     int
	editBack int
	// draft is the copy of the rules the editor changes; draftBase and draftLevel are the rules and hero level when it opened.
	draft      []game.Gambit
	draftBase  []game.Gambit
	draftLevel int
	heroTop    int
	// logBack is how many guild log entries the log is scrolled back from the newest; logMax is the most it can be.
	logBack   int
	logMax    *int
	shown     *scrolled
	chestPage *int
	chestSift *chestFilter
	lastTick  time.Time
	rule      int
	ruleAt    time.Time
	savePath  string
	lastSave  time.Time
	saveErr   error

	away       time.Duration
	catching   bool
	progress   *atomic.Int64
	summary    *game.Summary
	lastDeaths int
	lastBosses int

	fx []fx

	confirmText string
	confirmDo   func(*Model)
	confirmTown bool

	choosing  bool
	naming    bool
	prestige  bool
	nameDraft []rune
	crt       bool
	// seeAll draws the whole floor in the playground, without changing what the hero knows.
	seeAll bool

	confirmKeep bool
	cmd         tea.Cmd
	// notice is a short message for the footer, shown for noticeShow after noticeAt.
	notice      string
	noticeOK    bool
	noticeAt    time.Time
	wasInTown   bool
	checking    bool
	lastCheck   time.Time
	release     *update.Release
	updating    bool
	updateErr   string
	updateErrAt time.Time
	restart     bool

	news        []update.Note
	newsErr     error
	newsAt      time.Time
	newsLoading bool
	newsAuto    bool
	newsSeen    bool
}

func (m *Model) ask(text string, do func(*Model)) {
	m.confirmText, m.confirmDo, m.confirmTown, m.confirmKeep = text, do, m.g.InTown(), false
}

func New(g *game.Game) Model {
	return Model{g: g, guild: true, tab: tabGuild, lastTick: time.Now(), lastSave: time.Now(), progress: &atomic.Int64{}, shown: &scrolled{}, chestPage: new(int), chestSift: &chestFilter{}, logMax: new(int),
		lastDeaths: g.Deaths, lastBosses: g.BossKills, crt: g.Guild.CRT}
}

// NewWithSave catches up on the time spent away before resuming live play; a fresh game first asks for the class.
func NewWithSave(g *game.Game, path string, away time.Duration, fresh bool) Model {
	m := New(g)
	m.choosing = fresh
	m.naming = g.Hero.Name == ""
	if m.naming {
		Typing(true)
	}
	m.savePath = path
	m.away = away
	m.catching = away >= wakeGap
	if fresh {
		g.Guild.SeenNews = update.Version
	}
	m.newsAuto = wantsNews(g.Guild.SeenNews, fresh)
	m.newsLoading = m.newsAuto
	return m
}

// catchUp runs the offline simulation off the UI loop; while m.catching is set the model must not touch the game.
func (m Model) catchUp(away time.Duration) tea.Cmd {
	m.progress.Store(0)
	g, progress := m.g, m.progress
	g.Guild.Clock = m.lastTick.Add(-away).UnixMilli()
	return func() tea.Msg {
		return catchUpDoneMsg(g.Guild.CatchUp(away, func(f float64) { progress.Store(int64(f * 1000)); yieldToBrowser() }))
	}
}

// actingRule is the tactic (index+1) that acted last, kept on screen for ruleHold; zero when none.
func (m Model) actingRule() int {
	if m.g.Exp == nil || m.lastTick.Sub(m.ruleAt) >= ruleHold {
		return 0
	}
	return m.rule
}

func (m *Model) save(now time.Time) {
	if m.savePath == "" {
		return
	}
	m.saveErr = m.g.Save(m.savePath, now)
	m.lastSave = now
}

func (m *Model) exportSave() {
	now := time.Now()
	m.save(now)
	if err := exportSave(m.savePath, "clidle-save-"+update.Version+"-"+now.Format("2006-01-02-1504")+".json"); err != nil {
		m.saveErr = err
	}
}

// resetSave erases the save and starts a fresh game at the class screen.
func (m *Model) resetSave() {
	if m.savePath != "" {
		game.RemoveSave(m.savePath)
	}
	g := game.New(uint64(time.Now().UnixNano()), game.Warrior)
	g.Guild.Lang = lang.Current()
	w, h := m.w, m.h
	*m = NewWithSave(g, m.savePath, 0, true)
	m.w, m.h = w, h
}

func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tick()}
	if m.catching {
		cmds = append(cmds, m.catchUp(m.away))
	}
	if m.newsAuto {
		cmds = append(cmds, fetchNews())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.catching {
		m.crt = m.g.Guild.CRT
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.MouseMsg:
		return m.mouse(msg)
	case ScrollMsg:
		if !m.catching {
			m.scroll(int(msg))
		}
	case catchUpDoneMsg:
		m.catching = false
		for _, h := range m.g.Guild.Heroes {
			h.Events = nil
		}
		m.lastTick = time.Now()
		m.lastDeaths, m.lastBosses = m.g.Deaths, m.g.BossKills
		if s := game.Summary(msg); s.Eventful() {
			m.summary = &s
		}
		m.save(time.Now())
	case tickMsg:
		if m.catching {
			return m, tick()
		}
		now := time.Time(msg)
		if (m.choosing || m.naming) && m.alloc == nil {
			m.lastTick = now
			return m, tick()
		}
		if m.newsSeen {
			m.g.Guild.SeenNews, m.newsSeen = update.Version, false
			m.save(now)
		}
		gap := now.Sub(m.lastTick)
		if gap >= wakeGap {
			m.lastTick = now
			m.catching = true
			return m, tea.Batch(m.catchUp(gap), tick())
		}
		ms := gap.Milliseconds()
		m.g.Guild.Clock = m.lastTick.UnixMilli()
		m.g.Guild.Advance(ms)
		m.lastTick = m.lastTick.Add(time.Duration(ms) * time.Millisecond)
		m.collectFx(now)
		if g := m.g; g.Exp != nil && g.Exp.Acted > 0 {
			m.rule, m.ruleAt = g.Exp.Acted, now
		}
		if m.confirmDo != nil && !m.confirmKeep && m.g.InTown() != m.confirmTown {
			m.confirmDo = nil
		}
		m.bell()
		if now.Sub(m.lastSave) >= saveEvery {
			m.save(now)
		}
		return m, tea.Batch(tick(), m.townArrival(now))
	case updateFoundMsg:
		m.updateFound(msg.r)
	case updateDoneMsg:
		return m, m.updateDone(msg.err)
	case newsMsg:
		m.newsArrived(msg)
	case tea.KeyMsg:
		if m.catching {
			return m, nil
		}
		if m.summary != nil {
			m.summary = nil
			return m, nil
		}
		if m.naming && msg.String() != "ctrl+c" {
			m.nameKey(msg)
			if !m.naming && !m.choosing {
				m.save(time.Now())
			}
			return m, nil
		}
		if m.choosing && msg.String() != "ctrl+c" && msg.String() != "q" {
			m.chooseKey(msg.String())
			return m, nil
		}
		if m.confirmDo != nil {
			switch msg.String() {
			case "s", "S", "y", "Y", "enter":
				do := m.confirmDo
				m.confirmDo = nil
				do(&m)
				cmd := m.cmd
				m.cmd = nil
				return m, cmd
			case "n", "N", "esc":
				m.confirmDo = nil
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			if !m.choosing {
				m.save(time.Now())
			}
			return m, tea.Quit
		case "1", "2", "3", "4", "5", "6":
			if i, tabs := int(msg.String()[0]-'1'), m.tabs(); i < len(tabs) && m.alloc == nil && m.pick == nil {
				m.leave(func(m *Model) {
					if tabs[i] != tabHero {
						m.cursor = 0
					}
					m.tab, m.help = tabs[i], false
				})
			}
		case "r":
			if e := m.g.Exp; e != nil && !e.Retreating && !m.guild {
				m.ask(lang.T("confirm.retreat"), func(m *Model) { m.g.Retreat() })
			}
		case "a":
			if m.guild {
				break
			}
			if !m.g.Auto && m.g.InTown() {
				m.ask(lang.T("confirm.auto"), func(m *Model) { m.g.ToggleAuto(); m.depart() })
			} else {
				m.g.ToggleAuto()
			}
		case "e":
			if m.g.InTown() && !m.guild {
				m.ask(lang.T("confirm.depart"), (*Model).depart)
			}
		case "u":
			m.askUpdate()
		case "?":
			m.help, m.helpTop = !m.help, 0
		case "esc":
			switch {
			case !m.help && m.alloc != nil:
				m.alloc = nil
			case !m.help && m.pick != nil:
				m.pick, m.cursor = nil, m.pickBack
			case !m.help && m.edit > 0:
				m.leave(func(*Model) {})
			case !m.help && !m.guild:
				m.leave((*Model).openGuild)
			}
			m.help = false
		default:
			if m.help {
				m.helpKey(msg.String())
			}
			if m.listShown() && !m.help {
				m.prepKey(msg.String())
			}
			if m.tab == tabHero && !m.help {
				m.heroKey(msg.String())
			}
			if m.guild && m.tab == tabGuild && !m.help {
				m.scrollLog(map[string]int{"pgup": guildLogPage, "pgdown": -guildLogPage}[msg.String()])
			}
		}
	}
	return m, m.newsCmd()
}

func (m *Model) helpKey(key string) {
	switch key {
	case "left", "h", "shift+tab":
		m.helpPage, m.helpTop = (m.helpPage+len(helpPages)-1)%len(helpPages), 0
	case "right", "l", "tab":
		m.helpPage, m.helpTop = (m.helpPage+1)%len(helpPages), 0
	case "up", "k":
		m.helpTop = max(0, m.helpTop-1)
	case "down", "j":
		m.helpTop++
	}
}

const noticeShow = 5 * time.Second

// depart sends the open hero out, or says why the mission table cannot take it.
func (m *Model) depart() {
	if gd := m.g.Guild; m.g.InTown() && !m.g.Depart() {
		m.say(lang.T("depart.full", gd.Running(), gd.Slots()), false)
	}
}

func (m *Model) bell() {
	g := m.g
	if g.Guild.Bell && (g.Deaths > m.lastDeaths || g.BossKills > m.lastBosses) {
		os.Stdout.WriteString("\a")
	}
	m.lastDeaths, m.lastBosses = g.Deaths, g.BossKills
}

func (m *Model) heroKey(key string) {
	switch key {
	case "up", "k":
		m.heroTop--
	case "down", "j":
		m.heroTop++
	}
	m.heroTop = clamp(m.heroTop, 0, max(0, len(m.heroLines())-m.bodyH()))
}

func (m *Model) prepKey(key string) {
	rows := m.rows()
	m.cursor = clamp(m.cursor, 0, len(rows)-1)
	r := rows[m.cursor]
	if m.guild && m.tab == tabGuild && m.alloc == nil && m.pick == nil {
		cols := m.heroCols(m.w)
		if n, ok := map[string]int{"left": -1, "h": -1, "right": 1, "l": 1, "up": -cols, "k": -cols, "down": cols, "j": cols}[key]; ok {
			m.cursor = clamp(m.cursor+n, 0, len(rows)-1)
			return
		}
	}
	switch key {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(len(rows)-1, m.cursor+1)
	case "left", "h":
		if r.adjust != nil {
			r.adjust(-1)
		}
	case "right", "l":
		if r.adjust != nil {
			r.adjust(1)
		}
	case "x":
		sold := func(m *Model) {
			r.sell()
			if r.sellMsg != "" {
				m.say(r.sellMsg, true)
			}
		}
		switch {
		case r.sell != nil && r.sellAsk != "":
			m.ask(r.sellAsk, sold)
		case r.sell != nil:
			sold(m)
		}
	case "enter", " ":
		switch {
		case r.confirm != "":
			do := r.do
			if do == nil {
				enter := r.enter
				do = func(*Model) { enter() }
			}
			m.ask(r.confirm, do)
		case r.act != nil:
			r.act(m)
		case r.enter != nil:
			r.enter()
		}
	}
	m.cursor = clamp(m.cursor, 0, len(m.rows())-1)
}

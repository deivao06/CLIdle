package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"clidle/internal/game"
	"clidle/internal/lang"
	"clidle/internal/update"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestQuitOnClassScreenDoesNotSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	m := NewWithSave(game.New(1, game.Warrior), path, 0, true)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if _, err := os.Stat(path); err == nil {
		t.Fatal("saved the placeholder hero before a class was chosen")
	}
}

func TestGameOptionsMovedToSettingsTab(t *testing.T) {
	m := New(game.New(1, game.Warrior))
	for _, r := range m.prepRows() {
		if r.section == lang.T("prep.section.game") {
			t.Fatalf("%q still in preparation", r.text)
		}
	}
	m.tab = tabSettings
	if len(m.settingsRows()) < 3 {
		t.Fatal("settings tab is missing options")
	}
}

func TestResetSaveAsksThenStartsOver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	g := game.New(1, game.Mage)
	g.Guild.Gold = 500
	g.Hero.Name = "Test"
	var tm tea.Model = NewWithSave(g, path, 0, false)
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("6")})
	m := tm.(Model)
	m.cursor = len(m.settingsRows()) - 1
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m = tm.(Model); m.confirmDo == nil || m.g.Guild.Gold != 500 {
		t.Fatal("reset did not ask for confirmation first")
	}
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	m = tm.(Model)
	if m.g.Guild.Gold != 0 || !m.choosing {
		t.Fatalf("game not reset: gold %d choosing %v", m.g.Guild.Gold, m.choosing)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("old save still on disk")
	}
}

func TestHeroTabScrollsOnSmallScreens(t *testing.T) {
	g := game.New(1, game.Mage)
	g.Hero.Level, g.Hero.FreePoints = 20, 0
	var m tea.Model = New(g)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 14})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	records := lang.T("hero.records")
	if strings.Contains(m.View(), records) {
		t.Skip("screen not small enough to need scroll")
	}
	seen := false
	for range 60 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
		seen = seen || strings.Contains(m.View(), records)
	}
	if !seen {
		t.Fatal("records never scrolled into view")
	}
}

func TestChestRowsEquipAndSell(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.Equip[game.Weapon] = nil
	g.Guild.Stash = []*game.Item{{Slot: game.Weapon, Kind: game.Blade, Base: 5}, {Slot: game.Armor, Base: 3}}
	m := New(g)
	m.tab = tabChest
	m.cursor = len(m.filterRows(""))
	m.prepKey("enter")
	if m.pick == nil {
		t.Fatal("enter did not ask which hero")
	}
	m.prepKey("enter")
	if g.Hero.Equip[game.Weapon] == nil || len(g.Guild.Stash) != 1 {
		t.Fatalf("enter did not equip: stash %d", len(g.Guild.Stash))
	}
	m.cursor = len(m.filterRows(""))
	m.prepKey("x")
	if len(g.Guild.Stash) != 0 || g.Guild.Gold == 0 {
		t.Fatalf("x did not sell: stash %d gold %d", len(g.Guild.Stash), g.Guild.Gold)
	}
}

func TestHelpPagesCycleWithArrows(t *testing.T) {
	var m tea.Model = New(game.New(1, game.Warrior))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if got := m.(Model); !got.help || got.helpPage != 1 {
		t.Fatalf("help %v page %d", got.help, got.helpPage)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if got := m.(Model); got.helpPage != len(helpPages)-1 {
		t.Fatalf("page %d did not wrap", got.helpPage)
	}
}

func TestEffectsOffDrawsNoLampOrFx(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Depart()
	m := New(g)
	m.fx = []fx{{Event: game.Event{Kind: game.EventHit, Pos: g.Hero.Pos, Value: 9, Big: true}, at: m.lastTick, lvl: g.Exp.Level}}
	if o, _, shake := m.fxLayers(); len(o) == 0 || shake == 0 {
		t.Fatal("full effects should draw the hit and shake")
	}
	g.Guild.Effects = game.EffectsOff
	if o, f, shake := m.fxLayers(); len(o)+len(f) != 0 || shake != 0 {
		t.Fatal("effects off still draws")
	}
	if m.lampLight(g.Exp.Level, g.Hero.Pos, true) >= 0 {
		t.Fatal("effects off still lights the lamp")
	}
}

func TestSellingLegendaryAsksFirst(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Guild.Stash = []*game.Item{{Slot: game.Armor, Base: 3, Rarity: game.Legendary}}
	m := New(g)
	m.tab = tabChest
	m.cursor = len(m.filterRows(""))
	m.prepKey("x")
	if len(g.Guild.Stash) != 1 || m.confirmDo == nil {
		t.Fatalf("legendary sold without asking: stash %d", len(g.Guild.Stash))
	}
	m.confirmDo(&m)
	if len(g.Guild.Stash) != 0 || g.Guild.Gold == 0 {
		t.Fatalf("confirming did not sell: stash %d gold %d", len(g.Guild.Stash), g.Guild.Gold)
	}
}

func TestClassesHelpListsEveryAbility(t *testing.T) {
	text := helpText("help.page.classes")
	for a := range game.NumAbilities {
		if !strings.Contains(text, a.Name()) || !strings.Contains(text, a.Desc()) || strings.HasSuffix(a.Desc(), ".desc") {
			t.Fatalf("ability %s missing or without description", a.Name())
		}
	}
}

func TestHangLineKeepsDetailUnderTheValue(t *testing.T) {
	s := "Expeditions  102  (101 returns, 0 deaths)"
	if got := hangLine(s, 60); got != s {
		t.Errorf("fitting line changed: %q", got)
	}
	want := "Expeditions  102\n             (101 returns, 0 deaths)"
	if got := hangLine(s, 36); got != want {
		t.Errorf("hangLine(36) =\n%s\nwant\n%s", got, want)
	}
	for _, l := range strings.Split(hangLine(s, 20), "\n") {
		if lipgloss.Width(l) > 20 {
			t.Errorf("line %q wider than 20", l)
		}
	}
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		next, _ := m.Update(keyMsg(k))
		m = next.(Model)
	}
	return m
}

func TestRuleEditorChangesAndClosesARule(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.Level = game.AbilityInfo[game.SecondWind].Level
	g.ResetGambits()
	g.Hero.FreePoints = 0
	m := New(g)
	m.w, m.h = 100, 30
	m = press(m, "enter")
	m = press(m, "2")
	rows := m.rows()
	first := len(rows) - len(g.Config.Gambits) - 2
	m.cursor = first
	m = press(m, "enter")
	if m.edit != 1 {
		t.Fatalf("editor not open: edit %d", m.edit)
	}
	for i, r := range m.rows() {
		if r.label == lang.T("tactics.field.do") {
			m.cursor = i
		}
	}
	if g.Config.Gambits[0].Do != game.ActSecondWind {
		t.Fatalf("rule 1 is %v", g.Config.Gambits[0].Do)
	}
	m = press(m, "right")
	if m.draft[0].Do != game.ActAttack || g.Config.Gambits[0].Do != game.ActSecondWind {
		t.Fatalf("draft %v rules %v, want attack only in the draft (heal and bless are cleric-only)", m.draft[0].Do, g.Config.Gambits[0].Do)
	}
	m = press(m, "esc")
	if m.edit != 1 || m.confirmDo == nil {
		t.Fatalf("esc with changes should ask first: edit %d", m.edit)
	}
	m = press(m, "y")
	if m.edit != 0 || m.cursor != first || g.Config.Gambits[0].Do != game.ActSecondWind {
		t.Fatalf("edit %d cursor %d rule %v, want list at %d and the change discarded", m.edit, m.cursor, g.Config.Gambits[0].Do, first)
	}
	m = press(m, "enter")
	for i, r := range m.rows() {
		if r.label == lang.T("tactics.field.do") {
			m.cursor = i
		}
	}
	m = press(m, "right")
	for i, r := range m.rows() {
		if r.text == lang.T("tactics.done") {
			m.cursor = i
		}
	}
	m = press(m, "enter")
	if m.edit != 0 || g.Config.Gambits[0].Do != game.ActAttack {
		t.Fatalf("edit %d rule %v, want the change saved", m.edit, g.Config.Gambits[0].Do)
	}
}

func TestAddAndDeleteRule(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.FreePoints = 0
	m := New(g)
	m.w, m.h = 100, 30
	m = press(m, "enter")
	m = press(m, "2")
	n := len(g.Config.Gambits)
	m.cursor = len(m.rows()) - 2
	m = press(m, "enter")
	if len(g.Config.Gambits) != n || len(m.draft) != n+1 || m.edit != n+1 {
		t.Fatalf("rules %d draft %d edit %d", len(g.Config.Gambits), len(m.draft), m.edit)
	}
	for i, r := range m.rows() {
		if r.text == lang.T("tactics.delete") {
			m.cursor = i
		}
	}
	m = press(m, "enter", "y")
	if len(g.Config.Gambits) != n || m.edit != 0 {
		t.Fatalf("rules %d edit %d after delete", len(g.Config.Gambits), m.edit)
	}
}

func TestNewsOpensOnceAfterAnUpdate(t *testing.T) {
	old := update.Version
	defer func() { update.Version = old }()
	update.Version = "v9.9.9"
	g := game.New(1, game.Warrior)
	if m := NewWithSave(g, "", 0, true); m.newsAuto || g.Guild.SeenNews != update.Version {
		t.Fatal("a fresh game should not open the news")
	}
	g.Guild.SeenNews = "v9.9.8"
	g.Hero.Name = "Test"
	var tm tea.Model = NewWithSave(g, "", 0, false)
	tm, _ = tm.Update(newsMsg{notes: []update.Note{{Version: "v9.9.9", Body: "* new thing"}}})
	if m := tm.(Model); !m.help || helpPages[m.helpPage] != newsPage || !strings.Contains(m.newsText(), "new thing") {
		t.Fatal("news page did not open with the notes")
	}
	tm, _ = tm.Update(tickMsg(time.Now()))
	if g.Guild.SeenNews != update.Version || NewWithSave(g, "", 0, false).newsAuto {
		t.Fatalf("seen %q, the news would open again", g.Guild.SeenNews)
	}
}

func TestScrollMovesTheCursorInLists(t *testing.T) {
	m := New(game.New(1, game.Warrior))
	m.g.Hero.FreePoints = 0
	m.w, m.h = 45, 20
	m = press(m, "enter")
	m.g.Guild.Nerd = true
	m = press(m, "4")
	view := m.View()
	next, _ := m.Update(ScrollMsg(6))
	m = next.(Model)
	if m.cursor != 6 || m.View() == view {
		t.Fatalf("cursor %d after scrolling 6 lines", m.cursor)
	}
	next, _ = m.Update(ScrollMsg(-100))
	m = next.(Model)
	if m.View(); m.cursor != 0 || m.shown.top != 0 {
		t.Fatalf("cursor %d top %d after scrolling past the start", m.cursor, m.shown.top)
	}
}

func TestNameComesBeforeClassAndStaysAfterIt(t *testing.T) {
	var tm tea.Model = NewWithSave(game.New(1, game.Warrior), "", 0, true)
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m := tm.(Model); !m.naming || !strings.Contains(m.View(), lang.T("name.title")) {
		t.Fatal("a fresh game should ask for the name first")
	}
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !tm.(Model).naming {
		t.Fatal("an empty name was accepted")
	}
	for _, k := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("Zé!q")}, {Type: tea.KeySpace}, {Type: tea.KeyRunes, Runes: []rune("Xx")}, {Type: tea.KeyBackspace}, {Type: tea.KeyEnter}} {
		tm, _ = tm.Update(k)
	}
	m := tm.(Model)
	if m.naming || !m.choosing || m.g.Hero.Name != "Zéq X" {
		t.Fatalf("name %q naming %v choosing %v", m.g.Hero.Name, m.naming, m.choosing)
	}
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m = tm.(Model); m.g.Hero.Class != game.Mage || m.g.Hero.Name != "Zéq X" {
		t.Fatalf("class %v name %q", m.g.Hero.Class, m.g.Hero.Name)
	}
}

func TestOldSaveWithoutNameAsksOnlyTheName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	g := game.New(1, game.Rogue)
	var tm tea.Model = NewWithSave(g, path, 0, false)
	if m := tm.(Model); !m.naming || m.choosing {
		t.Fatal("an unnamed hero should be asked for a name, not a class")
	}
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Ana")})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got, _, err := game.Load(path)
	if m := tm.(Model); m.naming || m.choosing || err != nil || got.Hero.Name != "Ana" || got.Hero.Class != game.Rogue {
		t.Fatalf("naming %v choosing %v err %v", m.naming, m.choosing, err)
	}
	if NewWithSave(got, path, 0, false).naming {
		t.Fatal("a named hero was asked again")
	}
}

func TestPrestigeAsksThenChoosesTheClass(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.Name, g.Hero.Level, g.Dungeon, g.Hero.FreePoints = "Ana", 50, 1, 0
	var tm tea.Model = NewWithSave(g, "", 0, false)
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m := tm.(Model)
	at := slices.IndexFunc(m.townRows(), func(r prepRow) bool { return r.section == lang.T("prep.section.prestige") })
	if at < 0 {
		t.Fatal("no prestige row with a dungeon cleared")
	}
	m.cursor = at
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m = tm.(Model); m.confirmDo == nil {
		t.Fatal("prestige did not ask first")
	}
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m = tm.(Model); m.choosing || m.g.Prestiges != 0 {
		t.Fatal("esc on the class screen should cancel the prestige")
	}
	m.cursor = at
	tm, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyDown})
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	gain := int(game.NumTraits) * game.PrestigePerTier
	if m = tm.(Model); m.choosing || m.g.Prestiges != 1 || m.g.Hero.Class != game.Mage || m.g.Hero.LegacyPoints != gain {
		t.Fatalf("prestiges %d class %v legacy %d", m.g.Prestiges, m.g.Hero.Class, m.g.Hero.LegacyPoints)
	}
	if m.alloc == nil || m.alloc.free() != game.CreationPoints+gain {
		t.Fatal("the new hero did not get its points to spend")
	}
}

func TestGuildOpensTheHeroAndEscComesBack(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.Name, g.Hero.FreePoints = "Ana", 0
	m := New(g)
	m.w, m.h = 100, 30
	if !m.guild || !strings.Contains(m.View(), "Ana") || !strings.Contains(m.View(), lang.T("guild.log.title")) {
		t.Fatal("the game does not open on the guild with its heroes and log")
	}
	m = press(m, "enter")
	if m.guild || m.tab != tabDungeon || m.g != g {
		t.Fatalf("enter did not open the hero: guild %v tab %d", m.guild, m.tab)
	}
	m = press(m, "esc")
	if !m.guild || m.tab != tabGuild || m.cursor != 0 {
		t.Fatalf("esc did not go back to the guild: guild %v tab %d", m.guild, m.tab)
	}
}

func TestHireARecruitAndMakeAHero(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.FreePoints, g.Guild.Gold = 0, 10000
	m := New(g)
	m.w, m.h = 100, 30
	m = press(m, "5")
	r := g.Guild.Recruits[0]
	m = press(m, "enter")
	if m.alloc == nil || m.alloc.name != r.Name {
		t.Fatal("picking a recruit did not ask for the points")
	}
	for range game.CreationPoints {
		m = press(m, "right")
	}
	m.cursor = len(m.rows()) - 1
	m = press(m, "enter")
	gd := g.Guild
	if len(gd.Heroes) != 2 || gd.Heroes[1].Hero.Name != r.Name || gd.Heroes[1].Hero.Points[game.Str] != game.CreationPoints || !m.guild || m.cursor != 1 {
		t.Fatalf("recruit not hired: %d heroes", len(gd.Heroes))
	}

	m = press(m, "5")
	m.cursor = len(m.rows()) - 2
	m = press(m, "enter")
	if !m.naming {
		t.Fatal("making a hero did not ask for a name")
	}
	for _, k := range []string{"Z", "e", "d", "enter", "down", "enter"} {
		m = press(m, k)
	}
	if m.alloc == nil || m.alloc.name != "Zed" || m.alloc.class != game.Mage {
		t.Fatalf("draft %+v", m.alloc)
	}
	m.cursor = int(game.Int)
	for range game.CreationPoints {
		m = press(m, "right")
	}
	m.cursor = len(m.rows()) - 1
	m = press(m, "enter")
	if len(gd.Heroes) != 3 || gd.Heroes[2].Hero.Name != "Zed" || gd.Heroes[2].Hero.Class != game.Mage {
		t.Fatalf("hero not made: %d heroes", len(gd.Heroes))
	}
	m = press(m, "5")
	if !strings.Contains(m.View(), lang.T("recruit.no_bed", gd.Beds())) && m.hireBlock() == "" {
		t.Fatal("a full guild still lets you hire")
	}
}

func TestShopPicksTheHeroWhoGetsTheItem(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.FreePoints, g.Guild.Gold = 0, 1<<30
	shield := &game.Item{ID: 7, Slot: game.Shield, Base: 3}
	g.Guild.Shop = []*game.Item{shield}
	m := New(g)
	m.w, m.h = 100, 30
	m = press(m, "2")
	m = press(m, "enter")
	if m.pick == nil || m.pick.item != shield {
		t.Fatal("buying did not open the hero picker")
	}
	m = press(m, "enter")
	if m.pick != nil || g.Hero.Equip[game.Shield] != shield || len(g.Guild.Shop) != 0 {
		t.Fatal("the picked hero did not get the item")
	}
}

func TestShopWithoutGoldNeverOpensThePicker(t *testing.T) {
	g := game.New(1, game.Warrior)
	g.Hero.FreePoints, g.Guild.Gold = 0, 0
	g.Guild.Shop = []*game.Item{{ID: 7, Slot: game.Shield, Base: 3}}
	m := New(g)
	m.w, m.h = 100, 30
	m = press(m, "2")
	m = press(m, "enter")
	if m.pick != nil || m.noticeOK || m.notice == "" {
		t.Fatal("the picker opened without gold to pay")
	}
}

func TestGuildCursorMovesAcrossTheHeroGrid(t *testing.T) {
	g := game.New(1, game.Warrior)
	gd := g.Guild
	gd.Buildings[game.Lodging] = 5
	for range 3 {
		gd.Gold = 1e6
		var pts [game.NumTraits]int
		pts[0] = game.NewHero(game.Rogue).FreePoints
		if _, err := gd.Hire(-1, "Corvo", game.Rogue, pts); err != nil {
			t.Fatal(err)
		}
	}
	m := New(g)
	m.w, m.h = 2*heroCardMinW+heroCardGap, 30
	for _, step := range []struct {
		key  string
		want int
	}{{"right", 1}, {"down", 3}, {"left", 2}, {"up", 0}, {"up", 0}, {"down", 2}, {"down", 3}} {
		m.prepKey(step.key)
		if m.cursor != step.want {
			t.Fatalf("%s: cursor %d, want %d", step.key, m.cursor, step.want)
		}
	}
}

func TestChestDaggerAsksWhichHand(t *testing.T) {
	g := game.New(1, game.Rogue)
	g.Hero.FreePoints = 0
	w := game.New(2, game.Warrior)
	w.Guild, w.Hero.FreePoints = g.Guild, 0
	g.Guild.Heroes = append(g.Guild.Heroes, w)
	main, off, add := &game.Item{Slot: game.Weapon, Kind: game.Dagger, Base: 10}, &game.Item{Slot: game.Weapon, Kind: game.Dagger, Base: 6}, &game.Item{Slot: game.Weapon, Kind: game.Dagger, Base: 5}
	g.Hero.Equip[game.Weapon], g.Hero.Equip[game.Shield] = main, off
	g.Guild.Stash = []*game.Item{add}
	m := New(g)
	m.w, m.h = 100, 30
	m.tab = tabChest
	m.cursor = len(m.filterRows(""))
	m.prepKey("enter")
	if rows := m.rows(); m.pick == nil || len(rows) != 3 {
		t.Fatalf("the rogue should get a row per hand and the warrior one: %d rows", len(rows))
	}
	m.cursor = 1
	m.prepKey("enter")
	if g.Hero.Equip[game.Weapon] != main || g.Hero.Equip[game.Shield] != add || len(g.Guild.Stash) != 1 || g.Guild.Stash[0] != off {
		t.Fatalf("the dagger did not go to the off-hand: stash %v", g.Guild.Stash)
	}
}

func TestChestFiltersHideItems(t *testing.T) {
	g := game.New(1, game.Warrior)
	crit := &game.Item{Slot: game.Boots, Base: 2, Rarity: game.Rare, Effects: []game.ItemEffect{{Kind: game.Crit, Value: 5}}}
	g.Guild.Stash = []*game.Item{{Slot: game.Weapon, Kind: game.Blade, Base: 5}, {Slot: game.Weapon, Kind: game.Staff, Base: 5}, crit}
	m := New(g)
	m.w, m.h = 100, 30
	m.tab = tabChest
	items := func() int { return len(m.rows()) - len(m.filterRows("")) }
	if items() != 3 {
		t.Fatalf("no filter should show all 3 items, got %d", items())
	}
	m.chestSift.class = int(game.Warrior) + 1
	if items() != 2 {
		t.Fatalf("the warrior filter should hide the staff, got %d", items())
	}
	m.chestSift.class, m.chestSift.effect = 0, int(game.Crit)+1
	if items() != 1 {
		t.Fatalf("the crit filter should keep only the boots, got %d", items())
	}
	m.chestSift.effect = 0
	m.cursor = 0
	m.prepKey("enter")
	if m.chestSift.slot != int(game.Weapon)+1 || items() != 2 {
		t.Fatalf("enter on Type should show weapons only, got slot %d and %d items", m.chestSift.slot, items())
	}
}

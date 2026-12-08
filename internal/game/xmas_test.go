package game

import (
	"testing"
	"time"
)

func TestChristmasSeason(t *testing.T) {
	skipWithoutXmas(t)
	at := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC).UnixMilli() }
	for _, c := range []struct {
		ms   int64
		want bool
	}{
		{0, false},
		{at(2026, 12, 7), false},
		{at(2026, 12, 8), true},
		{at(2026, 12, 31), true},
		{at(2027, 1, 6), true},
		{at(2027, 1, 7), false},
		{at(2026, 7, 1), false},
	} {
		if got := Christmas(c.ms); got != c.want {
			t.Errorf("Christmas(%v) = %v, want %v", time.UnixMilli(c.ms).UTC(), got, c.want)
		}
	}
}

func TestChristmasGreetsOncePerSeason(t *testing.T) {
	skipWithoutXmas(t)
	gd := New(12345678, 0).Guild
	gd.Clock = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC).UnixMilli()
	n := len(gd.Log)
	gd.Advance(10 * GuildTickMs)
	gd.Clock = time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC).UnixMilli()
	gd.Advance(10 * GuildTickMs)
	if got := len(gd.Log) - n; got != 1 {
		t.Fatalf("greetings in one season = %d, want 1", got)
	}
	gd.Clock = time.Date(2027, 12, 21, 0, 0, 0, 0, time.UTC).UnixMilli()
	gd.Advance(GuildTickMs)
	if got := len(gd.Log) - n; got != 2 {
		t.Fatalf("greetings after two seasons = %d, want 2", got)
	}
}

func skipWithoutXmas(t *testing.T) {
	if !XmasOn {
		t.Skip("Christmas event is off")
	}
}

func xmasGuild(seed uint64) *Game {
	g := New(seed, Warrior)
	g.Guild.Clock = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC).UnixMilli()
	g.Auto = true
	return g
}

func ornaments(g *Game) int {
	n := g.Guild.Ornaments
	if g.Exp != nil {
		n += g.Exp.Ornaments
	}
	return n
}

func TestChristmasGiftsAreFoundAndChunkingHolds(t *testing.T) {
	skipWithoutXmas(t)
	a, b := xmasGuild(31415926), xmasGuild(31415926)
	a.Guild.Advance(3600000)
	for range 72000 {
		b.Guild.Advance(50)
	}
	if ornaments(a) == 0 {
		t.Fatal("no ornaments found in an hour of Christmas")
	}
	if a.Hero.Pos != b.Hero.Pos || a.Hero.XP != b.Hero.XP || ornaments(a) != ornaments(b) || a.Guild.Gold != b.Guild.Gold {
		t.Fatalf("chunking diverged: ornaments %d vs %d", ornaments(a), ornaments(b))
	}
}

func TestNoGiftsOutsideChristmas(t *testing.T) {
	skipWithoutXmas(t)
	g := xmasGuild(27182818)
	g.Guild.Clock = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	g.Guild.Advance(3600000)
	if ornaments(g) != 0 {
		t.Fatalf("ornaments outside Christmas: %d", ornaments(g))
	}
}

func TestBuyXmasTradesOrnaments(t *testing.T) {
	skipWithoutXmas(t)
	g := xmasGuild(16180339)
	g.Auto = false
	gd := g.Guild
	gd.Ornaments = XmasShop[0].Price + 1
	it := gd.XmasItem(0)
	if !g.BuyXmas(0, it) || gd.Ornaments != 1 || g.Hero.Equip[Helmet] != it || it.Rarity != Epic {
		t.Fatalf("buy failed: ornaments %d, helmet %v", gd.Ornaments, g.Hero.Equip[Helmet])
	}
	if g.BuyXmas(1, gd.XmasItem(1)) {
		t.Fatal("bought without enough ornaments")
	}
	gd.Ornaments = 100
	gd.Clock = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	if g.BuyXmas(1, gd.XmasItem(1)) {
		t.Fatal("bought outside Christmas")
	}
}

func departXmas(seed uint64, c Class) *Game {
	g := New(seed, c)
	g.Guild.Clock = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC).UnixMilli()
	g.Depart()
	return g
}

func TestSnowmenAndKrampusSpawn(t *testing.T) {
	skipWithoutXmas(t)
	g := departXmas(14142135, Warrior)
	mons, snow, bosses, krampus := 0, 0, 0, 0
	for range 300 {
		g.enterLevel(10)
		for _, m := range g.Exp.Level.Mons {
			switch {
			case m.Boss:
				bosses++
				if m.Xmas {
					krampus++
					if m.Info().Glyph != 'K' {
						t.Fatalf("Krampus glyph %c", m.Info().Glyph)
					}
				}
			default:
				mons++
				if m.Xmas {
					snow++
				}
			}
		}
	}
	if f := float64(snow) / float64(mons); f < 0.2 || f > 0.3 {
		t.Fatalf("snowmen %.2f of the monsters", f)
	}
	if f := float64(krampus) / float64(bosses); f < 0.4 || f > 0.6 {
		t.Fatalf("Krampus %.2f of the bosses", f)
	}
}

func TestKrampusDropsCandyCaneForTheClass(t *testing.T) {
	skipWithoutXmas(t)
	for c := range NumClasses {
		g := departXmas(17320508, c)
		var cane *Item
		for range 200 {
			g.Exp.Level.Items = nil
			g.killKrampus(&Monster{Boss: true, Xmas: true}, &round{})
			for _, f := range g.Exp.Level.Items {
				if f.Item != nil && f.Item.Unique == CandyCane {
					cane = f.Item
				}
			}
			if cane != nil {
				break
			}
		}
		if cane == nil || !c.CanUse(cane) || cane.Rarity != Legendary {
			t.Fatalf("class %d: cane %+v", c, cane)
		}
		if g.Exp.Ornaments < KrampusOrnamentsMin {
			t.Fatalf("class %d: ornaments %d", c, g.Exp.Ornaments)
		}
	}
}

func TestCandyCaneWipesTheFloorButTheBoss(t *testing.T) {
	skipWithoutXmas(t)
	g := departXmas(22360679, Warrior)
	g.Hero.Equip[Weapon] = newCandyCane(g.Exp.RNG, 10, Warrior)
	l := g.Exp.Level
	boss := &Monster{Boss: true, HP: 100, MaxHP: 100}
	l.Mons = append(l.Mons, boss)
	for range 5000 {
		if g.caneWipe(&round{}) {
			if len(l.Mons) != 1 || l.Mons[0] != boss {
				t.Fatalf("left %d monsters", len(l.Mons))
			}
			return
		}
	}
	t.Fatal("the Candy Cane never struck")
}

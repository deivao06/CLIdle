package game

import (
	"slices"
	"time"

	"clidle/internal/lang"
)

// Christmas tells whether the Christmas event is on at the real time ms (Unix ms, UTC); zero is never.
func Christmas(ms int64) bool {
	if !XmasOn || ms == 0 {
		return false
	}
	t := time.UnixMilli(ms).UTC()
	md := int(t.Month())*100 + t.Day()
	return md >= XmasStart || md <= XmasEnd
}

// Christmas tells whether the event is on at the guild's clock.
func (gd *Guild) Christmas() bool { return Christmas(gd.Clock) }

// greetXmas wishes the guild a merry Christmas in the log once each season.
func (gd *Guild) greetXmas() {
	if !gd.Christmas() {
		return
	}
	t := time.UnixMilli(gd.Clock).UTC()
	season := t.Year()
	if t.Month() == time.January {
		season--
	}
	if gd.Xmas == season {
		return
	}
	gd.Xmas = season
	gd.Log = append(gd.Log, LogEntry{Text: lang.T("xmas.greet"), Kind: LogLegendary, At: gd.Clock})
	if n := len(gd.Log) - GuildLogSize; n > 0 {
		gd.Log = gd.Log[n:]
	}
}

// placeGift sometimes leaves a gift in a room other than the start one during the event.
func (g *Game) placeGift(startRoom int) {
	e := g.Exp
	l := e.Level
	if g.Guild == nil || !g.Guild.Christmas() || len(l.Rooms) < 2 || !e.RNG.Chance(GiftChance) {
		return
	}
	room := e.RNG.Intn(len(l.Rooms) - 1)
	if room >= startRoom {
		room++
	}
	l.Items = append(l.Items, &FloorItem{Pos: l.RandomFloor(e.RNG, room), Gift: true})
}

// openGift gives the ornaments and the gift's content; an item is returned to be picked up like any other.
func (g *Game) openGift(add func(LogKind, string, ...any)) *Item {
	e := g.Exp
	h := g.Hero
	n := e.RNG.Range(GiftOrnamentsMin, GiftOrnamentsMax)
	e.Ornaments += n
	roll := e.RNG.Float()
	switch {
	case roll < GiftGoldChance:
		gold := boosted(max(1, goldOf(GoldPerPile(e.Level.Depth)*GiftGoldMult)), h.Effect(GoldFind))
		e.Gold = addGold(e.Gold, gold)
		add(LogLegendary, "log.gift_gold", n, Num(gold))
	case roll < GiftGoldChance+GiftPotionChance:
		h.Potions++
		add(LogLegendary, "log.gift_potion", n)
	default:
		it := newItemOf(e.RNG, e.Level.Depth, max(Magic, rollRarity(e.RNG, Legendary, 0)))
		add(LogLegendary, "log.gift_item", n, it.Title())
		if it.Rarity >= Rare {
			g.note(it.Rarity.LogKind(), lang.T("guild.log.gift", it.Title(), it.Rarity.Name()))
		}
		return it
	}
	return nil
}

// XmasItem is the Christmas shop's i-th item as it would be bought now.
func (gd *Guild) XmasItem(i int) *Item {
	x := XmasShop[i]
	d := gd.ShopLevel()
	return &Item{Slot: x.Slot, Kind: x.Kind, Rarity: Epic, Name: x.Name, Base: ItemRoll(x.Slot, x.Kind, d, Epic, 0.5),
		Floor: d, Effects: slices.Clone(x.Effects)}
}

// BuyXmas trades ornaments for it, the Christmas shop's i-th item from XmasItem, which g equips at once.
func (g *Game) BuyXmas(i int, it *Item) bool {
	gd := g.Guild
	price := XmasShop[i].Price
	if !gd.Christmas() || g.Refuse(it) != nil || gd.Ornaments < price {
		return false
	}
	gd.Ornaments -= price
	it.ID = gd.RNG.Uint64()
	g.equipBought(it)
	return true
}

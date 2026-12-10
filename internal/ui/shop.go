package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"clidle/internal/game"
	"clidle/internal/lang"

	"github.com/charmbracelet/lipgloss"
)

// priceRowW keeps prices near the item names on wide terminals.
const (
	priceRowW  = 72
	priceNameW = 26
)

// pickDraft is the hero picker: what is being handed out, its price and what giving it to a hero does.
type pickDraft struct {
	item   *game.Item
	potion bool
	price  int
	give   func(h *game.Game)
	hand   func(h *game.Game, s game.Slot)
}

// say shows a short message in the footer; ok tells good news from a refusal.
func (m *Model) say(text string, ok bool) {
	m.notice, m.noticeOK, m.noticeAt = text, ok, time.Now()
}

func (m *Model) needGold(price int) {
	m.say(lang.T("pick.need_gold", game.Num(price), game.Num(m.g.Guild.Gold)), false)
}

func (m Model) shopRows() []prepRow {
	gd := m.g.Guild
	left := max(1, int((game.ShopRefreshMs-gd.ShopMs+59999)/60000))
	sec := lang.T("shop.section", gd.ShopLevel(), left)
	var rows []prepRow
	for _, it := range gd.Shop {
		price := game.ShopPrice(it)
		rows = append(rows, prepRow{section: sec, card: priceCard(string(it.Slot.Glyph())+" "+it.Title(), it.StatLabel(), m.priced(itemStyle(it), price), goldText(price), m.goldFor(price)),
			act: func(m *Model) {
				m.pickFor(it, false, price, func(h *game.Game) { h.BuyShop(slices.Index(gd.Shop, it)) })
				if m.pick != nil {
					m.pick.hand = func(h *game.Game, s game.Slot) { h.BuyShopIn(slices.Index(gd.Shop, it), s) }
				}
			}, desc: lang.T("shop.item.desc", it.Rarity.Name())})
	}
	if len(gd.Shop) == 0 {
		rows = append(rows, prepRow{section: sec, text: lang.T("shop.sold_out"), style: sMuted})
	}
	cost := gd.RestockPrice()
	restock := prepRow{section: sec, card: priceCard(lang.T("shop.restock"), "", m.buyable(cost), goldText(cost), m.goldFor(cost)),
		desc: lang.T("shop.restock.desc", game.RestockPct, left)}
	if cost > gd.Gold {
		restock.act = func(m *Model) { m.needGold(cost) }
	} else {
		restock.confirm = lang.T("confirm.restock", game.Num(cost))
		restock.do = func(m *Model) {
			if gd.Restock() {
				m.cursor = len(gd.Shop)
				m.say(lang.T("shop.restocked", len(gd.Shop), game.Num(cost)), true)
			}
		}
	}
	rows = append(rows, restock)

	rows = append(rows, m.xmasRows()...)

	potions := lang.T("shop.section.potions")
	price := m.g.PotionCost()
	rows = append(rows, prepRow{section: potions, card: priceCard(lang.T("shop.potion"), "", m.buyable(price), goldText(price), m.goldFor(price)),
		act: func(m *Model) { m.pickFor(nil, true, price, (*game.Game).BuyPotion) }, desc: lang.T("shop.potion.desc", game.MaxPotions)})

	bag := lang.T("shop.section.bag")
	if size, cost, ok := gd.NextBag(); ok {
		rows = append(rows, prepRow{section: bag, card: priceCard(lang.T("shop.bag", size-game.BagSlotsPerLevel, size), "", m.buyable(cost), goldText(cost), m.goldFor(cost)),
			act: func(m *Model) {
				if !gd.UpgradeBag() {
					m.needGold(cost)
					return
				}
				m.say(lang.T("shop.bag_done", gd.BagCap(), game.Num(cost)), true)
			}, desc: lang.T("shop.bag.desc")})
	} else {
		rows = append(rows, prepRow{section: bag, text: lang.T("shop.bag_max", size-game.BagSlotsPerLevel), style: sMuted, desc: lang.T("shop.bag.desc")})
	}
	return rows
}

// chestOrder is the chest as the tab shows it: by slot, then the deepest and strongest items first.
func chestOrder(stash []*game.Item) []*game.Item {
	items := slices.Clone(stash)
	slices.SortStableFunc(items, func(a, b *game.Item) int {
		return cmp.Or(cmp.Compare(a.Slot, b.Slot), cmp.Compare(b.Floor, a.Floor), cmp.Compare(b.Bonus(), a.Bonus()))
	})
	return items
}

// chestFilter is what the chest tab shows; zero shows everything. Slot, effect and class count from 1.
type chestFilter struct {
	slot, effect, class int
	rarity              game.Rarity
}

func (f chestFilter) keeps(it *game.Item) bool {
	return (f.slot == 0 || it.Slot == game.Slot(f.slot-1)) && (f.effect == 0 || it.EffectValue(game.Effect(f.effect-1)) > 0) &&
		it.Rarity >= f.rarity && (f.class == 0 || game.Class(f.class-1).CanUse(it))
}

var slotKeys = [game.NumSlots]string{"weapon", "armor", "boots", "helmet", "shield"}

// filterRows are the chest filters; changing one goes back to the first page.
func (m Model) filterRows(sec string) []prepRow {
	f := m.chestSift
	all := lang.T("chest.filter.all")
	turn := func(v *int, n int) func(int) {
		return func(d int) { *v, *m.chestPage = (*v+d+n+1)%(n+1), 0 }
	}
	name := func(v int, label func(int) string) string {
		if v == 0 {
			return all
		}
		return label(v - 1)
	}
	return []prepRow{
		cfgRow(sec, "chest.filter.slot", name(f.slot, func(i int) string { return lang.T("slot." + slotKeys[i]) }), turn(&f.slot, int(game.NumSlots))),
		cfgRow(sec, "chest.filter.effect", name(f.effect, func(i int) string { return lang.T("effect.name." + effectKeys[i]) }), turn(&f.effect, int(game.NumEffects))),
		cfgRow(sec, "chest.filter.rarity", lang.T("prep.min_rarity_value", f.rarity.Name()), func(d int) {
			f.rarity, *m.chestPage = (f.rarity+game.Rarity(d)+game.NumRarities)%game.NumRarities, 0
		}),
		cfgRow(sec, "chest.filter.class", name(f.class, func(i int) string { return game.Class(i).Name() }), turn(&f.class, int(game.NumClasses))),
	}
}

func (m Model) chestRows() []prepRow {
	gd := m.g.Guild
	chest := lang.T("prep.section.chest", len(gd.Stash))
	if len(gd.Stash) == 0 {
		return []prepRow{{section: chest, text: lang.T("chest.empty"), style: sMuted, desc: lang.T("chest.empty.desc")}}
	}
	rows := m.filterRows(chest)
	var items []*game.Item
	for _, it := range chestOrder(gd.Stash) {
		if m.chestSift.keeps(it) {
			items = append(items, it)
		}
	}
	if e := m.chestSift.effect; e > 0 {
		slices.SortStableFunc(items, func(a, b *game.Item) int {
			return cmp.Compare(b.EffectValue(game.Effect(e-1)), a.EffectValue(game.Effect(e-1)))
		})
	}
	if len(items) == 0 {
		return append(rows, prepRow{section: chest, text: lang.T("chest.filter.none"), style: sMuted, desc: lang.T("chest.filter.none.desc")})
	}
	pages := max(1, (len(items)+chestPageSize-1)/chestPageSize)
	page := clamp(*m.chestPage, 0, pages-1)
	*m.chestPage = page
	if pages > 1 {
		row := cfgRow(chest, "prep.chest_page", fmt.Sprintf("%d/%d", page+1, pages), func(d int) {
			*m.chestPage = (page + d + pages) % pages
		})
		row.desc = lang.T("prep.chest_page.desc", chestPageSize)
		rows = append(rows, row)
	}
	first := page * chestPageSize
	for _, it := range items[first:min(len(items), first+chestPageSize)] {
		sells := game.Num(it.SellPrice())
		row := prepRow{section: chest, card: priceCard(string(it.Slot.Glyph())+" "+it.Title(), it.StatLabel(), itemStyle(it), lang.T("chest.sells", sells), sGold.Faint(true)),
			act: func(m *Model) {
				m.pickFor(it, false, 0, func(h *game.Game) { h.EquipStash(slices.Index(gd.Stash, it)) })
				if m.pick != nil {
					m.pick.hand = func(h *game.Game, s game.Slot) { h.EquipStashIn(slices.Index(gd.Stash, it), s) }
				}
			},
			sell:    func() { gd.SellStash(slices.Index(gd.Stash, it)) },
			sellMsg: lang.T("chest.sold", it.Title(), sells),
			desc:    lang.T("chest.item.desc", it.Rarity.Name(), sells)}
		if it.Rarity == game.Legendary {
			row.sellAsk = lang.T("confirm.sell_legendary", it.Title(), sells)
		}
		rows = append(rows, row)
	}
	return rows
}

// priceCard is a row with its price on the right: one line when name and stat fit, else the stat goes below.
func priceCard(name, stat string, st lipgloss.Style, gold string, goldSt lipgloss.Style) func(w int) []string {
	return func(w int) []string {
		w = min(w, priceRowW)
		gold := goldSt.Render(gold)
		line := name
		if stat != "" {
			line = fmt.Sprintf("%-*s  %s", priceNameW, name, stat)
		}
		if lipgloss.Width(line)+2+lipgloss.Width(gold) <= w || stat == "" {
			return []string{ends(st.Render(ellipsis(line, w-2-lipgloss.Width(gold))), gold, w)}
		}
		return []string{ends(st.Render(ellipsis(name, w-2-lipgloss.Width(gold))), gold, w), "  " + st.Render(ellipsis(stat, w-2))}
	}
}

// pickFor opens the hero picker for an item (nil for a potion), unless the guild cannot pay for it.
func (m *Model) pickFor(it *game.Item, potion bool, price int, give func(h *game.Game)) {
	if price > m.g.Guild.Gold {
		m.needGold(price)
		return
	}
	m.pick, m.pickBack = &pickDraft{item: it, potion: potion, price: price, give: give}, m.cursor
	m.cursor = m.bestPick()
}

// bestPick is the row the picker starts on: the hero (and hand) the item helps most, or the one with the fewest potions.
func (m Model) bestPick() int {
	best, score := 0, 0
	found := false
	for i, r := range m.pickTargets() {
		if m.refuse(r.h) != "" {
			continue
		}
		s := -r.h.Hero.Potions
		if m.pick.item != nil {
			s = slotDiff(r.h.Hero, m.pick.item, r.slot)
		}
		if !found || s > score {
			best, score, found = i, s, true
		}
	}
	return best
}

// pickTarget is a row of the picker: a hero, and the hand when the item fits both.
type pickTarget struct {
	h    *game.Game
	slot game.Slot
}

func (m Model) pickTargets() []pickTarget {
	var out []pickTarget
	for _, h := range m.g.Guild.Heroes {
		if p := m.pick; p.item != nil && p.hand != nil && h.Hero.TwoHands(p.item) && m.refuse(h) == "" {
			out = append(out, pickTarget{h, game.Weapon}, pickTarget{h, game.Shield})
			continue
		}
		slot := game.Auto
		if m.pick.item != nil {
			slot = m.pick.item.Slot
		}
		out = append(out, pickTarget{h, slot})
	}
	return out
}

// slotDiff is statDiff for the slot s: a dagger in the off-hand counts half.
func slotDiff(h *game.Hero, it *game.Item, s game.Slot) int {
	if s == game.Shield && it.Slot == game.Weapon {
		if cur := h.Equip[s]; cur != nil {
			return it.Bonus()/2 - cur.Bonus()/2
		}
		return it.Bonus() / 2
	}
	return statDiff(h, it)
}

// statDiff is how much the item raises its stat over what the hero has in that slot.
func statDiff(h *game.Hero, it *game.Item) int {
	if cur := h.Equip[it.Slot]; cur != nil && cur.StatName() == it.StatName() {
		return it.Bonus() - cur.Bonus()
	}
	return it.Bonus()
}

// refuse says why the hero cannot take what the picker hands out, or "".
func (m Model) refuse(h *game.Game) string {
	p := m.pick
	switch {
	case !h.InTown():
		return lang.T("pick.away")
	case p.item != nil && !h.Hero.Class.CanUse(p.item):
		return lang.T("pick.other_class")
	case p.potion && h.Hero.Potions >= game.MaxPotions:
		return lang.T("pick.full")
	}
	return ""
}

// pickHead is the line under the keys: what is being handed out and its price.
func (m Model) pickHead() string {
	p := m.pick
	if p.item == nil {
		return sPotion.Render(lang.T("shop.potion")) + "  " + sGold.Render(goldText(p.price))
	}
	head := itemStyle(p.item).Render(string(p.item.Slot.Glyph())+" "+p.item.Title()) + "  " + sStats.Render(p.item.StatLabel())
	if p.price > 0 {
		head += "  " + sGold.Render(goldText(p.price))
	}
	return head
}

func (m Model) pickRows() []prepRow {
	sec := lang.T("pick.who")
	var rows []prepRow
	for j, r := range m.pickTargets() {
		h, i := r.h, slices.Index(m.g.Guild.Heroes, r.h)
		why := m.refuse(h)
		open := j == m.cursor
		card := func(w int) []string { return m.pickCard(h, i, r.slot, why, open, w) }
		row := prepRow{section: sec, card: card, desc: lang.T("pick.desc")}
		switch {
		case why == "" && m.pick.item != nil && m.pick.hand != nil && h.Hero.TwoHands(m.pick.item):
			row.act = func(m *Model) { m.giveTo(h, func(h *game.Game) { m.pick.hand(h, r.slot) }) }
		case why == "":
			row.act = func(m *Model) { m.giveTo(h, m.pick.give) }
		default:
			row.act = func(m *Model) { m.say(lang.T("pick.cannot", h.Hero.Name, why), false) }
		}
		rows = append(rows, row)
	}
	return rows
}

// pickCard is a hero in the picker: who, then what they have now in the item's place.
// The selected hero opens to show all their gear, with the piece that comes off marked and the effects it changes.
func (m Model) pickCard(h *game.Game, i int, slot game.Slot, why string, open bool, w int) []string {
	hero, p := h.Hero, m.pick
	name, at, right := sTitle.Render(hero.Name), heroStyle(i).Render("@"), ""
	if why != "" {
		name, at, right = sMuted.Render(hero.Name), sMuted.Render("@"), sMuted.Render(why)
	}
	now := lang.T("pick.potions", hero.Potions, game.MaxPotions)
	if p.item != nil {
		now = lang.T("pick.empty_slot")
		if cur := hero.Equip[slot]; cur != nil {
			now = lang.T("pick.now", cur.Title(), game.SlotLabel(slot, cur))
		}
		if why == "" {
			right = diffLabel(slotDiff(hero, p.item, slot), p.item.StatName())
		}
	}
	who := at + " " + name + "  " + sMuted.Render(hero.Class.Name()+" "+lang.T("guild.level", hero.Level))
	if p.item != nil && p.hand != nil && why == "" && hero.TwoHands(p.item) {
		who += "  " + sStats.Render(lang.T(map[game.Slot]string{game.Weapon: "pick.main_hand", game.Shield: "pick.off_hand"}[slot]))
	}
	w = min(w, heroCardMaxW)
	lines := []string{ends(who, right, w)}
	if p.item == nil || !open {
		st := sMuted
		if cur := hero.Equip[max(slot, 0)]; p.item != nil && cur != nil {
			st = itemStyle(cur)
		}
		return append(lines, "    "+st.Render(ellipsis(now, w-4)))
	}
	for s, cur := range hero.Equip {
		mark, st, text := "  ", sMuted, lang.T("pick.empty_slot")
		if cur != nil {
			st, text = itemStyle(cur), cur.Title()+"  "+game.SlotLabel(game.Slot(s), cur)
		}
		if game.Slot(s) == slot {
			mark = sTitle.Render("→ ")
		}
		for k, l := range strings.Split(st.Width(w-8).Render(text), "\n") {
			lead := "    " + mark + string(game.Slot(s).Glyph()) + " "
			if k > 0 {
				lead = strings.Repeat(" ", 8)
			}
			lines = append(lines, lead+l)
		}
		if game.Slot(s) == slot && why == "" {
			if d := effectDiff(p.item, cur); d != "" {
				lines = append(lines, strings.Repeat(" ", 8)+d)
			}
		}
	}
	return lines
}

// effectDiff is how each effect changes when it replaces cur, or "" when none does.
func effectDiff(it, cur *game.Item) string {
	var out []string
	for k := range game.NumEffects {
		d := it.EffectValue(k)
		if cur != nil {
			d -= cur.EffectValue(k)
		}
		switch f := (game.ItemEffect{Kind: k, Value: max(d, -d)}); {
		case d > 0:
			out = append(out, sHPGood.Render("▲ "+f.Label()))
		case d < 0:
			out = append(out, sWarn.Render("▼ "+f.Label()))
		}
	}
	return strings.Join(out, "  ")
}

func diffLabel(diff int, stat string) string {
	switch {
	case diff > 0:
		return sHPGood.Render(fmt.Sprintf("%s ▲%d", stat, diff))
	case diff < 0:
		return sWarn.Render(fmt.Sprintf("%s ▼%d", stat, -diff))
	}
	return sMuted.Render(lang.T("pick.same", stat))
}

// giveTo hands the picked item or potion to h. An item closes the picker; potions keep it open for more.
func (m *Model) giveTo(h *game.Game, give func(h *game.Game)) {
	p := m.pick
	gold := m.g.Guild.Gold
	before := h.Hero.Equip
	give(h)
	spent := gold - m.g.Guild.Gold
	if p.potion {
		if spent == 0 {
			m.needGold(p.price)
			return
		}
		m.say(lang.T("pick.gave_potion", h.Hero.Name, h.Hero.Potions, game.MaxPotions, game.Num(spent)), true)
		if m.refuse(h) != "" {
			m.cursor = m.bestPick()
		}
		return
	}
	m.pick, m.cursor = nil, m.pickBack
	if !h.Hero.Wears(p.item) {
		m.needGold(p.price)
		return
	}
	msg := lang.T("pick.gave", h.Hero.Name, p.item.Title())
	if spent > 0 {
		msg += lang.T("pick.spent", game.Num(spent))
	}
	if old := left(before, h.Hero.Equip); old != nil {
		msg += lang.T("pick.old_to_chest", old.Title())
	}
	m.say(msg, true)
}

// xmasRows is the Christmas shop, open only during the event: items traded for ornaments.
func (m Model) xmasRows() []prepRow {
	gd := m.g.Guild
	if !gd.Christmas() {
		return nil
	}
	sec := lang.T("shop.section.xmas", gd.Ornaments)
	var rows []prepRow
	for i, x := range game.XmasShop {
		it := gd.XmasItem(i)
		ok := gd.Ornaments >= x.Price
		st, priceSt := itemStyle(it), sGift
		if !ok {
			st, priceSt = st.Faint(true), sGift.Faint(true)
		}
		rows = append(rows, prepRow{section: sec, card: priceCard(string(it.Slot.Glyph())+" "+it.Title(), it.StatLabel(), st, lang.T("shop.ornaments", x.Price), priceSt),
			act: func(m *Model) {
				if gd.Ornaments < x.Price {
					m.say(lang.T("shop.need_ornaments", x.Price, gd.Ornaments), false)
					return
				}
				m.pickFor(it, false, 0, func(h *game.Game) { h.BuyXmas(i, it) })
			}, desc: lang.T("shop.xmas.desc")})
	}
	return rows
}

// left is the item worn in before that is no longer worn in after, if any.
func left(before, after [game.NumSlots]*game.Item) *game.Item {
	for _, it := range before {
		if it != nil && !slices.Contains(after[:], it) {
			return it
		}
	}
	return nil
}

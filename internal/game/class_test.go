package game

import "testing"

func TestWarriorKeepsTodaysCurve(t *testing.T) {
	h := NewHero(Warrior)
	h.Equip[Weapon] = nil
	h.Level = 9
	h.Training[Con], h.Training[Str], h.Training[Dex] = 2, 3, 1
	if h.MaxHP() != 30+8*8+2*5 || h.Atk() != 5+12+3*TrainStr || h.Def() != 1+4 || h.Spd() != 4+9/3+1/5 {
		t.Fatalf("hp %d atk %d def %d spd %d", h.MaxHP(), h.Atk(), h.Def(), h.Spd())
	}
}

func TestMainAttributeGrowsMost(t *testing.T) {
	for c := range NumClasses {
		h := NewHero(c)
		h.Level = 21
		main := c.MainAttr()
		for tr := range NumTraits {
			if tr != main && tr != Con && h.Attr(tr) > h.Attr(main) {
				t.Fatalf("%v: %v grows past %v", c, tr, main)
			}
		}
	}
}

func TestChooseClassOnlyBeforeFirstExpedition(t *testing.T) {
	g := New(1, Warrior)
	g.ChooseClass(Mage)
	if g.Hero.Class != Mage || g.Hero.HP != g.Hero.MaxHP() {
		t.Fatalf("class %v hp %d/%d", g.Hero.Class, g.Hero.HP, g.Hero.MaxHP())
	}
	g.Depart()
	g.ChooseClass(Rogue)
	if g.Hero.Class != Mage {
		t.Fatal("class changed after departing")
	}
}

func TestMageMeleeIgnoresInt(t *testing.T) {
	h := NewHero(Mage)
	h.Equip[Weapon] = nil
	h.Level = 10
	if h.Atk() != HeroBaseAtk+h.Attr(Str) {
		t.Fatalf("mage melee %d uses INT", h.Atk())
	}
}

func TestRogueExploresAtMostTwiceWarriorPace(t *testing.T) {
	w, r := heroAt(Warrior, 17, 1), heroAt(Rogue, 17, 1)
	if r.StepMs()*2 < w.StepMs() {
		t.Fatalf("rogue %dms warrior %dms", r.StepMs(), w.StepMs())
	}
}

func TestHeroStartsWithClassWeapon(t *testing.T) {
	for c := range NumClasses {
		w := NewHero(c).Equip[Weapon]
		if w == nil || !c.CanUse(w) {
			t.Fatalf("%v starts with %v", c, w)
		}
	}
}

func TestWarriorAndClericShareWeapons(t *testing.T) {
	sword, mace := &Item{Slot: Weapon, Kind: Blade}, &Item{Slot: Weapon, Kind: Mace}
	if !Warrior.CanUse(mace) || !Cleric.CanUse(sword) || Mage.CanUse(sword) || Rogue.CanUse(mace) {
		t.Fatal("only warrior and cleric share blades and maces")
	}
}

func TestOffhandAndStaff(t *testing.T) {
	book := &Item{Slot: Shield, Kind: Book, Base: 4}
	dagger := &Item{Slot: Weapon, Kind: Dagger, Base: 6}
	shield := &Item{Slot: Shield, Kind: PlainShield, Base: 5}
	for c, want := range map[Class][3]bool{Warrior: {false, false, true}, Mage: {true, false, false}, Rogue: {false, true, false}, Cleric: {true, false, true}} {
		if got := [3]bool{c.CanUse(book), c.CanUse(dagger), c.CanUse(shield)}; got != want {
			t.Errorf("class %d uses book/dagger/shield %v, want %v", c, got, want)
		}
	}
	if Rogue.DualWields() != true || Warrior.DualWields() || len(ClassGear[Rogue].Offhand) != 0 {
		t.Error("only the rogue wields a dagger in the off-hand")
	}
	m := NewHero(Mage)
	atk, intel, def, spell := m.Atk(), m.Attr(Int), m.Def(), m.SpellAtk()
	m.Equip[Weapon].Base += 10
	m.Equip[Shield] = book
	if m.Atk() != atk || m.Attr(Int) != intel+4 || m.Def() != def || m.SpellAtk() != spell+14 {
		t.Errorf("mage: atk %d→%d int %d→%d def %d→%d spell %d→%d", atk, m.Atk(), intel, m.Attr(Int), def, m.Def(), spell, m.SpellAtk())
	}
	r := NewHero(Rogue)
	atk, def = r.Atk(), r.Def()
	r.Equip[Shield] = &Item{Slot: Weapon, Kind: Dagger, Base: 7}
	if r.Atk() != atk+3 || r.Def() != def {
		t.Errorf("rogue: atk %d→%d def %d→%d", atk, r.Atk(), def, r.Def())
	}
}

func TestRogueDaggerCascade(t *testing.T) {
	dagger := func(base int) *Item { return &Item{Slot: Weapon, Kind: Dagger, Base: base} }
	// main and off are the bonuses already worn (0 = empty); add is the dagger picked up.
	for _, tc := range []struct {
		main, off, add int
		placed         bool
		slot           Slot
		wantMain       int
		wantOff        int
		wantOut        int
	}{
		{6, 0, 10, true, Weapon, 10, 6, 0},
		{6, 0, 4, true, Shield, 6, 4, 0},
		{6, 2, 4, true, Shield, 6, 4, 2},
		{6, 4, 6, true, Shield, 6, 6, 4},
		{6, 5, 8, true, Weapon, 8, 6, 5},
		{6, 7, 8, true, Weapon, 8, 7, 6},
		{6, 5, 3, false, 0, 6, 5, 0},
		{6, 4, 5, false, 0, 6, 4, 0},
	} {
		g := &Game{Hero: NewHero(Rogue)}
		g.Hero.Equip[Weapon] = dagger(tc.main)
		g.Hero.Equip[Shield] = nil
		if tc.off > 0 {
			g.Hero.Equip[Shield] = dagger(tc.off)
		}
		add := dagger(tc.add)
		slot, ok := g.placement(add)
		if ok != tc.placed || ok && slot != tc.slot {
			t.Errorf("dagger %d over %d/%d: placed %v in %v, want %v in %v", tc.add, tc.main, tc.off, ok, slot, tc.placed, tc.slot)
			continue
		}
		if !ok {
			continue
		}
		out := g.wear(add)
		bonus := func(it *Item) int {
			if it == nil {
				return 0
			}
			return it.Bonus()
		}
		if got := bonus(g.Hero.Equip[Weapon]); got != tc.wantMain {
			t.Errorf("dagger %d over %d/%d: main %d, want %d", tc.add, tc.main, tc.off, got, tc.wantMain)
		}
		if got := bonus(g.Hero.Equip[Shield]); got != tc.wantOff {
			t.Errorf("dagger %d over %d/%d: off-hand %d, want %d", tc.add, tc.main, tc.off, got, tc.wantOff)
		}
		if got := bonus(out); got != tc.wantOut {
			t.Errorf("dagger %d over %d/%d: left %d, want %d", tc.add, tc.main, tc.off, got, tc.wantOut)
		}
	}
}

func TestStashDaggerGoesToChosenHand(t *testing.T) {
	dagger := func(base int) *Item { return &Item{Slot: Weapon, Kind: Dagger, Base: base} }
	for _, s := range []Slot{Weapon, Shield} {
		g := New(9, Rogue)
		main, off, add := dagger(10), dagger(6), dagger(5)
		g.Hero.Equip[Weapon], g.Hero.Equip[Shield] = main, off
		g.Guild.Stash = []*Item{add}
		g.EquipStashIn(0, s)
		want := map[Slot][2]*Item{Weapon: {add, off}, Shield: {main, add}}[s]
		old := map[Slot]*Item{Weapon: main, Shield: off}[s]
		if g.Hero.Equip[Weapon] != want[0] || g.Hero.Equip[Shield] != want[1] || len(g.Guild.Stash) != 1 || g.Guild.Stash[0] != old {
			t.Errorf("hand %d: main %v off %v stash %v", s, g.Hero.Equip[Weapon], g.Hero.Equip[Shield], g.Guild.Stash)
		}
	}
	w := New(9, Warrior)
	sword := &Item{Slot: Weapon, Base: 5}
	w.Guild.Stash = []*Item{sword}
	w.EquipStashIn(0, Shield)
	if w.Hero.Equip[Shield] == sword {
		t.Error("a warrior put a sword in the off-hand")
	}
}

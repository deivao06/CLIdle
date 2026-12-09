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
	off := &Item{Slot: Shield, Kind: OffDagger, Base: 3}
	shield := &Item{Slot: Shield, Kind: PlainShield, Base: 5}
	for c, want := range map[Class][3]bool{Warrior: {false, false, true}, Mage: {true, false, false}, Rogue: {false, true, false}, Cleric: {true, false, true}} {
		if got := [3]bool{c.CanUse(book), c.CanUse(off), c.CanUse(shield)}; got != want {
			t.Errorf("class %d uses book/dagger/shield %v, want %v", c, got, want)
		}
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
	r.Equip[Shield] = off
	if r.Atk() != atk+3 || r.Def() != def {
		t.Errorf("rogue: atk %d→%d def %d→%d", atk, r.Atk(), def, r.Def())
	}
	if b, d := ItemBase(Shield, OffDagger, 20, Rare), ItemBase(Weapon, Dagger, 20, Rare); b != d/2 {
		t.Errorf("second dagger base %v, want half of %v", b, d)
	}
}

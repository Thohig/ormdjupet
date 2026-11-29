package main

import (
	"testing"

	"djupet/grund"
)

// bredvidVarandra ställer den andra en ruta öster om den första.
func bredvidVarandra(l *lobby) {
	lugn(l)
	v, w := l.vand.V[0], l.vand.V[1]
	w.X, w.Y = v.X+1, v.Y
}

func TestAttGeEttForemal(t *testing.T) {
	k, l, a, b := provvandring(t)
	var id int
	k.Gor(func() {
		bredvidVarandra(l)
		f := l.vand.nyttForemal("kortsvard")
		id = f.ID
		l.vand.V[0].Ryggsack = []foremal{f}
	})
	takter(k, 1)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.KanGe != "" })
	if s.KanGe == "" {
		t.Fatal("ingen att ge till")
	}
	onska(t, a, k, "ge:"+itoa(id))
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if len(v.Ryggsack) != 0 || len(w.Ryggsack) != 1 || w.Ryggsack[0].Fick != 1 {
		t.Fatalf("efter gåvan: %+v och %+v", v.Ryggsack, w.Ryggsack)
	}
	if w.kort[len(w.kort)-1].Slag != "gavan" || v.kort[len(v.kort)-1].Slag != "gavan" {
		t.Fatal("inget kort för gåvan")
	}
	_, sb := b.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Ryggsack) == 1 })
	if sb.Ryggsack[0].Namn == "" {
		t.Fatal("den andra fick inget föremål")
	}
	if n := gor(k, func() int { return len(l.vand.Gavor) }); n != 1 {
		t.Fatalf("%d gåvor sparade", n)
	}
}

func TestAttGeGuld(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		l.vand.V[0].Guld = 30
	})
	onska(t, a, k, "gg:12")
	takter(k, 1)
	onska(t, a, k, "gg:100") // mer än hen bär: resten
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v.Guld != 0 || w.Guld != 30 {
		t.Fatalf("guldet efter gåvorna: %d och %d", v.Guld, w.Guld)
	}
}

func TestIngenGavaLangtBortEllerTillDenDoda(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var id int
	k.Gor(func() {
		bredvidVarandra(l)
		l.vand.V[1].X += 1 // två rutor bort
		f := l.vand.nyttForemal("kortsvard")
		id = f.ID
		l.vand.V[0].Ryggsack = []foremal{f}
		l.vand.V[0].Guld = 5
	})
	onska(t, a, k, "ge:"+itoa(id))
	takter(k, 1)
	onska(t, a, k, "gg:5")
	takter(k, 1)
	if v := vandrareNr(k, l, 0); len(v.Ryggsack) != 1 || v.Guld != 5 {
		t.Fatal("gåvan gick fram två rutor bort")
	}
	k.Gor(func() {
		l.vand.V[1].X -= 1
		l.vand.V[1].Dod = true
	})
	onska(t, a, k, "ge:"+itoa(id))
	takter(k, 1)
	if v := vandrareNr(k, l, 0); len(v.Ryggsack) != 1 {
		t.Fatal("gåvan gick fram till den döda")
	}
}

func TestAIGerDetSomArBattreForDenAndra(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var o, igen, tillbaka string
	k.Gor(func() {
		bredvidVarandra(l)
		v, w := l.vand.V[0], l.vand.V[1]
		v.Klass, w.Klass = "legoknekt", "magiker"
		v.Personlighet = "nyfiken"
		l.data.AI.personlighet("nyfiken").Ge = 1
		// En läderhuva i ryggsäcken, och Magikern har inget på huvudet.
		v.Ryggsack = []foremal{l.vand.nyttForemal("laderhuva")}
		o = l.vand.aiGe(k, 0, v, l.data)
		igen = l.vand.aiGe(k, 0, v, l.data)
		// Det man har fått ger man inte tillbaka.
		w.Ryggsack = []foremal{{ID: 99, Typ: "kortsvard", Fick: 1}}
		w.Klass, v.Klass = "legoknekt", "legoknekt"
		w.Personlighet = "nyfiken"
		tillbaka = l.vand.aiGe(k, 1, w, l.data)
	})
	if o == "" {
		t.Fatal("AI:n gav inte läderhuvan till Magikern")
	}
	if igen != "" {
		t.Fatalf("AI:n prövade samma föremål två gånger: %q", igen)
	}
	if tillbaka != "" {
		t.Fatalf("AI:n gav tillbaka det den fick: %q", tillbaka)
	}
}

func TestDenDodasPackningOchKronikan(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		w := l.vand.V[1]
		w.Ryggsack = []foremal{l.vand.nyttForemal("laderhuva")}
		l.vandrarenDor(k, 1, w, "f:test")
	})
	takter(k, 1)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Bredvid) > 0 })
	if s.BredvidDod == "" {
		t.Fatal("fönstret säger inte vems packningen är")
	}
	// En gåva och det som bars upp i krönikan.
	k.Gor(func() {
		v := l.vand.V[0]
		l.vand.Gavor = append(l.vand.Gavor, gava{Takt: 5, Fran: 1, Till: 0, Typ: "kortsvard", X: v.X, Y: v.Y})
		v.Pa = []foremal{l.vand.nyttForemal("benamulett")}
		v.Uppe = true
		l.byggKronika(k)
	})
	c := gor(k, func() *kronika { return l.vand.Kronika })
	gavan := false
	for _, h := range c.Mitt {
		gavan = gavan || h.Typ == "gava" && h.Fran == 2 && h.Sak != ""
	}
	if !gavan {
		t.Fatalf("krönikan saknar gåvan: %+v", c.Mitt)
	}
	if len(c.Vandrare[0].Foremal) != 1 || c.Vandrare[0].Foremal[0].Typ != "benamulett" {
		t.Fatalf("krönikan säger att hen bar upp %+v", c.Vandrare[0].Foremal)
	}
}

func TestOnskemalForGavor(t *testing.T) {
	for _, o := range []string{"ge:1", "gg:10"} {
		if _, _, _, ok := tolkaOnskan(o); !ok {
			t.Errorf("%q gick inte att läsa", o)
		}
	}
	for _, o := range []string{"ge:", "ge:0", "gg:-3", "gg:x", "gg:99999999"} {
		if _, _, _, ok := tolkaOnskan(o); ok {
			t.Errorf("%q gick att läsa", o)
		}
	}
}

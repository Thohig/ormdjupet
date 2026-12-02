package main

import (
	"testing"

	"djupet/grund"
)

// stridNyss låter vilan börja om för båda, så att den inte ger tillbaka
// liv under provet.
func stridNyss(l *lobby, takt int) {
	for _, v := range l.vand.V {
		v.Strid = takt
	}
}

func TestAttLaka(t *testing.T) {
	k, l, a, b := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		stridNyss(l, k.Takt())
		l.vand.V[1].Liv = 1
	})
	takter(k, 1)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.KanLaka })
	if !s.KanLaka {
		t.Fatal("kan inte läka den andra bredvid")
	}
	fore := vandrareNr(k, l, 0).Liv
	onska(t, a, k, "lk")
	takter(k, 2)
	if v := vandrareNr(k, l, 0); v.Laker == nil {
		t.Fatal("läkningen började inte")
	}
	_, s = a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Laker > 0 })
	if s.Laker <= 0 || s.Laker >= 1 {
		t.Fatalf("läkningen har kommit %g", s.Laker)
	}
	takter(k, l.data.takter(l.data.Strid.LakaSek))
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v.Laker != nil || v.Liv != fore-1 || w.Liv != 2 || v.Lakte != 1 {
		t.Fatalf("efter läkningen: %d och %d liv, %d läkta", v.Liv, w.Liv, v.Lakte)
	}
	if v.kort[len(v.kort)-1].Bild != "lakning" || w.kort[len(w.kort)-1].Bild != "lakning" {
		t.Fatal("inget kort för läkningen")
	}
	_, sb := b.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Kort) > 0 && s.Kort[len(s.Kort)-1].Bild == "lakning" })
	if sb.Kort[len(sb.Kort)-1].Text == "" {
		t.Fatal("kortet saknar text")
	}
}

func TestLakaAvbrytsOchKraverTvaLiv(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		stridNyss(l, k.Takt())
		l.vand.V[0].Liv = 1
		l.vand.V[1].Liv = 1
	})
	onska(t, a, k, "lk")
	takter(k, 1)
	if v := vandrareNr(k, l, 0); v.Laker != nil {
		t.Fatal("läkte med ett liv kvar")
	}
	// Den som går ifrån avbryter.
	k.Gor(func() { l.vand.V[0].Liv = 3 })
	onska(t, a, k, "lk")
	takter(k, 1)
	if v := vandrareNr(k, l, 0); v.Laker == nil {
		t.Fatal("läkningen började inte")
	}
	k.Gor(func() { l.vand.V[0].Slag = k.Takt() }) // ett slag är strid
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v.Laker != nil || v.Liv != 3 || w.Liv != 1 {
		t.Fatalf("läkningen avbröts inte: %+v, %d och %d", v.Laker, v.Liv, w.Liv)
	}
}

func TestAILakerDenMedEttLiv(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		stridNyss(l, k.Takt())
	})
	takter(k, 1)
	o := gor(k, func() string {
		l.vand.V[1].Liv = 1
		o, _ := l.vand.aiLaka(0, l.vand.V[0], l.data)
		return o
	})
	if o != "lk" {
		t.Fatalf("AI:n läkte inte, utan %q", o)
	}
	o = gor(k, func() string {
		l.vand.V[1].Liv = 2
		o, _ := l.vand.aiLaka(0, l.vand.V[0], l.data)
		return o
	})
	if o != "" {
		t.Fatalf("AI:n läkte den som har två liv: %q", o)
	}
}

func TestEnFacklaForTva(t *testing.T) {
	k, l, _, _ := provvandring(t)
	full := gor(k, func() int { return l.data.takter(l.data.Sikten.Brinntid) })
	k.Gor(func() {
		bredvidVarandra(l)
		l.vand.V[0].Fackla, l.vand.V[1].Fackla = full, full-20
	})
	takter(k, 10)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v.Fackla >= full || w.Fackla != full-20 {
		t.Fatalf("bara den med mest kvar ska brinna: %d och %d", full-v.Fackla, full-20-w.Fackla)
	}
	// När de har lika mycket kvar brinner de varannan takt.
	takter(k, 60)
	v, w = vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if abs(v.Fackla-w.Fackla) > 1 || w.Fackla == full-20 {
		t.Fatalf("facklorna: %d och %d", v.Fackla, w.Fackla)
	}
	// Långt isär brinner båda.
	k.Gor(func() { l.vand.V[1].X += 5 })
	takter(k, 4)
	v2, w2 := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v2.Fackla >= v.Fackla || w2.Fackla >= w.Fackla {
		t.Fatal("isär brinner båda")
	}
}

func TestIngetMorkerBredvidDenAndra(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		v := l.vand.V[0]
		v.Fackla, v.Facklor = 0, 0
		if !l.vand.ljusBredvid(v, l.data) {
			t.Error("den andras fackla lyser inte bredvid")
		}
		l.vand.V[1].Fackla = 0
		if l.vand.ljusBredvid(v, l.data) {
			t.Error("ljus utan tänd fackla")
		}
	})
}

func TestMotetsVarme(t *testing.T) {
	d := provdata(t, "sv")
	w := &vandring{Varme: 100}
	tid := d.takter(d.Sparen.VarmeSek)
	if w.varme(100, d) != 1 || w.varme(100+tid/2, d) != 0.5 || w.varme(100+tid, d) != 0 {
		t.Fatal("värmen bleknar inte jämnt")
	}
	if (&vandring{}).varme(100, d) != 0 {
		t.Fatal("värme utan möte")
	}
	// Med full värme tar vilan varme_vila av tiden.
	v := &vandrare{Liv: 1, MaxLiv: 4, varme: 1}
	sek := d.Strid.VilaSek * d.Sparen.VarmeVila
	v.vila(d.takter(sek)-1, d, false)
	if v.Liv != 1 {
		t.Fatal("vilade för fort")
	}
	v.vila(d.takter(sek), d, false)
	if v.Liv != 2 {
		t.Fatal("värmen gav ingen snabbare vila")
	}
	// Och facklan brinner långsammare.
	f := &vandrare{Fackla: 1000, varme: 1}
	for range 100 {
		f.branna(d)
	}
	if brann := 1000 - f.Fackla; brann < int(100*d.Sparen.VarmeFackla)-1 || brann > int(100*d.Sparen.VarmeFackla)+1 {
		t.Fatalf("facklan brann %d av 100 takter", brann)
	}
}

// hittaEldstad ger en eldstad nära vandrarnas ingångar.
func hittaEldstad(t *testing.T, dj *Djup) [2]int {
	t.Helper()
	n := dj.n
	for r := 0; r < 12; r++ {
		for cy := -r; cy <= r; cy++ {
			for cx := -r; cx <= r; cx++ {
				if e := dj.Chunk(cx, cy).Eldstad; e != nil {
					return [2]int{cx*n + e[0], cy*n + e[1]}
				}
			}
		}
	}
	t.Fatal("ingen eldstad")
	return [2]int{}
}

func TestEldstaderna(t *testing.T) {
	d := provdata(t, "sv")
	dj := nyttDjup(1, &d.Djupet, "ibland")
	antal := 0
	for cy := -10; cy <= 10; cy++ {
		for cx := -10; cx <= 10; cx++ {
			c := dj.Chunk(cx, cy)
			if c.Eldstad == nil {
				continue
			}
			antal++
			e := *c.Eldstad
			if dj.arIngang(cx, cy) || (c.Tema != "salarna" && c.Tema != "kryptorna") {
				t.Fatalf("eldstad i %d,%d med temat %s", cx, cy, c.Tema)
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if c.Rutor[(e[1]+dy)*dj.n+e[0]+dx] != rutaGolv {
						t.Fatalf("eldstaden i %d,%d står inte mitt på golvet", cx, cy)
					}
				}
			}
			dekor := false
			for _, k := range c.Dekor {
				dekor = dekor || k.Typ == "lagereld" && k.X == e[0] && k.Y == e[1]
			}
			if !dekor {
				t.Fatal("eldstaden syns inte")
			}
			if igen := nyttDjup(1, &d.Djupet, "ibland").Chunk(cx, cy).Eldstad; igen == nil || *igen != e {
				t.Fatal("eldstaden blev inte densamma från samma frö")
			}
		}
	}
	if antal < 5 || antal > 120 {
		t.Fatalf("%d eldstäder på 441 chunks", antal)
	}
}

func TestLagerelden(t *testing.T) {
	k, l, a, b := provvandring(t)
	var e [2]int
	k.Gor(func() {
		lugn(l)
		e = hittaEldstad(t, l.vand.djup)
		l.vand.V[0].X, l.vand.V[0].Y = e[0]-1, e[1]
		l.vand.V[1].X, l.vand.V[1].Y = e[0]+1, e[1]
		stridNyss(l, k.Takt())
		l.vand.V[0].Liv, l.vand.V[1].Liv = 1, 2
		l.vand.V[0].Facklor, l.vand.V[1].Facklor = 1, 0
		lugn(l)
	})
	takter(k, 1)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.KanElda })
	if !s.KanElda {
		t.Fatal("F lägger ingen fackla vid eldstaden")
	}
	onska(t, a, k, "ta")
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.Facklor != 0 || v.Liv != 1 {
		t.Fatalf("efter den första facklan: %d facklor, %d liv", v.Facklor, v.Liv)
	}
	// Den andra har ingen i packningen och lägger den som brinner.
	onska(t, b, k, "ta")
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if v.Liv != v.MaxLiv || w.Liv != w.MaxLiv || w.Fackla != 0 {
		t.Fatalf("lägerelden: %d/%d och %d/%d liv, facklan %d", v.Liv, v.MaxLiv, w.Liv, w.MaxLiv, w.Fackla)
	}
	if v.kort[len(v.kort)-1].Bild != "lagerelden" {
		t.Fatal("inget kort för lägerelden")
	}
	_, s = a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Eldar) == 1 })
	if len(s.Eldar) != 1 || s.Eldar[0] != e || s.KanElda {
		t.Fatalf("elden syns inte för sidan: %v", s.Eldar)
	}
	// Ingen varelse vaknar eller kommer nära en stund.
	takt := gor(k, func() int { return k.Takt() })
	k.Gor(func() {
		l.vand.Vakna = map[string]bool{}
		l.vand.vakna(l.data)
		cx, cy := golvdiv(e[0], l.vand.djup.n), golvdiv(e[1], l.vand.djup.n)
		if l.vand.Vakna[chunkNyckel(cx, cy)] {
			t.Error("varelserna vid elden vaknade")
		}
		f := &varelse{ID: 99, Typ: l.data.Varelser.Typer[0].ID, X: e[0] + 3, Y: e[1], Liv: 1, Hem: [2]int{e[0] + 30, e[1]}, Jagar: 0, Steg: -1000, Slag: -1000}
		l.vand.Varelser = []*varelse{f}
		if !l.vand.lugnVid([2]int{f.X, f.Y}, takt, l.data) {
			t.Error("inget lugn nära elden")
		}
	})
	takter(k, 1)
	if f := gor(k, func() varelse { return *l.vand.Varelser[0] }); f.Jagar >= 0 {
		t.Fatal("varelsen jagar nära elden")
	}
	// Elden sparas i bilden.
	var bild []byte
	var err error
	k.Gor(func() { bild, err = k.Bild() })
	if err != nil {
		t.Fatal(err)
	}
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil {
		t.Fatal(err)
	}
	if es := gor(k2, func() map[string]*eldstad { return l2.vand.Eldstader }); len(es) != 1 || es[chunkNyckel(e[0], e[1])].Tand == 0 {
		t.Fatalf("elden följde inte med bilden: %v", es)
	}
}

func TestAILaggerSinFacklaNarDenAndraGor(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e [2]int
	k.Gor(func() {
		e = hittaEldstad(t, l.vand.djup)
		l.vand.V[0].X, l.vand.V[0].Y = e[0]-1, e[1]
		l.vand.V[1].X, l.vand.V[1].Y = e[0]+1, e[1]
		l.vand.V[0].Facklor, l.vand.V[1].Facklor = 1, 1
		lugn(l)
	})
	takter(k, 1)
	if o := gor(k, func() string { return l.vand.aiElda(1, l.vand.V[1], l.data) }); o != "" {
		t.Fatalf("AI:n lade en fackla fast ingen saknar liv: %q", o)
	}
	onska(t, a, k, "ta")
	takter(k, 1)
	if o := gor(k, func() string { return l.vand.aiElda(1, l.vand.V[1], l.data) }); o != "ta" {
		t.Fatalf("AI:n lade inte sin fackla när den andra gjorde det: %q", o)
	}
}

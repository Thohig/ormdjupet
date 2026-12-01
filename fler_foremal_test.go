package main

import (
	"slices"
	"testing"
)

// paFor tar på föremålet av typen ur vandrarens ryggsäck.
func paFor(l *lobby, v *vandrare, typ string) {
	f := l.vand.nyttForemal(typ)
	v.Ryggsack = append(v.Ryggsack, f)
	l.taPa(v, f.ID)
}

func TestDryckerGerLivOchVerkan(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var dryck, mask int
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		v.Liv = 1
		f, g := l.vand.nyttForemal("lakedryck"), l.vand.nyttForemal("ugglebrygd")
		dryck, mask = f.ID, g.ID
		v.Ryggsack = []foremal{f, g}
	})
	onska(t, a, k, "pa:"+itoa(dryck))
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.Liv != 2 || len(v.Ryggsack) != 1 {
		t.Fatalf("efter läkedrycken: %d liv och %d i ryggsäcken", v.Liv, len(v.Ryggsack))
	}
	onska(t, a, k, "pa:"+itoa(mask))
	takter(k, 1)
	gor(k, func() int {
		v := l.vand.V[0]
		v.Fackla = 0
		if r, utan := v.radie(l.data), l.data.Sikten.RadieSlocknad; r != utan+2 {
			t.Errorf("med ugglebrygden lyser mörkret %d rutor, utan %d", r, utan)
		}
		v.nu += l.data.takter(61)
		v.glomVerkan(v.nu)
		if r := v.radie(l.data); r != l.data.Sikten.RadieSlocknad {
			t.Errorf("efter en minut ser hen fortfarande %d rutor", r)
		}
		return 0
	})
}

func TestSkalenBaraBredvid(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var id int
	k.Gor(func() {
		lugn(l)
		f := l.vand.nyttForemal("skalen")
		id = f.ID
		l.vand.V[0].Ryggsack = []foremal{f}
		l.vand.V[0].Liv, l.vand.V[1].Liv = 1, 1
		l.vand.V[1].X += 10
	})
	onska(t, a, k, "pa:"+itoa(id))
	takter(k, 1)
	if v := vandrareNr(k, l, 0); len(v.Ryggsack) != 1 || v.Liv != 1 {
		t.Fatal("skålen dracks utan den andra")
	}
	k.Gor(func() { bredvidVarandra(l) })
	onska(t, a, k, "pa:"+itoa(id))
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if len(v.Ryggsack) != 0 || v.Liv != 3 || w.Liv != 3 {
		t.Fatalf("efter skålen: %d kvar, liv %d och %d", len(v.Ryggsack), v.Liv, w.Liv)
	}
	if gor(k, func() int { return len(l.vand.Mitt) }) != 1 {
		t.Fatal("krönikan säger inget om skålen")
	}
}

func TestForbannelsenLyftsAvDenAndra(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var id int
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		paFor(l, v, "viskande_kronan")
		id = v.Pa[0].ID
		l.vand.V[1].X += 10
	})
	onska(t, a, k, "av:"+itoa(id))
	takter(k, 1)
	if v := vandrareNr(k, l, 0); len(v.Pa) != 1 {
		t.Fatal("kronan gick att ta av")
	}
	k.Gor(func() { bredvidVarandra(l) })
	takter(k, l.data.takter(l.data.Foremal.LyftSek)+2)
	v := vandrareNr(k, l, 0)
	if len(v.Pa) != 0 || !slices.ContainsFunc(v.Ryggsack, func(f foremal) bool { return f.Typ == "viskande_kronan" }) {
		t.Fatalf("efter att ha stått bredvid: på sig %v", v.bar())
	}
}

func TestDetSomVander(t *testing.T) {
	k, l, _, _ := provvandring(t)
	d := l.data
	v := l.vand.V[0]
	paFor(l, v, "sovande_ringen")
	if d.varde(v, "kraft", 0) != 0 {
		t.Fatal("ringen ger kraft från början")
	}
	v.Pa[0].Buren = d.takter(300) - 1
	k.Gor(func() { l.foremalensTakt(k, 0, v) })
	if !v.Pa[0].Vant || d.varde(v, "kraft", 0) != 1 || v.MaxLiv != d.Strid.Liv+d.klass(v.Klass).Liv+1 {
		t.Fatalf("efter fem minuter: vänd %v, kraft %g, maxliv %d", v.Pa[0].Vant, d.varde(v, "kraft", 0), v.MaxLiv)
	}
	// Ett vänt föremål som var en gåva får ett till på sitt största värde.
	v.Pa[0].Fick = 2
	if d.varde(v, "liv", 0) != 2 && d.varde(v, "kraft", 0) != 2 && d.varde(v, "forsvar", 0) != 2 {
		t.Fatal("gåvan gav inget till")
	}
}

func TestMedaljongenBlirHelVidMotet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		bredvidVarandra(l)
		paFor(l, l.vand.V[0], "halva_medaljongen")
	})
	takter(k, 3)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if !v.Pa[0].Vant {
		t.Fatal("medaljongen blev inte hel vid mötet")
	}
	i := slices.IndexFunc(w.Ryggsack, func(f foremal) bool { return f.Typ == "halva_medaljongen" })
	if i < 0 || !w.Ryggsack[i].Vant || w.Ryggsack[i].Fick != 1 {
		t.Fatalf("den andra fick %+v", w.Ryggsack)
	}
}

func TestDyrkarOchKroken(t *testing.T) {
	_, l, _, _ := provvandring(t)
	lugn(l)
	dj := l.vand.djup
	v := l.vand.V[0]
	// Ett galler och en klyfta bredvid vandraren, för provet.
	galler := [2]int{v.X + 1, v.Y}
	satt := func(p [2]int, r byte) {
		n := dj.n
		cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
		dj.Chunk(cx, cy).Rutor[(p[1]-cy*n)*n+(p[0]-cx*n)] = r
	}
	satt(galler, rutaGaller)
	paFor(l, v, "dyrkar")
	if !l.borjaDyrka(0, v, 10) {
		t.Fatal("dyrkarna börjar inte")
	}
	l.dyrka(0, v, v.Dyrkar.Klar)
	if dj.Ruta(galler[0], galler[1]) != rutaGolv || len(l.vand.Oppnade) != 1 {
		t.Fatal("gallret gick inte upp")
	}
	klyfta := [2]int{v.X, v.Y - 1}
	satt(klyfta, rutaKlyfta)
	satt([2]int{v.X, v.Y - 2}, rutaGolv)
	paFor(l, v, "klatterkrok")
	v.Hall = "n"
	l.klattra(0, v)
	if dj.Ruta(klyfta[0], klyfta[1]) != rutaGolv || slices.Contains(v.bar(), "klatterkrok") {
		t.Fatalf("kroken: rutan %q, på sig %v", dj.Ruta(klyfta[0], klyfta[1]), v.bar())
	}
}

func TestVadarstovlarnaIVattnet(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := l.vand.V[0]
	if d.varde(v, "vatten", 1) != 1 {
		t.Fatal("vattnet utan stövlar")
	}
	paFor(l, v, "vadarstovlar")
	if d.varde(v, "vatten", 1) != 0.5 {
		t.Fatal("stövlarna gör inget i vattnet")
	}
}

func TestAIDrickerOchTarInteForbannat(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := l.vand.V[0]
	v.Personlighet = "forsiktig"
	v.Liv = 1
	f := l.vand.nyttForemal("lakedryck")
	g := l.vand.nyttForemal("blyhandsken")
	v.Ryggsack = []foremal{g, f}
	if o := l.vand.aiDryck(0, v, d, false); o != "pa:"+itoa(f.ID) {
		t.Fatalf("AI:n med ett liv önskar %q", o)
	}
	if o := l.vand.aiTaForemal(v, d); o != "" {
		t.Fatalf("AI:n tar på sig %q", o)
	}
}

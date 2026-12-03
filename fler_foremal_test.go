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
	// Den tomma flaskan blir kvar (bruket.go).
	if v.Liv != 2 || len(v.Ryggsack) != 2 || v.Ryggsack[1].Typ != "tom_flaska" {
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
}

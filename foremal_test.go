package main

import (
	"encoding/json"
	"slices"
	"testing"

	"djupet/grund"
)

// lugn tar bort varelserna och låter dem inte vakna, så att provet inte
// störs av en strid.
func lugn(l *lobby) {
	l.vand.Varelser = nil
	l.vand.Vakna = map[string]bool{}
	n := l.vand.djup.n
	for _, v := range l.vand.V {
		for x := -6; x <= 6; x++ {
			for y := -6; y <= 6; y++ {
				l.vand.Vakna[chunkNyckel(golvdiv(v.X, n)+x, golvdiv(v.Y, n)+y)] = true
			}
		}
	}
}

func TestKistornasForemalAndrarInteDjupet(t *testing.T) {
	d := provdata(t, "sv")
	f := d.Foremal
	f.IKista = 1
	for fro := uint64(1); fro <= 10; fro++ {
		utan := nyttDjup(fro, &d.Djupet, "ibland")
		utan.skatter = &d.Skatter
		med := nyttDjup(fro, &d.Djupet, "ibland")
		med.skatter, med.foremal = &d.Skatter, &f
		igen := nyttDjup(fro, &d.Djupet, "ibland")
		igen.skatter, igen.foremal = &d.Skatter, &f
		for cx := -4; cx <= 4; cx++ {
			for cy := -3; cy <= 3; cy++ {
				a, b, c := utan.Chunk(cx, cy), med.Chunk(cx, cy), igen.Chunk(cx, cy)
				if string(a.Rutor) != string(b.Rutor) || !slices.Equal(a.Kistor, b.Kistor) {
					t.Fatalf("frö %d chunk %d,%d: föremålen ändrade chunken", fro, cx, cy)
				}
				if len(b.KistForemal) != len(b.Kistor) || !slices.Equal(b.KistForemal, c.KistForemal) {
					t.Fatalf("frö %d chunk %d,%d: föremålen i kistorna blev %v och %v", fro, cx, cy, b.KistForemal, c.KistForemal)
				}
				for _, typ := range b.KistForemal {
					if typ != "" && d.foremalstyp(typ) == nil {
						t.Fatalf("en kista med det okända föremålet %q", typ)
					}
				}
			}
		}
	}
}

func TestAttTaOchSlappaForemal(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var bredvid [2]int
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		bredvid = [2]int{v.X + 1, v.Y}
		h := &hog{X: bredvid[0], Y: bredvid[1], Kista: true}
		for _, typ := range []string{"kortsvard", "laderhuva", "kopparring"} {
			h.Foremal = append(h.Foremal, l.vand.nyttForemal(typ))
		}
		l.vand.Hogar = append(l.vand.Hogar, h)
	})
	takter(k, 1)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Bredvid) == 3 })
	onska(t, a, k, "k:"+itoa(s.Bredvid[1].ID))
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if len(v.Ryggsack) != 1 || v.Ryggsack[0].Typ != "laderhuva" {
		t.Fatalf("ryggsäcken har %+v", v.Ryggsack)
	}
	if len(v.kort) == 0 || v.kort[len(v.kort)-1].Slag != "foremal" {
		t.Fatal("inget kort när föremålet togs")
	}
	onska(t, a, k, "k:alla")
	takter(k, 1)
	v = vandrareNr(k, l, 0)
	if len(v.Ryggsack) != 3 {
		t.Fatalf("efter Ta allt har ryggsäcken %d föremål", len(v.Ryggsack))
	}
	if n := gor(k, func() int { return len(l.vand.Hogar) }); n != 0 {
		t.Fatalf("den tomma kistan ligger kvar som %d högar", n)
	}
	// Flytta i säcken, och släppa på golvet.
	id := v.Ryggsack[0].ID
	onska(t, a, k, "p:"+itoa(id)+",0.9,0.1")
	takter(k, 1)
	v = vandrareNr(k, l, 0)
	if v.Ryggsack[0].X != 0.9 || v.Ryggsack[0].Y != 0.1 {
		t.Fatalf("föremålet ligger på %g,%g", v.Ryggsack[0].X, v.Ryggsack[0].Y)
	}
	onska(t, a, k, "s:"+itoa(id))
	takter(k, 1)
	v = vandrareNr(k, l, 0)
	hogar := gor(k, func() []hog {
		var ut []hog
		for _, h := range l.vand.Hogar {
			ut = append(ut, *h)
		}
		return ut
	})
	if len(v.Ryggsack) != 2 || len(hogar) != 1 || hogar[0].X != v.X || hogar[0].Y != v.Y || hogar[0].Foremal[0].ID != id {
		t.Fatalf("släppt: ryggsäcken %+v, högarna %+v", v.Ryggsack, hogar)
	}
	// Den som går förbi plockar inte upp det; det tar man ur fönstret.
	k.Gor(func() { l.plockaHog(0, l.vand.V[0]) })
	if v = vandrareNr(k, l, 0); len(v.Ryggsack) != 2 {
		t.Fatal("ett föremål plockades upp av sig självt")
	}
	onska(t, a, k, "k:"+itoa(id))
	takter(k, 1)
	if v = vandrareNr(k, l, 0); len(v.Ryggsack) != 3 {
		t.Fatal("det släppta föremålet gick inte att ta igen")
	}
}

func TestForemalLangtBortGarInteAttTa(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		l.vand.Hogar = append(l.vand.Hogar, &hog{X: v.X + 3, Y: v.Y, Foremal: []foremal{l.vand.nyttForemal("kortsvard")}})
	})
	onska(t, a, k, "k:alla")
	takter(k, 1)
	if v := vandrareNr(k, l, 0); len(v.Ryggsack) != 0 {
		t.Fatal("vandraren tog ett föremål tre rutor bort")
	}
}

func TestTyngdenGorStegenLangsammare(t *testing.T) {
	d := provdata(t, "sv")
	v := &vandrare{}
	if v.extraTakter(d) != 0 {
		t.Fatal("en tom ryggsäck gör stegen långsammare")
	}
	for range 4 {
		v.Ryggsack = append(v.Ryggsack, foremal{Typ: "ringbrynja"})
	}
	over := v.tyngd(d) - d.Foremal.TyngdGrans
	if over <= 0 || v.extraTakter(d) <= 0 {
		t.Fatalf("med %g över gränsen tar ett steg %d takter till", over, v.extraTakter(d))
	}
	v.Guld, v.Facklor = 500, 3
	if v.tyngd(d) != 20+5*d.Foremal.TyngdGuld+3*d.Foremal.TyngdFackla {
		t.Fatalf("tyngden blev %g", v.tyngd(d))
	}

	// Det man har på sig väger mindre än i säcken
	// (docs/djupet-och-tyngden.md): en hel utrustning gör inte vandraren
	// långsammare.
	pa := &vandrare{}
	for _, typ := range []string{"jarnhjalm", "ringbrynja", "kortsvard", "rund_skold", "jarnskodda_kangor", "mork_mantel"} {
		pa.Pa = append(pa.Pa, foremal{Typ: typ})
	}
	i := &vandrare{Ryggsack: pa.Pa}
	if pa.tyngd(d) != 16*d.Foremal.TyngdPa || i.tyngd(d) != 16 {
		t.Fatalf("utrustningen väger %g på sig och %g i säcken", pa.tyngd(d), i.tyngd(d))
	}
	if pa.extraTakter(d) != 0 {
		t.Fatalf("en hel utrustning på sig ger %d takter till per steg", pa.extraTakter(d))
	}

	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		for range 4 {
			l.vand.V[0].Ryggsack = append(l.vand.V[0].Ryggsack, l.vand.nyttForemal("ringbrynja"))
		}
	})
	onska(t, a, k, "g:o")
	takter(k, 30)
	tung := vandrareNr(k, l, 0)
	if tung.StegTakter <= l.data.Takt.TakterPerSteg {
		t.Fatalf("den tunga tog ett steg på %d takter", tung.StegTakter)
	}
}

func TestDenAndraSerInteRyggsacken(t *testing.T) {
	k, l, _, b := provvandring(t)
	k.Gor(func() {
		lugn(l)
		l.vand.V[0].Ryggsack = []foremal{l.vand.nyttForemal("kortsvard")}
	})
	takter(k, 1)
	_, s := b.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.TyngdGrans > 0 })
	if len(s.Ryggsack) != 0 {
		t.Fatalf("den andra fick ryggsäcken: %+v", s.Ryggsack)
	}
}

func TestDenDodasForemalOchVarelsernas(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		v.Ryggsack = []foremal{l.vand.nyttForemal("kortsvard"), l.vand.nyttForemal("rep_finns_inte")}
		l.vandrarenDor(k, 0, v, "f:test")
	})
	h := gor(k, func() hog { return *l.vand.Hogar[len(l.vand.Hogar)-1] })
	if h.Dod != 1 || len(h.Foremal) != 2 {
		t.Fatalf("den dödas hög blev %+v", h)
	}
	// En varelse som alltid tappar något lämnar ett föremål, och samma
	// varelse samma föremål.
	d := provdata(t, "sv")
	typ := *d.varelsetyp("benvaktare")
	typ.Tappar = 1
	var forsta string
	for range 2 {
		k.Gor(func() {
			e := &varelse{ID: 7, Typ: typ.ID, X: 5, Y: 5, Hem: [2]int{5, 5}}
			forsta = l.vand.tappar(e, &typ, l.data)
		})
		if forsta == "" || l.data.foremalstyp(forsta) == nil {
			t.Fatalf("varelsen tappade %q", forsta)
		}
	}
}

func TestRyggsackenIBilden(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		v.Ryggsack = []foremal{{ID: 3, Typ: "kortsvard", X: 0.25, Y: 0.75}}
		l.vand.NastaForemal = 3
		l.vand.Hogar = append(l.vand.Hogar, &hog{X: 1, Y: 2, Kista: true, Foremal: []foremal{{ID: 2, Typ: "laderhuva"}}})
	})
	var bild []byte
	var err error
	k.Gor(func() { bild, err = k.Bild() })
	if err != nil {
		t.Fatal(err)
	}
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, provregler(l2), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil {
		t.Fatal(err)
	}
	v2 := vandrareNr(k2, l2, 0)
	hogar, _ := json.Marshal(gor(k2, func() []*hog { return l2.vand.Hogar }))
	nasta := gor(k2, func() int { return l2.vand.NastaForemal })
	if len(v2.Ryggsack) != 1 || v2.Ryggsack[0].X != 0.25 || nasta != 3 || !json.Valid(hogar) || string(hogar) == "null" {
		t.Fatalf("ryggsäcken följde inte med: %+v, %s, %d", v2.Ryggsack, hogar, nasta)
	}
}

func TestOnskemalForRyggsacken(t *testing.T) {
	for _, o := range []string{"k:1", "k:alla", "s:4", "p:3,0.5,0.25", "p:3,2,-1"} {
		if _, _, _, ok := tolkaOnskan(o); !ok {
			t.Errorf("%q gick inte att läsa", o)
		}
	}
	for _, o := range []string{"k:", "k:0", "k:x", "s:-1", "p:3,0.5", "p:3,a,b", "p:0,1,1", "p:1,NaN,0"} {
		if _, _, _, ok := tolkaOnskan(o); ok {
			t.Errorf("%q gick att läsa", o)
		}
	}
	if _, _, x, y, _ := tolkaForemal("p:3,2,-1"); x != 1 || y != 0 {
		t.Errorf("läget hölls inte inom säcken: %g,%g", x, y)
	}
}

// Journalen säger en gång när packningen blir för tung och en gång när den
// blir lagom igen, eftersom säcken inte har någon text.
func TestJournalenSagerNarPackningenArForTung(t *testing.T) {
	k, l, _, _ := provvandring(t)
	rader := func(nyckel string) int {
		return gor(k, func() int {
			n := 0
			for _, r := range l.logg {
				if r.Key == nyckel && r.Till == 1 {
					n++
				}
			}
			return n
		})
	}
	k.Gor(func() {
		lugn(l)
		for range 4 {
			l.vand.V[0].Ryggsack = append(l.vand.V[0].Ryggsack, l.vand.nyttForemal("ringbrynja"))
		}
	})
	takter(k, 3)
	if n := rader("logg_for_tung"); n != 1 {
		t.Fatalf("för tung packning gav %d rader", n)
	}
	k.Gor(func() { l.vand.V[0].Ryggsack = nil })
	takter(k, 3)
	if n := rader("logg_lagom_tung"); n != 1 {
		t.Fatalf("lagom packning igen gav %d rader", n)
	}
	if n := rader("logg_for_tung"); n != 1 {
		t.Fatalf("för tung packning gav %d rader efteråt", n)
	}
}

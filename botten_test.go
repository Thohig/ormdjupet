package main

import (
	"testing"
)

// satt ändrar en ruta i djupet, för proven.
func satt(dj *Djup, p [2]int, r byte) {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	dj.Chunk(cx, cy).Rutor[(p[1]-cy*n)*n+(p[0]-cx*n)] = r
}

// TestSpaden: spaden gräver igenom en rasad port, som dyrkarna öppnar ett
// galler (docs/botten.md, steg 2).
func TestSpaden(t *testing.T) {
	_, l, _, _ := provvandring(t)
	lugn(l)
	dj := l.vand.djup
	v := l.vand.V[0]
	ras := [2]int{v.X + 1, v.Y}
	satt(dj, ras, rutaRas)
	if l.borjaDyrka(0, v, 10) {
		t.Fatal("vandraren grävde utan spade")
	}
	paFor(l, v, "spade")
	if !l.borjaDyrka(0, v, 10) {
		t.Fatal("spaden börjar inte gräva")
	}
	l.dyrka(0, v, v.Dyrkar.Klar)
	if dj.Ruta(ras[0], ras[1]) != rutaGolv || len(l.vand.Oppnade) != 1 {
		t.Fatal("raset är kvar")
	}
}

// TestLockpipanOchRoken: lockpipan får varelserna som inte jagar att gå
// dit vandraren stod, och rökpulvret får dem som jagar att tappa spåret.
func TestLockpipanOchRoken(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		lugnad := &varelse{ID: 501, Typ: "krypare", X: v.X + 8, Y: v.Y, Liv: 2, Jagar: -1}
		langt := &varelse{ID: 502, Typ: "krypare", X: v.X + 30, Y: v.Y, Liv: 2, Jagar: -1}
		jagar := &varelse{ID: 503, Typ: "krypare", X: v.X + 2, Y: v.Y, Liv: 2, Jagar: 0, Mal: &[2]int{v.X, v.Y}}
		w.Varelser = []*varelse{lugnad, langt, jagar}
		p := k.Plats(0)
		v.Ryggsack = append(v.Ryggsack, w.nyttForemal("lockpipan"), w.nyttForemal("rokpulver"))
		l.drick(k, p, v, idFor(v, "lockpipan"))
		if lugnad.Mal == nil || *lugnad.Mal != [2]int{v.X, v.Y} || langt.Mal != nil {
			t.Fatalf("lockpipan: %v och %v", lugnad.Mal, langt.Mal)
		}
		if idFor(v, "lockpipan") != 0 {
			t.Fatal("lockpipan är kvar efter en gång")
		}
		l.drick(k, p, v, idFor(v, "rokpulver"))
		if jagar.Jagar != -1 || jagar.Mal != nil {
			t.Fatal("varelsen jagar fortfarande efter röken")
		}
		if l.data.varde(v, "syn_mot", 0) >= l.data.klass(v.Klass).varde("syn_mot", 0) {
			t.Fatal("röken gör inte vandraren svårare att se")
		}
	})
}

// TestNivaernasTeman: med nivåernas teman har nivå 1 bara de som står där,
// och nivå 8 mest det levande, och färre väggfacklor (docs/botten.md,
// steg 3).
func TestNivaernasTeman(t *testing.T) {
	d, _, err := lasData("", "sv")
	if err != nil {
		t.Fatal(err)
	}
	nv := d.Djupet.Nivaer
	dj := nyttDjup(5, &d.Djupet, "ibland")
	rakna := func(niva int) (map[string]int, int) {
		teman, facklor := map[string]int{}, 0
		for cy := -6; cy <= 6; cy++ {
			for cx := -6; cx <= 6; cx++ {
				c := dj.Chunk(cx, cy+niva*nv.Band)
				teman[c.Tema]++
				if !dj.arIngang(cx, cy+niva*nv.Band) {
					facklor += len(c.Facklor)
				}
			}
		}
		return teman, facklor
	}
	overst, facklorOverst := rakna(0)
	for tema := range overst {
		if nv.Teman[0][tema] <= 0 && tema != d.Djupet.Teman[0].ID {
			t.Fatalf("temat %s finns på nivå 1: %v", tema, overst)
		}
	}
	nedersta, facklorNere := rakna(nv.Max - 1)
	if nedersta["levande"]*2 < 13*13 {
		t.Fatalf("det levande är inte det mesta på nivå %d: %v", nv.Max, nedersta)
	}
	gruva := 0
	for cy := -6; cy <= 6; cy++ {
		for cx := -6; cx <= 6; cx++ {
			if dj.Chunk(cx, cy+3*nv.Band).Tema == "gruvan" {
				gruva++
			}
		}
	}
	if gruva == 0 {
		t.Fatal("ingen gruva på nivå 4")
	}
	if facklorNere >= facklorOverst {
		t.Fatalf("nivå %d har %d väggfacklor och nivå 1 %d", nv.Max, facklorNere, facklorOverst)
	}
}

// TestBotten: på den nedersta nivån har varje kvarter hjärtat, med
// hjärtstenen och guldet i kistan, och den som öppnar den väcker djupet
// utan ljusschakt (docs/botten.md, steg 4).
func TestBotten(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w, d := l.vand, l.data
		dj := w.djup
		nv := d.Djupet.Nivaer
		b := d.Platser.botten()
		if b == nil {
			t.Fatal("ingen botten i platser.json")
		}
		// Kvarteret med chunkarna 0–3 längst ner har en botten.
		var kista [2]int
		hittad := 0
		for cy := 0; cy < nv.Kvarter; cy++ {
			for cx := 0; cx < nv.Kvarter; cx++ {
				y := cy + (nv.Max-1)*nv.Band
				if !dj.arBotten(cx, y) {
					continue
				}
				hittad++
				c := dj.Chunk(cx, y)
				if c.Plats == nil || c.Plats.ID != b.ID {
					t.Fatalf("chunken med botten har platsen %+v", c.Plats)
				}
				for i, kk := range c.Kistor {
					p := [2]int{cx*dj.n + kk[0], y*dj.n + kk[1]}
					if dj.iBotten(p) {
						kista = p
						if kk[2] != b.KistGuld || c.KistForemal[i] != b.KistForemal {
							t.Fatalf("bottens kista har %d guld och %q", kk[2], c.KistForemal[i])
						}
					}
				}
			}
		}
		if hittad != 1 || kista == [2]int{} {
			t.Fatalf("%d bottnar i kvarteret, kistan %v", hittad, kista)
		}
		if dj.arBotten(0, 0) {
			t.Fatal("botten på den översta nivån")
		}
		// Vandraren öppnar kistan.
		w.Natt = d.nyNatt(60)
		v := w.V[0]
		for _, h := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
			if dj.Gangbar(kista[0]+h[0], kista[1]+h[1]) {
				v.X, v.Y = kista[0]+h[0], kista[1]+h[1]
				break
			}
		}
		if !w.borjaOppna(v, 10, d) {
			t.Fatal("vandraren kan inte öppna bottens kista")
		}
		l.oppna(0, v, v.Oppnar.Klar)
		if !w.Vaknat || w.Natt.Danat == 0 || w.Natt.Schakt != nil {
			t.Fatalf("djupet vaknade inte rätt: vaknat %v, dånat %d, schakt %v", w.Vaknat, w.Natt.Danat, w.Natt.Schakt)
		}
		if v.Guld < b.KistGuld {
			t.Fatalf("vandraren fick %d guld", v.Guld)
		}
	})
	// Natten dånar inte igen, och inget ljusschakt kommer.
	takter(k, 1)
	if gor(k, func() bool { return l.vand.Natt.Schakt != nil }) {
		t.Fatal("ljusschaktet öppnades")
	}
}

// TestKlyftan: utan kroken hoppar man ner en eller två nivåer och förlorar
// ett liv, men inte det sista. Med kroken klättrar man ner en nivå, och
// repet tar en upp igen (docs/botten.md, steg 5).
func TestKlyftan(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		dj := w.djup
		v := w.V[0]
		p := k.Plats(0)
		start := [2]int{v.X, v.Y}
		if l.nerIKlyftan(k, p, v, 10) {
			t.Fatal("ner i en klyfta som inte finns")
		}
		satt(dj, [2]int{v.X + 1, v.Y}, rutaKlyfta)
		v.Liv = 1
		if !l.nerIKlyftan(k, p, v, 10) {
			t.Fatal("hoppade inte ner i klyftan")
		}
		if n := dj.nivaFor(v.Y); n < 1 || n > 2 || v.Liv != 1 || !dj.Gangbar(v.X, v.Y) {
			t.Fatalf("efter hoppet: nivå %d, %d liv", n+1, v.Liv)
		}
		if h := v.hem(dj); dj.nivaFor(h[1]) != dj.nivaFor(v.Y) {
			t.Fatal("pilen hem pekar inte på en väg upp på nivån")
		}

		// Med kroken, från början igen.
		v.X, v.Y, v.Uppgangar = start[0], start[1], nil
		v.Liv = 3
		paFor(l, v, "klatterkrok")
		if !l.nerIKlyftan(k, p, v, 20) {
			t.Fatal("klättrade inte ner")
		}
		if dj.nivaFor(v.Y) != 1 || v.Liv != 3 || l.data.varde(v, "klattra", 0) > 0 || len(w.Rep) != 1 {
			t.Fatalf("efter klättringen: nivå %d, %d liv, %d rep", dj.nivaFor(v.Y)+1, v.Liv, len(w.Rep))
		}
		if !w.paUppgang(v) || dj.uppgangVid(v.X, v.Y) != uppgangRep {
			t.Fatal("repet är ingen väg upp")
		}
	})
	onska(t, a, k, "upp")
	takter(k, 1)
	gor(k, func() bool {
		v := l.vand.V[0]
		if v.Uppe || l.vand.djup.nivaFor(v.Y) != 0 || avstand([2]int{v.X, v.Y}, l.vand.Rep[0].Upp) != 0 {
			t.Fatalf("repet tog inte upp till kanten: %d,%d uppe %v", v.X, v.Y, v.Uppe)
		}
		return true
	})
}

// TestKortIJournalen: en rad som kom med ett spelkort har kortets nummer,
// för minikortet i journalen (docs/botten.md, steg 7).
func TestKortIJournalen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		l.loggaTill(0, loggrad{Key: "logg_ner", Vars: []string{"niva", "2"}})
		l.kortUr(v, "ner")
		r := l.logg[len(l.logg)-1]
		if r.Kort == 0 || r.Kort != v.kort[len(v.kort)-1].Nr {
			t.Fatalf("raden har kortet %d", r.Kort)
		}
		l.kortUr(v, "upp_niva")
		if l.logg[len(l.logg)-1].Kort != r.Kort {
			t.Fatal("två kort på samma rad")
		}
	})
}

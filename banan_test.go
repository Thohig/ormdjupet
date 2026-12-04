package main

import (
	"slices"
	"testing"
)

// banaNara ger chunken med den närmaste nedfarten till chunken (cx, cy), på
// samma nivå.
func banaNara(t *testing.T, dj *Djup, cx, cy int) [2]int {
	t.Helper()
	for r := 0; r <= 24; r++ {
		for y := cy - r; y <= cy+r; y++ {
			for x := cx - r; x <= cx+r; x++ {
				if max(abs(x-cx), abs(y-cy)) == r && dj.Chunk(x, y).Bana != nil {
					return [2]int{x, y}
				}
			}
		}
	}
	t.Fatal("ingen nedfart i närheten")
	return [2]int{}
}

// TestNedfarterna: nedfarterna finns bara i gruvan på de nivåer datan
// säger, rälsen går på golv ruta för ruta fram till nedfarten, och
// ändstationen ligger på golv två eller tre nivåer rakt under. Samma frö
// ger samma nedfarter.
func TestNedfarterna(t *testing.T) {
	d := provdata(t, "sv")
	g := d.Djupet.Gruvbanan
	band := d.Djupet.Nivaer.Band
	for fro := uint64(1); fro <= 4; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		hittade := 0
		for niva := range 4 {
			for cy := niva*band - 8; cy <= niva*band+8; cy++ {
				for cx := -12; cx <= 12; cx++ {
					c := dj.Chunk(cx, cy)
					b := c.Bana
					if b == nil {
						continue
					}
					hittade++
					if c.Tema != "gruvan" && !dj.arKvarterBana(cx, cy) || dj.niva(cy) != niva {
						t.Fatalf("frö %d: nedfart i %s på nivå %d", fro, c.Tema, dj.niva(cy)+1)
					}
					if b.Steg < 2 || b.Steg > 3 {
						t.Fatalf("frö %d: nedfarten tar en %d nivåer ner", fro, b.Steg)
					}
					if len(b.Rals) < g.Rals[0]+1 || len(b.Rals) > g.Rals[1]+1 {
						t.Fatalf("frö %d: rälsen är %d rutor", fro, len(b.Rals))
					}
					if b.Rals[len(b.Rals)-1] != [2]int{b.X, b.Y} {
						t.Fatalf("frö %d: rälsen slutar inte vid nedfarten", fro)
					}
					for i, q := range b.Rals {
						if c.Rutor[q[1]*dj.n+q[0]] != rutaGolv {
							t.Fatalf("frö %d: rälsen går på %q", fro, c.Rutor[q[1]*dj.n+q[0]])
						}
						if i > 0 && avstand(q, b.Rals[i-1]) != 1 {
							t.Fatalf("frö %d: rälsen hänger inte ihop", fro)
						}
					}
					fram := [2]int{b.X + banhall[b.Hall][0], b.Y + banhall[b.Hall][1]}
					if c.Rutor[fram[1]*dj.n+fram[0]] != rutaVagg {
						t.Fatalf("frö %d: nedfarten sluttar inte mot en mur", fro)
					}
					s, ok := dj.stationen([2]int{cx, cy})
					if !ok {
						t.Fatalf("frö %d: nedfarten i (%d, %d) har ingen ändstation", fro, cx, cy)
					}
					if dj.nivaFor(s.P[1]) != niva+b.Steg || dj.Ruta(s.P[0], s.P[1]) != rutaGolv {
						t.Fatalf("frö %d: ändstationen ligger på nivå %d, på %q", fro, dj.nivaFor(s.P[1])+1, dj.Ruta(s.P[0], s.P[1]))
					}
					if bana, nere, ok := dj.banaVid(s.P[0], s.P[1]); !ok || !nere || bana != [2]int{cx, cy} {
						t.Fatalf("frö %d: ändstationen känns inte igen", fro)
					}
					topp, _ := dj.nedfarten([2]int{cx, cy})
					if bana, nere, ok := dj.banaVid(topp[0], topp[1]); !ok || nere || bana != [2]int{cx, cy} {
						t.Fatalf("frö %d: nedfarten känns inte igen", fro)
					}
					if len(dj.stationsDekor(golvdiv(s.P[0], dj.n), golvdiv(s.P[1], dj.n))) == 0 {
						t.Fatalf("frö %d: ändstationen har ingen dekor", fro)
					}
					// Samma frö ger samma nedfart.
					igen := nyttDjup(fro, &d.Djupet, motesStandard).Chunk(cx, cy).Bana
					if igen == nil || igen.X != b.X || igen.Y != b.Y || igen.Steg != b.Steg || len(igen.Rals) != len(b.Rals) {
						t.Fatalf("frö %d: samma frö gav en annan nedfart", fro)
					}
				}
			}
		}
		if hittade == 0 {
			t.Fatalf("frö %d: inga nedfarter", fro)
		}
		// Längre ner än datan säger finns inga.
		for cx := -6; cx <= 6; cx++ {
			if dj.Chunk(cx, 5*band).Bana != nil {
				t.Fatalf("frö %d: nedfart på nivå 6", fro)
			}
		}
	}
}

// TestRalsBitarna: rälsen blir rak åt rätt håll och kurvorna binder ihop
// rätt håll.
func TestRalsBitarna(t *testing.T) {
	for _, f := range []struct {
		a, b int
		typ  string
		vrid int
	}{
		{1, 3, "rals", 0}, {0, 2, "rals", 1}, {3, 0, "ralskurva", 0}, {2, 3, "ralskurva", 1}, {2, 1, "ralskurva", 2}, {1, 0, "ralskurva", 3},
	} {
		d := ralsBit([2]int{0, 0}, f.a, f.b)
		if d.Typ != f.typ || d.Vrid != f.vrid {
			t.Fatalf("%d–%d gav %s %d, inte %s %d", f.a, f.b, d.Typ, d.Vrid, f.typ, f.vrid)
		}
	}
}

// TestAkturenNer: N vid nedfarten tar vandraren med vagnen till
// ändstationen två eller tre nivåer ner, där vagnen sedan står, och
// ändstationen är en väg upp som pilen hem pekar mot. Varelserna nere hör
// dånet, och vid nedfarten utan vagn händer inget.
func TestAkturenNer(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var c [2]int
	var s station
	k.Gor(func() {
		lugn(l)
		w := l.vand
		dj := w.djup
		v := w.V[0]
		start := [2]int{golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)}
		c = banaNara(t, dj, start[0], start[1]+dj.d.Nivaer.Band)
		topp, _ := dj.nedfarten(c)
		s, _ = dj.stationen(c)
		v.X, v.Y = topp[0], topp[1]
		if w.paBana(v) != "ner" {
			t.Fatalf("vid nedfarten: %q", w.paBana(v))
		}
		// En varelse nära ändstationen som inte jagar.
		e := &varelse{ID: 701, Typ: "krypare", X: s.P[0] + 6, Y: s.P[1], Liv: 2, Jagar: -1, Hem: [2]int{s.P[0] + 6, s.P[1]}}
		w.Varelser = []*varelse{e}
	})
	onska(t, a, k, "ner")
	takter(k, 1)
	k.Gor(func() {
		w := l.vand
		dj := w.djup
		v := w.V[0]
		b := dj.Chunk(c[0], c[1]).Bana
		if [2]int{v.X, v.Y} != s.P || dj.nivaFor(v.Y) != dj.niva(c[1])+b.Steg {
			t.Fatalf("efter åkturen: (%d, %d) på nivå %d, ändstationen (%d, %d)", v.X, v.Y, dj.nivaFor(v.Y)+1, s.P[0], s.P[1])
		}
		if !w.lageNere(c) || w.paBana(v) != "upp" {
			t.Fatalf("vagnen står inte nere: %q", w.paBana(v))
		}
		if v.hem(dj) != s.P {
			t.Fatal("pilen hem pekar inte mot ändstationen")
		}
		if v.Djupast != dj.nivaFor(v.Y) {
			t.Fatal("den djupaste nivån räknades inte")
		}
		if e := w.Varelser[0]; e.Mal == nil || *e.Mal != s.P {
			t.Fatal("varelsen hörde inte vagnen")
		}
		if !slices.ContainsFunc(v.Hojd, func(h hojd) bool { return h.Kort.Bild == "vagn" }) {
			t.Fatalf("inget kort för gruvbanan: %+v", v.Hojd)
		}
		// Tillbaka vid nedfarten står ingen vagn.
		topp, _ := dj.nedfarten(c)
		v.X, v.Y = topp[0], topp[1]
		if w.paBana(v) != "upp_tom" || l.akNer(0, v, c, 50) {
			t.Fatal("åkte ner utan vagn")
		}
	})
}

// TestVinschen: vid ändstationen vevar F (eller U) upp vagnen med
// vandraren i, och Esc avbryter utan att det vevade går förlorat. Vid
// nedfarten drar vinschen upp den tomma vagnen, och från ändstationen går
// en vagn som står överst att släppa ner.
func TestVinschen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var c [2]int
	var s station
	var topp [2]int
	var alla int
	k.Gor(func() {
		lugn(l)
		w := l.vand
		dj := w.djup
		v := w.V[0]
		start := [2]int{golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)}
		c = banaNara(t, dj, start[0], start[1]+dj.d.Nivaer.Band)
		topp, _ = dj.nedfarten(c)
		s, _ = dj.stationen(c)
		v.X, v.Y = topp[0], topp[1]
		if !l.akNer(0, v, c, 5) {
			t.Fatal("åkte inte ner")
		}
		lugn(l)
		alla = l.data.takter(l.data.Djupet.Gruvbanan.Vevning)
	})
	// Börja veva, och sluta efter en stund.
	onska(t, a, k, "ta")
	takter(k, 20)
	onska(t, a, k, "sta")
	takter(k, 1)
	vevat := gor(k, func() int {
		v := l.vand.V[0]
		if v.Vevar != nil {
			t.Fatal("vevar fortfarande efter Esc")
		}
		return l.vand.lage(c).Vevat
	})
	if vevat < 15 || vevat > 21 {
		t.Fatalf("vevade %d varv", vevat)
	}
	// U fortsätter där det slutade, och vandraren åker upp.
	onska(t, a, k, "upp")
	takter(k, alla-vevat+2)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		if [2]int{v.X, v.Y} != topp || v.Uppe || w.lageNere(c) {
			t.Fatalf("efter vinschen: (%d, %d), uppe %v, vagnen nere %v", v.X, v.Y, v.Uppe, w.lageNere(c))
		}
		if !slices.ContainsFunc(v.Hojd, func(h hojd) bool { return h.Kort.Rubrik == l.data.Text("kort_gruvbanan_upp") }) {
			t.Fatal("inget kort för åkturen upp")
		}
		// Vagnen står nere igen, och vandraren vid nedfarten.
		w.lage(c).Nere = true
		if w.paBana(v) != "upp_tom" {
			t.Fatalf("vid nedfarten utan vagn: %q", w.paBana(v))
		}
	})
	onska(t, a, k, "ta")
	takter(k, alla+2)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		if w.lageNere(c) || [2]int{v.X, v.Y} != topp || w.paBana(v) != "ner" {
			t.Fatal("vinschen drog inte upp den tomma vagnen")
		}
		// Vid ändstationen när vagnen står överst släpper F ner den.
		v.X, v.Y = s.P[0], s.P[1]
		lugn(l)
		if w.paBana(v) != "slapp" {
			t.Fatalf("vid ändstationen utan vagn: %q", w.paBana(v))
		}
	})
	onska(t, a, k, "ta")
	takter(k, l.data.takter(l.data.Djupet.Gruvbanan.Slapp)+2)
	if !gor(k, func() bool { return l.vand.lageNere(c) }) {
		t.Fatal("vagnen kom inte ner")
	}
}

// TestVagnIVarjeKvarter: på nivåerna i kvarter_nivaer har nästan varje
// kvarter en nedfart (docs/provspelet-6.md, fynd 2).
func TestVagnIVarjeKvarter(t *testing.T) {
	d := provdata(t, "sv")
	k, band := d.Djupet.Nivaer.Kvarter, d.Djupet.Nivaer.Band
	kvarter, med := 0, 0
	for fro := uint64(1); fro <= 3; fro++ {
		dj := nyttDjup(fro, utanRam(&d.Djupet), motesStandard)
		for _, n := range d.Djupet.Gruvbanan.KvarterNivaer {
			for by := -1; by <= 1; by++ {
				for bx := -2; bx <= 1; bx++ {
					kvarter++
					for i := range k * k {
						cx, cy := bx*k+i%k, (n-1)*band+by*k+i/k
						if dj.arKvarterBana(cx, cy) && dj.Chunk(cx, cy).Bana != nil {
							med++
							break
						}
					}
				}
			}
		}
	}
	if med*10 < kvarter*9 {
		t.Fatalf("bara %d av %d kvarter har en nedfart", med, kvarter)
	}
}

// TestSkramlet: vandraren hör bara en nedfart i taget, den närmaste, och
// nästa först när hen har sett den (docs/provspelet-6.md, fynd 2).
func TestSkramlet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	rader := gor(k, func() []int {
		v := l.vand.V[0]
		var ut []int
		for range 5 {
			l.horSkrammel(0, v)
			ut = append(ut, len(v.Skrammel))
		}
		if len(v.Skrammel) > 0 {
			v.Nedfarter = append(v.Nedfarter, v.Skrammel[0])
			l.horSkrammel(0, v)
			ut = append(ut, len(v.Skrammel))
		}
		return ut
	})
	if len(rader) == 0 || rader[0] != 1 || rader[4] != 1 {
		t.Fatalf("skramlet hördes %v gånger", rader)
	}
}

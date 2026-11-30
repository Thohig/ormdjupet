package main

import (
	"slices"
	"testing"
)

// provdjupMedPlatser är ett djup där platserna kommer ofta.
func provdjupMedPlatser(t *testing.T, fro uint64, chans float64) *Djup {
	t.Helper()
	d := provdata(t, "sv")
	dj := nyttDjup(fro, &d.Djupet, "ibland")
	p := d.Platser
	p.Chans = chans
	dj.platser = &p
	dj.skatter = &d.Skatter
	return dj
}

// TestPlatserna: varje plats kommer, ligger mitt i chunken, aldrig i en
// ingångschunk eller bredvid en annan, chunken hänger ihop, och inget som
// lottas ligger innanför platsen.
func TestPlatserna(t *testing.T) {
	sedda := map[string]int{}
	for fro := uint64(1); fro <= 12; fro++ {
		dj := provdjupMedPlatser(t, fro, 0.3)
		n := dj.n
		for cy := -12; cy <= 12; cy++ {
			for cx := -12; cx <= 12; cx++ {
				c := dj.Chunk(cx, cy)
				p := c.Plats
				if p == nil {
					continue
				}
				sedda[p.ID]++
				if dj.arIngang(cx, cy) {
					t.Fatalf("frö %d: en plats i ingångschunken", fro)
				}
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if (dx != 0 || dy != 0) && dj.Chunk(cx+dx, cy+dy).Plats != nil {
							t.Fatalf("frö %d: platser i två grannar vid %d,%d", fro, cx, cy)
						}
					}
				}
				if p.X < 3 || p.Y < 3 || p.X+p.W > n-3 || p.Y+p.H > n-3 {
					t.Fatalf("%s ligger för nära kanten: %+v", p.ID, p)
				}
				b := &bygget{n: n, rutor: c.Rutor}
				if !b.hangerIhop() {
					t.Fatalf("frö %d, chunk %d,%d med %s hänger inte ihop", fro, cx, cy, p.ID)
				}
				i := func(x, y int) bool { return x >= p.X && y >= p.Y && x < p.X+p.W && y < p.Y+p.H }
				for _, e := range c.Varelser {
					if i(e.X, e.Y) {
						t.Fatalf("en varelse börjar i %s", p.ID)
					}
				}
				for _, f := range c.Fallor {
					if i(f.X, f.Y) {
						t.Fatalf("en fälla ligger i %s", p.ID)
					}
				}
				for _, d := range c.Dekor {
					typ := dj.platser.Typer[slices.IndexFunc(dj.platser.Typer, func(x Platstyp) bool { return x.ID == p.ID })]
					egen := false
					for _, v := range typ.Dekor {
						egen = egen || v == d.Typ
					}
					if i(d.X, d.Y) && !egen {
						t.Fatalf("dekoren %s ligger i %s", d.Typ, p.ID)
					}
				}
			}
		}
	}
	for _, typ := range provdata(t, "sv").Platser.Typer {
		if sedda[typ.ID] == 0 {
			t.Fatalf("platsen %s kom aldrig: %v", typ.ID, sedda)
		}
	}
}

// TestPlatsernaArSamma: samma frö ger samma platser i vilken ordning
// chunkarna än byggs.
func TestPlatsernaArSamma(t *testing.T) {
	a, b := provdjupMedPlatser(t, 7, 0.3), provdjupMedPlatser(t, 7, 0.3)
	for cy := -6; cy <= 6; cy++ {
		for cx := -6; cx <= 6; cx++ {
			a.Chunk(cx, cy)
		}
	}
	for cy := 6; cy >= -6; cy-- {
		for cx := 6; cx >= -6; cx-- {
			pa, pb := a.Chunk(cx, cy).Plats, b.Chunk(cx, cy).Plats
			if (pa == nil) != (pb == nil) || pa != nil && *pa != *pb || string(a.Chunk(cx, cy).Rutor) != string(b.Chunk(cx, cy).Rutor) {
				t.Fatalf("chunk %d,%d blev olika", cx, cy)
			}
		}
	}
}

func TestVridningen(t *testing.T) {
	r := []string{"ab", "cd", "ef"}
	g := vrid(r, 1, false)
	if len(g) != 2 || len(g[0]) != 3 || string(g[0]) != "eca" || string(g[1]) != "fdb" {
		t.Fatalf("vriden: %q", g)
	}
	if g := vrid(r, 0, true); string(g[0]) != "ba" {
		t.Fatalf("speglad: %q", g)
	}
}

// platsRunt lägger en plats på 5 × 5 rutor runt vandrarens ruta, i hens
// chunk.
func platsRunt(l *lobby, v *vandrare) (*ChunkPlats, string) {
	dj := l.vand.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	p := &ChunkPlats{ID: "brunnen", X: v.X - cx*n - 2, Y: v.Y - cy*n - 2, W: 5, H: 5}
	dj.Chunk(cx, cy).Plats = p
	return p, chunkNyckel(cx, cy)
}

func TestLoggenSagerPlatsen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		_, nyckel := platsRunt(l, v)
		rader := len(l.logg)
		l.loggaPlatser()
		l.loggaPlatser()
		if len(l.logg) != rader+1 || l.logg[len(l.logg)-1].Plats != "brunnen" || !slices.Contains(v.Platser, nyckel) {
			t.Fatalf("loggen: %+v, platserna %v", l.logg[rader:], v.Platser)
		}
		if p := l.vand.djup.platsVid(v.X, v.Y); p == nil || p.ID != "brunnen" {
			t.Fatal("platsVid hittar inte platsen")
		}
		if l.vand.djup.platsVid(v.X+3, v.Y) != nil {
			t.Fatal("platsVid hittar platsen utanför den")
		}
		if namn := l.data.platsNamn("brunnen"); namn != "den sjunkna brunnen" {
			t.Fatalf("namnet: %q", namn)
		}
	})
}

func TestAIVantarVidPlatsen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 1)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		v.Personlighet = "nyfiken"
		_, nyckel := platsRunt(l, v)
		// Har den inte sett platsen bryr den sig inte om den.
		if o := w.aiPlats(k, v, l.data); o != "" {
			t.Fatalf("AI:n gick till en plats den inte har sett: %q", o)
		}
		v.Platser = []string{nyckel}
		if o := w.aiPlats(k, v, l.data); o != "sta" || v.aiVantaTill <= k.Takt() {
			t.Fatalf("AI:n mitt på platsen: %q", o)
		}
		if o := w.aiPlats(k, v, l.data); o != "" {
			t.Fatalf("AI:n väntade två gånger vid samma plats: %q", o)
		}
		// Efter mötet väntar den inte vid platser.
		v.aiPlatser, w.Motet = nil, 5
		if o := w.aiPlats(k, v, l.data); o != "" {
			t.Fatalf("AI:n väntade efter mötet: %q", o)
		}
	})
}

package main

import (
	"testing"
	"time"
)

func provdjup(t *testing.T, fro uint64, mote string) *Djup {
	t.Helper()
	return nyttDjup(fro, &provdata(t, "sv").Djupet, mote)
}

func TestSammaFroGerSammaChunkIVilkenOrdningSomHelst(t *testing.T) {
	a, b := provdjup(t, 4711, "ibland"), provdjup(t, 4711, "ibland")
	for cy := -2; cy <= 2; cy++ {
		for cx := -6; cx <= 6; cx++ {
			a.Chunk(cx, cy)
		}
	}
	for cy := 2; cy >= -2; cy-- {
		for cx := 6; cx >= -6; cx-- {
			if string(b.Chunk(cx, cy).Rutor) != string(a.Chunk(cx, cy).Rutor) {
				t.Fatalf("chunk %d,%d blev olika", cx, cy)
			}
		}
	}
	c := provdjup(t, 4712, "ibland")
	if string(c.Chunk(2, 3).Rutor) == string(a.Chunk(2, 3).Rutor) {
		t.Fatal("två frön gav samma chunk")
	}
}

// overgangar räknar rutorna där man kan gå från chunken till grannen
// österut (ost) eller söderut.
func overgangar(dj *Djup, cx, cy int, ost bool) int {
	n, antal := dj.n, 0
	for i := range n {
		var a, b [2]int
		if ost {
			a, b = [2]int{cx*n + n - 1, cy*n + i}, [2]int{(cx + 1) * n, cy*n + i}
		} else {
			a, b = [2]int{cx*n + i, cy*n + n - 1}, [2]int{cx*n + i, (cy + 1) * n}
		}
		if dj.Gangbar(a[0], a[1]) && dj.Gangbar(b[0], b[1]) {
			antal++
		}
	}
	return antal
}

func TestGrannarnaArOverensOmPortarna(t *testing.T) {
	for fro := uint64(1); fro <= 20; fro++ {
		dj := provdjup(t, fro, "ibland")
		for cy := -3; cy <= 3; cy++ {
			for cx := dj.ingangX[0] - 2; cx <= dj.ingangX[1]+2; cx++ {
				// Varje kant utom rämnan har minst en väg över, och varje
				// golvruta på en kant har golv på andra sidan eller vägg i
				// sin egen chunk bakom sig.
				if cx != dj.ramna-1 && overgangar(dj, cx, cy, true) == 0 {
					t.Fatalf("frö %d: ingen väg österut från %d,%d", fro, cx, cy)
				}
				if overgangar(dj, cx, cy, false) == 0 {
					t.Fatalf("frö %d: ingen väg söderut från %d,%d", fro, cx, cy)
				}
			}
		}
	}
}

// TestAllaPortarNarVarandra: inom en chunk når man alla öppningar mot
// grannarna från varandra.
func TestAllaPortarNarVarandra(t *testing.T) {
	for fro := uint64(1); fro <= 30; fro++ {
		dj := provdjup(t, fro, "ofta")
		for cy := -3; cy <= 3; cy++ {
			for cx := dj.ingangX[0] - 1; cx <= dj.ingangX[1]+1; cx++ {
				c := dj.Chunk(cx, cy)
				n := dj.n
				var kant [][2]int
				for i := range n {
					for _, p := range [][2]int{{i, 0}, {i, n - 1}, {0, i}, {n - 1, i}} {
						if gangbar(c.Rutor[p[1]*n+p[0]]) {
							kant = append(kant, p)
						}
					}
				}
				if len(kant) == 0 {
					continue
				}
				nadd := map[[2]int]bool{kant[0]: true}
				ko := [][2]int{kant[0]}
				for len(ko) > 0 {
					p := ko[0]
					ko = ko[1:]
					for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						q := [2]int{p[0] + d[0], p[1] + d[1]}
						if q[0] >= 0 && q[1] >= 0 && q[0] < n && q[1] < n && !nadd[q] && gangbar(c.Rutor[q[1]*n+q[0]]) {
							nadd[q] = true
							ko = append(ko, q)
						}
					}
				}
				for _, p := range kant {
					if !nadd[p] {
						t.Fatalf("frö %d, chunk %d,%d (%s): porten %v nås inte", fro, cx, cy, c.Sort, p)
					}
				}
			}
		}
	}
}

func TestRamnanKorsasBaraVidOppnaKorsningar(t *testing.T) {
	for fro := uint64(1); fro <= 30; fro++ {
		dj := provdjup(t, fro, "ofta")
		for cy := -12; cy <= 12; cy++ {
			k := dj.korsning(cy)
			n := overgangar(dj, dj.ramna-1, cy, true)
			oppen := k.finns && k.ruta == rutaGolv
			if oppen && n != 1 || !oppen && n != 0 {
				t.Fatalf("frö %d rad %d: %d vägar över rämnan, korsningen %+v", fro, cy, n, k)
			}
		}
	}
}

func TestIngangarna(t *testing.T) {
	d := provdata(t, "sv").Djupet
	for fro := uint64(1); fro <= 50; fro++ {
		mote := moteslagen[fro%uint64(len(moteslagen))]
		dj := nyttDjup(fro, &d, mote)
		avst := dj.ingangX[1] - dj.ingangX[0]
		if a := d.Motet[mote].IngangarAvstand; avst < a[0] || avst > a[1] {
			t.Fatalf("frö %d (%s): ingångarna ligger %d chunks isär", fro, mote, avst)
		}
		if !(dj.ingangX[0] < dj.ramna && dj.ramna <= dj.ingangX[1]) {
			t.Fatalf("frö %d: rämnan ligger inte mellan ingångarna", fro)
		}
		for nr := range 2 {
			g := dj.Ingang(nr)
			if dj.Ruta(g[0], g[1]) != rutaTrappa {
				t.Fatalf("frö %d: ingång %d är inte en trappa", fro, nr)
			}
		}
	}
}

func TestSakerKorsningNara(t *testing.T) {
	d := provdata(t, "sv").Djupet
	for _, mote := range []string{"ibland", "ofta"} {
		s := d.Motet[mote].SakerInom
		for fro := uint64(1); fro <= 200; fro++ {
			dj := nyttDjup(fro, &d, mote)
			finns := false
			for cy := -s; cy <= s; cy++ {
				if k := dj.korsning(cy); k.finns && k.ruta == rutaGolv {
					finns = true
				}
			}
			if !finns {
				t.Fatalf("%s, frö %d: ingen öppen korsning inom %d rader", mote, fro, s)
			}
		}
	}
}

func TestMotesletStyrKorsningarna(t *testing.T) {
	d := provdata(t, "sv").Djupet
	oppna := map[string]int{}
	for _, mote := range moteslagen {
		for fro := uint64(1); fro <= 20; fro++ {
			dj := nyttDjup(fro, &d, mote)
			for cy := -50; cy <= 50; cy++ {
				if k := dj.korsning(cy); k.finns && k.ruta == rutaGolv {
					oppna[mote]++
				}
			}
		}
	}
	if !(oppna["sallan"] < oppna["ibland"] && oppna["ibland"] < oppna["ofta"]) {
		t.Fatalf("öppna korsningar: %v", oppna)
	}
}

func TestEnChunkGarFortAttBygga(t *testing.T) {
	dj := provdjup(t, 9, "ibland")
	borjan := time.Now()
	for cx := range 20 {
		for cy := range 10 {
			dj.Chunk(cx+40, cy)
		}
	}
	if per := time.Since(borjan) / 200; per > 5*time.Millisecond {
		t.Fatalf("en chunk tar %s", per)
	}
}

func TestFacklornaSitterPaMurarMotGolv(t *testing.T) {
	antal := 0
	for fro := uint64(1); fro <= 20; fro++ {
		dj := provdjup(t, fro, "ibland")
		for cy := -2; cy <= 2; cy++ {
			for cx := dj.ingangX[0] - 1; cx <= dj.ingangX[1]+1; cx++ {
				c := dj.Chunk(cx, cy)
				n := dj.n
				for i, f := range c.Facklor {
					antal++
					if c.Sort != sortSalar {
						t.Fatalf("en fackla i %s", c.Sort)
					}
					if c.Rutor[f[1]*n+f[0]] != rutaVagg {
						t.Fatalf("fackla %v sitter inte på en mur", f)
					}
					fx, fy := f[0], f[1]+1
					if f[2] == facklaOster {
						fx, fy = f[0]+1, f[1]
					}
					if !gangbar(c.Rutor[fy*n+fx]) {
						t.Fatalf("fackla %v har inget golv framför sig", f)
					}
					for _, g := range c.Facklor[:i] {
						if abs(g[0]-f[0])+abs(g[1]-f[1]) <= 1 {
							t.Fatalf("två facklor bredvid varandra, %v och %v", g, f)
						}
					}
				}
			}
		}
	}
	if antal == 0 {
		t.Fatal("inga facklor alls")
	}
}

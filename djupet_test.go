package main

import (
	"testing"
	"time"
)

func provdjup(t *testing.T, fro uint64, mote string) *Djup {
	t.Helper()
	return nyttDjup(fro, utanRam(&provdata(t, "sv").Djupet), mote)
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
				// Varje kant har minst en väg över.
				if overgangar(dj, cx, cy, true) == 0 {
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

// TestStangdaPortar: en stängd port står bara på en kant som också har en
// öppen, och det finns stängda portar av alla sorter.
func TestStangdaPortar(t *testing.T) {
	sorter := map[byte]int{}
	for fro := uint64(1); fro <= 30; fro++ {
		dj := provdjup(t, fro, "ibland")
		for cy := -6; cy <= 6; cy++ {
			for cx := -6; cx <= 6; cx++ {
				for _, ost := range []bool{true, false} {
					stangda := 0
					for _, p := range dj.kantportar(cx, cy, ost) {
						if p.ruta != rutaGolv {
							stangda++
							sorter[p.ruta]++
						}
					}
					if stangda > 0 && overgangar(dj, cx, cy, ost) == 0 {
						t.Fatalf("frö %d, %d,%d: en stängd port utan en öppen bredvid", fro, cx, cy)
					}
				}
			}
		}
	}
	for _, r := range []byte{rutaRas, rutaGaller, rutaDold} {
		if sorter[r] == 0 {
			t.Fatalf("ingen stängd port av sorten %q: %v", r, sorter)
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
		rader := abs(dj.ingangY[1] - dj.ingangY[0])
		if r := d.Motet[mote].IngangarRader; dj.ingangY[0] != 0 || rader < r[0] || rader > r[1] {
			t.Fatalf("frö %d (%s): ingångarna ligger på raderna %v", fro, mote, dj.ingangY)
		}
		for nr := range 2 {
			g := dj.Ingang(nr)
			if dj.Ruta(g[0], g[1]) != rutaTrappa {
				t.Fatalf("frö %d: ingång %d är inte en trappa", fro, nr)
			}
		}
	}
}

// TestVagMellanIngangarna: i alla mötesläget går det att gå från den ena
// ingången till den andra.
func TestVagMellanIngangarna(t *testing.T) {
	d := provdata(t, "sv").Djupet
	for _, mote := range moteslagen {
		for fro := uint64(1); fro <= 15; fro++ {
			dj := nyttDjup(fro, &d, mote)
			cx0, cy0, cx1, cy1 := dj.kartomrade(3)
			n := dj.n
			if dj.vaglangd(dj.Ingang(0), dj.Ingang(1), cx0*n, cy0*n, (cx1+1)*n-1, (cy1+1)*n-1) < 0 {
				t.Fatalf("%s, frö %d: ingen väg mellan ingångarna", mote, fro)
			}
		}
	}
}

// TestMotesletStyrAvstandet: ingångarna ligger längre isär ju sällsyntare
// mötena ska vara.
func TestMotesletStyrAvstandet(t *testing.T) {
	d := provdata(t, "sv").Djupet
	summa := map[string]int{}
	for _, mote := range moteslagen {
		for fro := uint64(1); fro <= 50; fro++ {
			dj := nyttDjup(fro, &d, mote)
			a, b := dj.Ingang(0), dj.Ingang(1)
			summa[mote] += avstand(a, b)
		}
	}
	if !(summa["sallan"] > summa["ibland"] && summa["ibland"] > summa["ofta"]) {
		t.Fatalf("avstånden: %v", summa)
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

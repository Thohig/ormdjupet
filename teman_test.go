package main

import (
	"math/rand/v2"
	"testing"
)

func TestTematArDetsammaIVilkenOrdningSomHelst(t *testing.T) {
	a, b := provdjup(t, 4711, "ibland"), provdjup(t, 4711, "ibland")
	for cy := -8; cy <= 8; cy++ {
		for cx := -8; cx <= 8; cx++ {
			a.Chunk(cx, cy)
		}
	}
	for cy := 8; cy >= -8; cy-- {
		for cx := 8; cx >= -8; cx-- {
			if b.Chunk(cx, cy).Tema != a.Chunk(cx, cy).Tema {
				t.Fatalf("chunk %d,%d fick olika teman", cx, cy)
			}
		}
	}
}

func TestTemanaFoljerAvstandet(t *testing.T) {
	d := provdata(t, "sv").Djupet
	forsta := d.Teman[0].ID
	nara, langt := map[string]int{}, map[string]int{}
	for fro := uint64(1); fro <= 20; fro++ {
		dj := nyttDjup(fro, &d, "ibland")
		for nr := range 2 {
			g := dj.Ingang(nr)
			if c := dj.Chunk(golvdiv(g[0], dj.n), golvdiv(g[1], dj.n)); c.Tema != forsta || c.Sort != sortSalar {
				t.Fatalf("frö %d: ingången har temat %s (%s)", fro, c.Tema, c.Sort)
			}
		}
		for cy := -14; cy <= 14; cy++ {
			for cx := -14; cx <= 14; cx++ {
				switch a := dj.Avstand(cx, cy); {
				case a == 0:
					nara[dj.temaFor(cx, cy).ID]++
				case a >= 9:
					langt[dj.temaFor(cx, cy).ID]++
				}
			}
		}
	}
	if len(nara) != 1 || nara[forsta] == 0 {
		t.Fatalf("nära ingångarna: %v", nara)
	}
	for _, tm := range d.Teman {
		if langt[tm.ID] == 0 && tm.ID != forsta {
			t.Fatalf("temat %s kom aldrig långt bort: %v", tm.ID, langt)
		}
	}
	if langt[forsta]*4 > langt["grottorna"] {
		t.Fatalf("långt bort är det mest salar: %v", langt)
	}
}

// TestAllaRutorHangerIhop: i varje chunk, i alla teman och rumsformer, når
// man varje ruta man kan gå på från varje annan.
func TestAllaRutorHangerIhop(t *testing.T) {
	sett := map[string]bool{}
	for fro := uint64(1); fro <= 6; fro++ {
		dj := provdjup(t, fro, "ibland")
		n := dj.n
		for cy := -10; cy <= 10; cy++ {
			for cx := -10; cx <= 10; cx++ {
				c := dj.Chunk(cx, cy)
				sett[c.Tema] = true
				var forsta [2]int
				antal := 0
				for i, r := range c.Rutor {
					if gangbar(r) {
						if antal == 0 {
							forsta = [2]int{i % n, i / n}
						}
						antal++
					}
				}
				if antal == 0 {
					continue
				}
				nadd := map[[2]int]bool{forsta: true}
				ko := [][2]int{forsta}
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
				if len(nadd) != antal {
					t.Fatalf("frö %d, chunk %d,%d (%s, %s): %d av %d rutor hänger ihop", fro, cx, cy, c.Tema, c.Sort, len(nadd), antal)
				}
			}
		}
	}
	for _, tm := range provdata(t, "sv").Djupet.Teman {
		if !sett[tm.ID] {
			t.Fatalf("temat %s provades inte", tm.ID)
		}
	}
}

func TestRumsformerna(t *testing.T) {
	d := provdata(t, "sv").Djupet
	for _, form := range rumsformer {
		for i := range 50 {
			r := rand.New(rand.NewPCG(uint64(i), 9))
			f, w, h := lottaRum(r, d.Salar, map[string]float64{form: 1})
			if (form == "kors" || form == "pelare") && f != form && w >= 7 && h >= 7 {
				t.Fatalf("%s blev %s fast rummet är %d × %d", form, f, w, h)
			}
			if form == "orter" && min(w, h) > 3 {
				t.Fatalf("en ort är %d × %d", w, h)
			}
			b := &bygget{n: 32, rutor: make([]byte, 32*32), r: r}
			for j := range b.rutor {
				b.rutor[j] = rutaVagg
			}
			o := rum{4, 4, min(w, 24), min(h, 24), f}
			b.gravRum(o)
			b.efterRum(o)
			if b.at(o.x+o.w/2, o.y+o.h/2) != rutaGolv && f != "pelare" {
				t.Fatalf("%s: mitten är inte golv", f)
			}
		}
	}
}

func TestDekorenLiggerRatt(t *testing.T) {
	typer := map[string]bool{}
	for fro := uint64(1); fro <= 6; fro++ {
		dj := provdjup(t, fro, "ibland")
		n := dj.n
		for cy := -8; cy <= 8; cy++ {
			for cx := -8; cx <= 8; cx++ {
				c := dj.Chunk(cx, cy)
				upptagen := map[[2]int]string{}
				for _, k := range c.Kistor {
					upptagen[[2]int{k[0], k[1]}] = "en kista"
				}
				for _, l := range c.Losa {
					upptagen[l] = "en lös fackla"
				}
				for _, f := range c.Fallor {
					upptagen[[2]int{f.X, f.Y}] = "en fälla"
				}
				for _, f := range c.Facklor {
					upptagen[[2]int{f[0], f[1]}] = "en fackla"
				}
				for _, d := range c.Dekor {
					typer[d.Typ] = true
					p := [2]int{d.X, d.Y}
					if vad := upptagen[p]; vad != "" {
						t.Fatalf("frö %d, chunk %d,%d: %s ligger på %s", fro, cx, cy, d.Typ, vad)
					}
					upptagen[p] = d.Typ
					if d.X < 2 || d.Y < 2 || d.X >= n-2 || d.Y >= n-2 {
						t.Fatalf("%s ligger vid kanten (%d,%d)", d.Typ, d.X, d.Y)
					}
					r := c.Rutor[d.Y*n+d.X]
					if !d.Hog {
						if r != rutaGolv {
							t.Fatalf("den låga %s ligger på %q", d.Typ, r)
						}
						continue
					}
					fram := [2]int{d.X, d.Y + 1}
					if d.Hall == facklaOster {
						fram = [2]int{d.X + 1, d.Y}
					}
					if r != rutaVagg || c.Rutor[fram[1]*n+fram[0]] != rutaGolv {
						t.Fatalf("den höga %s står på %q utan golv framför", d.Typ, r)
					}
				}
			}
		}
	}
	// Dekoren som temana lottar kommer; platsernas egen kommer bara med
	// platserna (platser_test.go).
	for _, tm := range provdata(t, "sv").Djupet.Teman {
		for typ := range tm.Dekor.Typer {
			if !typer[typ] {
				t.Fatalf("dekoren %s kom aldrig", typ)
			}
		}
	}
}

func TestTematsVarelser(t *testing.T) {
	d := provdata(t, "sv")
	r := rand.New(rand.NewPCG(1, 2))
	faktor := map[string]float64{}
	for _, v := range d.Varelser.Typer {
		faktor[v.ID] = 0
	}
	faktor["krypare"] = 1
	for range 100 {
		if typ := lottaTyp(d.Varelser.Typer, 10, r, faktor); typ != "krypare" {
			t.Fatalf("lottade %s med faktorn 0", typ)
		}
	}
}

func TestLoggenSagerNyttTema(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		dj := l.vand.djup
		v := l.vand.V[0]
		n := dj.n
		l.loggaTeman()
		if len(v.Teman) != 1 {
			t.Fatalf("temana vid ingången: %v", v.Teman)
		}
		// En golvruta i en chunk med ett annat tema.
		for cy := -12; cy <= 12; cy++ {
			for cx := -12; cx <= 12; cx++ {
				c := dj.Chunk(cx, cy)
				if c.Tema == v.Teman[0] {
					continue
				}
				for i, r := range c.Rutor {
					if r == rutaGolv {
						v.X, v.Y = cx*n+i%n, cy*n+i/n
						rader := len(l.logg)
						l.loggaTeman()
						l.loggaTeman()
						// Varianten säger loggen efter temat (docs/rummen.md).
						vantade := 1
						if c.Variant != "" {
							vantade = 2
						}
						if len(l.logg) != rader+vantade || l.logg[rader].Tema != c.Tema || len(v.Teman) != 2 {
							t.Fatalf("loggen efter %s: %+v, temana %v", c.Tema, l.logg[rader:], v.Teman)
						}
						return
					}
				}
			}
		}
		t.Skip("inget annat tema nära med det här fröet")
	})
}

package main

import (
	"testing"

	"djupet/grund"
)

// TestUppgangarna: uppgångarna ligger på golv med golv runt om, aldrig i en
// ingångschunk eller bredvid en, aldrig i två grannar, inte i en plats och
// inte under något annat generatorn har lagt, och sorten följer temat.
func TestUppgangarna(t *testing.T) {
	d := provdata(t, "sv")
	antal, chunkar := 0, 0
	for fro := uint64(1); fro <= 8; fro++ {
		dj := provdjupMedPlatser(t, fro, d.Platser.Chans)
		f := d.Fallor
		dj.fallor = &f
		n := dj.n
		for cy := -10; cy <= 10; cy++ {
			for cx := -14; cx <= 14; cx++ {
				c := dj.Chunk(cx, cy)
				chunkar++
				u := c.Uppgang
				if u == nil {
					continue
				}
				antal++
				if dj.Avstand(cx, cy) < 2 {
					t.Fatalf("frö %d: en uppgång vid %d,%d, bredvid en ingång", fro, cx, cy)
				}
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if (dx != 0 || dy != 0) && dj.Chunk(cx+dx, cy+dy).Uppgang != nil {
							t.Fatalf("frö %d: uppgångar i två grannar vid %d,%d", fro, cx, cy)
						}
						if r := c.Rutor[(u.Y+dy)*n+u.X+dx]; r != rutaGolv {
							t.Fatalf("frö %d: uppgången vid %d,%d har %q bredvid sig", fro, cx, cy, r)
						}
					}
				}
				if s := d.Djupet.Uppgangar.Sorter[c.Tema]; u.Sort != s {
					t.Fatalf("frö %d: %s i %s, ska vara %s", fro, u.Sort, c.Tema, s)
				}
				if p := c.Plats; p != nil && u.X >= p.X && u.Y >= p.Y && u.X < p.X+p.W && u.Y < p.Y+p.H {
					t.Fatalf("frö %d: en uppgång i %s", fro, p.ID)
				}
				for _, k := range c.Kistor {
					if k[0] == u.X && k[1] == u.Y {
						t.Fatalf("frö %d: en kista på uppgången", fro)
					}
				}
				for _, l := range c.Losa {
					if l == [2]int{u.X, u.Y} {
						t.Fatalf("frö %d: en lös fackla på uppgången", fro)
					}
				}
				for _, f := range c.Fallor {
					if abs(f.X-u.X) <= 1 && abs(f.Y-u.Y) <= 1 {
						t.Fatalf("frö %d: en fälla vid uppgången", fro)
					}
				}
				for _, e := range c.Dekor {
					if e.X == u.X && e.Y == u.Y {
						t.Fatalf("frö %d: dekor på uppgången", fro)
					}
				}
				if dj.uppgangVid(cx*n+u.X, cy*n+u.Y) != u.Sort {
					t.Fatalf("frö %d: uppgangVid hittar inte uppgången", fro)
				}
			}
		}
	}
	t.Logf("%d uppgångar på %d chunks", antal, chunkar)
	// Ungefär en på sex till tio chunks (docs/natten.md, fråga 1).
	if antal*12 < chunkar || antal*4 > chunkar {
		t.Fatalf("%d uppgångar på %d chunks", antal, chunkar)
	}
}

// TestGaUppPaEnUppgang: man kan gå upp på den andras ingång och på en
// uppgång i djupet, och vägen hem är den närmaste man har sett.
func TestGaUppPaEnUppgang(t *testing.T) {
	k, l, a, b := provvandring(t)
	// a ställs på b:s ingång och går upp där.
	g := l.vand.djup.Ingang(1)
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y, v.FranX, v.FranY = g[0], g[1], g[0], g[1]
	})
	onska(t, a, k, "upp")
	takter(k, 1)
	if !vandrareNr(k, l, 0).Uppe {
		t.Fatal("a gick inte upp på den andras ingång")
	}
	// b ställs bredvid en uppgång i djupet och ser den.
	var u [2]int
	k.Gor(func() {
		dj := l.vand.djup
		for cx := 2; cx < 40 && u == [2]int{}; cx++ {
			for cy := -3; cy <= 3; cy++ {
				if c := dj.Chunk(cx, cy); c.Uppgang != nil {
					u = [2]int{cx*dj.n + c.Uppgang.X, cy*dj.n + c.Uppgang.Y}
					break
				}
			}
		}
		v := l.vand.V[1]
		v.X, v.Y, v.FranX, v.FranY = u[0]+1, u[1], u[0]+1, u[1]
	})
	if u == [2]int{} {
		t.Fatal("ingen uppgång hittades")
	}
	takter(k, 2)
	w := vandrareNr(k, l, 1)
	if w.hem(gor(k, func() *Djup { return l.vand.djup })) != u {
		t.Fatalf("vägen hem är %v, ska vara uppgången %v (%v)", w.hem(gor(k, func() *Djup { return l.vand.djup })), u, w.Uppgangar)
	}
	onska(t, b, k, "upp") // bredvid, inte på
	takter(k, 1)
	if vandrareNr(k, l, 1).Uppe {
		t.Fatal("b gick upp bredvid uppgången")
	}
	onska(t, b, k, "m:"+itoa(u[0])+","+itoa(u[1]))
	takter(k, 3*l.data.Takt.TakterPerSteg)
	onska(t, b, k, "upp")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s när båda är uppe", gor(k, k.Fas))
	}
}

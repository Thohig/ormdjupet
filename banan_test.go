package main

import "testing"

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
					if c.Tema != "gruvan" || dj.niva(cy) != niva {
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

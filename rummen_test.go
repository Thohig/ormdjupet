package main

import (
	"testing"
)

// provdjupMedRummen är ett djup med allt generatorn lägger ut.
func provdjupMedRummen(t *testing.T, d *Data, fro uint64) *Djup {
	t.Helper()
	dj := nyttDjup(fro, utanRam(&d.Djupet), "ibland")
	dj.platser, dj.skatter, dj.rummen, dj.varelser, dj.fallor = &d.Platser, &d.Skatter, &d.Rummen, &d.Varelser, &d.Fallor
	return dj
}

// TestRumsrollerna: varje roll och variant kommer, inredningen står där den
// ska, chunken hänger ihop, och reglerna gäller i rummen.
func TestRumsrollerna(t *testing.T) {
	d := provdata(t, "sv")
	roller, varianter := map[string]int{}, map[string]int{}
	for fro := uint64(1); fro <= 6; fro++ {
		dj := provdjupMedRummen(t, d, fro)
		n := dj.n
		for cy := -8; cy <= 8; cy++ {
			for cx := -12; cx <= 12; cx++ {
				c := dj.Chunk(cx, cy)
				if c.Variant != "" {
					varianter[c.Variant]++
				}
				b := &bygget{n: n, rutor: c.Rutor}
				if !b.hangerIhop() {
					t.Fatalf("frö %d: chunken %d,%d hänger inte ihop", fro, cx, cy)
				}
				for _, e := range c.Dekor {
					r := c.Rutor[e.Y*n+e.X]
					if e.Hog && r != rutaVagg || !e.Hog && r != rutaGolv {
						t.Fatalf("frö %d: %s står på %q i %d,%d", fro, e.Typ, r, cx, cy)
					}
				}
				for _, o := range c.Rum {
					roller[o.Roll]++
					if dj.arIngang(cx, cy) && o.X == n/2-d.Djupet.Ingangsrum/2 && o.Y == o.X {
						t.Fatalf("frö %d: ingångsrummet fick rollen %s", fro, o.Roll)
					}
					roll := d.rumsroll(o.Roll)
					inne := func(x, y int) bool { return x >= o.X && y >= o.Y && x < o.X+o.W && y < o.Y+o.H }
					if roll.Kista == 0 {
						for _, k := range c.Kistor {
							if inne(k[0], k[1]) {
								t.Fatalf("frö %d: en kista i %s", fro, o.Roll)
							}
						}
					}
					if roll.Varelser < 0 {
						for _, v := range c.Varelser {
							if inne(v.X, v.Y) {
								t.Fatalf("frö %d: en varelse i %s", fro, o.Roll)
							}
						}
					}
					// Inredningen finns i rummet.
					har := false
					for _, e := range c.Dekor {
						for _, ir := range roll.Inredning {
							har = har || e.Typ == ir.Typ && e.X >= o.X-1 && e.Y >= o.Y-1 && e.X <= o.X+o.W && e.Y <= o.Y+o.H
						}
					}
					// Rälsen till en nedfart kan gå genom rummet (banan.go).
					if !har && c.Bana == nil {
						t.Fatalf("frö %d: %s vid %d,%d har ingen inredning", fro, o.Roll, cx, cy)
					}
				}
			}
		}
	}
	for _, r := range d.Rummen.Roller {
		if roller[r.ID] == 0 {
			t.Errorf("rollen %s kom aldrig", r.ID)
		}
	}
	for _, tm := range d.Djupet.Teman {
		for _, v := range tm.Varianter {
			if varianter[v.ID] == 0 {
				t.Errorf("varianten %s kom aldrig", v.ID)
			}
		}
	}
	t.Logf("roller %v, varianter %v", roller, varianter)
}

// TestVariantenAndrar: varianten lägger sina siffror ovanpå temats och
// låter resten stå.
func TestVariantenAndrar(t *testing.T) {
	d := provdata(t, "sv")
	teman, err := byggTeman(&d.Djupet)
	if err != nil {
		t.Fatal(err)
	}
	for _, tm := range teman {
		for _, v := range tm.varianter {
			if v.ID != tm.ID || v.Chunks != tm.Chunks {
				t.Fatalf("%s: varianten %s ändrade temat eller sorten", tm.ID, v.variant)
			}
			switch v.variant {
			case "sjogrottan":
				if v.Terrang.Vatten.Chans != 1 || v.Terrang.Sprickor.Chans != tm.Terrang.Sprickor.Chans {
					t.Fatalf("sjögrottan: vattnet %g, sprickorna %g", v.Terrang.Vatten.Chans, v.Terrang.Sprickor.Chans)
				}
			case "katedralen":
				if v.grottor.VaggFranBorjan != 0.4 || v.grottor.MinstaGrotta != tm.grottor.MinstaGrotta {
					t.Fatalf("katedralen: %+v", v.grottor)
				}
			case "ruttna":
				if v.Dekor.Typer["jattesvamp"] != 0 || v.Dekor.Typer["rotter"] != tm.Dekor.Typer["rotter"] {
					t.Fatalf("ruttna: %v", v.Dekor.Typer)
				}
			}
		}
	}
}

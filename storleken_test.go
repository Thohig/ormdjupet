package main

import "testing"

// Nivåerna med en storlek (docs/storleken.md).

// TestRamen: varje nivå har en ram som är en tratt mot botten, med
// ingångarna innanför, och utanför den är bara berg, utan portar ut.
func TestRamen(t *testing.T) {
	d := provdata(t, "sv")
	nv := d.Djupet.Nivaer
	for fro := uint64(1); fro <= 15; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		for i := range 2 {
			if !dj.inom(dj.ingangX[i], dj.ingangY[i]) {
				t.Fatalf("frö %d: ingång %d ligger utanför ramen", fro, i)
			}
		}
		var forra ram
		for niva := range nv.Max {
			alla := dj.chunkarInom(niva)
			r, _ := dj.ramFor(niva)
			b := nv.Band
			if len(alla) == 0 || niva > 0 && (r.x0 < forra.x0 || r.x1 > forra.x1 || r.y0 < forra.y0+b || r.y1 > forra.y1+b) {
				t.Fatalf("frö %d nivå %d: ramen %+v ligger inte under ramen ovanför %+v", fro, niva+1, r, forra)
			}
			forra = r
			n := dj.n
			for _, k := range alla {
				for _, s := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					ox, oy := k[0]+s[0], k[1]+s[1]
					if dj.inom(ox, oy) {
						continue
					}
					c := dj.Chunk(ox, oy)
					if c.Sort != sortBerg {
						t.Fatalf("frö %d: chunken %d,%d utanför ramen är %s", fro, ox, oy, c.Sort)
					}
					// Kanten mot berget är mur hela vägen.
					in := dj.Chunk(k[0], k[1])
					for j := range n {
						x, y := j, 0
						switch s {
						case [2]int{1, 0}:
							x, y = n-1, j
						case [2]int{-1, 0}:
							x, y = 0, j
						case [2]int{0, 1}:
							x, y = j, n-1
						}
						if r := in.Rutor[y*n+x]; r != rutaVagg {
							t.Fatalf("frö %d: en port ut i berget från %v (%c)", fro, k, r)
						}
					}
				}
			}
		}
	}
}

// TestTratten: allt som leder ner landar innanför nivån därnere: trappan
// upp under varje trappa ner, och ändstationen under varje nedfart. Varje
// nivå utom botten har minst minst_ner trappor ner, och botten har ett
// hjärta, mitt i.
func TestTratten(t *testing.T) {
	d := provdata(t, "sv")
	nv := d.Djupet.Nivaer
	for fro := uint64(1); fro <= 15; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		dj.platser, dj.framlingar = &d.Platser, &d.Framlingarna
		for niva := range nv.Max {
			trappor, hjartan, platser, handlare := 0, 0, 0, 0
			for _, k := range dj.chunkarInom(niva) {
				if dj.arNer(k[0], k[1]) {
					trappor++
					if !dj.inom(k[0], k[1]+nv.Band) || !dj.arAnkomst(k[0], k[1]+nv.Band) {
						t.Fatalf("frö %d: trappan ner %v leder inte till en trappa upp innanför", fro, k)
					}
				}
				if dj.arBotten(k[0], k[1]) {
					hjartan++
					if k != dj.mitt(niva) || dj.arAnkomst(k[0], k[1]) {
						t.Fatalf("frö %d: hjärtat %v ligger inte mitt på botten", fro, k)
					}
				}
				c := dj.Chunk(k[0], k[1])
				platser += boolInt(c.Plats != nil)
				if f := c.Framling; f != nil && d.Framlingarna.typ(f.Typ).Sort == "handlare" {
					handlare++
				}
				if b := c.Bana; b != nil {
					if _, ok := dj.stationen(k); !ok || !dj.inom(k[0], k[1]+b.Steg*nv.Band) {
						t.Fatalf("frö %d: nedfarten %v har ingen ändstation innanför", fro, k)
					}
				}
			}
			if niva < nv.Max-1 && trappor < nv.MinstNer {
				t.Fatalf("frö %d nivå %d: %d trappor ner", fro, niva+1, trappor)
			}
			if want := boolInt(niva == nv.Max-1); hjartan != want {
				t.Fatalf("frö %d nivå %d: %d hjärtan", fro, niva+1, hjartan)
			}
			// Varje nivå har ett landmärke (botten har hjärtat) och en
			// handelsresande.
			if platser < nv.MinstLandmarken || handlare != nv.MinstHandlare {
				t.Fatalf("frö %d nivå %d: %d landmärken och %d handelsresande", fro, niva+1, platser, handlare)
			}
		}
	}
}

// TestNivanHangerIhop: från där man kommer in på en nivå når man varje
// golvruta, varje trappa ner och hjärtat, när de stängda portarna räknas
// som öppna.
func TestNivanHangerIhop(t *testing.T) {
	d := provdata(t, "sv")
	nv := d.Djupet.Nivaer
	for fro := uint64(1); fro <= 6; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		for niva := range nv.Max {
			alla := dj.chunkarInom(niva)
			start := dj.Ingang(0)
			if niva > 0 {
				for _, k := range alla {
					if dj.arAnkomst(k[0], k[1]) {
						start = dj.mitten(k[0], k[1])
						break
					}
				}
			}
			nadd := dj.nas(start, niva)
			for _, k := range alla {
				c := dj.Chunk(k[0], k[1])
				for i, r := range c.Rutor {
					p := [2]int{k[0]*dj.n + i%dj.n, k[1]*dj.n + i/dj.n}
					if gangbar(r) && !nadd[p] {
						t.Fatalf("frö %d nivå %d: rutan %v (%c) går inte att nå från %v", fro, niva+1, p, r, start)
					}
				}
			}
		}
	}
}

// nas ger rutorna på nivån som går att nå från start, genom de stängda
// portarna och över klyftorna och det djupa vattnet, som broarna och
// kroken tar en över.
func (dj *Djup) nas(start [2]int, niva int) map[[2]int]bool {
	gar := func(r byte) bool {
		return gangbar(r) || r == rutaRas || r == rutaGaller || r == rutaDold || r == rutaKlyfta || r == rutaDjupt
	}
	nadd := map[[2]int]bool{start: true}
	ko := [][2]int{start}
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		for _, s := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + s[0], p[1] + s[1]}
			if nadd[q] || dj.nivaFor(q[1]) != niva || !gar(dj.Ruta(q[0], q[1])) {
				continue
			}
			nadd[q] = true
			ko = append(ko, q)
		}
	}
	return nadd
}

package main

// Simuleringen av djupet (go run . -simulera 500 -mote ibland): bygger
// djupet för många frön i följd och skriver hur det blev, så att siffrorna
// i data/djupet.json går att pröva utan att spela (docs/generatorn.md).

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

// djupresultat är hur ett frö blev.
type djupresultat struct {
	vag     int            // kortaste vägen mellan ingångarna i rutor, -1 utan väg inom området
	golv    float64        // andel golv
	teman   map[string]int // chunks i varje tema
	platser int            // landmärken (platser.go)
	vatten  float64        // andel av rutorna man kan gå på som är grunt vatten, och djupt räknat på samma sätt
	djupt   float64
	klyftor float64 // klyftor, räknat på samma sätt
	grottor float64 // andel chunks som är grottor
	// roller och varianter är rummen i varje roll och chunkarna i varje
	// variant (rummen.go).
	roller, varianter map[string]int
}

// simuleraDjupet bygger djupet för antal frön från fro och skriver
// sammanfattningen.
func simuleraDjupet(d *Djupdata, platser *Platsdata, rummen *Rumdata, mote string, antal int, fro uint64, rader int, ut io.Writer) {
	var res []djupresultat
	chunks := 0
	borjan := time.Now()
	for i := range antal {
		dj := nyttDjup(fro+uint64(i), d, mote)
		dj.platser, dj.rummen = platser, rummen
		res = append(res, dj.matt(rader))
		chunks += len(dj.chunks)
	}
	tid := time.Since(borjan)

	fmt.Fprintf(ut, "%d frön från %d, mötesläget %s, %d rader åt varje håll.\n", antal, fro, mote, rader)
	var vagar []int
	utanVag := 0
	golv, grottor, vatten, djupt, klyftor := 0.0, 0.0, 0.0, 0.0, 0.0
	teman := map[string]int{}
	platserna := 0
	roller, varianter := map[string]int{}, map[string]int{}
	for _, r := range res {
		for k, a := range r.roller {
			roller[k] += a
		}
		for k, a := range r.varianter {
			varianter[k] += a
		}
		platserna += r.platser
		for t, a := range r.teman {
			teman[t] += a
		}
		if r.vag < 0 {
			utanVag++
		} else {
			vagar = append(vagar, r.vag)
		}
		golv += r.golv
		grottor += r.grottor
		vatten += r.vatten
		djupt += r.djupt
		klyftor += r.klyftor
	}
	fmt.Fprintf(ut, "Väg mellan ingångarna: %d av %d. %s rutor.\n", len(vagar), antal, spann(vagar))
	fmt.Fprintf(ut, "Golv: %.0f %% av rutorna. Grottor: %.0f %% av chunkarna.\n", 100*golv/float64(antal), 100*grottor/float64(antal))
	fmt.Fprintf(ut, "Grunt vatten: %.1f %% av golvet, djupt %.1f %%, klyftor %.1f %%.\n", 100*vatten/float64(antal), 100*djupt/float64(antal), 100*klyftor/float64(antal))
	fmt.Fprintf(ut, "Landmärken: %.1f per frö inom området.\n", float64(platserna)/float64(max(1, antal)))
	fmt.Fprintf(ut, "Chunkarna i varje tema: %s.\n", andelar(teman, d.Teman))
	fmt.Fprintf(ut, "Rummen med en roll, per frö: %s.\n", perFro(roller, antal))
	fmt.Fprintf(ut, "Chunkarna i varje variant, per frö: %s.\n", perFro(varianter, antal))
	fmt.Fprintf(ut, "En chunk tar %.0f µs att bygga, sökningen inräknad.\n", float64(tid.Microseconds())/float64(max(1, chunks)))
}

// perFro skriver hur många av var och en det blev per frö, i namnens
// ordning.
func perFro(antal map[string]int, fron int) string {
	if len(antal) == 0 {
		return "inga"
	}
	ut := ""
	for i, k := range slices.Sorted(maps.Keys(antal)) {
		if i > 0 {
			ut += ", "
		}
		ut += fmt.Sprintf("%s %.1f", k, float64(antal[k])/float64(max(1, fron)))
	}
	return ut
}

// spann skriver lägst, median och högst.
func spann(v []int) string {
	if len(v) == 0 {
		return "Inga"
	}
	slices.Sort(v)
	return fmt.Sprintf("Lägst %d, median %d, högst %d", v[0], v[len(v)/2], v[len(v)-1])
}

// matt mäter djupet inom kartans område.
func (dj *Djup) matt(rader int) djupresultat {
	cx0, cy0, cx1, cy1 := dj.kartomrade(rader)
	r := djupresultat{teman: map[string]int{}, roller: map[string]int{}, varianter: map[string]int{}}
	golv, alla, grottor, chunks, vatten, djupt, klyftor := 0, 0, 0, 0, 0, 0, 0
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			c := dj.Chunk(cx, cy)
			chunks++
			r.teman[c.Tema]++
			if c.Variant != "" {
				r.varianter[c.Variant]++
			}
			for _, o := range c.Rum {
				r.roller[o.Roll]++
			}
			if c.Plats != nil {
				r.platser++
			}
			if c.Sort == sortGrottor {
				grottor++
			}
			for _, v := range c.Rutor {
				alla++
				if gangbar(v) {
					golv++
				}
				switch v {
				case rutaGrunt:
					vatten++
				case rutaDjupt:
					djupt++
				case rutaKlyfta:
					klyftor++
				}
			}
		}
	}
	r.golv = float64(golv) / float64(alla)
	r.vatten = float64(vatten) / float64(max(1, golv))
	r.djupt = float64(djupt) / float64(max(1, golv))
	r.klyftor = float64(klyftor) / float64(max(1, golv))
	r.grottor = float64(grottor) / float64(chunks)
	a, b := dj.Ingang(0), dj.Ingang(1)
	r.vag = dj.vaglangd(a, b, cx0*dj.n, cy0*dj.n, (cx1+1)*dj.n-1, (cy1+1)*dj.n-1)
	return r
}

// vaglangd är kortaste vägen i rutor från a till b inom rektangeln, eller
// -1 när det inte finns någon.
func (dj *Djup) vaglangd(a, b [2]int, x0, y0, x1, y1 int) int {
	w, h := x1-x0+1, y1-y0+1
	avst := make([]int32, w*h)
	for i := range avst {
		avst[i] = -1
	}
	idx := func(p [2]int) int { return (p[1]-y0)*w + p[0] - x0 }
	ko := [][2]int{a}
	avst[idx(a)] = 0
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		if p == b {
			return int(avst[idx(p)])
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if q[0] < x0 || q[1] < y0 || q[0] > x1 || q[1] > y1 || avst[idx(q)] >= 0 || !dj.Gangbar(q[0], q[1]) {
				continue
			}
			avst[idx(q)] = avst[idx(p)] + 1
			ko = append(ko, q)
		}
	}
	return -1
}

// andelar skriver hur stor del av antalet varje tema har, i temanas ordning.
func andelar(antal map[string]int, teman []Temadata) string {
	summa := 0
	for _, a := range antal {
		summa += a
	}
	ut := ""
	for i, t := range teman {
		if i > 0 {
			ut += ", "
		}
		ut += fmt.Sprintf("%s %.0f %%", t.ID, 100*float64(antal[t.ID])/float64(max(1, summa)))
	}
	return ut
}

// simuleraNivaer mäter nivåerna (nivaer.go) för antal frön från fro: hur
// långt det är från där man kommer in på en nivå till närmaste trappa ner,
// och hur många varelser, hur starka och hur mycket guld i kistorna det
// finns i chunkarna runt, nivå för nivå, så att siffrorna i
// data/djupet.json går att pröva.
func simuleraNivaer(d *Data, antal int, fro uint64, ut io.Writer) {
	const nivaer, sok, runt = 4, 15, 3
	type matt struct {
		hittade, saknas, avst int
		chunks, varelser      int
		liv, skada, guld      int
		// nedfarter är gruvbanans nedfarter inom sok chunks (banan.go),
		// och sokta chunkarna som söktes.
		nedfarter, sokta int
		// framlingar är främlingarna av varje sort och djur djuren inom
		// sok chunks (framlingar.go, djuren.go).
		framlingar map[string]int
		djur       int
	}
	m := make([]matt, nivaer)
	for i := range antal {
		dj := nyttDjup(fro+uint64(i), &d.Djupet, motesStandard)
		dj.platser, dj.rummen, dj.handelser = &d.Platser, &d.Rummen, &d.Handelser
		dj.varelser, dj.skatter = &d.Varelser, &d.Skatter
		dj.djur, dj.framlingar = &d.Djuren, &d.Framlingarna
		g := dj.Ingang(0)
		in := [2]int{golvdiv(g[0], dj.n), golvdiv(g[1], dj.n)}
		for niva := range nivaer {
			// Chunkarna runt där man kommer in.
			for cy := in[1] - runt; cy <= in[1]+runt; cy++ {
				for cx := in[0] - runt; cx <= in[0]+runt; cx++ {
					if !dj.inom(cx, cy) {
						continue // berget utanför ramen
					}
					c := dj.Chunk(cx, cy)
					m[niva].chunks++
					for _, v := range c.Varelser {
						if t := d.varelsetyp(v.Typ); t != nil {
							m[niva].varelser++
							m[niva].liv += t.Liv
							m[niva].skada += t.Skada
						}
					}
					for _, k := range c.Kistor {
						m[niva].guld += k[2]
					}
				}
			}
			// Gruvbanans nedfarter runt där man kommer in.
			for cy := in[1] - sok; cy <= in[1]+sok; cy++ {
				for cx := in[0] - sok; cx <= in[0]+sok; cx++ {
					if !dj.inom(cx, cy) {
						continue
					}
					m[niva].sokta++
					c := dj.Chunk(cx, cy)
					m[niva].djur += len(c.Djur)
					if f := c.Framling; f != nil {
						if m[niva].framlingar == nil {
							m[niva].framlingar = map[string]int{}
						}
						m[niva].framlingar[f.Typ]++
					}
					if c.Bana != nil {
						m[niva].nedfarter++
					}
				}
			}
			// Närmaste trappa ner, i chunks.
			hittad := false
			for r := 1; r <= sok && !hittad; r++ {
				for cy := in[1] - r; cy <= in[1]+r && !hittad; cy++ {
					for cx := in[0] - r; cx <= in[0]+r; cx++ {
						if max(abs(cx-in[0]), abs(cy-in[1])) == r && dj.arNer(cx, cy) {
							m[niva].hittade++
							m[niva].avst += r
							in = [2]int{cx, cy + d.Djupet.Nivaer.Band}
							hittad = true
							break
						}
					}
				}
			}
			if !hittad {
				m[niva].saknas++
				break
			}
		}
	}
	fmt.Fprintf(ut, "\nNivåerna, %d frön från %d (inom %d chunks från där man kommer in):\n", antal, fro, sok)
	for niva, x := range m {
		if x.chunks == 0 {
			continue
		}
		snitt := func(a, b int) float64 { return float64(a) / float64(max(1, b)) }
		fmt.Fprintf(ut, "  nivå %d: trappan ner %.1f chunks bort (%d hittade, %d inte), %.2f varelser per chunk med %.1f liv och %.1f skada, %.0f guld per chunk i kistorna, %.1f nedfarter till gruvbanan per 100 chunks\n",
			niva+1, snitt(x.avst, x.hittade), x.hittade, x.saknas, snitt(x.varelser, x.chunks), snitt(x.liv, x.varelser), snitt(x.skada, x.varelser), snitt(x.guld, x.chunks), 100*snitt(x.nedfarter, x.sokta))
		var f []string
		for _, t := range d.Framlingarna.Typer {
			f = append(f, fmt.Sprintf("%s %.1f", t.ID, 100*snitt(x.framlingar[t.ID], x.sokta)))
		}
		fmt.Fprintf(ut, "    djur %.1f per 100 chunks, främlingar per 100 chunks: %s\n", 100*snitt(x.djur, x.sokta), strings.Join(f, ", "))
	}
}

// simuleraRamarna mäter nivåerna med en ram (docs/storleken.md) för antal
// frön från fro: hur många chunkar, trappor ner, nedfarter, kistor,
// varelser, främlingar och landmärken varje hel nivå har.
func simuleraRamarna(d *Data, antal int, fro uint64, ut io.Writer) {
	nv := d.Djupet.Nivaer
	if len(nv.Storlek) == 0 {
		return
	}
	type matt struct {
		chunks, ner, nedfarter, kistor, guld, varelser, framlingar, platser, hjartan int
	}
	m := make([]matt, nv.Max)
	for i := range antal {
		dj := nyttDjup(fro+uint64(i), &d.Djupet, motesStandard)
		dj.platser, dj.rummen, dj.handelser = &d.Platser, &d.Rummen, &d.Handelser
		dj.varelser, dj.skatter = &d.Varelser, &d.Skatter
		dj.djur, dj.framlingar = &d.Djuren, &d.Framlingarna
		for niva := range nv.Max {
			for _, k := range dj.chunkarInom(niva) {
				c := dj.Chunk(k[0], k[1])
				x := &m[niva]
				x.chunks++
				x.ner += boolInt(dj.arNer(k[0], k[1]))
				x.hjartan += boolInt(dj.arBotten(k[0], k[1]))
				x.nedfarter += boolInt(c.Bana != nil)
				x.kistor += len(c.Kistor)
				for _, ki := range c.Kistor {
					x.guld += ki[2]
				}
				x.varelser += len(c.Varelser)
				x.framlingar += boolInt(c.Framling != nil)
				x.platser += boolInt(c.Plats != nil)
			}
		}
	}
	fmt.Fprintf(ut, "\nHela nivåerna med sin ram, i snitt för %d frön från %d:\n", antal, fro)
	fmt.Fprintln(ut, "Nivå  chunkar  trappor ner  nedfarter  kistor  guld  varelser  främlingar  landmärken  hjärtan")
	a := float64(max(1, antal))
	for niva, x := range m {
		fmt.Fprintf(ut, "%4d  %7.1f  %11.1f  %9.1f  %6.1f  %4.0f  %8.1f  %10.1f  %10.1f  %7.1f\n", niva+1,
			float64(x.chunks)/a, float64(x.ner)/a, float64(x.nedfarter)/a, float64(x.kistor)/a, float64(x.guld)/a,
			float64(x.varelser)/a, float64(x.framlingar)/a, float64(x.platser)/a, float64(x.hjartan)/a)
	}
}

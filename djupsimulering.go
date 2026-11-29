package main

// Simuleringen av djupet (go run . -simulera 500 -mote ibland): bygger
// djupet för många frön i följd och skriver hur det blev, så att siffrorna
// i data/djupet.json går att pröva utan att spela (docs/generatorn.md).

import (
	"fmt"
	"io"
	"slices"
	"time"
)

// djupresultat är hur ett frö blev.
type djupresultat struct {
	vag      int     // kortaste vägen mellan ingångarna i rutor, -1 utan väg inom området
	korsning int     // rader till närmaste öppna korsning, -1 utan inom området
	golv     float64 // andel golv
	grottor  float64 // andel chunks som är grottor
}

// simuleraDjupet bygger djupet för antal frön från fro och skriver
// sammanfattningen.
func simuleraDjupet(d *Djupdata, mote string, antal int, fro uint64, rader int, ut io.Writer) {
	var res []djupresultat
	chunks := 0
	borjan := time.Now()
	for i := range antal {
		dj := nyttDjup(fro+uint64(i), d, mote)
		res = append(res, dj.matt(rader))
		chunks += len(dj.chunks)
	}
	tid := time.Since(borjan)

	fmt.Fprintf(ut, "%d frön från %d, mötesläget %s, %d rader åt varje håll.\n", antal, fro, mote, rader)
	var vagar, kors []int
	utanVag, utanKors := 0, 0
	golv, grottor := 0.0, 0.0
	for _, r := range res {
		if r.vag < 0 {
			utanVag++
		} else {
			vagar = append(vagar, r.vag)
		}
		if r.korsning < 0 {
			utanKors++
		} else {
			kors = append(kors, r.korsning)
		}
		golv += r.golv
		grottor += r.grottor
	}
	fmt.Fprintf(ut, "Väg mellan ingångarna: %d av %d. %s rutor.\n", len(vagar), antal, spann(vagar))
	fmt.Fprintf(ut, "Närmaste öppna korsning: finns i %d av %d. %s rader från ingångarna.\n", len(kors), antal, spann(kors))
	fmt.Fprintf(ut, "Golv: %.0f %% av rutorna. Grottor: %.0f %% av chunkarna.\n", 100*golv/float64(antal), 100*grottor/float64(antal))
	fmt.Fprintf(ut, "En chunk tar %.0f µs att bygga, sökningen inräknad.\n", float64(tid.Microseconds())/float64(max(1, chunks)))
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
	var r djupresultat
	golv, alla, grottor, chunks := 0, 0, 0, 0
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			c := dj.Chunk(cx, cy)
			chunks++
			if c.Sort == sortGrottor {
				grottor++
			}
			for _, v := range c.Rutor {
				alla++
				if gangbar(v) {
					golv++
				}
			}
		}
	}
	r.golv = float64(golv) / float64(alla)
	r.grottor = float64(grottor) / float64(chunks)
	r.korsning = -1
	for d := 0; d <= rader; d++ {
		for _, cy := range []int{-d, d} {
			if k := dj.korsning(cy); k.finns && k.ruta == rutaGolv && r.korsning < 0 {
				r.korsning = d
			}
		}
	}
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

package main

// Kartan (docs/pergamentet.md): det minikartan och pergamentet behöver av
// kvällen. Sidan ritar dem från det vandraren har sett, men tre saker finns
// bara här: var och när vandraren senast såg den andra, nålarna hen har satt
// på pergamentet, och de utforskade chunkarna, som kvällen skickar igen
// efter en omladdning, några i taget.

import (
	"sort"
	"strconv"
	"strings"
)

// senast är var och i vilken takt vandraren senast såg den andra.
type senast struct {
	Nr   int `json:"nr"`
	X    int `json:"x"`
	Y    int `json:"y"`
	Takt int `json:"takt"`
}

// nal är en nål vandraren har satt på pergamentet.
type nal struct {
	X   int    `json:"x"`
	Y   int    `json:"y"`
	Typ string `json:"typ"`
}

// Nalar är nålarna i data/kartan.json.
type Nalar struct {
	Typer []struct {
		ID     string `json:"id"`
		Tecken string `json:"tecken"`
	} `json:"typer"`
	Max int `json:"max"`
}

// tolkaNal läser önskemålet nal:x,y,typ, eller nal:x,y,- för att ta bort
// nålen på rutan.
func tolkaNal(o string) (nal, bool) {
	s, ok := strings.CutPrefix(o, "nal:")
	if !ok {
		return nal{}, false
	}
	d := strings.Split(s, ",")
	if len(d) != 3 || d[2] == "" {
		return nal{}, false
	}
	x, e1 := strconv.Atoi(d[0])
	y, e2 := strconv.Atoi(d[1])
	if e1 != nil || e2 != nil || abs(x) > langstBort || abs(y) > langstBort {
		return nal{}, false
	}
	return nal{x, y, d[2]}, true
}

// sattNal sätter eller tar bort en nål. En nål på en ruta där det redan
// finns en ersätter den, och fler än max sätts inte.
func (v *vandrare) sattNal(n nal, d *Data) {
	for i, h := range v.Nalar {
		if h.X == n.X && h.Y == n.Y {
			v.Nalar = append(v.Nalar[:i], v.Nalar[i+1:]...)
			break
		}
	}
	if n.Typ == "-" {
		return
	}
	finns := false
	for _, t := range d.Kartan.Nalar.Typer {
		finns = finns || t.ID == n.Typ
	}
	if finns && len(v.Nalar) < d.Kartan.Nalar.Max {
		v.Nalar = append(v.Nalar, n)
	}
}

// minnasAndra låter varje vandrare minnas var hen senast såg den andra.
func (w *vandring) minnasAndra(takt int) {
	for nr, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		for n, a := range w.vandrare() {
			if n != nr && !a.Uppe && v.ser(a.X, a.Y) {
				v.Senast = &senast{n, a.X, a.Y, takt}
			}
		}
	}
}

// utforskadeChunkar ger chunkarna vandraren har sett något i eller ritat
// av från den andra (sparen.go), de närmaste först.
func (v *vandrare) utforskadeChunkar(n int) [][2]int {
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	var ut [][2]int
	sett := map[string]bool{}
	for _, m := range []map[string][]uint64{v.Sett, v.Avritat} {
		for k := range m {
			if x, y, ok := tolkaChunkNyckel(k); ok && !sett[k] {
				sett[k] = true
				ut = append(ut, [2]int{x, y})
			}
		}
	}
	sort.Slice(ut, func(i, j int) bool {
		a, b := avstand(ut[i], [2]int{cx, cy}), avstand(ut[j], [2]int{cx, cy})
		if a != b {
			return a < b
		}
		return ut[i][1] < ut[j][1] || ut[i][1] == ut[j][1] && ut[i][0] < ut[j][0]
	})
	return ut
}

// chunkarPerTakt är hur många utforskade chunkar längre bort kvällen
// skickar i en takt, så att pergamentet blir helt igen efter en omladdning
// utan en stor sändning på en gång.
const chunkarPerTakt = 3

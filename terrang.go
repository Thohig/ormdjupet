package main

// Terrängen (docs/miljoerna-b.md): det i några teman som ändrar hur man
// rör sig och vad man ser. Vattnet är tjärnar i grottorna, grunt vid
// kanten, där ett steg tar dubbelt så lång tid, och djupt i mitten, där
// man inte kan gå men ser över. Klyftorna är sprickor tvärs genom grottor,
// med broar, och schakt i gruvans rum; man ser över dem men kommer inte
// över. Inget av det skymmer sikten. Generatorn lägger bara ut det som
// låter alla rutor man kan gå på i chunken hänga ihop.

import (
	"math/rand/v2"

	"djupet/grund"
)

// Terrangdata är ett temas terräng ur data/djupet.json.
type Terrangdata struct {
	// Vatten är chansen för tjärnar i en chunk, hur många och hur stora i
	// rutor.
	Vatten struct {
		Chans   float64 `json:"chans"`
		Tjarnar [2]int  `json:"tjarnar"`
		Storlek [2]int  `json:"storlek"`
	} `json:"vatten"`
	// Sprickor är chansen för en spricka tvärs genom en grotta.
	Sprickor struct {
		Chans float64 `json:"chans"`
	} `json:"sprickor"`
	// Schakt är chansen för schakt i en chunk, hur många och hur stora,
	// som sidan i rutor.
	Schakt struct {
		Chans   float64 `json:"chans"`
		Antal   [2]int  `json:"antal"`
		Storlek [2]int  `json:"storlek"`
	} `json:"schakt"`
}

func (t *Terrangdata) kontrollera(k *grund.Kontroll, namn string, par func(string, [2]int, int, int)) {
	v := t.Vatten
	if v.Chans < 0 || v.Chans > 1 {
		k.Fel("djupet.json", "%s.terrang.vatten.chans ska vara 0–1 (%g)", namn, v.Chans)
	}
	if v.Chans > 0 {
		par(namn+".terrang.vatten.tjarnar", v.Tjarnar, 1, 6)
		par(namn+".terrang.vatten.storlek", v.Storlek, 4, 200)
	}
	if c := t.Sprickor.Chans; c < 0 || c > 1 {
		k.Fel("djupet.json", "%s.terrang.sprickor.chans ska vara 0–1 (%g)", namn, c)
	}
	s := t.Schakt
	if s.Chans < 0 || s.Chans > 1 {
		k.Fel("djupet.json", "%s.terrang.schakt.chans ska vara 0–1 (%g)", namn, s.Chans)
	}
	if s.Chans > 0 {
		par(namn+".terrang.schakt.antal", s.Antal, 1, 4)
		par(namn+".terrang.schakt.storlek", s.Storlek, 1, 4)
	}
}

// lagKlyftor lägger temats sprickor och schakt i chunken.
func (dj *Djup) lagKlyftor(b *bygget, t *tema, punkter [][2]int) {
	if c := t.Terrang.Sprickor.Chans; c > 0 && b.r.Float64() < c {
		b.spricka()
	}
	s := t.Terrang.Schakt
	if s.Chans > 0 && b.r.Float64() < s.Chans {
		for range mellan(b.r, s.Antal) {
			b.schakt(mellan(b.r, s.Storlek))
		}
	}
}

// spricka drar en slingrande klyfta tvärs genom chunken, en ruta bred, men
// bara genom golvet. Sedan läggs broar, en golvruta i taget där sprickan
// har golv på båda sidor, tills allt hänger ihop igen och det finns minst
// två, så att vägen över inte blir för lång. Går det inte tas sprickan
// bort.
func (b *bygget) spricka() {
	n := b.n
	ligger := b.r.IntN(2) == 0 // längs x, annars längs y
	at := func(i, j int) [2]int {
		if ligger {
			return [2]int{i, j}
		}
		return [2]int{j, i}
	}
	j := 6 + b.r.IntN(n-12)
	var sprickan [][2]int
	for i := 2; i < n-2; i++ {
		if i > 2 {
			j = min(n-4, max(3, j+b.r.IntN(3)-1))
		}
		p := at(i, j)
		if b.at(p[0], p[1]) == rutaGolv && !b.harKista(p[0], p[1]) && !b.skyddad(p[0], p[1]) {
			sprickan = append(sprickan, p)
		}
	}
	if len(sprickan) < 4 {
		return
	}
	for _, p := range sprickan {
		b.satt(p[0], p[1], rutaKlyfta)
	}
	// Broarna: där sprickan har golv på båda sidor, i en lottad ordning.
	var broar [][2]int
	for _, p := range sprickan {
		d := at(0, 1)
		if gangbar(b.at(p[0]+d[0], p[1]+d[1])) && gangbar(b.at(p[0]-d[0], p[1]-d[1])) {
			broar = append(broar, p)
		}
	}
	blanda(b.r, broar)
	lagda := 0
	for lagda < 2 || !b.hangerIhop() {
		if len(broar) == 0 && b.hangerIhop() {
			return
		}
		if len(broar) == 0 {
			for _, p := range sprickan {
				b.satt(p[0], p[1], rutaGolv)
			}
			return
		}
		p := broar[0]
		broar = broar[1:]
		b.satt(p[0], p[1], rutaGolv)
		lagda++
	}
}

// schakt lägger ett hål på storlek × storlek rutor mitt på golvet, där det
// är golv runt omkring, så att man kan gå runt det.
func (b *bygget) schakt(storlek int) {
	n := b.n
	for range 30 {
		x, y := 3+b.r.IntN(n-6-storlek), 3+b.r.IntN(n-6-storlek)
		fritt := true
		for dy := -1; dy <= storlek && fritt; dy++ {
			for dx := -1; dx <= storlek; dx++ {
				if b.at(x+dx, y+dy) != rutaGolv || b.harKista(x+dx, y+dy) || b.skyddad(x+dx, y+dy) {
					fritt = false
					break
				}
			}
		}
		if !fritt {
			continue
		}
		for dy := range storlek {
			for dx := range storlek {
				b.satt(x+dx, y+dy, rutaKlyfta)
			}
		}
		if b.hangerIhop() {
			return
		}
		for dy := range storlek {
			for dx := range storlek {
				b.satt(x+dx, y+dy, rutaGolv)
			}
		}
	}
}

// blanda blandar listan med slumpen.
func blanda(r *rand.Rand, l [][2]int) {
	for i := len(l) - 1; i > 0; i-- {
		j := r.IntN(i + 1)
		l[i], l[j] = l[j], l[i]
	}
}

// lagVatten lägger temats tjärnar i chunken: en rund klump golv som växer
// från en öppen plats, djup där alla grannar också är vatten och grund runt
// kanten. Skulle det djupa dela chunken blir hela tjärnen grund. Inget
// vatten ligger vid chunkens kant eller på portarnas rutor.
func (dj *Djup) lagVatten(b *bygget, t *tema, punkter [][2]int) {
	v := t.Terrang.Vatten
	if v.Chans <= 0 || b.r.Float64() >= v.Chans {
		return
	}
	n := b.n
	// Listor med en plats per ruta i stället för tabeller, som tog en
	// tredjedel av tiden för en chunk (docs/losa-tradar-2.md).
	port := make([]bool, n*n)
	for _, p := range punkter {
		if p[0] >= 0 && p[1] >= 0 && p[0] < n && p[1] < n {
			port[p[1]*n+p[0]] = true
		}
	}
	antal := mellan(b.r, v.Tjarnar)
	oppenRuta := func(p [2]int) bool {
		return p[0] >= 2 && p[1] >= 2 && p[0] < n-2 && p[1] < n-2 && !port[p[1]*n+p[0]] && b.at(p[0], p[1]) == rutaGolv && !b.skyddad(p[0], p[1])
	}
	iKlump := func(klump []bool, p [2]int) bool {
		return p[0] >= 0 && p[1] >= 0 && p[0] < n && p[1] < n && klump[p[1]*n+p[0]]
	}
	for range antal {
		storlek := mellan(b.r, v.Storlek)
		// Tjärnen börjar där grottan är öppen: den ruta av några lottade
		// som har mest golv runt sig.
		var start [2]int
		bast := -1
		for range 40 {
			p := [2]int{3 + b.r.IntN(n-6), 3 + b.r.IntN(n-6)}
			if !oppenRuta(p) {
				continue
			}
			golv := 0
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if oppenRuta([2]int{p[0] + dx, p[1] + dy}) {
						golv++
					}
				}
			}
			if golv > bast {
				start, bast = p, golv
			}
		}
		if bast < 0 {
			continue
		}
		// Tjärnen växer med den golvruta bredvid som ligger närmast mitten,
		// med lite slump, så att den blir rund men inte rak i kanten.
		// Rutorna gås igenom i den ordning de lades till, så att slumpen
		// dras likadant varje gång.
		klump := make([]bool, n*n)
		klump[start[1]*n+start[0]] = true
		ordning := [][2]int{start}
		for len(ordning) < storlek {
			var nasta [2]int
			bastAvst := 1e9
			for _, p := range ordning {
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					q := [2]int{p[0] + d[0], p[1] + d[1]}
					if iKlump(klump, q) || !oppenRuta(q) {
						continue
					}
					dx, dy := float64(q[0]-start[0]), float64(q[1]-start[1])
					if a := dx*dx + dy*dy + b.r.Float64()*6; a < bastAvst {
						nasta, bastAvst = q, a
					}
				}
			}
			if bastAvst == 1e9 {
				break
			}
			klump[nasta[1]*n+nasta[0]] = true
			ordning = append(ordning, nasta)
		}
		var djupa [][2]int
		for _, p := range ordning {
			ruta := rutaDjupt
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
				if !iKlump(klump, [2]int{p[0] + d[0], p[1] + d[1]}) {
					ruta = rutaGrunt
				}
			}
			if ruta == rutaDjupt {
				djupa = append(djupa, p)
			}
			b.satt(p[0], p[1], ruta)
		}
		// Delar det djupa chunken blir tjärnen grund, som man alltid kan
		// gå igenom.
		if !b.hangerIhop() {
			for _, p := range djupa {
				b.satt(p[0], p[1], rutaGrunt)
			}
		}
	}
}

// hangerIhop är sant när alla rutor man kan gå på i chunken når varandra.
func (b *bygget) hangerIhop() bool {
	n := b.n
	var forsta [2]int
	antal := 0
	for i, r := range b.rutor {
		if gangbar(r) {
			if antal == 0 {
				forsta = [2]int{i % n, i / n}
			}
			antal++
		}
	}
	if antal == 0 {
		return true
	}
	nadd := make([]bool, n*n)
	nadd[forsta[1]*n+forsta[0]] = true
	ko := [][2]int{forsta}
	natt := 1
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if q[0] >= 0 && q[1] >= 0 && q[0] < n && q[1] < n && !nadd[q[1]*n+q[0]] && gangbar(b.at(q[0], q[1])) {
				nadd[q[1]*n+q[0]] = true
				natt++
				ko = append(ko, q)
			}
		}
	}
	return natt == antal
}

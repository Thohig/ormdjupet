package main

// Vägarna upp (docs/natten.md): rutor i djupet där man kan gå upp, som
// trappan på ingången. Generatorn lägger dem i chunkarna från fröet, glesare
// längre bort, aldrig i två grannchunkar och aldrig i en ingångschunk eller
// bredvid en. Sorten följer temat: den gamla trappan, repet eller rötterna.
// Båda ingångarna är också uppgångar, för båda.
//
// Man måste ha sett en uppgång för att den ska räknas som vägen hem. Den
// som ser en för första gången får en rad i loggen, och uppgången hamnar i
// vandrarens Uppgangar, som sparas i bilden.

import (
	"maps"
	"math/rand/v2"
	"slices"

	"djupet/grund"
)

// Sorten för ingångarnas trappor, som inte lottas.
const uppgangIngang = "ingangen"

// Uppgangsdata är uppgångarnas siffror ur data/djupet.json: chansen för en
// uppgång i en chunk efter avståndet från närmaste ingång, och sorten för
// varje tema.
type Uppgangsdata struct {
	Chans  []Uppgangschans   `json:"chans"`
	Sorter map[string]string `json:"sorter"`
	// Sken är hur långt dagsljuset ner genom uppgången lyser, i rutor.
	Sken int `json:"sken"`
}

// Uppgangschans är chansen från ett avstånd i chunks och utåt.
type Uppgangschans struct {
	Fran  int     `json:"fran"`
	Chans float64 `json:"chans"`
}

// ChunkUppgang är uppgången i en chunk: x och y i chunken, och sorten.
type ChunkUppgang struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Sort string `json:"sort"`
}

// uppgangsTal lottar om chunken (cx, cy) vill ha en uppgång, och talet den
// lottades med, så att den av två grannar med lägst tal får den. Svarar -1
// för ingen.
func (dj *Djup) uppgangsTal(cx, cy int) float64 {
	u := dj.d.Uppgangar
	a := dj.Avstand(cx, cy)
	// Repet och rötterna finns bara på den översta nivån (nivaer.go).
	if len(u.Chans) == 0 || a < 2 || dj.niva(cy) != 0 {
		return -1
	}
	chans := 0.0
	for _, c := range u.Chans {
		if a >= c.Fran {
			chans = c.Chans
		}
	}
	// Varianten kan ha fler vägar upp, som rötternas sal (docs/rummen.md).
	if t := dj.variantFor(dj.temaFor(cx, cy), cx, cy); t.uppgang > 0 {
		chans *= t.uppgang
	}
	tal := dj.slump(delUppgang, int64(cx), int64(cy)).Float64()
	if tal >= chans {
		return -1
	}
	return tal
}

// harUppgang är sant när chunken (cx, cy) får en uppgång: den lottade en,
// och ingen granne lottade en med lägre tal.
func (dj *Djup) harUppgang(cx, cy int) bool {
	tal := dj.uppgangsTal(cx, cy)
	if tal < 0 {
		return false
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			g := dj.uppgangsTal(cx+dx, cy+dy)
			if g >= 0 && (g < tal || g == tal && (dy < 0 || dy == 0 && dx < 0)) {
				return false
			}
		}
	}
	return true
}

// lagUppgang lägger chunkens uppgång på en golvruta med golv runt om, inte
// i en plats och inte vid en kista, och skyddar rutorna runt den, så att
// resten av generatorn inte lägger något där. Den svarar nil när chunken
// inte ska ha någon, eller när ingen ruta passar.
func (dj *Djup) lagUppgang(b *bygget, t *tema, r *rand.Rand) *ChunkUppgang {
	if !dj.harUppgang(b.cx, b.cy) {
		return nil
	}
	sort := dj.d.Uppgangar.Sorter[t.ID]
	if sort == "" {
		return nil
	}
	n := b.n
	passar := func(x, y int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if b.at(x+dx, y+dy) != rutaGolv || b.skyddad(x+dx, y+dy) || b.harKista(x+dx, y+dy) {
					return false
				}
			}
		}
		return true
	}
	var kandidater [][2]int
	for y := 3; y < n-3; y++ {
		for x := 3; x < n-3; x++ {
			if passar(x, y) {
				kandidater = append(kandidater, [2]int{x, y})
			}
		}
	}
	if len(kandidater) == 0 {
		return nil
	}
	p := kandidater[r.IntN(len(kandidater))]
	if b.skydd == nil {
		b.skydd = make([]bool, n*n)
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			b.skydd[(p[1]+dy)*n+p[0]+dx] = true
		}
	}
	return &ChunkUppgang{p[0], p[1], sort}
}

// uppgangVid ger sorten på uppgången på rutan (x, y) i hela djupet, eller
// "" när det inte finns någon.
func (dj *Djup) uppgangVid(x, y int) string {
	p := [2]int{x, y}
	if p == dj.Ingang(0) || p == dj.Ingang(1) {
		return uppgangIngang
	}
	if dj.schakt != nil && p == *dj.schakt {
		return uppgangSchakt
	}
	if dj.nivatrappaVid(x, y) {
		return uppgangNiva
	}
	if _, ok := dj.rep[p]; ok {
		return uppgangRep
	}
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	if u := dj.Chunk(cx, cy).Uppgang; u != nil && u.X == x-cx*n && u.Y == y-cy*n {
		return u.Sort
	}
	return ""
}

// paUppgang är sant när vandraren står på en uppgång. Den egna ingången
// är alltid en, också när mötesprovet har flyttat den (provmote.go).
func (w *vandring) paUppgang(v *vandrare) bool {
	return [2]int{v.X, v.Y} == v.Ingang || w.djup.uppgangVid(v.X, v.Y) != ""
}

// hem är den närmaste uppgång vandraren känner till på nivån hen är på:
// den egna ingången, eller en hen har sett (docs/botten.md, steg 5). Utan
// någon på nivån är det den närmaste av alla.
func (v *vandrare) hem(dj *Djup) [2]int {
	har := [2]int{v.X, v.Y}
	niva := dj.nivaFor(v.Y)
	bast, paNivan := v.Ingang, dj.nivaFor(v.Ingang[1]) == niva
	for _, u := range v.Uppgangar {
		samma := dj.nivaFor(u[1]) == niva
		if samma && !paNivan || samma == paNivan && avstand(har, u) < avstand(har, bast) {
			bast, paNivan = u, samma
		}
	}
	return bast
}

// uppgangarNara ger uppgångarna i chunkarna runt (cx, cy), i hela djupet,
// med sorten.
func (dj *Djup) uppgangarNara(cx, cy, radie int) map[[2]int]string {
	ut := map[[2]int]string{}
	n := dj.n
	for by := cy - radie; by <= cy+radie; by++ {
		for bx := cx - radie; bx <= cx+radie; bx++ {
			if u := dj.Chunk(bx, by).Uppgang; u != nil {
				ut[[2]int{bx*n + u.X, by*n + u.Y}] = u.Sort
			}
		}
	}
	for nr := range 2 {
		g := dj.Ingang(nr)
		if abs(golvdiv(g[0], n)-cx) <= radie && abs(golvdiv(g[1], n)-cy) <= radie {
			ut[g] = uppgangIngang
		}
	}
	for by := cy - radie; by <= cy+radie; by++ {
		for bx := cx - radie; bx <= cx+radie; bx++ {
			if dj.arAnkomst(bx, by) {
				ut[dj.mitten(bx, by)] = uppgangNiva
			}
		}
	}
	return ut
}

// loggaUppgangar säger till var och en, i loggen, första gången hen ser en
// uppgång, och lägger den bland vägarna hem.
func (l *lobby) loggaUppgangar() {
	dj := l.vand.djup
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod || v.sikt == nil {
			continue
		}
		nara := dj.uppgangarNara(golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n), 1)
		for _, p := range slices.SortedFunc(maps.Keys(nara), jamforRuta) {
			if p == v.Ingang || slices.Contains(v.Uppgangar, p) || !v.ser(p[0], p[1]) {
				continue
			}
			v.Uppgangar = append(v.Uppgangar, p)
			l.loggaTill(nr, loggrad{Key: "logg_uppgang_" + nara[p]})
		}
	}
}

// jamforRuta ordnar rutor rad för rad, så att samma frö ger samma ordning.
func jamforRuta(a, b [2]int) int {
	if a[1] != b[1] {
		return a[1] - b[1]
	}
	return a[0] - b[0]
}

// kontrollera letar efter fel i uppgångarnas siffror.
func (u *Uppgangsdata) kontrollera(k *grund.Kontroll, teman []Temadata) {
	const fil = "djupet.json"
	forra := 0
	for _, c := range u.Chans {
		if c.Fran < 2 || c.Fran <= forra {
			k.Fel(fil, "uppgangar.chans: fran ska vara 2 eller mer och öka (%d)", c.Fran)
		}
		if c.Chans < 0 || c.Chans > 1 {
			k.Fel(fil, "uppgangar.chans ska vara 0–1 (%g)", c.Chans)
		}
		forra = c.Fran
	}
	if u.Sken < 0 || u.Sken > 4 {
		k.Fel(fil, "uppgangar.sken ska vara 0–4 (%d)", u.Sken)
	}
	giltiga := []string{"trappan", "repet", "rotterna"}
	for _, t := range teman {
		s, ok := u.Sorter[t.ID]
		if !ok {
			k.Fel(fil, "uppgangar.sorter saknar temat %s", t.ID)
		} else if !slices.Contains(giltiga, s) {
			k.Fel(fil, "uppgangar.sorter.%s: okänd sort %q, ska vara en av %v", t.ID, s, giltiga)
		}
	}
	for id := range u.Sorter {
		if !slices.ContainsFunc(teman, func(t Temadata) bool { return t.ID == id }) {
			k.Fel(fil, "uppgangar.sorter: okänt tema %q", id)
		}
	}
}

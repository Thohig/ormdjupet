package main

// Nära varandra (docs/motet.md, steg 1): det som gör det lönt att stå nära
// den andra en stund. Nära är inom sparen.nara rutor, som vilan
// tillsammans.
//
//   - Att läka: den som står bredvid den andra och har fler än ett liv ger
//     henom ett (lk). Det tar en stund och avbryts av strid.
//   - En fackla för två: inom nära brinner bara facklan med mest kvar ner.
//   - Inget mörker bredvid den andra: den med släckt fackla bredvid någon
//     med tänd ger inte varelserna övertag.
//   - Lägerelden: två som lägger var sin fackla i samma eldstad får alla liv
//     tillbaka, och varelserna håller sig borta en stund.
//   - Mötets värme: efter ett möte vilar man fortare och facklan brinner
//     långsammare, och det bleknar.

import (
	"maps"
	"slices"
	"strconv"

	"djupet/grund"
)

// Naradata är siffrorna för att vara nära varandra, i data/sparen.json.
type Naradata struct {
	// VarmeSek är hur länge mötets värme varar efter att man har sett
	// varandra, VarmeVila hur stor del av vilan det tar när värmen är
	// full, och VarmeFackla hur fort facklan brinner då.
	VarmeSek    float64 `json:"varme_sekunder"`
	VarmeVila   float64 `json:"varme_vila"`
	VarmeFackla float64 `json:"varme_fackla"`
	// Lägerelden: hur nära eldstaden man ska stå, hur länge varelserna
	// håller sig borta när den har tänts, och hur långt.
	EldRadie  int     `json:"eld_radie"`
	LugnSek   float64 `json:"lugn_sekunder"`
	LugnRadie int     `json:"lugn_radie"`
}

func (d *Naradata) kontrollera(k *grund.Kontroll) {
	const fil = "sparen.json"
	if d.VarmeSek < 0 || d.VarmeSek > 1800 {
		k.Fel(fil, "varme_sekunder ska vara 0–1800 (%g)", d.VarmeSek)
	}
	if d.VarmeVila <= 0 || d.VarmeVila > 1 || d.VarmeFackla <= 0 || d.VarmeFackla > 1 {
		k.Fel(fil, "varme_vila och varme_fackla ska vara över 0 och högst 1")
	}
	if d.EldRadie < 1 || d.EldRadie > 4 || d.LugnSek < 0 || d.LugnSek > 1800 || d.LugnRadie < 1 || d.LugnRadie > 40 {
		k.Fel(fil, "eld_radie ska vara 1–4, lugn_sekunder 0–1800 och lugn_radie 1–40")
	}
}

// --- Att läka ----------------------------------------------------------

// lakning är den vandraren läker: platsen, var båda stod när det började,
// takten då det började och takten då det är klart.
type lakning struct {
	Nr   int    `json:"nr"`
	Har  [2]int `json:"har"`
	Fran int    `json:"fran"`
	Klar int    `json:"klar"`
}

// kanLaka ger den vandraren kan läka: den andra står bredvid och saknar
// liv, och vandraren har fler än ett.
func (w *vandring) kanLaka(nr int, v *vandrare) (int, *vandrare, bool) {
	if v.Uppe || v.Dod || v.Liv <= 1 || v.Laker != nil {
		return -1, nil, false
	}
	n, a := w.bredvid(nr, v)
	if a == nil || a.Liv >= a.MaxLiv {
		return -1, nil, false
	}
	return n, a, true
}

// iStrid är sant när en levande varelse jagar vandraren och står bredvid
// henom.
func (w *vandring) iStrid(nr int, v *vandrare) bool {
	for _, e := range w.Varelser {
		if e.Liv > 0 && e.Jagar == nr && avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) <= 1 {
			return true
		}
	}
	return false
}

// borjaLaka börjar läka den andra, med lk. Vandraren står still tills det
// är klart; går hen, eller kommer en strid, avbryts det.
func (l *lobby) borjaLaka(k *grund.Kvall, p *grund.Plats, v *vandrare) {
	w := l.vand
	takt := k.Takt()
	n, a, ok := w.kanLaka(p.Nr, v)
	if !ok || w.iStrid(p.Nr, v) || w.iStrid(n, a) {
		l.svara(p, v, takt, "logg_kan_inte_laka")
		return
	}
	v.Laker = &lakning{Nr: n, Har: [2]int{v.X, v.Y}, Fran: takt, Klar: takt + l.data.takter(l.data.Strid.LakaSek)}
	v.Hall, v.Mal, v.Minst = "", nil, ""
	l.loggaTill(p.Nr, loggrad{Key: "logg_laker", Vars: []string{"namn", platsnamn(k, n)}})
	l.loggaTill(n, loggrad{Key: "logg_laker_dig", Vars: []string{"namn", platsnamn(k, p.Nr)}})
}

// laka låter läkningen gå vidare en takt: den avbryts när någon av dem går
// ifrån, slår, träffas eller en varelse står bredvid, och när den är klar
// ger vandraren ett av sina liv till den andra.
func (l *lobby) laka(k *grund.Kvall, nr int, v *vandrare) {
	lk := v.Laker
	if lk == nil {
		return
	}
	w := l.vand
	takt := k.Takt()
	a := w.V[lk.Nr]
	avbryt := a == nil || a.Uppe || a.Dod || [2]int{v.X, v.Y} != lk.Har || avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) != 1 ||
		v.Slag >= lk.Fran || v.Traffad >= lk.Fran || a.Traffad >= lk.Fran || w.iStrid(nr, v) || w.iStrid(lk.Nr, a) ||
		v.Hall != "" || v.Mal != nil || v.Uppe || v.Dod
	if avbryt {
		v.Laker = nil
		l.loggaTill(nr, loggrad{Key: "logg_laka_avbrot"})
		return
	}
	if takt < lk.Klar {
		return
	}
	v.Laker = nil
	if v.Liv <= 1 || a.Liv >= a.MaxLiv {
		return
	}
	v.Liv--
	a.Liv++
	// Vilan börjar om för den som gav, så att livet inte kommer tillbaka
	// av sig självt i nästa takt.
	v.Strid = takt
	v.Lakte++
	d := l.data
	l.loggaTill(nr, loggrad{Key: "logg_lakte", Vars: []string{"namn", platsnamn(k, lk.Nr)}})
	l.loggaTill(lk.Nr, loggrad{Key: "logg_lakt", Vars: []string{"namn", platsnamn(k, nr)}})
	def := d.Spelkort.Kort["lakte"]
	l.laggKort(v, spelkort{Slag: def.Slag, Bild: def.Bild, Rubrik: d.Text("kort_lakte"), Text: d.Text("kort_lakte_text", "namn", platsnamn(k, lk.Nr)), Rader: []kortrad{l.radLiv(v, 1)}})
	def = d.Spelkort.Kort["lakt"]
	l.laggKort(a, spelkort{Slag: def.Slag, Bild: def.Bild, Rubrik: d.Text("kort_lakt"), Text: d.Text("kort_lakt_text", "namn", platsnamn(k, nr)), Rader: []kortrad{l.radLivNu(a)}})
}

// lakningsDel är hur långt läkningen har kommit, 0–1.
func (v *vandrare) lakningsDel(takt int) float64 {
	lk := v.Laker
	if lk == nil || lk.Klar <= lk.Fran {
		return 0
	}
	return min(1, float64(takt-lk.Fran)/float64(lk.Klar-lk.Fran))
}

// aiLaka låter AI:n läka den andra när hen har ett liv kvar: den går dit
// och läker. Den som läks av den andra står still.
func (w *vandring) aiLaka(nr int, v *vandrare, d *Data) (string, bool) {
	if v.Laker != nil {
		return "", true // står still tills det är klart
	}
	for _, a := range w.vandrare() {
		if a != v && a.Laker != nil && a.Laker.Nr == nr {
			return "", true // den andra läker AI:n
		}
	}
	if v.Liv <= 1 {
		return "", false
	}
	n, a := -1, (*vandrare)(nil)
	for m, b := range w.vandrare() {
		if m != nr && !b.Uppe && !b.Dod {
			n, a = m, b
		}
	}
	if a == nil || a.Liv != 1 || a.MaxLiv <= 1 || !v.ser(a.X, a.Y) || w.iStrid(nr, v) || w.iStrid(n, a) {
		return "", false
	}
	if avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) == 1 {
		return "lk", true
	}
	if avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) > 2*d.Sikten.SiktMax {
		return "", false
	}
	if v.Mal == nil || *v.Mal != [2]int{a.X, a.Y} {
		return "m:" + strconv.Itoa(a.X) + "," + strconv.Itoa(a.Y), true
	}
	return "", true
}

// --- En fackla för två och inget mörker --------------------------------

// nara är sant när a och b står inom sparen.nara rutor från varandra.
func (d *Data) nara(a, b *vandrare) bool {
	return avstand([2]int{a.X, a.Y}, [2]int{b.X, b.Y}) <= d.Sparen.Nara
}

// facklorSomVilar ger platserna vars fackla inte brinner ner den här
// takten: inom nära brinner bara den med mest kvar, och vid lika den med
// lägst plats. Det räknas för alla innan någon fackla brinner, så att
// ordningen inte spelar någon roll.
func (w *vandring) facklorSomVilar(d *Data) map[int]bool {
	ut := map[int]bool{}
	for nr, v := range w.vandrare() {
		if v.Uppe || v.Dod || v.Fackla <= 0 {
			continue
		}
		for m, a := range w.vandrare() {
			if m == nr || a.Uppe || a.Dod || a.Fackla <= 0 || !d.nara(v, a) {
				continue
			}
			if a.Fackla > v.Fackla || a.Fackla == v.Fackla && m < nr {
				ut[nr] = true
			}
		}
	}
	return ut
}

// ljusBredvid är sant när någon annan som är nere står nära vandraren med
// en tänd fackla, så att det inte är mörkt för varelserna.
func (w *vandring) ljusBredvid(v *vandrare, d *Data) bool {
	for _, a := range w.vandrare() {
		if a != v && !a.Uppe && !a.Dod && a.Fackla > 0 && d.nara(v, a) {
			return true
		}
	}
	return false
}

// --- Mötets värme ------------------------------------------------------

// varme är hur mycket som är kvar av mötets värme, 0–1: full medan de ser
// varandra, och sedan mindre och mindre i varme_sekunder.
func (w *vandring) varme(takt int, d *Data) float64 {
	tid := d.takter(d.Sparen.VarmeSek)
	if w.Varme == 0 || tid <= 0 {
		return 0
	}
	return max(0, 1-float64(takt-w.Varme)/float64(tid))
}

// --- Lägerelden --------------------------------------------------------

// eldstad är en eldstad där någon har lagt en fackla: platserna som har
// lagt, och takten då elden tändes, 0 innan.
type eldstad struct {
	X    int   `json:"x"`
	Y    int   `json:"y"`
	Lagt []int `json:"lagt,omitempty"`
	Tand int   `json:"tand,omitempty"`
}

// Eldstadsdata är var generatorn lägger eldstäderna, i data/djupet.json:
// chansen för en i en chunk med något av temana.
type Eldstadsdata struct {
	Chans float64  `json:"chans"`
	Teman []string `json:"teman"`
}

// lagEldstad lägger kanske en eldstad i chunken, med en egen slump: mitt
// på golvet i ett rum, där inget annat ligger.
func (dj *Djup) lagEldstad(b *bygget, c *Chunk) *[2]int {
	e := dj.d.Eldstader
	if dj.arIngang(c.CX, c.CY) || !slices.Contains(e.Teman, c.Tema) {
		return nil
	}
	r := dj.slump(delEldstad, int64(c.CX), int64(c.CY))
	if r.Float64() >= e.Chans {
		return nil
	}
	upptagen := map[[2]int]bool{}
	for _, k := range c.Kistor {
		upptagen[[2]int{k[0], k[1]}] = true
	}
	for _, l := range c.Losa {
		upptagen[l] = true
	}
	for _, f := range c.Fallor {
		upptagen[[2]int{f.X, f.Y}] = true
	}
	for _, h := range c.Handelser {
		upptagen[[2]int{h.X, h.Y}] = true
	}
	for _, d := range c.Dekor {
		upptagen[[2]int{d.X, d.Y}] = true
	}
	for _, v := range c.Varelser {
		upptagen[[2]int{v.X, v.Y}] = true
	}
	if u := c.Uppgang; u != nil {
		upptagen[[2]int{u.X, u.Y}] = true
	}
	n := b.n
	for range 40 {
		x, y := 3+r.IntN(n-6), 3+r.IntN(n-6)
		if p := c.Plats; p != nil && x >= p.X-1 && y >= p.Y-1 && x <= p.X+p.W && y <= p.Y+p.H {
			continue
		}
		fritt := true
		for dy := -1; dy <= 1 && fritt; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if b.at(x+dx, y+dy) != rutaGolv || b.skyddad(x+dx, y+dy) || upptagen[[2]int{x + dx, y + dy}] {
					fritt = false
					break
				}
			}
		}
		if fritt {
			return &[2]int{x, y}
		}
	}
	return nil
}

// eldstadVid ger eldstaden vandraren står vid som inte har tänts.
func (w *vandring) eldstadVid(v *vandrare, d *Data) ([2]int, bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			e := dj.Chunk(bx, by).Eldstad
			if e == nil {
				continue
			}
			p := [2]int{bx*n + e[0], by*n + e[1]}
			if avstand(p, [2]int{v.X, v.Y}) > d.Sparen.EldRadie {
				continue
			}
			if s := w.Eldstader[chunkNyckel(p[0], p[1])]; s != nil && s.Tand > 0 {
				continue
			}
			return p, true
		}
	}
	return [2]int{}, false
}

// elda lägger en fackla i eldstaden vandraren står vid, med F: ur
// packningen, eller den som brinner om packningen är tom. Svarar sant när
// det fanns en eldstad.
func (l *lobby) elda(k *grund.Kvall, p *grund.Plats, v *vandrare) bool {
	w := l.vand
	d := l.data
	takt := k.Takt()
	q, ok := w.eldstadVid(v, d)
	if !ok {
		return false
	}
	if w.Eldstader == nil {
		w.Eldstader = map[string]*eldstad{}
	}
	nyckel := chunkNyckel(q[0], q[1])
	e := w.Eldstader[nyckel]
	if e == nil {
		e = &eldstad{X: q[0], Y: q[1]}
		w.Eldstader[nyckel] = e
	}
	if slices.Contains(e.Lagt, p.Nr) {
		l.svara(p, v, takt, "logg_eldstad_vantar")
		return true
	}
	switch {
	case v.Facklor > 0:
		v.Facklor--
	case v.Fackla > 0:
		v.Fackla, v.Brann = 0, 0
	default:
		l.svara(p, v, takt, "logg_eldstad_ingen_fackla")
		return true
	}
	e.Lagt = append(e.Lagt, p.Nr)
	l.loggaTill(p.Nr, loggrad{Key: "logg_eldstad_lade"})
	for n, a := range w.vandrare() {
		if n != p.Nr && !a.Uppe && !a.Dod && a.ser(q[0], q[1]) {
			l.loggaTill(n, loggrad{Key: "logg_eldstad_andra", Vars: []string{"namn", p.Namn}})
		}
	}
	return true
}

// eldstadernasTakt tänder en eldstad där två har lagt var sin fackla och
// står vid den: båda får alla liv tillbaka, och varelserna nära ger upp.
func (l *lobby) eldstadernasTakt(k *grund.Kvall) {
	w := l.vand
	d := l.data
	takt := k.Takt()
	for _, nyckel := range slices.Sorted(maps.Keys(w.Eldstader)) {
		e := w.Eldstader[nyckel]
		if e.Tand > 0 || len(e.Lagt) < 2 {
			continue
		}
		vid := true
		for _, nr := range e.Lagt {
			v := w.V[nr]
			if v == nil || v.Uppe || v.Dod || avstand([2]int{v.X, v.Y}, [2]int{e.X, e.Y}) > d.Sparen.EldRadie {
				vid = false
			}
		}
		if !vid {
			continue
		}
		e.Tand = takt
		for _, nr := range e.Lagt {
			v := w.V[nr]
			v.Liv = v.MaxLiv
			l.loggaTill(nr, loggrad{Key: "logg_lagerelden"})
			l.kortUr(v, "lagerelden", l.radLivNu(v))
		}
		for _, f := range w.Varelser {
			if f.Liv > 0 && w.lugnVid([2]int{f.X, f.Y}, takt, d) {
				f.Jagar, f.Mal = -1, nil
			}
		}
	}
}

// lugnVid är sant när rutan ligger nära en eldstad som brinner, medan
// varelserna håller sig borta.
func (w *vandring) lugnVid(p [2]int, takt int, d *Data) bool {
	s := d.Sparen.Naradata
	for _, e := range w.Eldstader {
		if e.Tand > 0 && takt-e.Tand < d.takter(s.LugnSek) && avstand(p, [2]int{e.X, e.Y}) <= s.LugnRadie {
			return true
		}
	}
	return false
}

// lugnChunk är sant när chunken ligger så nära en eldstad som brinner att
// dess varelser inte ska vakna än.
func (w *vandring) lugnChunk(cx, cy, takt int, d *Data) bool {
	n := w.djup.n
	for _, e := range w.Eldstader {
		if e.Tand > 0 && takt-e.Tand < d.takter(d.Sparen.LugnSek) &&
			max(abs(golvdiv(e.X, n)-cx), abs(golvdiv(e.Y, n)-cy)) <= chunkRadie {
			return true
		}
	}
	return false
}

// eldar ger eldstäderna som brinner och som vandraren har sett, för sidan.
func (w *vandring) eldar(v *vandrare, takt int, d *Data) [][2]int {
	var ut [][2]int
	for _, nyckel := range slices.Sorted(maps.Keys(w.Eldstader)) {
		e := w.Eldstader[nyckel]
		if e.Tand > 0 && takt-e.Tand < d.takter(d.Sparen.LugnSek) && v.harSett(w.djup.n, e.X, e.Y) {
			ut = append(ut, [2]int{e.X, e.Y})
		}
	}
	return ut
}

// aiElda låter AI:n lägga sin fackla i en eldstad där den andra har lagt
// sin, och själv lägga den första när den andra står nära, en eldstad är
// nära och någon av dem saknar liv.
func (w *vandring) aiElda(nr int, v *vandrare, d *Data) string {
	if v.AIHem || v.Facklor == 0 && v.Fackla == 0 {
		return ""
	}
	a, ok := w.andraNere(nr)
	if !ok {
		return ""
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			ep := dj.Chunk(bx, by).Eldstad
			if ep == nil {
				continue
			}
			p := [2]int{bx*n + ep[0], by*n + ep[1]}
			e := w.Eldstader[chunkNyckel(p[0], p[1])]
			if e != nil && (e.Tand > 0 || slices.Contains(e.Lagt, nr)) || !v.harSett(n, p[0], p[1]) {
				continue
			}
			andraLade := e != nil && len(e.Lagt) > 0
			skadad := v.Liv < v.MaxLiv || a.Liv < a.MaxLiv
			borja := d.nara(v, a) && skadad && avstand(p, [2]int{v.X, v.Y}) <= 6
			if !andraLade && !borja || avstand(p, [2]int{v.X, v.Y}) > 20 {
				continue
			}
			if avstand(p, [2]int{v.X, v.Y}) <= d.Sparen.EldRadie {
				return "ta"
			}
			if v.Mal == nil || *v.Mal != p {
				return "m:" + strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
			}
			return ""
		}
	}
	return ""
}

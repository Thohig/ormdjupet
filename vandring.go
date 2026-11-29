package main

// Vandringen i djupet (docs/takten.md, docs/generatorn.md): var och en går
// ner vid sin ingång och går i realtid, ett steg i taget, åt ett håll
// eller mot en ruta runt väggarna. Den som står på sin ingång kan gå upp,
// och vandringen är slut när båda är uppe.
//
// Allt räknas i takter. Ett steg tar takter_per_steg takter, och sidan
// glider från rutan före steget till rutan efter på den tiden.

import (
	"container/heap"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"djupet/grund"
)

// hallen är de fyra riktningarna, med hur ett steg ändrar rutan.
var hallen = map[string][2]int{"n": {0, -1}, "o": {1, 0}, "s": {0, 1}, "v": {-1, 0}}

// langstBort är hur långt bort en ruta i ett önskemål får ligga, i rutor
// åt varje håll.
const langstBort = 1 << 20

// sokgrans är hur många rutor sökningen efter en väg högst går igenom.
const sokgrans = 20000

// aiRackvidd är hur långt från sin ingång AI-kamraten letar efter en ny
// ruta, i rutor, så att vägen hem aldrig blir för lång att hitta.
const aiRackvidd = 40

// vandrare är en plats i djupet.
type vandrare struct {
	X      int     `json:"x"`
	Y      int     `json:"y"`
	FranX  int     `json:"franX"` // rutan före det senaste steget
	FranY  int     `json:"franY"`
	Steg   int     `json:"steg"`           // takten då det senaste steget togs
	Hall   string  `json:"hall,omitempty"` // går åt det här hållet tills något annat önskas
	Mal    *[2]int `json:"mal,omitempty"`  // går mot den här rutan
	Uppe   bool    `json:"uppe,omitempty"`
	Ingang [2]int  `json:"ingang"`

	// AI-kamraten: takten när den går tillbaka och upp, och när den väljer
	// en ny ruta; -1 medan den är på väg.
	AIUpp    int `json:"aiUpp,omitempty"`
	AIVantar int `json:"aiVantar,omitempty"`

	// Sett är det vandraren har sett, en bitmask per chunk (sikt.go).
	Sett map[string][]uint64 `json:"sett,omitempty"`

	// Fackla är så många takter den tända facklan har kvar, och Facklor
	// hur många släckta vandraren bär.
	Fackla  int `json:"fackla"`
	Facklor int `json:"facklor"`

	// vag är vägen till målet, som söks en gång och följs steg för steg,
	// och sikt det vandraren ser. De sparas inte i bilden; de räknas igen
	// när de behövs.
	vag    [][2]int
	vagMal [2]int
	sikt   *sikt
}

func (v *vandrare) paIngangen() bool { return [2]int{v.X, v.Y} == v.Ingang }

// vandring är en vandring i djupet. Djupet själv sparas inte; det byggs
// igen från fröet och mötesläget.
type vandring struct {
	V    map[int]*vandrare `json:"v"` // på plats
	Mote string            `json:"mote"`
	// Borta är facklorna som har tagits från väggarna eller golvet, på
	// sina rutor i djupet. Det är det enda i djupet som ändras än.
	Borta [][2]int `json:"borta,omitempty"`
	// Motet är takten då vandrarna först såg varandra, 0 innan.
	Motet int `json:"motet,omitempty"`
	djup  *Djup
}

// nyVandring bygger djupet och ställer var och en vid sin ingång.
func nyVandring(k *grund.Kvall, d *Data, mote string) *vandring {
	w := &vandring{V: map[int]*vandrare{}, Mote: mote}
	w.byggDjupet(k, d)
	for _, p := range k.Platser() {
		g := w.djup.Ingang(p.Nr)
		// Steg står så långt bak att det första steget kan tas direkt.
		v := &vandrare{X: g[0], Y: g[1], FranX: g[0], FranY: g[1], Ingang: g, Steg: -d.Takt.TakterPerSteg, Fackla: d.takter(d.Sikten.Brinntid)}
		if p.AI {
			v.AIUpp = k.Takter(sekunder(lotta(k, d.Takt.AINere)))
		}
		w.V[p.Nr] = v
	}
	return w
}

// byggDjupet lägger ut djupet för vandringens frö och mötesläge.
func (w *vandring) byggDjupet(k *grund.Kvall, d *Data) {
	w.djup = nyttDjup(k.Fro.Nu, &d.Djupet, w.Mote)
	w.djup.vaggfacklaRadie = d.Sikten.VaggfacklaRadie
	for _, p := range w.Borta {
		w.djup.borta[p] = true
	}
}

// takter räknar om sekunder till takter med takten i data/takt.json.
func (d *Data) takter(s float64) int { return int(s*float64(d.Takt.TakterISekunden) + 0.5) }

// branna låter facklan brinna en takt. När den slocknar tänds nästa ur
// packningen.
func (v *vandrare) branna(d *Data) {
	if v.Fackla > 0 {
		v.Fackla--
	}
	if v.Fackla == 0 && v.Facklor > 0 {
		v.Facklor--
		v.Fackla = d.takter(d.Sikten.Brinntid)
	}
}

// tand tänder en ny fackla ur packningen; den gamla kastas.
func (v *vandrare) tand(d *Data) {
	if v.Facklor > 0 {
		v.Facklor--
		v.Fackla = d.takter(d.Sikten.Brinntid)
	}
}

// vaggfackla ger väggfacklan vandraren står framför, om det finns någon
// som sitter kvar: rutan den sitter på.
func (w *vandring) vaggfackla(v *vandrare) ([2]int, bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Facklor {
				p := [2]int{bx*n + f[0], by*n + f[1]}
				if facklansRuta(p[0], p[1], f[2]) == [2]int{v.X, v.Y} && !dj.borta[p] {
					return p, true
				}
			}
		}
	}
	return [2]int{}, false
}

// taBort tar en fackla ur djupet, för båda.
func (w *vandring) taBort(p [2]int, vagg bool) {
	w.djup.borta[p] = true
	w.Borta = append(w.Borta, p)
	if vagg {
		w.djup.ljusversion++
	}
}

// ta tar väggfacklan vandraren står framför: den egna facklan blir full,
// och väggen blir mörk.
func (w *vandring) ta(v *vandrare, d *Data) bool {
	p, ok := w.vaggfackla(v)
	if !ok {
		return false
	}
	w.taBort(p, true)
	v.Fackla = d.takter(d.Sikten.Brinntid)
	return true
}

// plocka tar upp en släckt fackla där vandraren står, om packningen har
// plats.
func (w *vandring) plocka(v *vandrare, d *Data) bool {
	if v.Facklor >= d.Sikten.FacklorMax {
		return false
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for _, l := range dj.Chunk(cx, cy).Losa {
		p := [2]int{cx*n + l[0], cy*n + l[1]}
		if p == [2]int{v.X, v.Y} && !dj.borta[p] {
			w.taBort(p, false)
			v.Facklor++
			return true
		}
	}
	return false
}

// sikten ger det vandraren ser, och räknar det om det behövs.
func (w *vandring) sikten(v *vandrare, d *Data) *sikt {
	w.uppdateraSikt(v, v.radie(d), d.Sikten.SiktMax)
	return v.sikt
}

// radie är hur långt vandrarens fackla lyser: hela radien tills den börjar
// slockna, sedan mindre och mindre, och när den har slocknat bara det
// närmaste.
func (v *vandrare) radie(d *Data) int {
	s := d.Sikten
	if v.Fackla <= 0 {
		return s.RadieSlocknad
	}
	sista := d.takter(s.SlocknarSista)
	if v.Fackla >= sista || sista == 0 {
		return s.Radie
	}
	return s.RadieSlocknande + ((s.Radie-s.RadieSlocknande)*v.Fackla+sista-1)/sista
}

// lotta ger ett tal mellan de två, med fröets slump.
func lotta(k *grund.Kvall, mellan [2]float64) float64 {
	return mellan[0] + k.Fro.Slump.Float64()*(mellan[1]-mellan[0])
}

// tolkaOnskan läser ett önskemål. Svarar med vad det är och, för en ruta,
// vilken: g (gå åt hall), m (gå till rutan), sta eller upp.
func tolkaOnskan(o string) (typ, hall string, ruta [2]int, ok bool) {
	switch {
	case o == "sta" || o == "upp" || o == "ta" || o == "tand":
		return o, "", ruta, true
	case strings.HasPrefix(o, "g:"):
		h := o[2:]
		_, ok := hallen[h]
		return "g", h, ruta, ok
	case strings.HasPrefix(o, "m:"):
		x, y, hittad := strings.Cut(o[2:], ",")
		if !hittad {
			return "", "", ruta, false
		}
		xi, err1 := strconv.Atoi(x)
		yi, err2 := strconv.Atoi(y)
		if err1 != nil || err2 != nil || abs(xi) > langstBort || abs(yi) > langstBort {
			return "", "", ruta, false
		}
		return "m", "", [2]int{xi, yi}, true
	}
	return "", "", ruta, false
}

// onska tar ett önskemål som redan är kontrollerat. Svarar sant när
// vandraren gick upp.
func (v *vandrare) onska(o string) bool {
	typ, hall, ruta, _ := tolkaOnskan(o)
	switch typ {
	case "g":
		v.Hall, v.Mal = hall, nil
	case "m":
		v.Hall, v.Mal = "", &ruta
		if ruta == [2]int{v.X, v.Y} {
			v.Mal = nil
		}
	case "sta":
		v.Hall, v.Mal = "", nil
	case "upp":
		if v.paIngangen() {
			v.Uppe = true
			v.Hall, v.Mal = "", nil
			v.FranX, v.FranY = v.X, v.Y
			return true
		}
	}
	return false
}

// upptagen är sant när en annan vandrare som är nere står på rutan.
func (w *vandring) upptagen(nr, x, y int) bool {
	for n, v := range w.V {
		if n != nr && !v.Uppe && v.X == x && v.Y == y {
			return true
		}
	}
	return false
}

// nastaRuta ger rutan vandraren vill ta nästa steg till, och om den vill
// gå. Mot en ruta är det första steget på den kortaste vägen runt
// väggarna; finns ingen väg glömmer vandraren målet.
func (w *vandring) nastaRuta(v *vandrare) (int, int, bool) {
	if d, ok := hallen[v.Hall]; ok {
		return v.X + d[0], v.Y + d[1], true
	}
	if v.Mal == nil {
		return 0, 0, false
	}
	har := [2]int{v.X, v.Y}
	if len(v.vag) == 0 || v.vagMal != *v.Mal || avstand(v.vag[0], har) != 1 || !w.djup.Gangbar(v.vag[0][0], v.vag[0][1]) {
		vag, ok := w.djup.vagen(har, *v.Mal)
		if !ok {
			v.Mal, v.vag = nil, nil
			return 0, 0, false
		}
		v.vag, v.vagMal = vag, *v.Mal
	}
	return v.vag[0][0], v.vag[0][1], true
}

// stega tar ett steg för vandraren om det är dags och rutan är fri.
func (w *vandring) stega(nr int, v *vandrare, takt int, d *Data) {
	if v.Uppe || takt-v.Steg < d.Takt.TakterPerSteg {
		return
	}
	x, y, ska := w.nastaRuta(v)
	if !ska || !w.djup.Gangbar(x, y) || w.upptagen(nr, x, y) {
		return // väntar, som mot en vägg
	}
	v.FranX, v.FranY = v.X, v.Y
	v.X, v.Y = x, y
	v.Steg = takt
	if len(v.vag) > 0 && v.vag[0] == [2]int{x, y} {
		v.vag = v.vag[1:]
	}
	if v.Mal != nil && *v.Mal == [2]int{x, y} {
		v.Mal = nil
	}
}

// aiOnskan är AI-kamratens önskemål: en slumpad golvruta i taget, en stund
// stilla när den har kommit fram, och tillbaka och upp när tiden är ute.
// Den som AI:n har tagit över åt en människa stannar och väntar.
func (w *vandring) aiOnskan(k *grund.Kvall, p *grund.Plats, d *Data) string {
	v := w.V[p.Nr]
	if v == nil || v.Uppe {
		return ""
	}
	if !p.AI {
		if v.Hall != "" || v.Mal != nil {
			return "sta"
		}
		return ""
	}
	takt := k.Takt()
	if takt >= v.AIUpp {
		if v.paIngangen() {
			return "upp"
		}
		if v.Mal == nil || *v.Mal != v.Ingang {
			return fmt.Sprintf("m:%d,%d", v.Ingang[0], v.Ingang[1])
		}
		return ""
	}
	if v.Mal != nil {
		return "" // på väg
	}
	if v.AIVantar < 0 {
		// Nyss framme: står still en stund innan nästa ruta.
		v.AIVantar = takt + k.Takter(sekunder(lotta(k, d.Takt.AIVantar)))
	}
	if takt < v.AIVantar {
		return ""
	}
	v.AIVantar = -1 // nästa gång den inte har något mål har den kommit fram
	for range 20 {
		x := v.Ingang[0] - aiRackvidd + k.Fro.Slump.IntN(2*aiRackvidd+1)
		y := v.Ingang[1] - aiRackvidd + k.Fro.Slump.IntN(2*aiRackvidd+1)
		if w.djup.Gangbar(x, y) {
			return fmt.Sprintf("m:%d,%d", x, y)
		}
	}
	return ""
}

// vagen ger den kortaste vägen från a till b runt väggarna (A*), utan a
// och med b, och om det finns någon väg inom sökgränsen.
func (dj *Djup) vagen(a, b [2]int) ([][2]int, bool) {
	if a == b || !dj.Gangbar(b[0], b[1]) {
		return nil, false
	}
	fran := map[[2]int][2]int{a: a}
	kostnad := map[[2]int]int{a: 0}
	ko := &sokko{{a, avstand(a, b)}}
	ordning := 0
	for ko.Len() > 0 && ordning < sokgrans {
		p := heap.Pop(ko).(soknod).p
		ordning++
		if p == b {
			var vag [][2]int
			for ; p != a; p = fran[p] {
				vag = append(vag, p)
			}
			slices.Reverse(vag)
			return vag, true
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if !dj.Gangbar(q[0], q[1]) {
				continue
			}
			ny := kostnad[p] + 1
			if g, sett := kostnad[q]; sett && g <= ny {
				continue
			}
			kostnad[q], fran[q] = ny, p
			heap.Push(ko, soknod{q, ny + avstand(q, b)})
		}
	}
	return nil, false
}

func avstand(a, b [2]int) int { return abs(a[0]-b[0]) + abs(a[1]-b[1]) }

// soknod och sokko är kön i sökningen, med den lägsta uppskattningen först
// och, vid lika, den som kom först.
type soknod struct {
	p [2]int
	f int
}

type sokko []soknod

func (s sokko) Len() int { return len(s) }
func (s sokko) Less(i, j int) bool {
	if s[i].f != s[j].f {
		return s[i].f < s[j].f
	}
	if s[i].p[1] != s[j].p[1] {
		return s[i].p[1] < s[j].p[1]
	}
	return s[i].p[0] < s[j].p[0]
}
func (s sokko) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s *sokko) Push(x any)   { *s = append(*s, x.(soknod)) }
func (s *sokko) Pop() any {
	gammal := *s
	n := len(gammal)
	x := gammal[n-1]
	*s = gammal[:n-1]
	return x
}

// sekunder ger en tid från sekunder.
func sekunder(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func abs(n int) int { return max(n, -n) }

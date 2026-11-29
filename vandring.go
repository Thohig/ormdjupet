package main

// Vandringen på ytan (docs/takten.md): var och en går ner vid sin ingång
// och går i realtid, ett steg i taget, åt ett håll eller mot en ruta. Den
// som står på sin ingång kan gå upp, och vandringen är slut när båda är
// uppe. Ytan är tillfällig och ersätts av djupet i steg 3.
//
// Allt räknas i takter. Ett steg tar takter_per_steg takter, och sidan
// glider från rutan före steget till rutan efter på den tiden.

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"djupet/grund"
)

// hallen är de fyra riktningarna, med hur ett steg ändrar rutan.
var hallen = map[string][2]int{"n": {0, -1}, "o": {1, 0}, "s": {0, 1}, "v": {-1, 0}}

// vandrare är en plats på ytan.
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
}

func (v *vandrare) paIngangen() bool { return [2]int{v.X, v.Y} == v.Ingang }

// vandring är en vandring på ytan.
type vandring struct {
	V map[int]*vandrare `json:"v"` // på plats
}

// nyVandring ställer var och en vid sin ingång.
func nyVandring(k *grund.Kvall, d *Data) *vandring {
	w := &vandring{V: map[int]*vandrare{}}
	for _, p := range k.Platser() {
		g := d.Ytan.Ingangar[p.Nr%len(d.Ytan.Ingangar)]
		// Steg står så långt bak att det första steget kan tas direkt.
		v := &vandrare{X: g[0], Y: g[1], FranX: g[0], FranY: g[1], Ingang: g, Steg: -d.Takt.TakterPerSteg}
		if p.AI {
			v.AIUpp = k.Takter(sekunder(lotta(k, d.Takt.AINere)))
		}
		w.V[p.Nr] = v
	}
	return w
}

// lotta ger ett tal mellan de två, med fröets slump.
func lotta(k *grund.Kvall, mellan [2]float64) float64 {
	return mellan[0] + k.Fro.Slump.Float64()*(mellan[1]-mellan[0])
}

// tolkaOnskan läser ett önskemål. Svarar med vad det är och, för en ruta,
// vilken: g (gå åt hall), m (gå till rutan), sta eller upp.
func tolkaOnskan(o string, y Ytdata) (typ, hall string, ruta [2]int, ok bool) {
	switch {
	case o == "sta" || o == "upp":
		return o, "", ruta, true
	case strings.HasPrefix(o, "g:"):
		h := o[2:]
		_, ok := hallen[h]
		return "g", h, ruta, ok
	case strings.HasPrefix(o, "m:"):
		x, yy, hittad := strings.Cut(o[2:], ",")
		if !hittad {
			return "", "", ruta, false
		}
		xi, err1 := strconv.Atoi(x)
		yi, err2 := strconv.Atoi(yy)
		if err1 != nil || err2 != nil || !y.pa(xi, yi) {
			return "", "", ruta, false
		}
		return "m", "", [2]int{xi, yi}, true
	}
	return "", "", ruta, false
}

// onska tar ett önskemål som redan är kontrollerat. Svarar sant när
// vandraren gick upp.
func (v *vandrare) onska(o string, y Ytdata) bool {
	typ, hall, ruta, _ := tolkaOnskan(o, y)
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
// gå. Mot en ruta tas först steget längs den axel där det är längst kvar;
// är det stängt prövas den andra.
func (w *vandring) nastaRuta(nr int, v *vandrare, y Ytdata) (int, int, bool) {
	if d, ok := hallen[v.Hall]; ok {
		return v.X + d[0], v.Y + d[1], true
	}
	if v.Mal == nil {
		return 0, 0, false
	}
	dx, dy := sign(v.Mal[0]-v.X), sign(v.Mal[1]-v.Y)
	forst, sedan := [2]int{dx, 0}, [2]int{0, dy}
	if abs(v.Mal[1]-v.Y) > abs(v.Mal[0]-v.X) {
		forst, sedan = sedan, forst
	}
	for _, d := range [][2]int{forst, sedan} {
		x, yy := v.X+d[0], v.Y+d[1]
		if d != [2]int{} && y.pa(x, yy) && !w.upptagen(nr, x, yy) {
			return x, yy, true
		}
	}
	return v.X + forst[0], v.Y + forst[1], true
}

// stega tar ett steg för vandraren om det är dags och rutan är fri.
func (w *vandring) stega(nr int, v *vandrare, takt int, d *Data) {
	if v.Uppe || takt-v.Steg < d.Takt.TakterPerSteg {
		return
	}
	x, y, ska := w.nastaRuta(nr, v, d.Ytan)
	if !ska || !d.Ytan.pa(x, y) || w.upptagen(nr, x, y) {
		return // väntar, som mot en vägg
	}
	v.FranX, v.FranY = v.X, v.Y
	v.X, v.Y = x, y
	v.Steg = takt
	if v.Mal != nil && *v.Mal == [2]int{x, y} {
		v.Mal = nil
	}
}

// aiOnskan är AI-kamratens önskemål: en slumpad ruta i taget, en stund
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
	y := d.Ytan
	return fmt.Sprintf("m:%d,%d", k.Fro.Slump.IntN(y.Bredd), k.Fro.Slump.IntN(y.Hojd))
}

// sekunder ger en tid från sekunder.
func sekunder(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

func abs(n int) int { return max(n, -n) }

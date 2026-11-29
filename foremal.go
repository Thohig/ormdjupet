package main

// Föremålen och ryggsäcken (docs/foremalen.md): det man hittar i kistorna,
// hos varelserna och i högarna hamnar i ryggsäcken, där det ligger där man
// släppte det. Facklorna och guldet räknas som förut men väger, och den som
// bär mer än gränsen går långsammare. Det man inte vill ha släpper man på
// golvet, där den andra kan hitta det.

import (
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"djupet/grund"
)

// Foremalstyp är ett föremål ur data/foremal.json.
type Foremalstyp struct {
	ID     string             `json:"id"`
	Namn   string             `json:"namn"`
	Kort   string             `json:"kort"`
	Bild   string             `json:"bild,omitempty"` // spelkortets motiv, annars id:t
	Plats  string             `json:"plats"`
	Tyngd  float64            `json:"tyngd"`
	Vikter []Avstvikt         `json:"vikter"`
	Varden map[string]float64 `json:"varden"`
	// Straff är värden som läggs till för en klass som bär föremålet.
	Straff map[string]map[string]float64 `json:"straff,omitempty"`
}

// Foremaldata är föremålen och tyngden ur data/foremal.json.
type Foremaldata struct {
	TyngdGrans  float64       `json:"tyngd_grans"`
	Langsammare float64       `json:"langsammare_per_tyngd"`
	TyngdFackla float64       `json:"tyngd_fackla"`
	TyngdGuld   float64       `json:"tyngd_per_100_guld"`
	IKista      float64       `json:"i_kista"`
	Typer       []Foremalstyp `json:"typer"`
}

// dockansPlatser är platserna på dockan; bada är båda händerna.
var dockansPlatser = []string{"huvudet", "halsen", "kroppen", "manteln", "vanster", "hoger", "bada", "fingret", "baltet", "fotterna"}

// foremalsVarden är värdena ett föremål kan ha: klassernas och några till.
var foremalsVarden = map[string]bool{
	"liv": true, "kraft": true, "forsvar": true, "sikt": true, "radie": true, "syn_mot": true,
	"avstand": true, "kistguld": true, "brinntid": true, "ljud": true, "vila": true, "fast": true,
}

func (d *Data) kontrolleraForemal(k *grund.Kontroll) {
	const fil = "foremal.json"
	f := d.Foremal
	if f.TyngdGrans < 1 || f.TyngdGrans > 100 || f.Langsammare < 0 || f.Langsammare > 10 {
		k.Fel(fil, "tyngd_grans ska vara 1–100 och langsammare_per_tyngd 0–10")
	}
	if f.TyngdFackla < 0 || f.TyngdGuld < 0 || f.IKista < 0 || f.IKista > 1 {
		k.Fel(fil, "tyngd_fackla och tyngd_per_100_guld ska vara 0 eller mer, i_kista 0–1")
	}
	sett := map[string]bool{}
	for _, t := range f.Typer {
		if t.ID == "" || sett[t.ID] || strings.ContainsAny(t.ID, ",: ") {
			k.Fel(fil, "ett föremål saknar id, har samma som ett annat eller har ett tecken som inte går (%q)", t.ID)
		}
		sett[t.ID] = true
		if t.Namn == "" || t.Kort == "" {
			k.Fel(fil, "%s saknar namn eller kort", t.ID)
		}
		if !slices.Contains(dockansPlatser, t.Plats) {
			k.Fel(fil, "%s har platsen %q, som ska vara en av %v", t.ID, t.Plats, dockansPlatser)
		}
		if t.Tyngd < 0 || t.Tyngd > 50 {
			k.Fel(fil, "%s: tyngd ska vara 0–50 (%g)", t.ID, t.Tyngd)
		}
		if len(t.Vikter) == 0 {
			k.Fel(fil, "%s saknar vikter", t.ID)
		}
		for v := range t.Varden {
			if !foremalsVarden[v] {
				k.Fel(fil, "%s: okänt värde %q", t.ID, v)
			}
		}
		for klass, varden := range t.Straff {
			if !slices.ContainsFunc(d.Klasser, func(c Klass) bool { return c.ID == klass }) {
				k.Fel(fil, "%s: straff för den okända klassen %q", t.ID, klass)
			}
			for v := range varden {
				if !foremalsVarden[v] {
					k.Fel(fil, "%s: okänt värde %q i straffet", t.ID, v)
				}
			}
		}
		if !slices.Contains(d.Spelkort.Motiv, motivFor(t.Bild, t.ID)) {
			k.Fel(fil, "%s har motivet %q, som inte står i spelkort.json", t.ID, motivFor(t.Bild, t.ID))
		}
	}
	// Texterna som korten bygger ihop (foremalsRader).
	for _, p := range dockansPlatser {
		if _, ok := d.Spelarsidan["plats_"+p]; !ok {
			k.Fel("spelarsidan.json", "platsen %s saknar sin text plats_%s", p, p)
		}
	}
	for v := range foremalsVarden {
		if _, ok := d.Spelarsidan["varde_"+v]; !ok {
			k.Fel("spelarsidan.json", "värdet %s saknar sin text varde_%s", v, v)
		}
	}
	for _, t := range d.Varelser.Typer {
		if t.Tappar < 0 || t.Tappar > 1 {
			k.Fel("varelser.json", "%s: tappar ska vara 0–1 (%g)", t.ID, t.Tappar)
		}
	}
}

// foremalstyp ger föremålet med id, eller nil.
func (d *Data) foremalstyp(id string) *Foremalstyp {
	for i := range d.Foremal.Typer {
		if d.Foremal.Typer[i].ID == id {
			return &d.Foremal.Typer[i]
		}
	}
	return nil
}

// foremal är ett föremål i en ryggsäck eller en hög: numret, som är unikt
// under vandringen, typen och läget i ryggsäcken (0–1 åt båda hållen).
type foremal struct {
	ID  int     `json:"id"`
	Typ string  `json:"typ"`
	X   float64 `json:"x,omitempty"`
	Y   float64 `json:"y,omitempty"`
	// Fick är platsen plus ett för den som gav föremålet (gavor.go).
	Fick int `json:"fick,omitempty"`
}

// lottaForemal lottar ett föremål med vikterna för avståndet a, eller "".
func lottaForemal(typer []Foremalstyp, a int, r *rand.Rand) string {
	vikt := func(t Foremalstyp) float64 {
		v := 0.0
		for _, w := range t.Vikter {
			if a >= w.Fran {
				v = w.Vikt
			}
		}
		return v
	}
	summa := 0.0
	for _, t := range typer {
		summa += vikt(t)
	}
	if summa <= 0 {
		return ""
	}
	x := r.Float64() * summa
	for _, t := range typer {
		if x -= vikt(t); x < 0 {
			return t.ID
		}
	}
	return typer[len(typer)-1].ID
}

// kistforemal lottar föremålet i varje kista i chunken, "" för ingen. Det
// har en egen slump, så att resten av chunken blir som utan föremål.
func (dj *Djup) kistforemal(cx, cy int, kistor [][3]int) []string {
	f := dj.foremal
	if f == nil || len(kistor) == 0 {
		return nil
	}
	r := dj.slump(delForemal, int64(cx), int64(cy))
	a := dj.Avstand(cx, cy)
	ut := make([]string, len(kistor))
	for i := range kistor {
		if r.Float64() < f.IKista {
			ut[i] = lottaForemal(f.Typer, a, r)
		}
	}
	return ut
}

// kistansForemal ger föremålet i kistan på rutan p, eller "".
func (dj *Djup) kistansForemal(p [2]int) string {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	c := dj.Chunk(cx, cy)
	for i, k := range c.Kistor {
		if cx*n+k[0] == p[0] && cy*n+k[1] == p[1] && i < len(c.KistForemal) {
			return c.KistForemal[i]
		}
	}
	return ""
}

// nyttForemal ger ett föremål av typen med ett nytt nummer.
func (w *vandring) nyttForemal(typ string) foremal {
	w.NastaForemal++
	return foremal{ID: w.NastaForemal, Typ: typ}
}

// tappar lottar om varelsen tappar ett föremål när den dör, med en slump
// för varelsen så att samma frö ger samma.
func (w *vandring) tappar(e *varelse, t *Varelsetyp, d *Data) string {
	if t.Tappar <= 0 {
		return ""
	}
	r := w.djup.slump(delForemal, int64(e.ID), -1)
	if r.Float64() >= t.Tappar {
		return ""
	}
	n := w.djup.n
	return lottaForemal(d.Foremal.Typer, w.djup.Avstand(golvdiv(e.Hem[0], n), golvdiv(e.Hem[1], n)), r)
}

// tyngd är hur mycket vandraren bär: föremålen, facklorna och guldet.
func (v *vandrare) tyngd(d *Data) float64 {
	t := float64(v.Facklor)*d.Foremal.TyngdFackla + float64(v.Guld)/100*d.Foremal.TyngdGuld
	if v.Slackt > 0 {
		t += d.Foremal.TyngdFackla
	}
	for _, f := range slices.Concat(v.Ryggsack, v.Pa) {
		if ft := d.foremalstyp(f.Typ); ft != nil {
			t += ft.Tyngd
		}
	}
	return t
}

// extraTakter är hur många takter till varje steg tar för den som bär för
// mycket.
func (v *vandrare) extraTakter(d *Data) int {
	over := v.tyngd(d) - d.Foremal.TyngdGrans
	if over <= 0 {
		return 0
	}
	return int(math.Ceil(over*d.Foremal.Langsammare - 1e-9))
}

// tolkaForemal läser önskemålen för ryggsäcken: k:id och k:alla tar ur en
// hög bredvid, p:id,x,y flyttar i ryggsäcken och s:id släpper. Svarar med
// sorten, numret (0 för alla) och läget.
func tolkaForemal(o string) (sort string, id int, x, y float64, ok bool) {
	sort, rest, hittad := strings.Cut(o, ":")
	if !hittad {
		return "", 0, 0, 0, false
	}
	switch sort {
	case "k":
		if rest == "alla" {
			return sort, 0, 0, 0, true
		}
		id, err := strconv.Atoi(rest)
		return sort, id, 0, 0, err == nil && id > 0
	case "s":
		id, err := strconv.Atoi(rest)
		return sort, id, 0, 0, err == nil && id > 0
	case "p":
		delar := strings.Split(rest, ",")
		if len(delar) != 3 {
			return "", 0, 0, 0, false
		}
		id, err1 := strconv.Atoi(delar[0])
		x, err2 := strconv.ParseFloat(delar[1], 64)
		y, err3 := strconv.ParseFloat(delar[2], 64)
		if err1 != nil || err2 != nil || err3 != nil || id <= 0 || math.IsNaN(x) || math.IsNaN(y) {
			return "", 0, 0, 0, false
		}
		return sort, id, min(1, max(0, x)), min(1, max(0, y)), true
	}
	return "", 0, 0, 0, false
}

// hogarBredvid ger högarna på vandrarens ruta eller bredvid som har
// föremål, i den ordning de lades.
func (w *vandring) hogarBredvid(v *vandrare) []*hog {
	var ut []*hog
	for _, h := range w.Hogar {
		if len(h.Foremal) > 0 && avstand([2]int{h.X, h.Y}, [2]int{v.X, v.Y}) <= 1 {
			ut = append(ut, h)
		}
	}
	return ut
}

// nyttLage ger ett läge i ryggsäcken för ett nytt föremål: på rad efter
// det som redan ligger där, lite huller om buller.
func nyttLage(n int) (float64, float64) {
	kol, rad := n%4, (n/4)%4
	return 0.14 + 0.24*float64(kol) + 0.04*float64(rad%2), 0.2 + 0.2*float64(rad)
}

// taForemal tar föremålet med id (0 för alla) ur högarna bredvid och
// lägger det i ryggsäcken. Svarar med det som togs.
func (l *lobby) taForemal(v *vandrare, id int) []foremal {
	var tagna []foremal
	for _, h := range l.vand.hogarBredvid(v) {
		kvar := h.Foremal[:0]
		for _, f := range h.Foremal {
			if id == 0 || f.ID == id {
				f.X, f.Y = nyttLage(len(v.Ryggsack))
				v.Ryggsack = append(v.Ryggsack, f)
				tagna = append(tagna, f)
			} else {
				kvar = append(kvar, f)
			}
		}
		h.Foremal = kvar
	}
	l.vand.stadaHogar()
	for _, f := range tagna {
		if t := l.data.foremalstyp(f.Typ); t != nil {
			l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: t.Kort, Rader: append(l.data.foremalsRader(t), l.radTyngd(v, t))})
		}
	}
	return tagna
}

// radTyngd är raden om vad föremålet väger och vad man bär.
func (l *lobby) radTyngd(v *vandrare, t *Foremalstyp) kortrad {
	ton := ""
	if v.tyngd(l.data) > l.data.Foremal.TyngdGrans {
		ton = "varn"
	}
	d := l.data
	return kortrad{d.Text("rad_tyngd", "n", d.tal(t.Tyngd), "bar", d.tal(v.tyngd(d)), "grans", d.tal(d.Foremal.TyngdGrans)), ton}
}

// tal skriver en tyngd med högst en decimal, med komma på svenska.
func (d *Data) tal(f float64) string {
	s := strconv.FormatFloat(math.Round(f*10)/10, 'f', -1, 64)
	if d.Sprak == grund.Grundsprak {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// flyttaForemal flyttar föremålet i ryggsäcken.
func (v *vandrare) flyttaForemal(id int, x, y float64) {
	for i := range v.Ryggsack {
		if v.Ryggsack[i].ID == id {
			v.Ryggsack[i].X, v.Ryggsack[i].Y = x, y
		}
	}
}

// slappaForemal lägger föremålet ur ryggsäcken på golvet där vandraren
// står, i en hög som den andra kan hitta.
func (l *lobby) slappaForemal(v *vandrare, id int) bool {
	i := slices.IndexFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
	if i < 0 {
		return false
	}
	f := v.Ryggsack[i]
	f.X, f.Y = 0, 0
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	for _, h := range l.vand.Hogar {
		if h.X == v.X && h.Y == v.Y && h.Dod == 0 && !h.Kista {
			h.Foremal = append(h.Foremal, f)
			return true
		}
	}
	l.vand.Hogar = append(l.vand.Hogar, &hog{X: v.X, Y: v.Y, Foremal: []foremal{f}})
	return true
}

// stadaHogar tar bort de högar som är tomma.
func (w *vandring) stadaHogar() {
	w.Hogar = slices.DeleteFunc(w.Hogar, func(h *hog) bool {
		return h.Guld == 0 && h.Facklor == 0 && len(h.Foremal) == 0
	})
}

// ryggsackvy är ett föremål som sidan visar, med texterna.
type foremalvy struct {
	ID    int       `json:"id"`
	Typ   string    `json:"typ"`
	Namn  string    `json:"namn"`
	Kort  string    `json:"kort"`
	Bild  string    `json:"bild"`
	Tyngd float64   `json:"tyngd"`
	Plats string    `json:"plats"`
	Rader []kortrad `json:"rader,omitempty"` // var det bärs och vad det gör, som på kortet
	X     float64   `json:"x,omitempty"`
	Y     float64   `json:"y,omitempty"`
}

// foremalvyer ger föremålen med texterna.
func (d *Data) foremalvyer(fs []foremal) []foremalvy {
	var ut []foremalvy
	for _, f := range fs {
		t := d.foremalstyp(f.Typ)
		if t == nil {
			continue
		}
		ut = append(ut, foremalvy{f.ID, f.Typ, storForsta(t.Namn), t.Kort, motivFor(t.Bild, t.ID), t.Tyngd, t.Plats, d.foremalsRader(t), f.X, f.Y})
	}
	return ut
}

// foremalsRader är raderna på föremålets kort: var det bärs, vad det gör
// och straffet för en klass.
func (d *Data) foremalsRader(t *Foremalstyp) []kortrad {
	rader := []kortrad{{Text: d.Text("rad_bars", "plats", d.Text(nyckel("plats_", t.Plats)))}}
	varden := func(m map[string]float64) string {
		var delar []string
		for _, namn := range slices.Sorted(maps.Keys(m)) {
			delar = append(delar, d.Text(nyckel("varde_", namn), "n", d.vardeTal(namn, m[namn])))
		}
		return strings.Join(delar, ", ")
	}
	if len(t.Varden) > 0 {
		rader = append(rader, kortrad{storForsta(varden(t.Varden)) + ".", "gold"})
	}
	for _, c := range d.Klasser {
		if s, ok := t.Straff[c.ID]; ok {
			rader = append(rader, kortrad{d.Text("rad_straff", "klass", c.Namn, "varden", varden(s)), "varn"})
		}
	}
	if t.blockerar() {
		rader = append(rader, kortrad{d.Text("rad_handen"), "varn"})
	}
	return rader
}

// vardeTal skriver ett värde: +1 och −1, eller ×2 för en faktor.
func (d *Data) vardeTal(namn string, x float64) string {
	if faktorVarden[namn] {
		return "×" + d.tal(x)
	}
	if x < 0 {
		return "−" + d.tal(-x)
	}
	return "+" + d.tal(x)
}

// nyckel bygger ihop en textnyckel; kontrollen av datafilerna ser att
// texterna finns (kontrolleraForemal).
func nyckel(forled, namn string) string { return forled + namn }

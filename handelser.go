package main

// Händelserna (docs/rummen.md, del B): något djupet gör en gång medan en
// vandrare är nära. Generatorn lägger ut händelsepunkter i chunkarna från
// fröet, och en händelse sker när en vandrare som är nere ser punkten inom
// sin radie. Varje punkt sker en gång per vandring, och det den ändrar
// sparas i bilden. Koden kan några sorter; texterna, ljuden och siffrorna
// står i data/handelser.json.
//
//   - rad: en rad i loggen och ett ljud.
//   - sikt: facklans radie blir mindre en stund.
//   - port: en gömd port vid punkten blir öppen.

import (
	"slices"

	"djupet/grund"
)

// Handelsedata är händelsernas siffror ur data/handelser.json.
type Handelsedata struct {
	// Chans är chansen för en händelsepunkt i en chunk, MinSek hur länge
	// det minst går mellan två händelser för en vandrare, och NattRadie
	// hur mycket längre bort de sker när natten är sen.
	Chans     float64       `json:"chans"`
	MinSek    float64       `json:"min_sekunder"`
	NattRadie int           `json:"natt_radie"`
	Typer     []Handelsetyp `json:"typer"`
}

// Handelsetyp är en händelse: sorten, temana den kan ske i och hur ofta,
// radien, ljudet, texten och texten när natten är sen, och för sikt hur
// mycket kortare facklan lyser och hur länge.
type Handelsetyp struct {
	ID       string   `json:"id"`
	Sort     string   `json:"sort"`
	Teman    []string `json:"teman"`
	Vikt     float64  `json:"vikt"`
	Radie    int      `json:"radie"`
	Ljud     string   `json:"ljud,omitempty"`
	Text     string   `json:"text"`
	TextSen  string   `json:"text_sen,omitempty"`
	Minus    int      `json:"minus,omitempty"`
	Sekunder float64  `json:"sekunder,omitempty"`
	// IgenSek är hur länge det går innan händelsen kan ske igen vid samma
	// punkt, 0 för aldrig (docs/djupet-lever.md, A4).
	IgenSek float64 `json:"igen_sekunder,omitempty"`
	// Varianter är temats varianter den bara sker i, tomt för alla
	// (docs/punkterna.md, I2).
	Varianter []string `json:"varianter,omitempty"`
}

// passar är sant när händelsen kan ske i temat och varianten.
func (t *Handelsetyp) passar(tema, variant string) bool {
	return slices.Contains(t.Teman, tema) && (len(t.Varianter) == 0 || slices.Contains(t.Varianter, variant))
}

// handelsesorter är sorterna koden kan.
var handelsesorter = []string{"rad", "sikt", "port"}

func (d *Handelsedata) kontrollera(k *grund.Kontroll, dj *Djupdata, motiv []string) {
	const fil = "handelser.json"
	if d.Chans < 0 || d.Chans > 1 || d.MinSek < 0 || d.MinSek > 600 || d.NattRadie < 0 || d.NattRadie > 10 {
		k.Fel(fil, "chans ska vara 0–1, min_sekunder 0–600 och natt_radie 0–10")
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] || t.Text == "" {
			k.Fel(fil, "varje händelse behöver ett eget id och en text (%q)", t.ID)
		}
		sett[t.ID] = true
		if !slices.Contains(handelsesorter, t.Sort) {
			k.Fel(fil, "%s: okänd sort %q, ska vara en av %v", t.ID, t.Sort, handelsesorter)
		}
		if t.Vikt < 0 || t.Radie < 1 || t.Radie > 12 {
			k.Fel(fil, "%s: vikt 0 eller mer och radie 1–12", t.ID)
		}
		if t.IgenSek < 0 || t.IgenSek > 3600 || t.IgenSek > 0 && t.Sort == "port" {
			k.Fel(fil, "%s: igen_sekunder ska vara 0–3600, och en port sker bara en gång", t.ID)
		}
		if t.Sort == "sikt" && (t.Minus < 1 || t.Minus > 8 || t.Sekunder <= 0 || t.Sekunder > 120) {
			k.Fel(fil, "%s: minus ska vara 1–8 och sekunder över 0 och högst 120", t.ID)
		}
		for _, id := range t.Teman {
			if !slices.ContainsFunc(dj.Teman, func(tm Temadata) bool { return tm.ID == id }) {
				k.Fel(fil, "%s: okänt tema %q", t.ID, id)
			}
		}
	}
}

// ChunkHandelse är en händelsepunkt i en chunk: typen och rutan.
type ChunkHandelse struct {
	Typ  string `json:"typ"`
	X, Y int
}

// lottaHandelse lägger kanske en händelsepunkt i chunken, med en egen
// slump. En port behöver en gömd port i chunken.
func (dj *Djup) lottaHandelse(b *bygget, tema, variant string) []ChunkHandelse {
	d := dj.handelser
	if d == nil || dj.arIngang(b.cx, b.cy) {
		return nil
	}
	r := dj.slump(delHandelse, int64(b.cx), int64(b.cy))
	if r.Float64() >= d.Chans {
		return nil
	}
	n := b.n
	// Rutan framför en gömd port, på chunkens norra eller västra kant.
	var porter [][2]int
	for i := 1; i < n-1; i++ {
		if b.at(i, 0) == rutaDold && b.at(i, 1) == rutaGolv {
			porter = append(porter, [2]int{i, 1})
		}
		if b.at(0, i) == rutaDold && b.at(1, i) == rutaGolv {
			porter = append(porter, [2]int{1, i})
		}
	}
	// En chunk med en gömd port får en port, om temat har en, eftersom de
	// gömda portarna är få; annars någon av de andra.
	vikter := map[string]float64{}
	for _, t := range d.Typer {
		if t.passar(tema, variant) && t.Sort == "port" && len(porter) > 0 {
			vikter[t.ID] = t.Vikt
		}
	}
	if len(vikter) == 0 {
		for _, t := range d.Typer {
			if t.passar(tema, variant) && t.Sort != "port" {
				vikter[t.ID] = t.Vikt
			}
		}
	}
	typ := d.typ(lottaNamn(r, vikter))
	if typ == nil {
		return nil
	}
	if typ.Sort == "port" {
		p := porter[r.IntN(len(porter))]
		return []ChunkHandelse{{typ.ID, p[0], p[1]}}
	}
	for range 30 {
		x, y := 2+r.IntN(n-4), 2+r.IntN(n-4)
		if b.at(x, y) == rutaGolv && !b.skyddad(x, y) {
			return []ChunkHandelse{{typ.ID, x, y}}
		}
	}
	return nil
}

// typ ger händelsen med id:t, eller nil.
func (d *Handelsedata) typ(id string) *Handelsetyp {
	for i := range d.Typer {
		if d.Typer[i].ID == id {
			return &d.Typer[i]
		}
	}
	return nil
}

// handelserna låter djupet göra det det gör: sporernas tid går, och varje
// vandrare som är nere och ser en punkt som inte har skett får den.
func (l *lobby) handelserna(k *grund.Kvall) {
	w := l.vand
	d := &l.data.Handelser
	dj := w.djup
	n := dj.n
	takt := k.Takt()
	sen := w.Natt != nil && (w.danat() || w.Natt.del(takt) >= 0.75)
	for nr, v := range w.vandrare() {
		if v.Sporer > 0 {
			v.Sporer--
		}
		if v.Uppe || v.Dod || v.sikt == nil || v.HandelseTakt > 0 && takt-v.HandelseTakt < l.data.takter(d.MinSek) {
			continue
		}
		cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	sok:
		for by := cy - 1; by <= cy+1; by++ {
			for bx := cx - 1; bx <= cx+1; bx++ {
				for _, h := range dj.Chunk(bx, by).Handelser {
					p := [2]int{bx*n + h.X, by*n + h.Y}
					nyckel := chunkNyckel(p[0], p[1])
					t := d.typ(h.Typ)
					if t == nil || w.Handelser[nyckel] && (t.IgenSek <= 0 || takt-w.HandelseNar[nyckel] < l.data.takter(t.IgenSek)) {
						continue
					}
					radie := t.Radie
					if sen {
						radie += d.NattRadie
					}
					if avstand([2]int{v.X, v.Y}, p) > radie || !v.ser(p[0], p[1]) {
						continue
					}
					if l.ske(nr, v, t, p, takt, sen) {
						if w.Handelser == nil {
							w.Handelser = map[string]bool{}
						}
						w.Handelser[nyckel] = true
						if t.IgenSek > 0 {
							if w.HandelseNar == nil {
								w.HandelseNar = map[string]int{}
							}
							w.HandelseNar[nyckel] = takt
						}
						v.HandelseTakt = takt
						break sok
					}
				}
			}
		}
	}
}

// ske låter händelsen t vid p ske för vandraren, om det den behöver finns.
// Svarar sant när den skedde.
func (l *lobby) ske(nr int, v *vandrare, t *Handelsetyp, p [2]int, takt int, sen bool) bool {
	w := l.vand
	rad := loggrad{Handelse: t.ID, Sen: sen}
	ljud := ljudvy{t.Ljud, takt, 0.8, p[0] - v.X, p[1] - v.Y}
	switch t.Sort {
	case "sikt":
		if !v.sporskydd() { // bitter rot skyddar (drycker.go)
			v.Sporer = l.data.takter(t.Sekunder)
		}
	case "port":
		if !w.oppnaPort(p) {
			return false
		}
		l.skickaChunkIgen(p)
	}
	l.loggaTill(nr, rad)
	if ljud.Sort != "" {
		v.hora(ljud)
	}
	return true
}

// oppnaPort gör den gömda porten bredvid p till golv, för båda och i
// bilden. Svarar falskt när där inte finns någon.
func (w *vandring) oppnaPort(p [2]int) bool {
	for _, h := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		q := [2]int{p[0] + h[0], p[1] + h[1]}
		if w.djup.Ruta(q[0], q[1]) == rutaDold {
			w.Oppnade = append(w.Oppnade, q)
			w.djup.oppna(q)
			return true
		}
	}
	return false
}

// oppna gör rutan till golv i chunken, och låter ljuset och sikten räknas
// om.
func (dj *Djup) oppna(q [2]int) {
	n := dj.n
	cx, cy := golvdiv(q[0], n), golvdiv(q[1], n)
	c := dj.Chunk(cx, cy)
	c.Rutor[(q[1]-cy*n)*n+(q[0]-cx*n)] = rutaGolv
	dj.ljus = map[[3]int]map[[2]int]bool{}
	dj.sken = nil
	dj.ljusversion++
}

// rasa fyller en trappa ner med sten, så att den blir golv
// (docs/hjartstenen.md, steg 2).
func (dj *Djup) rasa(q [2]int) { dj.oppna(q) }

// skickaChunkIgen låter alla sidor få chunken med p igen, med den öppnade
// porten.
func (l *lobby) skickaChunkIgen(p [2]int) {
	n := l.vand.djup.n
	c := [2]int{golvdiv(p[0], n), golvdiv(p[1], n)}
	for _, har := range l.skickat {
		delete(har, c)
	}
}

// handelseText ger händelsens text på kvällens språk, med hållet.
func (d *Data) handelseText(r loggrad) string {
	t := d.Handelser.typ(r.Handelse)
	if t == nil {
		return ""
	}
	text := t.Text
	if r.Sen && t.TextSen != "" {
		text = t.TextSen
	}
	return text
}

// sporerMinus är hur mycket kortare facklan lyser i sporerna.
func (v *vandrare) sporerMinus(d *Data) int {
	if v.Sporer <= 0 {
		return 0
	}
	minus := 0
	for _, t := range d.Handelser.Typer {
		if t.Sort == "sikt" {
			minus = max(minus, t.Minus)
		}
	}
	return minus
}

// ljudvy är ett ljud från en händelse: sorten, takten, hur starkt (0–1)
// och åt vilket håll, som sidan spelar.
type ljudvy struct {
	Sort   string  `json:"sort"`
	Takt   int     `json:"takt"`
	Styrka float64 `json:"styrka"`
	DX     int     `json:"dx"`
	DY     int     `json:"dy"`
}

// ljudMax är hur många ljud vandraren minns åt sidan.
const ljudMax = 12

// hora låter vandraren höra ljudet. Sidan spelar de ljud som har kommit
// sedan förra gången (ljuden.ts).
func (v *vandrare) hora(lj ljudvy) {
	v.ljud = append(v.ljud, lj)
	if len(v.ljud) > ljudMax {
		v.ljud = v.ljud[len(v.ljud)-ljudMax:]
	}
}

// later låter vandraren höra sig själv göra något, som ett hugg eller en
// klunk (docs/ljudet.md). Det hörs från där hen står, eller från dx, dy.
func (v *vandrare) later(sort string, dx, dy int) {
	v.hora(ljudvy{sort, v.nu, 1, dx, dy})
}

package main

// Händelserna (docs/rummen.md, del B): något djupet gör en gång medan en
// vandrare är nära. Generatorn lägger ut händelsepunkter i chunkarna från
// fröet, och en händelse sker när en vandrare som är nere ser punkten inom
// sin radie. Varje punkt sker en gång per vandring, och det den ändrar syns
// för båda och sparas i bilden. Koden kan några sorter; texterna, ljuden
// och siffrorna står i data/handelser.json.
//
//   - rad: en rad i loggen och ett ljud.
//   - spar: en rad om den andra, om hen har gått nära punkten nyss.
//   - riktning: en rad och ett ljud från hållet där den andra är, om hen
//     är nere, inte syns och inte är för långt bort.
//   - sikt: facklans radie blir mindre en stund.
//   - port: en gömd port vid punkten blir öppen.

import (
	"slices"
	"strings"

	"djupet/grund"
)

// Handelsedata är händelsernas siffror ur data/handelser.json.
type Handelsedata struct {
	// Chans är chansen för en händelsepunkt i en chunk, MinSek hur länge
	// det minst går mellan två händelser för en vandrare, NattRadie hur
	// mycket längre bort de sker när natten är sen, SparMinuter hur färska
	// den andras fotspår ska vara för ett spår, och RiktningChunks hur
	// långt bort den andra får vara för en riktning.
	Chans          float64       `json:"chans"`
	MinSek         float64       `json:"min_sekunder"`
	NattRadie      int           `json:"natt_radie"`
	SparMinuter    float64       `json:"spar_minuter"`
	RiktningChunks int           `json:"riktning_chunks"`
	Typer          []Handelsetyp `json:"typer"`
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
	// En delad händelse (delade.go): verkan hos den andra, dekoren som
	// står på punkten, spelkortets motiv och raden den andra får.
	Verkan    string `json:"verkan,omitempty"`
	Dekor     string `json:"dekor,omitempty"`
	Bild      string `json:"bild,omitempty"`
	TextAndra string `json:"text_andra,omitempty"`
}

// handelsesorter är sorterna koden kan.
var handelsesorter = []string{"rad", "spar", "riktning", "sikt", "port", "delad"}

// handelseljud är ljuden sidan kan spela för en händelse (ljuden.ts).
var handelseljud = []string{"damm", "eko", "knak", "vagn", "droppe", "klang", "puff", "vag", "ras"}

func (d *Handelsedata) kontrollera(k *grund.Kontroll, dj *Djupdata, motiv []string) {
	const fil = "handelser.json"
	if d.Chans < 0 || d.Chans > 1 || d.MinSek < 0 || d.MinSek > 600 || d.NattRadie < 0 || d.NattRadie > 10 {
		k.Fel(fil, "chans ska vara 0–1, min_sekunder 0–600 och natt_radie 0–10")
	}
	if d.SparMinuter <= 0 || d.SparMinuter > 60 || d.RiktningChunks < 1 || d.RiktningChunks > 10 {
		k.Fel(fil, "spar_minuter ska vara över 0 och högst 60, och riktning_chunks 1–10")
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
		if t.Ljud != "" && !slices.Contains(handelseljud, t.Ljud) {
			k.Fel(fil, "%s: okänt ljud %q, ska vara ett av %v", t.ID, t.Ljud, handelseljud)
		}
		if t.Vikt < 0 || t.Radie < 1 || t.Radie > 12 {
			k.Fel(fil, "%s: vikt 0 eller mer och radie 1–12", t.ID)
		}
		if t.Sort == "sikt" && (t.Minus < 1 || t.Minus > 8 || t.Sekunder <= 0 || t.Sekunder > 120) {
			k.Fel(fil, "%s: minus ska vara 1–8 och sekunder över 0 och högst 120", t.ID)
		}
		if t.Sort == "delad" {
			_, dekor := dj.Dekortyper[t.Dekor]
			if !slices.Contains(deladeVerkningar, t.Verkan) || !dekor || dj.Dekortyper[t.Dekor].Hog || t.TextAndra == "" || !slices.Contains(motiv, t.Bild) {
				k.Fel(fil, "%s: en delad händelse behöver en verkan av %v, en låg dekor, ett motiv och text_andra", t.ID, deladeVerkningar)
			}
		}
		if t.Sort == "riktning" && !strings.Contains(t.Text, "{hall}") {
			k.Fel(fil, "%s: en riktning behöver {hall} i texten", t.ID)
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
func (dj *Djup) lottaHandelse(b *bygget, tema string) []ChunkHandelse {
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
		if slices.Contains(t.Teman, tema) && t.Sort == "port" && len(porter) > 0 {
			vikter[t.ID] = t.Vikt
		}
	}
	if len(vikter) == 0 {
		for _, t := range d.Typer {
			if slices.Contains(t.Teman, tema) && t.Sort != "port" {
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
					if t == nil || w.Handelser[nyckel] || t.Sort == "delad" {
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
	d := &l.data.Handelser
	rad := loggrad{Handelse: t.ID, Sen: sen}
	ljud := ljudvy{t.Ljud, takt, 0.8, p[0] - v.X, p[1] - v.Y}
	switch t.Sort {
	case "spar":
		if !w.andraGickNara(nr, p, t.Radie, takt-l.data.takter(d.SparMinuter*60)) {
			return false
		}
	case "riktning":
		a, ok := w.andraNere(nr)
		if !ok || v.ser(a.X, a.Y) || avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) > d.RiktningChunks*w.djup.n {
			return false
		}
		dx, dy := a.X-v.X, a.Y-v.Y
		rad.Hall = vaderstreck(dx, dy)
		// Ljudet kommer från hållet där hen är, och AI:n kan följa det.
		ljud.DX, ljud.DY = max(-12, min(12, dx)), max(-12, min(12, dy))
		ljud.Sort = "klang"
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
		v.ljud = append(v.ljud, ljud)
		if len(v.ljud) > 6 {
			v.ljud = v.ljud[len(v.ljud)-6:]
		}
	}
	return true
}

// andraNere ger den andra vandraren om hen är nere.
func (w *vandring) andraNere(nr int) (*vandrare, bool) {
	for m, a := range w.vandrare() {
		if m != nr && !a.Uppe && !a.Dod {
			return a, true
		}
	}
	return nil, false
}

// andraGickNara är sant när den andra har lämnat ett fotspår inom radien
// från p efter takten fran.
func (w *vandring) andraGickNara(nr int, p [2]int, radie, fran int) bool {
	for m, a := range w.vandrare() {
		if m == nr {
			continue
		}
		for y := p[1] - radie; y <= p[1]+radie; y++ {
			for x := p[0] - radie; x <= p[0]+radie; x++ {
				if s, ok := a.Spar[chunkNyckel(x, y)]; ok && s.Takt >= fran {
					return true
				}
			}
		}
	}
	return false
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
	if r.Andra {
		text = t.TextAndra
	}
	if r.Hall != "" {
		key := "hall_" + r.Hall
		text = strings.ReplaceAll(text, "{hall}", d.Text(key))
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

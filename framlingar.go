package main

// Främlingarna (docs/djupet-lever.md, del B): de i djupet som inte är
// varelser. De anfaller inte, varelserna rör dem inte, och de står still
// på sin plats och gör inget på egen hand. Generatorn lägger ut dem med en
// egen slump, högst en i en chunk, så att resten av djupet blir som förut.
//
// F bredvid en främling öppnar samtalet: det hen säger och några val, som
// önskemålet t:val. Koden kan fem sorter; namnen, raderna och siffrorna
// står i data/framlingarna.json.
//
//   - handlare: den handelsresande, som köper och säljer för guld, också
//     facklans minuter och ett hjärta. Han minns under vandringen vad man
//     har sålt till honom.
//   - kvarbliven: sitter i ett ingångsrum längre ner. För en fackla säger
//     hen var närmaste trappa ner ligger.
//   - kartritare: ritar in trakten på pergamentet för guld, mer för
//     kompassen, och längst ner åt vilket håll hjärtat ligger.
//   - fange: bakom ett galler i kryptorna. Med dyrkarna kommer hen loss,
//     ger ett föremål och går upp själv. Efter dånet är gallret tomt.
//   - lyssnare: byter ett förbannat eller vänt föremål mot något bättre,
//     och hör det som sover i hjärtat.

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"djupet/grund"
)

// framlingssorter är sorterna koden kan.
var framlingssorter = []string{"handlare", "kvarbliven", "kartritare", "fange", "lyssnare"}

// Framlingstyp är en främling ur data/framlingarna.json.
type Framlingstyp struct {
	ID   string `json:"id"`
	Sort string `json:"sort"`
	// Namn är hur hen kallas i texterna, i bestämd form ("den
	// handelsresande"), och Bild spelkortets motiv, annars id:t.
	Namn string `json:"namn"`
	Bild string `json:"bild,omitempty"`
	// Chans är chansen i en chunk på nivåerna (1 överst) och i temana,
	// alla när teman saknas.
	Chans  float64  `json:"chans"`
	Nivaer [2]int   `json:"nivaer"`
	Teman  []string `json:"teman,omitempty"`
	Ljud   string   `json:"ljud"`
	// Mote är raden första gången man ser henom, Halsning det hen säger
	// när samtalet öppnas, Hors raden när man hör henom, Rader det hen
	// säger om djupet (från nivån fran) och Svar det hen säger efter ett
	// val.
	Mote     []string          `json:"mote"`
	Halsning []string          `json:"halsning"`
	Hors     []string          `json:"hors"`
	Rader    []Djuprad         `json:"rader,omitempty"`
	Svar     map[string]string `json:"svar,omitempty"`
}

// Djuprad är något en främling säger, från en nivå.
type Djuprad struct {
	Fran int    `json:"fran"`
	Text string `json:"text"`
}

// Framlingsdata är främlingarna ur data/framlingarna.json.
type Framlingsdata struct {
	// Hors är hur många rutor bort man hör en främling, och LjudSek hur
	// ofta.
	Hors    float64 `json:"hors"`
	LjudSek float64 `json:"ljud_sekunder"`
	// Handel är den handelsresandes priser: bas och per_fran guld för ett
	// föremål (per_fran gånger nivån det först finns på i kistorna),
	// dryck för en dryck, fackla för en fackla, och per_niva hur mycket
	// dyrare för varje nivå längre ner. salj är den del av priset han
	// betalar, packning hur mycket han har, och lyft hur många chunks
	// längre bort hans föremål lottas.
	Handel struct {
		Bas      float64 `json:"bas"`
		PerFran  float64 `json:"per_fran"`
		Dryck    float64 `json:"dryck"`
		Fackla   float64 `json:"fackla"`
		PerNiva  float64 `json:"per_niva"`
		Salj     float64 `json:"salj"`
		Packning int     `json:"packning"`
		Lyft     int     `json:"lyft"`
	} `json:"handel"`
	// Markligt är det han köper som inte är föremål: tid_sekunder av
	// facklan för tid_pris guld, och ett hjärta för hjarta_pris.
	Markligt struct {
		TidSek     float64 `json:"tid_sekunder"`
		TidPris    int     `json:"tid_pris"`
		HjartaPris int     `json:"hjarta_pris"`
	} `json:"markligt"`
	// Karta är kartritarens priser: pris och per_niva för trakten, radien i
	// chunks, kompass_radie när man ger henom kompassen, och hjartat_pris
	// för hållet till hjärtat från hjartat_fran.
	Karta struct {
		Pris         int `json:"pris"`
		PerNiva      int `json:"per_niva"`
		Radie        int `json:"radie"`
		KompassRadie int `json:"kompass_radie"`
		HjartatPris  int `json:"hjartat_pris"`
		HjartatFran  int `json:"hjartat_fran"`
	} `json:"karta"`
	Typer []Framlingstyp `json:"typer"`
}

func (d *Framlingsdata) kontrollera(k *grund.Kontroll, dj *Djupdata, motiv []string) {
	const fil = "framlingarna.json"
	if d.Hors < 1 || d.Hors > 40 || d.LjudSek < 1 || d.LjudSek > 120 {
		k.Fel(fil, "hors ska vara 1–40 och ljud_sekunder 1–120")
	}
	h := d.Handel
	if h.Bas < 0 || h.PerFran < 0 || h.Dryck < 0 || h.Fackla < 0 || h.PerNiva < 0 || h.PerNiva > 2 || h.Salj < 0 || h.Salj > 1 ||
		h.Packning < 1 || h.Packning > 8 || h.Lyft < 0 || h.Lyft > 20 {
		k.Fel(fil, "handel: priserna 0 eller mer, per_niva 0–2, salj 0–1, packning 1–8 och lyft 0–20")
	}
	m := d.Markligt
	if m.TidSek < 10 || m.TidSek > 300 || m.TidPris < 0 || m.HjartaPris < 0 {
		k.Fel(fil, "markligt: tid_sekunder 10–300, och priserna 0 eller mer")
	}
	c := d.Karta
	if c.Pris < 0 || c.PerNiva < 0 || c.Radie < 0 || c.Radie > 3 || c.KompassRadie < c.Radie || c.KompassRadie > 4 || c.HjartatPris < 0 || c.HjartatFran < 1 {
		k.Fel(fil, "karta: priserna 0 eller mer, radie 0–3, kompass_radie från radie till 4 och hjartat_fran minst 1")
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] || t.Namn == "" {
			k.Fel(fil, "varje främling behöver ett eget id och ett namn (%q)", t.ID)
		}
		sett[t.ID] = true
		if !slices.Contains(framlingssorter, t.Sort) {
			k.Fel(fil, "%s: okänd sort %q, ska vara en av %v", t.ID, t.Sort, framlingssorter)
		}
		if t.Chans < 0 || t.Chans > 1 || t.Nivaer[0] < 1 || t.Nivaer[1] < t.Nivaer[0] {
			k.Fel(fil, "%s: chans 0–1 och nivaer med den översta först, från 1", t.ID)
		}
		if len(t.Mote) == 0 || len(t.Halsning) == 0 || len(t.Hors) == 0 {
			k.Fel(fil, "%s behöver minst en rad i mote, halsning och hors", t.ID)
		}
		if !slices.Contains(motiv, motivFor(t.Bild, t.ID)) {
			k.Fel(fil, "%s har motivet %q, som inte står i spelkort.json", t.ID, motivFor(t.Bild, t.ID))
		}
		for _, id := range t.Teman {
			if !slices.ContainsFunc(dj.Teman, func(tm Temadata) bool { return tm.ID == id }) {
				k.Fel(fil, "%s: okänt tema %q", t.ID, id)
			}
		}
		for _, s := range framlingsSvar[t.Sort] {
			if t.Svar[s] == "" {
				k.Fel(fil, "%s saknar svaret %q", t.ID, s)
			}
		}
		if (t.Sort == "kvarbliven" || t.Sort == "lyssnare") && len(t.Rader) == 0 {
			k.Fel(fil, "%s behöver minst en rad om djupet", t.ID)
		}
	}
}

// framlingsSvar är svaren varje sort behöver.
var framlingsSvar = map[string][]string{
	"handlare":   {"kopt", "salt", "markligt", "inte_rad"},
	"kvarbliven": {"ge_fackla", "inga_trappor"},
	"kartritare": {"karta", "kompass", "hjartat"},
	"fange":      {"dyrka", "utan_dyrkar"},
	"lyssnare":   {"bytt", "vaknat", "mask", "mask_vaknat", "mask_inget"},
}

// typ ger främlingen med id:t, eller nil.
func (d *Framlingsdata) typ(id string) *Framlingstyp {
	for i := range d.Typer {
		if d.Typer[i].ID == id {
			return &d.Typer[i]
		}
	}
	return nil
}

// ChunkFramling är främlingen i en chunk: typen och rutan i chunken.
type ChunkFramling struct {
	Typ  string
	X, Y int
}

// lottaFramling lägger kanske en främling i chunken, med en egen slump:
// den första typen som passar och lottas. En kvarbliven sitter i ett
// ingångsrum längre ner, de andra på ett golv mitt i ett rum, där hen
// inte stänger någon väg.
func (dj *Djup) lottaFramling(b *bygget, c *Chunk, upptagen map[[2]int]bool) *ChunkFramling {
	d := dj.framlingar
	if d == nil || dj.arHuvudingang(c.CX, c.CY) {
		return nil
	}
	n := dj.n
	niva := dj.niva(c.CY) + 1
	ingang := dj.arIngang(c.CX, c.CY)
	r := dj.slump(delFramling, int64(c.CX), int64(c.CY))
	ledig := func(x, y int) bool {
		if !b.inne(x, y) || b.at(x, y) != rutaGolv || upptagen[[2]int{x, y}] {
			return false
		}
		// Alla åtta grannar ska gå att gå på, så att hen står i ett rum.
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if !b.inne(x+dx, y+dy) || !gangbar(b.at(x+dx, y+dy)) || upptagen[[2]int{x + dx, y + dy}] && (dx != 0 || dy != 0) && b.at(x+dx, y+dy) != rutaGolv {
					return false
				}
			}
		}
		return true
	}
	// Med en ram har varje nivå en handelsresande, i en chunk som fröet
	// lottar, och ingen annanstans (docs/storleken.md).
	handlarNiva := dj.begransad() && dj.d.Nivaer.MinstHandlare > 0
	for _, t := range d.Typer {
		x := r.Float64() // dras alltid, så att ordningen inte ändrar slumpen
		forsok := 60
		if handlarNiva && t.Sort == "handlare" {
			if h := dj.handlarChunken(niva - 1); h == nil || *h != [2]int{c.CX, c.CY} || niva < t.Nivaer[0] || niva > t.Nivaer[1] {
				continue
			}
			x, forsok = 0, 1000
		}
		if niva < t.Nivaer[0] || niva > t.Nivaer[1] || len(t.Teman) > 0 && !slices.Contains(t.Teman, c.Tema) && forsok == 60 ||
			(t.Sort == "kvarbliven") != ingang || x >= t.Chans {
			continue
		}
		if t.Sort == "kvarbliven" {
			// I ingångsrummet, i ett hörn en bit från trappan.
			m := [2]int{n / 2, n / 2}
			h := dj.d.Ingangsrum/2 - 1
			for _, s := range [][2]int{{-h, -h}, {h, -h}, {-h, h}, {h, h}} {
				if q := [2]int{m[0] + s[0], m[1] + s[1]}; b.inne(q[0], q[1]) && b.at(q[0], q[1]) == rutaGolv && !upptagen[q] {
					return &ChunkFramling{t.ID, q[0], q[1]}
				}
			}
			continue
		}
		for range forsok {
			x, y := 2+r.IntN(n-4), 2+r.IntN(n-4)
			if ledig(x, y) && !b.skyddad(x, y) {
				return &ChunkFramling{t.ID, x, y}
			}
		}
	}
	return nil
}

// handlarChunken ger chunken på nivån (0 överst) där den handelsresande
// står, när nivån har en ram: en lottad chunk innanför, inte ett
// ingångsrum och inte hjärtat.
func (dj *Djup) handlarChunken(niva int) *[2]int {
	if h, ok := dj.handlarChunk[niva]; ok {
		return h
	}
	var ut *[2]int
	alla := dj.chunkarInom(niva)
	for _, i := range dj.slump(delFramling, int64(niva), -3).Perm(len(alla)) {
		if c := alla[i]; !dj.arIngang(c[0], c[1]) && !dj.arBotten(c[0], c[1]) {
			ut = &c
			break
		}
	}
	if dj.handlarChunk == nil {
		dj.handlarChunk = map[int]*[2]int{}
	}
	dj.handlarChunk[niva] = ut
	return ut
}

// framlingLage är det som har hänt med en främling under vandringen:
// om vandraren har mött henom, om hen har gett det hen har (Gav), om
// fången har kommit loss, hur många rader om djupet hen har sagt, och när
// vandraren senast hörde henom.
type framlingLage struct {
	Mott   bool `json:"mott,omitempty"`
	Gav    bool `json:"gav,omitempty"`
	Fri    bool `json:"fri,omitempty"`
	Fragor int  `json:"fragor,omitempty"`
	Lat    int  `json:"lat,omitempty"`
}

// handlare är den handelsresandes packning. Det är samma handelsresande
// var man än möter honom, och det man säljer till honom finns i hans
// packning efteråt.
type handlare struct {
	Packning []foremal `json:"packning"`
}

// samtal är samtalet vandraren har öppnat: främlingens ruta, typen och det
// hen sa senast.
type samtal struct {
	X   int    `json:"x"`
	Y   int    `json:"y"`
	Typ string `json:"typ"`
	Rad string `json:"rad"`
}

// framlingPa är en främling i djupet: typen och rutan.
type framlingPa struct {
	t *Framlingstyp
	p [2]int
}

// lage ger det som har hänt med främlingen på p, och skapar det.
func (w *vandring) framlingensLage(p [2]int) *framlingLage {
	if w.Framlingar == nil {
		w.Framlingar = map[string]*framlingLage{}
	}
	k := chunkNyckel(p[0], p[1])
	f := w.Framlingar[k]
	if f == nil {
		f = &framlingLage{}
		w.Framlingar[k] = f
	}
	return f
}

// aktiv är sant för en främling som står där: fången som inte har kommit
// loss, och bara till dånet.
func (w *vandring) aktiv(f framlingPa) bool {
	if f.t.Sort != "fange" {
		return true
	}
	if w.danat() {
		return false
	}
	l := w.Framlingar[chunkNyckel(f.p[0], f.p[1])]
	return l == nil || !l.Fri
}

// framlingI ger främlingen i chunken, om hen står där.
func (w *vandring) framlingI(cx, cy int) (framlingPa, bool) {
	dj := w.djup
	if dj.framlingar == nil {
		return framlingPa{}, false
	}
	c := dj.Chunk(cx, cy)
	if c.Framling == nil {
		return framlingPa{}, false
	}
	t := dj.framlingar.typ(c.Framling.Typ)
	if t == nil {
		return framlingPa{}, false
	}
	f := framlingPa{t, [2]int{cx*dj.n + c.Framling.X, cy*dj.n + c.Framling.Y}}
	return f, w.aktiv(f)
}

// framlingVid ger främlingen som står på rutan, eller nil.
func (w *vandring) framlingVid(q [2]int) *Framlingstyp {
	n := w.djup.n
	if f, ok := w.framlingI(golvdiv(q[0], n), golvdiv(q[1], n)); ok && f.p == q {
		return f.t
	}
	return nil
}

// framlingarNara ger främlingarna som står inom två chunks från p.
func (w *vandring) framlingarNara(p [2]int) []framlingPa {
	n := w.djup.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	var ut []framlingPa
	for by := cy - chunkRadie; by <= cy+chunkRadie; by++ {
		for bx := cx - chunkRadie; bx <= cx+chunkRadie; bx++ {
			if f, ok := w.framlingI(bx, by); ok {
				ut = append(ut, f)
			}
		}
	}
	return ut
}

// bredvid ger främlingen alldeles bredvid vandraren, också snett.
func (w *vandring) framlingBredvid(v *vandrare) (framlingPa, bool) {
	for _, f := range w.framlingarNara([2]int{v.X, v.Y}) {
		if d := max(abs(f.p[0]-v.X), abs(f.p[1]-v.Y)); d == 1 {
			return f, true
		}
	}
	return framlingPa{}, false
}

// rad ger en av raderna, olika för olika främlingar.
func rad(rader []string, p [2]int) string {
	if len(rader) == 0 {
		return ""
	}
	return rader[(abs(p[0]*31+p[1]*17))%len(rader)]
}

// loggaFramlingar säger till första gången vandraren ser en främling, med
// en rad och ett kort.
func (l *lobby) loggaFramlingar() {
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		for _, f := range l.vand.framlingarNara([2]int{v.X, v.Y}) {
			lg := l.vand.framlingensLage(f.p)
			if lg.Mott || !v.ser(f.p[0], f.p[1]) {
				continue
			}
			lg.Mott = true
			text := rad(f.t.Mote, f.p)
			l.loggaTill(nr, loggrad{Framling: f.t.ID, Text: "mote", Nr: f.p[0]*31 + f.p[1]*17})
			l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(f.t.Bild, f.t.ID), Rubrik: f.t.Namn, Text: text})
		}
	}
}

// framlingText ger en rad i journalen om en främling.
func (d *Data) framlingText(r loggrad) string {
	t := d.Framlingarna.typ(r.Framling)
	if t == nil {
		return ""
	}
	p := [2]int{r.Nr, 0}
	switch r.Text {
	case "mote":
		return rad(t.Mote, p)
	case "hors":
		return fyll(rad(t.Hors, p), r.Vars...)
	}
	return ""
}

// horFramlingar låter vandraren höra främlingarna nära som hen inte ser.
func (l *lobby) horFramlingar(nr int, v *vandrare, takt int, r float64) {
	d := l.data
	for _, f := range l.vand.framlingarNara([2]int{v.X, v.Y}) {
		a := avstand([2]int{v.X, v.Y}, f.p)
		if float64(a) > r || v.ser(f.p[0], f.p[1]) {
			continue
		}
		lg := l.vand.framlingensLage(f.p)
		if lg.Lat > 0 && takt-lg.Lat < d.takter(d.Framlingarna.LjudSek) {
			continue
		}
		lg.Lat = takt
		l.hor(nr, v, ljudvy{f.t.Ljud, takt, 0, f.p[0] - v.X, f.p[1] - v.Y}, a, r, loggrad{Framling: f.t.ID, Text: "hors", Nr: f.p[0]})
	}
}

// tala öppnar samtalet med främlingen bredvid vandraren, om någon står
// där. Svarar sant när ett samtal öppnades.
func (l *lobby) tala(nr int, v *vandrare) bool {
	f, ok := l.vand.framlingBredvid(v)
	if !ok {
		return false
	}
	lg := l.vand.framlingensLage(f.p)
	if !lg.Mott {
		lg.Mott = true
		l.loggaTill(nr, loggrad{Framling: f.t.ID, Text: "mote", Nr: f.p[0]*31 + f.p[1]*17})
	}
	if f.t.Sort == "handlare" {
		l.oppnaPackningen(f)
	}
	v.Samtal = &samtal{f.p[0], f.p[1], f.t.ID, rad(f.t.Halsning, f.p)}
	v.Hall, v.Mal, v.Minst = "", nil, ""
	return true
}

// samtalensTakt stänger samtalet när vandraren har gått därifrån, och
// öppnar det när hen har gått fram till en främling hen tryckte på.
func (l *lobby) samtalensTakt(nr int, v *vandrare) {
	if s := v.Samtal; s != nil {
		f := l.vand.framlingVid([2]int{s.X, s.Y})
		if f == nil || max(abs(s.X-v.X), abs(s.Y-v.Y)) != 1 {
			v.Samtal = nil
		}
	}
	if v.Mal != nil && l.vand.framlingVid(*v.Mal) != nil && max(abs(v.Mal[0]-v.X), abs(v.Mal[1]-v.Y)) <= 1 {
		v.Mal = nil
		l.tala(nr, v)
	}
}

// oppnaPackningen fyller den handelsresandes packning första gången man
// talar med honom: en läkedryck och det han har hittat längre ner.
func (l *lobby) oppnaPackningen(f framlingPa) {
	w := l.vand
	if w.Handlare != nil {
		return
	}
	d := l.data
	h := &handlare{}
	r := w.djup.slump(delHandlare)
	n := w.djup.n
	cx, cy := golvdiv(f.p[0], n), golvdiv(f.p[1], n)
	a := w.djup.Avstand(cx, cy) + d.Framlingarna.Handel.Lyft
	if d.foremalstyp("lakedryck") != nil {
		h.Packning = append(h.Packning, w.nyttForemal("lakedryck"))
	}
	for len(h.Packning) < d.Framlingarna.Handel.Packning {
		typ := lottaForemal(d.Foremal.Typer, a, w.djup.Chunk(cx, cy).Tema, r)
		if typ == "" {
			break
		}
		h.Packning = append(h.Packning, w.nyttForemal(typ))
	}
	w.Handlare = h
}

// nivaFaktor är hur mycket dyrare det är på vandrarens nivå.
func (l *lobby) nivaFaktor(v *vandrare) float64 {
	return 1 + l.data.Framlingarna.Handel.PerNiva*float64(l.vand.djup.nivaFor(v.Y))
}

// femtal avrundar till närmaste fem guld, minst fem.
func femtal(x float64) int { return max(5, int(math.Round(x/5))*5) }

// pris är vad den handelsresande tar för ett föremål på vandrarens nivå.
// Det som finns först längre ner är dyrare.
func (l *lobby) pris(v *vandrare, t *Foremalstyp) int {
	h := l.data.Framlingarna.Handel
	bas := h.Dryck
	if t.Dryck == nil {
		fran := 0
		for _, w := range t.Vikter {
			if w.Vikt > 0 {
				fran = w.Fran
				break
			}
		}
		bas = h.Bas + h.PerFran*float64(fran)
	}
	return femtal(bas * l.nivaFaktor(v))
}

// saljbar är sant för det den handelsresande köper: inte hjärtstenen.
func saljbar(t *Foremalstyp) bool {
	return t != nil && t.ID != "hjartstenen"
}

// valvy är ett val i samtalet: önskemålets val, texten och om det går.
type valvy struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Kan  bool   `json:"kan"`
}

// samtalvy är samtalet som sidan visar.
type samtalvy struct {
	Namn string  `json:"namn"`
	Bild string  `json:"bild"`
	Rad  string  `json:"rad"`
	Val  []valvy `json:"val"`
}

// samtalet ger vyn av samtalet vandraren har öppnat, eller nil.
func (l *lobby) samtalet(v *vandrare) *samtalvy {
	s := v.Samtal
	if s == nil || v.Uppe || v.Dod {
		return nil
	}
	t := l.data.Framlingarna.typ(s.Typ)
	if t == nil {
		return nil
	}
	return &samtalvy{storForsta(t.Namn), motivFor(t.Bild, t.ID), s.Rad, l.valen(v, t, [2]int{s.X, s.Y})}
}

// harTyp ger föremålet av typen i ryggsäcken eller på dockan.
func (v *vandrare) harTyp(typ string) (foremal, bool) {
	for _, f := range append(append([]foremal{}, v.Ryggsack...), v.Pa...) {
		if f.Typ == typ {
			return f, true
		}
	}
	return foremal{}, false
}

// valen ger valen i samtalet med främlingen t på p.
func (l *lobby) valen(v *vandrare, t *Framlingstyp, p [2]int) []valvy {
	d := l.data
	fd := &d.Framlingarna
	lg := l.vand.framlingensLage(p)
	niva := l.vand.djup.nivaFor(v.Y) + 1
	var ut []valvy
	val := func(id string, kan bool, key string, vars ...string) {
		ut = append(ut, valvy{id, d.Text(key, vars...), kan})
	}
	switch t.Sort {
	case "handlare":
		if h := l.vand.Handlare; h != nil {
			for _, f := range h.Packning {
				if ft := d.foremalstyp(f.Typ); ft != nil {
					pris := l.pris(v, ft)
					val("kop:"+strconv.Itoa(f.ID), v.Guld >= pris, "val_kop", "namn", ft.Namn, "pris", strconv.Itoa(pris))
				}
			}
		}
		pf := femtal(fd.Handel.Fackla * l.nivaFaktor(v))
		val("fackla", v.Guld >= pf && v.Facklor < d.Sikten.FacklorMax, "val_fackla", "pris", strconv.Itoa(pf))
		salda := 0
		for _, f := range v.Ryggsack {
			if ft := d.foremalstyp(f.Typ); saljbar(ft) && salda < 5 {
				salda++
				val("salj:"+strconv.Itoa(f.ID), true, "val_salj", "namn", ft.Namn, "pris", strconv.Itoa(femtal(float64(l.pris(v, ft))*fd.Handel.Salj)))
			}
		}
		m := fd.Markligt
		val("tid", v.Fackla > d.takter(m.TidSek)+d.takter(20), "val_tid", "n", strconv.Itoa(int(math.Round(m.TidSek/60))), "pris", strconv.Itoa(m.TidPris))
		val("hjarta", v.MaxLiv > 2, "val_hjarta", "pris", strconv.Itoa(m.HjartaPris))
	case "kvarbliven":
		val("ge_fackla", !lg.Gav && v.Facklor > 0, "val_ge_fackla")
		val("fraga", true, "val_fraga")
	case "kartritare":
		pris := fd.Karta.Pris + fd.Karta.PerNiva*(niva-1)
		val("karta", !lg.Gav && v.Guld >= pris, "val_karta", "pris", strconv.Itoa(pris))
		_, kompass := v.harTyp("kompass")
		val("kompass", !lg.Gav && kompass, "val_kompass")
		if niva >= fd.Karta.HjartatFran {
			val("hjartat", v.Guld >= fd.Karta.HjartatPris, "val_hjartat", "pris", strconv.Itoa(fd.Karta.HjartatPris))
		}
	case "fange":
		val("dyrka", l.harDyrkar(v), "val_dyrka")
	case "lyssnare":
		for _, f := range append(append([]foremal{}, v.Ryggsack...), v.Pa...) {
			if ft := d.foremalstyp(f.Typ); ft != nil && !lg.Gav && (ft.Forbannad || f.Vant) {
				val("ge:"+strconv.Itoa(f.ID), true, "val_ge", "namn", ft.Namn)
			}
		}
		if _, mask := v.harTyp("mask_i_sacken"); mask {
			val("mask", true, "val_mask")
		}
		val("lyssna", true, "val_lyssna")
	}
	val("ga", true, "val_ga")
	return ut
}

// harDyrkar är sant när vandraren har dyrkarna, på sig eller i säcken.
func (l *lobby) harDyrkar(v *vandrare) bool {
	_, ok := v.harTyp("dyrkar")
	return ok || l.data.varde(v, "dyrka", 0) > 0
}

// tolkaVal läser önskemålet t:val.
func tolkaVal(o string) (string, bool) {
	s, ok := strings.CutPrefix(o, "t:")
	if !ok || s == "" || len(s) > 24 {
		return "", false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == ':') {
			return "", false
		}
	}
	return s, true
}

// valj gör valet i samtalet, om det går.
func (l *lobby) valj(nr int, v *vandrare, id string) {
	s := v.Samtal
	if s == nil {
		return
	}
	if id == "ga" {
		v.Samtal = nil
		return
	}
	d := l.data
	t := d.Framlingarna.typ(s.Typ)
	p := [2]int{s.X, s.Y}
	if t == nil || l.vand.framlingVid(p) == nil {
		v.Samtal = nil
		return
	}
	kan := false
	for _, val := range l.valen(v, t, p) {
		if val.ID == id {
			kan = val.Kan
		}
	}
	if !kan {
		if t.Sort == "handlare" {
			s.Rad = t.Svar["inte_rad"]
		} else if t.Sort == "fange" {
			s.Rad = t.Svar["utan_dyrkar"]
		}
		return
	}
	lg := l.vand.framlingensLage(p)
	sort, arg, _ := strings.Cut(id, ":")
	foremalsID, _ := strconv.Atoi(arg)
	switch t.Sort {
	case "handlare":
		l.handla(nr, v, t, sort, foremalsID)
	case "kvarbliven":
		switch sort {
		case "ge_fackla":
			v.Facklor--
			lg.Gav = true
			s.Rad = l.visaTrappan(v, t, p)
			l.loggaTill(nr, loggrad{Key: "logg_framling_sa", Vars: []string{"namn", storForsta(t.Namn), "rad", s.Rad}})
		case "fraga":
			s.Rad = l.djupRad(t, lg, v)
		}
	case "kartritare":
		switch sort {
		case "karta":
			v.Guld -= d.Framlingarna.Karta.Pris + d.Framlingarna.Karta.PerNiva*l.vand.djup.nivaFor(v.Y)
			lg.Gav = true
			l.ritaIn(v, d.Framlingarna.Karta.Radie)
			l.ritaInTrapporna(v)
			s.Rad = t.Svar["karta"]
			l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: s.Rad})
		case "kompass":
			f, _ := v.harTyp("kompass")
			l.taBortForemal(v, f.ID)
			lg.Gav = true
			l.ritaIn(v, d.Framlingarna.Karta.KompassRadie)
			s.Rad = t.Svar["kompass"]
			l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: s.Rad})
		case "hjartat":
			v.Guld -= d.Framlingarna.Karta.HjartatPris
			s.Rad = l.hallTillHjartat(v, t)
			l.loggaTill(nr, loggrad{Key: "logg_framling_sa", Vars: []string{"namn", storForsta(t.Namn), "rad", s.Rad}})
		}
	case "fange":
		lg.Fri = true
		f := l.gava(v, p, 2)
		s.Rad = t.Svar["dyrka"]
		l.loggaTill(nr, loggrad{Key: "logg_framling_sa", Vars: []string{"namn", storForsta(t.Namn), "rad", s.Rad}})
		l.kortGava(v, t, s.Rad, f)
		v.Samtal = nil
	case "lyssnare":
		switch sort {
		case "ge":
			l.taBortForemal(v, foremalsID)
			lg.Gav = true
			f := l.gava(v, p, 4)
			s.Rad = t.Svar["bytt"]
			l.kortGava(v, t, s.Rad, f)
		case "mask":
			f, _ := v.harTyp("mask_i_sacken")
			l.taBortForemal(v, f.ID)
			s.Rad = l.maskensSvar(v, t)
			l.loggaTill(nr, loggrad{Key: "logg_framling_sa", Vars: []string{"namn", storForsta(t.Namn), "rad", s.Rad}})
			l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: s.Rad})
		case "lyssna":
			if l.hjartatVaket() {
				s.Rad = t.Svar["vaknat"]
			} else {
				s.Rad = l.djupRad(t, lg, v)
			}
		}
	}
}

// handla köper eller säljer hos den handelsresande.
func (l *lobby) handla(nr int, v *vandrare, t *Framlingstyp, sort string, id int) {
	d := l.data
	fd := &d.Framlingarna
	h := l.vand.Handlare
	s := v.Samtal
	switch sort {
	case "kop":
		for i, f := range h.Packning {
			ft := d.foremalstyp(f.Typ)
			if f.ID != id || ft == nil {
				continue
			}
			pris := l.pris(v, ft)
			v.Guld -= pris
			h.Packning = slices.Delete(h.Packning, i, i+1)
			f.X, f.Y = nyttLage(len(v.Ryggsack))
			f.Buren = 0
			v.Ryggsack = append(v.Ryggsack, f)
			s.Rad = t.Svar["kopt"]
			l.loggaTill(nr, loggrad{Key: "logg_kopte", Vars: []string{"namn", ft.Namn, "pris", strconv.Itoa(pris)}})
			l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(ft.Bild, ft.ID), Rubrik: ft.Namn, Text: ft.Kort,
				Rader: append(d.foremalsRaderFor(ft, f), kortrad{d.Text("rad_betalade", "guld", strconv.Itoa(pris)), "gold"})})
			return
		}
	case "fackla":
		pris := femtal(fd.Handel.Fackla * l.nivaFaktor(v))
		v.Guld -= pris
		v.Facklor++
		s.Rad = t.Svar["kopt"]
		l.kortUr(v, "fackla_hittad", l.radFacklor(v))
	case "salj":
		for i, f := range v.Ryggsack {
			ft := d.foremalstyp(f.Typ)
			if f.ID != id || !saljbar(ft) {
				continue
			}
			pris := femtal(float64(l.pris(v, ft)) * fd.Handel.Salj)
			v.Guld += pris
			v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
			h.Packning = append(h.Packning, f)
			s.Rad = t.Svar["salt"]
			l.loggaTill(nr, loggrad{Key: "logg_salde", Vars: []string{"namn", ft.Namn, "pris", strconv.Itoa(pris)}})
			return
		}
	case "tid":
		m := fd.Markligt
		v.Fackla -= d.takter(m.TidSek)
		v.Guld += m.TidPris
		s.Rad = t.Svar["markligt"]
		l.loggaTill(nr, loggrad{Key: "logg_salde_tid", Vars: []string{"pris", strconv.Itoa(m.TidPris)}})
		l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: s.Rad,
			Rader: []kortrad{{d.Text("rad_salde_tid"), "varn"}, {d.Text("rad_fick", "guld", strconv.Itoa(m.TidPris)), "gold"}}})
	case "hjarta":
		m := fd.Markligt
		v.SaltaHjartan++
		l.efterDockan(v)
		v.Guld += m.HjartaPris
		s.Rad = t.Svar["markligt"]
		l.loggaTill(nr, loggrad{Key: "logg_salde_hjarta", Vars: []string{"pris", strconv.Itoa(m.HjartaPris)}})
		l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: s.Rad,
			Rader: []kortrad{{d.Text("rad_salde_hjarta"), "varn"}, {d.Text("rad_fick", "guld", strconv.Itoa(m.HjartaPris)), "gold"}}})
	}
}

// taBortForemal tar föremålet ur ryggsäcken eller av dockan, också ett
// förbannat.
func (l *lobby) taBortForemal(v *vandrare, id int) {
	v.Ryggsack = slices.DeleteFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
	fore := len(v.Pa)
	v.Pa = slices.DeleteFunc(v.Pa, func(f foremal) bool { return f.ID == id })
	if len(v.Pa) != fore {
		l.efterDockan(v)
	}
}

// gava ger vandraren ett föremål från främlingen på p, lottat lyft chunks
// längre bort än där hen står, i ryggsäcken.
func (l *lobby) gava(v *vandrare, p [2]int, lyft int) *foremal {
	w := l.vand
	n := w.djup.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	r := w.djup.slump(delFramling, int64(p[0]), int64(p[1]), int64(lyft))
	a := w.djup.Avstand(cx, cy) + l.data.Framlingarna.Handel.Lyft + lyft
	typ := lottaForemal(l.data.Foremal.Typer, a, w.djup.Chunk(cx, cy).Tema, r)
	if typ == "" {
		return nil
	}
	f := w.nyttForemal(typ)
	f.X, f.Y = nyttLage(len(v.Ryggsack))
	v.Ryggsack = append(v.Ryggsack, f)
	return &f
}

// kortGava är kortet när en främling ger något.
func (l *lobby) kortGava(v *vandrare, t *Framlingstyp, text string, f *foremal) {
	var rader []kortrad
	if f != nil {
		if ft := l.data.foremalstyp(f.Typ); ft != nil {
			rader = append(rader, kortrad{l.data.Text("rad_gav_dig", "namn", ft.Namn), "gold"})
		}
	}
	l.laggKort(v, spelkort{Slag: "motet", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: text, Rader: rader})
}

// djupRad ger nästa rad om djupet som främlingen kan säga på nivån.
func (l *lobby) djupRad(t *Framlingstyp, lg *framlingLage, v *vandrare) string {
	niva := l.vand.djup.nivaFor(v.Y) + 1
	var rader []string
	for _, r := range t.Rader {
		if niva >= r.Fran {
			rader = append(rader, r.Text)
		}
	}
	if len(rader) == 0 {
		return ""
	}
	s := rader[lg.Fragor%len(rader)]
	lg.Fragor++
	return s
}

// hjartatVaket är sant när det som sover i hjärtat har vaknat och lever.
func (l *lobby) hjartatVaket() bool {
	for _, e := range l.vand.Varelser {
		if t := l.data.varelsetyp(e.Typ); t != nil && t.Hjartat && e.Liv > 0 && e.Syssla != "sover" {
			return true
		}
	}
	return l.vand.Vaknat
}

// visaTrappan låter den kvarblivna säga var närmaste trappa ner ligger,
// utom den i hens eget rum, och lägger den på pergamentet.
func (l *lobby) visaTrappan(v *vandrare, t *Framlingstyp, p [2]int) string {
	dj := l.vand.djup
	n := dj.n
	hcx, hcy := golvdiv(p[0], n), golvdiv(p[1], n)
	q, ok := dj.narmasteChunk(v.X, v.Y, func(cx, cy int) bool { return dj.arNer(cx, cy) && (cx != hcx || cy != hcy) }, dj.mitten)
	if !ok {
		return t.Svar["inga_trappor"]
	}
	for y := q[1] - 2; y <= q[1]+2; y++ {
		for x := q[0] - 2; x <= q[0]+2; x++ {
			v.markera(n, x, y)
		}
	}
	if !slices.Contains(v.Nertrappor, q) {
		v.Nertrappor = append(v.Nertrappor, q)
	}
	l.skickaChunkIgen(q)
	mot := "mot_" + vaderstreck(q[0]-v.X, q[1]-v.Y)
	return fyll(t.Svar["ge_fackla"], "hall", l.data.Text(mot))
}

// ritaIn lägger chunkarna inom radien runt vandraren på pergamentet, som
// om hen hade sett dem.
func (l *lobby) ritaIn(v *vandrare, radie int) {
	dj := l.vand.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - radie; by <= cy+radie; by++ {
		for bx := cx - radie; bx <= cx+radie; bx++ {
			if !dj.inom(bx, by) {
				continue // berget utanför nivån (docs/storleken.md)
			}
			c := dj.Chunk(bx, by)
			for i, r := range c.Rutor {
				x, y := i%n, i/n
				// Golvet och murarna bredvid det, inte berget.
				if gangbar(r) || r != rutaVagg || dj.vidGolv(c, x, y) {
					v.markera(n, bx*n+x, by*n+y)
				}
			}
			l.skickaChunkIgen([2]int{bx * n, by * n})
		}
	}
}

// ritaInTrapporna ritar in trapporna ner på nivån, med rummet runt dem,
// när nivån har en ram (docs/storleken.md): kartritaren vet var de är.
func (l *lobby) ritaInTrapporna(v *vandrare) {
	dj := l.vand.djup
	n, h := dj.n, dj.d.Ingangsrum/2+1
	for _, k := range dj.chunkarInom(dj.nivaFor(v.Y)) {
		if !dj.arNer(k[0], k[1]) {
			continue
		}
		m := dj.mitten(k[0], k[1])
		for y := m[1] - h; y <= m[1]+h; y++ {
			for x := m[0] - h; x <= m[0]+h; x++ {
				v.markera(n, x, y)
			}
		}
		if !slices.Contains(v.Nertrappor, m) {
			v.Nertrappor = append(v.Nertrappor, m)
		}
		l.skickaChunkIgen([2]int{k[0] * n, k[1] * n})
	}
}

// vidGolv är sant för en ruta i chunken med en gångbar granne.
func (dj *Djup) vidGolv(c *Chunk, x, y int) bool {
	n := dj.n
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if xx, yy := x+dx, y+dy; xx >= 0 && yy >= 0 && xx < n && yy < n && gangbar(c.Rutor[yy*n+xx]) {
				return true
			}
		}
	}
	return false
}

// hallTillHjartat låter kartritaren säga åt vilket håll hjärtat ligger,
// längst ner rakt under, men inte vägen dit.
func (l *lobby) hallTillHjartat(v *vandrare, t *Framlingstyp) string {
	dx, dy, ok := l.vand.djup.hjartatFran(v)
	if !ok {
		return t.Svar["hjartat"]
	}
	mot := "mot_" + vaderstreck(dx, dy)
	return fyll(t.Svar["hjartat"], "hall", l.data.Text(mot))
}

// hjartatFran ger hur långt det är till närmaste hjärta på botten, rakt
// under vandraren.
func (dj *Djup) hjartatFran(v *vandrare) (int, int, bool) {
	steg := dj.d.Nivaer.Max - 1 - dj.nivaFor(v.Y)
	under := v.Y + steg*dj.d.Nivaer.Band*dj.n
	q, ok := dj.narmasteBotten(v.X, under)
	return q[0] - v.X, q[1] - under, ok
}

// maskensSvar låter den som lyssnar äta masken och säga åt vilket håll
// hjärtat ligger och om det som sover har vaknat (docs/punkterna.md, I3).
// Hållet blir en nål på pergamentet, maskNal chunks bort.
func (l *lobby) maskensSvar(v *vandrare, t *Framlingstyp) string {
	dj := l.vand.djup
	nyckel := "mask"
	if l.hjartatVaket() {
		nyckel = "mask_vaknat"
	}
	dx, dy, ok := dj.hjartatFran(v)
	if !ok {
		return t.Svar["mask_inget"]
	}
	if dx != 0 || dy != 0 {
		langd := math.Hypot(float64(dx), float64(dy))
		bort := float64(maskNal * dj.n)
		if langd < bort {
			bort = langd
		}
		x := v.X + int(math.Round(float64(dx)/langd*bort))
		y := v.Y + int(math.Round(float64(dy)/langd*bort))
		v.sattNal(nal{x, y, "mal"}, l.data)
	}
	mot := "mot_" + vaderstreck(dx, dy)
	return fyll(t.Svar[nyckel], "hall", l.data.Text(mot))
}

// maskNal är hur många chunks bort nålen från masken sätts.
const maskNal = 2

// framlingvy är en främling som sidan ritar.
type framlingvy struct {
	Typ  string `json:"typ"`
	Sort string `json:"sort"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

// syndaFramlingar ger främlingarna vandraren ser.
func (l *lobby) syndaFramlingar(jag *vandrare) []framlingvy {
	var ut []framlingvy
	for _, f := range l.vand.framlingarNara([2]int{jag.X, jag.Y}) {
		if jag.ser(f.p[0], f.p[1]) {
			ut = append(ut, framlingvy{f.t.ID, f.t.Sort, f.p[0], f.p[1]})
		}
	}
	return ut
}

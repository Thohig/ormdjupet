package main

// Spåren av den andra (docs/sparen.md): det man ser av att den andra har
// varit här. Fotspåren läggs på rutan vandraren lämnar och bleknar bort
// efter fotspar_sekunder; man ser bara den andras, och bara där man ser.

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"djupet/grund"
)

// Spardata är spårens siffror ur data/sparen.json.
type Spardata struct {
	FotsparSek      float64        `json:"fotspar_sekunder"`
	UppsattBrinntid float64        `json:"uppsatt_brinntid"`
	TeckenMax       int            `json:"tecken_max"`
	Tecken          []Teckentyp    `json:"tecken"`
	Ljud            map[string]int `json:"ljud"`
	VilaTillsammans float64        `json:"vila_tillsammans"`
	LjudVarSek      float64        `json:"ljud_var_sekunder"`
	// Nara är hur många rutor isär två står nära varandra (nara.go), och
	// Naradata det som händer då.
	Nara int `json:"nara"`
	Naradata
}

// ljudsorter är ljuden som hörs genom väggarna, med en text ljud_<sort> i
// spelarsidan.json.
var ljudsorter = []string{"strid", "skrik", "falla", "klocka", "dor"}

// Teckentyp är ett tecken man kan rista ur data/sparen.json.
type Teckentyp struct {
	ID   string `json:"id"`
	Glyf string `json:"glyf"`
	Namn string `json:"namn"`
	Text string `json:"text"`
}

func (d *Spardata) kontrollera(k *grund.Kontroll) {
	const fil = "sparen.json"
	if d.FotsparSek < 5 || d.FotsparSek > 1800 {
		k.Fel(fil, "fotspar_sekunder ska vara 5–1800 (%g)", d.FotsparSek)
	}
	if d.UppsattBrinntid < 10 || d.UppsattBrinntid > 3600 {
		k.Fel(fil, "uppsatt_brinntid ska vara 10–3600 (%g)", d.UppsattBrinntid)
	}
	if d.TeckenMax < 1 || d.TeckenMax > 500 {
		k.Fel(fil, "tecken_max ska vara 1–500 (%d)", d.TeckenMax)
	}
	sett := map[string]bool{}
	for _, t := range d.Tecken {
		if t.ID == "" || sett[t.ID] || strings.ContainsAny(t.ID, ",:") || t.Glyf == "" || t.Namn == "" || t.Text == "" {
			k.Fel(fil, "tecknet %q saknar id, glyf, namn eller text, eller har samma id som ett annat", t.ID)
		}
		sett[t.ID] = true
	}
	if len(d.Tecken) == 0 {
		k.Fel(fil, "inga tecken")
	}
	for _, s := range ljudsorter {
		if r := d.Ljud[s]; r < 1 || r > 300 {
			k.Fel(fil, "ljud.%s ska vara 1–300 rutor (%d)", s, r)
		}
	}
	if len(d.Ljud) != len(ljudsorter) {
		k.Fel(fil, "ljud ska ha precis %v", ljudsorter)
	}
	if d.VilaTillsammans <= 0 || d.VilaTillsammans > 1 {
		k.Fel(fil, "vila_tillsammans ska vara över 0 och högst 1 (%g)", d.VilaTillsammans)
	}
	if d.LjudVarSek < 0 || d.LjudVarSek > 120 {
		k.Fel(fil, "ljud_var_sekunder ska vara 0–120 (%g)", d.LjudVarSek)
	}
	if d.Nara < 1 || d.Nara > 10 {
		k.Fel(fil, "nara ska vara 1–10 (%d)", d.Nara)
	}
	d.Naradata.kontrollera(k)
}

// fotspar är ett fotspår: takten då det lades och hållet vandraren gick.
type fotspar struct {
	Takt int `json:"t"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
}

// laggSpar lägger ett fotspår på rutan vandraren lämnade. Ett nytt spår på
// samma ruta ersätter det gamla.
func (v *vandrare) laggSpar(takt int, dj *Djup) {
	if dj.IVatten(v.FranX, v.FranY) {
		return // vattnet tar fotspåren
	}
	if v.Spar == nil {
		v.Spar = map[string]fotspar{}
	}
	v.Spar[chunkNyckel(v.FranX, v.FranY)] = fotspar{takt, v.X - v.FranX, v.Y - v.FranY}
}

// glomSpar tar bort fotspåren som har bleknat bort. Den körs då och då,
// inte varje takt.
func (w *vandring) glomSpar(takt int, d *Data) {
	if takt%50 != 0 {
		return
	}
	grans := d.takter(d.Sparen.FotsparSek)
	for _, v := range w.vandrare() {
		for k, f := range v.Spar {
			if takt-f.Takt >= grans {
				delete(v.Spar, k)
			}
		}
	}
}

// sparvy är ett fotspår som sidan ritar.
type sparvy struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Nr   int `json:"nr"`
	Takt int `json:"takt"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
}

// syndaSpar ger den andras fotspår på rutor jag ser nu.
func (l *lobby) syndaSpar(jag *vandrare, nr, takt int) []sparvy {
	if jag.Uppe || jag.Dod {
		return nil
	}
	grans := l.data.takter(l.data.Sparen.FotsparSek)
	var ut []sparvy
	for n, w := range l.vand.vandrare() {
		if n == nr {
			continue
		}
		for k, f := range w.Spar {
			x, y, ok := tolkaChunkNyckel(k)
			if ok && takt-f.Takt < grans && jag.ser(x, y) {
				ut = append(ut, sparvy{x, y, n, f.Takt, f.DX, f.DY})
			}
		}
	}
	sort.Slice(ut, func(i, j int) bool { return ut[i].Y < ut[j].Y || ut[i].Y == ut[j].Y && ut[i].X < ut[j].X })
	return ut
}

// uppsatt är en fackla en vandrare har satt upp på en mur: muren, hållet
// den lyser åt, takten då den slocknar och vem som satte upp den.
type uppsatt struct {
	X        int `json:"x"`
	Y        int `json:"y"`
	Hall     int `json:"hall"`
	Slocknar int `json:"slocknar"`
	Nr       int `json:"nr"`
}

// murForFackla ger muren norr eller väster om vandraren där en fackla kan
// sättas upp: en vanlig mur utan en fackla som lyser.
func (w *vandring) murForFackla(v *vandrare) (uppsatt, bool) {
	dj := w.djup
	for _, m := range []uppsatt{{X: v.X, Y: v.Y - 1, Hall: facklaSoder}, {X: v.X - 1, Y: v.Y, Hall: facklaOster}} {
		p := [2]int{m.X, m.Y}
		if dj.Ruta(m.X, m.Y) != rutaVagg || dj.uppsatta[p] || dj.harVaggfackla(p) {
			continue
		}
		return m, true
	}
	return uppsatt{}, false
}

// harVaggfackla är sant när generatorns fackla sitter kvar på muren.
func (dj *Djup) harVaggfackla(p [2]int) bool {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	for _, f := range dj.Chunk(cx, cy).Facklor {
		if [2]int{cx*n + f[0], cy*n + f[1]} == p {
			return !dj.borta[p]
		}
	}
	return false
}

// sattUpp sätter upp en fackla ur packningen på muren bredvid. Den lyser
// för båda tills den har brunnit ut.
func (w *vandring) sattUpp(nr int, v *vandrare, takt int, d *Data) bool {
	if v.Facklor <= 0 {
		return false
	}
	m, ok := w.murForFackla(v)
	if !ok {
		return false
	}
	v.Facklor--
	m.Slocknar, m.Nr = takt+d.takter(d.Sparen.UppsattBrinntid), nr
	// En utbrunnen fackla på samma mur byts ut.
	for i, u := range w.Uppsatta {
		if u.X == m.X && u.Y == m.Y {
			w.Uppsatta = append(w.Uppsatta[:i], w.Uppsatta[i+1:]...)
			break
		}
	}
	w.Uppsatta = append(w.Uppsatta, &m)
	w.djup.uppsatta[[2]int{m.X, m.Y}] = true
	w.djup.uppsattHall[[2]int{m.X, m.Y}] = m.Hall
	w.djup.ljusversion++
	return true
}

// slocknaUppsatta släcker de uppsatta facklorna som har brunnit ut. De
// sitter kvar, släckta.
func (w *vandring) slocknaUppsatta(takt int) {
	for _, u := range w.Uppsatta {
		p := [2]int{u.X, u.Y}
		if w.djup.uppsatta[p] && takt >= u.Slocknar {
			delete(w.djup.uppsatta, p)
			w.djup.ljusversion++
		}
	}
}

// uppsattvy är en uppsatt fackla som sidan ritar.
type uppsattvy struct {
	X    int  `json:"x"`
	Y    int  `json:"y"`
	Hall int  `json:"hall"`
	Tand bool `json:"tand,omitempty"`
}

// uppsattaNara ger de uppsatta facklorna i chunkarna nära vandraren.
func (l *lobby) uppsattaNara(v *vandrare) []uppsattvy {
	n := l.vand.djup.n
	var ut []uppsattvy
	for _, u := range l.vand.Uppsatta {
		if abs(golvdiv(u.X, n)-golvdiv(v.X, n)) <= chunkRadie && abs(golvdiv(u.Y, n)-golvdiv(v.Y, n)) <= chunkRadie {
			ut = append(ut, uppsattvy{u.X, u.Y, u.Hall, l.vand.djup.uppsatta[[2]int{u.X, u.Y}]})
		}
	}
	return ut
}

// tecken är ett tecken en vandrare har ristat: på muren norr eller väster
// om rutan hen stod på (Hall är facklaSoder eller facklaOster), eller i
// golvet (Hall är -1). DX och DY är hållet hen gick senast, för pilen.
type tecken struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Hall int    `json:"hall"`
	Typ  string `json:"typ"`
	Nr   int    `json:"nr"`
	DX   int    `json:"dx,omitempty"`
	DY   int    `json:"dy,omitempty"`
}

func (d *Data) teckentyp(id string) *Teckentyp {
	for i := range d.Sparen.Tecken {
		if d.Sparen.Tecken[i].ID == id {
			return &d.Sparen.Tecken[i]
		}
	}
	return nil
}

// tolkaRista läser önskemålet r:typ.
func tolkaRista(o string) (string, bool) {
	t, ok := strings.CutPrefix(o, "r:")
	return t, ok && t != "" && !strings.ContainsAny(t, ",:")
}

// rista ristar ett tecken i muren bredvid vandraren, eller i golvet. Ett
// nytt tecken på samma ställe ersätter det gamla, och har vandraren
// ristat för många försvinner hens äldsta.
func (w *vandring) rista(nr int, v *vandrare, typ string, d *Data) bool {
	if d.teckentyp(typ) == nil {
		return false
	}
	t := tecken{X: v.X, Y: v.Y, Hall: -1, Typ: typ, Nr: nr, DX: v.X - v.FranX, DY: v.Y - v.FranY}
	for _, m := range []tecken{{X: v.X, Y: v.Y - 1, Hall: facklaSoder}, {X: v.X - 1, Y: v.Y, Hall: facklaOster}} {
		if w.djup.Ruta(m.X, m.Y) == rutaVagg {
			t.X, t.Y, t.Hall = m.X, m.Y, m.Hall
			break
		}
	}
	if t.Hall == -1 && w.djup.IVatten(t.X, t.Y) {
		return false // i vattnet går det inte att rista
	}
	egna := 0
	for i := 0; i < len(w.Tecken); i++ {
		if w.Tecken[i].X == t.X && w.Tecken[i].Y == t.Y && w.Tecken[i].Hall == t.Hall {
			w.Tecken = append(w.Tecken[:i], w.Tecken[i+1:]...)
			i--
		}
	}
	for _, u := range w.Tecken {
		if u.Nr == nr {
			egna++
		}
	}
	if egna >= d.Sparen.TeckenMax {
		for i, u := range w.Tecken {
			if u.Nr == nr {
				w.Tecken = append(w.Tecken[:i], w.Tecken[i+1:]...)
				break
			}
		}
	}
	w.Tecken = append(w.Tecken, &t)
	if v.KandaTecken == nil {
		v.KandaTecken = map[string]bool{}
	}
	v.KandaTecken[t.nyckel()] = true
	return true
}

func (t *tecken) nyckel() string { return chunkNyckel(t.X, t.Y) + "," + strconv.Itoa(t.Hall) }

// upptackaTecken låter vandrarna se tecknen den andra har ristat, och
// säger till i loggen första gången.
func (l *lobby) upptackaTecken() {
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		for _, t := range l.vand.Tecken {
			if t.Nr == nr || v.KandaTecken[t.nyckel()] || !v.ser(t.X, t.Y) {
				continue
			}
			if v.KandaTecken == nil {
				v.KandaTecken = map[string]bool{}
			}
			v.KandaTecken[t.nyckel()] = true
			l.loggaTill(nr, loggrad{Tecken: t.Typ})
			if typ := l.data.teckentyp(t.Typ); typ != nil {
				l.laggKort(v, spelkort{Slag: "sparen", Bild: "tecken", Rubrik: l.data.Text(kortNyckel("tecken")), Text: "”" + typ.Text + "”"})
			}
		}
	}
}

// teckenvy är ett tecken som sidan ritar.
type teckenvy struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Hall int    `json:"hall"`
	Typ  string `json:"typ"`
	Nr   int    `json:"nr"`
	DX   int    `json:"dx,omitempty"`
	DY   int    `json:"dy,omitempty"`
}

// kandaTecken ger tecknen vandraren känner till i chunkarna nära: sina
// egna och dem hen har sett.
func (l *lobby) kandaTecken(v *vandrare) []teckenvy {
	n := l.vand.djup.n
	var ut []teckenvy
	for _, t := range l.vand.Tecken {
		if abs(golvdiv(t.X, n)-golvdiv(v.X, n)) > chunkRadie || abs(golvdiv(t.Y, n)-golvdiv(v.Y, n)) > chunkRadie {
			continue
		}
		if v.KandaTecken[t.nyckel()] {
			ut = append(ut, teckenvy{t.X, t.Y, t.Hall, t.Typ, t.Nr, t.DX, t.DY})
		}
	}
	return ut
}

// laggFackla lägger en fackla ur packningen: till den andra om hen står
// bredvid och har plats, annars på golvet. En fackla man själv har lagt
// tar man inte upp genom att gå på den, bara med F.
func (l *lobby) laggFackla(k *grund.Kvall, nr int, v *vandrare) {
	if v.Facklor <= 0 {
		return
	}
	for n, w := range l.vand.vandrare() {
		if n == nr || w.Uppe || w.Dod || avstand([2]int{v.X, v.Y}, [2]int{w.X, w.Y}) != 1 || w.Facklor >= l.data.Sikten.FacklorMax {
			continue
		}
		v.Facklor--
		w.Facklor++
		namn := func(nr int) string {
			if p := k.Plats(nr); p != nil {
				return p.Namn
			}
			return ""
		}
		l.loggaTill(nr, loggrad{Key: "logg_gav", Vars: []string{"namn", namn(n)}})
		l.loggaTill(n, loggrad{Key: "logg_fick", Vars: []string{"namn", namn(nr)}})
		l.kortUr(w, "fick_fackla", l.radFacklor(w))
		return
	}
	v.Facklor--
	for _, h := range l.vand.Hogar {
		if h.X == v.X && h.Y == v.Y && h.Lade == nr+1 {
			h.Facklor++
			return
		}
	}
	l.vand.Hogar = append(l.vand.Hogar, &hog{X: v.X, Y: v.Y, Facklor: 1, Lade: nr + 1})
}

// taTillbaka tar upp en fackla man själv har lagt där man står (F).
func (l *lobby) taTillbaka(nr int, v *vandrare) bool {
	for i, h := range l.vand.Hogar {
		if h.X != v.X || h.Y != v.Y || h.Lade != nr+1 || h.Facklor == 0 || v.Facklor >= l.data.Sikten.FacklorMax {
			continue
		}
		h.Facklor--
		v.Facklor++
		if h.Facklor == 0 && h.Guld == 0 && len(h.Foremal) == 0 {
			l.vand.Hogar = append(l.vand.Hogar[:i], l.vand.Hogar[i+1:]...)
		}
		return true
	}
	return false
}

// ljudText ger loggraden för ett ljud genom väggarna. Nycklarna byggs
// ihop, så kontrollen av datafilerna ser att de finns (kontrolleraLjud).
func (d *Data) ljudText(r loggrad) string {
	sort, hall, avst := "ljud_"+r.Ljud, "hall_"+r.Hall, "avstand_"+r.Avst
	return d.Text(sort, "hall", d.Text(hall), "avstand", d.Text(avst))
}

// kontrolleraLjud ser att varje sorts ljud, väderstreck och avstånd har en
// text i spelarsidan.json.
func (d *Data) kontrolleraLjud(k *grund.Kontroll) {
	var nycklar []string
	for _, s := range ljudsorter {
		nycklar = append(nycklar, "ljud_"+s)
	}
	for _, h := range []string{"n", "no", "o", "so", "s", "sv", "v", "nv"} {
		nycklar = append(nycklar, "hall_"+h)
	}
	for _, a := range []string{"nara", "bit", "langt"} {
		nycklar = append(nycklar, "avstand_"+a)
	}
	for _, n := range nycklar {
		if _, ok := d.Spelarsidan[n]; !ok {
			k.Fel("spelarsidan.json", "texten %s saknas", n)
		}
	}
}

// ljudvy är ett ljud vandraren hör genom väggarna: sorten, takten, hur
// starkt (0–1) och åt vilket håll, som sidan spelar.
type ljudvy struct {
	Sort   string  `json:"sort"`
	Takt   int     `json:"takt"`
	Styrka float64 `json:"styrka"`
	DX     int     `json:"dx"`
	DY     int     `json:"dy"`
}

// vaderstreck ger hållet från (dx, dy) som ett av de åtta väderstrecken,
// med texten hall_<streck> i spelarsidan.json.
func vaderstreck(dx, dy int) string {
	streck := []string{"o", "so", "s", "sv", "v", "nv", "n", "no"}
	v := math.Atan2(float64(dy), float64(dx))
	i := int(math.Round(v/(math.Pi/4))+8) % 8
	return streck[i]
}

// hor låter vandrarna höra ett ljud vid (x, y) genom väggarna: de som är
// inom räckvidden och inte ser det som händer. Den som ljudet kommer från
// (kalla, eller -1) hör det inte. Samma sorts ljud från samma håll hörs
// högst var ljud_var_sekunder.
func (l *lobby) hor(k *grund.Kvall, sort string, x, y, kalla int) {
	d := l.data.Sparen
	rackvidd := d.Ljud[sort]
	// Det man har på sig hörs längre eller kortare (ljud i foremal.json).
	if v := l.vand.V[kalla]; v != nil {
		rackvidd = int(float64(rackvidd)*l.data.varde(v, "ljud", 1) + 0.5)
	}
	takt := k.Takt()
	for nr, v := range l.vand.vandrare() {
		if nr == kalla || v.Uppe || v.Dod || v.ser(x, y) {
			continue
		}
		dx, dy := x-v.X, y-v.Y
		a := math.Hypot(float64(dx), float64(dy))
		if a > float64(rackvidd) {
			continue
		}
		hall := vaderstreck(dx, dy)
		nyckel := sort + "," + hall
		if v.hort == nil {
			v.hort = map[string]int{}
		}
		if senast, ok := v.hort[nyckel]; ok && takt-senast < l.data.takter(d.LjudVarSek) {
			continue
		}
		v.hort[nyckel] = takt
		avst := "langt"
		if a < float64(rackvidd)/3 {
			avst = "nara"
		} else if a < float64(rackvidd)*2/3 {
			avst = "bit"
		}
		rad := loggrad{Ljud: sort, Hall: hall, Avst: avst}
		l.loggaTill(nr, rad)
		l.laggKort(v, spelkort{Slag: "sparen", Bild: "ljud", Rubrik: l.data.Text(kortNyckel("ljud")), Text: l.data.ljudText(rad)})
		v.ljud = append(v.ljud, ljudvy{sort, takt, 1 - a/float64(rackvidd+1), dx, dy})
		if len(v.ljud) > 6 {
			v.ljud = v.ljud[len(v.ljud)-6:]
		}
	}
}

// kollaMotet ser när vandrarna börjar se varandra. Första gången står det
// stort på skärmen och i loggen; senare möten får en rad. Vid varje möte
// ritar de av varandras kartor.
func (l *lobby) kollaMotet(k *grund.Kvall) {
	w := l.vand
	if len(w.V) < 2 {
		return
	}
	ser := true
	for _, a := range w.vandrare() {
		for _, b := range w.vandrare() {
			if a != b && (a.Uppe || b.Uppe || a.Dod || b.Dod || !a.ser(b.X, b.Y)) {
				ser = false
			}
		}
	}
	if ser && !w.MotsNu {
		// Mötets värme (nara.go): ett litet kort när den kommer tillbaka
		// efter att ha bleknat, utom vid det första mötet, som har sitt
		// stora kort.
		if w.Motet != 0 && w.varme(k.Takt(), l.data) == 0 {
			for _, v := range w.vandrare() {
				l.kortUr(v, "varmen")
			}
		}
		if w.Motet == 0 {
			w.Motet = k.Takt()
			l.logga("logg_mote")
			for _, v := range w.vandrare() {
				l.kortUr(v, "motet")
			}
		} else {
			l.logga("logg_mote_igen")
		}
		w.avrita(k.Takt())
		// AI-vandrarna följer med en stund (ai.go).
		for nr, v := range w.vandrare() {
			if q := k.Plats(nr); q != nil && q.AI {
				v.aiFoljaTill = k.Takt() + l.data.takter(v.pers(l.data).FoljaMedSek)
			}
		}
	}
	w.MotsNu = ser
	if ser {
		w.Varme = k.Takt()
	}
}

// avrita låter var och en rita av det den andra har utforskat.
func (w *vandring) avrita(takt int) {
	for _, a := range w.vandrare() {
		for _, b := range w.vandrare() {
			if a == b {
				continue
			}
			if a.Avritat == nil {
				a.Avritat = map[string][]uint64{}
			}
			for k, bitar := range b.Sett {
				har := a.Avritat[k]
				if har == nil {
					har = make([]uint64, len(bitar))
				}
				for i := range bitar {
					har[i] |= bitar[i]
				}
				a.Avritat[k] = har
			}
			a.AvritadVid = takt
		}
	}
}

// avritatvy är det avritade i en chunk, en bit per ruta i base64.
type avritatvy struct {
	CX    int    `json:"cx"`
	CY    int    `json:"cy"`
	Bitar string `json:"bitar"`
}

// avritatBitar ger det avritade i chunken som base64, eller "".
func (v *vandrare) avritatBitar(n, cx, cy int) string {
	b := v.Avritat[chunkNyckel(cx, cy)]
	if b == nil {
		return ""
	}
	return bitar(n*n, func(i int) bool { return b[i/64]&(1<<(i%64)) != 0 })
}

// allaAvritade ger allt det avritade, till en sida som inte har fått det
// sedan det senaste mötet.
func (v *vandrare) allaAvritade(n int) []avritatvy {
	var ut []avritatvy
	for k := range v.Avritat {
		if x, y, ok := tolkaChunkNyckel(k); ok {
			ut = append(ut, avritatvy{x, y, v.avritatBitar(n, x, y)})
		}
	}
	sort.Slice(ut, func(i, j int) bool { return ut[i].CY < ut[j].CY || ut[i].CY == ut[j].CY && ut[i].CX < ut[j].CX })
	return ut
}

// tillsammans är sant när någon annan som lever står nära (sparen.nara).
func (w *vandring) tillsammans(v *vandrare, d *Data) bool {
	for _, a := range w.vandrare() {
		if a != v && !a.Uppe && !a.Dod && d.nara(v, a) {
			return true
		}
	}
	return false
}

// viskningar ger den som når en död vandrare en sista rad, byggd av det
// som hände: vad som dödade henom och åt vilket håll hen var på väg.
func (l *lobby) viskningar(k *grund.Kvall) {
	for nr, a := range l.vand.vandrare() {
		if a.Uppe || a.Dod {
			continue
		}
		for n, b := range l.vand.vandrare() {
			if n == nr || !b.Dod || a.Viskat[n] || avstand([2]int{a.X, a.Y}, b.kropp()) > 1 {
				continue
			}
			if a.Viskat == nil {
				a.Viskat = map[int]bool{}
			}
			a.Viskat[n] = true
			rad := loggrad{Viskning: n + 1, Orsak: b.DogAv, Hall: b.DogHall}
			l.loggaTill(nr, rad)
			if q := k.Plats(n); q != nil {
				l.laggKort(a, spelkort{Slag: "sparen", Bild: "viskning", Rubrik: l.data.Text(kortNyckel("viskning")), Text: l.data.viskText(q.Namn, rad)})
			}
		}
	}
}

// viskText ger raden den döda viskar.
func (d *Data) viskText(namn string, r loggrad) string {
	orsak := ""
	if typ, id, ok := strings.Cut(r.Orsak, ":"); ok {
		if t := d.varelsetyp(id); typ == "v" && t != nil {
			orsak = t.Namn
		} else if f := d.fallatyp(id); typ == "f" && f != nil {
			orsak = f.Namn
		}
	}
	hall := "hall_" + r.Hall
	if orsak == "" {
		return d.Text("viskning_tyst", "namn", namn, "hall", d.Text(hall))
	}
	return d.Text("viskning", "namn", namn, "orsak", orsak, "hall", d.Text(hall))
}

// aiSpar är det AI-kamraten gör med spåren (docs/sparen.md): den ristar
// Fara eller Hem när den vänder, ger en fackla till den andra bredvid,
// sätter upp en fackla i en korsning, och följer den andras färska
// fotspår och ljudet av strid. Svarar med ett önskemål, eller "".
func (w *vandring) aiSpar(k *grund.Kvall, nr int, v *vandrare, d *Data, lag bool) string {
	takt := k.Takt()
	if v.aiRista != "" {
		r := v.aiRista
		v.aiRista = ""
		v.AIRistade++
		return "r:" + r
	}
	// En fackla till den andra bredvid, som har färre.
	for n, a := range w.vandrare() {
		if n != nr && !a.Uppe && !a.Dod && avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) == 1 &&
			v.Facklor >= 2 && a.Facklor < v.Facklor-1 && a.Facklor < d.Sikten.FacklorMax {
			v.AIGav++
			return "l"
		}
	}
	// Ett föremål som är bättre för den andra (gavor.go).
	if o := w.aiGe(k, nr, v, d); o != "" {
		return o
	}
	if v.AIHem {
		return ""
	}
	// En fackla i en korsning som inte är upplyst, högst en i minuten.
	if v.Facklor >= 2 && !lag && takt-v.aiSattUpp > d.takter(60) && w.korsning(v) && !w.djup.upplyst(v.X, v.Y) {
		if _, ok := w.murForFackla(v); ok {
			v.aiSattUpp = takt
			v.AISatteUpp++
			return "ta"
		}
	}
	// Den följer spår och ljud högst var tredje sekund och högst
	// aiFoljMax gånger, så att två AI-vandrare inte följer varandras spår i
	// en ring i stället för att gå hem.
	if lag || w.utanSpar || v.AIFoljde >= aiFoljMax || takt-v.aiFoljTakt < d.takter(3) {
		return ""
	}
	// Spåren och kristallernas klang är till för att hitta den andra. Den
	// som ser henom, eller såg henom nyss, följer dem inte; annars jagar två
	// AI-vandrare nära varandra varandras spår i en ring.
	nyss := v.Senast != nil && takt-v.Senast.Takt < d.takter(aiSparEfterMote)
	// Ljudet av strid, när liven räcker.
	if v.Liv > v.MaxLiv/2 {
		for _, l := range v.ljud {
			if (l.Sort == "strid" || l.Sort == "skrik" || l.Sort == "klang" && !nyss) && l.Takt > v.aiLjud && takt-l.Takt < d.takter(5) {
				v.aiLjud, v.aiFoljTakt = l.Takt, takt
				if taktslump(k, slumpAIFolja, int64(nr)).Float64() >= v.pers(d).Folja {
					continue // personligheten bryr sig inte om det
				}
				v.AIFoljde++
				v.aiVantaTill = 0 // den som väntar går dit
				return fmt.Sprintf("m:%d,%d", v.X+l.DX, v.Y+l.DY)
			}
		}
	}
	// Det färskaste fotspåret från den andra som syns, åt det håll det pekar.
	if nyss {
		return ""
	}
	grans := d.takter(d.Sparen.FotsparSek)
	bast, bastTakt := [2]int{}, v.aiSpar
	var bastHall [2]int
	for n, a := range w.vandrare() {
		if n == nr {
			continue
		}
		for key, f := range a.Spar {
			if f.Takt <= bastTakt || takt-f.Takt >= grans {
				continue
			}
			x, y, ok := tolkaChunkNyckel(key)
			if ok && v.ser(x, y) {
				bast, bastTakt, bastHall = [2]int{x, y}, f.Takt, [2]int{f.DX, f.DY}
			}
		}
	}
	if bastTakt > v.aiSpar {
		v.aiSpar = bastTakt
		if taktslump(k, slumpAIFolja, int64(nr)).Float64() >= v.pers(d).Folja {
			return "" // personligheten bryr sig inte om spåret
		}
		mal := bast
		for i := 1; i <= 8; i++ {
			p := [2]int{bast[0] + bastHall[0]*i, bast[1] + bastHall[1]*i}
			if !gangbar(w.djup.Ruta(p[0], p[1])) {
				break
			}
			mal = p
		}
		if mal != [2]int{v.X, v.Y} {
			v.aiFoljTakt = takt
			v.AIFoljde++
			v.aiVantaTill = 0 // den som väntar följer spåret
			return fmt.Sprintf("m:%d,%d", mal[0], mal[1])
		}
	}
	return ""
}

// aiFoljMax är hur många gånger AI:n följer ett spår eller ljud under en
// vandring.
const aiFoljMax = 30

// korsning är sant när vandraren står där tre eller fler vägar möts.
func (w *vandring) korsning(v *vandrare) bool {
	vagar := 0
	for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if gangbar(w.djup.Ruta(v.X+h[0], v.Y+h[1])) {
			vagar++
		}
	}
	return vagar >= 3
}

// sagSpar ger den som ser den andras färska fotspår ett kort, högst
// varannan minut.
func (l *lobby) sagSpar(takt int) {
	grans := l.data.takter(l.data.Sparen.FotsparSek)
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod || v.sparKort > 0 && takt-v.sparKort < l.data.takter(120) {
			continue
		}
	andra:
		for n, a := range l.vand.vandrare() {
			if n == nr {
				continue
			}
			for key, f := range a.Spar {
				x, y, ok := tolkaChunkNyckel(key)
				if ok && takt-f.Takt < grans/2 && v.ser(x, y) {
					v.sparKort = takt
					l.kortUr(v, "fotspar")
					break andra
				}
			}
		}
	}
}

// aiSparEfterMote är hur många sekunder efter att AI:n senast såg den
// andra den inte följer hens spår.
const aiSparEfterMote = 20

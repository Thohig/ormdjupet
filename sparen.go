package main

// Spåren av den andra (docs/sparen.md): det man ser av att den andra har
// varit här. Fotspåren läggs på rutan vandraren lämnar och bleknar bort
// efter fotspar_sekunder; man ser bara den andras, och bara där man ser.

import (
	"sort"

	"djupet/grund"
)

// Spardata är spårens siffror ur data/sparen.json.
type Spardata struct {
	FotsparSek      float64 `json:"fotspar_sekunder"`
	UppsattBrinntid float64 `json:"uppsatt_brinntid"`
}

func (d *Spardata) kontrollera(k *grund.Kontroll) {
	const fil = "sparen.json"
	if d.FotsparSek < 5 || d.FotsparSek > 1800 {
		k.Fel(fil, "fotspar_sekunder ska vara 5–1800 (%g)", d.FotsparSek)
	}
	if d.UppsattBrinntid < 10 || d.UppsattBrinntid > 3600 {
		k.Fel(fil, "uppsatt_brinntid ska vara 10–3600 (%g)", d.UppsattBrinntid)
	}
}

// fotspar är ett fotspår: takten då det lades och hållet vandraren gick.
type fotspar struct {
	Takt int `json:"t"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
}

// laggSpar lägger ett fotspår på rutan vandraren lämnade. Ett nytt spår på
// samma ruta ersätter det gamla.
func (v *vandrare) laggSpar(takt int) {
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
	for _, v := range w.V {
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
	for n, w := range l.vand.V {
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

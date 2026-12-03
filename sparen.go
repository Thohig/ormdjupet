package main

// Spåren man lämnar (docs/sparen.md, docs/ensam.md): facklor man sätter
// upp på murarna (F vid en tom mur) och facklor man lägger på golvet (L),
// som lyser upp vägen tillbaka. Spelet är för en, så spåren av den andra
// är borta.

import (
	"djupet/grund"
)

// Spardata är spårens siffror ur data/sparen.json.
type Spardata struct {
	UppsattBrinntid float64 `json:"uppsatt_brinntid"`
}

func (d *Spardata) kontrollera(k *grund.Kontroll) {
	if d.UppsattBrinntid < 10 || d.UppsattBrinntid > 3600 {
		k.Fel("sparen.json", "uppsatt_brinntid ska vara 10–3600 (%g)", d.UppsattBrinntid)
	}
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

// laggFackla lägger en fackla ur packningen på golvet. En fackla man
// själv har lagt tar man inte upp genom att gå på den, bara med F.
func (l *lobby) laggFackla(nr int, v *vandrare) {
	if v.Facklor <= 0 {
		return
	}
	v.Facklor--
	v.later("slapp", 0, 0)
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

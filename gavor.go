package main

// Gåvorna (docs/gavorna.md): den som står bredvid den andra kan ge hen ett
// föremål ur ryggsäcken (ge:id) eller guld (gg:n). Gåvan hamnar direkt hos
// den andra, som kan släppa den om hen inte vill ha den. AI:n ger det som
// är bättre för den andras klass än för sin egen, men aldrig tillbaka det
// den har fått. Krönikan berättar om gåvorna.

import (
	"slices"
	"strconv"
	"strings"

	"djupet/grund"
)

// gava är en gåva under vandringen, för krönikan: vem som gav, vad, och
// var.
type gava struct {
	Takt int    `json:"takt"`
	Fran int    `json:"fran"`
	Till int    `json:"till"`
	Typ  string `json:"typ,omitempty"` // föremålet, "" för guld
	Guld int    `json:"guld,omitempty"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

// tolkaGava läser ge:id och gg:n.
func tolkaGava(o string) (sort string, n int, ok bool) {
	sort, rest, hittad := strings.Cut(o, ":")
	if !hittad || (sort != "ge" && sort != "gg") {
		return "", 0, false
	}
	n, err := strconv.Atoi(rest)
	return sort, n, err == nil && n > 0 && n <= 1_000_000
}

// bredvid ger den andra vandraren som är nere och står en ruta bort.
func (w *vandring) bredvid(nr int, v *vandrare) (int, *vandrare) {
	for n, a := range w.vandrare() {
		if n != nr && !a.Uppe && !a.Dod && avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) == 1 {
			return n, a
		}
	}
	return -1, nil
}

// platsnamn ger platsens namn, eller "".
func platsnamn(k *grund.Kvall, nr int) string {
	if p := k.Plats(nr); p != nil {
		return p.Namn
	}
	return ""
}

// geForemal ger föremålet ur ryggsäcken till den andra bredvid.
func (l *lobby) geForemal(k *grund.Kvall, nr int, v *vandrare, id int) bool {
	n, w := l.vand.bredvid(nr, v)
	i := slices.IndexFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
	if w == nil || i < 0 {
		return false
	}
	f := v.Ryggsack[i]
	t := l.data.foremalstyp(f.Typ)
	if t == nil {
		return false
	}
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	f.X, f.Y = nyttLage(len(w.Ryggsack))
	f.Fick = nr + 1
	w.Ryggsack = append(w.Ryggsack, f)
	l.vand.Gavor = append(l.vand.Gavor, gava{Takt: k.Takt(), Fran: nr, Till: n, Typ: f.Typ, X: v.X, Y: v.Y})
	sak := t.Namn
	l.loggaTill(nr, loggrad{Key: "logg_gav_foremal", Vars: []string{"namn", platsnamn(k, n), "sak", sak}})
	l.loggaTill(n, loggrad{Key: "logg_fick_foremal", Vars: []string{"namn", platsnamn(k, nr), "sak", sak}})
	bild := motivFor(t.Bild, t.ID)
	l.laggKort(v, spelkort{Slag: "gavan", Bild: bild, Rubrik: t.Namn, Text: l.data.Text("kort_gav", "namn", platsnamn(k, n)), utanKronika: true})
	l.laggKort(w, spelkort{Slag: "gavan", Bild: bild, Rubrik: t.Namn, Text: l.data.Text("kort_fick", "namn", platsnamn(k, nr)),
		Rader: append(l.data.foremalsRaderFor(t, f), l.radTyngd(w, t))})
	return true
}

// geGuld ger guld till den andra bredvid, högst det vandraren bär.
func (l *lobby) geGuld(k *grund.Kvall, nr int, v *vandrare, guld int) bool {
	n, w := l.vand.bredvid(nr, v)
	guld = min(guld, v.Guld)
	if w == nil || guld <= 0 {
		return false
	}
	v.Guld -= guld
	w.Guld += guld
	l.vand.Gavor = append(l.vand.Gavor, gava{Takt: k.Takt(), Fran: nr, Till: n, Guld: guld, X: v.X, Y: v.Y})
	g := strconv.Itoa(guld)
	l.loggaTill(nr, loggrad{Key: "logg_gav_guld", Vars: []string{"namn", platsnamn(k, n), "guld", g}})
	l.loggaTill(n, loggrad{Key: "logg_fick_guld", Vars: []string{"namn", platsnamn(k, nr), "guld", g}})
	l.laggKort(v, spelkort{Slag: "gavan", Bild: "guld", Rubrik: l.data.Text("kort_guld_gava", "guld", g), Text: l.data.Text("kort_gav", "namn", platsnamn(k, n)), utanKronika: true})
	l.laggKort(w, spelkort{Slag: "gavan", Bild: "guld", Rubrik: l.data.Text("kort_guld_gava", "guld", g), Text: l.data.Text("kort_fick", "namn", platsnamn(k, nr)),
		Rader: []kortrad{l.radGuld(w, guld)}})
	return true
}

// aiGe är det AI:n ger: ett föremål ur ryggsäcken, som den alltså inte har
// på sig, som den andra skulle bli bättre av än av det hen har på sig där,
// och som den inte har fått av hen. Hur gärna följer personligheten (ge),
// och varje föremål prövas en gång.
func (w *vandring) aiGe(k *grund.Kvall, nr int, v *vandrare, d *Data) string {
	n, a := w.bredvid(nr, v)
	if a == nil {
		return ""
	}
	for _, f := range v.Ryggsack {
		t := d.foremalstyp(f.Typ)
		if t == nil || f.Fick == n+1 || slices.Contains(v.aiProvatGe, f.ID) {
			continue
		}
		if t.blockerar() || t.Forbannad || t.Laga || aiVinst(t, a, d) <= 0 {
			continue
		}
		v.aiProvatGe = append(v.aiProvatGe, f.ID)
		if taktslump(k, slumpAIGe, int64(nr)).Float64() < v.pers(d).Ge {
			v.AIGavForemal++
			return "ge:" + strconv.Itoa(f.ID)
		}
	}
	return ""
}

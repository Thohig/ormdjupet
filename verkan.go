package main

// Föremålens egna regler (docs/fler-foremal.md): det som vänder när något
// har hänt, förbannelserna som den andra lyfter av, splittret som klingar
// mot den andra, kroken över en klyfta och dyrkarna i ett galler.

import (
	"slices"

	"djupet/grund"
)

// dyrkning är gallret vandraren dyrkar upp, och takten då det är klart.
type dyrkning struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Klar int `json:"klar"`
}

// annanNere är sant när någon annan än vandraren är nere och lever.
func (w *vandring) annanNere(v *vandrare) bool {
	for _, a := range w.vandrare() {
		if a != v && !a.Uppe && !a.Dod {
			return true
		}
	}
	return false
}

// sitterFast är sant när något förbannat sitter på någon av platserna och
// det finns någon annan nere som kan lyfta av det.
func (l *lobby) sitterFast(v *vandrare, platser []string) bool {
	for _, g := range v.Pa {
		gt := l.data.foremalstyp(g.Typ)
		if gt != nil && gt.Forbannad && overlappar(platser, platserFor(gt.Plats)) && l.vand.annanNere(v) {
			return true
		}
	}
	return false
}

// foremalensTakt låter det vandraren har på sig vända, och det hen har
// druckit sluta verka.
func (l *lobby) foremalensTakt(k *grund.Kvall, nr int, v *vandrare) {
	takt := k.Takt()
	v.glomVerkan(takt)
	andrat := false
	for i := range v.Pa {
		f := &v.Pa[i]
		t := l.data.foremalstyp(f.Typ)
		if t == nil || t.Vander == nil {
			continue
		}
		vn := t.Vander
		f.Buren++
		nu := l.vantNu(nr, v, f, vn)
		if nu == f.Vant || vn.fastnar() && f.Vant {
			continue
		}
		f.Vant = nu
		andrat = true
		// Det som vänder för gott, och dånet, säger till; det som vänder
		// fram och tillbaka gör det tyst.
		if vn.fastnar() || vn.Nar == "danet" {
			l.loggaTill(nr, loggrad{Key: "logg_vande", Vars: []string{"sak", t.Namn}})
			l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: l.data.Text("kort_vande_text"), Rader: l.data.foremalsRaderFor(t, *f)})
		}
		if vn.Nar == "hel" {
			l.delaMedaljongen(k, nr, v, *f)
		}
	}
	if andrat {
		l.efterDockan(v)
	}
}

// vantNu är sant när föremålet ska ha sina vända värden.
func (l *lobby) vantNu(nr int, v *vandrare, f *foremal, vn *Vandning) bool {
	w := l.vand
	switch vn.Nar {
	case "danet":
		return w.danat()
	case "djup":
		n := w.djup.n
		a := max(abs(golvdiv(v.X, n)-golvdiv(v.Ingang[0], n)), abs(golvdiv(v.Y, n)-golvdiv(v.Ingang[1], n)))
		return float64(a) >= vn.Fran
	case "buren":
		return f.Buren >= l.data.takter(vn.Fran)
	case "ser_andra":
		a, ok := w.andraNere(nr)
		return ok && v.ser(a.X, a.Y)
	case "hel":
		return w.MotsNu
	}
	return false
}

// delaMedaljongen ger den andra den andra halvan när medaljongen blir hel
// vid ett möte, eller låter hens halva bli hel om hen redan har en.
func (l *lobby) delaMedaljongen(k *grund.Kvall, nr int, v *vandrare, f foremal) {
	w := l.vand
	t := l.data.foremalstyp(f.Typ)
	for m, a := range w.vandrare() {
		if m == nr || a.Uppe || a.Dod {
			continue
		}
		har := false
		for _, lista := range [][]foremal{a.Pa, a.Ryggsack} {
			for i := range lista {
				if lista[i].Typ == f.Typ {
					lista[i].Vant, har = true, true
				}
			}
		}
		if har {
			l.efterDockan(a)
			continue
		}
		g := w.nyttForemal(f.Typ)
		g.Vant, g.Fick = true, nr+1
		g.X, g.Y = nyttLage(len(a.Ryggsack))
		a.Ryggsack = append(a.Ryggsack, g)
		l.loggaTill(nr, loggrad{Key: "logg_medaljong_gav", Vars: []string{"namn", platsnamn(k, m)}})
		l.loggaTill(m, loggrad{Key: "logg_medaljong_fick", Vars: []string{"namn", platsnamn(k, nr)}})
		l.laggKort(a, spelkort{Slag: "gavan", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: l.data.Text("kort_fick", "namn", platsnamn(k, nr)), Rader: l.data.foremalsRaderFor(t, g)})
		w.Mitt = append(w.Mitt, kronhandelse{Takt: k.Takt(), Typ: "medaljong", X: v.X, Y: v.Y, Fran: nr + 1})
	}
}

// lyftForbannelser låter den som har stått bredvid den andra en stund
// lyfta av det förbannade hen har på sig.
func (l *lobby) lyftForbannelser(k *grund.Kvall) {
	w := l.vand
	d := l.data
	takt := k.Takt()
	for nr, v := range w.vandrare() {
		n, a := w.bredvid(nr, v)
		if v.Uppe || v.Dod || a == nil {
			v.BredvidSedan = 0
			continue
		}
		if v.BredvidSedan == 0 {
			v.BredvidSedan = takt
			continue
		}
		if takt-v.BredvidSedan < d.takter(d.Foremal.LyftSek) {
			continue
		}
		lyft := false
		for _, f := range slices.Clone(v.Pa) {
			t := d.foremalstyp(f.Typ)
			if t == nil || !t.Forbannad {
				continue
			}
			v.Pa = slices.DeleteFunc(v.Pa, func(g foremal) bool { return g.ID == f.ID })
			f.X, f.Y = nyttLage(len(v.Ryggsack))
			v.Ryggsack = append(v.Ryggsack, f)
			lyft = true
			l.loggaTill(nr, loggrad{Key: "logg_lyfte_av_dig", Vars: []string{"namn", platsnamn(k, n), "sak", t.Namn}})
			l.loggaTill(n, loggrad{Key: "logg_du_lyfte", Vars: []string{"namn", platsnamn(k, nr), "sak", t.Namn}})
			l.laggKort(v, spelkort{Slag: "gavan", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: d.Text("kort_lyft_text", "namn", platsnamn(k, n))})
		}
		if lyft {
			l.efterDockan(v)
		}
	}
}

// klinga låter splittret klinga mot den andra, med hållet hen är åt, när
// hen är nere, inte syns och inte är för långt bort.
func (l *lobby) klinga(k *grund.Kvall, nr int, v *vandrare) {
	d := l.data
	sek := d.varde(v, "klinga", 0)
	takt := k.Takt()
	if sek <= 0 || v.KlingTakt > 0 && takt-v.KlingTakt < d.takter(sek) {
		return
	}
	a, ok := l.vand.andraNere(nr)
	if !ok || v.ser(a.X, a.Y) || avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) > 6*l.vand.djup.n {
		return
	}
	v.KlingTakt = takt
	dx, dy := a.X-v.X, a.Y-v.Y
	l.loggaTill(nr, loggrad{Key: "logg_splittret", Vars: []string{"hall", d.Text(nyckel("hall_", vaderstreck(dx, dy)))}})
	v.ljud = append(v.ljud, ljudvy{"klang", takt, 0.5, max(-12, min(12, dx)), max(-12, min(12, dy))})
	if len(v.ljud) > 6 {
		v.ljud = v.ljud[len(v.ljud)-6:]
	}
}

// klattra tar vandraren över en smal klyfta, högst tre rutor bred, när
// hen går rakt mot den med kroken på sig. Kroken blir kvar som en bro, för
// båda och i bilden.
func (l *lobby) klattra(nr int, v *vandrare) {
	d := l.data
	hall := v.Hall
	if hall == "" {
		hall = v.Minst
	}
	h, ok := hallen[hall]
	if !ok || d.varde(v, "klattra", 0) <= 0 {
		return
	}
	dj := l.vand.djup
	p := [2]int{v.X + h[0], v.Y + h[1]}
	var over [][2]int
	for len(over) < 3 && dj.Ruta(p[0], p[1]) == rutaKlyfta {
		over = append(over, p)
		p = [2]int{p[0] + h[0], p[1] + h[1]}
	}
	if len(over) == 0 || !dj.Gangbar(p[0], p[1]) {
		return
	}
	for _, q := range over {
		l.vand.Oppnade = append(l.vand.Oppnade, q)
		dj.oppna(q)
		l.skickaChunkIgen(q)
	}
	// Kroken som gjorde det sitter kvar i klyftan.
	for _, f := range v.Pa {
		if t := d.foremalstyp(f.Typ); t != nil && t.aktiva(f)["klattra"] > 0 {
			v.Pa = slices.DeleteFunc(v.Pa, func(g foremal) bool { return g.ID == f.ID })
			l.loggaTill(nr, loggrad{Key: "logg_kroken", Vars: []string{"sak", t.Namn}})
			l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: d.Text("kort_kroken_text")})
			break
		}
	}
	l.efterDockan(v)
}

// borjaDyrka börjar dyrka upp ett galler bredvid vandraren, med dyrkarna.
// Hen står still tills det är klart.
func (l *lobby) borjaDyrka(nr int, v *vandrare, takt int) bool {
	d := l.data
	sek := d.varde(v, "dyrka", 0)
	if sek <= 0 || v.Dyrkar != nil {
		return false
	}
	for _, h := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		q := [2]int{v.X + h[0], v.Y + h[1]}
		if l.vand.djup.Ruta(q[0], q[1]) == rutaGaller {
			klar := takt + d.takter(sek)
			v.Dyrkar = &dyrkning{q[0], q[1], klar}
			v.Hall, v.Mal, v.Minst = "", nil, ""
			v.FastTill = max(v.FastTill, klar)
			l.loggaTill(nr, loggrad{Key: "logg_dyrkar"})
			return true
		}
	}
	return false
}

// dyrka öppnar gallret när dyrkarna är klara.
func (l *lobby) dyrka(nr int, v *vandrare, takt int) {
	g := v.Dyrkar
	if g == nil || takt < g.Klar {
		return
	}
	v.Dyrkar = nil
	q := [2]int{g.X, g.Y}
	if avstand([2]int{v.X, v.Y}, q) != 1 || l.vand.djup.Ruta(q[0], q[1]) != rutaGaller {
		return
	}
	l.vand.Oppnade = append(l.vand.Oppnade, q)
	l.vand.djup.oppna(q)
	l.skickaChunkIgen(q)
	l.loggaTill(nr, loggrad{Key: "logg_dyrkat"})
}

// arDryck är sant när föremålet med numret i ryggsäcken är en dryck.
func (l *lobby) arDryck(v *vandrare, id int) bool {
	for _, f := range v.Ryggsack {
		if t := l.data.foremalstyp(f.Typ); f.ID == id && t != nil {
			return t.Dryck != nil
		}
	}
	return false
}

// forbannadPa är sant när föremålet i ryggsäcken inte går att ta på för
// att något förbannat sitter där det ska.
func (l *lobby) forbannadPa(v *vandrare, id int) bool {
	for _, f := range v.Ryggsack {
		if t := l.data.foremalstyp(f.Typ); f.ID == id && t != nil {
			return l.sitterFast(v, platserFor(t.Plats))
		}
	}
	return false
}

// forbannadAv är sant när det vandraren har på sig med numret är
// förbannat.
func (l *lobby) forbannadAv(v *vandrare, id int) bool {
	for _, f := range v.Pa {
		if t := l.data.foremalstyp(f.Typ); f.ID == id && t != nil {
			return t.Forbannad
		}
	}
	return false
}

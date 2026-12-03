package main

// Föremålens egna regler (docs/fler-foremal.md): det som vänder när något
// har hänt, förbannelserna som sitter kvar tills man är uppe
// (docs/ensam.md), kroken över en klyfta och dyrkarna i ett galler.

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

// sitterFast är sant när något förbannat sitter på någon av platserna.
func (l *lobby) sitterFast(v *vandrare, platser []string) bool {
	for _, g := range v.Pa {
		gt := l.data.foremalstyp(g.Typ)
		if gt != nil && gt.Forbannad && overlappar(platser, platserFor(gt.Plats)) {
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
	}
	return false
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
	if t := l.tappaKroken(v); t != nil {
		v.later("krok", 0, 0)
		l.loggaTill(nr, loggrad{Key: "logg_kroken", Vars: []string{"sak", t.Namn}})
		l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: d.Text("kort_kroken_text")})
	}
}

// tappaKroken tar av vandraren det första föremålet med klattra, som blir
// kvar i klyftan, och svarar med sorten.
func (l *lobby) tappaKroken(v *vandrare) *Foremalstyp {
	for _, f := range v.Pa {
		if t := l.data.foremalstyp(f.Typ); t != nil && t.aktiva(f)["klattra"] > 0 {
			v.Pa = slices.DeleteFunc(v.Pa, func(g foremal) bool { return g.ID == f.ID })
			l.efterDockan(v)
			return t
		}
	}
	return nil
}

// borjaDyrka börjar dyrka upp ett galler bredvid vandraren, med dyrkarna.
// Hen står still tills det är klart.
func (l *lobby) borjaDyrka(nr int, v *vandrare, takt int) bool {
	d := l.data
	if v.Dyrkar != nil {
		return false
	}
	// Dyrkarna öppnar ett galler och spaden en rasad port (docs/botten.md).
	for _, s := range []struct {
		ruta  byte
		varde string
		logg  string
	}{{rutaGaller, "dyrka", "logg_dyrkar"}, {rutaRas, "grava", "logg_graver"}} {
		sek := d.varde(v, s.varde, 0)
		if sek <= 0 {
			continue
		}
		for _, h := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
			q := [2]int{v.X + h[0], v.Y + h[1]}
			if l.vand.djup.Ruta(q[0], q[1]) == s.ruta {
				klar := takt + d.takter(sek)
				v.Dyrkar = &dyrkning{q[0], q[1], klar}
				v.later(s.varde, h[0], h[1])
				v.Hall, v.Mal, v.Minst = "", nil, ""
				v.FastTill = max(v.FastTill, klar)
				l.loggaTill(nr, loggrad{Key: s.logg})
				return true
			}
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
	ruta := l.vand.djup.Ruta(q[0], q[1])
	if avstand([2]int{v.X, v.Y}, q) != 1 || ruta != rutaGaller && ruta != rutaRas {
		return
	}
	l.vand.Oppnade = append(l.vand.Oppnade, q)
	l.vand.djup.oppna(q)
	l.skickaChunkIgen(q)
	if ruta == rutaRas {
		l.loggaTill(nr, loggrad{Key: "logg_gravt"})
	} else {
		l.loggaTill(nr, loggrad{Key: "logg_dyrkat"})
	}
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

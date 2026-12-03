package main

// Varelserna slåss med varandra (docs/punkterna.md, I1, och steg 8 i
// docs/djupet-lever.md). Varje varelse har sina fiender i
// data/varelser.json. Två fiender som är vakna, inte jagar vandraren och
// ser varandra inom slagsmal.syn rutor går mot varandra och slåss med
// samma regler som striden, med taktslumpen så att samma frö ger samma
// slag. Den som faller blir ett spår och kan tappa något, som när
// vandraren fäller den.
//
// Vandraren hör slagsmålet genom väggarna inom slagsmal.hors rutor. En
// varelse som slåss jagar inte, så ett hugg i ryggen går, och den som ser
// vandraren lämnar slagsmålet och jagar henom (varelser.go). Ingen slåss i
// ett ingångsrum, och det som sover i hjärtat slåss inte.

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"djupet/grund"
)

// slassMal låter den som slåss gå mot fienden, eller sluta när fienden
// har fallit, jagar vandraren eller slåss med någon annan.
func (w *vandring) slassMal(e *varelse) {
	if e.Slass == 0 {
		return
	}
	f := w.varelseMedID(e.Slass)
	if e.Jagar >= 0 || f == nil || f.Liv <= 0 || f.Jagar >= 0 || f.Slass != e.ID {
		e.Slass = 0
		if e.Jagar < 0 {
			e.Mal = nil
		}
		return
	}
	e.Mal = &[2]int{f.X, f.Y}
}

// kanSlass är sant för en varelse som kan börja ett slagsmål eller bli
// anfallen i ett.
func (w *vandring) kanSlass(e *varelse, t *Varelsetyp, takt int) bool {
	return e.Liv > 0 && !t.Hjartat && e.Jagar < 0 && e.Slass == 0 && takt >= e.Fast && takt >= e.Radd &&
		w.nara(e) && !w.djup.iIngangsrum(e.X, e.Y)
}

// slagsmalen börjar nya slagsmål och låter de som slåss slå.
func (l *lobby) slagsmalen(k *grund.Kvall) {
	d := l.data
	w := l.vand
	takt := k.Takt()
	syn := d.Varelser.Slagsmal.Syn
	for _, e := range w.Varelser {
		t := d.varelsetyp(e.Typ)
		if t == nil || len(t.Fiender) == 0 || e.Syssla == "sover" || takt%5 != e.ID%5 || !w.kanSlass(e, t, takt) {
			continue
		}
		for _, f := range w.Varelser {
			ft := d.varelsetyp(f.Typ)
			if ft == nil || f == e || !slices.Contains(t.Fiender, f.Typ) || !w.kanSlass(f, ft, takt) {
				continue
			}
			a, b := [2]int{e.X, e.Y}, [2]int{f.X, f.Y}
			if avstand(a, b) > syn || !w.djup.fritt(a, b) {
				continue
			}
			e.Slass, f.Slass = f.ID, e.ID
			e.Syssla, f.Syssla = "", ""
			e.Mal, f.Mal = &b, &a
			for nr, v := range w.vandrare() {
				if !v.Uppe && !v.Dod && (v.ser(e.X, e.Y) || v.ser(f.X, f.Y)) {
					l.loggaTill(nr, loggrad{Key: "logg_slagsmal_ser", Vars: []string{"a", t.Namn, "b", litenForsta(ft.Namn)}})
				}
			}
			break
		}
	}
	for _, e := range w.Varelser {
		if e.Slass == 0 || e.Liv <= 0 || e.Jagar >= 0 || takt < e.Fast || takt < e.Radd {
			continue
		}
		t := d.varelsetyp(e.Typ)
		f := w.varelseMedID(e.Slass)
		if t == nil || f == nil || f.Liv <= 0 || f.Slass != e.ID || takt-e.Slag < d.takter(t.SlagSek) ||
			avstand([2]int{e.X, e.Y}, [2]int{f.X, f.Y}) != 1 {
			continue
		}
		ft := d.varelsetyp(f.Typ)
		e.Slag = takt
		traff := d.traffar(k, 100000+e.ID, t.Kraft, ft.Forsvar)
		if traff {
			f.Liv -= max(1, t.Skada)
			f.Traffad = takt
		}
		l.horSlagsmal(e, f, traff, takt)
		if f.Liv <= 0 {
			w.dor(f, takt, ft, d)
			e.Slass, f.Slass = 0, 0
			e.Mal = nil
			for nr, v := range w.vandrare() {
				if !v.Uppe && !v.Dod && v.ser(f.X, f.Y) {
					l.loggaTill(nr, loggrad{Key: "logg_slagsmal_foll", Vars: []string{"a", t.Namn, "b", litenForsta(ft.Namn)}})
				}
			}
		}
	}
}

// horSlagsmal låter vandrarna nära se eller höra slaget.
func (l *lobby) horSlagsmal(e, f *varelse, traff bool, takt int) {
	hors := l.data.Varelser.Slagsmal.Hors
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		dx, dy := f.X-v.X, f.Y-v.Y
		a := avstand([2]int{v.X, v.Y}, [2]int{f.X, f.Y})
		if a > hors {
			continue
		}
		if v.ser(f.X, f.Y) || v.ser(e.X, e.Y) {
			if traff {
				v.later("traff", dx, dy)
			} else {
				v.later("miss", dx, dy)
			}
			continue
		}
		l.hor(nr, v, ljudvy{"strid", takt, 0, dx, dy}, a, float64(hors), loggrad{Key: "logg_slagsmal"})
	}
}

// litenForsta ger texten med liten första bokstav, för ett namn mitt i en
// mening.
func litenForsta(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToLower(r)) + s[n:]
}

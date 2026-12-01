package main

// De delade händelserna (docs/delade.md): något den ena gör i sitt djup
// hjälper den andra långt bort, utan att någon av dem vet vem. Punkten
// står i djupet som en dekor, en spak, en klocka, en sluss, en eldskål,
// en brunn eller en spegel, och den som står vid den och trycker F får
// den att ske, en gång. Det den ändrar syns för båda och sparas i bilden,
// och krönikan berättar det i slutet.

import (
	"slices"
	"strconv"

	"djupet/grund"
)

// deladeVerkningar är det en delad händelse kan göra hos den andra.
var deladeVerkningar = []string{"galler", "klocka", "sluss", "eldskal", "brunn", "spegel"}

// handelsensDekor är dekoren som står på chunkens delade punkter.
func (dj *Djup) handelsensDekor(hs []ChunkHandelse) []ChunkDekor {
	var ut []ChunkDekor
	for _, h := range hs {
		if t := dj.handelser.typ(h.Typ); t != nil && t.Sort == "delad" {
			ut = append(ut, ChunkDekor{X: h.X, Y: h.Y, Typ: t.Dekor})
		}
	}
	return ut
}

// deladVid ger den delade punkten vandraren står vid som inte har skett,
// och dess typ.
func (w *vandring) deladVid(v *vandrare, d *Handelsedata) ([2]int, *Handelsetyp, bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, h := range dj.Chunk(bx, by).Handelser {
				p := [2]int{bx*n + h.X, by*n + h.Y}
				t := d.typ(h.Typ)
				if t == nil || t.Sort != "delad" || w.Handelser[chunkNyckel(p[0], p[1])] || avstand(p, [2]int{v.X, v.Y}) > 1 {
					continue
				}
				return p, t, true
			}
		}
	}
	return [2]int{}, nil, false
}

// delad låter den delade händelsen vid vandraren ske, när hen trycker F.
// Svarar sant när det fanns en punkt att trycka på.
func (l *lobby) delad(k *grund.Kvall, p *grund.Plats, v *vandrare) bool {
	w := l.vand
	d := l.data
	takt := k.Takt()
	q, t, ok := w.deladVid(v, &d.Handelser)
	if !ok {
		return false
	}
	n, a := -1, (*vandrare)(nil)
	for m, b := range w.vandrare() {
		if m != p.Nr && !b.Uppe && !b.Dod {
			n, a = m, b
		}
	}
	if a == nil {
		l.svara(p, v, takt, "logg_ingen_annan")
		return true
	}
	if !l.deladVerkan(k, p.Nr, v, n, a, t.Verkan) {
		l.svara(p, v, takt, "logg_brunn_tom")
		return true
	}
	if w.Handelser == nil {
		w.Handelser = map[string]bool{}
	}
	w.Handelser[chunkNyckel(q[0], q[1])] = true
	l.loggaTill(p.Nr, loggrad{Handelse: t.ID})
	l.loggaTill(n, loggrad{Handelse: t.ID, Andra: true})
	l.laggKort(v, spelkort{Slag: "sparen", Bild: t.Bild, Rubrik: d.Text("kort_delad_du"), Text: t.Text})
	l.laggKort(a, spelkort{Slag: "sparen", Bild: t.Bild, Rubrik: d.Text("kort_delad"), Text: t.TextAndra})
	w.Mitt = append(w.Mitt, kronhandelse{Takt: takt, Typ: "delad", Sak: t.Verkan, X: q[0], Y: q[1], Fran: p.Nr + 1})
	return true
}

// deladVerkan gör det den delade händelsen gör hos den andra, a. Svarar
// falskt när det inte gick, som en brunn utan något att släppa ner.
func (l *lobby) deladVerkan(k *grund.Kvall, nr int, v *vandrare, n int, a *vandrare, verkan string) bool {
	w := l.vand
	d := l.data
	takt := k.Takt()
	ljud := func(sort string, x, y int) {
		dx, dy := max(-12, min(12, x-a.X)), max(-12, min(12, y-a.Y))
		a.ljud = append(a.ljud, ljudvy{sort, takt, 0.7, dx, dy})
		if len(a.ljud) > 6 {
			a.ljud = a.ljud[len(a.ljud)-6:]
		}
	}
	switch verkan {
	case "galler":
		// Den stängda porten närmast den andra öppnas; finns ingen flammar
		// hens fackla upp i stället.
		if q, ok := w.stangdNara(a, 2); ok {
			w.Oppnade = append(w.Oppnade, q)
			w.djup.oppna(q)
			l.skickaChunkIgen(q)
			ljud("ras", q[0], q[1])
			return true
		}
		l.flamma(a)
	case "klocka":
		// Varelserna nära klockan kommer, och den andra hör den.
		for _, e := range w.Varelser {
			if e.Liv > 0 && e.Jagar < 0 && avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) <= 8 {
				e.Mal = &[2]int{v.X, v.Y}
			}
		}
		ljud("klang", v.X, v.Y)
		a.Senast = &senast{nr, v.X, v.Y, takt}
	case "sluss":
		c := [2]int{golvdiv(a.X, w.djup.n), golvdiv(a.Y, w.djup.n)}
		w.Torrlagda = append(w.Torrlagda, c)
		w.djup.torrlagg(c)
		l.skickaChunkIgen([2]int{a.X, a.Y})
		ljud("vag", a.X, a.Y)
	case "eldskal":
		l.flamma(a)
	case "brunn":
		if len(v.Ryggsack) == 0 {
			return false
		}
		f := v.Ryggsack[len(v.Ryggsack)-1]
		v.Ryggsack = v.Ryggsack[:len(v.Ryggsack)-1]
		f.X, f.Y = nyttLage(len(a.Ryggsack))
		f.Fick = nr + 1
		a.Ryggsack = append(a.Ryggsack, f)
		if t := d.foremalstyp(f.Typ); t != nil {
			l.laggKort(a, spelkort{Slag: "gavan", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: d.Text("kort_brunnen_text"), Rader: d.foremalsRaderFor(t, f)})
		}
		ljud("droppe", a.X, a.Y)
	case "spegel":
		w.avrita(takt)
		v.Senast = &senast{n, a.X, a.Y, takt}
	}
	return true
}

// flamma låter facklan flamma upp: två minuter till, eller en tänd ur
// packningen, eller en till i packningen.
func (l *lobby) flamma(a *vandrare) {
	d := l.data
	extra := d.takter(120)
	switch {
	case a.Fackla > 0:
		a.Fackla += extra
	case a.Slackt > 0:
		a.Slackt += extra
	case a.Facklor > 0 && !a.handenUpptagen(d):
		a.tand(d)
		a.Fackla += extra
	default:
		a.Facklor = min(d.Sikten.FacklorMax, a.Facklor+1)
	}
}

// stangdNara ger den stängda porten (rasad, låst eller gömd) närmast
// vandraren inom så många chunks, med golv bredvid så att den leder
// någonstans.
func (w *vandring) stangdNara(a *vandrare, chunks int) ([2]int, bool) {
	dj := w.djup
	r := chunks * dj.n
	bast, bastAvst := [2]int{}, 1<<30
	for y := a.Y - r; y <= a.Y+r; y++ {
		for x := a.X - r; x <= a.X+r; x++ {
			if ruta := dj.Ruta(x, y); ruta != rutaRas && ruta != rutaGaller && ruta != rutaDold {
				continue
			}
			golv := 0
			for _, h := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
				if dj.Gangbar(x+h[0], y+h[1]) {
					golv++
				}
			}
			p := [2]int{x, y}
			if a := avstand(p, [2]int{a.X, a.Y}); golv > 0 && a < bastAvst {
				bast, bastAvst = p, a
			}
		}
	}
	return bast, bastAvst < 1<<30
}

// torrlagg låter vattnet sjunka i chunken: grunt vatten blir golv och
// djupt blir grunt.
func (dj *Djup) torrlagg(c [2]int) {
	ch := dj.Chunk(c[0], c[1])
	for i, r := range ch.Rutor {
		switch r {
		case rutaGrunt:
			ch.Rutor[i] = rutaGolv
		case rutaDjupt:
			ch.Rutor[i] = rutaGrunt
		}
	}
	dj.ljus = map[[3]int]map[[2]int]bool{}
	dj.sken = nil
	dj.ljusversion++
}

// aiDelad låter AI:n gå till en delad punkt den har sett nära, och trycka
// F där, en gång vid varje.
func (w *vandring) aiDelad(v *vandrare, d *Data) string {
	if v.AIHem || !w.annanNere(v) {
		return ""
	}
	if q, _, ok := w.deladVid(v, &d.Handelser); ok && !slices.Contains(v.aiDelad, q) {
		v.aiDelad = append(v.aiDelad, q)
		return "ta"
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, h := range dj.Chunk(bx, by).Handelser {
				p := [2]int{bx*n + h.X, by*n + h.Y}
				t := d.Handelser.typ(h.Typ)
				if t == nil || t.Sort != "delad" || w.Handelser[chunkNyckel(p[0], p[1])] || slices.Contains(v.aiDelad, p) {
					continue
				}
				if !v.harSett(n, p[0], p[1]) || avstand(p, [2]int{v.X, v.Y}) > 12 {
					continue
				}
				if v.Mal == nil || *v.Mal != p {
					return "m:" + strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
				}
				return ""
			}
		}
	}
	return ""
}

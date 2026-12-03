package main

// Kistorna och guldet (docs/varelserna.md): salarnas rum har kistor, fler
// och rikare längre från ingångarna. Man öppnar en genom att stå bredvid
// den och trycka F, och står still medan den öppnas. Det man bär när man
// går upp räknas.

import (
	"slices"
	"strconv"

	"djupet/grund"
)

// Skattdata är kistornas siffror ur data/skatter.json.
type Skattdata struct {
	Kista             float64 `json:"kista"`
	KistaPerChunkBort float64 `json:"kista_per_chunk_bort"`
	KistaHogst        float64 `json:"kista_hogst"`
	GuldBas           float64 `json:"guld_bas"`
	GuldPerChunkBort  float64 `json:"guld_per_chunk_bort"`
	GuldSlump         float64 `json:"guld_slump"`
	OppnaSek          float64 `json:"oppna_sekunder"`
	// Innehall är vikterna för vad en kista har, och RikFaktor guldet i en
	// rik kista (docs/provspelet-6.md, fynd 3).
	Innehall  map[string]float64 `json:"innehall"`
	RikFaktor float64            `json:"rik_faktor"`
}

// kistsorter är det en kista kan ha.
var kistsorter = []string{"guld", "foremal", "tom", "facklor", "nal", "rik"}

func (d *Skattdata) kontrollera(k *grund.Kontroll) {
	const fil = "skatter.json"
	if d.Kista < 0 || d.KistaPerChunkBort < 0 || d.KistaHogst < d.Kista || d.KistaHogst > 1 {
		k.Fel(fil, "kista, kista_per_chunk_bort och kista_hogst ska vara 0–1, med kista_hogst störst")
	}
	if d.GuldBas < 0 || d.GuldPerChunkBort < 0 || d.GuldSlump < 0 || d.GuldSlump > 1 {
		k.Fel(fil, "guld_bas och guld_per_chunk_bort 0 eller mer, guld_slump 0–1")
	}
	summa := 0.0
	for s, v := range d.Innehall {
		if !slices.Contains(kistsorter, s) || v < 0 {
			k.Fel(fil, "innehall: %q ska vara en av %v, med en vikt 0 eller mer", s, kistsorter)
		}
		summa += v
	}
	if summa <= 0 || d.RikFaktor < 1 || d.RikFaktor > 20 {
		k.Fel(fil, "innehall ska ha någon vikt över 0, och rik_faktor vara 1–20")
	}
	if d.OppnaSek < 0.2 || d.OppnaSek > 60 {
		k.Fel(fil, "oppna_sekunder ska vara 0,2–60 (%g)", d.OppnaSek)
	}
}

// lagKista ställer kanske en kista i rummet, på en golvruta mot en mur.
// kista och guld är rumsrollens faktorer på chansen och guldet (rummen.go).
func (dj *Djup) lagKista(b *bygget, x0, y0, w, h int, kista, guld float64) {
	s := dj.skatter
	if s == nil {
		return
	}
	a := float64(dj.Avstand(b.cx, b.cy))
	if b.r.Float64() >= min(s.KistaHogst, kista*(s.Kista+s.KistaPerChunkBort*a)) {
		return
	}
	for range 12 {
		x, y := x0+b.r.IntN(w), y0+b.r.IntN(h)
		mur := b.at(x, y-1) == rutaVagg || b.at(x-1, y) == rutaVagg || b.at(x+1, y) == rutaVagg || b.at(x, y+1) == rutaVagg
		if b.at(x, y) == rutaGolv && mur && !b.harKista(x, y) {
			dj.kistaMedGuld(b, x, y, guld)
			return
		}
	}
}

// kistaPa ställer en kista på rutan, med guld efter avståndet.
func (dj *Djup) kistaPa(b *bygget, x, y int) { dj.kistaMedGuld(b, x, y, 1) }

// kistaMedGuld ställer en kista på rutan, med guld efter avståndet gånger
// faktorn.
func (dj *Djup) kistaMedGuld(b *bygget, x, y int, faktor float64) {
	s := dj.skatter
	if s == nil {
		return
	}
	a := float64(dj.Avstand(b.cx, b.cy))
	guld := faktor * (s.GuldBas + s.GuldPerChunkBort*a) * (1 + s.GuldSlump*(2*b.r.Float64()-1))
	b.kistor = append(b.kistor, [3]int{x, y, max(1, int(guld))})
}

// lottaKistorna lottar vad varje kista i chunken har, med en egen slump så
// att resten av chunken blir som förut, och ger de kistor som ska ha ett
// föremål ett (docs/provspelet-6.md, fynd 3).
func (dj *Djup) lottaKistorna(c *Chunk) {
	s := dj.skatter
	if s == nil || len(c.Kistor) == 0 {
		return
	}
	a := dj.Avstand(c.CX, c.CY)
	for len(c.KistForemal) < len(c.Kistor) {
		c.KistForemal = append(c.KistForemal, "")
	}
	c.KistSort = make([]string, len(c.Kistor))
	for i := range c.Kistor {
		// En slump per kista, så att föremålen inte ändrar de andra.
		r := dj.slump(delKistSort, int64(c.CX), int64(c.CY), int64(i))
		sort := lottaNamn(r, s.Innehall)
		if sort == "" {
			sort = "guld"
		}
		c.KistSort[i] = sort
		switch sort {
		case "foremal", "rik":
			if c.KistForemal[i] == "" && dj.foremal != nil {
				c.KistForemal[i] = lottaForemal(dj.foremal.Typer, a, c.Tema, r)
			}
			if sort == "foremal" {
				c.Kistor[i][2] = 0
			} else {
				c.Kistor[i][2] = max(1, int(float64(c.Kistor[i][2])*s.RikFaktor))
			}
		case "tom":
			c.Kistor[i][2], c.KistForemal[i] = 0, ""
		case "facklor":
			c.Kistor[i][2], c.KistForemal[i] = 1+r.IntN(2), ""
		}
	}
}

// kistansSort ger vad kistan på rutan p har, "guld" som förut.
func (dj *Djup) kistansSort(p [2]int) string {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	c := dj.Chunk(cx, cy)
	for i, k := range c.Kistor {
		if cx*n+k[0] == p[0] && cy*n+k[1] == p[1] && i < len(c.KistSort) && c.KistSort[i] != "" {
			return c.KistSort[i]
		}
	}
	return "guld"
}

func (b *bygget) harKista(x, y int) bool {
	for _, k := range b.kistor {
		if k[0] == x && k[1] == y {
			return true
		}
	}
	return false
}

// kistaNara ger kistan som står på vandrarens ruta eller bredvid och inte
// har öppnats: rutan och guldet.
func (w *vandring) kistaNara(v *vandrare) ([2]int, int, bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, k := range dj.Chunk(bx, by).Kistor {
				p := [2]int{bx*n + k[0], by*n + k[1]}
				if avstand(p, [2]int{v.X, v.Y}) <= 1 && !dj.borta[p] {
					return p, k[2], true
				}
			}
		}
	}
	return [2]int{}, 0, false
}

// borjaOppna börjar öppna kistan bredvid, om det finns någon.
func (w *vandring) borjaOppna(v *vandrare, takt int, d *Data) bool {
	p, _, ok := w.kistaNara(v)
	if !ok {
		return false
	}
	tid := d.OppnaSek(v)
	v.Oppnar = &oppning{Kista: p, Fran: [2]int{v.X, v.Y}, Start: takt, Klar: takt + tid}
	v.Hall, v.Mal = "", nil
	return true
}

// OppnaSek är hur många takter det tar för vandraren att öppna en kista.
func (d *Data) OppnaSek(v *vandrare) int {
	return d.takter(d.Skatter.OppnaSek * d.varde(v, "kisttid", 1))
}

// oppning är en kista som vandraren håller på att öppna.
type oppning struct {
	Kista [2]int `json:"kista"`
	Fran  [2]int `json:"fran"` // där vandraren stod; går hen avbryts det
	Start int    `json:"start"`
	Klar  int    `json:"klar"`
}

// oppna gör färdigt en kista som är klar, eller avbryter om vandraren har
// gått.
func (l *lobby) oppna(nr int, v *vandrare, takt int) {
	o := v.Oppnar
	if o == nil {
		return
	}
	if [2]int{v.X, v.Y} != o.Fran || l.vand.djup.borta[o.Kista] {
		v.Oppnar = nil
		return
	}
	if takt < o.Klar {
		return
	}
	v.Oppnar = nil
	p, guld, ok := l.vand.kistaNara(v)
	if !ok || p != o.Kista {
		return
	}
	l.vand.taBort(p, false)
	switch sort := l.vand.djup.kistansSort(p); sort {
	case "tom":
		l.loggaTill(nr, loggrad{Key: "logg_kista_tom"})
	case "foremal":
		l.loggaTill(nr, loggrad{Key: "logg_kista"})
	case "facklor":
		// Facklorna i packningen, och det som inte får plats på golvet.
		in := min(guld, max(0, l.data.Sikten.FacklorMax-v.Facklor))
		v.Facklor += in
		if guld > in {
			l.vand.Hogar = append(l.vand.Hogar, &hog{X: v.X, Y: v.Y, Facklor: guld - in})
		}
		l.loggaTill(nr, loggrad{Key: "logg_kista_facklor", Vars: []string{"n", strconv.Itoa(guld)}})
		l.kortUr(v, "fackla_hittad")
	default:
		guld = max(1, int(float64(guld)*l.data.varde(v, "kistguld", 1)))
		v.Guld += guld
		if sort == "nal" && v.Liv > 1 {
			// Nålen i locket tar ett liv, men aldrig det sista.
			v.Liv--
			v.Traffad = takt
			v.later("traffad", 0, 0)
			l.loggaTill(nr, loggrad{Key: "logg_kista_nal"})
		} else if sort == "rik" {
			l.loggaTill(nr, loggrad{Key: "logg_kista_rik"})
		} else {
			l.loggaTill(nr, loggrad{Key: "logg_kista"})
		}
		l.kortUr(v, "kista", l.radGuld(v, guld))
	}
	if l.vand.djup.iBotten(p) {
		l.djupetVaknar(v, takt)
	}
	// Föremålet ligger kvar i den öppna kistan, och fönstret visar det
	// (foremal.go).
	if typ := l.vand.djup.kistansForemal(p); typ != "" {
		l.vand.Hogar = append(l.vand.Hogar, &hog{X: p[0], Y: p[1], Kista: true, Foremal: []foremal{l.vand.nyttForemal(typ)}})
		l.loggaTill(nr, loggrad{Key: "logg_kista_foremal"})
	}
}

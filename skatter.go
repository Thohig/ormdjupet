package main

// Kistorna och guldet (docs/varelserna.md): salarnas rum har kistor, fler
// och rikare längre från ingångarna. Man öppnar en genom att stå bredvid
// den och trycka F, och står still medan den öppnas. Det man bär när man
// går upp räknas.

import "djupet/grund"

// Skattdata är kistornas siffror ur data/skatter.json.
type Skattdata struct {
	Kista             float64 `json:"kista"`
	KistaPerChunkBort float64 `json:"kista_per_chunk_bort"`
	KistaHogst        float64 `json:"kista_hogst"`
	GuldBas           float64 `json:"guld_bas"`
	GuldPerChunkBort  float64 `json:"guld_per_chunk_bort"`
	GuldSlump         float64 `json:"guld_slump"`
	OppnaSek          float64 `json:"oppna_sekunder"`
}

func (d *Skattdata) kontrollera(k *grund.Kontroll) {
	const fil = "skatter.json"
	if d.Kista < 0 || d.KistaPerChunkBort < 0 || d.KistaHogst < d.Kista || d.KistaHogst > 1 {
		k.Fel(fil, "kista, kista_per_chunk_bort och kista_hogst ska vara 0–1, med kista_hogst störst")
	}
	if d.GuldBas < 0 || d.GuldPerChunkBort < 0 || d.GuldSlump < 0 || d.GuldSlump > 1 {
		k.Fel(fil, "guld_bas och guld_per_chunk_bort 0 eller mer, guld_slump 0–1")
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
	guld = max(1, int(float64(guld)*l.data.varde(v, "kistguld", 1)))
	l.vand.taBort(p, false)
	v.Guld += guld
	l.loggaTill(nr, loggrad{Key: "logg_kista"})
	l.kortUr(v, "kista", l.radGuld(v, guld))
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

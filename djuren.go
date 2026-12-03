package main

// Djuren (docs/djupet-lever.md, A3): små djur som inte är farliga, råttor
// i salarna, fladdermöss i grottorna, blinda kräftor i det grunda vattnet
// och maskar i det levande. De flyr från facklan och från varelserna, så
// att en flock som kommer emot en är en varning. Ingen strid och inga
// spelkort. Generatorn lägger ut dem med en egen slump, så att resten av
// chunken blir som förut, och de vaknar med varelserna.

import (
	"slices"

	"djupet/grund"
)

// Djurtyp är ett djur ur data/djuren.json.
type Djurtyp struct {
	ID    string   `json:"id"`
	Namn  string   `json:"namn"`
	Teman []string `json:"teman"`
	// Chans är chansen för en flock i en chunk med något av temana, och
	// Flock hur många som lägst och högst.
	Chans   float64 `json:"chans"`
	Flock   [2]int  `json:"flock"`
	StegSek float64 `json:"steg_sekunder"`
	// Vatten är sant för ett djur som bara finns i grunt vatten, och
	// Flyger för ett som flyger, som sidan ritar högre upp.
	Vatten bool   `json:"vatten,omitempty"`
	Flyger bool   `json:"flyger,omitempty"`
	Ljud   string `json:"ljud"`
	// Foremal är föremålet djuret blir i håven (bruket.go).
	Foremal string `json:"foremal,omitempty"`
}

// Djurdata är djuren ur data/djuren.json: hur många rutor från en tänd
// fackla eller en varelse de flyr, och chansen i sekunden att de flyttar
// sig ett steg av sig själva.
type Djurdata struct {
	Flyr    int       `json:"flyr"`
	Vandrar float64   `json:"vandrar"`
	Typer   []Djurtyp `json:"typer"`
}

func (d *Djurdata) kontrollera(k *grund.Kontroll, dj *Djupdata) {
	const fil = "djuren.json"
	if d.Flyr < 1 || d.Flyr > 12 || d.Vandrar < 0 || d.Vandrar > 1 {
		k.Fel(fil, "flyr ska vara 1–12 och vandrar 0–1")
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] || t.Namn == "" {
			k.Fel(fil, "varje djur behöver ett eget id och ett namn (%q)", t.ID)
		}
		sett[t.ID] = true
		if t.Chans < 0 || t.Chans > 1 || t.Flock[0] < 1 || t.Flock[1] < t.Flock[0] || t.Flock[1] > 12 || t.StegSek < 0.1 || t.StegSek > 5 {
			k.Fel(fil, "%s: chans 0–1, flock 1–12 med den lägsta först och steg_sekunder 0,1–5", t.ID)
		}
		if !slices.Contains(djupljud, t.Ljud) {
			k.Fel(fil, "%s: okänt ljud %q, ska vara ett av %v", t.ID, t.Ljud, djupljud)
		}
		for _, id := range t.Teman {
			if !slices.ContainsFunc(dj.Teman, func(tm Temadata) bool { return tm.ID == id }) {
				k.Fel(fil, "%s: okänt tema %q", t.ID, id)
			}
		}
	}
}

// ChunkDjur är ett djur i en chunk: typen och rutan i chunken.
type ChunkDjur struct {
	Typ  string
	X, Y int
}

// lottaDjur lägger kanske en flock i chunken, med en egen slump. Den
// första typen som passar temat och lottas får chunken.
func (dj *Djup) lottaDjur(c *Chunk) []ChunkDjur {
	d := dj.djur
	if d == nil || dj.arIngang(c.CX, c.CY) {
		return nil
	}
	n := dj.n
	r := dj.slump(delDjur, int64(c.CX), int64(c.CY))
	ruta := func(x, y int) byte {
		if x < 1 || y < 1 || x >= n-1 || y >= n-1 {
			return rutaVagg
		}
		return c.Rutor[y*n+x]
	}
	for _, t := range d.Typer {
		if !slices.Contains(t.Teman, c.Tema) || r.Float64() >= t.Chans {
			continue
		}
		passar := func(x, y int) bool {
			if t.Vatten {
				return ruta(x, y) == rutaGrunt
			}
			return ruta(x, y) == rutaGolv
		}
		antal := mellan(r, t.Flock)
		for range 40 {
			x, y := 1+r.IntN(n-2), 1+r.IntN(n-2)
			if !passar(x, y) {
				continue
			}
			ut := []ChunkDjur{{t.ID, x, y}}
			for range 6 * antal {
				if len(ut) >= antal {
					break
				}
				q := [2]int{x - 2 + r.IntN(5), y - 2 + r.IntN(5)}
				if passar(q[0], q[1]) {
					ut = append(ut, ChunkDjur{t.ID, q[0], q[1]})
				}
			}
			return ut
		}
		return nil
	}
	return nil
}

// djurtyp ger djuret med id:t, eller nil.
func (d *Djurdata) typ(id string) *Djurtyp {
	for i := range d.Typer {
		if d.Typer[i].ID == id {
			return &d.Typer[i]
		}
	}
	return nil
}

// djur är ett djur som har vaknat. Flyr är takten då det senast flydde.
type djur struct {
	ID    int    `json:"id"`
	Typ   string `json:"typ"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	FranX int    `json:"franX"`
	FranY int    `json:"franY"`
	Steg  int    `json:"steg"`
	Hem   [2]int `json:"hem"`
	Flyr  int    `json:"flyr,omitempty"`
	// Mot är rutan ett släppt djur flyger mot, till takten Till, och
	// Skramd takten det flyr från vandraren till, efter benluren
	// (bruket.go).
	Mot    *[2]int `json:"mot,omitempty"`
	Till   int     `json:"till,omitempty"`
	Skramd int     `json:"skramd,omitempty"`
}

// vaknaDjur väcker djuren i chunken, och lägger ut främlingen
// (framlingar.go).
func (w *vandring) vaknaDjur(d *Data, cx, cy int) {
	dj := w.djup
	n := dj.n
	for _, cd := range dj.Chunk(cx, cy).Djur {
		p := [2]int{cx*n + cd.X, cy*n + cd.Y}
		w.Djur = append(w.Djur, &djur{ID: len(w.Djur) + 1, Typ: cd.Typ, X: p[0], Y: p[1], FranX: p[0], FranY: p[1], Steg: -1000, Hem: p})
	}
}

// djurNara är sant när djuret ligger inom två chunks från någon som är
// nere.
func (w *vandring) djurNara(a *djur) bool {
	n := w.djup.n
	for _, v := range w.vandrare() {
		if !v.Uppe && !v.Dod && max(abs(golvdiv(v.X, n)-golvdiv(a.X, n)), abs(golvdiv(v.Y, n)-golvdiv(a.Y, n))) <= chunkRadie {
			return true
		}
	}
	return false
}

// hot ger det närmaste djuret flyr från: en vandrare med tänd fackla, en
// vandrare alldeles bredvid, eller en varelse som är vaken.
func (w *vandring) hot(a *djur, radie int) ([2]int, bool) {
	p := [2]int{a.X, a.Y}
	bast, bastAvst := [2]int{}, -1
	prova := func(q [2]int, r int) {
		if d := avstand(p, q); d <= r && (bastAvst < 0 || d < bastAvst) {
			bast, bastAvst = q, d
		}
	}
	for _, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		r := 2
		if v.Fackla > 0 {
			r = radie
		}
		prova([2]int{v.X, v.Y}, r)
	}
	for _, e := range w.Varelser {
		if e.Liv > 0 && e.Syssla != "sover" {
			prova([2]int{e.X, e.Y}, radie-1)
		}
	}
	for _, e := range w.Eldar {
		prova([2]int{e.X, e.Y}, radie)
	}
	return bast, bastAvst >= 0
}

// djurensTakt låter djuren nära fly från det som hotar dem, eller flytta
// sig lite av sig själva. Den som hör en flock som flyr får ljudet.
func (l *lobby) djurensTakt(k *grund.Kvall) {
	w, d := l.vand, l.data
	dd := &d.Djuren
	takt := k.Takt()
	dj := w.djup
	// De släppta som har kommit fram flyger bort (bruket.go).
	w.Djur = slices.DeleteFunc(w.Djur, func(a *djur) bool {
		return a.Mot != nil && (takt >= a.Till || [2]int{a.X, a.Y} == *a.Mot)
	})
	for _, a := range w.Djur {
		t := dd.typ(a.Typ)
		if t == nil || !w.djurNara(a) || takt-a.Steg < d.takter(t.StegSek) {
			continue
		}
		// Fladdermusen som är släppt flyger mot vägen upp.
		if a.Mot != nil {
			if vag, ok := dj.vagen([2]int{a.X, a.Y}, *a.Mot); ok && len(vag) > 0 {
				a.FranX, a.FranY = a.X, a.Y
				a.X, a.Y = vag[0][0], vag[0][1]
				a.Steg = takt
			} else {
				a.Till = takt
			}
			continue
		}
		passar := func(q [2]int) bool {
			if t.Vatten {
				return dj.IVatten(q[0], q[1])
			}
			return dj.Gangbar(q[0], q[1]) && !dj.iIngangsrum(q[0], q[1])
		}
		p := [2]int{a.X, a.Y}
		mal, flyr := p, false
		h, ok := w.hot(a, dd.Flyr)
		if takt < a.Skramd {
			for _, v := range w.vandrare() {
				if !v.Uppe && !v.Dod {
					h, ok = [2]int{v.X, v.Y}, true
				}
			}
		}
		if ok {
			bastAvst := avstand(p, h)
			for _, s := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				q := [2]int{p[0] + s[0], p[1] + s[1]}
				if passar(q) && avstand(q, h) > bastAvst {
					mal, bastAvst = q, avstand(q, h)
				}
			}
			flyr = true
		} else if r := taktslump(k, slumpDjur, int64(a.ID)); r.Float64() < dd.Vandrar/float64(d.Takt.TakterISekunden) {
			s := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}[r.IntN(4)]
			if q := [2]int{p[0] + s[0], p[1] + s[1]}; passar(q) && avstand(q, a.Hem) <= 5 {
				mal = q
			}
		}
		if mal == p {
			continue
		}
		if flyr && takt-a.Flyr > d.takter(6) {
			l.horDjuret(a, t, takt)
		}
		if flyr {
			a.Flyr = takt
		}
		a.FranX, a.FranY = a.X, a.Y
		a.X, a.Y = mal[0], mal[1]
		a.Steg = takt
	}
}

// horDjuret låter den som är nära höra en flock som börjar fly.
func (l *lobby) horDjuret(a *djur, t *Djurtyp, takt int) {
	for _, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		r := l.data.Varelser.Hors
		if dist := avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}); float64(dist) <= r {
			lj := ljudvy{t.Ljud, takt, max(0.15, 1-float64(dist)/(r+1)), a.X - v.X, a.Y - v.Y}
			v.ljud = append(v.ljud, lj)
			if len(v.ljud) > 6 {
				v.ljud = v.ljud[len(v.ljud)-6:]
			}
		}
	}
}

// djurvy är ett djur som sidan ritar.
type djurvy struct {
	ID     int    `json:"id"`
	Typ    string `json:"typ"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	FranX  int    `json:"franX"`
	FranY  int    `json:"franY"`
	Steg   int    `json:"steg"`
	Tps    int    `json:"tps"`
	Flyger bool   `json:"flyger,omitempty"`
}

// syndaDjur ger djuren vandraren ser.
func (l *lobby) syndaDjur(jag *vandrare) []djurvy {
	var ut []djurvy
	for _, a := range l.vand.Djur {
		t := l.data.Djuren.typ(a.Typ)
		if t == nil || !jag.ser(a.X, a.Y) {
			continue
		}
		ut = append(ut, djurvy{a.ID, a.Typ, a.X, a.Y, a.FranX, a.FranY, a.Steg, l.data.takter(t.StegSek), t.Flyger})
	}
	return ut
}

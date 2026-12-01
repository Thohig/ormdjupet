package main

// Väckelsen (docs/vackelsen.md): när en vandrare dör och den andra är nere
// lämnar lågan kroppen, och en lågbärare tar den en bit bort. Medan lågan
// brinner är den döda ett irrbloss, som går nära den levande och visar
// vägen. Den som fäller lågbäraren och bär lågan tillbaka till kroppen
// väcker den döda, en gång per vandrare och natt, och inte efter dånet.

import (
	"slices"
	"strconv"

	"djupet/grund"
)

// Vackelsedata är väckelsens siffror ur data/vackelsen.json.
type Vackelsedata struct {
	LagaSek float64 `json:"laga_sekunder"`
	// Avstand är hur många steg från kroppen lågbäraren dyker upp, lägst
	// och högst.
	Avstand [2]int `json:"avstand"`
	// IrrblossRadie är hur långt från den levande irrblosset får gå, och
	// IrrblossSikt hur långt det ser.
	IrrblossRadie int `json:"irrbloss_radie"`
	IrrblossSikt  int `json:"irrbloss_sikt"`
	// Lockar är chansen i sekunden att en varelse som ser irrblosset går
	// efter det.
	Lockar float64 `json:"lockar"`
	// Barare är varelsen som bär lågan, och Laga föremålet den tappar.
	Barare string `json:"barare"`
	Laga   string `json:"laga"`
}

func (d *Data) kontrolleraVackelsen(k *grund.Kontroll) {
	const fil = "vackelsen.json"
	v := d.Vackelsen
	if v.LagaSek < 10 || v.LagaSek > 1200 || v.Avstand[0] < 1 || v.Avstand[1] < v.Avstand[0] || v.Avstand[1] > 60 {
		k.Fel(fil, "laga_sekunder ska vara 10–1200 och avstand två tal 1–60 i ordning")
	}
	if v.IrrblossRadie < 2 || v.IrrblossRadie > 60 || v.IrrblossSikt < 1 || v.IrrblossSikt > 10 || v.Lockar < 0 || v.Lockar > 1 {
		k.Fel(fil, "irrbloss_radie ska vara 2–60, irrbloss_sikt 1–10 och lockar 0–1")
	}
	if d.varelsetyp(v.Barare) == nil {
		k.Fel(fil, "barare %q står inte i varelser.json", v.Barare)
	}
	if t := d.foremalstyp(v.Laga); t == nil || !t.Laga {
		k.Fel(fil, "laga %q ska vara ett föremål i foremal.json med laga", v.Laga)
	}
	for _, id := range []string{"laga", "laga_dod", "laga_slocknar", "vackt"} {
		if _, ok := d.Spelkort.Kort[id]; !ok {
			k.Fel("spelkort.json", "kortet %s saknas", id)
		}
	}
}

// kropp är där den döda föll; för den levande där hen står.
func (v *vandrare) kropp() [2]int {
	if v.Kropp != nil {
		return *v.Kropp
	}
	return [2]int{v.X, v.Y}
}

// irrbloss är sant för en död vars låga brinner.
func (v *vandrare) irrbloss() bool { return v.Dod && v.Laga }

// lagan låter lågan lämna den döda, om den andra är nere och kan väcka
// henom: en lågbärare dyker upp en bit bort.
func (l *lobby) lagan(k *grund.Kvall, nr int, v *vandrare) {
	d := l.data
	w := l.vand
	t := d.varelsetyp(d.Vackelsen.Barare)
	if t == nil || v.Vackt || w.danat() || !w.annanNere(v) {
		return
	}
	p, ok := w.laganRuta(k, nr, v.kropp(), d)
	if !ok {
		return
	}
	takt := k.Takt()
	v.Laga = true
	v.LagaTill = takt + d.takter(d.Vackelsen.LagaSek)
	w.nastaID++
	w.Varelser = append(w.Varelser, &varelse{
		ID: w.nastaID, Typ: t.ID, X: p[0], Y: p[1], FranX: p[0], FranY: p[1],
		Liv: t.Liv, Hem: p, Jagar: -1, Steg: -1000, Slag: -1000, Laga: nr + 1,
	})
	namn := platsnamn(k, nr)
	l.loggaTill(nr, loggrad{Key: "logg_laga_dod"})
	l.kortUr(v, "laga_dod")
	for m, a := range w.vandrare() {
		if m != nr && !a.Uppe && !a.Dod {
			l.loggaTill(m, loggrad{Key: "logg_laga", Vars: []string{"namn", namn}})
			l.kortUr(a, "laga", kortrad{d.Text("rad_laga_tid", "n", d.tal(d.Vackelsen.LagaSek/60)), "varn"})
		}
	}
}

// laganRuta väljer var lågbäraren dyker upp: en golvruta som går att nå
// från kroppen, mellan avstånden, med taktslumpen.
func (w *vandring) laganRuta(k *grund.Kvall, nr int, fran [2]int, d *Data) ([2]int, bool) {
	a := d.Vackelsen.Avstand
	dj := w.djup
	avst := map[[2]int]int{fran: 0}
	ko := [][2]int{fran}
	var mojliga [][2]int
	langst, langstBort := fran, 0
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		s := avst[p]
		if s >= a[0] && w.varelseVid(p[0], p[1]) == nil && !w.upptagen(-1, p[0], p[1]) {
			mojliga = append(mojliga, p)
		}
		if s > langstBort {
			langst, langstBort = p, s
		}
		if s >= a[1] {
			continue
		}
		for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + h[0], p[1] + h[1]}
			if _, sett := avst[q]; sett || !dj.Gangbar(q[0], q[1]) {
				continue
			}
			avst[q] = s + 1
			ko = append(ko, q)
		}
	}
	if len(mojliga) == 0 {
		return langst, langstBort >= 2
	}
	return mojliga[taktslump(k, slumpVackelse, int64(nr)).IntN(len(mojliga))], true
}

// tappaLagan lägger lågan i högen där lågbäraren föll.
func (w *vandring) tappaLagan(e *varelse, h *hog, d *Data) {
	if e.Laga <= 0 {
		return
	}
	dod := w.V[e.Laga-1]
	if dod == nil || !dod.irrbloss() {
		return
	}
	f := w.nyttForemal(d.Vackelsen.Laga)
	f.Dod, f.Slocknar = e.Laga, dod.LagaTill
	h.Foremal = append(h.Foremal, f)
	e.Laga = 0
}

// vackelsensTakt låter lågan slockna när tiden är ute, eller när ingen
// finns kvar som kan väcka, och väcker den döda när den levande står vid
// kroppen med lågan.
func (l *lobby) vackelsensTakt(k *grund.Kvall) {
	w := l.vand
	takt := k.Takt()
	for nr, v := range w.vandrare() {
		if !v.irrbloss() {
			continue
		}
		if takt >= v.LagaTill || !w.annanNere(v) {
			l.slackLagan(k, nr, v, takt >= v.LagaTill)
		}
	}
	for m, a := range w.vandrare() {
		if a.Uppe || a.Dod {
			continue
		}
		for _, f := range a.Ryggsack {
			if f.Dod <= 0 {
				continue
			}
			dod := w.V[f.Dod-1]
			if dod != nil && dod.irrbloss() && avstand([2]int{a.X, a.Y}, dod.kropp()) <= 1 {
				l.vacka(k, f.Dod-1, dod, m, a, f.ID)
				break
			}
		}
	}
}

// slackLagan låter den dödas låga slockna: lågbäraren tappar den, och den
// som bär den har den inte längre.
func (l *lobby) slackLagan(k *grund.Kvall, nr int, v *vandrare, sa bool) {
	w := l.vand
	v.Laga = false
	v.X, v.Y = v.kropp()[0], v.kropp()[1]
	v.FranX, v.FranY = v.X, v.Y
	v.Hall, v.Mal, v.Minst, v.vag = "", nil, "", nil
	v.sikt = nil
	ar := func(f foremal) bool { return f.Dod == nr+1 }
	for _, a := range w.vandrare() {
		a.Ryggsack = slices.DeleteFunc(a.Ryggsack, ar)
	}
	for _, h := range w.Hogar {
		h.Foremal = slices.DeleteFunc(h.Foremal, ar)
	}
	w.stadaHogar()
	for _, e := range w.Varelser {
		if e.Laga == nr+1 {
			e.Laga = 0
		}
	}
	if !sa {
		return
	}
	namn := platsnamn(k, nr)
	for m, a := range w.vandrare() {
		if m == nr {
			l.loggaTill(m, loggrad{Key: "logg_laga_slocknar_dod"})
		} else {
			l.loggaTill(m, loggrad{Key: "logg_laga_slocknar", Vars: []string{"namn", namn}})
		}
		l.kortUr(a, "laga_slocknar")
	}
}

// vacka väcker den döda med lågan: hen reser sig vid kroppen med ett liv
// och en tänd fackla. Packningen ligger kvar i högen.
func (l *lobby) vacka(k *grund.Kvall, nr int, v *vandrare, m int, a *vandrare, laga int) {
	d := l.data
	w := l.vand
	takt := k.Takt()
	a.Ryggsack = slices.DeleteFunc(a.Ryggsack, func(f foremal) bool { return f.ID == laga })
	p := v.kropp()
	if w.upptagen(nr, p[0], p[1]) {
		if q, ok := w.djup.golvNara(p, 2); ok && !w.upptagen(nr, q[0], q[1]) {
			p = q
		}
	}
	v.Dod, v.Laga, v.Vackt = false, false, true
	v.Kropp = nil
	v.X, v.Y, v.FranX, v.FranY = p[0], p[1], p[0], p[1]
	v.Hall, v.Mal, v.Minst, v.vag = "", nil, "", nil
	v.Liv = 1
	v.Steg, v.Strid, v.Traffad = takt, takt, 0
	v.DogAv, v.DogHall = "", ""
	v.Fackla = d.takter(d.Sikten.Brinntid) / 2
	v.sikt = nil
	l.efterDockan(v)
	for n, b := range w.vandrare() {
		namn := platsnamn(k, nr)
		if n == nr {
			namn = platsnamn(k, m)
		}
		key := "logg_vackte"
		if n == nr {
			key = "logg_vackt"
		}
		l.loggaTill(n, loggrad{Key: key, Vars: []string{"namn", namn}})
		l.kortUr(b, "vackt")
	}
	w.Mitt = append(w.Mitt, kronhandelse{Takt: takt, Typ: "vackelse", X: p[0], Y: p[1], Fran: m + 1})
}

// irrblossTakt låter irrblosset gå ett steg, inom radien från den levande,
// genom ingenting som lever, och se runt sig.
func (l *lobby) irrblossTakt(nr int, v *vandrare, takt int) {
	d := l.data
	w := l.vand
	a, ok := w.andraNere(nr)
	if ok && takt-v.Steg >= d.Takt.TakterPerSteg {
		if x, y, ska := w.nastaRuta(v); ska && w.djup.Gangbar(x, y) {
			if v.Hall == "" && v.Mal == nil {
				v.Minst = ""
			}
			fore := avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y})
			efter := avstand([2]int{x, y}, [2]int{a.X, a.Y})
			if efter <= d.Vackelsen.IrrblossRadie || efter < fore {
				v.FranX, v.FranY = v.X, v.Y
				v.X, v.Y = x, y
				v.Steg, v.StegTakter = takt, d.Takt.TakterPerSteg
				if len(v.vag) > 0 && v.vag[0] == [2]int{x, y} {
					v.vag = v.vag[1:]
				}
				if v.Mal != nil && *v.Mal == [2]int{x, y} {
					v.Mal = nil
				}
			} else {
				v.Hall, v.Mal, v.Minst, v.vag = "", nil, "", nil
			}
		}
	}
	w.sikten(v, d)
}

// lockas låter en varelse som inte jagar någon gå efter ett irrbloss den
// ser, ibland.
func (w *vandring) lockas(k *grund.Kvall, e *varelse, t *Varelsetyp, d *Data) {
	if e.Jagar >= 0 || e.Mal != nil || d.Vackelsen.Lockar <= 0 {
		return
	}
	for _, v := range w.vandrare() {
		if !v.irrbloss() {
			continue
		}
		p := [2]int{v.X, v.Y}
		if avstand(p, [2]int{e.X, e.Y}) > t.Syn || !w.djup.fritt(p, [2]int{e.X, e.Y}) {
			continue
		}
		if taktslump(k, slumpVackelse, int64(e.ID), 1).Float64() < d.Vackelsen.Lockar/float64(d.Takt.TakterISekunden) {
			e.Mal = &p
			return
		}
	}
}

// aiVackelse är det den levande AI:n gör för den döda: bär lågan till
// kroppen, och anfaller en lågbärare den ser om den har mer än ett liv.
func (w *vandring) aiVackelse(nr int, v *vandrare, d *Data) string {
	for _, f := range v.Ryggsack {
		if f.Dod > 0 {
			if dod := w.V[f.Dod-1]; dod != nil && dod.irrbloss() {
				p := dod.kropp()
				if v.Mal == nil || *v.Mal != p {
					return "m:" + strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
				}
				return ""
			}
		}
	}
	// Lågan i en hög den ser går den till; den tar den när den står vid den.
	for _, h := range w.Hogar {
		for _, f := range h.Foremal {
			if f.Dod > 0 && v.ser(h.X, h.Y) {
				if avstand([2]int{v.X, v.Y}, [2]int{h.X, h.Y}) <= 1 {
					return "k:" + strconv.Itoa(f.ID)
				}
				if v.Mal == nil || *v.Mal != [2]int{h.X, h.Y} {
					return "m:" + strconv.Itoa(h.X) + "," + strconv.Itoa(h.Y)
				}
				return ""
			}
		}
	}
	if v.Liv < 2 {
		return ""
	}
	for _, e := range w.Varelser {
		if e.Laga > 0 && e.Liv > 0 && v.ser(e.X, e.Y) && v.Anfaller != e.ID {
			return "a:" + strconv.Itoa(e.ID)
		}
	}
	return ""
}

// aiIrrbloss är det den döda AI:n gör som irrbloss: går mot lågbäraren när
// den ser den, och annars nära den levande.
func (w *vandring) aiIrrbloss(nr int, v *vandrare, d *Data) string {
	a, ok := w.andraNere(nr)
	if !ok {
		return ""
	}
	for _, e := range w.Varelser {
		if e.Laga == nr+1 && e.Liv > 0 && v.ser(e.X, e.Y) {
			p := [2]int{e.X, e.Y}
			if avstand(p, [2]int{v.X, v.Y}) > 1 && (v.Mal == nil || *v.Mal != p) {
				return "m:" + strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
			}
			return ""
		}
	}
	if avstand([2]int{v.X, v.Y}, [2]int{a.X, a.Y}) > 4 {
		p := [2]int{a.X, a.Y}
		if v.Mal == nil || avstand(*v.Mal, p) > 2 {
			return "m:" + strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
		}
	}
	return ""
}

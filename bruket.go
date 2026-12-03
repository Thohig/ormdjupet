package main

// Bruket (docs/fler-foremal-2.md): fler sätt att använda föremålen än att
// ha dem på sig och dricka dem.
//
//   - A. Att kasta (kk:id,x,y): ett föremål med kast släpps på en ruta man
//     ser och flyger dit: kastkniven, betet, brandflaskan, det vigda
//     vattnet, och lockpipan och rökpulvret på avstånd.
//   - B. Att lägga ut (pa:id på ett föremål med ut): snubbeltråden,
//     björnsaxen, bjällran, saltet och kritan blir kvar på rutan och
//     verkar på varelserna som kommer dit. Vandraren går aldrig i dem.
//   - C. Att fånga djur med håven, och de levande föremålen: djuren dör i
//     säcken efter en stund, och den som släpps gör något (fladdermusen
//     flyger mot en väg upp, råttan blir bete). Kanariefågeln tystnar när
//     en varelse är nära.
//   - D. Att blanda (b:id,id): två föremål blir ett nytt, efter recepten.
//   - E. Att använda på djupet (F): fackeloljan tänder en släckt
//     väggfackla, spegeln skrämmer det som fruktar den eller visar vad som
//     finns bakom hörnet, och repet i säcken är ett rep att klättra ner i
//     klyftan med. Timglaset och benluren är drycker (drycker.go).

import (
	"slices"
	"strconv"
	"strings"

	"djupet/grund"
)

// Kast är vad ett föremål gör när det kastas: verkan, hur långt det når,
// skadan och kraften (kniv och vigt), hur länge (bete och eld), och
// radien (bete, eld, locka och rok). Kvar är sant för det som blir
// liggande där det landade, som kniven.
type Kast struct {
	Rutor  int     `json:"rutor"`
	Verkan string  `json:"verkan"`
	Skada  int     `json:"skada,omitempty"`
	Kraft  int     `json:"kraft,omitempty"`
	Sek    float64 `json:"sekunder,omitempty"`
	Radie  int     `json:"radie,omitempty"`
	Kvar   bool    `json:"kvar,omitempty"`
}

// kastverkan är det ett kast kan göra.
var kastverkan = []string{"kniv", "bete", "eld", "locka", "rok", "vigt"}

// Ut är vad ett föremål gör när det läggs ut: verkan, hur länge det håller
// en varelse fast, skadan, och hur många gånger det räcker (0 för alltid
// kvar i säcken, som kritan; 1 för att det läggs ut helt).
type Ut struct {
	Verkan string  `json:"verkan"`
	Sek    float64 `json:"sekunder,omitempty"`
	Skada  int     `json:"skada,omitempty"`
	Ganger int     `json:"ganger"`
}

// utverkan är det något utlagt kan göra.
var utverkan = []string{"snubbla", "sax", "bjallra", "salt", "krita"}

// Levande är ett djur i säcken: hur länge det lever, och vad det gör när
// man släpper det (hem: flyger mot en väg upp; bete: blir bete en stund;
// annars springer det bara bort). Djur är djuret det blir på golvet.
type Levande struct {
	Sek   float64 `json:"sekunder"`
	Slapp string  `json:"slapp,omitempty"`
	Djur  string  `json:"djur"`
}

// Recept är två föremål som blir ett tredje (D).
type Recept struct {
	Av   [2]string `json:"av"`
	Blir string    `json:"blir"`
}

// brukPaDjupet är vad F kan göra med ett föremål (E).
var brukPaDjupet = []string{"olja", "spegel", "rep"}

func (d *Data) kontrolleraBruket(k *grund.Kontroll) {
	const fil = "foremal.json"
	f := &d.Foremal
	text := func(id, key string) {
		if d.Spelarsidan[key] == "" {
			k.Fel("spelarsidan.json", "%s: texten %s saknas", id, key)
		}
	}
	for _, t := range f.Typer {
		if c := t.Kast; c != nil {
			if !slices.Contains(kastverkan, c.Verkan) || c.Rutor < 1 || c.Rutor > 10 || c.Sek < 0 || c.Sek > 120 || c.Radie < 0 || c.Radie > 20 || c.Skada < 0 || c.Skada > 5 {
				k.Fel(fil, "%s: kast ska ha en verkan av %v, rutor 1–10, sekunder 0–120, radie 0–20 och skada 0–5", t.ID, kastverkan)
			}
			text(t.ID, nyckel("logg_kast_", c.Verkan))
		}
		if u := t.Ut; u != nil {
			if !slices.Contains(utverkan, u.Verkan) || u.Ganger < 0 || u.Ganger > 10 || u.Sek < 0 || u.Sek > 60 || u.Skada < 0 || u.Skada > 5 {
				k.Fel(fil, "%s: ut ska ha en verkan av %v, ganger 0–10, sekunder 0–60 och skada 0–5", t.ID, utverkan)
			}
			text(t.ID, nyckel("logg_ut_", u.Verkan))
		}
		if lv := t.Levande; lv != nil {
			if lv.Sek < 10 || lv.Sek > 1800 || !slices.Contains([]string{"", "hem", "bete"}, lv.Slapp) || d.Djuren.typ(lv.Djur) == nil {
				k.Fel(fil, "%s: levande ska ha sekunder 10–1800, slapp \"\", hem eller bete, och ett djur ur djuren.json", t.ID)
			}
		}
		if t.PaDjupet != "" && !slices.Contains(brukPaDjupet, t.PaDjupet) {
			k.Fel(fil, "%s: pa_djupet ska vara en av %v", t.ID, brukPaDjupet)
		}
		if t.Kanarie < 0 || t.Kanarie > 20 || t.Ganger < 0 || t.Ganger > 20 {
			k.Fel(fil, "%s: kanarie ska vara 0–20 rutor och ganger 0–20", t.ID)
		}
	}
	for _, dt := range d.Djuren.Typer {
		if dt.Foremal != "" && d.foremalstyp(dt.Foremal) == nil {
			k.Fel("djuren.json", "%s: föremålet %q finns inte", dt.ID, dt.Foremal)
		}
	}
	if f.Flaska != "" && d.foremalstyp(f.Flaska) == nil {
		k.Fel(fil, "flaska: föremålet %q finns inte", f.Flaska)
	}
	if f.KanarieDor < 0 || f.KanarieDor > 1 {
		k.Fel(fil, "kanarie_dor ska vara 0–1")
	}
	for _, r := range f.Blanda {
		for _, id := range []string{r.Av[0], r.Av[1], r.Blir} {
			if d.foremalstyp(id) == nil {
				k.Fel(fil, "blanda: föremålet %q finns inte", id)
			}
		}
	}
}

// utlagd är något vandraren har lagt ut (B): verkan, rutan, krita åt
// hållet Hall, hur många gånger det har ringt, och takten det senast
// verkade.
type utlagd struct {
	Typ    string `json:"typ"`
	Verkan string `json:"verkan"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Hall   string `json:"hall,omitempty"`
	Lat    int    `json:"lat,omitempty"`
}

// eld är en brandflaska som brinner, och bete ett bete som ligger (A), till
// takten Till.
type eld struct {
	X     int `json:"x"`
	Y     int `json:"y"`
	Radie int `json:"radie"`
	Till  int `json:"till"`
}

type bete struct {
	X     int `json:"x"`
	Y     int `json:"y"`
	Radie int `json:"radie"`
	Till  int `json:"till"`
}

// atertand är en väggfackla som har tänts igen, till takten Till (E).
type atertand struct {
	P    [2]int `json:"p"`
	Till int    `json:"till"`
}

// hittaForemal ger platsen i ryggsäcken för föremålet med numret, eller -1.
func (v *vandrare) hittaForemal(id int) int {
	return slices.IndexFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
}

// ---- A. Att kasta ----

// tolkaKast läser önskemålet kk:id,x,y.
func tolkaKast(o string) (id int, p [2]int, ok bool) {
	s, hittad := strings.CutPrefix(o, "kk:")
	if !hittad {
		return 0, p, false
	}
	delar := strings.Split(s, ",")
	if len(delar) != 3 {
		return 0, p, false
	}
	var tal [3]int
	for i, d := range delar {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0, p, false
		}
		tal[i] = n
	}
	return tal[0], [2]int{tal[1], tal[2]}, tal[0] > 0
}

// kasta kastar föremålet till rutan mal, om det går: en ruta vandraren
// ser, med fri sikt, inom kastets rutor.
func (l *lobby) kasta(k *grund.Kvall, p *grund.Plats, v *vandrare, id int, mal [2]int) {
	w, d := l.vand, l.data
	takt := k.Takt()
	i := v.hittaForemal(id)
	if i < 0 {
		return
	}
	f := v.Ryggsack[i]
	t := d.foremalstyp(f.Typ)
	if t == nil || t.Kast == nil {
		l.svara(p, v, takt, "logg_kastas_inte")
		return
	}
	c := t.Kast
	har := [2]int{v.X, v.Y}
	if !v.ser(mal[0], mal[1]) || avstand(har, mal) > c.Rutor || !w.djup.fritt(har, mal) || !w.djup.Gangbar(mal[0], mal[1]) {
		l.svara(p, v, takt, "logg_kast_for_langt")
		return
	}
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	v.Steg, v.Strid = takt, takt
	v.later("kast", 0, 0)
	v.later("duns", mal[0]-v.X, mal[1]-v.Y)
	vars := []string{"sak", t.Namn}
	switch c.Verkan {
	case "kniv":
		if e := w.varelseVid(mal[0], mal[1]); e != nil && e.Liv > 0 {
			et := d.varelsetyp(e.Typ)
			if d.traffar(k, p.Nr, c.Kraft, et.Forsvar) {
				l.skada(p.Nr, v, e, et, max(1, c.Skada), takt)
				vars = append(vars, "traff", d.Text("rad_traffade"))
			} else {
				vars = append(vars, "traff", d.Text("rad_missade"))
			}
		} else {
			vars = append(vars, "traff", "")
		}
	case "bete":
		w.Beten = append(w.Beten, &bete{mal[0], mal[1], c.Radie, takt + d.takter(c.Sek)})
	case "eld":
		w.Eldar = append(w.Eldar, &eld{mal[0], mal[1], c.Radie, takt + d.takter(c.Sek)})
		l.tandVaggfacklor(mal, c.Radie+1, takt)
	case "locka", "rok":
		for _, e := range w.Varelser {
			if e.Liv <= 0 || avstand([2]int{e.X, e.Y}, mal) > c.Radie {
				continue
			}
			switch {
			case c.Verkan == "rok" && e.Jagar == p.Nr:
				e.Jagar, e.Mal = -1, nil
			case c.Verkan == "locka" && e.Jagar < 0:
				m := mal
				e.Mal = &m
				if e.Syssla == "sover" || e.Syssla == "ater" {
					e.Syssla = ""
				}
			}
		}
	case "vigt":
		for _, e := range w.Varelser {
			et := d.varelsetyp(e.Typ)
			if e.Liv > 0 && et != nil && slices.Contains(et.Fruktar, "vigt") && avstand([2]int{e.X, e.Y}, mal) <= 1 {
				l.skada(p.Nr, v, e, et, max(1, c.Skada), takt)
			}
		}
	}
	if c.Kvar {
		w.Hogar = append(w.Hogar, &hog{X: mal[0], Y: mal[1], Foremal: []foremal{{ID: f.ID, Typ: f.Typ}}})
	}
	l.loggaTill(p.Nr, loggrad{Key: nyckel("logg_kast_", c.Verkan), Vars: vars})
}

// tandVaggfacklor tänder de släckta väggfacklorna inom radien runt p igen.
// Svarar med hur många.
func (l *lobby) tandVaggfacklor(p [2]int, radie, takt int) int {
	w := l.vand
	tanda := 0
	for _, q := range slices.Clone(w.Slocknade) {
		if avstand(p, q) <= radie {
			l.tandIgen(q, takt)
			tanda++
		}
	}
	return tanda
}

// tandIgen tänder väggfacklan på p igen, i aterTand sekunder.
func (l *lobby) tandIgen(p [2]int, takt int) {
	w := l.vand
	delete(w.djup.borta, p)
	w.Borta = slices.DeleteFunc(w.Borta, func(q [2]int) bool { return q == p })
	w.Slocknade = slices.DeleteFunc(w.Slocknade, func(q [2]int) bool { return q == p })
	w.Atertanda = slices.DeleteFunc(w.Atertanda, func(a atertand) bool { return a.P == p })
	w.Atertanda = append(w.Atertanda, atertand{p, takt + l.data.takter(l.data.Foremal.AterTandSek)})
	w.djup.ljusversion++
	l.skickaChunkIgen(p)
}

// slockna släcker väggfacklan på p, så att den kan tändas igen.
func (w *vandring) slockna(p [2]int) {
	w.taBort(p, true)
	if !slices.Contains(w.Slocknade, p) {
		w.Slocknade = append(w.Slocknade, p)
	}
}

// aterTand är sant när väggfacklan på p har tänts igen och fortfarande
// brinner.
func (w *vandring) aterTand(p [2]int, takt int) bool {
	for _, a := range w.Atertanda {
		if a.P == p && a.Till > takt {
			return true
		}
	}
	return false
}

// skada gör skadan på varelsen, väcker den, och låter den dö som av ett
// slag (strid.go).
func (l *lobby) skada(nr int, v *vandrare, e *varelse, t *Varelsetyp, skada, takt int) {
	e.Liv -= skada
	e.Traffad = takt
	if e.Jagar < 0 {
		e.Jagar = nr
	}
	e.Syssla = ""
	if e.Liv <= 0 {
		v.later("dor", e.X-v.X, e.Y-v.Y)
		l.vand.dor(e, takt, t, l.data)
		l.loggaTill(nr, loggrad{Varelse: e.Typ, Text: "dor", Nr: e.ID})
		var rader []kortrad
		if t.Guld > 0 {
			rader = append(rader, kortrad{l.data.Text("rad_tappade", "guld", strconv.Itoa(t.Guld)), "gold"})
		}
		l.kortVarelse(v, e, "striden", true, l.data.varelseText(e.Typ, "dor", e.ID), rader...)
	}
}

// sparrad är sant när varelsen inte går in på rutan: en eld brinner där,
// eller den fruktar saltet som ligger där.
func (w *vandring) sparrad(t *Varelsetyp, q [2]int, takt int) bool {
	for _, e := range w.Eldar {
		if e.Till > takt && avstand(q, [2]int{e.X, e.Y}) <= e.Radie {
			return true
		}
	}
	if slices.Contains(t.Fruktar, "salt") {
		for _, u := range w.Utlagda {
			if u.Verkan == "salt" && u.X == q[0] && u.Y == q[1] {
				return true
			}
		}
	}
	return false
}

// ---- B. Att lägga ut ----

// laggUt lägger ut föremålet på rutan vandraren står på. Det som räcker
// flera gånger blir kvar i säcken tills det är slut.
func (l *lobby) laggUt(p *grund.Plats, v *vandrare, i int, t *Foremalstyp, takt int) {
	w := l.vand
	u := t.Ut
	for _, o := range w.Utlagda {
		if o.X == v.X && o.Y == v.Y {
			l.svara(p, v, takt, "logg_redan_utlagt")
			return
		}
	}
	if w.djup.iIngangsrum(v.X, v.Y) && u.Verkan != "krita" {
		l.svara(p, v, takt, "logg_inte_har")
		return
	}
	hall := ""
	if u.Verkan == "krita" {
		hall = vaderstreck(v.X-v.FranX, v.Y-v.FranY)
		if v.X == v.FranX && v.Y == v.FranY {
			hall = "n"
		}
	}
	w.Utlagda = append(w.Utlagda, &utlagd{Typ: t.ID, Verkan: u.Verkan, X: v.X, Y: v.Y, Hall: hall})
	v.later("klick", 0, 0)
	f := &v.Ryggsack[i]
	f.Anv++
	if u.Ganger > 0 && f.Anv >= u.Ganger {
		v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	}
	v.Steg = takt
	l.loggaTill(p.Nr, loggrad{Key: nyckel("logg_ut_", u.Verkan), Vars: []string{"sak", t.Namn}})
}

// utlagdasTakt låter det utlagda verka på varelserna och djuren som kommer
// dit.
func (l *lobby) utlagdasTakt(k *grund.Kvall) {
	w, d := l.vand, l.data
	takt := k.Takt()
	kvar := w.Utlagda[:0]
	for _, u := range w.Utlagda {
		q := [2]int{u.X, u.Y}
		t := d.foremalstyp(u.Typ)
		borta := false
		switch u.Verkan {
		case "snubbla", "sax":
			e := w.varelseVid(u.X, u.Y)
			if e == nil || e.Liv <= 0 || t == nil || t.Ut == nil {
				break
			}
			e.Fast = takt + d.takter(t.Ut.Sek)
			e.Mal = nil
			if t.Ut.Skada > 0 {
				e.Liv = max(1, e.Liv-t.Ut.Skada)
				e.Traffad = takt
			}
			l.horBruk(q, "falla", nyckel("logg_ut_slog_", u.Verkan), d.Varelser.Hors*2, takt, true)
			borta = true
		case "bjallra":
			if takt-u.Lat < d.takter(5) {
				break
			}
			nara := false
			for _, e := range w.Varelser {
				if e.Liv > 0 && avstand([2]int{e.X, e.Y}, q) <= 1 {
					nara = true
				}
			}
			for _, a := range w.Djur {
				if avstand([2]int{a.X, a.Y}, q) <= 1 {
					nara = true
				}
			}
			if nara {
				u.Lat = takt
				l.horBruk(q, "klang", "logg_bjallran", 0, takt, false)
			}
		}
		if !borta {
			kvar = append(kvar, u)
		}
	}
	w.Utlagda = kvar
	// Det som brinner och betet tar slut.
	w.Eldar = slices.DeleteFunc(w.Eldar, func(e *eld) bool { return e.Till <= takt })
	for _, b := range w.Beten {
		if b.Till <= takt {
			for _, e := range w.Varelser {
				if e.Syssla == "ater" && avstand([2]int{e.X, e.Y}, [2]int{b.X, b.Y}) <= 1 {
					e.Syssla = ""
				}
			}
		}
	}
	w.Beten = slices.DeleteFunc(w.Beten, func(b *bete) bool { return b.Till <= takt })
	w.Atertanda = slices.DeleteFunc(w.Atertanda, func(a atertand) bool { return a.Till <= takt })
	// Betet lockar de varelser som inte jagar, och vid betet äter de.
	for _, b := range w.Beten {
		bp := [2]int{b.X, b.Y}
		for _, e := range w.Varelser {
			et := d.varelsetyp(e.Typ)
			if e.Liv <= 0 || e.Jagar >= 0 || e.Syssla == "sover" || et == nil || et.Hjartat || avstand([2]int{e.X, e.Y}, bp) > b.Radie {
				continue
			}
			if avstand([2]int{e.X, e.Y}, bp) <= 1 {
				e.Syssla, e.Mal = "ater", nil
			} else if e.Syssla != "ater" {
				m := bp
				e.Mal = &m
			}
		}
	}
}

// horBruk låter vandrarna höra något på rutan q: inom radien r, eller på
// hela nivån när r är 0, med raden i journalen. Utan bara när hen inte ser
// det, om sedd är sant.
func (l *lobby) horBruk(q [2]int, sort, key string, r float64, takt int, utanSedd bool) {
	dj := l.vand.djup
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod || dj.nivaFor(v.Y) != dj.nivaFor(q[1]) {
			continue
		}
		a := avstand([2]int{v.X, v.Y}, q)
		if r > 0 && float64(a) > r {
			continue
		}
		styrka := 0.6
		if r > 0 {
			styrka = max(0.15, 1-float64(a)/(r+1))
		}
		v.hora(ljudvy{sort, takt, styrka, q[0] - v.X, q[1] - v.Y})
		hall := l.data.Text(nyckel("hors_", skarmhall(q[0]-v.X, q[1]-v.Y)))
		if v.ser(q[0], q[1]) {
			hall = l.data.Text("hors_har")
		}
		l.loggaTill(nr, loggrad{Key: key, Vars: []string{"hall", hall}})
	}
}

// ---- C. Djuren i håven och de levande föremålen ----

// levandesTakt fångar djuren bredvid den som har håven, låter djuren i
// säcken dö efter en stund, och låter kanariefågeln sjunga eller tystna.
func (l *lobby) levandesTakt(k *grund.Kvall, nr int, v *vandrare) {
	w, d := l.vand, l.data
	takt := k.Takt()
	if v.Uppe || v.Dod {
		return
	}
	// Djuren som har levt färdigt i säcken.
	for i := 0; i < len(v.Ryggsack); i++ {
		f := v.Ryggsack[i]
		if f.Dor > 0 && takt >= f.Dor {
			v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
			i--
			if t := d.foremalstyp(f.Typ); t != nil {
				l.loggaTill(nr, loggrad{Key: "logg_dog_i_sacken", Vars: []string{"sak", t.Namn}})
			}
		}
	}
	// Håven fångar ett djur bredvid, högst ett i sekunden.
	if d.varde(v, "fanga", 0) > 0 && (v.Fangade == 0 || takt-v.Fangade >= d.takter(1)) {
		for i, a := range w.Djur {
			dt := d.Djuren.typ(a.Typ)
			if dt == nil || dt.Foremal == "" || a.Mot != nil || avstand([2]int{a.X, a.Y}, [2]int{v.X, v.Y}) > 1 {
				continue
			}
			ft := d.foremalstyp(dt.Foremal)
			if ft == nil {
				continue
			}
			w.Djur = slices.Delete(w.Djur, i, i+1)
			f := w.nyttForemal(ft.ID)
			f.X, f.Y = nyttLage(len(v.Ryggsack))
			if ft.Levande != nil {
				f.Dor = takt + d.takter(ft.Levande.Sek)
			}
			v.Ryggsack = append(v.Ryggsack, f)
			v.Fangade = takt
			v.later("hav", 0, 0)
			l.loggaTill(nr, loggrad{Key: "logg_fangade", Vars: []string{"sak", ft.Namn}})
			l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(ft.Bild, ft.ID), Rubrik: ft.Namn, Text: ft.Kort, Rader: d.foremalsRader(ft)})
			break
		}
	}
	// Kanariefågeln, en gång i sekunden.
	if takt%d.Takt.TakterISekunden != 0 {
		return
	}
	radie := 0.0
	for _, f := range v.Ryggsack {
		if t := d.foremalstyp(f.Typ); t != nil && t.Kanarie > radie {
			radie = t.Kanarie
		}
	}
	if radie <= 0 {
		v.KanarieTyst = false
		return
	}
	nara := false
	for _, e := range w.Varelser {
		if e.Liv > 0 && e.Syssla != "sover" && float64(avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y})) <= radie {
			nara = true
			break
		}
	}
	if nara != v.KanarieTyst {
		v.KanarieTyst = nara
		key := "logg_kanarie_sjunger"
		if nara {
			key = "logg_kanarie_tystnar"
		}
		l.loggaTill(nr, loggrad{Key: key})
	}
	if !nara && takt-v.KanarieLat >= d.takter(8) {
		v.KanarieLat = takt
		v.hora(ljudvy{"pip", takt, 0.25, 0, 0})
	}
}

// kanarienSlagen låter kanariefågeln kanske dö när vandraren blir slagen.
func (l *lobby) kanarienSlagen(k *grund.Kvall, nr int, v *vandrare) {
	d := l.data
	for i, f := range v.Ryggsack {
		t := d.foremalstyp(f.Typ)
		if t == nil || t.Kanarie <= 0 {
			continue
		}
		if taktslump(k, slumpKanarie, int64(nr)).Float64() < d.Foremal.KanarieDor {
			v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
			l.loggaTill(nr, loggrad{Key: "logg_kanarie_dog", Vars: []string{"sak", t.Namn}})
		}
		return
	}
}

// slappLevande släpper ett djur ur säcken: det blir ett djur på golvet,
// och gör det det ska. Svarar falskt för det som inte lever.
func (l *lobby) slappLevande(k *grund.Kvall, nr int, v *vandrare, id int) bool {
	w, d := l.vand, l.data
	takt := k.Takt()
	i := v.hittaForemal(id)
	if i < 0 {
		return false
	}
	t := d.foremalstyp(v.Ryggsack[i].Typ)
	if t == nil || t.Levande == nil {
		return false
	}
	lv := t.Levande
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	a := &djur{ID: w.nyttDjurID(), Typ: lv.Djur, X: v.X, Y: v.Y, FranX: v.X, FranY: v.Y, Steg: takt, Hem: [2]int{v.X, v.Y}}
	key, vars := "logg_slappte", []string{"sak", t.Namn}
	switch lv.Slapp {
	case "hem":
		if q, ok := w.narmasteUppgang(v); ok {
			a.Mot, a.Till = &q, takt+d.takter(30)
			key = "logg_flyger_hem"
			vars = append(vars, "hall", d.Text(nyckel("mot_", vaderstreck(q[0]-v.X, q[1]-v.Y))))
		} else {
			key = "logg_flyger_vilse"
		}
	case "bete":
		w.Beten = append(w.Beten, &bete{v.X, v.Y, 8, takt + d.takter(20)})
	}
	w.Djur = append(w.Djur, a)
	l.loggaTill(nr, loggrad{Key: key, Vars: vars})
	return true
}

// nyttDjurID ger ett nummer som inget djur har.
func (w *vandring) nyttDjurID() int {
	id := 0
	for _, a := range w.Djur {
		id = max(id, a.ID)
	}
	return id + 1
}

// narmasteUppgang ger den närmaste vägen upp på vandrarens nivå, inom tre
// chunks, också en hen inte har sett.
func (w *vandring) narmasteUppgang(v *vandrare) ([2]int, bool) {
	dj := w.djup
	n := dj.n
	niva := dj.nivaFor(v.Y)
	bast, bastAvst := [2]int{}, -1
	for q := range dj.uppgangarNara(golvdiv(v.X, n), golvdiv(v.Y, n), 3) {
		if dj.nivaFor(q[1]) != niva {
			continue
		}
		if a := avstand(q, [2]int{v.X, v.Y}); bastAvst < 0 || a < bastAvst || a == bastAvst && jamforRuta(q, bast) < 0 {
			bast, bastAvst = q, a
		}
	}
	return bast, bastAvst >= 0
}

// ---- D. Att blanda ----

// tolkaBlanda läser önskemålet b:id,id.
func tolkaBlanda(o string) (int, int, bool) {
	s, ok := strings.CutPrefix(o, "b:")
	if !ok {
		return 0, 0, false
	}
	a, b, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, false
	}
	x, err1 := strconv.Atoi(a)
	y, err2 := strconv.Atoi(b)
	return x, y, err1 == nil && err2 == nil && x > 0 && y > 0 && x != y
}

// blanda blandar två föremål i säcken, om de är ett recept.
func (l *lobby) blanda(p *grund.Plats, v *vandrare, a, b int, takt int) {
	d := l.data
	i, j := v.hittaForemal(a), v.hittaForemal(b)
	if i < 0 || j < 0 {
		return
	}
	fa, fb := v.Ryggsack[i], v.Ryggsack[j]
	for _, r := range d.Foremal.Blanda {
		if !(r.Av == [2]string{fa.Typ, fb.Typ} || r.Av == [2]string{fb.Typ, fa.Typ}) {
			continue
		}
		t := d.foremalstyp(r.Blir)
		if t == nil {
			return
		}
		ny := l.vand.nyttForemal(t.ID)
		ny.X, ny.Y = fb.X, fb.Y
		v.Ryggsack = slices.DeleteFunc(v.Ryggsack, func(f foremal) bool { return f.ID == a || f.ID == b })
		v.Ryggsack = append(v.Ryggsack, ny)
		ta, tb := d.foremalstyp(fa.Typ), d.foremalstyp(fb.Typ)
		l.loggaTill(p.Nr, loggrad{Key: "logg_blandade", Vars: []string{"a", ta.Namn, "b", tb.Namn, "sak", t.Namn}})
		v.later("blanda", 0, 0)
		l.laggKort(v, spelkort{Slag: "foremal", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Namn, Text: t.Kort, Rader: d.foremalsRader(t)})
		return
	}
	l.svara(p, v, takt, "logg_blandas_inte")
}

// ---- E. Att använda på djupet ----

// bruka tar hand om pa:id för föremålen som inte tas på eller dricks: det
// som läggs ut, djuren som släpps och det som kastas. Svarar sant när det
// var ett sådant föremål.
func (l *lobby) bruka(k *grund.Kvall, p *grund.Plats, v *vandrare, id int) bool {
	d := l.data
	takt := k.Takt()
	i := v.hittaForemal(id)
	if i < 0 {
		return false
	}
	t := d.foremalstyp(v.Ryggsack[i].Typ)
	switch {
	case t == nil || t.Dryck != nil:
		return false
	case t.Ut != nil:
		l.laggUt(p, v, i, t, takt)
	case t.Levande != nil:
		l.slappLevande(k, p.Nr, v, id)
	case t.Kast != nil:
		l.svara(p, v, takt, "logg_kasta_hur")
	case t.Plats == "" && t.Bruk != "":
		// Det som gör sitt i säcken, som kanariefågeln, säger vad det gör.
		if !p.AIStyr() {
			l.loggaTill(p.Nr, loggrad{Key: "logg_gor_i_sacken", Vars: []string{"namn", storForsta(t.Namn), "bruk", t.Bruk}})
		}
	case t.Plats == "":
		l.svara(p, v, takt, "logg_inget_att_gora")
	default:
		return false
	}
	return true
}

// brukaPaDjupet gör det F kan göra med ett föremål där vandraren står:
// tänder en släckt väggfackla med oljan, eller håller upp spegeln.
func (l *lobby) brukaPaDjupet(nr int, v *vandrare, takt int) bool {
	return l.oljaVaggfacklan(nr, v, takt) || l.spegeln(nr, v, takt)
}

// oljaVaggfacklan tänder den släckta väggfacklan vandraren står framför
// med en flaska fackelolja ur säcken.
func (l *lobby) oljaVaggfacklan(nr int, v *vandrare, takt int) bool {
	w, d := l.vand, l.data
	i := slices.IndexFunc(v.Ryggsack, func(f foremal) bool {
		t := d.foremalstyp(f.Typ)
		return t != nil && t.PaDjupet == "olja"
	})
	if i < 0 {
		return false
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Facklor {
				p := [2]int{bx*n + f[0], by*n + f[1]}
				if facklansRuta(p[0], p[1], f[2]) != [2]int{v.X, v.Y} || !slices.Contains(w.Slocknade, p) {
					continue
				}
				t := d.foremalstyp(v.Ryggsack[i].Typ)
				v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
				l.tandIgen(p, takt)
				v.Steg = takt
				v.later("tand", 0, 0)
				l.loggaTill(nr, loggrad{Key: "logg_tande_vaggfacklan", Vars: []string{"sak", t.Namn}})
				return true
			}
		}
	}
	return false
}

// spegeln håller upp spegeln: det som fruktar den och syns flyr, och
// annars visar den vad som finns runt hörnet framför vandraren. Den
// spricker efter ganger gånger.
func (l *lobby) spegeln(nr int, v *vandrare, takt int) bool {
	w, d := l.vand, l.data
	var f *foremal
	var t *Foremalstyp
	for i := range v.Ryggsack {
		if ft := d.foremalstyp(v.Ryggsack[i].Typ); ft != nil && ft.PaDjupet == "spegel" {
			f, t = &v.Ryggsack[i], ft
			break
		}
	}
	if f == nil {
		return false
	}
	radda := 0
	for _, e := range w.Varelser {
		et := d.varelsetyp(e.Typ)
		if e.Liv > 0 && et != nil && slices.Contains(et.Fruktar, "spegel") && v.ser(e.X, e.Y) && avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) <= 6 {
			e.Radd = takt + d.takter(8)
			e.Jagar, e.Mal = -1, nil
			radda++
		}
	}
	key := "logg_spegeln_skrammer"
	if radda == 0 {
		dx, dy := v.X-v.FranX, v.Y-v.FranY
		if dx == 0 && dy == 0 {
			dy = -1
		}
		q := [2]int{v.X, v.Y}
		steg := 0
		for range 3 {
			nx := [2]int{q[0] + dx, q[1] + dy}
			if !w.djup.Gangbar(nx[0], nx[1]) {
				break
			}
			q, steg = nx, steg+1
		}
		if steg == 0 {
			return false
		}
		chunkar := map[[2]int]bool{}
		n := w.djup.n
		w.djup.synfalt(q[0], q[1], 6, func(x, y int) {
			v.markera(n, x, y)
			chunkar[[2]int{golvdiv(x, n), golvdiv(y, n)}] = true
		})
		for c := range chunkar {
			l.skickaChunkIgen([2]int{c[0] * n, c[1] * n})
		}
		key = "logg_spegeln_visar"
	}
	v.Steg = takt
	f.Anv++
	l.loggaTill(nr, loggrad{Key: key, Vars: []string{"sak", t.Namn}})
	if t.Ganger > 0 && f.Anv >= t.Ganger {
		id := f.ID
		v.Ryggsack = slices.DeleteFunc(v.Ryggsack, func(g foremal) bool { return g.ID == id })
		l.loggaTill(nr, loggrad{Key: "logg_spegeln_sprack", Vars: []string{"sak", t.Namn}})
	}
	return true
}

// taRepet tar ett rep ur säcken, för en klättring ner i klyftan. Svarar
// med repets namn, eller "".
func (l *lobby) taRepet(v *vandrare) string {
	for i, f := range v.Ryggsack {
		if t := l.data.foremalstyp(f.Typ); t != nil && t.PaDjupet == "rep" {
			v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
			return t.Namn
		}
	}
	return ""
}

// harRepet är sant när vandraren har ett rep i säcken.
func (l *lobby) harRepet(v *vandrare) bool {
	return slices.ContainsFunc(v.Ryggsack, func(f foremal) bool {
		t := l.data.foremalstyp(f.Typ)
		return t != nil && t.PaDjupet == "rep"
	})
}

// ---- Det sidan ritar ----

// brukvy är något utlagt, en eld eller ett bete som sidan ritar.
type brukvy struct {
	Sort string `json:"sort"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Hall string `json:"hall,omitempty"`
}

// brukNara ger det utlagda, elden och betena som vandraren har sett rutan
// för, inom två chunks.
func (l *lobby) brukNara(jag *vandrare) []brukvy {
	w := l.vand
	n := w.djup.n
	nara := func(x, y int) bool {
		return avstand([2]int{x, y}, [2]int{jag.X, jag.Y}) <= 2*n && jag.harSett(n, x, y)
	}
	var ut []brukvy
	for _, u := range w.Utlagda {
		if nara(u.X, u.Y) {
			ut = append(ut, brukvy{u.Verkan, u.X, u.Y, u.Hall})
		}
	}
	for _, e := range w.Eldar {
		if nara(e.X, e.Y) {
			ut = append(ut, brukvy{"eld", e.X, e.Y, ""})
		}
	}
	for _, b := range w.Beten {
		if nara(b.X, b.Y) {
			ut = append(ut, brukvy{"bete", b.X, b.Y, ""})
		}
	}
	return ut
}

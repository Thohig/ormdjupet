package main

// Djupet lever (docs/djupet-lever.md, del A): vandraren hör djupet genom
// väggarna, varelserna har något för sig medan de inte jagar, natten
// släcker väggfacklorna och väcker fler, och något stort sover i hjärtat
// längst ner. Djuren står i djuren.go och främlingarna i framlingar.go.
//
// Allt sker nära vandraren, i de chunks där varelserna redan är vakna, och
// allt kommer från fröet och taktslumpen.

import "slices"

// lagVarelse lägger till en vaken varelse av typen t på p, med en syssla
// ur typens vikter. Sysslan har en egen slump för rutan, så att samma frö
// ger samma syssla.
func (w *vandring) lagVarelse(d *Data, t *Varelsetyp, p [2]int) *varelse {
	w.nastaID++
	e := &varelse{
		ID: w.nastaID, Typ: t.ID, X: p[0], Y: p[1], FranX: p[0], FranY: p[1],
		Liv: t.Liv, Hem: p, Jagar: -1, Steg: -1000, Slag: -1000,
	}
	e.Syssla = lottaSyssla(t, w.djup.slump(delSyssla, int64(p[0]), int64(p[1])))
	w.Varelser = append(w.Varelser, e)
	return e
}

// lottaSyssla lottar en syssla med typens vikter. Att vandra är som förut,
// "" i varelsen; det som sover i hjärtat sover alltid.
func lottaSyssla(t *Varelsetyp, r interface{ Float64() float64 }) string {
	if t.Hjartat {
		return "sover"
	}
	summa := 0.0
	for _, v := range t.Sysslor {
		summa += max(0, v)
	}
	if summa <= 0 {
		return ""
	}
	x := r.Float64() * summa
	for _, n := range sysslorna {
		if x -= max(0, t.Sysslor[n]); x < 0 {
			if n == "vandrar" {
				return ""
			}
			return n
		}
	}
	return ""
}

// hjartatsTyp ger varelsen som sover i hjärtat, eller nil.
func (d *Data) hjartatsTyp() *Varelsetyp {
	for i := range d.Varelser.Typer {
		if d.Varelser.Typer[i].Hjartat {
			return &d.Varelser.Typer[i]
		}
	}
	return nil
}

// vaknaHjartat lägger det som sover bredvid kistan i hjärtat, när chunken
// med hjärtat vaknar (A5).
func (w *vandring) vaknaHjartat(d *Data, cx, cy int) {
	dj := w.djup
	t := d.hjartatsTyp()
	if t == nil || dj.platser == nil {
		return
	}
	b := dj.platser.bottenTyp()
	c := dj.Chunk(cx, cy)
	if b == nil || c.Plats == nil || c.Plats.ID != b.ID {
		return
	}
	n := dj.n
	for _, k := range c.Kistor {
		p := [2]int{cx*n + k[0], cy*n + k[1]}
		if !dj.iBotten(p) {
			continue
		}
		// Det ligger hoprullat en bit från kistan, så att den som öppnar
		// den inte står inom räckhåll (docs/hjartstenen.md, steg 1).
		if q, ok := w.friRutaFran(p, t.SoverAvstand, t.SoverAvstand+4); ok {
			w.lagVarelse(d, t, q)
		} else if q, ok := w.friRutaNara(p, 4, false); ok {
			w.lagVarelse(d, t, q)
		}
		return
	}
}

// friRutaFran ger en fri golvruta minst fran och högst till rutor från p,
// den närmaste först, som man kan gå till från p.
func (w *vandring) friRutaFran(p [2]int, fran, till int) ([2]int, bool) {
	for r := max(1, fran); r <= till; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				q := [2]int{p[0] + dx, p[1] + dy}
				if w.djup.Gangbar(q[0], q[1]) && w.varelseVid(q[0], q[1]) == nil && !w.upptagen(-1, q[0], q[1]) &&
					w.framlingVid(q) == nil && !w.djup.iIngangsrum(q[0], q[1]) && w.djup.fritt(p, q) {
					return q, true
				}
			}
		}
	}
	return p, false
}

// friRutaNara ger den golvruta närmast p, inom radien, där ingen varelse
// eller vandrare står, utom p själv. Med iRum får den ligga i ett
// ingångsrum.
func (w *vandring) friRutaNara(p [2]int, radie int, iRum bool) ([2]int, bool) {
	dj := w.djup
	for r := 1; r <= radie; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				q := [2]int{p[0] + dx, p[1] + dy}
				if !dj.Gangbar(q[0], q[1]) || w.varelseVid(q[0], q[1]) != nil || w.upptagen(-1, q[0], q[1]) ||
					w.framlingVid(q) != nil || !iRum && dj.iIngangsrum(q[0], q[1]) {
					continue
				}
				return q, true
			}
		}
	}
	return p, false
}

// vaknaSent lägger kanske en varelse till i en chunk som vaknar efter
// halva natten (A4): djupet är vaknare nu.
func (w *vandring) vaknaSent(d *Data, cx, cy, takt int) {
	n, dj := w.Natt, w.djup
	if n == nil || d.Natten.SenaVarelser <= 0 || n.del(takt) < d.Natten.SenaFran || dj.arIngang(cx, cy) || dj.Avstand(cx, cy) == 0 {
		return
	}
	r := dj.slump(delSenVarelse, int64(cx), int64(cy))
	if r.Float64() >= d.Natten.SenaVarelser {
		return
	}
	t := d.varelsetyp(lottaTyp(d.Varelser.Typer, dj.Avstand(cx, cy), r, nil))
	if t == nil || t.Hjartat {
		return
	}
	for range 30 {
		x, y := cx*dj.n+1+r.IntN(dj.n-2), cy*dj.n+1+r.IntN(dj.n-2)
		if dj.Ruta(x, y) == rutaGolv && !dj.iIngangsrum(x, y) && w.varelseVid(x, y) == nil && w.framlingVid([2]int{x, y}) == nil {
			w.lagVarelse(d, t, [2]int{x, y})
			return
		}
	}
}

// foljHjartat låter det som sover i hjärtat, när det har vaknat, jaga den
// som är nere var hen än är, och komma upp efter henom till en annan nivå
// en stund senare (A5). Svarar sant när varelsen inte ska göra något mer i
// takten.
func (w *vandring) foljHjartat(e *varelse, t *Varelsetyp, takt int, d *Data) bool {
	if e.Syssla == "sover" {
		return false
	}
	// Medan det reser sig rör det sig inte, men andas allt tätare.
	if takt < e.Fast {
		if (e.Fast-takt)%max(1, d.takter(1.5)) == 0 {
			for _, v := range w.vandrare() {
				if !v.Uppe && !v.Dod {
					v.later(t.Late, e.X-v.X, e.Y-v.Y)
				}
			}
		}
		return true
	}
	nr, v := -1, (*vandrare)(nil)
	for n, o := range w.vandrare() {
		if !o.Uppe && !o.Dod {
			nr, v = n, o
			break
		}
	}
	if v == nil {
		return true
	}
	dj := w.djup
	if dj.nivaFor(e.Y) != dj.nivaFor(v.Y) {
		if e.FoljerTill == nil || dj.nivaFor(e.FoljerTill[1]) != dj.nivaFor(v.Y) {
			e.FoljerTill = &[2]int{v.X, v.Y}
			e.Foljer = takt + d.takter(d.Varelser.FoljerSek)
		}
		if takt < e.Foljer {
			return true
		}
		p, ok := w.friRutaNara(*e.FoljerTill, 6, true)
		if !ok {
			return true
		}
		e.X, e.Y, e.FranX, e.FranY = p[0], p[1], p[0], p[1]
		e.Steg = takt
		e.Foljer, e.FoljerTill = 0, nil
		e.Sedd = nil // den som ser det igen får veta det
		w.kom = append(w.kom, e)
	}
	// Det hör vandraren var hen än är på nivån, och kopplet följer med.
	e.Jagar = nr
	e.Mal = &[2]int{v.X, v.Y}
	e.Hem = [2]int{e.X, e.Y}
	if !w.nara(e) {
		w.stegaVarelse(e, t, takt, d)
		return true
	}
	return false
}

// hjartatVaknar väcker det som sover i hjärtat, när djupet vaknar. Det
// reser sig under vaknar_sekunder innan det rör sig (docs/hjartstenen.md,
// steg 1).
func (l *lobby) hjartatVaknar(takt int) {
	for _, e := range l.vand.Varelser {
		if t := l.data.varelsetyp(e.Typ); t != nil && t.Hjartat && e.Liv > 0 && e.Syssla == "sover" {
			e.Syssla = ""
			e.Fast = max(e.Fast, takt+l.data.takter(t.VaknarSek))
			e.Reser = e.Fast
			l.logga("logg_hjartat_vaknar")
		}
	}
}

// horSovaren ger var det som sover i hjärtat är, när det är vaket och
// vandraren hör det på samma nivå (docs/hjartstenen.md, steg 2).
func (l *lobby) horSovaren(v *vandrare) *[2]int {
	if !l.vand.Vaknat {
		return nil
	}
	dj := l.vand.djup
	for _, e := range l.vand.Varelser {
		t := l.data.varelsetyp(e.Typ)
		if t == nil || !t.Hjartat || e.Liv <= 0 || e.Syssla == "sover" || dj.nivaFor(e.Y) != dj.nivaFor(v.Y) {
			continue
		}
		if t.HorsRutor > 0 && avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) > t.HorsRutor {
			continue
		}
		return &[2]int{e.X, e.Y}
	}
	return nil
}

// barHjartstenen är sant när vandraren bär föremålet ur kistan i hjärtat.
func (l *lobby) barHjartstenen(v *vandrare) bool {
	b := l.data.Platser.botten()
	return b != nil && b.KistForemal != "" &&
		slices.ContainsFunc(slices.Concat(v.Pa, v.Ryggsack), func(f foremal) bool { return f.Typ == b.KistForemal })
}

// rasaTrappan låter vandraren med spaden få trappan ner hen står på att
// rasa, när det som sover är vaket på en nivå längre ner, så att det måste
// ta en annan väg och kommer upp senare (docs/hjartstenen.md, steg 2).
func (l *lobby) rasaTrappan(nr int, v *vandrare, takt int) bool {
	d, w := l.data, l.vand
	dj := w.djup
	sovaren := l.kanRasa(v)
	if sovaren == nil {
		return false
	}
	sek := d.varde(v, "grava", 0)
	p := [2]int{v.X, v.Y}
	w.Rasade = append(w.Rasade, p)
	dj.rasa(p)
	l.skickaChunkIgen(p)
	// Det tar en annan trappa: den närmaste andra trappan ner på nivån,
	// och kommer upp en stund senare än annars.
	annan := dj.annanTrappa(p)
	if sovaren.FoljerTill != nil && dj.nivaFor(sovaren.FoljerTill[1]) == dj.nivaFor(v.Y) {
		sovaren.Foljer += d.takter(d.Varelser.FoljerSek)
	} else {
		sovaren.Foljer = takt + 2*d.takter(d.Varelser.FoljerSek)
	}
	sovaren.FoljerTill = &annan
	v.later("grava", 0, 0)
	v.Hall, v.Mal, v.Minst = "", nil, ""
	v.FastTill = max(v.FastTill, takt+d.takter(sek/2))
	l.loggaTill(nr, loggrad{Key: "logg_rasar_trappan"})
	return true
}

// annanTrappa ger den trappa ner på samma nivå som p som ligger närmast,
// utom den på p, eller p när det inte finns någon annan.
func (dj *Djup) annanTrappa(p [2]int) [2]int {
	bast, bastAvst := p, -1
	for c := range dj.nerPaNiva(dj.nivaFor(p[1])) {
		q := dj.mitten(c[0], c[1])
		if q == p || dj.Ruta(q[0], q[1]) != rutaNer {
			continue
		}
		if a := avstand(p, q); bastAvst < 0 || a < bastAvst {
			bast, bastAvst = q, a
		}
	}
	return bast
}

// kanRasa ger det som sover i hjärtat när vandraren kan få trappan ner
// hen står på att rasa: med spaden, och när det är vaket längre ner.
func (l *lobby) kanRasa(v *vandrare) *varelse {
	d, w := l.data, l.vand
	if v.Uppe || v.Dod || !w.Vaknat || d.varde(v, "grava", 0) <= 0 || !w.paNer(v) {
		return nil
	}
	dj := w.djup
	for _, e := range w.Varelser {
		if t := d.varelsetyp(e.Typ); t != nil && t.Hjartat && e.Liv > 0 && e.Syssla != "sover" && dj.nivaFor(e.Y) > dj.nivaFor(v.Y) {
			return e
		}
	}
	return nil
}

// loggaReste säger till när det som sover i hjärtat har rest sig och
// börjar gå.
func (l *lobby) loggaReste(takt int) {
	for _, e := range l.vand.Varelser {
		if e.Reser == 0 || takt < e.Reser || e.Liv <= 0 {
			continue
		}
		e.Reser = 0
		for _, v := range l.vand.vandrare() {
			if !v.Uppe && !v.Dod {
				v.later("skrik", e.X-v.X, e.Y-v.Y)
			}
		}
		l.logga("logg_hjartat_reser")
	}
}

// loggaKom säger till när det som sover i hjärtat har kommit upp efter
// vandraren.
func (l *lobby) loggaKom() {
	for _, e := range l.vand.kom {
		for nr, v := range l.vand.vandrare() {
			if v.Uppe || v.Dod {
				continue
			}
			// Journalen säger hur långt efter det är (docs/hjartstenen.md).
			nyckel := "logg_hjartat_foljer"
			if avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) > l.data.Varelser.FoljerNara {
				nyckel = "logg_hjartat_foljer_langt"
			}
			l.loggaTill(nr, loggrad{Key: nyckel})
			l.kortVarelse(v, e, "varelsen", false, l.data.Text("kort_hjartat_foljer_text"))
		}
	}
	l.vand.kom = nil
}

// skarmhall ger hållet till (dx, dy) som det ser ut på skärmen. Kameran
// tittar från sydost: öster och norr är åt höger, och norr och väster
// längre in (ljuden.ts).
func skarmhall(dx, dy int) string {
	sx, sd := dx-dy, dx+dy
	if abs(sx) >= abs(sd) {
		if sx > 0 {
			return "hoger"
		}
		return "vanster"
	}
	if sd < 0 {
		return "fram"
	}
	return "bak"
}

// horDjupet låter vandraren höra det som rör sig nära, genom väggarna
// (A1): en varelse som går, äter eller andas, och främlingarna. Den som
// står still hör längre.
func (l *lobby) horDjupet(takt int) {
	d := l.data
	dv := &d.Varelser
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		stilla := takt-v.Steg >= d.takter(dv.StillaSek)
		rackvidd := func(f float64) float64 {
			if stilla {
				return dv.HorsStilla * f
			}
			return dv.Hors * f
		}
		jag := [2]int{v.X, v.Y}
		for _, e := range l.vand.Varelser {
			if e.Liv <= 0 || v.ser(e.X, e.Y) || takt-e.Lat < d.takter(dv.LateSek) {
				continue
			}
			t := d.varelsetyp(e.Typ)
			if t == nil {
				continue
			}
			sort := ""
			switch {
			case t.Hjartat && e.Syssla == "sover":
				sort = "andas"
			case e.Syssla == "ater":
				sort = "gnag"
			case e.Steg == takt:
				sort = t.Late
			}
			if sort == "" {
				continue
			}
			f := 1.0
			if s, ok := dv.Sysslor[e.Syssla]; ok {
				f = s.Hors
			}
			r := rackvidd(f)
			if t.HorsRutor > 0 {
				r = float64(t.HorsRutor)
			}
			a := avstand(jag, [2]int{e.X, e.Y})
			if float64(a) > r {
				continue
			}
			e.Lat = takt
			l.hor(nr, v, ljudvy{sort, takt, 0, e.X - v.X, e.Y - v.Y}, a, r, loggrad{Varelse: e.Typ, Text: "hors", Nr: e.ID})
		}
		l.horFramlingar(nr, v, takt, rackvidd(d.Framlingarna.Hors/max(1, dv.Hors)))
	}
}

// hor lägger ljudet hos vandraren, svagare ju längre bort det är, och en
// rad i journalen om det var en stund sedan den förra.
func (l *lobby) hor(nr int, v *vandrare, lj ljudvy, a int, r float64, rad loggrad) {
	lj.Styrka = max(0.15, 1-float64(a)/(r+1))
	v.hora(lj)
	if v.HorsTakt > 0 && lj.Takt-v.HorsTakt < l.data.takter(l.data.Varelser.HorsRadSek) {
		return
	}
	v.HorsTakt = lj.Takt
	hall := "hors_" + skarmhall(lj.DX, lj.DY)
	rad.Vars = []string{"hall", l.data.Text(hall)}
	l.loggaTill(nr, rad)
}

// ljusFor är en fackla som lyser, och rutan framför den.
type ljusFor struct {
	vagg    [2]int
	ruta    [2]int
	uppsatt *uppsatt
}

// ljusNara ger facklorna som lyser inom radien från p, utom i
// ingångsrummen: väggfacklorna och de uppsatta.
func (w *vandring) ljusNara(p [2]int, radie, takt int) []ljusFor {
	dj := w.djup
	n := dj.n
	var ut []ljusFor
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Facklor {
				q := [2]int{bx*n + f[0], by*n + f[1]}
				r := facklansRuta(q[0], q[1], f[2])
				if !dj.borta[q] && avstand(r, p) <= radie && dj.Gangbar(r[0], r[1]) && !dj.iIngangsrum(r[0], r[1]) {
					ut = append(ut, ljusFor{q, r, nil})
				}
			}
		}
	}
	for _, u := range w.Uppsatta {
		q := [2]int{u.X, u.Y}
		r := facklansRuta(u.X, u.Y, u.Hall)
		if dj.uppsatta[q] && u.Slocknar > takt && avstand(r, p) <= radie && !dj.iIngangsrum(r[0], r[1]) {
			ut = append(ut, ljusFor{q, r, u})
		}
	}
	return ut
}

// slackarna låter varelserna som släcker gå till ljuset nära där de vaknade
// och släcka en fackla (A2). Den som ser det, eller är nära, får veta det.
func (l *lobby) slackarna(takt int) {
	w, d := l.vand, l.data
	for _, e := range w.Varelser {
		if e.Liv <= 0 || e.Syssla != "slacker" || e.Jagar >= 0 || !w.nara(e) {
			continue
		}
		p := [2]int{e.X, e.Y}
		ljus := w.ljusNara(e.Hem, d.Varelser.SlackerRadie+2, takt)
		slackt := false
		for _, f := range ljus {
			if f.ruta != p {
				continue
			}
			if f.uppsatt != nil {
				f.uppsatt.Slocknar = takt
			} else {
				w.slockna(f.vagg)
			}
			slackt = true
			for nr, v := range w.vandrare() {
				if !v.Uppe && !v.Dod && (v.ser(f.ruta[0], f.ruta[1]) || float64(avstand([2]int{v.X, v.Y}, p)) <= d.Varelser.Hors) {
					l.loggaTill(nr, loggrad{Key: "logg_slacker"})
				}
			}
			break
		}
		if slackt {
			e.Syssla, e.Slackte, e.Mal = "", true, nil
			continue
		}
		if e.Mal == nil {
			bast, bastAvst := [2]int{}, -1
			for _, f := range ljus {
				if a := avstand(f.ruta, p); avstand(f.ruta, e.Hem) <= d.Varelser.SlackerRadie && (bastAvst < 0 || a < bastAvst) {
					bast, bastAvst = f.ruta, a
				}
			}
			if bastAvst >= 0 {
				e.Mal = &bast
			}
		}
	}
}

// slocknaVaggfacklor släcker väggfacklorna nära vandraren, en efter en,
// efter facklor_slocknar av natten (A4). Var och en slocknar vid sin egen
// tid ur fröet, och ingångsrummen behåller sitt ljus.
func (l *lobby) slocknaVaggfacklor(takt int) {
	w := l.vand
	fran := l.data.Natten.FacklorSlocknar
	if w.Natt == nil || fran <= 0 || takt%10 != 0 || w.Natt.del(takt) < fran {
		return
	}
	del := w.Natt.del(takt)
	dj := w.djup
	n := dj.n
	for nr, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
		for by := cy - 1; by <= cy+1; by++ {
			for bx := cx - 1; bx <= cx+1; bx++ {
				if dj.arIngang(bx, by) {
					continue
				}
				for _, f := range dj.Chunk(bx, by).Facklor {
					p := [2]int{bx*n + f[0], by*n + f[1]}
					if dj.borta[p] || w.aterTand(p, takt) {
						continue
					}
					if del < fran+(1-fran)*dj.slump(delSlocknar, int64(p[0]), int64(p[1])).Float64() {
						continue
					}
					w.slockna(p)
					if !w.Natt.Slocknat {
						w.Natt.Slocknat = true
						l.loggaTill(nr, loggrad{Key: "logg_facklor_slocknar"})
					}
				}
			}
		}
	}
}

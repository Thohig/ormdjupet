package main

// Striden (docs/varelserna.md): man anfaller genom att gå mot en varelse,
// och Magikern också på avstånd. Ett slag tar en stund att ta om. Varelsen
// som står bredvid den den jagar slår i sin egen takt. Träffchansen är
// bas + per_steg × (kraft − försvar), inom gränserna i data/strid.json.
// Den som inte har stridit på en stund får tillbaka ett liv i taget, och
// den som förlorar sitt sista liv dör: packningen blir liggande.

import (
	"slices"
	"strconv"
	"strings"

	"djupet/grund"
)

// hog är något som ligger på golvet och tas av den som går dit: guld från
// en varelse, eller en död vandrares packning.
type hog struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Guld    int `json:"guld"`
	Facklor int `json:"facklor"`
	// Dod är platsen plus ett för en död vandrares packning, annars 0, och
	// Lade platsen plus ett för facklor en vandrare har lagt (sparen.go).
	Dod  int `json:"dod,omitempty"`
	Lade int `json:"lade,omitempty"`
	// Foremal är föremålen i högen, och Kista sant för en öppnad kista med
	// föremålet kvar (foremal.go).
	Foremal []foremal `json:"foremal,omitempty"`
	Kista   bool      `json:"kista,omitempty"`
}

// traffar slår för en träff med kraft mot försvar. vem skiljer slagen i
// samma takt åt: vandrarens plats, eller varelsens id plus 1000.
func (d *Data) traffar(k *grund.Kvall, vem, kraft, forsvar int) bool {
	t := d.Strid.Traff
	chans := max(t.Min, min(t.Max, t.Bas+t.PerSteg*float64(kraft-forsvar)))
	return taktslump(k, slumpStrid, int64(vem)).Float64()*100 < chans
}

// slagKlart är sant när vandrarens slag går att ta om.
func (v *vandrare) slagKlart(takt int, d *Data) bool {
	return takt-v.Slag >= d.takter(d.klass(v.Klass).SlagSek)
}

// anfall slår mot varelsen, på nära håll eller på avstånd.
func (l *lobby) anfall(k *grund.Kvall, nr int, v *vandrare, e *varelse, narstrid bool) {
	d := l.data
	takt := k.Takt()
	if !v.slagKlart(takt, d) {
		return
	}
	c := d.klass(v.Klass)
	t := d.varelsetyp(e.Typ)
	v.Slag, v.Strid = takt, takt
	l.hor(k, "strid", e.X, e.Y, nr)
	kraft := c.Kraft + int(d.varde(v, "kraft", 0))
	if narstrid {
		kraft += int(d.varde(v, "narstrid", 0))
	}
	// Hugget i ryggen (docs/tjuven.md): ett slag mot en varelse som inte
	// jagar vandraren träffar alltid och tar ryggstot liv.
	skada := 1
	if r := int(d.varde(v, "ryggstot", 0)); r > 0 && e.Jagar != nr {
		skada = r
	} else if !d.traffar(k, nr, kraft, t.Forsvar) {
		return
	}
	e.Liv -= skada
	e.Traffad = takt
	// Den som slår väcker varelsen, om den inte redan jagade.
	if e.Jagar < 0 {
		e.Jagar = nr
	}
	if e.Liv <= 0 {
		l.vand.dor(e, takt, t, l.data)
		l.loggaTill(nr, loggrad{Varelse: e.Typ, Text: "dor", Nr: e.ID})
		var rader []kortrad
		if t.Guld > 0 {
			rader = append(rader, kortrad{l.data.Text("rad_tappade", "guld", strconv.Itoa(t.Guld)), "gold"})
		}
		l.kortVarelse(v, e, "striden", true, l.data.varelseText(e.Typ, "dor", e.ID), rader...)
	}
}

// dor lägger varelsens guld, och kanske ett föremål, på golvet.
func (w *vandring) dor(e *varelse, takt int, t *Varelsetyp, d *Data) {
	e.Dog = takt
	h := &hog{X: e.X, Y: e.Y, Guld: t.Guld}
	if typ := w.tappar(e, t, d); typ != "" {
		h.Foremal = []foremal{w.nyttForemal(typ)}
	}
	w.tappaLagan(e, h, d)
	if h.Guld > 0 || len(h.Foremal) > 0 {
		w.Hogar = append(w.Hogar, h)
	}
}

// avstandsAnfall är Magikerns anfall: en varelse som syns inom klassens
// avstånd, med fri sikt.
func (l *lobby) avstandsAnfall(k *grund.Kvall, nr int, v *vandrare, id int) bool {
	// Bara en klass som slår på avstånd kan nå längre med det den har på
	// sig (dockan.go).
	rackvidd := 0
	if l.data.klass(v.Klass).varde("avstand", 0) > 0 {
		rackvidd = int(l.data.varde(v, "avstand", 0))
	}
	e := l.vand.varelseMedID(id)
	if rackvidd <= 0 || e == nil || e.Liv <= 0 || !v.ser(e.X, e.Y) {
		return false
	}
	a := avstand([2]int{v.X, v.Y}, [2]int{e.X, e.Y})
	if a > rackvidd || !l.vand.djup.fritt([2]int{v.X, v.Y}, [2]int{e.X, e.Y}) {
		return false
	}
	l.anfall(k, nr, v, e, a <= 1)
	return true
}

func (w *vandring) varelseMedID(id int) *varelse {
	for _, e := range w.Varelser {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// tolkaAnfall läser önskemålet a:ID.
func tolkaAnfall(o string) (int, bool) {
	s, ok := strings.CutPrefix(o, "a:")
	if !ok {
		return 0, false
	}
	id, err := strconv.Atoi(s)
	return id, err == nil && id > 0
}

// varelsenSlar låter varelsen slå den den jagar, om den står bredvid och
// slaget är klart.
func (l *lobby) varelsenSlar(k *grund.Kvall, e *varelse, t *Varelsetyp) {
	d := l.data
	takt := k.Takt()
	if e.Jagar < 0 || takt-e.Slag < d.takter(t.SlagSek) || l.vand.lugnVid([2]int{e.X, e.Y}, takt, d) {
		return
	}
	v := l.vand.V[e.Jagar]
	if v == nil || v.Uppe || v.Dod || avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) != 1 {
		return
	}
	e.Slag = takt
	v.Strid = takt
	l.hor(k, "strid", v.X, v.Y, e.Jagar)
	kraft := t.Kraft
	// I ett sken, eller nära den andra med tänd fackla, är det inte mörkt
	// (nara.go).
	if v.Fackla <= 0 && !l.vand.djup.iSken(v.X, v.Y) && !l.vand.ljusBredvid(v, d) {
		kraft += d.Strid.MorkerKraft
	}
	if !d.traffar(k, 1000+e.ID, kraft, d.klass(v.Klass).Forsvar+int(d.varde(v, "forsvar", 0))) {
		return
	}
	v.Liv -= t.Skada
	v.Traffad = takt
	if v.Liv > 0 {
		l.kortVarelse(v, e, "striden", false, "", l.radLiv(v, t.Skada))
	}
	if v.Liv <= 0 {
		l.vandrarenDor(k, e.Jagar, v, "v:"+e.Typ)
	} else if v.Liv == 1 {
		l.hor(k, "skrik", v.X, v.Y, e.Jagar)
	}
}

// vandrarenDor gör vandraren död: hen faller, och packningen blir liggande.
func (l *lobby) vandrarenDor(k *grund.Kvall, nr int, v *vandrare, orsak string) {
	// Hållet hen var på väg åt, eller bort från ingången, till viskningen.
	v.DogAv = orsak
	dx, dy := v.X-v.FranX, v.Y-v.FranY
	if dx == 0 && dy == 0 {
		dx, dy = v.X-v.Ingang[0], v.Y-v.Ingang[1]
	}
	v.DogHall = vaderstreck(dx, dy)
	v.Liv, v.Dod = 0, true
	v.Kropp = &[2]int{v.X, v.Y}
	v.Hall, v.Mal, v.vag = "", nil, nil
	v.FranX, v.FranY = v.X, v.Y
	v.DogTakt = k.Takt()
	l.hor(k, "dor", v.X, v.Y, nr)
	if v.Slackt > 0 {
		v.Facklor, v.Slackt = v.Facklor+1, 0
	}
	if v.Guld > 0 || v.Facklor > 0 || len(v.Ryggsack) > 0 || len(v.Pa) > 0 {
		h := &hog{X: v.X, Y: v.Y, Guld: v.Guld, Facklor: v.Facklor, Dod: nr + 1}
		for _, f := range slices.Concat(v.Ryggsack, v.Pa) {
			f.X, f.Y = 0, 0
			h.Foremal = append(h.Foremal, f)
		}
		l.vand.Hogar = append(l.vand.Hogar, h)
	}
	v.Guld, v.Facklor, v.Ryggsack, v.Pa = 0, 0, nil, nil
	for _, e := range l.vand.Varelser {
		if e.Jagar == nr {
			e.Jagar, e.Mal = -1, nil
		}
	}
	if p := k.Plats(nr); p != nil {
		l.logga("logg_dog", "namn", p.Namn)
	}
	l.kortUr(v, "doden", kortrad{l.data.Text("rad_doden"), "dim"})
	l.lagan(k, nr, v)
}

// vila ger tillbaka ett liv till den som inte har stridit på en stund,
// fortare för två som står nära varandra.
func (v *vandrare) vila(takt int, d *Data, tillsammans bool) {
	sek := d.Strid.VilaSek * d.varde(v, "vila", 1)
	if tillsammans {
		sek *= d.Sparen.VilaTillsammans
	}
	// Mötets värme (nara.go).
	sek *= 1 - (1-d.Sparen.VarmeVila)*v.varme
	if v.Liv < v.MaxLiv && takt-v.Strid >= d.takter(sek) {
		v.Liv++
		v.Strid = takt
	}
}

// plockaHog tar det som ligger där vandraren står.
func (l *lobby) plockaHog(nr int, v *vandrare) {
	for i, h := range l.vand.Hogar {
		if h.X != v.X || h.Y != v.Y {
			continue
		}
		tar := min(h.Facklor, l.data.Sikten.FacklorMax-v.Facklor)
		if h.Lade == nr+1 {
			tar = 0 // det man själv har lagt tar man med F
		}
		if h.Guld == 0 && tar == 0 {
			continue // föremålen tar man ur fönstret (foremal.go)
		}
		v.Guld += h.Guld
		v.Facklor += tar
		h.Facklor -= tar
		if h.Guld > 0 {
			l.loggaTill(nr, loggrad{Key: "logg_guld"})
		}
		// Kortet visar vad det blev (spelkort.go).
		var rader []kortrad
		if h.Guld > 0 {
			rader = append(rader, l.radGuld(v, h.Guld))
		}
		if tar > 0 {
			rader = append(rader, l.radFacklor(v))
		}
		switch {
		case h.Dod > 0 && len(rader) > 0:
			l.kortUr(v, "packningen", rader...)
		case h.Guld > 0:
			l.kortUr(v, "guld_golvet", rader...)
		case tar > 0:
			l.kortUr(v, "fackla_hittad", rader...)
		}
		h.Guld = 0
		if h.Facklor == 0 && len(h.Foremal) == 0 {
			l.vand.Hogar = append(l.vand.Hogar[:i], l.vand.Hogar[i+1:]...)
		}
		return
	}
}

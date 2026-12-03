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
func (l *lobby) anfall(k *grund.Kvall, nr int, v *vandrare, e *varelse) {
	d := l.data
	takt := k.Takt()
	if !v.slagKlart(takt, d) {
		return
	}
	c := d.klass(v.Klass)
	t := d.varelsetyp(e.Typ)
	v.Slag, v.Strid = takt, takt
	kraft := c.Kraft + int(d.varde(v, "kraft", 0))
	// Hugget i ryggen (docs/tjuven.md): ett slag mot en varelse som inte
	// jagar vandraren träffar alltid och tar ryggstot liv.
	skada := 1
	dx, dy := e.X-v.X, e.Y-v.Y
	if avstand([2]int{v.X, v.Y}, [2]int{e.X, e.Y}) > 1 {
		v.later("stav", 0, 0)
	} else {
		v.later("hugg", 0, 0)
	}
	if r := int(d.varde(v, "ryggstot", 0)); r > 0 && e.Jagar != nr {
		skada = r
		v.later("rygg", dx, dy)
	} else if !d.traffar(k, nr, kraft, t.Forsvar) {
		v.later("miss", dx, dy)
		return
	} else {
		v.later("traff", dx, dy)
	}
	// Slaget väcker varelsen, och den som sov eller åt är vaken nu
	// (bruket.go, lever.go).
	l.skada(nr, v, e, t, skada, takt)
}

// dor lägger varelsens guld, och kanske ett föremål, på golvet.
func (w *vandring) dor(e *varelse, takt int, t *Varelsetyp, d *Data) {
	e.Dog = takt
	h := &hog{X: e.X, Y: e.Y, Guld: t.Guld}
	if typ := w.tappar(e, t, d); typ != "" {
		h.Foremal = []foremal{w.nyttForemal(typ)}
	}
	if h.Guld > 0 || len(h.Foremal) > 0 {
		w.Hogar = append(w.Hogar, h)
	}
}

// avstandsAnfall är anfallet på avstånd: en varelse som syns inom
// vandrarens räckvidd, med fri sikt. Räckvidden kommer från det hen har på
// sig, som trollstaven (docs/en-vandrare.md).
func (l *lobby) avstandsAnfall(k *grund.Kvall, nr int, v *vandrare, id int) bool {
	rackvidd := int(l.data.varde(v, "avstand", 0))
	e := l.vand.varelseMedID(id)
	if rackvidd <= 0 || e == nil || e.Liv <= 0 || !v.ser(e.X, e.Y) {
		return false
	}
	a := avstand([2]int{v.X, v.Y}, [2]int{e.X, e.Y})
	if a > rackvidd || !l.vand.djup.fritt([2]int{v.X, v.Y}, [2]int{e.X, e.Y}) {
		return false
	}
	l.anfall(k, nr, v, e)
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
	if e.Jagar < 0 || takt-e.Slag < d.takter(t.SlagSek) || takt < e.Fast || takt < e.Radd {
		return
	}
	v := l.vand.V[e.Jagar]
	if v == nil || v.Uppe || v.Dod || avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) != 1 {
		return
	}
	e.Slag = takt
	v.Strid = takt
	kraft := t.Kraft
	// I ett sken är det inte mörkt.
	if v.Fackla <= 0 && !l.vand.djup.iSken(v.X, v.Y) {
		kraft += d.Strid.MorkerKraft
	}
	if !d.traffar(k, 1000+e.ID, kraft, d.klass(v.Klass).Forsvar+int(d.varde(v, "forsvar", 0))) {
		v.later("parerad", e.X-v.X, e.Y-v.Y)
		return
	}
	// Iglen suger ur facklan i stället för livet.
	if t.Fackla > 0 && v.Fackla > 0 {
		tar := min(v.Fackla, d.takter(t.Fackla))
		v.Fackla -= tar
		v.Traffad = takt
		v.later("traffad", e.X-v.X, e.Y-v.Y)
		l.kortVarelse(v, e, "striden", false, "", kortrad{d.Text("rad_igel", "n", strconv.Itoa(tar/d.Takt.TakterISekunden)), "varn"})
		return
	}
	v.Liv -= t.Skada
	v.Traffad = takt
	v.later("traffad", e.X-v.X, e.Y-v.Y)
	l.kanarienSlagen(k, e.Jagar, v)
	if v.Liv > 0 {
		l.kortVarelse(v, e, "striden", false, "", l.radLiv(v, t.Skada))
	}
	if v.Liv <= 0 {
		l.vandrarenDor(k, e.Jagar, v, "v:"+e.Typ)
	}
}

// vandrarenDor gör vandraren död: hen faller, och packningen blir liggande.
func (l *lobby) vandrarenDor(k *grund.Kvall, nr int, v *vandrare, orsak string) {
	v.DogAv = orsak
	v.Liv, v.Dod = 0, true
	v.Hall, v.Mal, v.vag = "", nil, nil
	v.FranX, v.FranY = v.X, v.Y
	v.DogTakt = k.Takt()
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
}

// vila ger tillbaka ett liv till den som inte har stridit på en stund,
// med klassens och föremålens vila. I ett ingångsrum, vid en trappa, går
// det vila_ingang gånger fortare (docs/djupet-och-tyngden.md, steg 4).
func (v *vandrare) vila(takt int, d *Data, vidTrappan bool) {
	sek := d.Strid.VilaSek * d.varde(v, "vila", 1)
	if vidTrappan {
		sek /= d.Strid.VilaIngang
	}
	if v.Liv < v.MaxLiv && takt-v.Strid >= d.takter(sek) {
		v.Liv++
		v.Strid = takt
		v.later("vila", 0, 0)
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

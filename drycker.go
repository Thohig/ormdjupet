package main

// Dryckerna (docs/fler-foremal.md): en dryck ligger i ryggsäcken och
// dricks med samma önskemål som när man tar på något (pa:id). Den kan ge
// liv, låta facklan brinna längre, ta bort sporerna och verka en stund med
// värden, som det man har på sig. Svampbrygden lottar sin verkan ur
// taktslumpen, och skålen dricker två ur, bredvid varandra.

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"djupet/grund"
)

// Dryck är vad en dryck gör, ur data/foremal.json.
type Dryck struct {
	Liv       int                `json:"liv,omitempty"`
	FacklaSek float64            `json:"fackla_sekunder,omitempty"`
	Sek       float64            `json:"sekunder,omitempty"`
	Varden    map[string]float64 `json:"varden,omitempty"`
	// Sporer tar bort sporerna, och skyddar mot dem i Sek sekunder
	// (handelser.go).
	Sporer bool `json:"sporer,omitempty"`
	// Tillsammans är skålen: den dricks bara bredvid den andra, och båda
	// får verkan.
	Tillsammans bool   `json:"tillsammans,omitempty"`
	Text        string `json:"text"`
	// Slump är verkningarna att lotta bland, var och en med sitt id och
	// sin vikt.
	Slump []Dryck `json:"slump,omitempty"`
	ID    string  `json:"id,omitempty"`
	Vikt  float64 `json:"vikt,omitempty"`
}

// verkan är det en dryck gör en stund: värdena, till vilken takt, och om
// den skyddar mot sporerna.
type verkan struct {
	Varden    map[string]float64 `json:"varden,omitempty"`
	Till      int                `json:"till"`
	Sporskydd bool               `json:"sporskydd,omitempty"`
}

func (d *Data) kontrolleraDryck(k *grund.Kontroll, id string, dr *Dryck, kanda func(string, string, map[string]float64)) {
	const fil = "foremal.json"
	if dr.Text == "" {
		k.Fel(fil, "%s: drycken saknar text", id)
	}
	if dr.Liv < 0 || dr.Liv > 5 || dr.FacklaSek < 0 || dr.FacklaSek > 600 || dr.Sek < 0 || dr.Sek > 600 {
		k.Fel(fil, "%s: liv ska vara 0–5, fackla_sekunder och sekunder 0–600", id)
	}
	if len(dr.Varden) > 0 && dr.Sek <= 0 {
		k.Fel(fil, "%s: en dryck med värden behöver sekunder", id)
	}
	if dr.Tillsammans && len(dr.Slump) > 0 {
		k.Fel(fil, "%s: en skål kan inte lotta", id)
	}
	kanda(id, "dryck", dr.Varden)
	for i := range dr.Slump {
		s := &dr.Slump[i]
		if s.Vikt <= 0 || len(s.Slump) > 0 || s.Tillsammans {
			k.Fel(fil, "%s: varje verkan att lotta behöver en vikt över 0, och lottar inte själv", id)
		}
		d.kontrolleraDryck(k, id, s, kanda)
	}
}

// sporskydd är sant när vandraren har druckit något mot sporerna.
func (v *vandrare) sporskydd() bool {
	for _, e := range v.Verkan {
		if e.Sporskydd && e.Till > v.nu {
			return true
		}
	}
	return false
}

// lottaDryck väljer en av verkningarna efter vikterna.
func lottaDryck(r *rand.Rand, slump []Dryck) *Dryck {
	summa := 0.0
	for _, s := range slump {
		summa += s.Vikt
	}
	x := r.Float64() * summa
	for i := range slump {
		if x -= slump[i].Vikt; x < 0 {
			return &slump[i]
		}
	}
	return &slump[len(slump)-1]
}

// drick dricker drycken med numret ur ryggsäcken.
func (l *lobby) drick(k *grund.Kvall, p *grund.Plats, v *vandrare, id int) {
	i := slices.IndexFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
	if i < 0 {
		return
	}
	t := l.data.foremalstyp(v.Ryggsack[i].Typ)
	if t == nil || t.Dryck == nil {
		return
	}
	takt := k.Takt()
	dr := t.Dryck
	var andra *vandrare
	n := -1
	if dr.Tillsammans {
		if n, andra = l.vand.bredvid(p.Nr, v); andra == nil {
			l.svara(p, v, takt, "logg_skal_ensam")
			return
		}
	}
	if len(dr.Slump) > 0 {
		dr = lottaDryck(taktslump(k, slumpDryck, int64(p.Nr)), dr.Slump)
	}
	if !l.verka(v, dr, takt) {
		l.svara(p, v, takt, "logg_ingen_fackla")
		return
	}
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	v.Steg = takt // att dricka tar ett steg
	bild := motivFor(t.Bild, t.ID)
	if andra != nil {
		l.verka(andra, dr, takt)
		l.loggaTill(p.Nr, loggrad{Key: "logg_skalen", Vars: []string{"namn", platsnamn(k, n)}})
		l.loggaTill(n, loggrad{Key: "logg_skalen", Vars: []string{"namn", platsnamn(k, p.Nr)}})
		for _, w := range []*vandrare{v, andra} {
			l.laggKort(w, spelkort{Slag: "gavan", Bild: bild, Rubrik: t.Namn, Text: dr.Text})
		}
		l.vand.Mitt = append(l.vand.Mitt, kronhandelse{Takt: takt, Typ: "skal", X: v.X, Y: v.Y, Fran: p.Nr + 1})
		return
	}
	l.loggaTill(p.Nr, loggrad{Key: "logg_drack", Vars: []string{"sak", t.Namn, "text", dr.Text}})
	l.laggKort(v, spelkort{Slag: "foremal", Bild: bild, Rubrik: t.Namn, Text: dr.Text, Rader: []kortrad{l.radLivNu(v)}})
}

// radLivNu är raden om liven vandraren har.
func (l *lobby) radLivNu(v *vandrare) kortrad {
	return kortrad{Text: l.data.Text("rad_liv_nu", "liv", strconv.Itoa(v.Liv), "max", strconv.Itoa(v.MaxLiv))}
}

// verka ger vandraren dryckens verkan. Svarar falskt, utan att något har
// hänt, när drycken är till facklan och ingen fackla går att tända.
func (l *lobby) verka(v *vandrare, dr *Dryck, takt int) bool {
	d := l.data
	if dr.FacklaSek > 0 {
		extra := d.takter(dr.FacklaSek)
		switch {
		case v.Fackla > 0:
			v.Fackla += extra
		case v.Slackt > 0:
			v.Slackt += extra
		case v.Facklor > 0 && !v.handenUpptagen(d):
			v.tand(d)
			v.Fackla += extra
		default:
			return false
		}
	}
	if dr.Liv > 0 {
		v.Liv = min(v.MaxLiv, v.Liv+dr.Liv)
	}
	if dr.Sporer {
		v.Sporer = 0
	}
	if dr.Sek > 0 && (len(dr.Varden) > 0 || dr.Sporer) {
		v.Verkan = append(v.Verkan, verkan{Varden: dr.Varden, Till: takt + d.takter(dr.Sek), Sporskydd: dr.Sporer})
	}
	v.sikt = nil
	return true
}

// glomVerkan tar bort det som har slutat verka, och låter sikten räknas om
// när något gjorde det.
func (v *vandrare) glomVerkan(takt int) {
	if len(v.Verkan) == 0 {
		return
	}
	fore := len(v.Verkan)
	v.Verkan = slices.DeleteFunc(v.Verkan, func(e verkan) bool { return e.Till <= takt })
	if len(v.Verkan) != fore {
		v.sikt = nil
	}
}

// aiDryck är det AI:n dricker: läkedrycken när den har ett liv kvar, oljan
// när facklan börjar ta slut och packningen är tom, roten i sporerna, och
// skålen bredvid den andra när någon av dem saknar liv.
func (w *vandring) aiDryck(nr int, v *vandrare, d *Data, lag bool) string {
	_, andra := w.bredvid(nr, v)
	for _, f := range v.Ryggsack {
		t := d.foremalstyp(f.Typ)
		if t == nil || t.Dryck == nil {
			continue
		}
		dr := t.Dryck
		ja := false
		switch {
		case dr.Tillsammans:
			ja = andra != nil && (v.Liv < v.MaxLiv || andra.Liv < andra.MaxLiv)
		case len(dr.Slump) > 0:
			ja = false // svampbrygden vågar den inte
		case dr.Liv > 0:
			ja = v.Liv <= 1 && v.MaxLiv > 1
		case dr.FacklaSek > 0:
			ja = lag && v.Facklor == 0 && v.Fackla > 0
		case dr.Sporer:
			ja = v.Sporer > 0
		}
		if ja {
			return "pa:" + strconv.Itoa(f.ID)
		}
	}
	return ""
}

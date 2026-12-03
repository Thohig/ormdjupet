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
	Sporer bool   `json:"sporer,omitempty"`
	Text   string `json:"text"`
	// Slump är verkningarna att lotta bland, var och en med sitt id och
	// sin vikt.
	Slump []Dryck `json:"slump,omitempty"`
	ID    string  `json:"id,omitempty"`
	Vikt  float64 `json:"vikt,omitempty"`
	// Locka är hur många rutor bort varelserna som inte jagar går dit
	// vandraren stod (lockpipan), och Slappa att de som jagar tappar
	// spåret (rökpulvret). Ord är knappens text i stället för Drick, och
	// Logg raden i journalen i stället för logg_drack (docs/botten.md,
	// steg 2).
	Locka  float64 `json:"locka,omitempty"`
	Slappa bool    `json:"slappa,omitempty"`
	Ord    string  `json:"ord,omitempty"`
	Logg   string  `json:"logg,omitempty"`
	// Bruket (docs/fler-foremal-2.md): Ingangsrum är sant för det som bara
	// går att äta i ett ingångsrum (kräftan), Flaska för det som lämnar en
	// tom flaska, Skramma radien där benluren skrämmer djuren och väcker
	// det som sover, och Natt hur många sekunder timglaset skjuter natten.
	Ingangsrum bool    `json:"ingangsrum,omitempty"`
	Flaska     bool    `json:"flaska,omitempty"`
	Skramma    float64 `json:"skramma,omitempty"`
	Natt       float64 `json:"natt,omitempty"`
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
	if dr.Locka < 0 || dr.Locka > 30 || dr.Skramma < 0 || dr.Skramma > 30 || dr.Natt < 0 || dr.Natt > 300 {
		k.Fel(fil, "%s: locka och skramma ska vara 0–30 rutor, natt 0–300 sekunder", id)
	}
	for _, key := range []string{dr.Ord, dr.Logg} {
		if key != "" && d.Spelarsidan[key] == "" {
			k.Fel(fil, "%s: texten %q finns inte i spelarsidan.json", id, key)
		}
	}
	if len(dr.Varden) > 0 && dr.Sek <= 0 {
		k.Fel(fil, "%s: en dryck med värden behöver sekunder", id)
	}
	kanda(id, "dryck", dr.Varden)
	for i := range dr.Slump {
		s := &dr.Slump[i]
		if s.Vikt <= 0 || len(s.Slump) > 0 {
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
	v.later("klunk", 0, 0)
	// Det som bara går nu och då (bruket.go).
	switch n := l.vand.Natt; {
	case dr.Ingangsrum && !l.vand.djup.iIngangsrum(v.X, v.Y):
		l.svara(p, v, takt, "logg_bara_ingangsrum")
		return
	case dr.Natt > 0 && (n == nil || n.Danat > 0 || n.Grytt):
		l.svara(p, v, takt, "logg_timglaset_gar_inte")
		return
	case dr.Natt > 0:
		extra := l.data.takter(dr.Natt)
		n.Langd += extra
		n.Danet += extra
	}
	if len(dr.Slump) > 0 {
		dr = lottaDryck(taktslump(k, slumpDryck, int64(p.Nr)), dr.Slump)
	}
	if !l.verka(v, dr, takt) || !l.verkaPaVarelserna(p.Nr, v, dr) {
		l.svara(p, v, takt, "logg_ingen_fackla")
		return
	}
	f := v.Ryggsack[i]
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	// Flaskan blir kvar, att blanda i (bruket.go).
	if t.Dryck.Flaska && l.data.Foremal.Flaska != "" {
		tom := l.vand.nyttForemal(l.data.Foremal.Flaska)
		tom.X, tom.Y = f.X, f.Y
		v.Ryggsack = append(v.Ryggsack, tom)
	}
	v.Steg = takt // att dricka tar ett steg
	bild := motivFor(t.Bild, t.ID)
	logg := "logg_drack"
	if t.Dryck.Logg != "" {
		logg = t.Dryck.Logg
	}
	l.loggaTill(p.Nr, loggrad{Key: logg, Vars: []string{"sak", t.Namn, "text", dr.Text}})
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

// verkaPaVarelserna gör det lockpipan och rökpulvret gör med varelserna
// (docs/botten.md, steg 2). Svarar alltid sant.
func (l *lobby) verkaPaVarelserna(nr int, v *vandrare, dr *Dryck) bool {
	har := [2]int{v.X, v.Y}
	// Benluren skrämmer djuren och väcker det som sover (bruket.go).
	if dr.Skramma > 0 {
		for _, a := range l.vand.Djur {
			if float64(avstand([2]int{a.X, a.Y}, har)) <= dr.Skramma {
				a.Skramd = v.nu + l.data.takter(6)
			}
		}
	}
	for _, e := range l.vand.Varelser {
		if e.Liv <= 0 {
			continue
		}
		if dr.Skramma > 0 && e.Syssla == "sover" && float64(avstand([2]int{e.X, e.Y}, har)) <= dr.Skramma {
			if t := l.data.varelsetyp(e.Typ); t != nil && !t.Hjartat {
				e.Syssla = ""
				m := har
				e.Mal = &m
			}
		}
		switch {
		case dr.Slappa && e.Jagar == nr:
			e.Jagar, e.Mal = -1, nil
		case dr.Locka > 0 && e.Jagar < 0 && float64(avstand([2]int{e.X, e.Y}, har)) <= dr.Locka:
			e.Mal = &har
		}
	}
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

package main

// Spelkorten (docs/spelkorten.md): ett kort när något ändrar en vandrare,
// med en bild, en rubrik, en kort text och siffrorna. Loggen berättar vad
// som hände; kortet visar vad det gjorde med dig. Kvällen lägger kortet på
// vandraren med ett löpnummer, och sidan visar de kort den inte har
// visat, ordnade efter data/spelkort.json.

import (
	"slices"
	"strconv"

	"djupet/grund"
)

// Kortdata är spelkortens ordning, tider och kort ur data/spelkort.json.
type Kortdata struct {
	Ordning  []string           `json:"ordning"`
	VisaSek  float64            `json:"visa_sekunder"`
	ExtraSek float64            `json:"extra_sekunder"`
	SamlaSek float64            `json:"samla_sekunder"`
	Motiv    []string           `json:"motiv"`
	Kort     map[string]Kortdef `json:"kort"`
}

// Kortdef är ett kort ur data: sorten och motivet.
type Kortdef struct {
	Slag string `json:"slag"`
	Bild string `json:"bild"`
	Stor bool   `json:"stor,omitempty"` // stort mitt på kartan
}

func (d *Data) kontrolleraKorten(k *grund.Kontroll) {
	const fil = "spelkort.json"
	s := d.Spelkort
	if len(s.Ordning) == 0 || len(s.Motiv) == 0 {
		k.Fel(fil, "ordning eller motiv saknas")
	}
	if s.VisaSek < 1 || s.VisaSek > 30 || s.ExtraSek < 0 || s.ExtraSek > 30 || s.SamlaSek < 0 || s.SamlaSek > 10 {
		k.Fel(fil, "visa_sekunder ska vara 1–30, extra_sekunder 0–30 och samla_sekunder 0–10")
	}
	for id, c := range s.Kort {
		if !slices.Contains(s.Ordning, c.Slag) {
			k.Fel(fil, "kortet %s har sorten %q, som inte står i ordning", id, c.Slag)
		}
		if !slices.Contains(s.Motiv, c.Bild) {
			k.Fel(fil, "kortet %s har motivet %q, som inte står i motiv", id, c.Bild)
		}
		if _, ok := d.Spelarsidan[kortNyckel(id)]; !ok {
			k.Fel("spelarsidan.json", "kortet %s saknar sin rubrik kort_%s", id, id)
		}
	}
	// Varelsernas, fällornas och klassernas motiv.
	bild := func(var_, id string) string {
		if var_ != "" {
			return var_
		}
		return id
	}
	for _, t := range d.Varelser.Typer {
		if !slices.Contains(s.Motiv, bild(t.Bild, t.ID)) {
			k.Fel("varelser.json", "%s har motivet %q, som inte står i spelkort.json", t.ID, bild(t.Bild, t.ID))
		}
	}
	for _, t := range d.Fallor.Typer {
		if !slices.Contains(s.Motiv, bild(t.Bild, t.ID)) {
			k.Fel("fallor.json", "%s har motivet %q, som inte står i spelkort.json", t.ID, bild(t.Bild, t.ID))
		}
	}
	for _, c := range d.Klasser {
		if !slices.Contains(s.Motiv, bild(c.Bild, c.ID)) {
			k.Fel("klasser.json", "%s har motivet %q, som inte står i spelkort.json", c.ID, bild(c.Bild, c.ID))
		}
	}
}

// kortNyckel är rubrikens nyckel i spelarsidan.json; texten har _text efter.
func kortNyckel(id string) string { return "kort_" + id }

// kortrad är en rad med siffror längst ner på kortet. Ton är varn, gold
// eller dim, som sidan färgar.
type kortrad struct {
	Text string `json:"text"`
	Ton  string `json:"ton,omitempty"`
}

// spelkort är ett kort som sidan visar.
type spelkort struct {
	Nr     int       `json:"nr"`
	Slag   string    `json:"slag"`
	Bild   string    `json:"bild"`
	Rubrik string    `json:"rubrik"`
	Text   string    `json:"text,omitempty"`
	Rader  []kortrad `json:"rader,omitempty"`
	Svag   bool      `json:"svag,omitempty"`   // något som inte hände dig, nedtonat
	Fallen bool      `json:"fallen,omitempty"` // en varelse du fällde, överkorsad
	Stor   bool      `json:"stor,omitempty"`   // stort mitt på kartan
	// utanKronika är ett kort som inte blir en höjdpunkt, som det man gav:
	// krönikan säger det mitt emellan (gavor.go).
	utanKronika bool
}

// kortMax är hur många av de senaste korten vandraren har kvar att skicka.
const kortMax = 8

// laggKort lägger ett kort på vandraren.
func (l *lobby) laggKort(v *vandrare, c spelkort) {
	if v == nil {
		return
	}
	l.kortNr++
	c.Nr = l.kortNr
	c.Rubrik = storForsta(c.Rubrik)
	l.kortTillRad(v, c.Nr)
	v.kort = append(v.kort, c)
	if len(v.Hojd) < hojdMax && !c.utanKronika {
		v.Hojd = append(v.Hojd, hojd{l.vandTakt, c})
	}
	if len(v.kort) > kortMax {
		v.kort = v.kort[len(v.kort)-kortMax:]
	}
}

// kortUr lägger ett av korten i data/spelkort.json på vandraren, med
// texterna i spelarsidan.json och raderna.
func (l *lobby) kortUr(v *vandrare, id string, rader ...kortrad) {
	def, ok := l.data.Spelkort.Kort[id]
	if !ok {
		return
	}
	// Det som kortet säger hörs också (data/ljuden.json, docs/ljudet.md).
	if s := l.data.Ljuden.Kort[id]; s != "" {
		v.later(s, 0, 0)
	}
	text := ""
	if t, ok := l.data.Spelarsidan[kortNyckel(id)+"_text"]; ok {
		text = t
	}
	l.laggKort(v, spelkort{Slag: def.Slag, Bild: def.Bild, Rubrik: l.data.Text(kortNyckel(id)), Text: text, Rader: rader, Stor: def.Stor})
}

// radFacklor är raden om facklorna i packningen.
func (l *lobby) radFacklor(v *vandrare) kortrad {
	return kortrad{Text: l.data.Text("rad_facklor", "n", strconv.Itoa(v.Facklor))}
}

// radGuld är raden om guldet man fick, och det man bär.
func (l *lobby) radGuld(v *vandrare, guld int) kortrad {
	return kortrad{l.data.Text("rad_guld", "guld", strconv.Itoa(guld), "bar", strconv.Itoa(v.Guld)), "gold"}
}

// storForsta ger texten med stor första bokstav.
func storForsta(s string) string {
	for i, r := range s {
		return string(toUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

func toUpper(r rune) rune {
	switch r {
	case 'å':
		return 'Å'
	case 'ä':
		return 'Ä'
	case 'ö':
		return 'Ö'
	}
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}

// motivFor ger motivet för innehåll i data/: fältet bild, annars id:t.
func motivFor(bild, id string) string {
	if bild != "" {
		return bild
	}
	return id
}

// radLiv är raden om liven man förlorade.
func (l *lobby) radLiv(v *vandrare, forlorade int) kortrad {
	return kortrad{l.data.Text("rad_liv", "n", strconv.Itoa(forlorade), "kvar", strconv.Itoa(max(0, v.Liv))), "varn"}
}

// kortVarelse är kortet när en varelse dyker upp, träffar en eller faller.
func (l *lobby) kortVarelse(v *vandrare, e *varelse, slag string, fallen bool, text string, rader ...kortrad) {
	t := l.data.varelsetyp(e.Typ)
	if t == nil {
		return
	}
	l.laggKort(v, spelkort{Slag: slag, Bild: motivFor(t.Bild, t.ID), Rubrik: t.Kort, Text: text, Rader: rader, Fallen: fallen})
}

// kortFalla är kortet när en fälla slår till, eller nedtonat när man
// upptäcker en gömd.
func (l *lobby) kortFalla(v *vandrare, t *Fallatyp, svag bool, text string, rader ...kortrad) {
	l.laggKort(v, spelkort{Slag: "fallan", Bild: motivFor(t.Bild, t.ID), Rubrik: t.Kort, Text: text, Rader: rader, Svag: svag})
}

// kortTillRad ger kortet till den senaste raden i vandrarens journal från
// samma takt som inte redan har ett, så att journalen kan visa det som ett
// minikort (docs/botten.md, steg 7).
func (l *lobby) kortTillRad(v *vandrare, nr int) {
	if l.vand == nil {
		return
	}
	till := 0
	for n, w := range l.vand.vandrare() {
		if w == v {
			till = n + 1
		}
	}
	for i := len(l.logg) - 1; i >= 0; i-- {
		r := &l.logg[i]
		if r.Takt != l.vandTakt {
			return
		}
		if (r.Till == till || r.Till == 0) && r.Kort == 0 {
			r.Kort = nr
			return
		}
	}
}

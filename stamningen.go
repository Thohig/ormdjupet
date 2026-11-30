package main

// Stämningen (docs/stamningen.md): det som antyder djupets hemlighet,
// att något stort lever längre ner, utan att säga vad. Introt innan
// lobbyn, raden när man går ner och raderna från djupet i spelledarens
// loggbok står i data/stamningen.json. Inget av det nämner vad som finns
// längst ner.

import (
	"djupet/grund"
)

// Stamningdata är stämningens texter och tider ur data/stamningen.json.
type Stamningdata struct {
	// Intro är introts stycken, med raderna åtskilda av radbrytningar, och
	// Djupet raderna från djupet.
	Intro  []Stamningstext `json:"intro"`
	Djupet []Stamningstext `json:"djupet"`
	// Natten är raderna under natten, när så stor del har gått
	// (natten.go).
	Natten []Nattrad `json:"natten"`
	// IntroMsPerRad är hur länge varje rad i introt står innan nästa,
	// NedstigningMs hur lång nedstigningen är, och LoggbokMinuter hur ofta
	// en rad från djupet kommer i spelledarens loggbok.
	IntroMsPerRad  int     `json:"intro_ms_per_rad"`
	NedstigningMs  int     `json:"nedstigning_ms"`
	LoggbokMinuter float64 `json:"loggbok_minuter"`
}

// Nattrad är en rad under natten: när den kommer, som en del av natten.
type Nattrad struct {
	ID   string  `json:"id"`
	Del  float64 `json:"del"`
	Text string  `json:"text"`
}

// Stamningstext är ett stycke eller en rad med sitt id.
type Stamningstext struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (d *Stamningdata) kontrollera(k *grund.Kontroll) {
	const fil = "stamningen.json"
	if len(d.Intro) == 0 || len(d.Djupet) == 0 {
		k.Fel(fil, "intro och djupet behöver minst en text var")
	}
	sett := map[string]bool{}
	for _, t := range append(append([]Stamningstext{}, d.Intro...), d.Djupet...) {
		if t.ID == "" || sett[t.ID] || t.Text == "" {
			k.Fel(fil, "varje text behöver ett eget id och en text (%q)", t.ID)
		}
		sett[t.ID] = true
	}
	forra := 0.0
	for _, r := range d.Natten {
		if r.ID == "" || sett[r.ID] || r.Text == "" || r.Del <= forra || r.Del >= 1 {
			k.Fel(fil, "natten: varje rad behöver ett eget id, en text och en del som ökar, under 1 (%q)", r.ID)
		}
		sett[r.ID] = true
		forra = r.Del
	}
	if d.IntroMsPerRad < 500 || d.IntroMsPerRad > 10000 {
		k.Fel(fil, "intro_ms_per_rad ska vara 500–10000 (%d)", d.IntroMsPerRad)
	}
	if d.NedstigningMs < 0 || d.NedstigningMs > 10000 {
		k.Fel(fil, "nedstigning_ms ska vara 0–10000 (%d)", d.NedstigningMs)
	}
	if d.LoggbokMinuter < 0.5 || d.LoggbokMinuter > 60 {
		k.Fel(fil, "loggbok_minuter ska vara 0,5–60 (%g)", d.LoggbokMinuter)
	}
}

// radFranDjupet ger raden från djupet för fröet och numret, lottad så att
// samma frö och nummer alltid ger samma rad och två nummer i följd aldrig
// samma.
func (d *Stamningdata) radFranDjupet(fro uint64, nr int) string {
	if len(d.Djupet) == 0 {
		return ""
	}
	// Raderna räknas fram i ordning, så att en rad aldrig är densamma som
	// den som faktiskt kom före.
	forra := -1
	r := 0
	for i := 0; i <= nr; i++ {
		r = grund.Delslump(fro, delStamning, int64(i)).IntN(len(d.Djupet))
		if r == forra && len(d.Djupet) > 1 {
			r = (r + 1) % len(d.Djupet)
		}
		forra = r
	}
	return d.Djupet[r].Text
}

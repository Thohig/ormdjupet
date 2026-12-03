package main

// Kontrollen av data/ljuden.json, ljudens recept (klient/src/ljuden.ts,
// docs/ljudet.md). Spelarsidan har filen inbyggd; Go läser den bara för att
// felen ska synas när programmet startar, och för att se att varje ljud
// som spelet och datan nämner finns.

import (
	"slices"
	"sort"

	"djupet/grund"
)

// Ljuddata är ljuden, på namn.
type Ljuddata struct {
	Ljud map[string]Ljudrecept `json:"ljud"`
	// Kort är ljudet som hörs när vandraren får ett spelkort, på kortets
	// id (spelkort.go).
	Kort map[string]string `json:"kort"`
}

// Ljudrecept är ett ljud: gruppen, styrkan, hur långt åt sidan ett ljud
// utan håll kan komma ifrån, och delarna.
type Ljudrecept struct {
	Grupp    string    `json:"grupp"`
	Styrka   float64   `json:"styrka"`
	PanSlump float64   `json:"pan_slump"`
	Delar    []Ljuddel `json:"delar"`
}

// Ljuddel är ett brus, en ton som glider eller en klocka.
type Ljuddel struct {
	Typ        string  `json:"typ"`
	Form       string  `json:"form"`
	Hz         float64 `json:"hz"`
	HzSlump    float64 `json:"hz_slump"`
	Till       float64 `json:"till"`
	TillDel    float64 `json:"till_del"`
	Vid        float64 `json:"vid"`
	VidSlump   float64 `json:"vid_slump"`
	Langd      float64 `json:"langd"`
	Styrka     float64 `json:"styrka"`
	Filter     float64 `json:"filter"`
	Ggr        int     `json:"ggr"`
	Mellan     float64 `json:"mellan"`
	HzSteg     float64 `json:"hz_steg"`
	StyrkaSteg float64 `json:"styrka_steg"`
	Skalas     bool    `json:"skalas"`
}

// ljudgrupper är grupperna med var sitt reglage i pausmenyn
// (klient/src/installningar.ts).
var ljudgrupper = []string{"musik", "stamning", "ljuden", "granssnitt"}

var brusformer = []string{"lowpass", "highpass", "bandpass"}
var tonformer = []string{"sine", "triangle", "sawtooth", "square"}

// spelLjud är ljuden som spelet låter vandraren höra när hen gör något
// (vandrare.later).
var spelLjud = []string{
	"skrik", "hugg", "stav", "rygg", "miss", "traff", "parerad", "traffad", "vila", "dor",
	"kast", "duns", "klunk", "ta", "slapp", "dyrka", "grava", "krok", "klader", "klick",
	"hav", "blanda", "tand", "knarr",
}

// sidansLjud är ljuden som spelarsidan spelar med namn (ljuden.ts).
var sidansLjud = []string{
	"vind", "dropp", "mullra", "strid", "skrik", "falla", "klocka", "dor",
	"steg_sten", "steg_grus", "steg_vatten", "steg_blott", "knaster", "hjartslag",
	"kort", "kort_stort", "fonster", "pergament", "samtal",
	"prov_musik", "prov_stamning", "prov_ljuden", "prov_granssnitt",
}

// kontrolleraLjuden letar efter ljud som inte går att spela, och efter
// ljud som spelet eller datan nämner men som saknas.
func (d *Data) kontrolleraLjuden(k *grund.Kontroll) {
	const fil = "ljuden.json"
	namn := make([]string, 0, len(d.Ljuden.Ljud))
	for n := range d.Ljuden.Ljud {
		namn = append(namn, n)
	}
	sort.Strings(namn)
	for _, n := range namn {
		r := d.Ljuden.Ljud[n]
		if !slices.Contains(ljudgrupper, r.Grupp) {
			k.Fel(fil, "%s: grupp ska vara en av %v (%q)", n, ljudgrupper, r.Grupp)
		}
		if r.Styrka < 0 || r.Styrka > 2 || r.PanSlump < 0 || r.PanSlump > 1 {
			k.Fel(fil, "%s: styrka ska vara 0–2 och pan_slump 0–1", n)
		}
		if len(r.Delar) == 0 || len(r.Delar) > 12 {
			k.Fel(fil, "%s: ska ha 1–12 delar (%d)", n, len(r.Delar))
		}
		for i, del := range r.Delar {
			kontrolleraLjuddel(k, fil, n, i, del)
		}
	}
	finns := func(vem, ljud string) {
		if _, ok := d.Ljuden.Ljud[ljud]; !ok {
			k.Fel(fil, "ljudet %q saknas, och %s spelar det", ljud, vem)
		}
	}
	for _, n := range sidansLjud {
		finns("spelarsidan", n)
	}
	for _, n := range spelLjud {
		finns("spelet", n)
	}
	kort := make([]string, 0, len(d.Ljuden.Kort))
	for id := range d.Ljuden.Kort {
		kort = append(kort, id)
	}
	sort.Strings(kort)
	for _, id := range kort {
		if _, ok := d.Spelkort.Kort[id]; !ok {
			k.Fel(fil, "kort: %q är inget spelkort i spelkort.json", id)
		}
		finns("kortet "+id, d.Ljuden.Kort[id])
	}
	for _, t := range d.Handelser.Typer {
		if t.Ljud != "" {
			finns("händelsen "+t.ID, t.Ljud)
		}
	}
	for _, t := range d.Djuren.Typer {
		finns("djuret "+t.ID, t.Ljud)
	}
	for _, t := range d.Framlingarna.Typer {
		finns("främlingen "+t.ID, t.Ljud)
	}
	for _, t := range d.Varelser.Typer {
		finns("varelsen "+t.ID, t.Late)
	}
	for _, g := range d.Lobbyn.Glimtar.Typer {
		if g.Ljud != "" {
			finns("glimten "+g.ID, g.Ljud)
		}
	}
}

func kontrolleraLjuddel(k *grund.Kontroll, fil, n string, i int, del Ljuddel) {
	switch del.Typ {
	case "brus":
		if !slices.Contains(brusformer, del.Form) {
			k.Fel(fil, "%s, del %d: ett brus ska ha formen %v (%q)", n, i+1, brusformer, del.Form)
		}
	case "ton":
		if !slices.Contains(tonformer, del.Form) {
			k.Fel(fil, "%s, del %d: en ton ska ha formen %v (%q)", n, i+1, tonformer, del.Form)
		}
		if del.Till < 0 || del.TillDel < 0 || del.TillDel > 4 || del.Filter < 0 || del.Filter > 20000 {
			k.Fel(fil, "%s, del %d: till, till_del (högst 4) och filter (högst 20000) ska inte vara negativa", n, i+1)
		}
	case "klocka":
	default:
		k.Fel(fil, "%s, del %d: typ ska vara brus, ton eller klocka (%q)", n, i+1, del.Typ)
	}
	if del.Hz < 20 || del.Hz+del.HzSlump > 16000 || del.HzSlump < 0 {
		k.Fel(fil, "%s, del %d: hz ska vara 20–16000, med slumpen (%g)", n, i+1, del.Hz)
	}
	if del.Typ != "klocka" && (del.Langd <= 0 || del.Langd > 30) {
		k.Fel(fil, "%s, del %d: langd ska vara över 0 och högst 30 sekunder (%g)", n, i+1, del.Langd)
	}
	if del.Styrka <= 0 || del.Styrka > 1 {
		k.Fel(fil, "%s, del %d: styrka ska vara över 0 och högst 1 (%g)", n, i+1, del.Styrka)
	}
	if del.Vid < 0 || del.Vid > 30 || del.VidSlump < 0 || del.Ggr < 0 || del.Ggr > 40 || del.Mellan < 0 {
		k.Fel(fil, "%s, del %d: vid (0–30), vid_slump, ggr (högst 40) och mellan ska inte vara negativa", n, i+1)
	}
	if g := max(1, del.Ggr); del.Styrka+del.StyrkaSteg*float64(g-1) <= 0 || del.Hz+del.HzSteg*float64(g-1) < 20 {
		k.Fel(fil, "%s, del %d: styrka_steg eller hz_steg tar slut innan sista gången", n, i+1)
	}
}

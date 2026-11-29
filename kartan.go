package main

// Kontrollen av data/kartan.json, kartan snett ovanifrån
// (klient/src/karta3d.ts, docs/kartan.md). Spelarsidan har filen inbyggd;
// Go läser den bara för att felen ska synas när programmet startar.

import (
	"regexp"
	"strings"

	"djupet/grund"
)

// Kartdata är kartans siffror och färger.
type Kartdata struct {
	Nivaer []struct {
		Namn     string  `json:"namn"`
		Rutor    float64 `json:"rutor"`
		BaraSmal bool    `json:"bara_smal"`
	} `json:"nivaer"`
	Forval     string  `json:"forval"`
	ZoomMs     float64 `json:"zoom_ms"`
	FoljMs     float64 `json:"folj_ms"`
	ByggRadie  int     `json:"bygg_radie"`
	SlappRadie int     `json:"slapp_radie"`
	Murhojd    float64 `json:"murhojd"`
	Farger     struct {
		Bakgrund string            `json:"bakgrund"`
		Salar    map[string]string `json:"salar"`
		Grottor  map[string]string `json:"grottor"`
		Ras      string            `json:"ras"`
		Galler   string            `json:"galler"`
		Flamma   string            `json:"flamma"`
	} `json:"farger"`
	Ljuskallor       int     `json:"ljuskallor"`
	FacklaRadie      float64 `json:"fackla_radie"`
	FacklaStyrka     float64 `json:"fackla_styrka"`
	VandrarensFackla struct {
		Radie  float64 `json:"radie"`
		Styrka float64 `json:"styrka"`
	} `json:"vandrarens_fackla"`
	Manljus    float64 `json:"manljus"`
	TrogtMs    float64 `json:"trogt_ms"`
	Minikartan struct {
		Storlek     float64           `json:"storlek"`
		StorlekSmal float64           `json:"storlek_smal"`
		Radie       float64           `json:"radie"`
		Farger      map[string]string `json:"farger"`
	} `json:"minikartan"`
	Pergamentet struct {
		Rutor    float64           `json:"rutor"`
		RutorMin float64           `json:"rutor_min"`
		RutorMax float64           `json:"rutor_max"`
		Darr     float64           `json:"darr"`
		FaraMs   float64           `json:"fara_ms"`
		Farger   map[string]string `json:"farger"`
	} `json:"pergamentet"`
	Nalar Nalar `json:"nalar"`
}

// pergamentetsFarger är färgerna pergamentet behöver.
var pergamentetsFarger = []string{"papper", "flack", "kant", "black", "golv", "ras", "galler", "kista", "falla"}

// minikartansFarger är färgerna minikartan behöver.
var minikartansFarger = []string{"bakgrund", "golv", "minne", "mur", "ras", "galler", "kista", "oppnad", "falla", "kant"}

var fargform = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// kontrollera letar efter värden som kartan inte klarar av.
func (d *Kartdata) kontrollera(k *grund.Kontroll, spelarsidan map[string]string) {
	const fil = "kartan.json"
	if len(d.Nivaer) == 0 {
		k.Fel(fil, "nivaer saknas")
	}
	forval := false
	for i, n := range d.Nivaer {
		if _, ok := spelarsidan[n.Namn]; !ok {
			k.Fel(fil, "nivå %d: %q har ingen text i spelarsidan.json", i+1, n.Namn)
		}
		if n.Rutor < 3 || n.Rutor > 120 {
			k.Fel(fil, "nivå %d: rutor ska vara 3–120 (%g)", i+1, n.Rutor)
		}
		if i > 0 && n.Rutor <= d.Nivaer[i-1].Rutor {
			k.Fel(fil, "nivå %d: nivåerna ska gå från närmast till längst bort", i+1)
		}
		if n.Namn == d.Forval && !n.BaraSmal {
			forval = true
		}
	}
	if !forval {
		k.Fel(fil, "forval %q är ingen nivå som finns på alla skärmar", d.Forval)
	}
	if d.ZoomMs < 0 || d.ZoomMs > 5000 || d.FoljMs < 0 || d.FoljMs > 2000 {
		k.Fel(fil, "zoom_ms ska vara 0–5000 och folj_ms 0–2000")
	}
	if d.ByggRadie < 1 || d.ByggRadie > 4 || d.SlappRadie <= d.ByggRadie || d.SlappRadie > 6 {
		k.Fel(fil, "bygg_radie ska vara 1–4 och slapp_radie större, högst 6")
	}
	if d.Murhojd < 0.1 || d.Murhojd > 2 {
		k.Fel(fil, "murhojd ska vara 0,1–2 (%g)", d.Murhojd)
	}
	farger := map[string]string{"bakgrund": d.Farger.Bakgrund, "ras": d.Farger.Ras, "galler": d.Farger.Galler, "flamma": d.Farger.Flamma}
	for _, sort := range []struct {
		namn string
		m    map[string]string
	}{{"salar", d.Farger.Salar}, {"grottor", d.Farger.Grottor}} {
		for _, del := range []string{"golv", "mur", "murtopp", "berg"} {
			farger[sort.namn+"."+del] = sort.m[del]
		}
	}
	for namn, f := range farger {
		if !fargform.MatchString(f) {
			k.Fel(fil, "färgen %s ska vara #rrggbb (%q)", namn, f)
		}
	}
	if d.Ljuskallor < 0 || d.Ljuskallor > 12 {
		k.Fel(fil, "ljuskallor ska vara 0–12 (%d)", d.Ljuskallor)
	}
	if d.FacklaRadie <= 0 || d.FacklaRadie > 20 || d.VandrarensFackla.Radie <= 0 || d.VandrarensFackla.Radie > 20 {
		k.Fel(fil, "fackla_radie och vandrarens_fackla.radie ska vara över 0 och högst 20")
	}
	if d.FacklaStyrka < 0 || d.VandrarensFackla.Styrka < 0 || d.Manljus < 0 || d.Manljus > 3 {
		k.Fel(fil, "styrkorna ska vara 0 eller mer, och manljus högst 3")
	}
	if d.TrogtMs < 10 || d.TrogtMs > 500 {
		k.Fel(fil, "trogt_ms ska vara 10–500 (%g)", d.TrogtMs)
	}
	m := d.Minikartan
	if m.Storlek < 60 || m.Storlek > 400 || m.StorlekSmal < 60 || m.StorlekSmal > m.Storlek {
		k.Fel(fil, "minikartan: storlek ska vara 60–400 och storlek_smal 60 eller mer, högst storlek")
	}
	if m.Radie < 5 || m.Radie > 80 {
		k.Fel(fil, "minikartan: radie ska vara 5–80 (%g)", m.Radie)
	}
	p := d.Pergamentet
	if p.RutorMin < 5 || p.Rutor < p.RutorMin || p.RutorMax < p.Rutor || p.RutorMax > 600 {
		k.Fel(fil, "pergamentet: rutor_min ska vara 5 eller mer, rutor mellan rutor_min och rutor_max, och rutor_max högst 600")
	}
	if p.Darr < 0 || p.Darr > 0.5 || p.FaraMs < 0 || p.FaraMs > 20000 {
		k.Fel(fil, "pergamentet: darr ska vara 0–0,5 och fara_ms 0–20000")
	}
	for _, namn := range pergamentetsFarger {
		if !fargform.MatchString(p.Farger[namn]) {
			k.Fel(fil, "pergamentet: färgen %s ska vara #rrggbb (%q)", namn, p.Farger[namn])
		}
	}
	if len(d.Nalar.Typer) == 0 || d.Nalar.Max < 1 || d.Nalar.Max > 200 {
		k.Fel(fil, "nalar: typer saknas, eller max är inte 1–200 (%d)", d.Nalar.Max)
	}
	for _, t := range d.Nalar.Typer {
		if t.ID == "" || t.ID == "-" || strings.ContainsAny(t.ID, ",:") {
			k.Fel(fil, "nalar: en nål har ett id som inte går (%q)", t.ID)
		}
		if _, ok := spelarsidan["nal_"+t.ID]; !ok {
			k.Fel(fil, "nalar: %q har ingen text nal_%s i spelarsidan.json", t.ID, t.ID)
		}
	}
	for _, namn := range minikartansFarger {
		if !fargform.MatchString(m.Farger[namn]) {
			k.Fel(fil, "minikartan: färgen %s ska vara #rrggbb (%q)", namn, m.Farger[namn])
		}
	}
}

package main

// Försmaken (docs/introscenen.md, steg 4): vad trappans topp i lobbyn
// (klient/src/lobbyscen.ts) får visa om vandringen som väntar. Den räknas
// ur nästa vandrings frö, med samma djup som vandringen får: temat på
// varje lager i trappan, och vilka varelser och fällor som finns runt
// trappan på de nivåerna. Scenen lottar sedan sina glimtar bland dem, så
// att trappan är en försmak av just den natten.

import (
	"slices"
	"sync"

	"djupet/grund"
)

// Lobbydata är trappans topp ur data/lobbyn.json. Go läser bara det
// försmaken behöver och det som ska kontrolleras; resten läser klienten.
type Lobbydata struct {
	Vandraren struct {
		Farg string `json:"farg"`
	} `json:"vandraren"`
	Trappan struct {
		StegDjup     float64 `json:"steg_djup"`
		StegHojd     float64 `json:"steg_hojd"`
		Bredd        float64 `json:"bredd"`
		StegPerLager int     `json:"steg_per_lager"`
		Avsats       float64 `json:"avsats"`
	} `json:"trappan"`
	Nivaer []int  `json:"nivaer"`
	Dekor  [2]int `json:"dekor"`
	Ljus   map[string]struct {
		Farg   string  `json:"farg"`
		Styrka float64 `json:"styrka"`
		Fackla bool    `json:"fackla"`
	} `json:"ljus"`
	Kameran struct {
		NerSek    float64 `json:"ner_sek"`
		StannaSek float64 `json:"stanna_sek"`
		TomVar    int     `json:"tom_var"`
	} `json:"kameran"`
	Glimtar struct {
		MellanSek [2]float64 `json:"mellan_sek"`
		ForstaSek float64    `json:"forsta_sek"`
		Typer     []struct {
			ID      string  `json:"id"`
			Varelse string  `json:"varelse"`
			Falla   string  `json:"falla"`
			Gor     string  `json:"gor"`
			Lager   [2]int  `json:"lager"`
			Vikt    float64 `json:"vikt"`
			Ljud    string  `json:"ljud"`
			Sken    string  `json:"sken"`
			Farg    string  `json:"farg"`
		} `json:"typer"`
	} `json:"glimtar"`
	Dimma [2]float64 `json:"dimma"`
	// Skarpa är upplösningen i trappans topp (docs/punkterna.md, T5).
	Skarpa struct {
		Bildpunkter [2]float64 `json:"bildpunkter"`
		Ms          float64    `json:"ms"`
		Rutor       int        `json:"rutor"`
	} `json:"skarpa"`
}

// glimtGor är det en glimt kan göra (lobbyglimtar.ts).
var glimtGor = []string{"kryper", "star", "glider", "drar_sig_undan", "ogon", "pilar", "faller", "rasar", "valler", "damm", "dan"}

func (d *Data) kontrolleraLobbyn(k *grund.Kontroll) {
	const fil = "lobbyn.json"
	l := &d.Lobbyn
	if len(l.Nivaer) < 2 || len(l.Nivaer) > 10 {
		k.Fel(fil, "nivaer ska ha 2–10 nivåer (%d)", len(l.Nivaer))
	}
	for i, n := range l.Nivaer {
		if n < 1 || n > max(1, d.Djupet.Nivaer.Max) || i > 0 && n <= l.Nivaer[i-1] {
			k.Fel(fil, "nivaer ska gå nedåt, inom 1–%d (%v)", d.Djupet.Nivaer.Max, l.Nivaer)
			break
		}
	}
	if l.Dekor[0] < 0 || l.Dekor[1] < l.Dekor[0] || l.Dekor[1] > 20 {
		k.Fel(fil, "dekor ska vara två tal, 0–20, det minsta först (%v)", l.Dekor)
	}
	farger := map[string]string{"vandraren.farg": l.Vandraren.Farg}
	for _, t := range d.Djupet.Teman {
		j, ok := l.Ljus[t.ID]
		if !ok {
			k.Fel(fil, "ljus saknar temat %s", t.ID)
		}
		farger["ljus."+t.ID] = j.Farg
	}
	if t := l.Trappan; t.StegDjup <= 0 || t.StegHojd <= 0 || t.Bredd < 1 || t.StegPerLager < 1 || t.Avsats < 1 {
		k.Fel(fil, "trappan: stegen ska ha ett djup och en höjd, minst ett steg i varje lager, och bredden och avsatsen minst 1")
	}
	if c := l.Kameran; c.NerSek <= 0 || c.StannaSek <= 0 || c.TomVar < 0 {
		k.Fel(fil, "kameran: ner_sek och stanna_sek ska vara mer än 0, och tom_var 0 eller mer")
	}
	if s := l.Skarpa; s.Bildpunkter[0] < 0.5 || s.Bildpunkter[1] < s.Bildpunkter[0] || s.Bildpunkter[1] > 3 || s.Ms <= 0 || s.Rutor < 5 || s.Rutor > 120 {
		k.Fel(fil, "skarpa: bildpunkter 0,5–3 med det minsta först, ms över 0 och rutor 5–120")
	}
	if l.Dimma[0] <= 0 || l.Dimma[1] <= l.Dimma[0] {
		k.Fel(fil, "dimma ska vara två tal, det minsta först (%v)", l.Dimma)
	}
	if g := l.Glimtar.MellanSek; g[0] < 3 || g[1] < g[0] {
		k.Fel(fil, "glimtar.mellan_sek ska vara två tal, minst 3, det minsta först (%v)", g)
	}
	for _, g := range l.Glimtar.Typer {
		if !slices.Contains(glimtGor, g.Gor) {
			k.Fel(fil, "glimten %s: okänt gor %q", g.ID, g.Gor)
		}
		if g.Varelse != "" && d.varelsetyp(g.Varelse) == nil {
			k.Fel(fil, "glimten %s: okänd varelse %q", g.ID, g.Varelse)
		}
		if g.Falla != "" && !slices.ContainsFunc(d.Fallor.Typer, func(f Fallatyp) bool { return f.ID == g.Falla }) {
			k.Fel(fil, "glimten %s: okänd fälla %q", g.ID, g.Falla)
		}
		if g.Sken != "" {
			farger["glimtar."+g.ID+".sken"] = g.Sken
		}
		if g.Farg != "" {
			farger["glimtar."+g.ID+".farg"] = g.Farg
		}
		if g.Lager[0] < 0 || g.Lager[1] < g.Lager[0] || g.Lager[1] >= len(l.Nivaer) {
			k.Fel(fil, "glimten %s: lager ska vara inom 0–%d, det minsta först (%v)", g.ID, len(l.Nivaer)-1, g.Lager)
		}
	}
	for namn, f := range farger {
		if !fargform.MatchString(f) {
			k.Fel(fil, "%s ska vara en färg som #a0b0c0 (%q)", namn, f)
		}
	}
}

// forsmakvy är det spelarsidan får i lobbyn: nästa vandrings frö, temat
// på varje lager och varelserna och fällorna runt trapporna.
type forsmakvy struct {
	Fro      uint64   `json:"fro"`
	Teman    []string `json:"teman"`
	Varelser []string `json:"varelser"`
	Fallor   []string `json:"fallor"`
}

// forsmakRadie är hur många chunks runt trappan på varje nivå som byggs för
// att se vilka varelser och fällor som finns där.
const forsmakRadie = 1

// Försmaken räknas en gång per frö och mötesläge, och sparas.
var forsmakMinne struct {
	sync.Mutex
	data  *Data
	fro   uint64
	mote  string
	start int
	vy    *forsmakvy
}

// forsmak ger försmaken för vandringen med fröet fro, som börjar på nivån
// start (1 överst, längre ner med -niva): lagren räknas därifrån.
func (d *Data) forsmak(fro uint64, mote string, start int) *forsmakvy {
	if fro == 0 || len(d.Lobbyn.Nivaer) == 0 {
		return nil
	}
	m := &forsmakMinne
	m.Lock()
	defer m.Unlock()
	if m.vy != nil && m.data == d && m.fro == fro && m.mote == mote && m.start == start {
		return m.vy
	}
	dj := nyttDjup(fro, &d.Djupet, mote)
	dj.vaggfacklaRadie = d.Sikten.VaggfacklaRadie
	dj.varelser = &d.Varelser
	dj.fallor = &d.Fallor
	v := &forsmakvy{Fro: fro, Teman: []string{}, Varelser: []string{}, Fallor: []string{}}
	ix, iy := dj.ingangX[0], dj.ingangY[0]
	for _, niva := range d.Lobbyn.Nivaer {
		niva = min(niva+max(1, start)-1, d.Djupet.Nivaer.Max)
		cy := iy + (niva-1)*d.Djupet.Nivaer.Band
		// Temat är det vanligaste runt trappan; trappan själv har temat
		// runt sig, och ingången alltid det första.
		antal := map[string]int{}
		bast := ""
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				id := dj.temaFor(ix+dx, cy+dy).ID
				antal[id]++
				if bast == "" || antal[id] > antal[bast] {
					bast = id
				}
			}
		}
		v.Teman = append(v.Teman, bast)
		for dy := -forsmakRadie; dy <= forsmakRadie; dy++ {
			for dx := -forsmakRadie; dx <= forsmakRadie; dx++ {
				c := dj.Chunk(ix+dx, cy+dy)
				for _, e := range c.Varelser {
					if !slices.Contains(v.Varelser, e.Typ) {
						v.Varelser = append(v.Varelser, e.Typ)
					}
				}
				for _, f := range c.Fallor {
					if !slices.Contains(v.Fallor, f.Typ) {
						v.Fallor = append(v.Fallor, f.Typ)
					}
				}
			}
		}
	}
	slices.Sort(v.Varelser)
	slices.Sort(v.Fallor)
	m.data, m.fro, m.mote, m.start, m.vy = d, fro, mote, start, v
	return v
}

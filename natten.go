package main

// Natten (docs/natten.md, docs/ensam.md): vandringens längd. Natten
// räknas i takter, så den står still under pausen. Medan den går kommer
// raderna under natten i loggen. En stund före slutet dånar djupet:
// varelserna blir oroliga, kameran skakar, och ljusschaktet öppnas några
// chunks från vandraren, en sista väg upp. När natten är slut gryr det,
// och den som är nere blir kvar i djupet: hen är inte död, men det hen
// bär räknas inte.

import (
	"math"
	"slices"

	"djupet/grund"
)

// Sorten för ljusschaktet bland uppgångarna (uppgangar.go).
const uppgangSchakt = "schaktet"

// Nattdata är nattens siffror ur data/natten.json.
type Nattdata struct {
	// Langder är längderna i minuter som går att välja. Ingen gräns finns
	// bara för proven, med -natt 0 (docs/motet.md).
	Langder []int `json:"langder"`
	// ProvMinuter är en längd för webbläsarprovet, som går att ställa in
	// men inte väljs annars (docs/losa-tradar-2.md).
	ProvMinuter  int     `json:"prov_minuter"`
	Forval       int     `json:"forval"`
	DanetMinuter float64 `json:"danet_minuter"`
	DanetFart    float64 `json:"danet_fart"`
	DanetOro     float64 `json:"danet_oro"`
	SkakaSek     float64 `json:"skaka_sekunder"`
	SchaktEnsam  int     `json:"schakt_ensam"`
	SchaktSken   int     `json:"schakt_sken"`
	// Djupet lever (lever.go, A4): hur stor del av natten som har gått
	// när väggfacklorna börjar slockna, och chansen att en chunk som
	// vaknar efter sena_fran av natten får en varelse till.
	FacklorSlocknar float64 `json:"facklor_slocknar"`
	SenaFran        float64 `json:"sena_fran"`
	SenaVarelser    float64 `json:"sena_varelser"`
}

func (d *Nattdata) kontrollera(k *grund.Kontroll) {
	const fil = "natten.json"
	if len(d.Langder) == 0 || !slices.Contains(d.Langder, d.Forval) {
		k.Fel(fil, "langder behöver minst en längd, och forval ska vara en av dem (%d)", d.Forval)
	}
	if d.ProvMinuter < 1 || d.ProvMinuter > 10 || slices.Contains(d.Langder, d.ProvMinuter) {
		k.Fel(fil, "prov_minuter ska vara 1–10 och inte en av längderna (%d)", d.ProvMinuter)
	}
	for _, l := range d.Langder {
		if l < 1 || l > 600 {
			k.Fel(fil, "langder ska vara 1–600 minuter (%d)", l)
		}
	}
	if d.DanetMinuter < 0.5 || d.DanetMinuter > 60 || d.DanetFart < 1 || d.DanetFart > 3 || d.DanetOro < 1 || d.DanetOro > 20 {
		k.Fel(fil, "danet_minuter ska vara 0,5–60, danet_fart 1–3 och danet_oro 1–20")
	}
	if d.SkakaSek < 0 || d.SkakaSek > 20 || d.SchaktEnsam < 4 || d.SchaktEnsam > 200 || d.SchaktSken < 0 || d.SchaktSken > 6 {
		k.Fel(fil, "skaka_sekunder ska vara 0–20, schakt_ensam 4–200 och schakt_sken 0–6")
	}
	if d.FacklorSlocknar < 0 || d.FacklorSlocknar > 1 || d.SenaFran < 0 || d.SenaFran > 1 || d.SenaVarelser < 0 || d.SenaVarelser > 1 {
		k.Fel(fil, "facklor_slocknar, sena_fran och sena_varelser ska vara 0–1")
	}
}

// natt är nattens läge i vandringen, som sparas i bilden.
type natt struct {
	Langd int `json:"langd"` // takter
	Danet int `json:"danet"` // takten då djupet dånar
	// Rader är hur många av raderna under natten som har kommit.
	Rader int `json:"rader,omitempty"`
	// Danat är takten då djupet dånade, och Schakt ljusschaktet.
	Danat  int     `json:"danat,omitempty"`
	Schakt *[2]int `json:"schakt,omitempty"`
	// Grytt är sant när natten är slut.
	Grytt bool `json:"grytt,omitempty"`
	// Slocknat är sant när väggfacklorna har börjat slockna (lever.go).
	Slocknat bool `json:"slocknat,omitempty"`
}

// nattMinuter ger nattens längd för ett val: ett av valen i datan,
// annars förvalet. Ingen gräns (0) går inte att välja.
func (d *Data) nattMinuter(val int) float64 {
	if !slices.Contains(d.Natten.Langder, val) && (val == 0 || val != d.Natten.ProvMinuter) {
		val = d.Natten.Forval
	}
	return float64(val)
}

// nyNatt ger en natt på så många minuter, eller nil för ingen gräns.
func (d *Data) nyNatt(minuter float64) *natt {
	if minuter <= 0 {
		return nil
	}
	langd := max(1, d.takter(minuter*60))
	danet := min(d.takter(d.Natten.DanetMinuter*60), langd/3)
	return &natt{Langd: langd, Danet: langd - danet}
}

// del är hur stor del av natten som har gått, 0–1.
func (n *natt) del(takt int) float64 {
	return min(1, float64(takt)/float64(n.Langd))
}

// nattensTakt låter natten gå en takt: raderna, dånet och gryningen.
func (l *lobby) nattensTakt(k *grund.Kvall) {
	w := l.vand
	n := w.Natt
	if n == nil || n.Grytt {
		return
	}
	takt := k.Takt()
	rader := l.data.Stamningen.Natten
	for n.Rader < len(rader) && n.del(takt) >= rader[n.Rader].Del {
		l.loggaRad(loggrad{Natt: rader[n.Rader].ID})
		n.Rader++
	}
	if n.Danat == 0 && takt >= n.Danet {
		l.dana(k)
	}
	l.slocknaVaggfacklor(takt)
	if takt >= n.Langd {
		n.Grytt = true
		l.logga("logg_gryningen")
		for _, v := range w.vandrare() {
			if !v.Uppe && !v.Dod {
				v.Kvar = true
				v.Hall, v.Mal, v.vag = "", nil, nil
				v.FranX, v.FranY = v.X, v.Y
				l.kortUr(v, "gryningen")
			}
		}
	}
}

// djupetVaknar är när vandraren har öppnat kistan längst ner, i hjärtat
// (docs/botten.md, steg 4): djupet dånar genast, men inget ljusschakt
// öppnas, så vägen hem är trapporna upp. Har det redan dånat säger det
// bara till.
func (l *lobby) djupetVaknar(v *vandrare, takt int) {
	w := l.vand
	if w.Vaknat {
		return
	}
	w.Vaknat = true
	l.logga("logg_vaknar")
	l.kortUr(v, "vaknar")
	l.hjartatVaknar(takt)
	// Kameran skakar också när djupet redan har dånat (docs/hjartstenen.md).
	if n := w.Natt; n != nil {
		n.Danat = max(1, takt)
	}
}

// dana låter djupet dåna: ett stort kort för den som är nere, varelserna
// blir oroliga, och ljusschaktet öppnas.
func (l *lobby) dana(k *grund.Kvall) {
	w := l.vand
	n := w.Natt
	n.Danat = max(1, k.Takt())
	l.logga("logg_danet")
	if p, ok := w.placeraSchakt(k, l.data); ok {
		n.Schakt = &p
		w.djup.schakt = n.Schakt
	}
	for _, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		l.kortUr(v, "danet")
		if n.Schakt != nil && !slices.Contains(v.Uppgangar, *n.Schakt) {
			v.Uppgangar = append(v.Uppgangar, *n.Schakt)
		}
	}
}

// placeraSchakt ger rutan för ljusschaktet: några chunks från den som är
// nere, åt ett håll ur slumpen.
func (w *vandring) placeraSchakt(k *grund.Kvall, d *Data) ([2]int, bool) {
	var nere [][2]int
	for _, v := range w.vandrare() {
		if !v.Uppe && !v.Dod {
			nere = append(nere, [2]int{v.X, v.Y})
		}
	}
	if len(nere) == 0 {
		return [2]int{}, false
	}
	v := taktslump(k, slumpNatt).Float64() * 2 * math.Pi
	r := float64(d.Natten.SchaktEnsam)
	mitt := [2]int{nere[0][0] + int(r*math.Cos(v)), nere[0][1] + int(r*math.Sin(v))}
	// Schaktet öppnas innanför nivåns ram (docs/storleken.md).
	return w.djup.golvNara(w.djup.inomRutor(mitt), 64)
}

// golvNara ger den golvruta närmast p, inom radien, som inte redan är en
// uppgång och inte är en plats.
func (dj *Djup) golvNara(p [2]int, radie int) ([2]int, bool) {
	for r := 0; r <= radie; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				q := [2]int{p[0] + dx, p[1] + dy}
				if dj.Ruta(q[0], q[1]) == rutaGolv && dj.uppgangVid(q[0], q[1]) == "" && dj.platsVid(q[0], q[1]) == nil {
					return q, true
				}
			}
		}
	}
	return p, false
}

// danat är sant när djupet har dånat.
func (w *vandring) danat() bool { return w.Natt != nil && w.Natt.Danat > 0 }

// nattvy är det sidan får veta om natten.
type nattvy struct {
	Kvar    float64 `json:"kvar"`              // hur mycket som är kvar, 0–1
	Danat   int     `json:"danat,omitempty"`   // takten då djupet dånade
	SkakaMs int     `json:"skakaMs,omitempty"` // hur länge kameran skakar
	Schakt  *[2]int `json:"schakt,omitempty"`  // ljusschaktet
	Vaknat  bool    `json:"vaknat,omitempty"`  // djupet har vaknat, för ljudet (docs/ljudet.md)
}

// nattvy ger nattens vy, eller nil utan natt.
func (l *lobby) nattvy(takt int) *nattvy {
	n := l.vand.Natt
	if n == nil {
		return nil
	}
	return &nattvy{Kvar: 1 - n.del(takt), Danat: n.Danat, SkakaMs: int(l.data.Natten.SkakaSek * 1000), Schakt: n.Schakt, Vaknat: l.vand.Vaknat}
}

// nattRad ger raden under natten med id:t på kvällens språk.
func (d *Data) nattRad(id string) string {
	for _, r := range d.Stamningen.Natten {
		if r.ID == id {
			return r.Text
		}
	}
	return ""
}

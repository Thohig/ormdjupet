package main

// Kontrollen av data/musiken.json, musiken i kod (klient/src/musiken.ts,
// docs/ljudet.md). Spelarsidan har filen inbyggd; Go läser den bara för att
// felen ska synas när programmet startar.

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"djupet/grund"
)

// Musikdata är musiken: instrumenten, ackorden och styckena.
type Musikdata struct {
	Instrument map[string]Musikinstrument `json:"instrument"`
	Ackord     map[string][]string        `json:"ackord"`
	Visan      Musikstycke                `json:"visan"`
	Djupet     struct {
		MellanSek     [2]float64 `json:"mellan_sek"`
		PerNiva       float64    `json:"per_niva"`
		Filter        float64    `json:"filter"`
		PerNivaFilter float64    `json:"per_niva_filter"`
		Styrka        float64    `json:"styrka"`
	} `json:"djupet"`
	Handlaren      Musikstycke            `json:"handlaren"`
	HandlarenRutor int                    `json:"handlaren_rutor"`
	Fraser         map[string]Musikstycke `json:"fraser"`
	Kort           map[string]string      `json:"kort"`
	Jakten         Jakt                   `json:"jakten"`
	// JaktenHjartat spelar i stället när djupet har vaknat och det som sov
	// i hjärtat är efter en (docs/hjartstenen.md, steg 2).
	JaktenHjartat Jakt `json:"jakten_hjartat"`
}

// Jakt är pulsen och trumman under bädden när något jagar.
type Jakt struct {
	Tempo  float64 `json:"tempo"`
	Trumma string  `json:"trumma"`
	Puls   string  `json:"puls"`
	InSek  float64 `json:"in_sek"`
	UtSek  float64 `json:"ut_sek"`
}

// Musikinstrument är en ton (Instrument i klient/src/grund/ljud.ts).
type Musikinstrument struct {
	Vag     string  `json:"vag"`
	Attack  float64 `json:"attack"`
	Slapp   float64 `json:"slapp"`
	Filter  float64 `json:"filter"`
	Vibrato float64 `json:"vibrato"`
	Styrka  float64 `json:"styrka"`
}

// Musikstycke är ett stycke i fraser (Stycke i klient/src/grund/ljud.ts).
type Musikstycke struct {
	Tempo          float64 `json:"tempo"`
	Takt           int     `json:"takt"`
	Melodi         string  `json:"melodi"`
	Bas            string  `json:"bas"`
	Ackompanjemang string  `json:"ackompanjemang"`
	Ordning        string  `json:"ordning"`
	Fraser         []struct {
		Melodi string `json:"melodi"`
		Ackord string `json:"ackord"`
	} `json:"fraser"`
}

var tonnamn = regexp.MustCompile(`^([A-G])(#|b)?([0-8])$`)

// musikFraser är fraserna som spelarsidan spelar med namn (musiken.ts).
var musikFraser = []string{"ny_niva"}

func (d *Data) kontrolleraMusiken(k *grund.Kontroll) {
	const fil = "musiken.json"
	m := d.Musiken
	for _, n := range sorterade(m.Instrument) {
		i := m.Instrument[n]
		if !slices.Contains(tonformer, i.Vag) {
			k.Fel(fil, "instrument %s: vag ska vara en av %v (%q)", n, tonformer, i.Vag)
		}
		if i.Attack < 0 || i.Attack > 5 || i.Slapp < 0 || i.Slapp > 10 || i.Filter < 20 || i.Filter > 20000 || i.Vibrato < 0 || i.Vibrato > 20 || i.Styrka <= 0 || i.Styrka > 1 {
			k.Fel(fil, "instrument %s: attack 0–5, slapp 0–10, filter 20–20000, vibrato 0–20 och styrka 0–1", n)
		}
	}
	for _, n := range sorterade(m.Ackord) {
		if len(m.Ackord[n]) == 0 {
			k.Fel(fil, "ackordet %s har inga toner", n)
		}
		for _, t := range m.Ackord[n] {
			if !tonnamn.MatchString(t) {
				k.Fel(fil, "ackordet %s: %q är inget tonnamn", n, t)
			}
		}
	}
	d.kontrolleraStycke(k, "visan", m.Visan)
	d.kontrolleraStycke(k, "handlaren", m.Handlaren)
	for _, n := range sorterade(m.Fraser) {
		d.kontrolleraStycke(k, "fraser."+n, m.Fraser[n])
	}
	for _, n := range musikFraser {
		if _, ok := m.Fraser[n]; !ok {
			k.Fel(fil, "frasen %s saknas", n)
		}
	}
	for _, bild := range sorterade(m.Kort) {
		if _, ok := m.Fraser[m.Kort[bild]]; !ok {
			k.Fel(fil, "kort %s: frasen %q saknas", bild, m.Kort[bild])
		}
	}
	dj := m.Djupet
	if dj.MellanSek[1] < 10 || dj.MellanSek[0] < dj.MellanSek[1] || dj.PerNiva < 0 || dj.Filter < 100 || dj.PerNivaFilter <= 0 || dj.PerNivaFilter > 1 || dj.Styrka <= 0 || dj.Styrka > 1 {
		k.Fel(fil, "djupet: mellan_sek ska vara minst 10 och falla, per_niva minst 0, filter minst 100, per_niva_filter och styrka 0–1")
	}
	if m.HandlarenRutor < 1 || m.HandlarenRutor > 64 {
		k.Fel(fil, "handlaren_rutor ska vara 1–64 (%d)", m.HandlarenRutor)
	}
	for namn, j := range map[string]Jakt{"jakten": m.Jakten, "jakten_hjartat": m.JaktenHjartat} {
		if j.Tempo < 30 || j.Tempo > 240 || j.InSek <= 0 || j.UtSek <= 0 {
			k.Fel(fil, "%s: tempo 30–240, in_sek och ut_sek över 0", namn)
		}
		for _, n := range []string{j.Trumma, j.Puls} {
			if _, ok := d.Ljuden.Ljud[n]; !ok {
				k.Fel(fil, "%s: ljudet %q saknas i ljuden.json", namn, n)
			}
		}
	}
}

// kontrolleraStycke ser att ett stycke går att spela: tempot, takten,
// instrumenten, tonerna och ackorden, med lika många ackord som takter.
func (d *Data) kontrolleraStycke(k *grund.Kontroll, vad string, s Musikstycke) {
	const fil = "musiken.json"
	m := d.Musiken
	if s.Tempo < 20 || s.Tempo > 240 || s.Takt < 1 || s.Takt > 8 {
		k.Fel(fil, "%s: tempo 20–240 och takt 1–8", vad)
	}
	if s.Ordning != "i_tur" && s.Ordning != "slump" {
		k.Fel(fil, "%s: ordning ska vara i_tur eller slump (%q)", vad, s.Ordning)
	}
	if _, ok := m.Instrument[s.Melodi]; !ok {
		k.Fel(fil, "%s: instrumentet %q saknas", vad, s.Melodi)
	}
	for _, i := range []string{s.Bas, s.Ackompanjemang} {
		if _, ok := m.Instrument[i]; i != "" && !ok {
			k.Fel(fil, "%s: instrumentet %q saknas", vad, i)
		}
	}
	if len(s.Fraser) == 0 {
		k.Fel(fil, "%s har inga fraser", vad)
	}
	for nr, f := range s.Fraser {
		takter := strings.Split(f.Melodi, "|")
		for _, t := range takter {
			for _, del := range strings.Fields(t) {
				namn, l, ok := strings.Cut(del, ":")
				langd, err := strconv.ParseFloat(l, 64)
				if !ok || err != nil || langd <= 0 || (namn != "-" && !tonnamn.MatchString(namn)) {
					k.Fel(fil, "%s, fras %d: %q är ingen ton", vad, nr+1, del)
				}
			}
		}
		if strings.TrimSpace(f.Ackord) == "" {
			continue
		}
		ackord := strings.Split(f.Ackord, "|")
		if len(ackord) != len(takter) {
			k.Fel(fil, "%s, fras %d: %d ackord för %d takter", vad, nr+1, len(ackord), len(takter))
		}
		for _, a := range ackord {
			if _, ok := m.Ackord[strings.TrimSpace(a)]; !ok {
				k.Fel(fil, "%s, fras %d: ackordet %q saknas", vad, nr+1, strings.TrimSpace(a))
			}
		}
	}
}

func sorterade[V any](m map[string]V) []string {
	n := make([]string, 0, len(m))
	for k := range m {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

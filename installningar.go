package main

// Spelledarens inställningar, som sparas till nästa gång: i en fil med den
// lokala servern, och i webbläsaren när spelet körs i skalet.

import (
	"slices"

	"djupet/grund"
)

// maxPlatser är antalet platser en kväll har. Spelet är för en
// (docs/ensam.md), och den andra platsen tas bort i steg 2.
const maxPlatser = 2

// franvaroval är valen för Frånvarande vandrare, i sekunder. 0 betyder att
// AI:n aldrig tar över.
var franvaroval = []int{15, 30, 60, 0}

// sallskapen är valen för Sällskap (docs/sallskapet.md): två människor,
// en människa med AI-kamraten, eller två AI-vandrare. Ensam är borttaget
// (docs/motet.md) och blir AI-kamraten.
var sallskapen = []string{"tva", "ai", "tvaai"}

// Installningar är det spelledaren väljer under Inför nästa vandring.
type Installningar struct {
	// Sallskap är vilka som går ner, ett av sallskapen.
	Sallskap string `json:"sallskap"`
	// AI är det gamla valet för AI-kamraten, 0 eller 1, som bara läses
	// från en sparad fil och blir Sallskap.
	AI       int    `json:"ai,omitempty"`
	Franvaro int    `json:"franvaro"` // sekunder borta innan AI tar över, 0 = aldrig
	Sprak    string `json:"sprak"`    // "sv" eller "en"
	Mote     string `json:"mote"`     // mötesläget: sallan, ibland eller ofta
	// Personlighet är AI-kamratens personlighet, eller slump (ai.go).
	Personlighet string `json:"personlighet"`
	// Natt är nattens längd i minuter (natten.go). Ingen gräns finns bara
	// för simuleringen och proven, med -natt 0.
	Natt int `json:"natt"`
}

var standard = Installningar{Sallskap: "tva", Franvaro: 30, Sprak: grund.Grundsprak, Mote: "ibland", Personlighet: slumpPersonlighet, Natt: 60}

// normalisera håller värdena inom det spelet klarar av.
func (s Installningar) normalisera() Installningar {
	if s.Sallskap == "ensam" {
		s.Sallskap = "ai"
	}
	if !slices.Contains(sallskapen, s.Sallskap) {
		s.Sallskap = standard.Sallskap
		if s.AI > 0 {
			s.Sallskap = "ai"
		}
	}
	s.AI = 0
	ok := false
	for _, v := range franvaroval {
		ok = ok || v == s.Franvaro
	}
	if !ok {
		s.Franvaro = standard.Franvaro
	}
	s.Sprak = sprakEllerSvenska(s.Sprak)
	if !slices.Contains(moteslagen, s.Mote) {
		s.Mote = standard.Mote
	}
	if s.Personlighet == "" {
		s.Personlighet = standard.Personlighet
	}
	if s.Natt <= 0 || s.Natt > 600 {
		s.Natt = standard.Natt
	}
	return s
}

// sallskapMedAI ger sällskapet för -ai: 0, 1 eller 2 AI-vandrare.
func sallskapMedAI(n int) string {
	switch {
	case n >= 2:
		return "tvaai"
	case n == 1:
		return "ai"
	}
	return "tva"
}

// aiAntal är så många AI-vandrare sällskapet har.
func (s Installningar) aiAntal() int {
	switch s.Sallskap {
	case "ai":
		return 1
	case "tvaai":
		return 2
	}
	return 0
}

// sattSallskap låter kvällen och lobbyn följa sällskapet. Anropas med
// låset taget.
func (l *lobby) sattSallskap(k *grund.Kvall, s Installningar) {
	k.SattBaraAI(false)
	k.SattAI(0)
}

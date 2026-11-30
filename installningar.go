package main

// Spelledarens inställningar, som sparas till nästa gång: i en fil med den
// lokala servern, och i webbläsaren när spelet körs i skalet.

import (
	"slices"

	"djupet/grund"
)

// maxPlatser är antalet platser en kväll har: två vandrare.
const maxPlatser = 2

// franvaroval är valen för Frånvarande vandrare, i sekunder. 0 betyder att
// AI:n aldrig tar över.
var franvaroval = []int{15, 30, 60, 0}

// Installningar är det spelledaren väljer under Inför nästa vandring.
type Installningar struct {
	AI       int    `json:"ai"`       // AI-kamraten, 0 eller 1
	Franvaro int    `json:"franvaro"` // sekunder borta innan AI tar över, 0 = aldrig
	Sprak    string `json:"sprak"`    // "sv" eller "en"
	Mote     string `json:"mote"`     // mötesläget: sallan, ibland eller ofta
	// Personlighet är AI-kamratens personlighet, eller slump (ai.go).
	Personlighet string `json:"personlighet"`
	// Natt är nattens längd i minuter, 0 för ingen gräns (natten.go).
	Natt int `json:"natt"`
}

var standard = Installningar{AI: 0, Franvaro: 30, Sprak: grund.Grundsprak, Mote: "ibland", Personlighet: slumpPersonlighet, Natt: 60}

// normalisera håller värdena inom det spelet klarar av. En plats måste
// alltid finnas kvar åt en människa.
func (s Installningar) normalisera() Installningar {
	s.AI = max(0, min(maxPlatser-1, s.AI))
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
	if s.Natt < 0 || s.Natt > 600 {
		s.Natt = standard.Natt
	}
	return s
}

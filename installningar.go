package main

// Inställningarna, som sparas till nästa gång: i en fil med den lokala
// servern, och i webbläsaren när spelet körs i skalet. Spelet är för en
// (docs/ensam.md), så det som gällde den andra och AI:n är borta.

import (
	"djupet/grund"
)

// maxPlatser är antalet platser en kväll har: spelet är för en.
const maxPlatser = 1

// motesStandard är mötesläget generatorn får. Det avgör var den andra
// ingången ligger, som nu bara är en väg upp till.
const motesStandard = "ibland"

// Installningar är det som sparas till nästa vandring.
type Installningar struct {
	Sprak string `json:"sprak"` // "sv"
	// Natt är nattens längd i minuter (natten.go). Ingen gräns finns bara
	// för proven, med -natt 0.
	Natt int `json:"natt"`
	// Niva är nivån vandringen börjar på i skalet, som -niva med den
	// lokala servern. Bara proven sätter den (verktyg/webbprov.mjs), och
	// sidan visar den inte.
	Niva int `json:"niva,omitempty"`
}

var standard = Installningar{Sprak: grund.Grundsprak, Natt: 60}

// normalisera håller värdena inom det spelet klarar av.
func (s Installningar) normalisera() Installningar {
	s.Sprak = sprakEllerSvenska(s.Sprak)
	if s.Natt <= 0 || s.Natt > 600 {
		s.Natt = standard.Natt
	}
	s.Niva = max(1, s.Niva)
	return s
}

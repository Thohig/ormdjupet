package main

import (
	"strings"
	"testing"
)

// TestProvspelaren: provspelaren spelar en kort natt till slutet och
// kommer ner minst en nivå (docs/djupet-och-tyngden.md, steg 3).
func TestProvspelaren(t *testing.T) {
	d := provdata(t, "sv")
	r := provspelaNatt(d, 3, 1, 10, false, 0)
	if r.hur == "" || r.djupast < 2 || r.paNiva[1] == 0 {
		t.Fatalf("provspelaren kom till nivå %d och %s (%+v)", r.djupast, r.hur, r)
	}
	// Med -niva börjar den längre ner.
	if r := provspelaNatt(d, 3, 4, 2, false, 0); r.djupast < 4 || r.paNiva[1] != 0 {
		t.Fatalf("från nivå 4 kom provspelaren till nivå %d, med %d takter överst", r.djupast, r.paNiva[1])
	}
	var ut strings.Builder
	skrivProvspel([]provspelsresultat{r}, &ut, d.Takt.TakterISekunden)
	if !strings.Contains(ut.String(), "dog per 10 minuter") {
		t.Fatalf("utskriften blev %q", ut.String())
	}
}

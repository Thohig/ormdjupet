package main

import (
	"slices"
	"testing"
	"time"
)

// Försmaken har ett tema för varje lager, är likadan för samma frö, och
// visar varelser och fällor som finns i datan.
func TestForsmak(t *testing.T) {
	d, _, err := lasData("", "sv")
	if err != nil {
		t.Fatal(err)
	}
	borja := time.Now()
	a := d.forsmak(11, "ibland", 1)
	tid := time.Since(borja)
	if a == nil || len(a.Teman) != len(d.Lobbyn.Nivaer) {
		t.Fatalf("försmaken har inte ett tema för varje lager: %+v", a)
	}
	t.Logf("frö 11: %v, varelser %v, fällor %v, på %v", a.Teman, a.Varelser, a.Fallor, tid)
	if len(a.Varelser) == 0 || len(a.Fallor) == 0 {
		t.Errorf("inga varelser eller fällor runt trapporna: %+v", a)
	}
	for _, v := range a.Varelser {
		if d.varelsetyp(v) == nil {
			t.Errorf("okänd varelse %q", v)
		}
	}
	// Samma frö i en ny räkning, och ett annat frö.
	forsmakMinne.vy = nil
	b := d.forsmak(11, "ibland", 1)
	if !slices.Equal(a.Teman, b.Teman) || !slices.Equal(a.Varelser, b.Varelser) || !slices.Equal(a.Fallor, b.Fallor) {
		t.Errorf("samma frö gav olika försmak: %+v och %+v", a, b)
	}
	if c := d.forsmak(12, "ibland", 1); c.Fro != 12 {
		t.Errorf("fel frö: %d", c.Fro)
	}
	if d.forsmak(0, "ibland", 1) != nil {
		t.Error("frö 0 ska inte ge någon försmak")
	}
	// Med -niva 7 räknas lagren därifrån: de djupaste temana överst.
	e := d.forsmak(11, "ibland", 7)
	if e.Teman[0] == a.Teman[0] && a.Teman[0] == "salarna" {
		t.Errorf("försmaken från nivå 7 börjar i %s, som från nivå 1", e.Teman[0])
	}
}

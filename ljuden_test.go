package main

import (
	"strings"
	"testing"

	"djupet/grund"
)

// TestLjudenSomSaknas: ett ljud som datan nämner men som saknas i
// ljuden.json, och ett recept som inte går att spela, märks när
// programmet startar (docs/ljudet.md).
func TestLjudenSomSaknas(t *testing.T) {
	d := provdata(t, "sv")
	var k grund.Kontroll
	d.kontrolleraLjuden(&k)
	if err := k.Resultat(); err != nil {
		t.Fatal(err)
	}
	delete(d.Ljuden.Ljud, "pip")
	r := d.Ljuden.Ljud["vas"]
	r.Delar = []Ljuddel{{Typ: "brus", Form: "allpass", Hz: 4200, Langd: 0.9, Styrka: 0.3}}
	d.Ljuden.Ljud["vas"] = r
	var k2 grund.Kontroll
	d.kontrolleraLjuden(&k2)
	err := k2.Resultat()
	if err == nil || !strings.Contains(err.Error(), `"pip"`) || !strings.Contains(err.Error(), "vas, del 1") {
		t.Fatalf("felen märktes inte: %v", err)
	}
}

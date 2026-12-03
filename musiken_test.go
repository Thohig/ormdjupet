package main

import (
	"strings"
	"testing"

	"djupet/grund"
)

// TestMusikensFel: musiken i datan går att spela, och en ton som inte
// finns, ett ackord som saknas och fel antal ackord märks.
func TestMusikensFel(t *testing.T) {
	d := provdata(t, "sv")
	var k grund.Kontroll
	d.kontrolleraMusiken(&k)
	if err := k.Resultat(); err != nil {
		t.Fatal(err)
	}
	v := d.Musiken.Visan
	v.Fraser = append(v.Fraser[:0:0], v.Fraser...)
	v.Fraser[0].Melodi = "H4:1 A4:1 | A4:2"
	v.Fraser[0].Ackord = "Am | Xm | G"
	d.Musiken.Visan = v
	var k2 grund.Kontroll
	d.kontrolleraMusiken(&k2)
	err := k2.Resultat()
	for _, f := range []string{`"H4:1"`, `"Xm"`, "3 ackord för 2 takter"} {
		if err == nil || !strings.Contains(err.Error(), f) {
			t.Fatalf("%s märktes inte: %v", f, err)
		}
	}
}

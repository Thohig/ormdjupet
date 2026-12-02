package main

import (
	"strings"
	"testing"

	"djupet/grund"
)

func TestRadernaFranDjupet(t *testing.T) {
	d := provdata(t, "sv").Stamningen
	for fro := uint64(1); fro <= 20; fro++ {
		forra := ""
		for nr := 1; nr <= 12; nr++ {
			r := d.radFranDjupet(fro, nr)
			if r == "" || r == forra {
				t.Fatalf("frö %d rad %d: %q efter %q", fro, nr, r, forra)
			}
			if r != d.radFranDjupet(fro, nr) {
				t.Fatal("samma frö och nummer gav olika rader")
			}
			forra = r
		}
	}
	// Ingen rad säger vad som finns längst ner.
	for _, sprak := range sprakkoder {
		s := provdata(t, sprak).Stamningen
		for _, r := range append(append([]Stamningstext{}, s.Intro...), s.Djupet...) {
			if l := strings.ToLower(r.Text); strings.Contains(l, "orm") || strings.Contains(l, "snake") || strings.Contains(l, "serpent") {
				t.Fatalf("%s: %q nämner ormar", sprak, r.Text)
			}
		}
	}
}

// TestNedstigningen: spelarsidan får raden från djupet när vandringen
// börjar, men inte när den har pågått en stund.
func TestNedstigningen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Nedstigning != "" })
	if s.NedstigningMs != l.data.Stamningen.NedstigningMs || s.Nedstigning != l.data.Stamningen.radFranDjupet(k.Fro.Nu, 0) {
		t.Fatalf("nedstigningen: %q, %d ms", s.Nedstigning, s.NedstigningMs)
	}
	takter(k, l.data.takter(float64(l.data.Stamningen.NedstigningMs)/1000+4))
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Nedstigning == "" && s.Vandrare != nil })
}

// TestIntrotILobbyn: spelarsidan får introts stycken i lobbyn, men inte
// under vandringen.
func TestIntrotILobbyn(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, true)
	a.skicka(`{"t":"anslut"}`)
	_, s := a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	if len(s.Intro) != len(l.data.Stamningen.Intro) || s.IntroMsPerRad != l.data.Stamningen.IntroMsPerRad || !strings.Contains(s.Intro[0], "\n") {
		t.Fatalf("introt i lobbyn: %d stycken, %d ms", len(s.Intro), s.IntroMsPerRad)
	}
	a.Stang()

	_, _, b, _ := provvandring(t)
	b.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Vandrare != nil && len(s.Intro) == 0 })
}

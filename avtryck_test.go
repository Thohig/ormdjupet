package main

import (
	"bytes"
	"testing"
	"time"

	"djupet/grund"
)

// Samma frö ger samma avtryck i simuleringen som med klockan, som i
// webbläsaren. Takten har sin vanliga längd, eftersom AI:n räknar om
// sekunder till takter med den (Kvall.Takter), så provet går de första
// två sekunderna. Hela vandringen provas i verktyg/froprov.mjs
// (docs/samma-fro.md).
func TestAvtryckMedOchUtanKlocka(t *testing.T) {
	d := provdata(t, "sv")
	const fro = 7
	var sim bytes.Buffer
	if err := simuleraVandringar(d, 1, fro, nil, 2, &sim, "ofta", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	l := nyLobby(d, 2)
	l.mote, l.natt = "ofta", 2
	r := l.regler(0)
	r.BaraAI = true
	k := grund.NyKvall(l, r, fro)
	k.Gor(func() {
		k.SattAI(2)
		if err := k.StartaOmgang(); err != nil {
			t.Fatal(err)
		}
	})
	time.Sleep(2 * time.Second)
	var klocka bytes.Buffer
	k.Gor(func() {
		k.Stang()
		l.avtryck.skriv(&klocka)
	})
	a, b := bytes.Split(sim.Bytes(), []byte("\n")), bytes.Split(klocka.Bytes(), []byte("\n"))
	if len(b) < 10 || len(a) < len(b) {
		t.Fatalf("%d och %d rader", len(a), len(b))
	}
	for i := range b[:len(b)-1] {
		if !bytes.Equal(a[i], b[i]) {
			t.Fatalf("rad %d skiljer:\n%s\n%s", i, a[i], b[i])
		}
	}
}

// En sida som tittar ändrar inte vandringen. Sidans vy räknade om
// sikten, och då såg AI:n annorlunda än i simuleringen (docs/samma-fro.md).
func TestAskadarenAndrarInget(t *testing.T) {
	d := provdata(t, "sv")
	spela := func(titta bool) []uint32 {
		l := nyLobby(d, 1)
		l.mote, l.natt = "ofta", 2
		r := l.regler(0)
		r.BaraAI, r.UtanKlocka = true, true
		k := grund.NyKvall(l, r, 7)
		kl := &grund.Klient{}
		k.Gor(func() {
			k.SattAI(2)
			if err := k.StartaOmgang(); err != nil {
				t.Fatal(err)
			}
			for k.Fas() == grund.FasOmgang {
				if titta {
					if l.tittar == nil {
						l.tittar = map[*grund.Klient]int{}
					}
					l.tittar[kl] = 0
					l.TillstandFor(k, kl)
				}
				k.TaktNu()
			}
		})
		return l.avtryck.Avtryck
	}
	a, b := spela(false), spela(true)
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			t.Fatalf("med en åskådare skiljer sig takt %d", i+1)
		}
	}
	if len(a) != len(b) || len(a) < 100 {
		t.Fatalf("%d och %d takter", len(a), len(b))
	}
}

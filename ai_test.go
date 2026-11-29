package main

import (
	"testing"

	"djupet/grund"
)

func TestAIValjerPersonlighetOchKlass(t *testing.T) {
	d := provdata(t, "sv")
	l := nyLobby(d, 2)
	l.personlighet = "nyfiken"
	pers, klass := l.aiVal(1, 1, map[int]string{0: "magiker"})
	if pers != "nyfiken" || klass != "tjuv" {
		t.Fatalf("den nyfikna blev %s och %s, när människan är Magiker", pers, klass)
	}
	pers, klass = l.aiVal(1, 1, map[int]string{0: "legoknekt"})
	if pers != "nyfiken" || klass != "magiker" {
		t.Fatalf("den nyfikna blev %s och %s", pers, klass)
	}
	// Med slumpen blir det alla tre för olika frön, och samma för samma frö.
	l.personlighet = slumpPersonlighet
	sett := map[string]bool{}
	for fro := uint64(1); fro < 60; fro++ {
		a, _ := l.aiVal(fro, 1, nil)
		b, _ := l.aiVal(fro, 1, nil)
		if a != b {
			t.Fatal("samma frö gav olika personligheter")
		}
		sett[a] = true
	}
	if len(sett) != len(d.AI.Personligheter) {
		t.Fatalf("slumpen gav bara %v", sett)
	}
}

func TestAIKamratenFarSinPersonlighet(t *testing.T) {
	d := provdata(t, "sv")
	nytt := func() grund.Spel {
		l := nyLobby(d, 2)
		l.personlighet = "girig"
		return l
	}
	err := grund.Simulera(nytt, nyLobby(d, 2).regler(30), 2, 1, 5, func(_ int, k *grund.Kvall) {
		l := k.Spel().(*lobby)
		for _, v := range l.vand.V {
			if v.Personlighet != "girig" || v.Klass != "tjuv" {
				t.Fatalf("AI-kamraten blev %q och %q", v.Personlighet, v.Klass)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

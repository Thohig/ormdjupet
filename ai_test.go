package main

import (
	"fmt"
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

func TestAILaserTeckenOchFoljerMed(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		d := l.data
		// Vänta: den står kvar.
		w.Tecken = append(w.Tecken, &tecken{X: v.X, Y: v.Y, Hall: -1, Typ: "vanta", Nr: 1})
		v.sikt = nil
		w.sikten(v, d)
		if o := w.aiTeckenOchMote(k, 0, v, d); o != "sta" || v.aiVantaTill <= k.Takt() {
			t.Errorf("Vänta gav %q", o)
		}
		v.aiVantaTill = 0
		// Fara: den undviker trakten.
		w.Tecken = append(w.Tecken, &tecken{X: v.X, Y: v.Y, Hall: facklaOster, Typ: "fara", Nr: 1, DX: 1})
		w.aiTeckenOchMote(k, 0, v, d)
		if !v.undviker([2]int{v.X + 3, v.Y}) || v.undviker([2]int{v.X + 30, v.Y}) {
			t.Error("Fara undveks inte rätt")
		}
		// Ett tecken läses bara en gång.
		if n := v.AILaste; n != 2 {
			t.Errorf("%d tecken lästa", n)
		}
		// Vid mötet följer den med den andra en stund.
		a := w.V[1]
		a.X, a.Y = v.X+5, v.Y
		v.aiFoljaTill = k.Takt() + 100
		v.aiFoljTakt = -1000
		if o := w.aiTeckenOchMote(k, 0, v, d); o != "m:"+itoa(a.X)+","+itoa(a.Y) {
			t.Errorf("vid mötet gav den %q", o)
		}
	})
}

func TestMagikernBackar(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		g := w.djup.Ingang(0)
		q, _, ok := golvBredvid(w.djup, g)
		if !ok {
			t.Skip("ingen golvruta bredvid ingången")
		}
		v.X, v.Y = g[0], g[1]
		e := &varelse{ID: 5, Typ: "krypare", X: q[0], Y: q[1], Liv: 1, Jagar: 0}
		w.Varelser = append(w.Varelser, e)
		v.Klass = "legoknekt"
		if o := w.aiBacka(0, v, l.data); o != "" {
			t.Errorf("Legoknekten backade: %q", o)
		}
		v.Klass = "magiker"
		o := w.aiBacka(0, v, l.data)
		var x, y int
		if _, err := fmt.Sscanf(o, "m:%d,%d", &x, &y); err != nil || avstand([2]int{x, y}, [2]int{e.X, e.Y}) < 2 {
			t.Errorf("Magikern backade inte bort: %q", o)
		}
	})
}

func TestAIUtforskarMotDenAndra(t *testing.T) {
	d := provdata(t, "sv")
	for _, p := range d.AI.Personligheter {
		v := &vandrare{Personlighet: p.ID, Ingang: [2]int{16, 16}}
		mal := [2]int{116, 16}
		fram := v.kantPoang([2]int{36, 16}, 20, mal, d)
		bak := v.kantPoang([2]int{-4, 16}, 20, mal, d)
		sidan := v.kantPoang([2]int{16, 36}, 20, mal, d)
		if fram >= sidan || sidan >= bak {
			t.Errorf("%s: framåt %d, åt sidan %d, bakåt %d", p.ID, fram, sidan, bak)
		}
		// Åt sidan kostar, så att den inte går ifrån ingångarnas rad.
		if nara := v.kantPoang([2]int{16, 18}, 20, mal, d); nara >= sidan {
			t.Errorf("%s: nära raden %d, långt åt sidan %d", p.ID, nara, sidan)
		}
		// Ligger den andras ingång längre söderut drar den sig dit.
		snett := [2]int{116, 116}
		if mot, ifran := v.kantPoang([2]int{66, 66}, 20, snett, d), v.kantPoang([2]int{66, -34}, 20, snett, d); mot >= ifran {
			t.Errorf("%s: mot den andras ingång %d, ifrån %d", p.ID, mot, ifran)
		}
	}
}

func TestAIGarUtIgenEfterFlykten(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		d := l.data
		v := w.V[0]
		v.Personlighet = "forsiktig"
		v.X, v.Y = v.Ingang[0], v.Ingang[1]
		v.Fackla = d.takter(d.Sikten.Brinntid)
		v.Facklor = 3
		v.AIHem, v.AIFlydde = true, true
		v.AIVande = map[string]int{"flykt": 1}
		plats := &grund.Plats{Nr: 0, AI: true}
		// Med liven kvar att vila tillbaka står den kvar vid ingången.
		v.Liv = v.MaxLiv - 1
		v.Strid = k.Takt()
		if o := w.aiOnskan(k, plats, d); o != "" || !v.AIHem {
			t.Fatalf("med %d av %d liv gav den %q", v.Liv, v.MaxLiv, o)
		}
		// Med alla liv går den ut igen.
		v.Liv = v.MaxLiv
		if o := w.aiOnskan(k, plats, d); o == "upp" || v.AIHem {
			t.Fatalf("med alla liv gav den %q och är på väg hem: %v", o, v.AIHem)
		}
		// Den som har flytt fler gånger än ut_igen går upp.
		v.AIHem, v.AIFlydde = true, true
		v.AIVande["flykt"] = d.AI.UtIgen + 1
		v.Mal, v.vag = nil, nil
		if o := w.aiOnskan(k, plats, d); o != "upp" {
			t.Fatalf("efter %d flykter gav den %q", v.AIVande["flykt"], o)
		}
	})
}

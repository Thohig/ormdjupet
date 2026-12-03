package main

import (
	"math/rand/v2"
	"testing"
)

// TestIglenBaraIDetLevande: iglen lottas bara där ett tema nämner den.
func TestIglenBaraIDetLevande(t *testing.T) {
	d := provdata(t, "sv")
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		if lottaTyp(d.Varelser.Typer, 20, r, map[string]float64{}) == "igel" {
			t.Fatal("iglen lottades utan det levande")
		}
	}
	sett := false
	for range 2000 {
		sett = sett || lottaTyp(d.Varelser.Typer, 20, r, map[string]float64{"igel": 3}) == "igel"
	}
	if !sett {
		t.Fatal("iglen lottades aldrig i det levande")
	}
}

// TestIglenTarFacklan: iglens slag tar facklans tid, inte liv, så länge
// facklan brinner.
func TestIglenTarFacklan(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var e *varelse
	var liv, fackla int
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		d := l.data
		p := rutaISikt(t, l, v, 1)
		e = w.lagVarelse(d, d.varelsetyp("igel"), p)
		e.Syssla, e.Jagar = "", 0
		liv, fackla = v.Liv, v.Fackla
		typ := d.varelsetyp("igel")
		for range 40 {
			e.Slag = -1000
			l.varelsenSlar(k, e, typ)
			if v.Fackla < fackla-d.takter(typ.Fackla)/2 {
				break
			}
			k.TaktNu()
		}
		if v.Liv != liv {
			t.Fatalf("iglen tog liv: %d av %d", v.Liv, liv)
		}
		if v.Fackla >= fackla-d.takter(typ.Fackla)/2 {
			t.Fatalf("iglen tog inget av facklan: %d av %d", v.Fackla, fackla)
		}
	})
}

// TestAndetagetBaraIStrupen: händelsen med varianter sker bara i dem.
func TestAndetagetBaraIStrupen(t *testing.T) {
	d := provdata(t, "sv")
	h := d.Handelser.typ("andetaget")
	if h == nil {
		t.Fatal("andetaget saknas")
	}
	if !h.passar("levande", "strupen") || h.passar("levande", "magen") || h.passar("levande", "") {
		t.Fatal("andetaget passar fel varianter")
	}
	if p := d.Handelser.typ("pulsen"); p == nil || !p.passar("levande", "magen") {
		t.Fatal("pulsen ska ske i hela det levande")
	}
}

// TestMagenFrater: i magens grunda vatten brinner facklan fortare.
func TestMagenFrater(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		dj := w.djup
		v := w.V[0]
		n := dj.n
		band := dj.d.Nivaer.Band
		var vatten [2]int
		hittad := false
		for cy := (dj.d.Nivaer.Max - 1) * band; cy < (dj.d.Nivaer.Max-1)*band+12 && !hittad; cy++ {
			for cx := -6; cx < 6 && !hittad; cx++ {
				c := dj.Chunk(cx, cy)
				if c.Variant != "magen" {
					continue
				}
				for i, r := range c.Rutor {
					if r == rutaGrunt {
						vatten, hittad = [2]int{cx*n + i%n, cy*n + i/n}, true
						break
					}
				}
			}
		}
		if !hittad {
			t.Skip("ingen mage nära")
		}
		v.X, v.Y = vatten[0], vatten[1]
		v.Fackla, v.Brann = 1000, 0
		l.frater(v)
		if v.Fackla >= 1000 {
			t.Fatal("facklan brann inte fortare i magen")
		}
	})
}

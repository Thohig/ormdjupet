package main

import (
	"testing"

	"djupet/grund"
)

// sakerTraff gör att alla slag träffar.
func sakerTraff(l *lobby) {
	l.data.Strid.Traff.Min, l.data.Strid.Traff.Max, l.data.Strid.Traff.Bas = 100, 100, 100
}

func TestStegMotVarelsenArEttSlag(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		sakerTraff(l)
		e = vidVandraren(t, l, 0, 1)
	})
	onska(t, a, k, "g:o")
	for range 60 {
		takter(k, 1)
		if gor(k, func() bool { return e.Liv <= 0 }) {
			break
		}
	}
	if gor(k, func() int { return e.Liv }) > 0 {
		t.Fatal("varelsen dog inte av slagen")
	}
	if gor(k, func() int { return len(l.vand.Hogar) }) == 0 {
		t.Fatal("varelsen tappade inget guld")
	}
	// Vandraren går dit och tar guldet.
	takter(k, 10)
	if v := vandrareNr(k, l, 0); v.Guld == 0 {
		t.Fatal("vandraren tog inte guldet")
	}
}

func TestMagikernSlarPaAvstand(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		sakerTraff(l)
		l.vand.V[0].Klass = "magiker"
		e = vidVandraren(t, l, 0, 3)
	})
	takter(k, 1) // sikten räknas
	onska(t, a, k, "a:999")
	takter(k, 2)
	if gor(k, func() int { return e.Liv }) >= 2 {
		t.Fatal("Magikern träffade inte på avstånd")
	}
	if v := vandrareNr(k, l, 0); v.X != l.vand.djup.Ingang(0)[0] {
		t.Fatal("Magikern gick fram i stället för att slå på avstånd")
	}
}

func TestVandrarenDorOchPackningenLigger(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		sakerTraff(l)
		v := l.vand.V[0]
		v.Liv, v.Guld, v.Facklor = 1, 30, 2
		e := vidVandraren(t, l, 0, 1)
		e.Jagar = 0
	})
	takter(k, 20)
	v := vandrareNr(k, l, 0)
	if !v.Dod {
		t.Fatal("vandraren dog inte")
	}
	var h *hog
	k.Gor(func() {
		for _, x := range l.vand.Hogar {
			if x.Dod == 1 {
				h = x
			}
		}
	})
	if h == nil || h.Guld != 30 || h.Facklor != 2 {
		t.Fatalf("packningen: %+v", h)
	}
	// Medan lågan brinner är den döda ett irrbloss och kvar; sedan inte
	// (vackelsen.go).
	if !gor(k, func() bool { return l.ArKvar(k, k.Plats(0)) && l.vand.V[0].irrbloss() }) {
		t.Fatal("den döda blev inget irrbloss")
	}
	k.Gor(func() { l.vand.V[0].LagaTill = k.Takt() })
	takter(k, 1)
	if gor(k, func() bool { return l.ArKvar(k, k.Plats(0)) }) {
		t.Fatal("den döda är kvar i vandringen när lågan har slocknat")
	}
}

func TestVila(t *testing.T) {
	d := provdata(t, "sv")
	v := &vandrare{Liv: 2, MaxLiv: 4}
	v.vila(d.takter(d.Strid.VilaSek)-1, d, false)
	if v.Liv != 2 {
		t.Fatal("vilan kom för tidigt")
	}
	v.vila(d.takter(d.Strid.VilaSek), d, false)
	if v.Liv != 3 {
		t.Fatal("vilan gav inget liv")
	}
}

func TestTraffchansen(t *testing.T) {
	d := provdata(t, "sv")
	k := grund.NyKvall(nyLobby(d, 1), grund.Regler{}, 5)
	k.Fro.Borja()
	traffar := 0
	for i := range 2000 {
		if d.traffar(k, i, 9, 0) {
			traffar++
		}
	}
	if andel := float64(traffar) / 2000; andel < d.Strid.Traff.Max/100-0.05 || andel > d.Strid.Traff.Max/100+0.05 {
		t.Fatalf("träffade %.2f, taket är %g %%", andel, d.Strid.Traff.Max)
	}
}

// Tjuvens hugg i ryggen (docs/tjuven.md): ett slag mot en varelse som
// inte jagar henne träffar alltid och tar ryggstot liv.
func TestHuggetIRyggen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		l.data.Strid.Traff.Min, l.data.Strid.Traff.Max, l.data.Strid.Traff.Bas = 0, 0, 0 // alla vanliga slag missar
		l.vand.V[0].Klass = "tjuv"
		e = vidVandraren(t, l, 0, 1)
		e.Liv, e.Jagar = 5, -1
	})
	onska(t, a, k, "a:999")
	takter(k, 3)
	ryggstot := int(l.data.klass("tjuv").varde("ryggstot", 0))
	if liv := gor(k, func() int { return e.Liv }); ryggstot < 2 || liv != 5-ryggstot {
		t.Fatalf("varelsen har %d liv efter hugget i ryggen (ryggstot %d)", liv, ryggstot)
	}
	// Nu jagar den henne, och nästa slag är ett vanligt, som missar.
	takter(k, l.data.takter(l.data.klass("tjuv").SlagSek)+1)
	if liv := gor(k, func() int { return e.Liv }); liv != 5-ryggstot {
		t.Fatalf("det andra slaget var också ett hugg i ryggen: %d liv", liv)
	}
}

// Tjuvens undanflykt: en stund efter en träff tar stegen en takt mindre.
func TestUndanflykten(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	k.Gor(func() {
		v := l.vand.V[0]
		v.Klass = "tjuv"
		v.Traffad = k.Takt() + 1 // träffad i takten då hen tar första steget
	})
	tps := l.data.Takt.TakterPerSteg
	onska(t, a, k, "g:n")
	takter(k, 1)
	takter(k, tps-1)
	if v := vandrareNr(k, l, 0); v.Y != start.Y-2 {
		t.Fatalf("efter en träff kom andra steget inte efter %d takter: y %d (från %d)", tps-1, v.Y, start.Y)
	}
}

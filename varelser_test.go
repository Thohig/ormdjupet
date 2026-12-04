package main

import (
	"testing"
)

func TestVarelserFlerLangreBort(t *testing.T) {
	d := provdata(t, "sv")
	nara, langt := 0, 0
	for fro := uint64(1); fro <= 10; fro++ {
		dj := nyttDjup(fro, utanRam(&d.Djupet), "ibland")
		dj.varelser = &d.Varelser
		for _, x := range []int{dj.ingangX[0], dj.ingangX[0] - 1} {
			nara += len(dj.Chunk(x, 0).Varelser)
		}
		langt += len(dj.Chunk(dj.ingangX[0]-8, 6).Varelser) + len(dj.Chunk(dj.ingangX[0]-8, -6).Varelser)
		if len(dj.Chunk(dj.ingangX[0], 0).Varelser) != 0 {
			t.Fatal("varelser i ingångens chunk")
		}
	}
	if langt <= nara {
		t.Fatalf("%d varelser nära och %d långt bort", nara, langt)
	}
}

// vidVandraren väcker varelserna, flyttar den första till en ruta nära
// vandraren och ger den.
func vidVandraren(t *testing.T, l *lobby, nr, dx int) *varelse {
	t.Helper()
	w := l.vand
	v := w.V[nr]
	if !w.djup.Gangbar(v.X+dx, v.Y) {
		t.Skip("ingen golvruta där med det här fröet")
	}
	w.Varelser = append(w.Varelser, &varelse{ID: 999, Typ: "krypare", X: v.X + dx, Y: v.Y, FranX: v.X + dx, FranY: v.Y, Liv: 2, Hem: [2]int{v.X + dx, v.Y}, Jagar: -1, Steg: -1000, Slag: -1000})
	return w.Varelser[len(w.Varelser)-1]
}

func TestVarelsenJagarDenDenSer(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		for _, typ := range l.data.Varelser.Typer {
			if typ.ID == "krypare" {
				typ.Jagar = 1
			}
		}
		e = vidVandraren(t, l, 0, 3)
	})
	// Jagar är en chans per takt; med många takter jagar den.
	for range 200 {
		takter(k, 1)
		if gor(k, func() bool { return e.Jagar == 0 }) {
			break
		}
	}
	if gor(k, func() int { return e.Jagar }) != 0 {
		t.Fatal("varelsen jagar inte vandraren den ser")
	}
	takter(k, 40)
	v := vandrareNr(k, l, 0)
	if a := gor(k, func() int { return avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) }); a != 1 {
		t.Fatalf("varelsen står %d rutor bort, inte bredvid", a)
	}
}

func TestVarelsenSkickasBaraNarDenSyns(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var syns, syns2 int
	k.Gor(func() {
		e := vidVandraren(t, l, 0, 2)
		l.vand.V[0].sikt = nil
		l.vand.sikten(l.vand.V[0], l.data)
		syns = len(l.syndaVarelser(l.vand.V[0], 0))
		e.X += 200 // långt bort
		syns2 = len(l.syndaVarelser(l.vand.V[0], 0))
	})
	if syns == 0 || syns2 != 0 {
		t.Fatalf("varelsen syntes %d gånger nära och %d långt bort", syns, syns2)
	}
}

func TestVarelsernaVaknarNara(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 1)
	var n, avst, rader int
	k.Gor(func() {
		n = len(l.vand.Vakna)
		dj := l.vand.djup
		avst = dj.ingangX[1] - dj.ingangX[0]
		rader = abs(dj.ingangY[1] - dj.ingangY[0])
	})
	// Områdena runt ingångarna delar chunks när ingångarna ligger närmare
	// än ett områdes bredd.
	bredd := 2*chunkRadie + 1
	if want := 2*bredd*bredd - max(0, bredd-avst)*max(0, bredd-rader); n != want {
		t.Fatalf("%d chunkar har vaknat, inte %d (ingångarna %d chunks och %d rader isär)", n, want, avst, rader)
	}
}

// TestVarelsenHor: en varelse som inte jagar hör ett steg inom hor rutor
// gånger ljudet, genom väggarna (docs/botten.md, steg 1).
func TestVarelsenHor(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w, d := l.vand, l.data
		v := w.V[0]
		w.V[1].Steg = -1
		takt := 50
		v.Steg = takt
		hor := int(d.Varelser.Hor)
		e := &varelse{X: v.X + hor, Y: v.Y, Jagar: -1}
		if p, ok := w.horVandrare(e, takt, d); !ok || p != [2]int{v.X, v.Y} {
			t.Fatalf("varelsen %d rutor bort hörde inte steget", hor)
		}
		if _, ok := w.horVandrare(e, takt+1, d); ok {
			t.Fatal("varelsen hörde en vandrare som stod still")
		}
		v.Pa = []foremal{{ID: 1, Typ: "mjuka_stovlar"}}
		if _, ok := w.horVandrare(e, takt, d); ok {
			t.Fatal("varelsen hörde stegen i de mjuka stövlarna")
		}
		v.Pa = []foremal{{ID: 1, Typ: "ringbrynja"}}
		e.X = v.X + 2*hor - 1
		if _, ok := w.horVandrare(e, takt, d); !ok {
			t.Fatal("varelsen hörde inte ringbrynjan")
		}
	})
}

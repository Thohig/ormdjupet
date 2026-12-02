package main

import (
	"testing"

	"djupet/grund"
)

func TestNalarna(t *testing.T) {
	k, l, a, b := provvandring(t)
	onska(t, a, k, "nal:3,4,fara")
	takter(k, 1)
	if n := vandrareNr(k, l, 0).Nalar; len(n) != 1 || n[0] != (nal{3, 4, "fara"}) {
		t.Fatalf("nålen sattes inte: %v", n)
	}
	// En ny nål på samma ruta ersätter den, och en okänd sätts inte.
	onska(t, a, k, "nal:3,4,skatt")
	takter(k, 1)
	onska(t, a, k, "nal:5,5,drake")
	takter(k, 1)
	if n := vandrareNr(k, l, 0).Nalar; len(n) != 1 || n[0].Typ != "skatt" {
		t.Fatalf("nålarna blev %v", n)
	}
	// Den andra får inte nålarna.
	_, s := b.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Takt >= 2 })
	if len(s.Nalar) != 0 {
		t.Fatalf("den andra fick nålarna: %v", s.Nalar)
	}
	_, s = a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Takt >= 2 })
	if len(s.Nalar) != 1 {
		t.Fatalf("den som satte nålen fick den inte: %v", s.Nalar)
	}
	onska(t, a, k, "nal:3,4,-")
	takter(k, 1)
	if n := vandrareNr(k, l, 0).Nalar; len(n) != 0 {
		t.Fatalf("nålen togs inte bort: %v", n)
	}
	// Fler än max sätts inte.
	k.Gor(func() {
		v := l.vand.V[0]
		for i := range l.data.Kartan.Nalar.Max + 5 {
			v.sattNal(nal{i, 0, "mal"}, l.data)
		}
	})
	if n := len(vandrareNr(k, l, 0).Nalar); n != l.data.Kartan.Nalar.Max {
		t.Fatalf("%d nålar, högst %d", n, l.data.Kartan.Nalar.Max)
	}
}

func TestOgiltigaNalar(t *testing.T) {
	for _, o := range []string{"nal:", "nal:1,2", "nal:1,2,", "nal:a,2,fara", "nal:1,2,fara,3"} {
		if _, _, _, ok := tolkaOnskan(o); ok {
			t.Errorf("%q gick igenom", o)
		}
	}
}

func TestUtforskadeChunkarEfterOmladdning(t *testing.T) {
	k, l, _, _ := provvandring(t)
	kl := &grund.Klient{}
	k.Gor(func() {
		v := l.vand.V[0]
		n := l.vand.djup.n
		cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
		langt := chunkNyckel(cx+6, cy)
		v.Sett[langt] = make([]uint64, (n*n+63)/64)
		if ut := l.nyaChunks(kl, v); len(ut) != (2*chunkRadie+1)*(2*chunkRadie+1) {
			t.Errorf("%d chunkar först", len(ut))
		}
		ut := l.nyaChunks(kl, v)
		if len(ut) != 1 || ut[0].CX != cx+6 || ut[0].CY != cy {
			t.Errorf("den utforskade chunken längre bort kom inte: %d chunkar", len(ut))
		}
		if ut := l.nyaChunks(kl, v); len(ut) != 0 {
			t.Errorf("%d chunkar kom igen", len(ut))
		}
	})
}

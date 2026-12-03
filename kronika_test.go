package main

import (
	"testing"

	"djupet/grund"
)

func TestKronikanByggsEnGang(t *testing.T) {
	k, l, a, _ := provvandring(t)
	g := gor(k, func() [2]int { return l.vand.djup.Ingang(0) })
	_, hall, ok := golvBredvid(l.vand.djup, g)
	if !ok {
		t.Skip("ingen golvruta bredvid ingången")
	}
	onska(t, a, k, "g:"+hall)
	takter(k, 4)
	k.Gor(func() {
		v := l.vand.V[0]
		l.kortUr(v, "fackla_hittad")
		l.kortUr(v, "kista", l.radGuld(v, 10))
		if err := l.avsluta(k); err != nil {
			t.Fatal(err)
		}
	})
	c := gor(k, func() *kronika { return l.vand.Kronika })
	if c == nil || len(c.Vandrare) != 2 {
		t.Fatal("krönikan byggdes inte")
	}
	v0 := c.Vandrare[0]
	if len(v0.Vag) == 0 || v0.Namn == "" || v0.Klass == "" {
		t.Fatalf("den första vandraren i krönikan: %+v", v0)
	}
	// Facklans kort är ingen höjdpunkt, kistans är det.
	if len(v0.Hojd) != 1 || v0.Hojd[0].Kort.Slag != "guldet" {
		t.Fatalf("höjdpunkterna blev %+v", v0.Hojd)
	}
	// Den byggs inte om, och den skickas en gång till varje sida.
	k.Gor(func() { l.byggKronika(k) })
	if gor(k, func() *kronika { return l.vand.Kronika }) != c {
		t.Fatal("krönikan byggdes om")
	}
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Kronika != nil })
	if len(s.KronikaChunkar) == 0 {
		t.Fatal("krönikans karta kom inte")
	}
	k.Gor(func() { k.Sand() })
	_, s = a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return true })
	if s.Kronika != nil {
		t.Fatal("krönikan skickades igen")
	}
	// Den finns kvar i bilden.
	var bild []byte
	k.Gor(func() { bild, _ = k.Bild() })
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, provregler(l2), 1)
	k2.Gor(func() {
		if err := k2.Atersta(bild); err != nil {
			t.Fatal(err)
		}
		if l2.vand.Kronika == nil || len(l2.vand.Kronika.Vandrare) != 2 {
			t.Error("krönikan kom inte med i bilden")
		}
	})
}

// TestTalet: talet är guldet gånger 1 + en halv för varje nivå under den
// första, och dubbelt med hjärtstenen (docs/botten.md, steg 6).
func TestTalet(t *testing.T) {
	c := provdata(t, "sv").Kronikan
	for _, f := range []struct {
		guld, niva int
		hjarta     bool
		tal        int
	}{{100, 1, false, 100}, {100, 3, false, 200}, {400, 8, true, 3600}} {
		if got := c.tal(f.guld, f.niva, f.hjarta); got != f.tal {
			t.Fatalf("%d guld på nivå %d: %d, ska vara %d", f.guld, f.niva, got, f.tal)
		}
	}
}

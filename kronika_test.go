package main

import (
	"testing"

	"djupet/grund"
)

func TestNarmastOchKorsningen(t *testing.T) {
	a := &vandrare{Ingang: [2]int{0, 0}}
	b := &vandrare{Ingang: [2]int{40, 0}}
	// a går österut, b västerut en rad längre ner, och båda går över
	// rutan 20,0 med 30 takter emellan.
	for i := 1; i <= 20; i++ {
		a.Vag = append(a.Vag, [3]int{i, 0, i * 3})
	}
	for i := 1; i <= 20; i++ {
		b.Vag = append(b.Vag, [3]int{40 - i, 2, i * 3})
	}
	b.Vag = append(b.Vag, [3]int{20, 1, 63}, [3]int{20, 0, 90})
	h, ok := narmast(a, b, 12)
	if !ok || h.Tal > 2 {
		t.Fatalf("närmast blev %+v", h)
	}
	k, ok := vagarnasKorsning(a, b)
	if !ok || k.X != 20 || k.Y != 0 || k.Tal != 30 {
		t.Fatalf("korsningen blev %+v", k)
	}
	if _, ok := narmast(a, &vandrare{Ingang: [2]int{500, 500}}, 12); ok {
		t.Fatal("två långt ifrån varandra var nära")
	}
	// En som har dött står inte kvar: att b går förbi där a dog är inte
	// att vara nära varandra.
	dod := &vandrare{Ingang: [2]int{19, 0}, Dod: true, DogTakt: 3, Vag: [][3]int{{20, 0, 3}}}
	if h, ok := narmast(dod, b, 12); ok {
		t.Fatalf("b var nära den döda efter döden: %+v", h)
	}
}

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
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() {
		if err := k2.Atersta(bild); err != nil {
			t.Fatal(err)
		}
		if l2.vand.Kronika == nil || len(l2.vand.Kronika.Vandrare) != 2 {
			t.Error("krönikan kom inte med i bilden")
		}
	})
}

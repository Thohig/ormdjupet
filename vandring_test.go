package main

import (
	"strconv"
	"testing"

	"djupet/grund"
)

// provvandring ger en kväll utan klocka med två människor i vandringen.
func provvandring(t *testing.T) (*grund.Kvall, *lobby, *provanslutning, *provanslutning) {
	t.Helper()
	l := nyLobby(provdata(t, "sv"), 2)
	r := l.regler(30)
	r.UtanKlocka = true
	k := grund.NyKvall(l, r, 1)
	a, b := nyAnslutning(), nyAnslutning()
	go k.Betjana(a, true)
	go k.Betjana(b, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	b.skicka(`{"t":"anslut"}`)
	b.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"redo"}`)
	b.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.AllaRedo })
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Stang(); b.Stang() })
	return k, l, a, b
}

func takter(k *grund.Kvall, n int) {
	for range n {
		k.Gor(k.TaktNu)
	}
}

// vandrareNr ger vandraren på plats nr.
func vandrareNr(k *grund.Kvall, l *lobby, nr int) vandrare {
	var v vandrare
	k.Gor(func() { v = *l.vand.V[nr] })
	return v
}

// onska skickar ett önskemål och väntar tills kvällen har tagit emot det:
// anslutningen tar emot ett meddelande i taget, så när pulsen är mottagen
// är önskemålet avgjort.
func onska(t *testing.T, a *provanslutning, _ *grund.Kvall, o string) {
	t.Helper()
	a.skicka(`{"t":"onskan","onskan":"` + o + `"}`)
	a.skicka(`{"t":"puls"}`)
}

func gor[T any](k *grund.Kvall, f func() T) T {
	var v T
	k.Gor(func() { v = f() })
	return v
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestGaNerKraverAttBadaArRedo(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, true)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err == nil {
		t.Fatal("vandringen började fast ingen var redo")
	}
	a.Stang()
}

func TestVandrarnaBorjarVidSinIngang(t *testing.T) {
	k, l, _, _ := provvandring(t)
	y := l.data.Ytan
	for nr := range 2 {
		v := vandrareNr(k, l, nr)
		if [2]int{v.X, v.Y} != y.Ingangar[nr] || v.Ingang != y.Ingangar[nr] {
			t.Fatalf("vandrare %d står på %d,%d", nr, v.X, v.Y)
		}
	}
}

func TestAttGaAtEttHall(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	onska(t, a, k, "g:o")
	tps := l.data.Takt.TakterPerSteg
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.X != start.X+1 || v.FranX != start.X {
		t.Fatalf("första steget kom inte direkt: %d (från %d)", v.X, v.FranX)
	}
	takter(k, tps-1)
	if vandrareNr(k, l, 0).X != start.X+1 {
		t.Fatal("ett steg kom för tidigt")
	}
	takter(k, 1)
	if vandrareNr(k, l, 0).X != start.X+2 {
		t.Fatal("andra steget kom inte efter takter_per_steg")
	}
	onska(t, a, k, "sta")
	takter(k, 3*tps)
	if vandrareNr(k, l, 0).X != start.X+2 {
		t.Fatal("vandraren stannade inte")
	}
}

func TestKantenStopparVandraren(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "g:n")
	takter(k, 40*l.data.Takt.TakterPerSteg)
	if v := vandrareNr(k, l, 0); v.Y != 0 {
		t.Fatalf("vandraren står på rad %d, inte vid kanten", v.Y)
	}
}

func TestAttGaTillEnRuta(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "m:7,4")
	takter(k, 20*l.data.Takt.TakterPerSteg)
	v := vandrareNr(k, l, 0)
	if v.X != 7 || v.Y != 4 || v.Mal != nil {
		t.Fatalf("vandraren står på %d,%d med målet %v", v.X, v.Y, v.Mal)
	}
}

func TestTvaVandrarePaSammaRuta(t *testing.T) {
	k, l, a, b := provvandring(t)
	// Båda går mot samma ruta; den som kommer först står där.
	onska(t, a, k, "m:15,15")
	onska(t, b, k, "m:15,15")
	takter(k, 60*l.data.Takt.TakterPerSteg)
	va, vb := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if va.X == vb.X && va.Y == vb.Y {
		t.Fatalf("båda står på %d,%d", va.X, va.Y)
	}
}

func TestOgiltigaOnskemal(t *testing.T) {
	y := provdata(t, "sv").Ytan
	for _, o := range []string{"", "g:x", "m:", "m:1", "m:-1,2", "m:99,1", "hoppa", "upp ", "m:a,b"} {
		if _, _, _, ok := tolkaOnskan(o, y); ok {
			t.Errorf("%q gick igenom", o)
		}
	}
	for _, o := range []string{"g:n", "g:v", "m:0,0", "m:31,31", "sta", "upp"} {
		if _, _, _, ok := tolkaOnskan(o, y); !ok {
			t.Errorf("%q gick inte igenom", o)
		}
	}
}

func TestGaUppOchSlutet(t *testing.T) {
	k, l, a, b := provvandring(t)
	onska(t, a, k, "upp") // på ingången: går upp
	takter(k, 1)
	if !vandrareNr(k, l, 0).Uppe {
		t.Fatal("a gick inte upp på sin ingång")
	}
	onska(t, b, k, "g:n")
	takter(k, 2*l.data.Takt.TakterPerSteg)
	onska(t, b, k, "upp") // inte på ingången
	takter(k, 1)
	if vandrareNr(k, l, 1).Uppe {
		t.Fatal("b gick upp utan att stå på sin ingång")
	}
	g := l.data.Ytan.Ingangar[1]
	onska(t, b, k, "m:"+itoa(g[0])+","+itoa(g[1]))
	takter(k, 5*l.data.Takt.TakterPerSteg)
	onska(t, b, k, "upp")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s när båda är uppe", gor(k, k.Fas))
	}
	var err error
	k.Gor(func() { err = l.tillLobbyn(k) })
	if err != nil || gor(k, k.Fas) != grund.FasLobby {
		t.Fatal("kvällen kom inte till lobbyn")
	}
}

func TestAvslutaVandringen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var err error
	k.Gor(func() { err = l.avsluta(k) })
	if err != nil || gor(k, k.Fas) != grund.FasSlut {
		t.Fatal("vandringen avslutades inte")
	}
}

// AI-kamraten går ner, vandrar och går upp av sig själv, och samma frö ger
// samma vandring. (En plats måste alltid finnas kvar åt en människa, så
// det blir bara en.)
func TestAIKamraterGarNerOchUpp(t *testing.T) {
	d := provdata(t, "sv")
	kor := func() []string {
		var ut []string
		err := grund.Simulera(func() grund.Spel { return nyLobby(d, 2) }, nyLobby(d, 2).regler(30), 10, 1, 3,
			func(_ int, k *grund.Kvall) {
				l := k.Spel().(*lobby)
				if len(l.vand.V) != 1 {
					t.Fatalf("%d vandrare", len(l.vand.V))
				}
				for nr, v := range l.vand.V {
					if !v.Uppe {
						t.Fatalf("AI-kamrat %d gick inte upp", nr)
					}
				}
				ut = append(ut, itoa(k.Takt()))
			})
		if err != nil {
			t.Fatal(err)
		}
		return ut
	}
	a, b := kor(), kor()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("omgång %d: %s och %s takter", i+1, a[i], b[i])
		}
	}
}

func TestVandringenIBilden(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "g:o")
	takter(k, 4)
	var bild []byte
	var err error
	k.Gor(func() { bild, err = k.Bild() })
	if err != nil {
		t.Fatal(err)
	}
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil {
		t.Fatal(err)
	}
	v, v2 := vandrareNr(k, l, 0), vandrareNr(k2, l2, 0)
	if v.X != v2.X || v.Hall != v2.Hall || v.Steg != v2.Steg {
		t.Fatalf("vandraren följde inte med: %+v och %+v", v, v2)
	}
}

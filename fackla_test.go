package main

import (
	"testing"

	"djupet/grund"
)

func TestFacklanBrinnerNer(t *testing.T) {
	d := provdata(t, "sv")
	s := d.Sikten
	full := d.takter(s.Brinntid)
	v := &vandrare{Fackla: full}
	if v.radie(d) != s.Radie {
		t.Fatalf("en ny fackla lyser %d", v.radie(d))
	}
	v.Fackla = d.takter(s.SlocknarSista) / 2
	if r := v.radie(d); r <= s.RadieSlocknande || r >= s.Radie {
		t.Fatalf("en fackla som håller på att slockna lyser %d", r)
	}
	v.Fackla = 1
	v.branna(d)
	if v.Fackla != 0 || v.radie(d) != s.RadieSlocknad {
		t.Fatal("facklan slocknade inte")
	}
	v.Fackla, v.Facklor = 1, 2
	v.branna(d)
	if v.Fackla != full || v.Facklor != 1 {
		t.Fatal("nästa fackla tändes inte ur packningen")
	}
	v.tand(d)
	if v.Facklor != 0 || v.Fackla != full {
		t.Fatal("att tända en ny gick inte")
	}
	v.tand(d)
	if v.Facklor != 0 {
		t.Fatal("en fackla tändes ur en tom packning")
	}
}

// hitta letar upp något i chunkarna nära ingången.
func hitta(l *lobby, f func(cx, cy int, c *Chunk) ([2]int, bool)) ([2]int, bool) {
	dj := l.vand.djup
	g := dj.Ingang(0)
	gx, gy := golvdiv(g[0], dj.n), golvdiv(g[1], dj.n)
	for cy := gy - 2; cy <= gy+2; cy++ {
		for cx := gx - 2; cx <= gx+2; cx++ {
			if p, ok := f(cx, cy, dj.Chunk(cx, cy)); ok {
				return p, true
			}
		}
	}
	return [2]int{}, false
}

func TestAttTaEnVaggfackla(t *testing.T) {
	k, l, a, _ := provvandring(t)
	n := l.vand.djup.n
	var fackla [2]int
	framfor, ok := hitta(l, func(cx, cy int, c *Chunk) ([2]int, bool) {
		for _, f := range c.Facklor {
			fackla = [2]int{cx*n + f[0], cy*n + f[1]}
			return facklansRuta(fackla[0], fackla[1], f[2]), true
		}
		return [2]int{}, false
	})
	if !ok {
		t.Skip("ingen väggfackla nära ingången med det här fröet")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y = framfor[0], framfor[1]
		v.Fackla = 10
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.Fackla < l.data.takter(l.data.Sikten.Brinntid)-2 {
		t.Fatalf("facklan blev inte full: %d", v.Fackla)
	}
	if !gor(k, func() bool { return l.vand.djup.borta[fackla] }) {
		t.Fatal("väggfacklan sitter kvar")
	}
	// Den tagna facklan följer med i bilden och skickas inte igen.
	var bild []byte
	var err error
	k.Gor(func() { bild, err = k.Bild() })
	if err != nil {
		t.Fatal(err)
	}
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, provregler(l2), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil || !l2.vand.djup.borta[fackla] {
		t.Fatal("den tagna facklan följde inte med i bilden")
	}
}

func TestAttHittaEnFackla(t *testing.T) {
	k, l, _, _ := provvandring(t)
	n := l.vand.djup.n
	p, ok := hitta(l, func(cx, cy int, c *Chunk) ([2]int, bool) {
		for _, f := range c.Losa {
			return [2]int{cx*n + f[0], cy*n + f[1]}, true
		}
		return [2]int{}, false
	})
	if !ok {
		t.Skip("ingen lös fackla nära ingången med det här fröet")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y = p[0], p[1]
	})
	takter(k, 1)
	if v := vandrareNr(k, l, 0); v.Facklor != 1 {
		t.Fatalf("vandraren bär %d facklor", v.Facklor)
	}
	if !gor(k, func() bool { return l.vand.djup.borta[p] }) {
		t.Fatal("facklan ligger kvar")
	}
}

func TestLosaFacklorFinns(t *testing.T) {
	antal := 0
	for fro := uint64(1); fro <= 10; fro++ {
		dj := provdjup(t, fro, "ibland")
		for cy := -3; cy <= 3; cy++ {
			for cx := -8; cx <= 8; cx++ {
				c := dj.Chunk(cx, cy)
				for _, f := range c.Losa {
					antal++
					if c.Rutor[f[1]*dj.n+f[0]] != rutaGolv {
						t.Fatalf("en lös fackla ligger på %c", c.Rutor[f[1]*dj.n+f[0]])
					}
				}
			}
		}
	}
	if antal == 0 {
		t.Fatal("inga lösa facklor")
	}
}

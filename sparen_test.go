package main

import (
	"testing"

	"djupet/grund"
)

// golvBredvid ger en golvruta bredvid p, om det finns någon.
func golvBredvid(dj *Djup, p [2]int) ([2]int, string, bool) {
	for _, h := range []struct {
		hall   string
		dx, dy int
	}{{"o", 1, 0}, {"v", -1, 0}, {"s", 0, 1}, {"n", 0, -1}} {
		q := [2]int{p[0] + h.dx, p[1] + h.dy}
		if gangbar(dj.Ruta(q[0], q[1])) {
			return q, h.hall, true
		}
	}
	return p, "", false
}

func TestFotsparen(t *testing.T) {
	k, l, a, b := provvandring(t)
	g := gor(k, func() [2]int { return l.vand.djup.Ingang(0) })
	_, hall, ok := golvBredvid(l.vand.djup, g)
	if !ok {
		t.Skip("ingen golvruta bredvid ingången")
	}
	onska(t, a, k, "g:"+hall)
	takter(k, 4)
	onska(t, a, k, "sta")
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	f, ok := v.Spar[chunkNyckel(g[0], g[1])]
	if !ok || f.DX+f.DY == 0 {
		t.Fatalf("inget fotspår på ingången: %v", v.Spar)
	}
	// Den andra ser spåret när hen står där, men inte sina egna.
	k.Gor(func() {
		w := l.vand.V[1]
		w.X, w.Y, w.FranX, w.FranY = g[0], g[1], g[0], g[1]
	})
	takter(k, 1)
	tn := gor(k, func() int { return k.Takt() })
	_, s := b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	hittat := false
	for _, sp := range s.Spar {
		hittat = hittat || sp.X == g[0] && sp.Y == g[1] && sp.Nr == 0
	}
	if !hittat {
		t.Fatalf("den andra såg inte spåret: %v", s.Spar)
	}
	_, s = a.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	for _, sp := range s.Spar {
		if sp.Nr == 0 {
			t.Fatalf("vandraren fick sina egna spår: %v", s.Spar)
		}
	}
	// Ett gammalt spår bleknar bort.
	k.Gor(func() {
		grans := l.data.takter(l.data.Sparen.FotsparSek)
		w := l.vand.V[0]
		for key, f := range w.Spar {
			f.Takt -= grans
			w.Spar[key] = f
		}
		l.vand.glomSpar(50*(k.Takt()/50+1), l.data)
	})
	if n := len(vandrareNr(k, l, 0).Spar); n != 0 {
		t.Fatalf("%d gamla spår finns kvar", n)
	}
}

func TestAttSattaUppEnFackla(t *testing.T) {
	k, l, a, _ := provvandring(t)
	// En golvruta nära ingången med en mur utan fackla i norr, och ingen
	// kista eller väggfackla som F tar först.
	var ruta [2]int
	hittad := gor(k, func() bool {
		v := l.vand.V[0]
		for dy := -8; dy <= 8; dy++ {
			for dx := -8; dx <= 8; dx++ {
				x, y := v.Ingang[0]+dx, v.Ingang[1]+dy
				if !gangbar(l.vand.djup.Ruta(x, y)) {
					continue
				}
				v.X, v.Y = x, y
				_, _, kista := l.vand.kistaNara(v)
				_, vagg := l.vand.vaggfackla(v)
				m, ok := l.vand.murForFackla(v)
				if ok && m.Hall == facklaSoder && !kista && !vagg {
					ruta = [2]int{x, y}
					return true
				}
			}
		}
		return false
	})
	if !hittad {
		t.Skip("ingen mur utan fackla nära ingången")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y, v.FranX, v.FranY = ruta[0], ruta[1], ruta[0], ruta[1]
		v.Facklor = 1
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.Facklor != 0 || len(l.vand.Uppsatta) != 1 {
		t.Fatalf("facklan sattes inte upp: %d i packningen, %d uppsatta", v.Facklor, len(l.vand.Uppsatta))
	}
	mur := [2]int{ruta[0], ruta[1] - 1}
	if !gor(k, func() bool { return l.vand.djup.upplyst(ruta[0], ruta[1]) }) {
		t.Fatal("den uppsatta facklan lyser inte")
	}
	// Den finns kvar efter en omladdning, och slocknar när den har brunnit ut.
	var bild []byte
	k.Gor(func() { bild, _ = k.Bild() })
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() {
		if err := k2.Atersta(bild); err != nil {
			t.Fatal(err)
		}
		if !l2.vand.djup.uppsatta[mur] {
			t.Error("den uppsatta facklan lyste inte efter omladdningen")
		}
	})
	k.Gor(func() {
		l.vand.slocknaUppsatta(l.vand.Uppsatta[0].Slocknar)
		if l.vand.djup.uppsatta[mur] {
			t.Error("den uppsatta facklan lyser fortfarande")
		}
	})
}

func TestFallnaVarelserLiggerKvar(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		l.vand.Varelser = append(l.vand.Varelser, &varelse{ID: 99, Typ: "krypare", X: v.X + 1, Y: v.Y, FranX: v.X + 1, FranY: v.Y, Liv: 0, Dog: 1, Jagar: -1})
	})
	takter(k, 200)
	n := gor(k, func() int {
		v := l.vand.V[0]
		return len(l.syndaVarelser(v, k.Takt()))
	})
	if n != 1 {
		t.Fatalf("den fallna varelsen syns inte längre (%d)", n)
	}
}

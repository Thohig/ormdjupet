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
	k2 := grund.NyKvall(l2, provregler(l2), 1)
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

func TestAttLaggaFacklor(t *testing.T) {
	k, l, a, _ := provvandring(t)
	g := gor(k, func() [2]int { return l.vand.djup.Ingang(0) })
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y, v.FranX, v.FranY, v.Facklor = g[0], g[1], g[0], g[1], 1
	})
	// Facklan läggs på golvet, och den som lade den tar den inte genom att
	// stå på den, bara med F.
	onska(t, a, k, "l")
	takter(k, 2)
	if v := vandrareNr(k, l, 0); v.Facklor != 0 || gor(k, func() int { return len(l.vand.Hogar) }) != 1 {
		t.Fatalf("facklan lades inte på golvet: %d kvar", v.Facklor)
	}
	onska(t, a, k, "ta")
	takter(k, 1)
	if v := vandrareNr(k, l, 0); v.Facklor != 1 {
		t.Fatalf("F tog inte tillbaka facklan: %d", v.Facklor)
	}
}

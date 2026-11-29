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

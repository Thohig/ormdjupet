package main

import (
	"testing"

	"djupet/grund"
)

// kortAv ger vandrarens spelkort.
func kortAv(k *grund.Kvall, l *lobby, nr int) []spelkort {
	return gor(k, func() []spelkort { return append([]spelkort{}, l.vand.V[nr].kort...) })
}

func TestKortNarFacklanTas(t *testing.T) {
	k, l, a, b := provvandring(t)
	n := l.vand.djup.n
	framfor, ok := hitta(l, func(cx, cy int, c *Chunk) ([2]int, bool) {
		for _, f := range c.Facklor {
			return facklansRuta(cx*n+f[0], cy*n+f[1], f[2]), true
		}
		return [2]int{}, false
	})
	if !ok {
		t.Skip("ingen väggfackla nära ingången")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y = framfor[0], framfor[1]
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	kort := kortAv(k, l, 0)
	if len(kort) != 1 || kort[0].Slag != "facklan" || kort[0].Rubrik != l.data.Text("kort_fackla_tagen") || kort[0].Nr == 0 {
		t.Fatalf("korten blev %+v", kort)
	}
	if n := len(kortAv(k, l, 1)); n != 0 {
		t.Fatalf("den andra fick %d kort", n)
	}
	tn := gor(k, func() int { return k.Takt() })
	_, s := a.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	if len(s.Kort) != 1 {
		t.Fatalf("sidan fick %d kort", len(s.Kort))
	}
	_, s = b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	if len(s.Kort) != 0 {
		t.Fatal("den andras sida fick kortet")
	}
}

func TestKortenHarEttTak(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		for range kortMax + 3 {
			l.kortUr(l.vand.V[0], "fackla_hittad")
		}
	})
	kort := kortAv(k, l, 0)
	if len(kort) != kortMax || kort[len(kort)-1].Nr != kortMax+3 {
		t.Fatalf("%d kort, det sista nummer %d", len(kort), kort[len(kort)-1].Nr)
	}
	if storForsta("ända") != "Ända" || storForsta("") != "" {
		t.Fatal("storForsta")
	}
}

func TestKortForGuldOchUppe(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		l.vand.Hogar = append(l.vand.Hogar, &hog{X: v.X, Y: v.Y, Guld: 20, Facklor: 1, Dod: 2})
		l.plockaHog(0, v)
	})
	kort := kortAv(k, l, 0)
	if len(kort) != 1 || kort[0].Rubrik != l.data.Text("kort_packningen") || len(kort[0].Rader) != 2 {
		t.Fatalf("packningens kort blev %+v", kort)
	}
	// Vandraren står på sin ingång och går upp.
	onska(t, a, k, "upp")
	takter(k, 1)
	kort = kortAv(k, l, 0)
	sista := kort[len(kort)-1]
	if !sista.Stor || sista.Slag != "uppe" || sista.Rader[0].Text != l.data.Text("rad_uppe", "guld", "20", "niva", "1") {
		t.Fatalf("kortet uppe blev %+v", sista)
	}
}

// TestKortnumretIBilden: numret på korten följer med i bilden, så att
// korten efter en omladdning inte börjar om på 1 (docs/provspelet-5.md).
func TestKortnumretIBilden(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		l.kortUr(v, "fackla_tagen")
		l.kortUr(v, "fackla_tagen")
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		v2 := l2.vand.V[0]
		l2.kortUr(v2, "fackla_tagen")
		if nr := v2.kort[len(v2.kort)-1].Nr; nr != l.kortNr+1 {
			t.Fatalf("kortet efter omladdningen fick nummer %d, inte %d", nr, l.kortNr+1)
		}
	})
}

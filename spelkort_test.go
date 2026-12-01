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

func TestKortForStridOchDod(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		v := l.vand.V[0]
		e := &varelse{ID: 7, Typ: "krypare", X: v.X + 1, Y: v.Y, Liv: 1, Jagar: -1}
		l.vand.Varelser = append(l.vand.Varelser, e)
		l.kortVarelse(v, e, "striden", false, "", l.radLiv(v, 1))
		v.Vackt = true // ingen väckelse, så att döden är det sista kortet
		l.vandrarenDor(k, 0, v, "v:krypare")
	})
	kort := kortAv(k, l, 0)
	if len(kort) != 2 || kort[0].Slag != "striden" || kort[0].Rubrik == "" || !kort[1].Stor || kort[1].Slag != "doden" {
		t.Fatalf("korten blev %+v", kort)
	}
	if kort[0].Rubrik[0] < 'A' || kort[0].Rubrik[0] > 'Z' {
		t.Fatalf("rubriken börjar inte med stor bokstav: %q", kort[0].Rubrik)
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
	if !sista.Stor || sista.Slag != "uppe" || sista.Rader[0].Text != l.data.Text("rad_uppe", "guld", "20") {
		t.Fatalf("kortet uppe blev %+v", sista)
	}
}

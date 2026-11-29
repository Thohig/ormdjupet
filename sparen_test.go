package main

import (
	"strings"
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

func TestAttRistaTecken(t *testing.T) {
	k, l, a, b := provvandring(t)
	onska(t, a, k, "r:fara")
	takter(k, 1)
	n := gor(k, func() int { return len(l.vand.Tecken) })
	if n != 1 {
		t.Fatalf("%d tecken ristades", n)
	}
	// Ett okänt tecken ristas inte, och ett nytt på samma ställe ersätter.
	onska(t, a, k, "r:drake")
	takter(k, 1)
	onska(t, a, k, "r:skatt")
	takter(k, 1)
	te := gor(k, func() tecken { return *l.vand.Tecken[len(l.vand.Tecken)-1] })
	if n := gor(k, func() int { return len(l.vand.Tecken) }); n != 1 || te.Typ != "skatt" {
		t.Fatalf("tecknen blev %d, det sista %q", n, te.Typ)
	}
	// Den andra ser det inte förrän hen ser platsen; då säger loggen till.
	_, s := b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= 2 })
	if len(s.Tecken) != 0 {
		t.Fatalf("den andra fick tecknet utan att se det: %v", s.Tecken)
	}
	k.Gor(func() {
		w, v := l.vand.V[1], l.vand.V[0]
		w.X, w.Y, w.FranX, w.FranY = v.X, v.Y, v.X, v.Y
	})
	takter(k, 1)
	tn := gor(k, func() int { return k.Takt() })
	_, s = b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	if len(s.Tecken) != 1 || s.Tecken[0].Typ != "skatt" {
		t.Fatalf("den andra såg inte tecknet: %v", s.Tecken)
	}
	vantad := l.data.Text("logg_tecken", "text", l.data.teckentyp("skatt").Text)
	finns := false
	for _, rad := range s.Logg {
		finns = finns || rad == vantad
	}
	if !finns {
		t.Fatalf("loggen sa inget om tecknet: %q", s.Logg)
	}
}

func TestAttLaggaOchGeFacklor(t *testing.T) {
	k, l, a, _ := provvandring(t)
	g := gor(k, func() [2]int { return l.vand.djup.Ingang(0) })
	bredvid, _, ok := golvBredvid(l.vand.djup, g)
	if !ok {
		t.Skip("ingen golvruta bredvid ingången")
	}
	k.Gor(func() {
		v, w := l.vand.V[0], l.vand.V[1]
		v.X, v.Y, v.FranX, v.FranY, v.Facklor = g[0], g[1], g[0], g[1], 2
		w.X, w.Y, w.FranX, w.FranY, w.Facklor = bredvid[0], bredvid[1], bredvid[0], bredvid[1], 0
	})
	// Bredvid den andra går facklan till henom.
	onska(t, a, k, "l")
	takter(k, 1)
	if v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1); v.Facklor != 1 || w.Facklor != 1 {
		t.Fatalf("facklan gavs inte: %d och %d", v.Facklor, w.Facklor)
	}
	// Långt ifrån läggs den på golvet, och den som lade den tar den inte
	// genom att stå på den, bara med F.
	k.Gor(func() {
		w := l.vand.V[1]
		w.X, w.Y = l.vand.djup.Ingang(1)[0], l.vand.djup.Ingang(1)[1]
	})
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

func TestLjudGenomVaggarna(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 1)
	hort := func(nr int) int { return gor(k, func() int { return len(l.vand.V[nr].ljud) }) }
	k.Gor(func() {
		v := l.vand.V[0]
		// Ett ljud 20 rutor österut, där vandraren inte ser.
		l.hor(k, "strid", v.X+20, v.Y, 1)
		l.hor(k, "strid", v.X+20, v.Y, 1) // samma håll strax efter hörs inte igen
		l.hor(k, "strid", v.X+200, v.Y, 1)
	})
	if n := hort(0); n != 1 {
		t.Fatalf("vandraren hörde %d ljud", n)
	}
	if n := hort(1); n != 0 {
		t.Fatalf("den andra hörde sitt eget ljud, eller ett långt bort: %d", n)
	}
	l0 := gor(k, func() vandrare { return *l.vand.V[0] })
	if s := l0.ljud[0]; s.Sort != "strid" || s.DX != 20 || s.Styrka <= 0 {
		t.Fatalf("ljudet blev %+v", s)
	}
	rad := gor(k, func() loggrad { return l.logg[len(l.logg)-1] })
	if rad.Ljud != "strid" || rad.Hall != "o" || rad.Till != 1 {
		t.Fatalf("loggen fick %+v", rad)
	}
	for _, f := range []struct {
		dx, dy int
		hall   string
	}{{0, -5, "n"}, {5, 5, "so"}, {-5, 0, "v"}, {-4, -5, "nv"}} {
		if h := vaderstreck(f.dx, f.dy); h != f.hall {
			t.Errorf("%d,%d gav %q, inte %q", f.dx, f.dy, h, f.hall)
		}
	}
}

func TestMotetOchAvritningen(t *testing.T) {
	k, l, a, b := provvandring(t)
	takter(k, 1)
	if gor(k, func() int { return l.vand.Motet }) != 0 {
		t.Fatal("de möttes från början")
	}
	// De står bredvid varandra vid den förstas ingång.
	k.Gor(func() {
		v, w := l.vand.V[0], l.vand.V[1]
		q, _, _ := golvBredvid(l.vand.djup, [2]int{v.X, v.Y})
		w.X, w.Y, w.FranX, w.FranY = q[0], q[1], q[0], q[1]
	})
	takter(k, 1)
	w := vandrareNr(k, l, 1)
	if gor(k, func() int { return l.vand.Motet }) == 0 || len(w.Avritat) == 0 {
		t.Fatal("mötet märktes inte, eller kartorna ritades inte av")
	}
	tn := gor(k, func() int { return k.Takt() })
	_, s := b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn })
	motet := false
	for _, c := range s.Kort {
		motet = motet || c.Slag == "motet" && c.Stor
	}
	if !motet || len(s.Avritat) == 0 {
		t.Fatalf("sidan fick inte mötets kort eller det avritade: %v, %d", s.Kort, len(s.Avritat))
	}
	takter(k, 1)
	_, s = b.vanta(t, func(gv grund.Vy, _ spelarvy) bool { return gv.Takt >= tn+1 })
	if len(s.Avritat) != 0 {
		t.Fatal("det avritade skickades igen")
	}
	_ = a
	// Nära varandra vilar man fortare.
	d := l.data
	v := &vandrare{Liv: 1, MaxLiv: 3}
	halva := d.takter(d.Strid.VilaSek * d.Sparen.VilaTillsammans)
	v.vila(halva, d, false)
	if v.Liv != 1 {
		t.Fatal("ensam vilade man på halva tiden")
	}
	v.vila(halva, d, true)
	if v.Liv != 2 {
		t.Fatal("tillsammans vilade man inte fortare")
	}
}

func TestViskningen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	_ = a
	k.Gor(func() {
		v, w := l.vand.V[0], l.vand.V[1]
		w.X, w.Y, w.FranX, w.FranY = v.X+1, v.Y, v.X, v.Y
		l.vandrarenDor(k, 1, w, "v:krypare")
	})
	takter(k, 1)
	rad := gor(k, func() loggrad {
		for i := len(l.logg) - 1; i >= 0; i-- {
			if l.logg[i].Viskning > 0 {
				return l.logg[i]
			}
		}
		return loggrad{}
	})
	if rad.Viskning != 2 || rad.Till != 1 || rad.Orsak != "v:krypare" || rad.Hall != "o" {
		t.Fatalf("viskningen blev %+v", rad)
	}
	text := l.data.viskText("Ylva", rad)
	if !strings.Contains(text, l.data.varelsetyp("krypare").Namn) || !strings.Contains(text, "Ylva") {
		t.Fatalf("viskningen sa %q", text)
	}
	// Den hörs bara en gång.
	takter(k, 3)
	n := gor(k, func() int {
		n := 0
		for _, r := range l.logg {
			if r.Viskning > 0 {
				n++
			}
		}
		return n
	})
	if n != 1 {
		t.Fatalf("%d viskningar", n)
	}
}

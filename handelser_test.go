package main

import (
	"testing"

	"djupet/grund"
)

// TestHandelsepunkterna: punkterna ligger på golv, aldrig i en ingångschunk,
// passar temat, och en port står framför en gömd port.
func TestHandelsepunkterna(t *testing.T) {
	d := provdata(t, "sv")
	sorter := map[string]int{}
	antal, chunkar := 0, 0
	for fro := uint64(1); fro <= 4; fro++ {
		dj := provdjupMedRummen(t, d, fro)
		dj.handelser = &d.Handelser
		n := dj.n
		for cy := -8; cy <= 8; cy++ {
			for cx := -12; cx <= 12; cx++ {
				c := dj.Chunk(cx, cy)
				chunkar++
				for _, h := range c.Handelser {
					antal++
					typ := d.Handelser.typ(h.Typ)
					sorter[typ.Sort]++
					if dj.arIngang(cx, cy) {
						t.Fatalf("frö %d: en händelse i ingångschunken", fro)
					}
					if c.Rutor[h.Y*n+h.X] != rutaGolv {
						t.Fatalf("frö %d: %s står inte på golv", fro, h.Typ)
					}
					tema := false
					for _, tm := range typ.Teman {
						tema = tema || tm == c.Tema
					}
					if !tema {
						t.Fatalf("frö %d: %s i %s", fro, h.Typ, c.Tema)
					}
					if typ.Sort == "port" && c.Rutor[(h.Y-1)*n+h.X] != rutaDold && c.Rutor[h.Y*n+h.X-1] != rutaDold {
						t.Fatalf("frö %d: %s står inte vid en gömd port", fro, h.Typ)
					}
				}
			}
		}
	}
	for _, s := range handelsesorter {
		if sorter[s] == 0 {
			t.Errorf("sorten %s kom aldrig", s)
		}
	}
	if antal*5 < chunkar || antal*2 > chunkar {
		t.Fatalf("%d händelsepunkter på %d chunks", antal, chunkar)
	}
}

// hittaHandelse ger en händelsepunkt av sorten i djupet, i hela djupet.
func hittaHandelse(t *testing.T, l *lobby, sort string) [2]int {
	t.Helper()
	dj := l.vand.djup
	for r := 0; r < 40; r++ {
		for cy := -r; cy <= r; cy++ {
			for cx := -r; cx <= r; cx++ {
				if max(abs(cx), abs(cy)) != r {
					continue
				}
				for _, h := range dj.Chunk(cx, cy).Handelser {
					if l.data.Handelser.typ(h.Typ).Sort == sort {
						return [2]int{cx*dj.n + h.X, cy*dj.n + h.Y}
					}
				}
			}
		}
	}
	t.Skipf("ingen händelse av sorten %s nära", sort)
	return [2]int{}
}

// TestPortenOppnas: porten blir golv för båda, en gång, och efter en
// omladdning.
func TestPortenOppnas(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var p [2]int
	k.Gor(func() { p = hittaHandelse(t, l, "port") })
	stall(k, l, 0, p)
	takter(k, 2)
	k.Gor(func() {
		w := l.vand
		if !w.Handelser[chunkNyckel(p[0], p[1])] || len(w.Oppnade) != 1 {
			t.Fatalf("porten öppnades inte: %v %v", w.Handelser, w.Oppnade)
		}
		q := w.Oppnade[0]
		if w.djup.Ruta(q[0], q[1]) != rutaGolv {
			t.Fatal("porten är inte golv")
		}
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		if l2.vand.djup.Ruta(q[0], q[1]) != rutaGolv {
			t.Fatal("porten är stängd efter omladdningen")
		}
	})
}

// TestSparetKraverDenAndra: ett spår sker bara när den andra har gått där
// nyss.
func TestSparetKraverDenAndra(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var p [2]int
	k.Gor(func() { p = hittaHandelse(t, l, "spar") })
	stall(k, l, 0, p)
	takter(k, 2)
	nyckel := chunkNyckel(p[0], p[1])
	k.Gor(func() {
		if l.vand.Handelser[nyckel] {
			t.Fatal("spåret skedde utan den andras fotspår")
		}
		b := l.vand.V[1]
		if b.Spar == nil {
			b.Spar = map[string]fotspar{}
		}
		b.Spar[chunkNyckel(p[0]+1, p[1])] = fotspar{Takt: k.Takt()}
	})
	takter(k, 2)
	k.Gor(func() {
		if !l.vand.Handelser[nyckel] {
			t.Fatal("spåret skedde inte med den andras fotspår")
		}
	})
}

// TestSporerna: facklan lyser kortare en stund, och sedan som förut. En
// händelse till inom en minut sker inte.
func TestSporerna(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var p [2]int
	k.Gor(func() { p = hittaHandelse(t, l, "sikt") })
	var fore int
	k.Gor(func() { fore = l.vand.V[0].radie(l.data) })
	stall(k, l, 0, p)
	takter(k, 2)
	k.Gor(func() {
		v := l.vand.V[0]
		if v.Sporer == 0 || v.radie(l.data) >= fore {
			t.Fatalf("sporerna: %d takter, radien %d, förut %d", v.Sporer, v.radie(l.data), fore)
		}
	})
	takter(k, l.data.takter(30))
	k.Gor(func() {
		if v := l.vand.V[0]; v.Sporer != 0 {
			t.Fatalf("sporerna har %d takter kvar", v.Sporer)
		}
	})
	_ = grund.FasOmgang
}

// TestRiktningen: kristallerna klingar mot den andra när hen är nere och
// inte syns, och ljudet kommer från hens håll.
func TestRiktningen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var p, q [2]int
	k.Gor(func() {
		p = hittaHandelse(t, l, "riktning")
		var ok bool
		q, ok = l.vand.djup.golvNara([2]int{p[0] + 40, p[1]}, 20)
		if !ok {
			t.Skip("inget golv för den andra")
		}
	})
	stall(k, l, 1, q)
	stall(k, l, 0, p)
	takter(k, 2)
	k.Gor(func() {
		v := l.vand.V[0]
		if !l.vand.Handelser[chunkNyckel(p[0], p[1])] {
			t.Fatal("kristallerna klingade inte")
		}
		ljud := v.ljud[len(v.ljud)-1]
		if ljud.Sort != "klang" || ljud.DX <= 0 {
			t.Fatalf("ljudet %+v kommer inte från den andra", ljud)
		}
		if rad := l.logg[len(l.logg)-1]; rad.Hall == "" || l.data.handelseText(rad) == "" {
			t.Fatalf("raden %+v saknar hållet", rad)
		}
	})
}

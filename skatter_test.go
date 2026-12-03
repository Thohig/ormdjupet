package main

import "testing"

func TestAttOppnaEnKista(t *testing.T) {
	k, l, a, _ := provvandring(t)
	n := l.vand.djup.n
	var guld int
	kista, ok := hitta(l, func(cx, cy int, c *Chunk) ([2]int, bool) {
		for _, f := range c.Kistor {
			guld = f[2]
			return [2]int{cx*n + f[0], cy*n + f[1]}, true
		}
		return [2]int{}, false
	})
	if !ok {
		t.Skip("ingen kista nära ingången med det här fröet")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.X, v.Y = kista[0], kista[1]
		v.Klass = "vandraren"
		l.vand.Varelser = nil
		l.vand.Vakna = map[string]bool{}
		for x := -10; x <= 10; x++ {
			for y := -10; y <= 10; y++ {
				l.vand.Vakna[chunkNyckel(golvdiv(kista[0], n)+x, golvdiv(kista[1], n)+y)] = true
			}
		}
	})
	onska(t, a, k, "ta")
	takter(k, l.data.OppnaSek(&vandrare{Klass: "vandraren"})+2)
	v := vandrareNr(k, l, 0)
	vantat := int(float64(guld) * l.data.klass("vandraren").varde("kistguld", 1))
	if v.Guld != vantat {
		t.Fatalf("vandraren har %d guld, ville ha %d", v.Guld, vantat)
	}
	if !gor(k, func() bool { return l.vand.djup.borta[kista] }) {
		t.Fatal("kistan står kvar oöppnad")
	}
}

func TestKistorRikareLangreBort(t *testing.T) {
	d := provdata(t, "sv")
	// Längre bort är kistorna rikare. (Hur många det blir beror också på
	// att grottorna, som inte har några rum, är fler längre bort.)
	nara, langt := 0, 0
	for fro := uint64(1); fro <= 20; fro++ {
		dj := nyttDjup(fro, &d.Djupet, "ibland")
		dj.skatter = &d.Skatter
		for _, c := range []*Chunk{dj.Chunk(dj.ingangX[0]-1, 0), dj.Chunk(dj.ingangX[0], 1)} {
			for _, k := range c.Kistor {
				nara = max(nara, k[2])
			}
		}
		for _, c := range []*Chunk{dj.Chunk(dj.ingangX[0]-7, 7), dj.Chunk(dj.ingangX[0]-7, -7)} {
			for _, k := range c.Kistor {
				if k[2] <= 0 {
					t.Fatal("en kista utan guld")
				}
				langt = max(langt, k[2])
			}
		}
	}
	if langt <= nara {
		t.Fatalf("den rikaste kistan nära har %d guld och långt bort %d", nara, langt)
	}
}

package main

import "testing"

// ritadFalla lägger en fälla av typen typ på rutan dx åt öster om
// vandraren 0, i dess chunk.
func ritadFalla(t *testing.T, l *lobby, typ string, dx int, gomd bool) [2]int {
	t.Helper()
	w := l.vand
	v := w.V[0]
	n := w.djup.n
	x, y := v.X+dx, v.Y
	if !w.djup.Gangbar(x, y) {
		t.Skip("ingen golvruta där med det här fröet")
	}
	c := w.djup.Chunk(golvdiv(x, n), golvdiv(y, n))
	c.Fallor = append(c.Fallor, ChunkFalla{typ, x - golvdiv(x, n)*n, y - golvdiv(y, n)*n, gomd})
	return [2]int{x, y}
}

func TestFallanSlarTillEnGang(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() { p = ritadFalla(t, l, "pilar", 1, true) })
	liv := vandrareNr(k, l, 0).Liv
	onska(t, a, k, "g:o")
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.X != p[0] || v.Liv != liv-2 {
		t.Fatalf("vandraren står på %d,%d med %d liv, ville ha %v och %d", v.X, v.Y, v.Liv, p, liv-2)
	}
	if !gor(k, func() bool { return l.vand.Utlosta[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("fällan räknas inte som utlöst")
	}
	// Tillbaka och på igen: inget händer.
	onska(t, a, k, "g:v")
	takter(k, 3)
	onska(t, a, k, "g:o")
	takter(k, 3)
	if vandrareNr(k, l, 0).Liv != liv-2 {
		t.Fatal("fällan slog till två gånger")
	}
}

func TestGomdFallaSynsForstBredvid(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var p [2]int
	k.Gor(func() {
		p = ritadFalla(t, l, "pilar", 2, true)
		l.vand.upptacka(l.vand.V[0], l.data, nil)
	})
	if gor(k, func() bool { return l.vand.V[0].Kanda[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("en gömd fälla två rutor bort syntes")
	}
	// Med ser_fallor 2 (klasser.json) ser hen den på två rutors håll.
	k.Gor(func() {
		l.data.Klasser[0].Varden = map[string]float64{"ser_fallor": 2}
		l.vand.upptacka(l.vand.V[0], l.data, nil)
	})
	if !gor(k, func() bool { return l.vand.V[0].Kanda[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("med ser_fallor 2 syntes inte den gömda fällan")
	}
}

func TestVagenGarRuntKandaFallor(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() {
		p = ritadFalla(t, l, "pilar", 1, false)
		l.vand.upptacka(l.vand.V[0], l.data, nil)
	})
	liv := vandrareNr(k, l, 0).Liv
	v := vandrareNr(k, l, 0)
	onska(t, a, k, "m:"+itoa(v.X+2)+","+itoa(v.Y))
	takter(k, 30)
	w := vandrareNr(k, l, 0)
	if w.Liv != liv || gor(k, func() bool { return l.vand.Utlosta[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("vägen gick genom en fälla vandraren kände till")
	}
}

// TestVagenGarRuntFallanManUpptacker: vägen till målet är uträknad när
// den gömda fällan syns, ett steg innan vandraren skulle kliva på den, och
// vandraren går ändå runt den (docs/provspelet-2.md).
func TestVagenGarRuntFallanManUpptacker(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() { p = ritadFalla(t, l, "pilar", 2, true) })
	liv := vandrareNr(k, l, 0).Liv
	v := vandrareNr(k, l, 0)
	onska(t, a, k, "m:"+itoa(v.X+3)+","+itoa(v.Y))
	takter(k, 30)
	w := vandrareNr(k, l, 0)
	if !gor(k, func() bool { return l.vand.V[0].Kanda[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("vandraren upptäckte aldrig fällan")
	}
	if w.Liv != liv || gor(k, func() bool { return l.vand.Utlosta[chunkNyckel(p[0], p[1])] }) {
		t.Fatal("vandraren gick på en fälla hen just hade upptäckt")
	}
	if w.X != p[0]+1 || w.Y != p[1] {
		t.Fatalf("vandraren står på %d,%d och kom inte fram till %d,%d", w.X, w.Y, p[0]+1, p[1])
	}
}

func TestFallanHallerKvar(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() { ritadFalla(t, l, "fallgaller", 1, false) })
	onska(t, a, k, "g:o")
	takter(k, 1)
	x := vandrareNr(k, l, 0).X
	onska(t, a, k, "g:o")
	takter(k, 10)
	if vandrareNr(k, l, 0).X != x {
		t.Fatal("vandraren gick fast hen satt fast")
	}
}

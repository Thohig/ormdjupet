package main

import "testing"

// nerNara ger en chunk med en trappa ner nära den första ingången.
func nerNara(t *testing.T, dj *Djup) [2]int {
	t.Helper()
	g := dj.Ingang(0)
	gx, gy := golvdiv(g[0], dj.n), golvdiv(g[1], dj.n)
	for r := 1; r <= 20; r++ {
		for cy := gy - r; cy <= gy+r; cy++ {
			for cx := gx - r; cx <= gx+r; cx++ {
				if dj.arNer(cx, cy) {
					return [2]int{cx, cy}
				}
			}
		}
	}
	t.Fatal("ingen trappa ner nära ingången")
	return [2]int{}
}

// TestTrapporna: en trappa ner står mitt i ett ingångsrum, och rakt under
// den, på nästa nivå, står trappan upp, som är en väg upp. Längre ner
// räknas djupet som längre bort.
func TestTrapporna(t *testing.T) {
	d := provdata(t, "sv")
	for fro := uint64(1); fro <= 5; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		c := nerNara(t, dj)
		b := d.Djupet.Nivaer.Band
		under := [2]int{c[0], c[1] + b}
		if !dj.arAnkomst(under[0], under[1]) || dj.arNer(under[0], under[1]) {
			t.Fatalf("frö %d: chunken under trappan ner är ingen trappa upp", fro)
		}
		ner, upp := dj.mitten(c[0], c[1]), dj.mitten(under[0], under[1])
		if dj.Ruta(ner[0], ner[1]) != rutaTrappa || dj.Ruta(upp[0], upp[1]) != rutaTrappa {
			t.Fatalf("frö %d: trapporna står inte mitt i rummen", fro)
		}
		if !dj.nerVid(ner[0], ner[1]) || dj.uppgangVid(upp[0], upp[1]) != uppgangNiva || dj.uppgangVid(ner[0], ner[1]) != "" {
			t.Fatalf("frö %d: trapporna är inte det de ska vara", fro)
		}
		if dj.nivaFor(upp[1]) != dj.nivaFor(ner[1])+1 {
			t.Fatalf("frö %d: trappan upp ligger inte en nivå längre ner", fro)
		}
		if dj.Avstand(under[0], under[1]) <= dj.Avstand(c[0], c[1]) {
			t.Fatalf("frö %d: djupet räknas inte som längre bort längre ner", fro)
		}
		if len(dj.Chunk(under[0], under[1]).Varelser) > 0 {
			t.Fatalf("frö %d: varelser i rummet man kommer ner i", fro)
		}
	}
}

// TestNerOchUpp: N på en trappa ner tar vandraren till trappan upp på
// nästa nivå, och U där tar henom tillbaka.
func TestNerOchUpp(t *testing.T) {
	k, l, a, _ := provvandring(t)
	c := gor(k, func() [2]int { return nerNara(t, l.vand.djup) })
	ner := gor(k, func() [2]int { return l.vand.djup.mitten(c[0], c[1]) })
	stall(k, l, 0, ner)
	onska(t, a, k, "ner")
	takter(k, 2)
	v := vandrareNr(k, l, 0)
	if n := gor(k, func() int { return l.vand.djup.nivaFor(v.Y) }); n != 1 || v.Djupast != 1 {
		t.Fatalf("vandraren är på nivå %d, djupast %d", n, v.Djupast)
	}
	if v.hem() != [2]int{v.X, v.Y} {
		t.Fatal("trappan upp är inte vägen hem")
	}
	onska(t, a, k, "upp")
	takter(k, 2)
	v = vandrareNr(k, l, 0)
	if [2]int{v.X, v.Y} != ner || v.Uppe {
		t.Fatalf("vandraren kom inte tillbaka till trappan ner: %d,%d uppe %v", v.X, v.Y, v.Uppe)
	}
}

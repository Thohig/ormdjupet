package main

import (
	"slices"
	"testing"
)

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
		if dj.Ruta(ner[0], ner[1]) != rutaNer || dj.Ruta(upp[0], upp[1]) != rutaTrappa {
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
	if v.hem(gor(k, func() *Djup { return l.vand.djup })) != [2]int{v.X, v.Y} {
		t.Fatal("trappan upp är inte vägen hem")
	}
	onska(t, a, k, "upp")
	takter(k, 2)
	v = vandrareNr(k, l, 0)
	if [2]int{v.X, v.Y} != ner || v.Uppe {
		t.Fatalf("vandraren kom inte tillbaka till trappan ner: %d,%d uppe %v", v.X, v.Y, v.Uppe)
	}
}

// TestKvarteren: varje kvarter har högst en trappa ner, och ett kvarter
// där en trappa kan stå har en. Ingen trappa ner står där man kommer in
// på en nivå (docs/trapporna.md).
func TestKvarteren(t *testing.T) {
	d := provdata(t, "sv")
	k, b := d.Djupet.Nivaer.Kvarter, d.Djupet.Nivaer.Band
	// Kvarteren gäller som de är på nivåer utan slut; med en ram kommer
	// fler trappor till (TestTratten).
	dd := d.Djupet
	dd.Nivaer.Storlek = nil
	for fro := uint64(1); fro <= 3; fro++ {
		dj := nyttDjup(fro, &dd, motesStandard)
		for niva := 0; niva < 3; niva++ {
			for by := -4; by < 4; by++ {
				for bx := -4; bx < 4; bx++ {
					trappor, kan := 0, false
					for y := by * k; y < by*k+k; y++ {
						for x := bx * k; x < bx*k+k; x++ {
							cy := y + niva*b
							if slices.Contains(dj.nerVidIngang, [2]int{x, cy}) {
								continue // trappan bredvid ingången räknas för sig
							}
							if dj.arNer(x, cy) {
								trappor++
								if dj.arAnkomst(x, cy) {
									t.Fatalf("frö %d: trappa ner där man kommer in, %d,%d", fro, x, cy)
								}
							}
							kan = kan || dj.kanNer(x, cy)
						}
					}
					if trappor > 1 || kan != (trappor == 1) {
						t.Fatalf("frö %d nivå %d: kvarteret %d,%d har %d trappor (kan %v)", fro, niva, bx, by, trappor, kan)
					}
				}
			}
		}
	}
}

// TestTrappanVidIngangen: varje ingång har en trappa ner i en chunk med
// en kant gemensam, och nivån under har trappan upp rakt under den
// (docs/provspelet-6.md, fynd 1).
func TestTrappanVidIngangen(t *testing.T) {
	d := provdata(t, "sv")
	for fro := uint64(1); fro <= 20; fro++ {
		dj := nyttDjup(fro, &d.Djupet, motesStandard)
		if len(dj.nerVidIngang) != 2 {
			t.Fatalf("frö %d: %d trappor vid ingångarna", fro, len(dj.nerVidIngang))
		}
		for i, c := range dj.nerVidIngang {
			if abs(c[0]-dj.ingangX[i])+abs(c[1]-dj.ingangY[i]) != 1 || !dj.arNer(c[0], c[1]) || !dj.arIngang(c[0], c[1]) {
				t.Fatalf("frö %d: trappan %v ligger inte bredvid ingången %d", fro, c, i)
			}
			under := c[1] + d.Djupet.Nivaer.Band
			if !dj.arAnkomst(c[0], under) || dj.arNer(c[0], under) {
				t.Fatalf("frö %d: ingen trappa upp under %v", fro, c)
			}
		}
	}
}

// TestDraget: nära en trappa ner hen inte har sett känner vandraren
// draget en gång, från den närmaste och bara från en i taget, med
// väderstrecket mot trappan.
func TestDraget(t *testing.T) {
	k, l, _, _ := provvandring(t)
	c := gor(k, func() [2]int { return nerNara(t, l.vand.djup) })
	ner := gor(k, func() [2]int { return l.vand.djup.mitten(c[0], c[1]) })
	n := gor(k, func() int { return l.vand.djup.n })
	stall(k, l, 0, [2]int{ner[0] - n, ner[1]})
	gor(k, func() bool {
		v := l.vand.V[0]
		v.Nertrappor, v.Drag = nil, nil
		l.kannDraget(0, v)
		l.kannDraget(0, v)
		return true
	})
	v := vandrareNr(k, l, 0)
	if len(v.Drag) != 1 || v.Drag[0] != ner {
		t.Fatalf("draget från trappan %v känns inte en gång: %v", ner, v.Drag)
	}
	rader := gor(k, func() int {
		r := 0
		for _, g := range l.logg {
			if g.Key == "logg_drag" && len(g.Vars) == 2 && g.Vars[1] == l.data.Text("hall_o") {
				r++
			}
		}
		return r
	})
	if rader != 1 {
		t.Fatalf("%d rader om draget från öster", rader)
	}
}

// TestDragetIgen: den som går ifrån trappan efter draget känner det igen,
// en gång för varje drag_igen chunks, och den kalla pilen pekar dit en
// stund (docs/provspelet-6.md, fynd 1).
func TestDragetIgen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	c := gor(k, func() [2]int { return nerNara(t, l.vand.djup) })
	ner := gor(k, func() [2]int { return l.vand.djup.mitten(c[0], c[1]) })
	n := gor(k, func() int { return l.vand.djup.n })
	igen := func() int {
		r := 0
		for _, g := range l.logg {
			if g.Key == "logg_drag_igen" {
				r++
			}
		}
		return r
	}
	rader := gor(k, func() []int {
		v := l.vand.V[0]
		v.Nertrappor, v.Drag = nil, nil
		v.X, v.Y = ner[0]-n, ner[1]
		l.kannDraget(0, v)
		ut := []int{igen()}
		// Ett steg bort räcker inte.
		v.X -= n / 2
		l.kannDraget(0, v)
		ut = append(ut, igen())
		// Två chunks bort, längre från trappan.
		v.X = ner[0] - 3*n
		l.kannDraget(0, v)
		l.kannDraget(0, v)
		return append(ut, igen())
	})
	if rader[0] != 0 || rader[1] != 0 || rader[2] != 1 {
		t.Fatalf("draget kändes igen %v gånger, inte 0, 0, 1", rader)
	}
	v := vandrareNr(k, l, 0)
	if v.DragFran != [2]int{c[0] - 3, c[1]} {
		t.Fatalf("draget kändes igen från %v", v.DragFran)
	}
}

// TestVaderstreck: de åtta väderstrecken, med y söderut.
func TestVaderstreck(t *testing.T) {
	for _, f := range []struct {
		dx, dy int
		ut     string
	}{{0, -5, "n"}, {5, -5, "no"}, {5, 0, "o"}, {4, 5, "so"}, {0, 3, "s"}, {-3, 3, "sv"}, {-9, 1, "v"}, {-2, -2, "nv"}} {
		if g := vaderstreck(f.dx, f.dy); g != f.ut {
			t.Errorf("%d,%d ger %s, inte %s", f.dx, f.dy, g, f.ut)
		}
	}
}

// TestBorjaPaNiva: med -niva börjar vandraren vid trappan upp på nivån,
// med trapporna upp på vägen hem (docs/djupet-och-tyngden.md, steg 3).
func TestBorjaPaNiva(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		if !w.borjaPa(v, 4, 0) {
			t.Fatal("vandraren kom inte ner till nivå 5")
		}
		if n := w.djup.nivaFor(v.Y); n != 4 || v.Borjan != 4 || v.Djupast != 4 {
			t.Fatalf("på nivå %d, började på %d, djupast %d", n+1, v.Borjan+1, v.Djupast+1)
		}
		if !w.djup.nivatrappaVid(v.X, v.Y) || !w.djup.Gangbar(v.X, v.Y) {
			t.Fatal("vandraren står inte på trappan upp")
		}
		if len(v.Uppgangar) < 4 {
			t.Fatalf("vandraren känner %d vägar upp, inte trapporna på varje nivå", len(v.Uppgangar))
		}
		// Varje trappa upp leder till en trappa ner på nivån ovanför.
		for _, p := range v.Uppgangar[len(v.Uppgangar)-4:] {
			if !w.djup.nivatrappaVid(p[0], p[1]) || !w.djup.nerVid(p[0], p[1]-w.djup.d.Nivaer.Band*w.djup.n) {
				t.Fatalf("%v är ingen trappa upp under en trappa ner", p)
			}
		}
	})
}

package main

import "testing"

// TestVattnet: tjärnarna finns i grottorna, ligger aldrig vid kanten, och
// inget läggs i vattnet.
func TestVattnet(t *testing.T) {
	grunt, djupt := 0, 0
	for fro := uint64(1); fro <= 8; fro++ {
		dj := provdjup(t, fro, "ibland")
		n := dj.n
		for cy := -10; cy <= 10; cy++ {
			for cx := -10; cx <= 10; cx++ {
				c := dj.Chunk(cx, cy)
				vatten := func(x, y int) bool {
					r := c.Rutor[y*n+x]
					return r == rutaGrunt || r == rutaDjupt
				}
				for i, r := range c.Rutor {
					x, y := i%n, i/n
					switch r {
					case rutaGrunt:
						grunt++
					case rutaDjupt:
						djupt++
					default:
						continue
					}
					if x < 2 || y < 2 || x >= n-2 || y >= n-2 {
						t.Fatalf("frö %d, chunk %d,%d: vatten vid kanten (%d,%d)", fro, cx, cy, x, y)
					}
				}
				for _, k := range c.Kistor {
					if vatten(k[0], k[1]) {
						t.Fatal("en kista står i vattnet")
					}
				}
				for _, l := range c.Losa {
					if vatten(l[0], l[1]) {
						t.Fatal("en lös fackla ligger i vattnet")
					}
				}
				for _, f := range c.Fallor {
					if vatten(f.X, f.Y) {
						t.Fatal("en fälla ligger i vattnet")
					}
				}
				for _, e := range c.Varelser {
					if vatten(e.X, e.Y) {
						t.Fatal("en varelse börjar i vattnet")
					}
				}
				for _, d := range c.Dekor {
					if vatten(d.X, d.Y) {
						t.Fatalf("dekoren %s ligger i vattnet", d.Typ)
					}
				}
			}
		}
	}
	if grunt == 0 || djupt == 0 {
		t.Fatalf("grunt vatten %d rutor, djupt %d", grunt, djupt)
	}
}

func TestVattnetSkymmerInteOchDjuptGarInteAttGaI(t *testing.T) {
	if skymmer(rutaGrunt) || skymmer(rutaDjupt) {
		t.Fatal("vattnet skymmer sikten")
	}
	if !gangbar(rutaGrunt) || gangbar(rutaDjupt) {
		t.Fatal("man ska kunna gå i grunt vatten men inte i djupt")
	}
}

// grundRuta gör rutan (x, y) till grunt vatten.
func grundRuta(dj *Djup, x, y int) {
	n := dj.n
	c := dj.Chunk(golvdiv(x, n), golvdiv(y, n))
	c.Rutor[(y-golvdiv(y, n)*n)*n+x-golvdiv(x, n)*n] = rutaGrunt
}

func TestStegenIVattnetTarDubbeltSaLang(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var start [2]int
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		start = [2]int{v.X, v.Y}
		for dx := 1; dx <= 2; dx++ {
			if !l.vand.djup.Gangbar(v.X+dx, v.Y) {
				t.Skip("ingen golvruta österut med det här fröet")
			}
			grundRuta(l.vand.djup, v.X+dx, v.Y)
		}
	})
	onska(t, a, k, "g:o")
	tps := l.data.Takt.TakterPerSteg
	// Det första steget, ut i vattnet, glider dubbelt så långsamt.
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.X != start[0]+1 || v.StegTakter != 2*tps {
		t.Fatalf("efter steget ut i vattnet: x %d (från %d), %d takter", v.X, start[0], v.StegTakter)
	}
	// Nästa steg väntar dubbelt så länge.
	takter(k, 2*tps-1)
	if v := vandrareNr(k, l, 0); v.X != start[0]+1 {
		t.Fatalf("tog nästa steg i vattnet efter %d takter", 2*tps-1)
	}
	takter(k, 1)
	if v := vandrareNr(k, l, 0); v.X != start[0]+2 {
		t.Fatalf("tog inte nästa steg i vattnet efter %d takter (x %d)", 2*tps, v.X)
	}
}

func TestVagenGarRuntVattnet(t *testing.T) {
	dj := provdjup(t, 4, "ibland")
	// En rak gång av golv i en provchunk: tre rutor vatten mitt på, och en
	// omväg på två rutor runt.
	c := dj.Chunk(40, 40)
	n := dj.n
	for i := range c.Rutor {
		c.Rutor[i] = rutaVagg
	}
	satt := func(x, y int, r byte) { c.Rutor[y*n+x] = r }
	for x := 2; x <= 12; x++ {
		satt(x, 10, rutaGolv)
		satt(x, 9, rutaGolv)
	}
	for x := 6; x <= 8; x++ {
		satt(x, 10, rutaGrunt)
	}
	ox, oy := 40*n, 40*n
	vag, ok := dj.vagen([2]int{ox + 2, oy + 10}, [2]int{ox + 12, oy + 10})
	if !ok {
		t.Fatal("ingen väg")
	}
	for _, p := range vag {
		if dj.IVatten(p[0], p[1]) {
			t.Fatalf("vägen gick genom vattnet: %v", vag)
		}
	}
}

func TestIngaFotsparIVattnet(t *testing.T) {
	dj := provdjup(t, 4, "ibland")
	g := dj.Ingang(0)
	v := &vandrare{X: g[0] + 1, Y: g[1], FranX: g[0], FranY: g[1]}
	grundRuta(dj, g[0], g[1])
	v.laggSpar(10, dj)
	if len(v.Spar) != 0 {
		t.Fatal("ett fotspår i vattnet")
	}
}

// TestKlyftorna: sprickorna och schakten finns, ligger aldrig vid kanten,
// och inget läggs på dem. Att allt ändå hänger ihop provar
// TestAllaRutorHangerIhop.
func TestKlyftorna(t *testing.T) {
	per := map[string]int{}
	for fro := uint64(1); fro <= 8; fro++ {
		dj := provdjup(t, fro, "ibland")
		n := dj.n
		for cy := -10; cy <= 10; cy++ {
			for cx := -10; cx <= 10; cx++ {
				c := dj.Chunk(cx, cy)
				klyfta := func(x, y int) bool { return c.Rutor[y*n+x] == rutaKlyfta }
				for i, r := range c.Rutor {
					if r != rutaKlyfta {
						continue
					}
					per[c.Tema]++
					if x, y := i%n, i/n; x < 2 || y < 2 || x >= n-2 || y >= n-2 {
						t.Fatalf("frö %d, chunk %d,%d: klyfta vid kanten (%d,%d)", fro, cx, cy, x, y)
					}
				}
				for _, k := range c.Kistor {
					if klyfta(k[0], k[1]) {
						t.Fatal("en kista står i en klyfta")
					}
				}
				for _, l := range c.Losa {
					if klyfta(l[0], l[1]) {
						t.Fatal("en lös fackla ligger i en klyfta")
					}
				}
				for _, f := range c.Fallor {
					if klyfta(f.X, f.Y) {
						t.Fatal("en fälla ligger i en klyfta")
					}
				}
				for _, e := range c.Varelser {
					if klyfta(e.X, e.Y) {
						t.Fatal("en varelse börjar i en klyfta")
					}
				}
				for _, d := range c.Dekor {
					if klyfta(d.X, d.Y) {
						t.Fatalf("dekoren %s ligger i en klyfta", d.Typ)
					}
				}
			}
		}
	}
	for _, tema := range []string{"grottorna", "svampdjupet", "gruvan"} {
		if per[tema] == 0 {
			t.Fatalf("inga klyftor i %s: %v", tema, per)
		}
	}
	if per["salarna"] > 0 || per["kryptorna"] > 0 {
		t.Fatalf("klyftor där temat inte har några: %v", per)
	}
}

func TestManSerOverKlyftan(t *testing.T) {
	if skymmer(rutaKlyfta) || gangbar(rutaKlyfta) {
		t.Fatal("klyftan ska inte gå att gå över men inte skymma")
	}
	dj := provdjup(t, 4, "ibland")
	c := dj.Chunk(40, 40)
	n := dj.n
	for i := range c.Rutor {
		c.Rutor[i] = rutaVagg
	}
	for x := 2; x <= 12; x++ {
		c.Rutor[10*n+x] = rutaGolv
	}
	c.Rutor[10*n+7] = rutaKlyfta
	ox, oy := 40*n, 40*n
	sag := false
	dj.synfalt(ox+3, oy+10, 10, func(x, y int) {
		if x == ox+11 && y == oy+10 {
			sag = true
		}
	})
	if !sag {
		t.Fatal("man ser inte över klyftan")
	}
	if _, ok := dj.vagen([2]int{ox + 3, oy + 10}, [2]int{ox + 11, oy + 10}); ok {
		t.Fatal("vägen gick över klyftan")
	}
}

// skenVid sätter en kristall på muren norr om rutan (x, y), som lyser ner
// mot den, och glömmer det djupet har räknat om ljuset.
func skenVid(dj *Djup, x, y int) {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y-1, n)
	c := dj.Chunk(cx, cy)
	c.Rutor[(y-1-cy*n)*n+x-cx*n] = rutaVagg
	c.Dekor = append(c.Dekor, ChunkDekor{X: x - cx*n, Y: y - 1 - cy*n, Hog: true, Hall: facklaSoder, Typ: "kristall", Lyser: 2})
	dj.sken, dj.upplysta = nil, nil
}

func TestSkenetLyserUpp(t *testing.T) {
	dj := provdjup(t, 4, "ibland")
	g := dj.Ingang(0)
	if dj.iSken(g[0], g[1]) {
		t.Fatal("ingången ligger i ett sken från början")
	}
	skenVid(dj, g[0], g[1])
	if !dj.iSken(g[0], g[1]) || !dj.upplyst(g[0], g[1]) {
		t.Fatal("rutan framför kristallen är inte upplyst")
	}
	if dj.iSken(g[0], g[1]+4) {
		t.Fatal("skenet når fyra rutor bort med radien 2")
	}
}

// TestVarelsernaSerIDetLysande: en vandrare utan fackla syns bara på nära
// håll, utom i ett sken.
func TestVarelsernaSerIDetLysande(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		v.Fackla = 0
		e := vidVandraren(t, l, 0, 3)
		typ := l.data.varelsetyp(e.Typ)
		if l.vand.serVandrare(e, typ, l.data) != -1 {
			t.Fatal("varelsen såg vandraren utan fackla tre rutor bort")
		}
		skenVid(l.vand.djup, v.X, v.Y)
		if l.vand.serVandrare(e, typ, l.data) != 0 {
			t.Fatal("varelsen såg inte vandraren i skenet")
		}
	})
}

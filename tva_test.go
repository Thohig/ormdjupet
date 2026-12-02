package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

// tvaDjup bygger djupet för fröet med det som kräver två och kistorna.
func tvaDjup(d *Data, fro uint64, mote string) *Djup {
	dj := nyttDjup(fro, &d.Djupet, mote)
	dj.skatter, dj.foremal, dj.tva = &d.Skatter, &d.Foremal, &d.Tva
	dj.rummen, dj.platser, dj.handelser = &d.Rummen, &d.Platser, &d.Handelser
	return dj
}

// allaTva ger det som kräver två i chunkarna mellan ingångarna, med
// chunkarna.
func allaTva(dj *Djup) []*Chunk {
	var ut []*Chunk
	cx0, cy0, cx1, cy1 := dj.kartomrade(2)
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			if c := dj.Chunk(cx, cy); c.Tva != nil {
				ut = append(ut, c)
			}
		}
	}
	return ut
}

func TestDetSomKraverTvaLaggsUt(t *testing.T) {
	d := provdata(t, "sv")
	antal, sorter := 0, map[string]int{}
	const froer = 40
	for fro := uint64(1); fro <= froer; fro++ {
		dj := tvaDjup(d, fro, "ibland")
		igen := tvaDjup(d, fro, "ibland")
		for _, c := range allaTva(dj) {
			antal++
			sorter[c.Tva.Sort]++
			n := dj.n
			if !dj.naraLinjen(c.CX, c.CY, d.Tva.Linjen) {
				t.Fatalf("fröet %d: chunken %d,%d ligger inte nära linjen", fro, c.CX, c.CY)
			}
			// Samma frö ger samma.
			if c2 := igen.Chunk(c.CX, c.CY); !reflect.DeepEqual(c.Tva, c2.Tva) || string(c.Rutor) != string(c2.Rutor) {
				t.Fatalf("fröet %d: chunken %d,%d blev olika", fro, c.CX, c.CY)
			}
			if c.Tva.Sort == tvaTvilling {
				if c.Rutor[c.Tva.Y*n+c.Tva.X] != rutaGolv {
					t.Fatalf("fröet %d: tvillingkistan står inte på golv", fro)
				}
				continue
			}
			if r := c.Rutor[c.Tva.Y*n+c.Tva.X]; r != rutaTungt {
				t.Fatalf("fröet %d: gallret är %q", fro, r)
			}
			// Kammaren når man bara genom gallret.
			k := c.Tva.Kammare
			inne := func(x, y int) bool { return x >= k[0] && y >= k[1] && x <= k[2] && y <= k[3] }
			kistor := 0
			for y := k[1]; y <= k[3]; y++ {
				for x := k[0]; x <= k[2]; x++ {
					if c.Rutor[y*n+x] != rutaGolv {
						t.Fatalf("fröet %d: kammaren har %q", fro, c.Rutor[y*n+x])
					}
					for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						qx, qy := x+h[0], y+h[1]
						if !inne(qx, qy) && gangbar(c.Rutor[qy*n+qx]) {
							t.Fatalf("fröet %d: kammaren har en öppning vid %d,%d", fro, qx, qy)
						}
					}
				}
			}
			for _, kista := range c.Kistor {
				if inne(kista[0], kista[1]) {
					kistor++
				}
			}
			vill := map[string]int{tvaPlatta: 1, tvaSpakar: 2}[c.Tva.Sort]
			if kistor != vill {
				t.Fatalf("fröet %d: %d kistor i kammaren för %s", fro, kistor, c.Tva.Sort)
			}
			switch c.Tva.Sort {
			case tvaPlatta:
				if p := c.Tva.Platta; c.Rutor[p[1]*n+p[0]] != rutaGolv {
					t.Fatalf("fröet %d: plattan ligger inte på golv", fro)
				}
			case tvaSpakar:
				a, b := c.Tva.Spakar[0], c.Tva.Spakar[1]
				if c.Rutor[a[1]*n+a[0]] != rutaGolv || c.Rutor[b[1]*n+b[0]] != rutaGolv {
					t.Fatalf("fröet %d: en spak står inte på golv", fro)
				}
				bb := &bygget{n: n, rutor: c.Rutor}
				if bb.friSikt(a, b) {
					t.Fatalf("fröet %d: spakarna ser varandra", fro)
				}
			}
		}
	}
	snitt := float64(antal) / froer
	t.Logf("%.1f per natt: %v", snitt, sorter)
	if snitt < 1 || snitt > 10 {
		t.Fatalf("%.1f per natt", snitt)
	}
	for _, s := range tvaSorter {
		if sorter[s] == 0 {
			t.Fatalf("ingen %s på %d frön", s, froer)
		}
	}
}

// tvaHar lägger det som kräver två i chunken där vandraren på platsen nr
// står, med rutorna i hela djupet.
func tvaHar(l *lobby, nr int, t ChunkTva) *Chunk {
	v := l.vand.V[nr]
	dj := l.vand.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	c := dj.Chunk(cx, cy)
	ox, oy := cx*n, cy*n
	t.X, t.Y = t.X-ox, t.Y-oy
	t.Platta = [2]int{t.Platta[0] - ox, t.Platta[1] - oy}
	t.Kammare = [4]int{t.Kammare[0] - ox, t.Kammare[1] - oy, t.Kammare[2] - ox, t.Kammare[3] - oy}
	for i := range t.Spakar {
		t.Spakar[i] = [2]int{t.Spakar[i][0] - ox, t.Spakar[i][1] - oy}
	}
	c.Tva = &t
	return c
}

// flytta ställer vandraren på rutan.
func flytta(v *vandrare, x, y int) {
	v.X, v.Y, v.FranX, v.FranY = x, y, x, y
	v.Mal, v.Hall = nil, ""
}

func TestPlattanHallerGalletOppet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var q [2]int
	k.Gor(func() {
		lugn(l)
		v, w := l.vand.V[0], l.vand.V[1]
		flytta(w, v.X-2, v.Y) // inte på plattan och inte i kammaren
		q = [2]int{v.X + 2, v.Y}
		l.vand.djup.sattRuta(q, rutaTungt)
		tvaHar(l, 0, ChunkTva{Sort: tvaPlatta, X: q[0], Y: q[1], Platta: [2]int{v.X, v.Y}, Kammare: [4]int{q[0] + 1, q[1] - 1, q[0] + 2, q[1] + 1}})
	})
	ruta := func() byte { return gor(k, func() byte { return l.vand.djup.Ruta(q[0], q[1]) }) }
	takter(k, 1)
	if r := ruta(); r != rutaGolv {
		t.Fatalf("med någon på plattan är gallret %q", r)
	}
	// Den andra går in, och den första kliver av: gallret står kvar öppet.
	k.Gor(func() {
		flytta(l.vand.V[1], q[0]+1, q[1])
		flytta(l.vand.V[0], q[0]-4, q[1])
	})
	takter(k, 1)
	if r := ruta(); r != rutaGolv {
		t.Fatalf("med någon i kammaren är gallret %q", r)
	}
	k.Gor(func() { flytta(l.vand.V[1], q[0]-3, q[1]) })
	takter(k, 1)
	if r := ruta(); r != rutaTungt {
		t.Fatalf("utan någon på plattan är gallret %q", r)
	}
}

func TestSpakarnaKraverTva(t *testing.T) {
	k, l, a, b := provvandring(t)
	var q [2]int
	k.Gor(func() {
		lugn(l)
		v, w := l.vand.V[0], l.vand.V[1]
		flytta(w, v.X+2, v.Y)
		q = [2]int{v.X, v.Y - 3}
		l.vand.djup.sattRuta(q, rutaTungt)
		tvaHar(l, 0, ChunkTva{Sort: tvaSpakar, X: q[0], Y: q[1], Spakar: [][2]int{{v.X, v.Y}, {w.X, w.Y}}})
	})
	oppen := func() bool { return gor(k, func() bool { return l.vand.djup.Ruta(q[0], q[1]) == rutaGolv }) }
	// Samma vandrare på båda spakarna räcker inte.
	onska(t, a, k, "ta")
	takter(k, 1)
	k.Gor(func() { flytta(l.vand.V[0], q[0]+2, q[1]+3) })
	onska(t, a, k, "ta")
	takter(k, 1)
	if oppen() {
		t.Fatal("en ensam öppnade skattkammaren")
	}
	// Efter tiden går spakarna upp igen.
	takter(k, gor(k, func() int { return l.data.takter(l.data.Tva.SpakSek) })+2)
	if s := gor(k, func() tvalage { return *l.vand.Tva[chunkNyckel(q[0], q[1])] }); s.Drogs != [2]int{} {
		t.Fatalf("spakarna är kvar nere: %+v", s)
	}
	// Två som drar var sin.
	k.Gor(func() { flytta(l.vand.V[0], q[0], q[1]+3) })
	onska(t, a, k, "ta")
	onska(t, b, k, "ta")
	takter(k, 1)
	if !oppen() {
		t.Fatal("två spakar öppnade inte skattkammaren")
	}
	if !gor(k, func() bool { return len(l.vand.Oppnade) > 0 }) {
		t.Fatal("skattkammaren sparas inte i bilden")
	}
}

func TestTvillingkistan(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var q [2]int
	k.Gor(func() {
		lugn(l)
		v, w := l.vand.V[0], l.vand.V[1]
		q = [2]int{v.X + 1, v.Y}
		flytta(w, v.X+3, v.Y)
		c := tvaHar(l, 0, ChunkTva{Sort: tvaTvilling, X: q[0], Y: q[1]})
		c.Dekor = append(c.Dekor, ChunkDekor{X: c.Tva.X, Y: c.Tva.Y, Typ: "tvillingkista"})
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	if gor(k, func() bool { return l.vand.tvaOppen(q) }) {
		t.Fatal("tvillingkistan öppnades av en")
	}
	k.Gor(func() { flytta(l.vand.V[1], q[0]+1, q[1]) })
	onska(t, a, k, "ta")
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if !gor(k, func() bool { return l.vand.tvaOppen(q) }) || v.Guld == 0 || w.Guld == 0 {
		t.Fatalf("tvillingkistan: guldet %d och %d", v.Guld, w.Guld)
	}
	// Dekoren visar den öppen.
	dekor := gor(k, func() []ChunkDekor {
		n := l.vand.djup.n
		return l.vand.tvaDekor(l.vand.djup.Chunk(golvdiv(q[0], n), golvdiv(q[1], n)))
	})
	hittad := false
	for _, d := range dekor {
		hittad = hittad || d.Typ == "tvillingkista_oppen"
	}
	if !hittad {
		t.Fatal("tvillingkistan syns inte öppen")
	}
}

func TestRegelnSitterPaEnSida(t *testing.T) {
	for _, norr := range []bool{true, false} {
		k, l, a, _ := provvandring(t)
		var q [2]int
		var gar bool
		k.Gor(func() {
			lugn(l)
			v := l.vand.V[0]
			q = [2]int{v.X, v.Y + 1}
			if norr {
				q = [2]int{v.X, v.Y - 1}
			}
			l.vand.djup.sattRuta(q, rutaGaller)
			// Vandraren står söder om ett galler i norr, sidan 1.
			gar = l.vand.djup.gallerSida(q) == boolInt(norr)
			l.vand.V[0].Klass = "legoknekt"
		})
		onska(t, a, k, "ta")
		takter(k, 1)
		oppen := gor(k, func() bool { return l.vand.djup.Ruta(q[0], q[1]) == rutaGolv })
		if oppen != gar {
			t.Fatalf("norr %v: gallret öppet %v, borde %v", norr, oppen, gar)
		}
		if !gar {
			logg := gor(k, func() string {
				for _, r := range l.logg {
					if r.Key == "logg_regel_last" {
						return r.Key
					}
				}
				return ""
			})
			if logg == "" {
				t.Fatal("den på fel sida fick inte veta vilken sida som går")
			}
		}
	}
}

func TestDetSomKraverTvaIBilden(t *testing.T) {
	_, l, _, _ := provvandring(t)
	l.vand.Tva = map[string]*tvalage{"3,4": {Oppen: true, Drogs: [2]int{5, 0}, Av: [2]int{1, 0}}}
	b, err := l.Bild(nil)
	if err != nil {
		t.Fatal(err)
	}
	var igen lobbybild
	if err := json.Unmarshal(b, &igen); err != nil {
		t.Fatal(err)
	}
	if s := igen.Vand.Tva["3,4"]; s == nil || !s.Oppen || s.Drogs[0] != 5 || s.Av[0] != 1 {
		t.Fatalf("efter bilden: %+v", s)
	}
}

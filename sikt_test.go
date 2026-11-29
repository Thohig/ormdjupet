package main

import (
	"testing"

	"djupet/grund"
)

// ritatDjup ger ett djup där chunken (0, 0) är ritad för hand, rad för
// rad, och chunkarna runt om är berg.
func ritatDjup(t *testing.T, rader []string) *Djup {
	t.Helper()
	d := provdata(t, "sv").Djupet
	dj := nyttDjup(1, &d, "ibland")
	n := dj.n
	for cy := -1; cy <= 1; cy++ {
		for cx := -1; cx <= 1; cx++ {
			r := make([]byte, n*n)
			for i := range r {
				r[i] = rutaVagg
			}
			dj.chunks[[2]int{cx, cy}] = &Chunk{CX: cx, CY: cy, Sort: sortSalar, Rutor: r}
		}
	}
	c := dj.chunks[[2]int{0, 0}]
	for y, rad := range rader {
		for x := range len(rad) {
			switch rad[x] {
			case 'F':
				c.Rutor[y*n+x] = rutaVagg
				c.Facklor = append(c.Facklor, [3]int{x, y, facklaSoder})
			default:
				c.Rutor[y*n+x] = rad[x]
			}
		}
	}
	return dj
}

func sikten(dj *Djup, x, y, radie, max int) *vandrare {
	w := &vandring{djup: dj}
	v := &vandrare{X: x, Y: y}
	w.uppdateraSikt(v, radie, max)
	return v
}

func TestEnMurSkymmer(t *testing.T) {
	dj := ritatDjup(t, []string{
		"##########",
		"#........#",
		"#....#...#",
		"#........#",
		"##########",
	})
	v := sikten(dj, 2, 2, 8, 20)
	if !v.ser(4, 2) || !v.ser(5, 2) {
		t.Fatal("ser inte fram till muren eller muren själv")
	}
	if v.ser(7, 2) || v.ser(8, 2) {
		t.Fatal("ser genom muren")
	}
	if !v.ser(8, 1) || !v.ser(8, 3) {
		t.Fatal("ser inte förbi muren på sidorna")
	}
	if !v.harSett(dj.n, 4, 2) || v.harSett(dj.n, 8, 2) {
		t.Fatal("det utforskade stämmer inte med det sedda")
	}
}

func TestRadienBegransar(t *testing.T) {
	dj := ritatDjup(t, []string{
		"##################",
		"#................#",
		"##################",
	})
	v := sikten(dj, 1, 1, 4, 20)
	if !v.ser(5, 1) || v.ser(6, 1) {
		t.Fatal("radien 4 gäller inte")
	}
	if !v.friSikt(15, 1) {
		t.Fatal("ingen fri sikt längs korridoren")
	}
}

func TestUpplystRumSynsPaAvstand(t *testing.T) {
	dj := ritatDjup(t, []string{
		"#####################F####",
		"#........................#",
		"##########################",
	})
	dj.vaggfacklaRadie = 3
	v := sikten(dj, 1, 1, 2, 24)
	if !v.ser(21, 1) || !v.ser(22, 1) {
		t.Fatal("rummet som facklan lyser upp syns inte")
	}
	if v.ser(10, 1) {
		t.Fatal("en mörk ruta långt bort syns")
	}
	// Tas facklan blir det mörkt där.
	dj.borta[[2]int{21, 0}] = true
	dj.ljusversion++
	w := &vandring{djup: dj}
	w.uppdateraSikt(v, 2, 24)
	if v.ser(21, 1) {
		t.Fatal("det syns fortfarande där facklan togs")
	}
	if !v.harSett(dj.n, 21, 1) {
		t.Fatal("minnet av rummet försvann")
	}
}

func TestDenAndraSynsBaraNarHenSyns(t *testing.T) {
	k, l, a, _ := provvandring(t)
	takter(k, 1)
	// De börjar långt isär: a får bara sig själv.
	a.skicka(`{"t":"puls"}`)
	var v spelarvy
	k.Gor(func() {
		l.serSkickad = nil // sidan har redan fått sikten; här frågar testet själv
		v = l.TillstandFor(k, k.Plats(0).Klient()).(spelarvy)
	})
	if len(v.Vandrare) != 1 || v.Vandrare[0].Nr != 0 {
		t.Fatalf("a får %d vandrare", len(v.Vandrare))
	}
	if v.Ser == nil {
		t.Fatal("a får inte det hen ser")
	}
	// b ställs bredvid a.
	k.Gor(func() {
		g := l.vand.djup.Ingang(0)
		b := l.vand.V[1]
		b.X, b.Y = g[0]+1, g[1]
	})
	takter(k, 1)
	k.Gor(func() { v = l.TillstandFor(k, k.Plats(0).Klient()).(spelarvy) })
	if len(v.Vandrare) != 2 {
		t.Fatalf("a ser inte b bredvid sig: %d vandrare", len(v.Vandrare))
	}
	if gor(k, func() int { return l.vand.Motet }) == 0 {
		t.Fatal("mötet räknades inte")
	}
}

func TestSiktenSkickasBaraNarDenAndras(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 1)
	var v spelarvy
	k.Gor(func() { l.TillstandFor(k, k.Plats(0).Klient()) })
	takter(k, 1)
	k.Gor(func() { v = l.TillstandFor(k, k.Plats(0).Klient()).(spelarvy) })
	if v.Ser != nil {
		t.Fatal("sikten skickades igen fast den inte har ändrats")
	}
}

func TestDetUtforskadeIBilden(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "g:n")
	takter(k, 10)
	var bild []byte
	var err error
	k.Gor(func() { bild, err = k.Bild() })
	if err != nil {
		t.Fatal(err)
	}
	l2 := nyLobby(l.data, 2)
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil {
		t.Fatal(err)
	}
	v, v2 := vandrareNr(k, l, 0), vandrareNr(k2, l2, 0)
	if len(v.Sett) == 0 || len(v2.Sett) != len(v.Sett) {
		t.Fatalf("det utforskade följde inte med: %d och %d chunks", len(v.Sett), len(v2.Sett))
	}
	for key, b := range v.Sett {
		for i := range b {
			if v2.Sett[key][i] != b[i] {
				t.Fatalf("chunk %s skiljer", key)
			}
		}
	}
}

package main

import (
	"testing"
)

// satt ändrar en ruta i djupet, för proven.
func satt(dj *Djup, p [2]int, r byte) {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	dj.Chunk(cx, cy).Rutor[(p[1]-cy*n)*n+(p[0]-cx*n)] = r
}

// TestSpaden: spaden gräver igenom en rasad port, som dyrkarna öppnar ett
// galler (docs/botten.md, steg 2).
func TestSpaden(t *testing.T) {
	_, l, _, _ := provvandring(t)
	lugn(l)
	dj := l.vand.djup
	v := l.vand.V[0]
	ras := [2]int{v.X + 1, v.Y}
	satt(dj, ras, rutaRas)
	if l.borjaDyrka(0, v, 10) {
		t.Fatal("vandraren grävde utan spade")
	}
	paFor(l, v, "spade")
	if !l.borjaDyrka(0, v, 10) {
		t.Fatal("spaden börjar inte gräva")
	}
	l.dyrka(0, v, v.Dyrkar.Klar)
	if dj.Ruta(ras[0], ras[1]) != rutaGolv || len(l.vand.Oppnade) != 1 {
		t.Fatal("raset är kvar")
	}
}

// TestLockpipanOchRoken: lockpipan får varelserna som inte jagar att gå
// dit vandraren stod, och rökpulvret får dem som jagar att tappa spåret.
func TestLockpipanOchRoken(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		lugnad := &varelse{ID: 501, Typ: "krypare", X: v.X + 8, Y: v.Y, Liv: 2, Jagar: -1}
		langt := &varelse{ID: 502, Typ: "krypare", X: v.X + 30, Y: v.Y, Liv: 2, Jagar: -1}
		jagar := &varelse{ID: 503, Typ: "krypare", X: v.X + 2, Y: v.Y, Liv: 2, Jagar: 0, Mal: &[2]int{v.X, v.Y}}
		w.Varelser = []*varelse{lugnad, langt, jagar}
		p := k.Plats(0)
		v.Ryggsack = append(v.Ryggsack, w.nyttForemal("lockpipan"), w.nyttForemal("rokpulver"))
		l.drick(k, p, v, idFor(v, "lockpipan"))
		if lugnad.Mal == nil || *lugnad.Mal != [2]int{v.X, v.Y} || langt.Mal != nil {
			t.Fatalf("lockpipan: %v och %v", lugnad.Mal, langt.Mal)
		}
		if idFor(v, "lockpipan") != 0 {
			t.Fatal("lockpipan är kvar efter en gång")
		}
		l.drick(k, p, v, idFor(v, "rokpulver"))
		if jagar.Jagar != -1 || jagar.Mal != nil {
			t.Fatal("varelsen jagar fortfarande efter röken")
		}
		if l.data.varde(v, "syn_mot", 0) >= l.data.klass(v.Klass).varde("syn_mot", 0) {
			t.Fatal("röken gör inte vandraren svårare att se")
		}
	})
}

package main

import (
	"testing"
)

// deladPunkt lägger en delad punkt av typen där vandraren på platsen står.
func deladPunkt(l *lobby, nr int, typ string) {
	v := l.vand.V[nr]
	n := l.vand.djup.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	c := l.vand.djup.Chunk(cx, cy)
	c.Handelser = append(c.Handelser, ChunkHandelse{Typ: typ, X: v.X - cx*n, Y: v.Y - cy*n})
}

func TestEldskalenFlammarHosDenAndra(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var fore int
	k.Gor(func() {
		lugn(l)
		deladPunkt(l, 0, "eldskalen")
		fore = l.vand.V[1].Fackla
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	w := vandrareNr(k, l, 1)
	if w.Fackla <= fore {
		t.Fatalf("den andras fackla: %d före, %d efter", fore, w.Fackla)
	}
	if n := gor(k, func() int { return len(l.vand.Mitt) }); n != 1 {
		t.Fatalf("%d rader i krönikan", n)
	}
	// En gång: nästa F gör inget.
	onska(t, a, k, "ta")
	takter(k, 1)
	if n := gor(k, func() int { return len(l.vand.Mitt) }); n != 1 {
		t.Fatal("eldskålen tändes två gånger")
	}
}

func TestSpakenOppnarNaraDenAndra(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var galler [2]int
	k.Gor(func() {
		lugn(l)
		deladPunkt(l, 0, "spaken")
		w := l.vand.V[1]
		galler = [2]int{w.X + 1, w.Y}
		dj := l.vand.djup
		n := dj.n
		cx, cy := golvdiv(galler[0], n), golvdiv(galler[1], n)
		dj.Chunk(cx, cy).Rutor[(galler[1]-cy*n)*n+(galler[0]-cx*n)] = rutaGaller
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	if r := gor(k, func() int { return int(l.vand.djup.Ruta(galler[0], galler[1])) }); byte(r) != rutaGolv {
		t.Fatalf("gallret nära den andra är %q", byte(r))
	}
}

func TestBrunnenGerDetSenaste(t *testing.T) {
	k, l, a, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		deladPunkt(l, 0, "brunnen")
		l.vand.V[0].Ryggsack = []foremal{l.vand.nyttForemal("kortsvard")}
	})
	onska(t, a, k, "ta")
	takter(k, 1)
	v, w := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if len(v.Ryggsack) != 0 || len(w.Ryggsack) != 1 || w.Ryggsack[0].Fick != 1 {
		t.Fatalf("efter brunnen: %+v och %+v", v.Ryggsack, w.Ryggsack)
	}
}

func TestSlussenOchBilden(t *testing.T) {
	_, l, _, _ := provvandring(t)
	dj := l.vand.djup
	w := l.vand.V[1]
	c := [2]int{golvdiv(w.X, dj.n), golvdiv(w.Y, dj.n)}
	ch := dj.Chunk(c[0], c[1])
	ch.Rutor[0] = rutaGrunt
	l.vand.Torrlagda = append(l.vand.Torrlagda, c)
	dj.torrlagg(c)
	if ch.Rutor[0] != rutaGolv {
		t.Fatal("vattnet sjönk inte")
	}
}

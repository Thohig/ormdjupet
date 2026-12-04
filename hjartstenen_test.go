package main

import "testing"

// TestDetSomSoverReserSig: när djupet vaknar reser sig det som sover under
// vaknar_sekunder, och under tiden rör det sig inte och slår inte
// (docs/hjartstenen.md, steg 1).
func TestDetSomSoverReserSig(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var e *varelse
	var fore [2]int
	liv := 0
	k.Gor(func() {
		w, d := l.vand, l.data
		w.V[1].Uppe = true
		v := w.V[0]
		q, ok := w.friRutaNara([2]int{v.X, v.Y}, 3, true)
		if !ok {
			t.Fatal("ingen ruta bredvid vandraren")
		}
		e = w.lagVarelse(d, d.hjartatsTyp(), q)
		fore, liv = [2]int{e.X, e.Y}, v.Liv
		l.djupetVaknar(v, k.Takt())
		if e.Syssla == "sover" || e.Fast <= k.Takt() {
			t.Fatal("det som sover vaknade inte, eller reser sig inte")
		}
	})
	vaknar := l.data.takter(l.data.hjartatsTyp().VaknarSek)
	takter(k, vaknar-2)
	k.Gor(func() {
		if [2]int{e.X, e.Y} != fore || l.vand.V[0].Liv != liv {
			t.Fatalf("det rörde sig eller slog medan det reste sig: %v -> %d,%d, liv %d -> %d", fore, e.X, e.Y, liv, l.vand.V[0].Liv)
		}
	})
	takter(k, 4+l.data.takter(l.data.hjartatsTyp().SlagSek))
	k.Gor(func() {
		if e.Reser != 0 || e.Slag < e.Fast && e.Jagar != 0 {
			t.Fatalf("det jagar inte efter att ha rest sig (jagar %d, slag %d, reser %d)", e.Jagar, e.Slag, e.Reser)
		}
	})
}

// TestHjartatLiggerEnBitBort: det som sover ligger minst sover_avstand
// rutor från kistan i hjärtat.
func TestHjartatLiggerEnBitBort(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w, d := l.vand, l.data
		dj := w.djup
		m := dj.mitt(d.Djupet.Nivaer.Max - 1)
		w.vaknaHjartat(d, m[0], m[1])
		kista, ok := dj.narmasteBotten(m[0]*dj.n, m[1]*dj.n)
		if !ok {
			t.Fatal("ingen kista i hjärtat")
		}
		for _, e := range w.Varelser {
			if e.Typ == d.hjartatsTyp().ID {
				if a := avstand(kista, [2]int{e.X, e.Y}); a < d.hjartatsTyp().SoverAvstand {
					t.Fatalf("det som sover ligger %d rutor från kistan", a)
				}
				return
			}
		}
		t.Fatal("det som sover lades inte ut")
	})
}

// TestRasaTrappan: med spaden rasar trappan ner man står på när det som
// sover är vaket längre ner; den går inte att gå ner i, det som sover
// kommer senare, och raset finns kvar efter en omladdning
// (docs/hjartstenen.md, steg 2).
func TestRasaTrappan(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w, d := l.vand, l.data
		dj := w.djup
		w.V[1].Uppe = true
		v := w.V[0]
		ner, ok := dj.narmasteNer(v.X, v.Y)
		if !ok {
			t.Fatal("ingen trappa ner")
		}
		w.flyttaTill(v, ner, k.Takt())
		under := [2]int{ner[0], ner[1] + d.Djupet.Nivaer.Band*dj.n}
		q, _ := dj.golvNara(under, 20)
		e := w.lagVarelse(d, d.hjartatsTyp(), q)
		if l.kanRasa(v) != nil {
			t.Fatal("kan rasa utan spade och innan djupet har vaknat")
		}
		w.Vaknat = true
		e.Syssla = ""
		v.Pa = append(v.Pa, w.nyttForemal("spade"))
		if l.kanRasa(v) == nil || !l.rasaTrappan(0, v, k.Takt()) {
			t.Fatal("trappan rasade inte")
		}
		if w.paNer(v) || dj.nerVid(ner[0], ner[1]) {
			t.Fatal("trappan går att gå ner i efter raset")
		}
		if e.Foljer < k.Takt()+d.takter(d.Varelser.FoljerSek) {
			t.Fatalf("det som sover kommer inte senare (%d, takt %d)", e.Foljer, k.Takt())
		}
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		if l2.vand.djup.nerVid(ner[0], ner[1]) {
			t.Fatal("raset försvann efter en omladdning")
		}
	})
}

// TestHjartstenenLyser: hjärtstenen gör att varelserna ser en längre, var
// man än bär den, och talet räknar med den (docs/hjartstenen.md, steg 3).
func TestHjartstenenLyser(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w, d := l.vand, l.data
		v := w.V[0]
		fore := d.varde(v, "syn_mot", 0)
		v.Ryggsack = append(v.Ryggsack, w.nyttForemal("hjartstenen"))
		if d.varde(v, "syn_mot", 0) <= fore {
			t.Fatal("hjärtstenen i säcken syns inte på längre håll")
		}
		if !l.barHjartstenen(v) {
			t.Fatal("barHjartstenen ser inte stenen i säcken")
		}
	})
}

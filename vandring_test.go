package main

import (
	"fmt"
	"strconv"
	"testing"

	"djupet/grund"
)

// provvandring ger en kväll utan klocka med två människor i vandringen.
func provvandring(t *testing.T) (*grund.Kvall, *lobby, *provanslutning, *provanslutning) {
	t.Helper()
	l := nyLobby(provdata(t, "sv"), 2)
	r := l.regler(30)
	r.UtanKlocka = true
	k := grund.NyKvall(l, r, 1)
	a, b := nyAnslutning(), nyAnslutning()
	go k.Betjana(a, true)
	go k.Betjana(b, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	b.skicka(`{"t":"anslut"}`)
	b.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"klass","klass":"legoknekt"}`)
	a.skicka(`{"t":"redo"}`)
	b.skicka(`{"t":"klass","klass":"legoknekt"}`)
	b.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.AllaRedo })
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Stang(); b.Stang() })
	return k, l, a, b
}

func takter(k *grund.Kvall, n int) {
	for range n {
		k.Gor(k.TaktNu)
	}
}

// vandrareNr ger vandraren på plats nr.
func vandrareNr(k *grund.Kvall, l *lobby, nr int) vandrare {
	var v vandrare
	k.Gor(func() { v = *l.vand.V[nr] })
	return v
}

// onska skickar ett önskemål och väntar tills kvällen har tagit emot det:
// anslutningen tar emot ett meddelande i taget, så när pulsen är mottagen
// är önskemålet avgjort.
func onska(t *testing.T, a *provanslutning, _ *grund.Kvall, o string) {
	t.Helper()
	a.skicka(`{"t":"onskan","onskan":"` + o + `"}`)
	a.skicka(`{"t":"puls"}`)
}

func gor[T any](k *grund.Kvall, f func() T) T {
	var v T
	k.Gor(func() { v = f() })
	return v
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestGaNerKraverAttBadaArRedo(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, true)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err == nil {
		t.Fatal("vandringen började fast ingen var redo")
	}
	a.Stang()
}

func TestVandrarnaBorjarVidSinIngang(t *testing.T) {
	k, l, _, _ := provvandring(t)
	for nr := range 2 {
		v := vandrareNr(k, l, nr)
		g := l.vand.djup.Ingang(nr)
		if [2]int{v.X, v.Y} != g || v.Ingang != g || l.vand.djup.Ruta(g[0], g[1]) != rutaTrappa {
			t.Fatalf("vandrare %d står på %d,%d", nr, v.X, v.Y)
		}
	}
}

func TestAttGaAtEttHall(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	onska(t, a, k, "g:n") // ingångsrummet har plats åt alla håll
	tps := l.data.Takt.TakterPerSteg
	takter(k, 1)
	v := vandrareNr(k, l, 0)
	if v.Y != start.Y-1 || v.FranY != start.Y {
		t.Fatalf("första steget kom inte direkt: %d (från %d)", v.Y, v.FranY)
	}
	takter(k, tps-1)
	if vandrareNr(k, l, 0).Y != start.Y-1 {
		t.Fatal("ett steg kom för tidigt")
	}
	takter(k, 1)
	if vandrareNr(k, l, 0).Y != start.Y-2 {
		t.Fatal("andra steget kom inte efter takter_per_steg")
	}
	onska(t, a, k, "sta")
	takter(k, 3*tps)
	if vandrareNr(k, l, 0).Y != start.Y-2 {
		t.Fatal("vandraren stannade inte")
	}
}

// Ett kort tryck på en piltangent skickar g: och sta innan nästa takt.
// Det ska ändå ge ett steg, och bara ett.
func TestEttKortTryckArEttSteg(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	onska(t, a, k, "g:n")
	onska(t, a, k, "sta")
	takter(k, 4*l.data.Takt.TakterPerSteg)
	v := vandrareNr(k, l, 0)
	if v.Y != start.Y-1 || v.X != start.X || v.Minst != "" {
		t.Fatalf("efter ett kort tryck står vandraren på %d,%d (från %d,%d), minst %q", v.X, v.Y, start.X, start.Y, v.Minst)
	}
}

// Den som släpper piltangenten och genast trycker F skickar sta och ta
// till samma takt. Vandraren ska stanna, inte gå vidare.
func TestStaOchTaStannar(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	onska(t, a, k, "g:n")
	takter(k, 1)
	onska(t, a, k, "sta")
	onska(t, a, k, "ta")
	takter(k, 4*l.data.Takt.TakterPerSteg)
	if v := vandrareNr(k, l, 0); v.Y != start.Y-1 {
		t.Fatalf("vandraren gick vidare till %d (från %d)", v.Y, start.Y)
	}
}

// Ett kort tryck mot en mur ger inget steg, och glöms.
func TestEttKortTryckMotMuren(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "g:v")
	takter(k, 300*l.data.Takt.TakterPerSteg)
	onska(t, a, k, "sta")
	takter(k, 1)
	fore := vandrareNr(k, l, 0)
	onska(t, a, k, "g:v")
	onska(t, a, k, "sta")
	takter(k, 4*l.data.Takt.TakterPerSteg)
	v := vandrareNr(k, l, 0)
	if v.X != fore.X || v.Y != fore.Y || v.Minst != "" {
		t.Fatalf("vid muren: %d,%d (från %d,%d), minst %q", v.X, v.Y, fore.X, fore.Y, v.Minst)
	}
}

func TestVaggenStopparVandraren(t *testing.T) {
	k, l, a, _ := provvandring(t)
	for _, h := range []string{"v", "s", "o", "n"} {
		onska(t, a, k, "g:"+h)
		takter(k, 300*l.data.Takt.TakterPerSteg)
		v := vandrareNr(k, l, 0)
		d := hallen[h]
		if !l.vand.djup.Gangbar(v.X, v.Y) {
			t.Fatalf("vandraren står på en vägg, %d,%d", v.X, v.Y)
		}
		if l.vand.djup.Gangbar(v.X+d[0], v.Y+d[1]) {
			t.Fatalf("vandraren stannade åt %s fast det går att gå vidare", h)
		}
	}
}

// golvruta ger en golvruta i chunken som ligger minst minst rutor från p.
func golvruta(dj *Djup, cx, cy int, p [2]int, minst int) [2]int {
	n := dj.n
	for y := range n {
		for x := range n {
			q := [2]int{cx*n + x, cy*n + y}
			if dj.Ruta(q[0], q[1]) == rutaGolv && avstand(p, q) >= minst {
				if _, ok := dj.vagen(p, q); ok {
					return q
				}
			}
		}
	}
	return p
}

func TestAttGaTillEnRutaRuntVaggarna(t *testing.T) {
	k, l, a, _ := provvandring(t)
	v := vandrareNr(k, l, 0)
	dj := l.vand.djup
	mal := golvruta(dj, golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n), [2]int{v.X, v.Y}, 12)
	onska(t, a, k, "m:"+itoa(mal[0])+","+itoa(mal[1]))
	vag, _ := dj.vagen([2]int{v.X, v.Y}, mal)
	for range len(vag) * l.data.Takt.TakterPerSteg {
		takter(k, 1)
		w := vandrareNr(k, l, 0)
		if !dj.Gangbar(w.X, w.Y) {
			t.Fatalf("vandraren gick genom en vägg till %d,%d", w.X, w.Y)
		}
	}
	w := vandrareNr(k, l, 0)
	if [2]int{w.X, w.Y} != mal || w.Mal != nil {
		t.Fatalf("vandraren står på %d,%d, inte %v", w.X, w.Y, mal)
	}
}

func TestMalLangtBortGarMot(t *testing.T) {
	k, l, a, _ := provvandring(t)
	start := vandrareNr(k, l, 0)
	// Ett mål långt bort, på golv: vandraren går ditåt så långt det går.
	var mal [2]int
	k.Gor(func() {
		dj := l.vand.djup
		mal = golvruta(dj, golvdiv(start.X, dj.n)+12, golvdiv(start.Y, dj.n), [2]int{start.X, start.Y}, 0)
	})
	onska(t, a, k, "m:"+itoa(mal[0])+","+itoa(mal[1]))
	takter(k, 60*l.data.Takt.TakterPerSteg)
	v := vandrareNr(k, l, 0)
	if avstand([2]int{v.X, v.Y}, mal) >= avstand([2]int{start.X, start.Y}, mal) {
		t.Fatal("vandraren kom inte närmare ett mål långt bort")
	}
	// Ett mål på en mur glöms.
	onska(t, a, k, "m:"+itoa(v.X)+","+itoa(v.Y-200))
	k.Gor(func() {
		w := l.vand.V[0]
		if l.vand.djup.Gangbar(w.X, w.Y-200) {
			t.Skip("rutan råkade vara golv")
		}
	})
	takter(k, 2)
	if vandrareNr(k, l, 0).Mal != nil {
		t.Fatal("ett mål på en mur glömdes inte")
	}
}

func TestTvaVandrarePaSammaRuta(t *testing.T) {
	k, l, a, b := provvandring(t)
	// b ställs i a:s ingångsrum, och båda går mot samma ruta.
	g := l.vand.djup.Ingang(0)
	k.Gor(func() {
		w := l.vand.V[1]
		w.X, w.Y = g[0]+2, g[1]+2
	})
	mal := "m:" + itoa(g[0]-2) + "," + itoa(g[1]-2)
	onska(t, a, k, mal)
	onska(t, b, k, mal)
	takter(k, 30*l.data.Takt.TakterPerSteg)
	va, vb := vandrareNr(k, l, 0), vandrareNr(k, l, 1)
	if va.X == vb.X && va.Y == vb.Y {
		t.Fatalf("båda står på %d,%d", va.X, va.Y)
	}
}

func TestOgiltigaOnskemal(t *testing.T) {
	for _, o := range []string{"", "g:x", "m:", "m:1", "m:99999999,1", "hoppa", "upp ", "m:a,b"} {
		if _, _, _, ok := tolkaOnskan(o); ok {
			t.Errorf("%q gick igenom", o)
		}
	}
	for _, o := range []string{"g:n", "g:v", "m:0,0", "m:-31,310", "sta", "upp"} {
		if _, _, _, ok := tolkaOnskan(o); !ok {
			t.Errorf("%q gick inte igenom", o)
		}
	}
}

func TestChunkarnaSkickasEnGang(t *testing.T) {
	k, l, a, _ := provvandring(t)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Chunks) > 0 })
	if len(s.Chunks) != (2*chunkRadie+1)*(2*chunkRadie+1) || s.ChunkSida != l.data.Djupet.Chunk {
		t.Fatalf("%d chunks med sidan %d", len(s.Chunks), s.ChunkSida)
	}
	for _, c := range s.Chunks {
		if len(c.Rutor) != s.ChunkSida*s.ChunkSida {
			t.Fatalf("chunk %d,%d har %d rutor", c.CX, c.CY, len(c.Rutor))
		}
	}
	takter(k, 2)
	_, s = a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Takt >= 2 })
	if len(s.Chunks) != 0 {
		t.Fatalf("%d chunks skickades igen", len(s.Chunks))
	}
}

func TestGaUppOchSlutet(t *testing.T) {
	k, l, a, b := provvandring(t)
	onska(t, a, k, "upp") // på ingången: går upp
	takter(k, 1)
	if !vandrareNr(k, l, 0).Uppe {
		t.Fatal("a gick inte upp på sin ingång")
	}
	onska(t, b, k, "g:n")
	takter(k, 2*l.data.Takt.TakterPerSteg)
	if w := vandrareNr(k, l, 1); [2]int{w.X, w.Y} == w.Ingang {
		t.Fatal("b gick inte från sin ingång")
	}
	onska(t, b, k, "upp") // inte på ingången
	takter(k, 1)
	if vandrareNr(k, l, 1).Uppe {
		t.Fatal("b gick upp utan att stå på sin ingång")
	}
	g := l.vand.djup.Ingang(1)
	onska(t, b, k, "m:"+itoa(g[0])+","+itoa(g[1]))
	takter(k, 5*l.data.Takt.TakterPerSteg)
	onska(t, b, k, "upp")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s när båda är uppe", gor(k, k.Fas))
	}
	var err error
	k.Gor(func() { err = l.tillLobbyn(k) })
	if err != nil || gor(k, k.Fas) != grund.FasLobby {
		t.Fatal("kvällen kom inte till lobbyn")
	}
}

func TestAvslutaVandringen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var err error
	k.Gor(func() { err = l.avsluta(k) })
	if err != nil || gor(k, k.Fas) != grund.FasSlut {
		t.Fatal("vandringen avslutades inte")
	}
}

// AI-kamraten går ner, vandrar och går upp av sig själv, och samma frö ger
// samma vandring. (En plats måste alltid finnas kvar åt en människa, så
// det blir bara en.)
func TestAIKamraterGarNerOchUpp(t *testing.T) {
	d := provdata(t, "sv")
	kor := func() []string {
		var ut []string
		err := grund.Simulera(func() grund.Spel { return nyLobby(d, 2) }, nyLobby(d, 2).regler(30), 10, 1, 3,
			func(_ int, k *grund.Kvall) {
				l := k.Spel().(*lobby)
				if len(l.vand.V) != 1 {
					t.Fatalf("%d vandrare", len(l.vand.V))
				}
				for nr, v := range l.vand.V {
					if !v.Uppe && !v.Dod {
						t.Fatalf("AI-kamrat %d varken gick upp eller dog", nr)
					}
				}
				ut = append(ut, itoa(k.Takt()))
			})
		if err != nil {
			t.Fatal(err)
		}
		return ut
	}
	a, b := kor(), kor()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("omgång %d: %s och %s takter", i+1, a[i], b[i])
		}
	}
}

func TestVandringenIBilden(t *testing.T) {
	k, l, a, _ := provvandring(t)
	onska(t, a, k, "g:o")
	takter(k, 4)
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
	if v.X != v2.X || v.Hall != v2.Hall || v.Steg != v2.Steg {
		t.Fatalf("vandraren följde inte med: %+v och %+v", v, v2)
	}
}

// spelaAI spelar en vandring med två AI-vandrare och ger var alla stod
// efter varje takt.
func spelaAI(t *testing.T, fro uint64) []string {
	t.Helper()
	d := provdata(t, "sv")
	l := nyLobby(d, 1)
	l.mote, l.provlage = "ofta", true
	r := l.regler(0)
	r.BaraAI, r.UtanKlocka = true, true
	k := grund.NyKvall(l, r, fro)
	var ut []string
	k.Gor(func() {
		k.SattAI(2)
		if err := k.StartaOmgang(); err != nil {
			t.Fatal(err)
		}
		for k.Fas() == grund.FasOmgang && !k.Pausad() {
			k.TaktNu()
			s := ""
			for n, v := range l.vand.vandrare() {
				s += fmt.Sprintf("v%d %d,%d %d; ", n, v.X, v.Y, v.Liv)
			}
			for _, e := range l.vand.Varelser {
				s += fmt.Sprintf("e%d %d,%d %d; ", e.ID, e.X, e.Y, e.Liv)
			}
			ut = append(ut, s)
		}
	})
	return ut
}

// Samma frö ska ge samma vandring. Vandrarna ligger i en map, och den
// som går igenom den direkt får dem i slumpad ordning, så att till
// exempel varelserna vaknade i olika ordning.
func TestSammaFroSammaVandring(t *testing.T) {
	for fro := uint64(1); fro <= 2; fro++ {
		a := spelaAI(t, fro)
		for range 4 {
			b := spelaAI(t, fro)
			for i := range min(len(a), len(b)) {
				if a[i] != b[i] {
					t.Fatalf("frö %d skiljer sig i takt %d:\n%s\n%s", fro, i, a[i], b[i])
				}
			}
			if len(a) != len(b) {
				t.Fatalf("frö %d: %d och %d takter", fro, len(a), len(b))
			}
		}
	}
}

// F utan något att ta och U utan att stå på ingången ger en rad i den
// egna loggen, högst en gång var svar_sekunder.
func TestSvarNarIngetHander(t *testing.T) {
	k, l, a, _ := provvandring(t)
	rader := func(nyckel string) int {
		return gor(k, func() int {
			n := 0
			for _, r := range l.logg {
				if r.Key == nyckel && r.Till == 1 {
					n++
				}
			}
			return n
		})
	}
	onska(t, a, k, "ta")
	takter(k, 1)
	onska(t, a, k, "ta")
	takter(k, 1)
	if n := rader("logg_inget_att_ta"); n != 1 {
		t.Fatalf("F utan något att ta gav %d rader", n)
	}
	onska(t, a, k, "g:n")
	takter(k, 1)
	onska(t, a, k, "sta")
	takter(k, l.data.takter(l.data.Takt.SvarSek))
	onska(t, a, k, "upp")
	takter(k, 1)
	if n := rader("logg_inte_ingangen"); n != 1 || vandrareNr(k, l, 0).Uppe {
		t.Fatalf("U utanför ingången gav %d rader", n)
	}
}

// TestSammaFroMedAnnanSlump: två AI-vandrare går samma vandring också när
// något annat drar ur kvällens gemensamma slump mitt i, som ett namn när
// en sida ansluter (docs/losa-tradar-2.md).
func TestSammaFroMedAnnanSlump(t *testing.T) {
	d := provdata(t, "sv")
	kor := func(stor bool) string {
		l := nyLobby(d, 1)
		l.provlage = true
		r := l.regler(0)
		r.BaraAI, r.UtanKlocka = true, true
		k := grund.NyKvall(l, r, 4711)
		ut := ""
		k.Gor(func() {
			k.SattAI(2)
			if err := k.StartaOmgang(); err != nil {
				t.Fatal(err)
			}
			for k.Fas() == grund.FasOmgang && k.Takt() < 3000 {
				if stor && k.Takt()%250 == 0 {
					k.Fro.Slump.Float64()
				}
				k.TaktNu()
			}
			for nr, v := range l.vand.vandrare() {
				ut += fmt.Sprintf("%d:%d,%d,%d,%v,%d ", nr, v.X, v.Y, v.Guld, v.Dod, len(v.Vag))
			}
			ut += fmt.Sprintf("takt %d möte %d varelser %d", k.Takt(), l.vand.Motet, len(l.vand.Varelser))
		})
		return ut
	}
	if a, b := kor(false), kor(true); a != b {
		t.Fatalf("samma frö gav olika vandringar:\n%s\n%s", a, b)
	}
}

package main

import (
	"testing"

	"djupet/grund"
)

// sakerTraff gör att alla slag träffar.
func sakerTraff(l *lobby) {
	l.data.Strid.Traff.Min, l.data.Strid.Traff.Max, l.data.Strid.Traff.Bas = 100, 100, 100
}

func TestStegMotVarelsenArEttSlag(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		sakerTraff(l)
		e = vidVandraren(t, l, 0, 1)
	})
	onska(t, a, k, "g:o")
	for range 60 {
		takter(k, 1)
		if gor(k, func() bool { return e.Liv <= 0 }) {
			break
		}
	}
	if gor(k, func() int { return e.Liv }) > 0 {
		t.Fatal("varelsen dog inte av slagen")
	}
	if gor(k, func() int { return len(l.vand.Hogar) }) == 0 {
		t.Fatal("varelsen tappade inget guld")
	}
	// Vandraren går dit och tar guldet.
	takter(k, 10)
	if v := vandrareNr(k, l, 0); v.Guld == 0 {
		t.Fatal("vandraren tog inte guldet")
	}
}

// TestStavenSlarPaAvstand: med trollstaven slår vandraren en varelse som
// syns några rutor bort, och utan den inte (docs/en-vandrare.md).
func TestStavenSlarPaAvstand(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		sakerTraff(l)
		e = vidVandraren(t, l, 0, 3)
	})
	takter(k, 1) // sikten räknas
	if gor(k, func() bool { return l.avstandsAnfall(k, 0, l.vand.V[0], e.ID) }) {
		t.Fatal("vandraren slog på avstånd utan stav")
	}
	k.Gor(func() {
		v := l.vand.V[0]
		v.Ryggsack = append(v.Ryggsack, l.vand.nyttForemal("trollstav"))
		l.taPa(v, idFor(v, "trollstav"))
	})
	takter(k, 1) // sikten räknas om efter det hen tog på sig
	onska(t, a, k, "a:999")
	takter(k, 2)
	if gor(k, func() int { return e.Liv }) >= 2 {
		t.Fatal("staven träffade inte på avstånd")
	}
	if v := vandrareNr(k, l, 0); v.X != l.vand.djup.Ingang(0)[0] {
		t.Fatal("vandraren gick fram i stället för att slå med staven")
	}
}

func TestTraffchansen(t *testing.T) {
	d := provdata(t, "sv")
	k := grund.NyKvall(nyLobby(d, 1), grund.Regler{}, 5)
	k.Fro.Borja()
	traffar := 0
	for i := range 2000 {
		if d.traffar(k, i, 9, 0) {
			traffar++
		}
	}
	if andel := float64(traffar) / 2000; andel < d.Strid.Traff.Max/100-0.05 || andel > d.Strid.Traff.Max/100+0.05 {
		t.Fatalf("träffade %.2f, taket är %g %%", andel, d.Strid.Traff.Max)
	}
}

// Hugget i ryggen (docs/tjuven.md, docs/en-vandrare.md): ett slag mot en
// varelse som inte jagar vandraren träffar alltid och tar ryggstot liv.
func TestHuggetIRyggen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		l.data.Strid.Traff.Min, l.data.Strid.Traff.Max, l.data.Strid.Traff.Bas = 0, 0, 0 // alla vanliga slag missar
		e = vidVandraren(t, l, 0, 1)
		e.Liv, e.Jagar = 5, -1
	})
	onska(t, a, k, "a:999")
	takter(k, 3)
	ryggstot := int(l.data.klass("vandraren").varde("ryggstot", 0))
	if liv := gor(k, func() int { return e.Liv }); ryggstot < 2 || liv != 5-ryggstot {
		t.Fatalf("varelsen har %d liv efter hugget i ryggen (ryggstot %d)", liv, ryggstot)
	}
	// Nu jagar den henne, och nästa slag är ett vanligt, som missar.
	takter(k, l.data.takter(l.data.klass("vandraren").SlagSek)+1)
	if liv := gor(k, func() int { return e.Liv }); liv != 5-ryggstot {
		t.Fatalf("det andra slaget var också ett hugg i ryggen: %d liv", liv)
	}
}

func TestVila(t *testing.T) {
	d := provdata(t, "sv")
	v := &vandrare{Liv: 2, MaxLiv: 4}
	v.vila(d.takter(d.Strid.VilaSek)-1, d, false)
	if v.Liv != 2 {
		t.Fatal("vilan kom för tidigt")
	}
	v.vila(d.takter(d.Strid.VilaSek), d, false)
	if v.Liv != 3 {
		t.Fatal("vilan gav inget liv")
	}
}

// TestVilaVidTrappan: i ett ingångsrum går vilan fortare
// (docs/djupet-och-tyngden.md, steg 4), och ingången är ett.
func TestVilaVidTrappan(t *testing.T) {
	d := provdata(t, "sv")
	v := &vandrare{Liv: 2, MaxLiv: 4}
	tid := d.takter(d.Strid.VilaSek / d.Strid.VilaIngang)
	if v.vila(tid-1, d, true); v.Liv != 2 {
		t.Fatal("vilan vid trappan kom för tidigt")
	}
	if v.vila(tid, d, true); v.Liv != 3 || tid >= d.takter(d.Strid.VilaSek) {
		t.Fatalf("vilan vid trappan tog %d takter och gav %d liv", tid, v.Liv)
	}
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		in := w.V[0].Ingang
		if !w.djup.iIngangsrum(in[0], in[1]) {
			t.Fatal("ingången är inget ingångsrum")
		}
		if w.djup.iIngangsrum(in[0]+d.Djupet.Ingangsrum, in[1]) {
			t.Fatal("rutan utanför ingångsrummet räknas som i det")
		}
	})
}

func TestVandrarenDorOchPackningenLigger(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		sakerTraff(l)
		v := l.vand.V[0]
		v.Liv, v.Guld, v.Facklor = 1, 30, 2
		e := vidVandraren(t, l, 0, 1)
		e.Jagar = 0
	})
	takter(k, 20)
	v := vandrareNr(k, l, 0)
	if !v.Dod {
		t.Fatal("vandraren dog inte")
	}
	var h *hog
	k.Gor(func() {
		for _, x := range l.vand.Hogar {
			if x.Dod == 1 {
				h = x
			}
		}
	})
	if h == nil || h.Guld != 30 || h.Facklor != 2 {
		t.Fatalf("packningen: %+v", h)
	}
	if gor(k, func() bool { return l.ArKvar(k, k.Plats(0)) }) {
		t.Fatal("den döda är kvar i vandringen")
	}
}

// TestGaForbiDetSomSover: den som går till en ruta bortom en varelse som
// inte jagar går runt den i stället för att slå den, men ett steg rakt
// mot den är fortfarande ett slag.
func TestGaForbiDetSomSover(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	var mal [2]int
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		dj := w.djup
		if !dj.Gangbar(v.X+1, v.Y) || !dj.Gangbar(v.X+2, v.Y) || !dj.Gangbar(v.X+1, v.Y-1) {
			t.Skip("ingen öppen ruta öster om vandraren")
		}
		e = w.lagVarelse(l.data, l.data.varelsetyp("krypare"), [2]int{v.X + 1, v.Y})
		e.Syssla, e.Jagar = "sover", -1
		mal = [2]int{v.X + 2, v.Y}
	})
	onska(t, a, k, "m:"+itoa(mal[0])+","+itoa(mal[1]))
	takter(k, 30)
	k.Gor(func() {
		v := l.vand.V[0]
		// Den kan vakna av stegen, men den ska inte ha fått ett slag.
		if e.Liv < l.data.varelsetyp("krypare").Liv || e.Traffad != 0 {
			t.Fatal("vandraren slog varelsen på vägen förbi")
		}
		if [2]int{v.X, v.Y} != mal {
			t.Fatalf("vandraren kom inte fram: %d,%d", v.X, v.Y)
		}
	})
}

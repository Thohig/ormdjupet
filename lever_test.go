package main

import (
	"encoding/json"
	"testing"
)

// stallFramling ställer en främling av typen på rutan, i chunken som
// redan är byggd.
func stallFramling(l *lobby, typ string, p [2]int) {
	dj := l.vand.djup
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	dj.Chunk(cx, cy).Framling = &ChunkFramling{typ, p[0] - cx*n, p[1] - cy*n}
}

// TestDjurOchFramlingarFranFroet: samma frö ger samma djur och främlingar,
// och det finns både djur och kvarblivna längre ner.
func TestDjurOchFramlingarFranFroet(t *testing.T) {
	d := provdata(t, "sv")
	bygg := func() *Djup {
		dj := nyttDjup(7, &d.Djupet, motesStandard)
		dj.varelser, dj.skatter, dj.platser, dj.rummen = &d.Varelser, &d.Skatter, &d.Platser, &d.Rummen
		dj.handelser, dj.fallor, dj.foremal = &d.Handelser, &d.Fallor, &d.Foremal
		dj.djur, dj.framlingar = &d.Djuren, &d.Framlingarna
		return dj
	}
	a, b := bygg(), bygg()
	band := d.Djupet.Nivaer.Band
	djur, kvar := 0, 0
	for _, niva := range []int{0, 1, 4} {
		for cy := niva*band - 6; cy <= niva*band+6; cy++ {
			for cx := -6; cx <= 6; cx++ {
				ca, cb := a.Chunk(cx, cy), b.Chunk(cx, cy)
				ja, _ := json.Marshal([]any{ca.Djur, ca.Framling})
				jb, _ := json.Marshal([]any{cb.Djur, cb.Framling})
				if string(ja) != string(jb) {
					t.Fatalf("chunk %d,%d: %s och %s", cx, cy, ja, jb)
				}
				djur += len(ca.Djur)
				if f := ca.Framling; f != nil {
					if ft := d.Framlingarna.typ(f.Typ); ft != nil && ft.Sort == "kvarbliven" {
						kvar++
					}
					if r := ca.Rutor[f.Y*a.n+f.X]; r != rutaGolv {
						t.Fatalf("en främling står på %q", r)
					}
				}
			}
		}
	}
	if djur == 0 || kvar == 0 {
		t.Fatalf("%d djur och %d kvarblivna", djur, kvar)
	}
}

// TestHandelsresanden: F bredvid honom öppnar samtalet, man köper bara det
// man har råd med, och det man säljer finns i hans packning efteråt.
func TestHandelsresanden(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() {
		v := l.vand.V[0]
		p = [2]int{v.X + 2, v.Y}
		stallFramling(l, "handelsresande", p)
	})
	stall(k, l, 0, [2]int{p[0] - 1, p[1]})
	onska(t, a, k, "ta")
	takter(k, 1)
	var kop string
	k.Gor(func() {
		v := l.vand.V[0]
		if v.Samtal == nil || l.vand.Handlare == nil {
			t.Fatal("F öppnade inget samtal")
		}
		v.Guld = 0
		kop = "t:kop:" + itoa(l.vand.Handlare.Packning[0].ID)
	})
	onska(t, a, k, kop)
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		if len(v.Ryggsack) != 0 || v.Guld != 0 {
			t.Fatal("köpet gick igenom utan guld")
		}
		v.Guld = 1000
	})
	onska(t, a, k, kop)
	takter(k, 1)
	var salj string
	k.Gor(func() {
		v := l.vand.V[0]
		if len(v.Ryggsack) != 1 || v.Guld >= 1000 {
			t.Fatalf("köpet gick inte igenom: %d föremål och %d guld", len(v.Ryggsack), v.Guld)
		}
		salj = "t:salj:" + itoa(v.Ryggsack[0].ID)
	})
	onska(t, a, k, salj)
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		h := l.vand.Handlare.Packning
		if len(v.Ryggsack) != 0 || "t:salj:"+itoa(h[len(h)-1].ID) != salj {
			t.Fatal("det sålda finns inte i hans packning")
		}
		if l.samtalet(v) == nil {
			t.Fatal("samtalet syns inte")
		}
	})
	// Ett steg bort stänger samtalet, och han står i vägen som en vägg.
	onska(t, a, k, "g:o")
	takter(k, 5)
	k.Gor(func() {
		v := l.vand.V[0]
		if v.X >= p[0] {
			t.Fatal("vandraren gick igenom den handelsresande")
		}
	})
	onska(t, a, k, "g:v")
	takter(k, 6)
	k.Gor(func() {
		if l.vand.V[0].Samtal != nil {
			t.Fatal("samtalet är öppet fast vandraren gick därifrån")
		}
	})
}

// TestFangen: utan dyrkar kommer fången inte loss; med dem ger hen något
// och går.
func TestFangen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() {
		v := l.vand.V[0]
		p = [2]int{v.X + 2, v.Y}
		stallFramling(l, "fangen", p)
	})
	stall(k, l, 0, [2]int{p[0] - 1, p[1]})
	onska(t, a, k, "ta")
	onska(t, a, k, "t:dyrka")
	takter(k, 1)
	k.Gor(func() {
		if l.vand.framlingVid(p) == nil {
			t.Fatal("fången kom loss utan dyrkar")
		}
		v := l.vand.V[0]
		v.Ryggsack = append(v.Ryggsack, l.vand.nyttForemal("dyrkar"))
	})
	onska(t, a, k, "t:dyrka")
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		if l.vand.framlingVid(p) != nil || len(v.Ryggsack) != 2 {
			t.Fatalf("fången är kvar, eller gav inget (%d föremål)", len(v.Ryggsack))
		}
	})
}

// TestHorDjupet: vandraren hör en varelse som rör sig inom hors rutor och
// som hen inte ser, men inte längre bort.
func TestHorDjupet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		d := l.data
		takt := k.Takt() + 100
		var nara, langt [2]int
		hittad := 0
		for dy := -20; dy <= 20; dy++ {
			for dx := -20; dx <= 20; dx++ {
				q := [2]int{v.X + dx, v.Y + dy}
				a := avstand(q, [2]int{v.X, v.Y})
				if !w.djup.Gangbar(q[0], q[1]) || v.ser(q[0], q[1]) {
					continue
				}
				if hittad&1 == 0 && a <= int(d.Varelser.Hors) {
					nara, hittad = q, hittad|1
				}
				if hittad&2 == 0 && a > int(d.Varelser.HorsStilla)+2 {
					langt, hittad = q, hittad|2
				}
			}
		}
		if hittad != 3 {
			t.Skip("hittade inga rutor att pröva")
		}
		v.Steg = takt // vandraren går, och hör kortare
		typ := d.varelsetyp("krypare")
		e := w.lagVarelse(d, typ, langt)
		e.Syssla, e.Steg = "", takt
		l.horDjupet(takt)
		if len(v.ljud) != 0 {
			t.Fatalf("hörde något långt bort: %+v", v.ljud)
		}
		e.X, e.Y, e.Lat = nara[0], nara[1], 0
		l.horDjupet(takt)
		if len(v.ljud) != 1 || v.ljud[0].Sort != typ.Late {
			t.Fatalf("hörde inte varelsen bredvid: %+v", v.ljud)
		}
	})
}

// TestSovaren: varelsen som sover ser inget och vaknar av ett slag.
func TestSovaren(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		d := l.data
		e := w.lagVarelse(d, d.varelsetyp("benvaktare"), [2]int{v.X + 1, v.Y})
		e.Syssla = "sover"
		if w.serVandrare(e, d.varelsetyp("benvaktare"), d) >= 0 {
			t.Fatal("den som sover ser vandraren")
		}
		l.anfall(k, 0, v, e)
		if e.Syssla != "" || e.Jagar != 0 {
			t.Fatalf("slaget väckte den inte: %q %d", e.Syssla, e.Jagar)
		}
	})
}

// TestDetSomSoverFoljer: när det som sover i hjärtat har vaknat kommer det
// upp efter vandraren till en annan nivå.
func TestDetSomSoverFoljer(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		w := l.vand
		d := l.data
		w.V[1].Uppe = true
		v := w.V[0]
		under := [2]int{v.X, v.Y + d.Djupet.Nivaer.Band*w.djup.n}
		q, _ := w.djup.golvNara(under, 20)
		e = w.lagVarelse(d, d.hjartatsTyp(), q)
		e.Syssla = ""
	})
	takter(k, l.data.takter(l.data.Varelser.FoljerSek)+3)
	k.Gor(func() {
		w := l.vand
		if w.djup.nivaFor(e.Y) != w.djup.nivaFor(w.V[0].Y) {
			t.Fatal("det som sover kom inte upp efter vandraren")
		}
	})
}

// TestFacklornaSlocknar: efter halva natten slocknar väggfacklorna nära
// vandraren.
func TestFacklornaSlocknar(t *testing.T) {
	k, l, _, _ := provnatt(t)
	fore := gor(k, func() int { return len(l.vand.Borta) })
	takter(k, 115)
	k.Gor(func() {
		if !l.vand.Natt.Slocknat || len(l.vand.Borta) <= fore {
			t.Fatalf("inga facklor slocknade (%d borta)", len(l.vand.Borta))
		}
	})
}

// TestLevandeIBilden: djuren, främlingarna, packningen, samtalet och
// sysslorna överlever en omladdning.
func TestLevandeIBilden(t *testing.T) {
	k, l, _, _ := provvandring(t)
	takter(k, 3)
	k.Gor(func() {
		w := l.vand
		v := w.V[0]
		w.Handlare = &handlare{Packning: []foremal{w.nyttForemal("lakedryck")}}
		w.framlingensLage([2]int{1, 2}).Gav = true
		v.Samtal = &samtal{1, 2, "kvarbliven", "hej"}
		w.Djur = append(w.Djur, &djur{ID: 9, Typ: "ratta", X: 3, Y: 4})
		e := w.lagVarelse(l.data, l.data.varelsetyp("krypare"), [2]int{v.X + 5, v.Y})
		e.Syssla = "ater"
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		w2 := l2.vand
		e2 := w2.Varelser[len(w2.Varelser)-1]
		if w2.Handlare == nil || len(w2.Handlare.Packning) != 1 || !w2.Framlingar[chunkNyckel(1, 2)].Gav ||
			w2.V[0].Samtal == nil || w2.V[0].Samtal.Rad != "hej" || len(w2.Djur) != len(w.Djur) || e2.Syssla != "ater" {
			t.Fatal("något av det levande försvann i bilden")
		}
	})
}

// TestMaskenTillDenSomLyssnar: den som lyssnar äter masken och sätter en
// nål åt hjärtats håll (docs/punkterna.md, I3).
func TestMaskenTillDenSomLyssnar(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var p [2]int
	k.Gor(func() {
		v := l.vand.V[0]
		p = [2]int{v.X + 2, v.Y}
		stallFramling(l, "lyssnaren", p)
	})
	stall(k, l, 0, [2]int{p[0] - 1, p[1]})
	onska(t, a, k, "ta")
	onska(t, a, k, "t:mask")
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		if len(v.Nalar) != 0 {
			t.Fatal("en nål utan mask")
		}
		v.Ryggsack = append(v.Ryggsack, l.vand.nyttForemal("mask_i_sacken"))
	})
	onska(t, a, k, "t:mask")
	takter(k, 1)
	k.Gor(func() {
		v := l.vand.V[0]
		if _, har := v.harTyp("mask_i_sacken"); har {
			t.Fatal("masken är kvar i säcken")
		}
		if len(v.Nalar) != 1 || v.Nalar[0].Typ != "mal" {
			t.Fatalf("ingen nål åt hjärtat: %v", v.Nalar)
		}
		dx, dy, _ := l.vand.djup.hjartatFran(v)
		n := v.Nalar[0]
		if (n.X-v.X)*dx+(n.Y-v.Y)*dy <= 0 {
			t.Fatalf("nålen %v pekar inte åt hjärtat (%d, %d)", n, dx, dy)
		}
		if v.Samtal == nil || v.Samtal.Rad == "" {
			t.Fatal("hen sa inget")
		}
	})
}

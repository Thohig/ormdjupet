package main

import (
	"encoding/json"
	"testing"
)

// iSacken lägger ett nytt föremål av typen i vandrarens säck och svarar
// med numret.
func iSacken(l *lobby, v *vandrare, typ string) int {
	f := l.vand.nyttForemal(typ)
	v.Ryggsack = append(v.Ryggsack, f)
	return f.ID
}

// rutaISikt ger en gångbar ruta som vandraren ser, a rutor bort.
func rutaISikt(t *testing.T, l *lobby, v *vandrare, a int) [2]int {
	t.Helper()
	l.vand.sikten(v, l.data)
	for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		q := [2]int{v.X + h[0]*a, v.Y + h[1]*a}
		if l.vand.djup.Gangbar(q[0], q[1]) && v.ser(q[0], q[1]) && l.vand.djup.fritt([2]int{v.X, v.Y}, q) {
			return q
		}
	}
	t.Skip("ingen ruta att pröva")
	return [2]int{}
}

// TestKasta: kniven kastas bara till en ruta inom räckhåll, och blir
// liggande där den landade.
func TestKasta(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var kniv int
	var mal [2]int
	k.Gor(func() {
		lugn(l)
		v := l.vand.V[0]
		kniv = iSacken(l, v, "kastkniv")
		mal = rutaISikt(t, l, v, 2)
	})
	onska(t, a, k, "kk:"+itoa(kniv)+","+itoa(mal[0]+40)+","+itoa(mal[1]))
	takter(k, 1)
	k.Gor(func() {
		if len(l.vand.V[0].Ryggsack) != 1 {
			t.Fatal("kniven kastades för långt")
		}
	})
	onska(t, a, k, "kk:"+itoa(kniv)+","+itoa(mal[0])+","+itoa(mal[1]))
	takter(k, 1)
	k.Gor(func() {
		if len(l.vand.V[0].Ryggsack) != 0 {
			t.Fatal("kniven kastades inte")
		}
		for _, h := range l.vand.Hogar {
			if h.X == mal[0] && h.Y == mal[1] && len(h.Foremal) == 1 && h.Foremal[0].ID == kniv {
				return
			}
		}
		t.Fatal("kniven ligger inte där den landade")
	})
}

// TestBetet: en varelse som inte jagar går till betet och äter.
func TestBetet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		mal := rutaISikt(t, l, v, 2)
		e := w.lagVarelse(l.data, l.data.varelsetyp("krypare"), [2]int{mal[0], mal[1]})
		e.Syssla, e.Jagar = "", -1
		w.Beten = append(w.Beten, &bete{mal[0], mal[1], 8, k.Takt() + 100})
		l.utlagdasTakt(k)
		if e.Syssla != "ater" {
			t.Fatalf("varelsen vid betet äter inte: %q", e.Syssla)
		}
	})
}

// TestFallorna: snubbeltråden håller den första varelsen fast och är
// sedan borta, och bjällran ringer när något går förbi.
func TestFallorna(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		p := rutaISikt(t, l, v, 2)
		q := rutaISikt(t, l, v, 1)
		w.Utlagda = append(w.Utlagda, &utlagd{Typ: "snubbeltrad", Verkan: "snubbla", X: p[0], Y: p[1]}, &utlagd{Typ: "bjallra", Verkan: "bjallra", X: q[0], Y: q[1], Lat: -1000})
		e := w.lagVarelse(l.data, l.data.varelsetyp("krypare"), p)
		v.ljud = nil
		l.utlagdasTakt(k)
		if e.Fast <= k.Takt() || len(w.Utlagda) != 1 {
			t.Fatalf("snubbeltråden höll inte fast varelsen (%d utlagda)", len(w.Utlagda))
		}
		hordes := map[string]bool{}
		for _, lj := range v.ljud {
			hordes[lj.Sort] = true
		}
		if !hordes["klang"] || !hordes["falla"] {
			t.Fatalf("bjällran eller fallet hördes inte: %v", v.ljud)
		}
	})
}

// TestSaltet: gallgasten går inte in på saltet, men andra gör det.
func TestSaltet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		p := [2]int{3, 4}
		w.Utlagda = append(w.Utlagda, &utlagd{Typ: "saltpase", Verkan: "salt", X: p[0], Y: p[1]})
		if !w.sparrad(l.data.varelsetyp("gallgast"), p, k.Takt()) || w.sparrad(l.data.varelsetyp("krypare"), p, k.Takt()) {
			t.Fatal("saltet stoppar fel varelser")
		}
	})
}

// TestHaven: håven fångar ett djur bredvid, och det dör i säcken efter en
// stund.
func TestHaven(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		paFor(l, v, "haven")
		w.Djur = []*djur{{ID: 1, Typ: "ratta", X: v.X + 1, Y: v.Y}}
		l.levandesTakt(k, 0, v)
		if len(w.Djur) != 0 || len(v.Ryggsack) != 1 || v.Ryggsack[0].Typ != "ratta_i_sacken" {
			t.Fatalf("håven fångade inget: %d djur, %v", len(w.Djur), v.Ryggsack)
		}
		v.Ryggsack[0].Dor = k.Takt() + 1
	})
	takter(k, 2)
	k.Gor(func() {
		if len(l.vand.V[0].Ryggsack) != 0 {
			t.Fatal("djuret i säcken dog inte")
		}
	})
}

// TestFladdermusen: den som släpps flyger mot en väg upp.
func TestFladdermusen(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		v := w.V[0]
		id := iSacken(l, v, "fladdermus_i_sacken")
		if !l.slappLevande(k, 0, v, id) || len(w.Djur) == 0 {
			t.Fatal("fladdermusen släpptes inte")
		}
		if a := w.Djur[len(w.Djur)-1]; a.Mot == nil {
			t.Fatal("fladdermusen flyger inte mot någon väg upp")
		}
	})
}

// TestBlanda: oljan och trasan blir en brandflaska, men kniven och
// trasan blir ingenting.
func TestBlanda(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var olja, trasa, kniv int
	k.Gor(func() {
		v := l.vand.V[0]
		olja, trasa, kniv = iSacken(l, v, "fackelolja"), iSacken(l, v, "trasa"), iSacken(l, v, "kastkniv")
	})
	onska(t, a, k, "b:"+itoa(kniv)+","+itoa(trasa))
	takter(k, 1)
	onska(t, a, k, "b:"+itoa(trasa)+","+itoa(olja))
	takter(k, 1)
	k.Gor(func() {
		var typer []string
		for _, f := range l.vand.V[0].Ryggsack {
			typer = append(typer, f.Typ)
		}
		if len(typer) != 2 || typer[0] != "kastkniv" || typer[1] != "brandflaska" {
			t.Fatalf("efter blandningen: %v", typer)
		}
	})
}

// TestOljanOchSpegeln: oljan tänder en väggfackla som har slocknat, och
// spegeln skrämmer gallgasten.
func TestOljanOchSpegeln(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		w := l.vand
		dj := w.djup
		v := w.V[0]
		// Vandraren ställs framför en väggfackla, som slocknar.
		n := dj.n
		cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
		var p [2]int
		hittad := false
		for _, f := range dj.Chunk(cx, cy).Facklor {
			p = [2]int{cx*n + f[0], cy*n + f[1]}
			r := facklansRuta(p[0], p[1], f[2])
			if dj.Gangbar(r[0], r[1]) {
				v.X, v.Y, v.FranX, v.FranY = r[0], r[1], r[0], r[1]
				hittad = true
				break
			}
		}
		if !hittad {
			t.Skip("ingen väggfackla att pröva")
		}
		w.slockna(p)
		iSacken(l, v, "fackelolja")
		if !l.brukaPaDjupet(0, v, k.Takt()) || dj.borta[p] || len(v.Ryggsack) != 0 {
			t.Fatal("oljan tände inte väggfacklan")
		}
		iSacken(l, v, "spegel")
		w.sikten(v, l.data)
		q := rutaISikt(t, l, v, 2)
		e := w.lagVarelse(l.data, l.data.varelsetyp("gallgast"), q)
		e.Jagar = 0
		if !l.spegeln(0, v, k.Takt()) || e.Radd <= k.Takt() || e.Jagar >= 0 {
			t.Fatal("spegeln skrämde inte gallgasten")
		}
	})
}

// TestTimglaset: natten blir längre, men inte efter dånet.
func TestTimglaset(t *testing.T) {
	k, l, a, _ := provnatt(t)
	var id, fore int
	k.Gor(func() {
		id = iSacken(l, l.vand.V[0], "timglas")
		fore = l.vand.Natt.Langd
	})
	onska(t, a, k, "pa:"+itoa(id))
	takter(k, 1)
	k.Gor(func() {
		if l.vand.Natt.Langd != fore+l.data.takter(30) {
			t.Fatalf("natten är %d takter, var %d", l.vand.Natt.Langd, fore)
		}
		id = iSacken(l, l.vand.V[0], "timglas")
		l.vand.Natt.Danat = 1
	})
	onska(t, a, k, "pa:"+itoa(id))
	takter(k, 1)
	k.Gor(func() {
		if len(l.vand.V[0].Ryggsack) != 1 {
			t.Fatal("timglaset gick att vända efter dånet")
		}
	})
}

// TestKritan: kritan läggs ut också i ingångsrummet och blir kvar i säcken.
func TestKritan(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var id int
	k.Gor(func() { id = iSacken(l, l.vand.V[0], "krita") })
	onska(t, a, k, "pa:"+itoa(id))
	takter(k, 1)
	k.Gor(func() {
		w := l.vand
		if len(w.Utlagda) != 1 || w.Utlagda[0].Verkan != "krita" || len(w.V[0].Ryggsack) != 1 {
			t.Fatalf("kritan: %d utlagda, %d i säcken", len(w.Utlagda), len(w.V[0].Ryggsack))
		}
		if len(l.brukNara(w.V[0])) != 1 {
			t.Fatal("sidan får inte pilen")
		}
	})
}

// TestBruketIBilden: det utlagda, elden, betet och de släckta facklorna
// överlever en omladdning.
func TestBruketIBilden(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		w := l.vand
		w.Utlagda = []*utlagd{{Typ: "krita", Verkan: "krita", X: 1, Y: 2, Hall: "o"}}
		w.Eldar = []*eld{{3, 4, 1, 900}}
		w.Beten = []*bete{{5, 6, 8, 900}}
		w.Slocknade = [][2]int{{7, 8}}
		w.Atertanda = []atertand{{[2]int{9, 10}, 900}}
		w.V[0].KanarieTyst = true
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		w2 := l2.vand
		a, _ := json.Marshal([]any{w.Utlagda, w.Eldar, w.Beten, w.Slocknade, w.Atertanda})
		b, _ := json.Marshal([]any{w2.Utlagda, w2.Eldar, w2.Beten, w2.Slocknade, w2.Atertanda})
		if string(a) != string(b) || !w2.V[0].KanarieTyst {
			t.Fatalf("bruket försvann i bilden:\n%s\n%s", a, b)
		}
	})
}

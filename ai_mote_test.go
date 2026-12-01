package main

import (
	"testing"

	"djupet/grund"
)

// Två AI-vandrare som möts ska inte gå fram och tillbaka mot varandra,
// som när båda försöker ställa sig bredvid den andra samtidigt och byter
// ruta om och om igen.
func TestAIGarInteFramOchTillbakaVidMotet(t *testing.T) {
	d := provdata(t, "sv")
	for _, fro := range []uint64{11, 12, 13, 14, 15} {
		l := nyLobby(d, 1)
		r := l.regler(0)
		r.BaraAI, r.UtanKlocka = true, true
		k := grund.NyKvall(l, r, fro)
		fram, byten := 0, 0
		k.Gor(func() {
			k.SattAI(2)
			if err := k.StartaOmgang(); err != nil {
				t.Fatal(err)
			}
			l.vand.provmote("nara")
			// De tre senaste rutorna för var och en.
			sena := map[int][][2]int{}
			for k.Fas() == grund.FasOmgang && k.Takt() < 2000 {
				a, b := l.vand.V[0], l.vand.V[1]
				fa, fb := [2]int{a.X, a.Y}, [2]int{b.X, b.Y}
				k.TaktNu()
				if [2]int{a.X, a.Y} == fb && [2]int{b.X, b.Y} == fa {
					byten++
				}
				for n, v := range l.vand.vandrare() {
					p := [2]int{v.X, v.Y}
					s := sena[n]
					if len(s) > 0 && s[len(s)-1] == p {
						continue
					}
					if len(s) >= 2 && s[len(s)-2] == p && avstand([2]int{a.X, a.Y}, [2]int{b.X, b.Y}) <= 3 {
						fram++
					}
					sena[n] = append(s, p)
				}
			}
		})
		t.Logf("fröet %d: %d steg tillbaka nära den andra, %d byten", fro, fram, byten)
		// Före rättelsen var det 106–214 steg tillbaka och 53–111 byten på
		// de här fröna; ett enstaka byte när den som går först går förbi den
		// som följer är som det ska.
		if fram > 50 || byten > 8 {
			t.Errorf("fröet %d: %d steg fram och tillbaka nära den andra och %d byten av ruta", fro, fram, byten)
		}
	}
}

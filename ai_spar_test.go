package main

import (
	"testing"

	"djupet/grund"
)

// Två AI-vandrare som går ner nära varandra ska inte jaga varandras
// fotspår medan de ser varandra, eller strax efter: spåren är till för att
// hitta den andra, inte för den som redan har hittat henom.
func TestAIForljerInteSparenNarDeSerVarandra(t *testing.T) {
	d := provdata(t, "sv")
	for _, fro := range []uint64{11, 12, 13, 14, 15} {
		l := nyLobby(d, 1)
		r := l.regler(0)
		r.BaraAI, r.UtanKlocka = true, true
		k := grund.NyKvall(l, r, fro)
		ring, alla := 0, 0
		k.Gor(func() {
			k.SattAI(2)
			if err := k.StartaOmgang(); err != nil {
				t.Fatal(err)
			}
			l.vand.provmote("nara")
			for k.Fas() == grund.FasOmgang && k.Takt() < 4000 {
				fore := map[int]int{}
				for n, v := range l.vand.vandrare() {
					fore[n] = v.AIFoljde
				}
				k.TaktNu()
				for n, v := range l.vand.vandrare() {
					if v.AIFoljde > fore[n] {
						alla++
						// Ljudet av strid går den mot, också nära den andra.
						strid := false
						for _, lj := range v.ljud {
							if (lj.Sort == "strid" || lj.Sort == "skrik") && k.Takt()-lj.Takt < d.takter(5) {
								strid = true
							}
						}
						if !strid && v.Senast != nil && k.Takt()-v.Senast.Takt < d.takter(aiSparEfterMote) {
							ring++
						}
					}
				}
			}
		})
		t.Logf("fröet %d: följde %d gånger, %d nära den andra", fro, alla, ring)
		if ring > 0 {
			t.Errorf("fröet %d: AI:n följde den andras spår %d gånger strax efter att ha sett henom", fro, ring)
		}
	}
}

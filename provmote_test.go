package main

import "testing"

func TestProvmotet(t *testing.T) {
	for _, sort := range []string{"mote", "nara"} {
		k, l, _, _ := provvandring(t)
		k.Gor(func() {
			w := l.vand
			a, b := w.V[0], w.V[1]
			w.provmote(sort)
			pa, pb := [2]int{a.X, a.Y}, [2]int{b.X, b.Y}
			if avstand(pa, pb) < 3 || w.djup.fritt(pa, pb) || avstand(pa, pb) > l.data.Kronikan.NaraRutor || !w.djup.Gangbar(pb[0], pb[1]) {
				t.Fatalf("%s: %d isär, fri sikt %v", sort, avstand(pa, pb), w.djup.fritt(pa, pb))
			}
			switch sort {
			case "mote":
				if avstand(pa, b.Ingang) != 1 || a.Guld < 30 || len(a.Ryggsack) == 0 {
					t.Fatalf("mote: ingången %d från den första, %d guld, %d föremål", avstand(pa, b.Ingang), a.Guld, len(a.Ryggsack))
				}
			case "nara":
				if pb != b.Ingang {
					t.Fatalf("nara: den andra står på %v med ingången %v", pb, b.Ingang)
				}
			}
		})
	}
}

package main

// Simuleringen av vandringar (go run . -simulera 200 -ai 2): två
// AI-vandrare går hela vandringar utan klocka, i varje mötesläge, och
// simuleringen skriver hur ofta de möts, efter hur lång tid, hur långt de
// kommer, hur många facklor de tar och hur många som går i mörker
// (docs/sikten.md). Fröna kommer i följd, så samma kommando ger samma
// resultat.

import (
	"fmt"
	"io"
	"time"

	"djupet/grund"
)

// simuleraVandringar spelar antal vandringar i varje mötesläge.
func simuleraVandringar(d *Data, antal int, fro uint64, ut io.Writer) error {
	fmt.Fprintf(ut, "%d vandringar per mötesläge från fröet %d, två AI-vandrare.\n", antal, fro)
	for _, mote := range moteslagen {
		var motTider, langst, facklor, takter []int
		morker, borjan := 0, time.Now()
		nytt := func() grund.Spel {
			l := nyLobby(d, 1)
			l.mote, l.provlage = mote, true
			return l
		}
		r := nyLobby(d, 1).regler(0)
		r.BaraAI = true
		err := grund.Simulera(nytt, r, antal, 2, fro, func(_ int, k *grund.Kvall) {
			l := k.Spel().(*lobby)
			if l.vand.Motet > 0 {
				motTider = append(motTider, l.vand.Motet/d.Takt.TakterISekunden)
			}
			takter = append(takter, k.Takt())
			for _, v := range l.vand.V {
				langst = append(langst, v.LangstBort)
				facklor = append(facklor, v.TogFacklor)
				if v.Morker {
					morker++
				}
			}
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(ut, "\n%s:\n", mote)
		fmt.Fprintf(ut, "  Möttes i %d av %d (%.0f %%). Sekunder till mötet: %s.\n", len(motTider), antal, 100*float64(len(motTider))/float64(antal), spann(motTider))
		fmt.Fprintf(ut, "  Längst från ingången, i rutor: %s.\n", spann(langst))
		fmt.Fprintf(ut, "  Väggfacklor tagna per vandrare: %s.\n", spann(facklor))
		fmt.Fprintf(ut, "  Gick i mörker: %d av %d vandrare.\n", morker, 2*antal)
		fmt.Fprintf(ut, "  Vandringens längd i sekunder: %s. Tog %s att simulera.\n", spann(sekunderAv(takter, d)), time.Since(borjan).Round(time.Millisecond))
	}
	return nil
}

func sekunderAv(takter []int, d *Data) []int {
	ut := make([]int, len(takter))
	for i, t := range takter {
		ut[i] = t / d.Takt.TakterISekunden
	}
	return ut
}

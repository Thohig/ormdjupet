package main

// Simuleringen av vandringar (go run . -simulera 200 -ai 2): två
// AI-vandrare går hela vandringar utan klocka, i varje mötesläge, och
// simuleringen skriver hur ofta de möts, efter hur lång tid, hur långt de
// kommer, hur många facklor de tar och hur många som går i mörker
// (docs/sikten.md), hur många som dör, guldet, spåren AI:n lämnar och följer,
// och hur ofta de möts när AI:n inte följer spår (docs/sparen.md). Fröna
// kommer i följd, så samma kommando ger samma resultat.

import (
	"fmt"
	"io"
	"time"

	"djupet/grund"
)

// simuleraVandringar spelar antal vandringar i varje mötesläge.
// natt är nattens längd i minuter, 0 för ingen gräns (natten.go). Med
// avtr spelar den bara mötesläget mote och skriver varje vandrings
// avtryck dit (avtryck.go).
func simuleraVandringar(d *Data, antal int, fro uint64, pers []string, natt float64, avtr io.Writer, motet string, ut io.Writer) error {
	provPers := map[int]string{}
	for i, p := range pers {
		provPers[i] = p
	}
	fmt.Fprintf(ut, "%d vandringar per mötesläge från fröet %d, två AI-vandrare.\n", antal, fro)
	if natt > 0 {
		fmt.Fprintf(ut, "Natten är %g minuter.\n", natt)
	}
	for _, mote := range moteslagen {
		if avtr != nil && mote != motet {
			continue
		}
		var motTider, langst, facklor, takter, guld, narmaste []int
		morker, doda, borjan := 0, 0, time.Now()
		ristade, satteUpp, gav, foljde, motesUtan := 0, 0, 0, 0, 0
		// Varför AI:n vände, och hur många som kom halvvägs till den
		// andras ingång.
		vande := map[string]int{}
		over, bada := 0, 0
		// Stegen i varje tema (teman.go).
		temaSteg := map[string]int{}
		// De kortaste vandringarna där de möttes och där de var nära utan
		// att mötas, att se på med samma frö i provläget.
		type kortast struct {
			fro           uint64
			takter, motet int
			narmast       int
		}
		var medMote, nara *kortast
		// Föremålen de bar upp, det de hade på sig, och hur många som gick
		// långsammare.
		uppburna, pa, tunga, gavor := 0, 0, 0, 0
		// Väckelserna, de delade händelserna och resten av det krönikan
		// säger mitt emellan (docs/vackelsen.md, docs/delade.md).
		mitt := map[string]int{}
		laganTandes := 0
		// Per personlighet: hur många, döda, guldet och hur långt de kom.
		type perPers struct {
			alla, doda   int
			guld, langst []int
		}
		perP := map[string]*perPers{}
		dodaKlass, allaKlass := map[string]int{}, map[string]int{}
		// Var de gick upp, och hur långt det var hem när de vände
		// (uppgangar.go).
		uppVid := map[string]int{}
		var hemAvst []int
		// Natten: hur många som blev kvar, gick upp vid schaktet och gick
		// upp tillsammans.
		kvar, vidSchaktet, tillsammans := 0, 0, 0
		// Händelserna som skedde och portarna de öppnade (handelser.go).
		var handelser []int
		portar := 0
		nytt := func() grund.Spel {
			l := nyLobby(d, 1)
			l.mote, l.provPers, l.natt = mote, provPers, natt
			return l
		}
		r := nyLobby(d, 1).regler(0)
		r.BaraAI = true
		err := grund.Simulera(nytt, r, antal, 2, fro, func(_ int, k *grund.Kvall) {
			l := k.Spel().(*lobby)
			if avtr != nil && l.avtryck != nil {
				l.avtryck.skriv(avtr)
			}
			if l.vand.Motet > 0 {
				motTider = append(motTider, l.vand.Motet/d.Takt.TakterISekunden)
				if medMote == nil || k.Takt() < medMote.takter {
					medMote = &kortast{fro: k.Fro.Nu, takter: k.Takt(), motet: l.vand.Motet}
				}
			} else if len(l.vand.V) == 2 {
				// Hur nära de kom varandra när de inte möttes (kronika.go).
				h, _ := narmast(l.vand.V[0], l.vand.V[1], 1<<30)
				narmaste = append(narmaste, h.Tal)
				if h.Tal <= d.Kronikan.NaraRutor && (nara == nil || k.Takt() < nara.takter) {
					nara = &kortast{fro: k.Fro.Nu, takter: k.Takt(), narmast: h.Tal}
				}
			}
			takter = append(takter, k.Takt())
			handelser = append(handelser, len(l.vand.Handelser))
			portar += len(l.vand.Oppnade)
			if n := l.vand.Natt; n != nil {
				vidSchaktet += len(n.Upp)
				if n.Tillsammans > 0 {
					tillsammans++
				}
			}
			overHar := 0
			for _, h := range l.vand.Mitt {
				mitt[h.Typ]++
			}
			for _, v := range l.vand.vandrare() {
				if v.Kropp != nil || v.Vackt {
					if v.Vackt || v.LagaTill > 0 {
						laganTandes++
					}
				}
				for s, t := range v.AIVande {
					vande[s] += t
				}
				dj := l.vand.djup
				for _, s := range v.Vag {
					temaSteg[dj.Chunk(golvdiv(s[0], dj.n), golvdiv(s[1], dj.n)).Tema]++
				}
				if halvvags(l.vand.djup, v) {
					over++
					overHar++
				}
				pp := perP[v.Personlighet]
				if pp == nil {
					pp = &perPers{}
					perP[v.Personlighet] = pp
				}
				pp.alla++
				pp.langst = append(pp.langst, v.LangstBort)
				if v.Dod {
					pp.doda++
				} else {
					pp.guld = append(pp.guld, v.Guld)
				}
				ristade += v.AIRistade
				satteUpp += v.AISatteUpp
				gav += v.AIGav
				gavor += v.AIGavForemal
				foljde += v.AIFoljde
				langst = append(langst, v.LangstBort)
				facklor = append(facklor, v.TogFacklor)
				if v.Morker {
					morker++
				}
				if v.Kvar {
					kvar++
				}
				if v.AIVande != nil {
					hemAvst = append(hemAvst, v.AIHemAvst)
				}
				if v.Uppe {
					switch sort := l.vand.djup.uppgangVid(v.X, v.Y); {
					case [2]int{v.X, v.Y} == v.Ingang:
						uppVid["egen"]++
					case sort == uppgangIngang:
						uppVid["andras"]++
					default:
						uppVid[sort]++
					}
					uppburna += len(v.Ryggsack) + len(v.Pa)
					pa += len(v.Pa)
				}
				if v.extraTakter(d) > 0 {
					tunga++
				}
				allaKlass[v.Klass]++
				if v.Dod {
					doda++
					dodaKlass[v.Klass]++
				} else {
					guld = append(guld, v.Guld)
				}
			}
			if overHar == 2 {
				bada++

			}
		})
		if err != nil {
			return err
		}
		// Samma vandringar när AI:n inte följer spår eller ljud.
		utan := func() grund.Spel {
			l := nytt().(*lobby)
			l.utanSpar = true
			return l
		}
		err = grund.Simulera(utan, r, antal, 2, fro, func(_ int, k *grund.Kvall) {
			if k.Spel().(*lobby).vand.Motet > 0 {
				motesUtan++
			}
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(ut, "\n%s:\n", mote)
		fmt.Fprintf(ut, "  Möttes i %d av %d (%.0f %%). Sekunder till mötet: %s.\n", len(motTider), antal, 100*float64(len(motTider))/float64(antal), spann(motTider))
		fmt.Fprintf(ut, "  När de inte möttes var de som närmast, i rutor: %s.\n", spann(narmaste))
		sek := func(t int) int { return t / d.Takt.TakterISekunden }
		if medMote != nil {
			fmt.Fprintf(ut, "  Kortast med möte: fröet %d, mötet efter %d sekunder och slut efter %d.\n", medMote.fro, sek(medMote.motet), sek(medMote.takter))
		}
		if nara != nil {
			fmt.Fprintf(ut, "  Kortast nära utan möte: fröet %d, %d rutor isär och slut efter %d sekunder.\n", nara.fro, nara.narmast, sek(nara.takter))
		}
		fmt.Fprintf(ut, "  Utan att följa spår möttes de i %d av %d (%.0f %%).\n", motesUtan, antal, 100*float64(motesUtan)/float64(antal))
		fmt.Fprintf(ut, "  AI:n ristade %d tecken, satte upp %d facklor, gav %d och följde spår eller ljud %d gånger.\n", ristade, satteUpp, gav, foljde)
		fmt.Fprintf(ut, "  Vände hem: för flykt %d gånger, för facklorna %d och längst bort %d.\n", vande["flykt"], vande["facklor"], vande["langst"])
		fmt.Fprintf(ut, "  Gick upp vid den egna ingången %d gånger, den andras %d, trappan %d, repet %d och rötterna %d.\n", uppVid["egen"], uppVid["andras"], uppVid["trappan"], uppVid["repet"], uppVid["rotterna"])
		if natt > 0 {
			fmt.Fprintf(ut, "  Natten: %d av %d vandrare blev kvar, %d gick upp vid ljusschaktet, och båda gick upp tillsammans i %d vandringar. Vände hem för natten %d gånger.\n", kvar, 2*antal, vidSchaktet, tillsammans, vande["natten"])
		}
		fmt.Fprintf(ut, "  Händelser per vandring: %s. Öppnade portar: %d.\n", spann(handelser), portar)
		fmt.Fprintf(ut, "  Rutor till den närmaste vägen upp när AI:n vände: %s.\n", spann(hemAvst))
		fmt.Fprintf(ut, "  Kom halvvägs till den andras ingång: %d av %d vandrare, båda i %d vandringar.\n", over, 2*antal, bada)
		fmt.Fprintf(ut, "  Stegen i varje tema: %s.\n", andelar(temaSteg, d.Djupet.Teman))
		fmt.Fprintf(ut, "  Längst från ingången, i rutor: %s.\n", spann(langst))
		fmt.Fprintf(ut, "  Väggfacklor tagna per vandrare: %s.\n", spann(facklor))
		fmt.Fprintf(ut, "  Gick i mörker: %d av %d vandrare.\n", morker, 2*antal)
		fmt.Fprintf(ut, "  Dog: %d av %d vandrare.", doda, 2*antal)
		for _, c := range d.Klasser {
			fmt.Fprintf(ut, " %s %d av %d.", c.Namn, dodaKlass[c.ID], allaKlass[c.ID])
		}
		fmt.Fprintf(ut, "\n  Guld upp per vandrare som gick upp: %s.\n", spann(guld))
		fmt.Fprintf(ut, "  Föremål upp: %d, av dem på sig %d. Gav varandra: %d. Bar för mycket i slutet: %d av %d vandrare.\n", uppburna, pa, gavor, tunga, 2*antal)
		fmt.Fprintf(ut, "  Lågor: %d, väckta %d. Delade händelser: %d. Skålar: %d. Hela medaljonger: %d.\n", laganTandes, mitt["vackelse"], mitt["delad"], mitt["skal"], mitt["medaljong"])
		for _, p := range d.AI.Personligheter {
			if pp := perP[p.ID]; pp != nil {
				fmt.Fprintf(ut, "  %s: dog %d av %d, guld upp %s, längst bort %s.\n", storForsta(p.Namn), pp.doda, pp.alla, spann(pp.guld), spann(pp.langst))
			}
		}
		fmt.Fprintf(ut, "  Vandringens längd i sekunder: %s. Tog %s att simulera.\n", spann(sekunderAv(takter, d)), time.Since(borjan).Round(time.Millisecond))
	}
	return nil
}

// halvvags är om vandraren kom halvvägs till den andras ingång, över
// kolumnen mitt emellan dem.
func halvvags(dj *Djup, v *vandrare) bool {
	grans := (dj.Ingang(0)[0] + dj.Ingang(1)[0]) / 2
	vast := v.Ingang[0] < grans
	for _, s := range v.Vag {
		if (s[0] < grans) != vast {
			return true
		}
	}
	return false
}

func sekunderAv(takter []int, d *Data) []int {
	ut := make([]int, len(takter))
	for i, t := range takter {
		ut[i] = t / d.Takt.TakterISekunden
	}
	return ut
}

// andelar skriver hur stor del av antalet varje tema har, i temanas ordning.
func andelar(antal map[string]int, teman []Temadata) string {
	summa := 0
	for _, a := range antal {
		summa += a
	}
	ut := ""
	for i, t := range teman {
		if i > 0 {
			ut += ", "
		}
		ut += fmt.Sprintf("%s %.0f %%", t.ID, 100*float64(antal[t.ID])/float64(max(1, summa)))
	}
	return ut
}

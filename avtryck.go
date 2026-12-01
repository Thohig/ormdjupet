package main

// Avtrycken (docs/samma-fro.md): ett kort tal för varje takt i
// vandringen, av var vandrarna står, liven, facklorna, guldet och
// varelserna. Simuleringen skriver dem (-avtryck), och spelledarens
// webbläsare hämtar dem på /spelledare/avtryck, så att provet
// (verktyg/froprov.mjs) kan se om samma frö gav samma vandring i
// simuleringen, med den lokala servern och i skalet. Hela läget sparas
// var tionde takt, för att se vad som skilde. Avtrycken kommer inte med i
// bilden och skickas inte till sidorna.

import (
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"strings"

	"djupet/grund"
)

// lageVar är hur ofta hela läget sparas, i takter.
const lageVar = 10

// avtryck är vandringens avtryck: ett per takt från den första, och
// hela läget var lageVar takt.
type avtryck struct {
	Fro  uint64 `json:"fro"`
	Mote string `json:"mote"`
	// Forsta är takten för det första avtrycket. Efter en omladdning
	// börjar avtrycken om från takten då.
	Forsta  int            `json:"forsta"`
	Avtryck []uint32       `json:"avtryck"`
	Lage    map[int]string `json:"lage"`
}

// lage är vandringens läge efter en takt, som text.
func (w *vandring) lage() string {
	var b strings.Builder
	for n, v := range w.vandrare() {
		fmt.Fprintf(&b, "v%d %d,%d liv %d fackla %d/%d guld %d", n, v.X, v.Y, v.Liv, v.Fackla, v.Facklor, v.Guld)
		if v.Uppe {
			b.WriteString(" uppe")
		}
		if v.Dod {
			b.WriteString(" död")
		}
		b.WriteString("; ")
	}
	for _, e := range w.Varelser {
		fmt.Fprintf(&b, "e%d %d,%d %d; ", e.ID, e.X, e.Y, e.Liv)
	}
	return b.String()
}

// taAvtryck lägger till takten i avtrycken.
func (l *lobby) taAvtryck(k *grund.Kvall, takt int) {
	if l.vand == nil {
		return
	}
	if l.avtryck == nil {
		l.borjaAvtryck(k)
	}
	if len(l.avtryck.Avtryck) == 0 {
		l.avtryck.Forsta = takt
	}
	s := l.vand.lage()
	h := fnv.New32a()
	h.Write([]byte(s))
	l.avtryck.Avtryck = append(l.avtryck.Avtryck, h.Sum32())
	if takt%lageVar == 0 {
		l.avtryck.Lage[takt] = s
	}
}

// borjaAvtryck börjar om avtrycken för en ny vandring.
func (l *lobby) borjaAvtryck(k *grund.Kvall) {
	l.avtryck = &avtryck{Fro: k.Fro.Nu, Mote: l.mote, Lage: map[int]string{}}
}

// skriv skriver avtrycken som simuleringen ger dem: en rad med
// fröet och mötesläget, sedan en rad per takt, med läget var lageVar
// takt.
func (a *avtryck) skriv(ut io.Writer) {
	fmt.Fprintf(ut, "frö %d %s\n", a.Fro, a.Mote)
	for i, h := range a.Avtryck {
		takt := a.Forsta + i
		if s, ok := a.Lage[takt]; ok {
			fmt.Fprintf(ut, "%d %08x %s\n", takt, h, s)
		} else {
			fmt.Fprintf(ut, "%d %08x\n", takt, h)
		}
	}
}

// visaAvtryck ger spelledarens webbläsare avtrycken för den senaste
// vandringen.
func (v *vard) visaAvtryck(w http.ResponseWriter, _ *http.Request) {
	var a avtryck
	v.k.Gor(func() {
		if v.l.avtryck != nil {
			a = *v.l.avtryck
			a.Avtryck = append([]uint32(nil), a.Avtryck...)
			a.Lage = make(map[int]string, len(v.l.avtryck.Lage))
			for t, s := range v.l.avtryck.Lage {
				a.Lage[t] = s
			}
		}
	})
	w.Header().Set("Cache-Control", "no-store")
	grund.SkrivJSON(w, http.StatusOK, a)
}

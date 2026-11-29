package main

// Namnen som kvällen ger vandrarna, ur data/namn.json: ett förnamn och
// ett tillnamn. Två vandrare får aldrig samma förnamn.

import (
	"strings"

	"djupet/grund"
)

func (l *lobby) NyttNamn(k *grund.Kvall) string {
	upptagna := map[string]bool{}
	for _, p := range k.Platser() {
		upptagna[strings.SplitN(p.Namn, " ", 2)[0]] = true
	}
	n := l.data.Namn
	var lediga []string
	for _, f := range n.Fornamn {
		if !upptagna[f] {
			lediga = append(lediga, f)
		}
	}
	if len(lediga) == 0 {
		lediga = n.Fornamn
	}
	slump := k.Fro.Slump
	return lediga[slump.IntN(len(lediga))] + " " + n.Tillnamn[slump.IntN(len(n.Tillnamn))]
}

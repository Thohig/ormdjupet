package main

// Simuleringen av striden (go run . -strid 2000): varje klass möter varje
// varelse många gånger, en mot en, med siffrorna i data/klasser.json,
// data/varelser.json och data/strid.json och samma regler som i spelet
// (strid.go): träffchansen, en träff tar ett liv av varelsen och varelsens
// skada av vandraren, Magikern slår på avstånd medan varelsen kommer
// närmare, och Tjuven börjar med ett hugg i ryggen. Den skriver hur ofta
// klassen vinner och hur många liv det kostar, så att klasserna går att
// jämföra utan AI:n (docs/ensam.md).

import (
	"fmt"
	"io"
	"math/rand/v2"
)

// duell spelar en strid mellan klassen c och varelsen t, i takter, och
// svarar med om vandraren vann och hur många liv hen förlorade.
func (d *Data) duell(c *Klass, t *Varelsetyp, r *rand.Rand) (bool, int) {
	tps := float64(d.Takt.TakterISekunden)
	liv := d.Strid.Liv + c.Liv
	start := liv
	vliv := t.Liv
	traffar := func(kraft, forsvar int) bool {
		tr := d.Strid.Traff
		chans := max(tr.Min, min(tr.Max, tr.Bas+tr.PerSteg*float64(kraft-forsvar)))
		return r.Float64()*100 < chans
	}
	// Magikern ser varelsen på avstånd och slår medan den kommer; de andra
	// möter den när den står bredvid.
	avst := 1
	if c.varde("avstand", 0) > 0 {
		avst = max(1, min(t.Syn, int(c.varde("avstand", 0))))
	}
	slag := int(c.SlagSek * tps)
	vslag := int(t.SlagSek * tps)
	steg := max(1, int(t.StegSek*tps))
	nastaSlag, nastaV, nastaSteg := 0, vslag, steg
	// Hugget i ryggen (docs/tjuven.md): Tjuven, som varelserna ser på
	// kortare håll, hinner först, och slaget tar ryggstot liv.
	if rs := int(c.varde("ryggstot", 0)); rs > 0 {
		vliv -= rs
		nastaSlag = slag
	}
	for takt := 0; takt < 6000 && liv > 0 && vliv > 0; takt++ {
		if avst > 1 && takt >= nastaSteg {
			avst--
			nastaSteg = takt + steg
			if avst == 1 {
				nastaV = takt + vslag
			}
		}
		if takt >= nastaSlag {
			kraft := c.Kraft
			if avst <= 1 {
				kraft += int(c.varde("narstrid", 0))
			}
			if traffar(kraft, t.Forsvar) {
				vliv--
			}
			nastaSlag = takt + slag
		}
		if avst <= 1 && vliv > 0 && takt >= nastaV {
			if traffar(t.Kraft, c.Forsvar) {
				liv -= t.Skada
			}
			nastaV = takt + vslag
		}
	}
	return vliv <= 0 && liv > 0, start - max(0, liv)
}

// simuleraStrid skriver hur varje klass klarar varje varelse.
func simuleraStrid(d *Data, antal int, fro uint64, ut io.Writer) {
	r := rand.New(rand.NewPCG(fro, 1))
	fmt.Fprintf(ut, "Striden, %d dueller per klass och varelse (vinner %%, liv förlorade i snitt):\n", antal)
	fmt.Fprintf(ut, "%-12s", "")
	for _, t := range d.Varelser.Typer {
		fmt.Fprintf(ut, " %16s", t.ID)
	}
	fmt.Fprintln(ut)
	for i := range d.Klasser {
		c := &d.Klasser[i]
		fmt.Fprintf(ut, "%-12s", c.ID)
		for j := range d.Varelser.Typer {
			t := &d.Varelser.Typer[j]
			vann, liv := 0, 0
			for range antal {
				v, l := d.duell(c, t, r)
				if v {
					vann++
				}
				liv += l
			}
			fmt.Fprintf(ut, " %8.0f%% %5.2f", 100*float64(vann)/float64(antal), float64(liv)/float64(antal))
		}
		fmt.Fprintln(ut)
	}
}

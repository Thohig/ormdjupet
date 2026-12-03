package main

// Simuleringen av striden (go run . -strid 2000): vandraren möter varje
// varelse många gånger, en mot en, med siffrorna i data/klasser.json,
// data/varelser.json och data/strid.json och samma regler som i spelet
// (strid.go): träffchansen, en träff tar ett liv av varelsen och varelsens
// skada av vandraren, och den som slår på avstånd, med trollstaven, slår
// medan varelsen kommer närmare, och hugget i ryggen kommer först. Den
// skriver hur ofta vandraren vinner och hur många liv det kostar, med och
// utan staven (docs/en-vandrare.md), och med och utan hugget: en varelse
// som jagar vandraren har sett henom först och får inget hugg i ryggen
// (docs/provspelet-5.md).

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
	// Med staven ser vandraren varelsen på avstånd och slår medan den
	// kommer; utan den möter hen den när den står bredvid.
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
	fmt.Fprintf(ut, "%-28s", "")
	for _, t := range d.Varelser.Typer {
		fmt.Fprintf(ut, " %16s", t.ID)
	}
	fmt.Fprintln(ut)
	// Varje klass, och med varje föremål som slår på avstånd, som
	// trollstaven (docs/en-vandrare.md).
	var klasser []Klass
	for _, c := range d.Klasser {
		klasser = append(klasser, c)
		for _, f := range d.Foremal.Typer {
			if a := f.Varden["avstand"]; a > 0 {
				m := Klass(c)
				m.ID = c.ID + "+" + f.ID
				m.Varden = map[string]float64{"avstand": c.varde("avstand", 0) + a}
				for k, v := range c.Varden {
					if k != "avstand" {
						m.Varden[k] = v
					}
				}
				klasser = append(klasser, m)
			}
		}
	}
	// Den som hugger i ryggen mäts också mot en varelse som jagar henom.
	var alla []Klass
	for _, c := range klasser {
		alla = append(alla, c)
		if c.varde("ryggstot", 0) > 0 {
			m := Klass(c)
			m.ID = c.ID + ", jagad"
			m.Varden = map[string]float64{}
			for k, v := range c.Varden {
				if k != "ryggstot" {
					m.Varden[k] = v
				}
			}
			alla = append(alla, m)
		}
	}
	klasser = alla
	for i := range klasser {
		c := &klasser[i]
		fmt.Fprintf(ut, "%-28s", c.ID)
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

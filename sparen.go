package main

// Spåren av den andra (docs/sparen.md): det man ser av att den andra har
// varit här. Fotspåren läggs på rutan vandraren lämnar och bleknar bort
// efter fotspar_sekunder; man ser bara den andras, och bara där man ser.

import (
	"sort"

	"djupet/grund"
)

// Spardata är spårens siffror ur data/sparen.json.
type Spardata struct {
	FotsparSek float64 `json:"fotspar_sekunder"`
}

func (d *Spardata) kontrollera(k *grund.Kontroll) {
	const fil = "sparen.json"
	if d.FotsparSek < 5 || d.FotsparSek > 1800 {
		k.Fel(fil, "fotspar_sekunder ska vara 5–1800 (%g)", d.FotsparSek)
	}
}

// fotspar är ett fotspår: takten då det lades och hållet vandraren gick.
type fotspar struct {
	Takt int `json:"t"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
}

// laggSpar lägger ett fotspår på rutan vandraren lämnade. Ett nytt spår på
// samma ruta ersätter det gamla.
func (v *vandrare) laggSpar(takt int) {
	if v.Spar == nil {
		v.Spar = map[string]fotspar{}
	}
	v.Spar[chunkNyckel(v.FranX, v.FranY)] = fotspar{takt, v.X - v.FranX, v.Y - v.FranY}
}

// glomSpar tar bort fotspåren som har bleknat bort. Den körs då och då,
// inte varje takt.
func (w *vandring) glomSpar(takt int, d *Data) {
	if takt%50 != 0 {
		return
	}
	grans := d.takter(d.Sparen.FotsparSek)
	for _, v := range w.V {
		for k, f := range v.Spar {
			if takt-f.Takt >= grans {
				delete(v.Spar, k)
			}
		}
	}
}

// sparvy är ett fotspår som sidan ritar.
type sparvy struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Nr   int `json:"nr"`
	Takt int `json:"takt"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
}

// syndaSpar ger den andras fotspår på rutor jag ser nu.
func (l *lobby) syndaSpar(jag *vandrare, nr, takt int) []sparvy {
	if jag.Uppe || jag.Dod {
		return nil
	}
	grans := l.data.takter(l.data.Sparen.FotsparSek)
	var ut []sparvy
	for n, w := range l.vand.V {
		if n == nr {
			continue
		}
		for k, f := range w.Spar {
			x, y, ok := tolkaChunkNyckel(k)
			if ok && takt-f.Takt < grans && jag.ser(x, y) {
				ut = append(ut, sparvy{x, y, n, f.Takt, f.DX, f.DY})
			}
		}
	}
	sort.Slice(ut, func(i, j int) bool { return ut[i].Y < ut[j].Y || ut[i].Y == ut[j].Y && ut[i].X < ut[j].X })
	return ut
}

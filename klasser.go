package main

// Klasserna (docs/varelserna.md, docs/en-vandrare.md): spelet har en enda
// klass, vandraren, som ingen väljer. Klassen ger liv, kraft och försvar,
// hur fort man slår, och förmågor (varden), som spelet läser på de ställen
// där de gäller. Mekaniken för fler klasser står kvar.

import (
	"encoding/json"

	"djupet/grund"
)

// Klass är en klass ur data/klasser.json.
type Klass struct {
	ID      string             `json:"id"`
	Namn    string             `json:"namn"`
	Bild    string             `json:"bild,omitempty"` // spelkortets motiv, annars id:t
	Text    string             `json:"text"`
	Styrka  string             `json:"styrka"`
	Svaghet string             `json:"svaghet"`
	Liv     int                `json:"liv"`
	Kraft   int                `json:"kraft"`
	Forsvar int                `json:"forsvar"`
	SlagSek float64            `json:"slag_sekunder"`
	Varden  map[string]float64 `json:"varden"`
}

// kanda är förmågorna som spelet läser i varden.
var kandaVarden = map[string]bool{
	"kistguld": true, "kisttid": true, "ser_fallor": true, "avstand": true, "syn_mot": true, "ryggstot": true,
}

func kontrolleraKlasser(k *grund.Kontroll, kl []Klass) {
	const fil = "klasser.json"
	if len(kl) == 0 {
		k.Fel(fil, "inga klasser")
	}
	sett := map[string]bool{}
	for i, c := range kl {
		if c.ID == "" || sett[c.ID] {
			k.Fel(fil, "klass %d saknar id eller har samma som en annan (%q)", i+1, c.ID)
		}
		sett[c.ID] = true
		if c.Namn == "" || c.Styrka == "" || c.Svaghet == "" {
			k.Fel(fil, "%s saknar namn, styrka eller svaghet", c.ID)
		}
		if c.Liv < -3 || c.Liv > 5 || c.Kraft < 0 || c.Kraft > 6 || c.Forsvar < 0 || c.Forsvar > 6 {
			k.Fel(fil, "%s: liv ska vara −3–5, kraft och forsvar 0–6", c.ID)
		}
		if c.SlagSek < 0.2 || c.SlagSek > 5 {
			k.Fel(fil, "%s: slag_sekunder ska vara 0,2–5 (%g)", c.ID, c.SlagSek)
		}
		for v := range c.Varden {
			if !kandaVarden[v] {
				k.Fel(fil, "%s: okänt värde %q", c.ID, v)
			}
		}
	}
}

// klass ger klassen med id, eller den första.
func (d *Data) klass(id string) *Klass {
	for i := range d.Klasser {
		if d.Klasser[i].ID == id {
			return &d.Klasser[i]
		}
	}
	return &d.Klasser[0]
}

// varde ger en av klassens förmågor, eller annars om klassen inte har den.
func (c *Klass) varde(namn string, annars float64) float64 {
	if v, ok := c.Varden[namn]; ok {
		return v
	}
	return annars
}

// klassvy är det lobbyn visar om en klass.
type klassvy struct {
	ID      string `json:"id"`
	Bild    string `json:"bild"`
	Namn    string `json:"namn"`
	Text    string `json:"text"`
	Styrka  string `json:"styrka"`
	Svaghet string `json:"svaghet"`
}

// valjKlass tar emot ett klassval i lobbyn.
func (l *lobby) valjKlass(nr int, raw []byte) bool {
	var m struct {
		Klass string `json:"klass"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return false
	}
	for _, c := range l.data.Klasser {
		if c.ID == m.Klass {
			if l.klass == nil {
				l.klass = map[int]string{}
			}
			l.klass[nr] = c.ID
			return true
		}
	}
	return false
}

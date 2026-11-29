package main

// Lobbyn: Djupet som spel ovanpå grunden (grund.Spel). Det enda som finns
// än är lobbyn, där var och en av de två har en prick och ett slumpat namn
// och trycker Redo. Vandringen kommer med takten i steg 2
// (docs/grunden.md), så metoderna för omgången gör inget än.

import (
	"encoding/json"

	"djupet/grund"
)

// loggrader är så många rader av loggen som sidorna får.
const loggrader = 12

type lobby struct {
	data *Data
	min  int          // så många som behövs för att båda ska vara redo
	redo map[int]bool // platserna som har tryckt Redo
	logg []loggrad
}

// loggrad är en rad i loggen: nyckeln och värdena, så att raden skrivs
// på kvällens språk när den skickas, också efter ett språkbyte.
type loggrad struct {
	Key  string   `json:"key"`
	Vars []string `json:"vars,omitempty"`
}

func nyLobby(d *Data, min int) *lobby {
	return &lobby{data: d, min: max(1, min), redo: map[int]bool{}}
}

// regler ger kvällens regler. Frånvaron räknas i sekunder från steg 2,
// när takten finns; till dess finns inga rundor att räkna.
func (l *lobby) regler() grund.Regler {
	return grund.Regler{MaxPlatser: maxPlatser}
}

func (l *lobby) logga(key string, vars ...string) {
	l.logg = append(l.logg, loggrad{key, vars})
	if len(l.logg) > loggrader {
		l.logg = l.logg[len(l.logg)-loggrader:]
	}
}

func (l *lobby) Meddelande(k *grund.Kvall, kl *grund.Klient, typ string, _ []byte) {
	p := kl.Plats()
	if typ != "redo" || p == nil || k.Fas() != grund.FasLobby {
		return
	}
	l.redo[p.Nr] = !l.redo[p.Nr]
	k.Sand()
}

// arRedo är sant för AI-kamraten och för en människa som har tryckt Redo.
func (l *lobby) arRedo(p *grund.Plats) bool { return p.AI || l.redo[p.Nr] }

// allaRedo är sant när alla anslutna människor har tryckt Redo och de är
// minst så många som behövs, AI-kamraten inräknad.
func (l *lobby) allaRedo(k *grund.Kvall) bool {
	antal, manniskor := 0, 0
	for _, p := range k.Platser() {
		switch {
		case p.AI:
			antal++
		case p.Ansluten():
			if !l.redo[p.Nr] {
				return false
			}
			antal++
			manniskor++
		}
	}
	return manniskor > 0 && antal >= l.min
}

// spelarvy är Djupets del av det spelarsidan får.
type spelarvy struct {
	Sprak      string   `json:"sprak"`
	Spelledare bool     `json:"spelledare,omitempty"`
	Redo       []int    `json:"redo"`
	Minst      int      `json:"minst"`
	AllaRedo   bool     `json:"allaRedo,omitempty"`
	Logg       []string `json:"logg"`
}

func (l *lobby) Tillstand(k *grund.Kvall, p *grund.Plats) any {
	v := spelarvy{Sprak: l.data.Sprak, Redo: []int{}, Minst: l.min, AllaRedo: l.allaRedo(k), Logg: []string{}}
	for _, r := range l.logg {
		v.Logg = append(v.Logg, l.data.Text(r.Key, r.Vars...))
	}
	for _, q := range k.Platser() {
		if l.arRedo(q) {
			v.Redo = append(v.Redo, q.Nr)
		}
	}
	if p != nil {
		v.Spelledare = p.Spelledare()
	}
	return v
}

// Omgången finns inte än; ingen startar den.

func (l *lobby) BorjaOmgang(*grund.Kvall)                             {}
func (l *lobby) ArKvar(*grund.Kvall, *grund.Plats) bool               { return false }
func (l *lobby) GiltigOnskan(*grund.Kvall, *grund.Plats, string) bool { return false }
func (l *lobby) AIOnskan(*grund.Kvall, *grund.Plats) string           { return "" }
func (l *lobby) Takt(*grund.Kvall, map[int]string) bool               { return true }

func (l *lobby) Handelse(_ *grund.Kvall, h grund.Handelse) {
	namn := h.Plats.Namn
	switch h.Typ {
	case grund.HandelseNy:
		l.logga("logg_ny", "namn", namn)
	case grund.HandelseBort:
		delete(l.redo, h.Plats.Nr)
		l.logga("logg_bort", "namn", namn)
	case grund.HandelseBorta:
		delete(l.redo, h.Plats.Nr)
		l.logga("logg_borta", "namn", namn)
	case grund.HandelseTillbaka:
		l.logga("logg_tillbaka", "namn", namn)
	case grund.HandelseAnnanFlik:
		l.logga("logg_annanflik", "namn", namn)
	}
}

// lobbybild är lobbyns del av ögonblicksbilden (grund/bild.go).
type lobbybild struct {
	Redo []int     `json:"redo"`
	Logg []loggrad `json:"logg"`
}

func (l *lobby) Bild(*grund.Kvall) (json.RawMessage, error) {
	b := lobbybild{Redo: []int{}, Logg: l.logg}
	for nr, r := range l.redo {
		if r {
			b.Redo = append(b.Redo, nr)
		}
	}
	return json.Marshal(b)
}

func (l *lobby) Atersta(_ *grund.Kvall, raw json.RawMessage) error {
	var b lobbybild
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	l.redo = map[int]bool{}
	for _, nr := range b.Redo {
		l.redo[nr] = true
	}
	l.logg = b.Logg
	return nil
}

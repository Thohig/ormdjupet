package main

// Det spelaren gör med kvällen (docs/ensam.md): Gå ner, Till lobbyn och
// fröet med POST till /spelledare/... (grund.Atgard), och läget på
// /spelledare/status för proven. Värdsidan är borta; spelet är för en.
// Sidornas texter på kvällens språk ligger på /texter/.

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"djupet/grund"
)

// vard är det spelarsidan och proven behöver av kvällen.
type vard struct {
	k        *grund.Kvall
	l        *lobby
	mapp     string        // -data
	inst     Installningar // gäller nu; ändras med låset taget
	spara    func(Installningar) error
	adresser func() []string // adresserna spelarna öppnar
	stang    func()
	// sida är sant när kvällen körs i skalet, och spelarna kommer med
	// länken i stället för en adress på samma wifi.
	sida bool

	// matt är takten och tiden vid förra frågan om läget, för att visa
	// hur många takter i sekunden kvällen hinner.
	mattTakt int
	mattTid  time.Time
	takterPS float64
}

func (v *vard) rutter(mux *http.ServeMux) {
	mux.HandleFunc("GET /texter/{sida}", v.texter)
	mux.HandleFunc("GET /spelledare/status", grund.BaraLokal(v.status))
	mux.HandleFunc("/spelledare/installningar", grund.Atgard(v.installningar))
	mux.HandleFunc("/spelledare/fro", grund.Atgard(v.fro))
	mux.HandleFunc("/spelledare/ner", grund.Atgard(v.gor(func() error { return v.l.gaNer(v.k) })))
	mux.HandleFunc("/spelledare/avsluta", grund.Atgard(v.gor(func() error { return v.l.avsluta(v.k) })))
	mux.HandleFunc("/spelledare/lobby", grund.Atgard(v.gor(func() error { return v.l.tillLobbyn(v.k) })))
	mux.HandleFunc("/spelledare/stang", grund.Atgard(func(w http.ResponseWriter, r *http.Request) {
		v.k.Gor(func() { v.l.logga("logg_stanger"); v.k.Sand() })
		grund.SkrivJSON(w, http.StatusOK, map[string]bool{"ok": true})
		go v.stang()
	}))
}

// texter ger spelarsidans eller värdsidans texter på kvällens språk.
func (v *vard) texter(w http.ResponseWriter, r *http.Request) {
	var d *Data
	v.k.Gor(func() { d = v.l.data })
	var texter map[string]string
	switch r.PathValue("sida") {
	case "spelarsidan.json":
		texter = d.Spelarsidan
	case "vardsidan.json":
		texter = d.Vardsidan
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	grund.SkrivJSON(w, http.StatusOK, map[string]any{"sprak": d.Sprak, "texter": texter})
}

// fel svarar med ett besked till spelledaren.
func (v *vard) fel(w http.ResponseWriter, key string, vars ...string) {
	var text string
	v.k.Gor(func() { text = v.l.data.Vardtext(key, vars...) })
	grund.SkrivJSON(w, http.StatusBadRequest, map[string]string{"fel": text})
}

// gor kör f med låset taget och svarar med läget, eller med ett besked när
// det inte gick.
func (v *vard) gor(f func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		v.k.Gor(func() { err = f() })
		if err != nil {
			v.fel(w, "server_inte_nu")
			return
		}
		v.status(w, r)
	}
}

// Vardplats är en plats som värdsidan visar den.
type Vardplats struct {
	grund.PlatsVy
	Redo bool `json:"redo,omitempty"`
	Uppe bool `json:"uppe,omitempty"`
	// Klass är klassen vandraren har valt, och Dod om hen dog under
	// vandringen. Värdsidan visar klassens motiv (docs/stamningen.md).
	Klass string `json:"klass,omitempty"`
	Dod   bool   `json:"dod,omitempty"`
}

// Vardvy är läget på värdsidan. Den visar inget av vandringen, så att
// spelledaren kan spela med.
type Vardvy struct {
	Fas           grund.Fas     `json:"fas"`
	Tid           float64       `json:"tid"`      // sekunder sedan vandringen började, i takter
	TakterPS      float64       `json:"takterPS"` // takter i sekunden sedan förra frågan
	Pausad        bool          `json:"pausad"`
	AllaRedo      bool          `json:"allaRedo"`
	Minst         int           `json:"minst"`
	Platser       []Vardplats   `json:"platser"`
	Installningar Installningar `json:"installningar"`
	Fro           struct {
		Nu    uint64 `json:"nu"`
		Nasta uint64 `json:"nasta"`
		Max   uint64 `json:"max"`
	} `json:"fro"`
	Adresser []string `json:"adresser"`
	Stangd   bool     `json:"stangd"`
	Sida     bool     `json:"sida"` // kvällen körs i skalet
	// Natten (natten.go): längderna att välja mellan, raderna under natten
	// som har kommit, med sekunderna, när djupet dånade och om det har
	// grytt.
	Nattval   []int      `json:"nattval"`
	Nattrader []nattpost `json:"nattrader,omitempty"`
	Danat     float64    `json:"danat,omitempty"`
	Grytt     bool       `json:"grytt,omitempty"`
}

// nattpost är en rad under natten i loggboken, med sekunderna in i natten.
type nattpost struct {
	Tid  float64 `json:"tid"`
	Text string  `json:"text"`
}

func (v *vard) status(w http.ResponseWriter, _ *http.Request) {
	var vy Vardvy
	v.k.Gor(func() {
		k := v.k
		vy = Vardvy{
			Fas: k.Fas(), Pausad: k.Pausad(), AllaRedo: v.l.allaRedo(k), Minst: v.l.minst(),
			Tid:     (time.Duration(k.Takt()) * k.Regler().Takt).Seconds(),
			Platser: []Vardplats{}, Installningar: v.inst, Stangd: k.Stangd(),
		}
		v.matTakten(k)
		vy.TakterPS = v.takterPS
		for _, p := range k.Platser() {
			vp := Vardplats{PlatsVy: p.Vy(), Redo: v.l.arRedo(p), Klass: v.l.klass[p.Nr]}
			if w := v.l.vandrare(p); w != nil && k.Fas() != grund.FasLobby {
				vp.Uppe, vp.Dod, vp.Klass = w.Uppe, w.Dod, w.Klass
			}
			vy.Platser = append(vy.Platser, vp)
		}
		vy.Fro.Nu, vy.Fro.Nasta, vy.Fro.Max = k.Fro.Nu, k.Fro.Nasta, grund.MaxFro
		if k.Fas() != grund.FasLobby && v.l.vand != nil {
			if n := v.l.vand.Natt; n != nil {
				sek := func(t int) float64 { return (time.Duration(t) * k.Regler().Takt).Seconds() }
				for _, r := range v.l.data.Stamningen.Natten[:min(n.Rader, len(v.l.data.Stamningen.Natten))] {
					vy.Nattrader = append(vy.Nattrader, nattpost{sek(int(r.Del * float64(n.Langd))), r.Text})
				}
				if n.Danat > 0 {
					vy.Danat = sek(n.Danat)
				}
				vy.Grytt = n.Grytt
			}
		}
		vy.Nattval = v.l.data.Natten.Langder
	})
	vy.Adresser = v.adresser()
	vy.Sida = v.sida
	grund.SkrivJSON(w, http.StatusOK, vy)
}

// matTakten räknar hur många takter i sekunden kvällen har hunnit sedan
// förra mätningen, högst en gång i halvsekunden. Anropas med låset taget.
func (v *vard) matTakten(k *grund.Kvall) {
	nu := time.Now()
	if k.Fas() != grund.FasOmgang || k.Pausad() {
		v.mattTid, v.takterPS = time.Time{}, 0
		return
	}
	if v.mattTid.IsZero() || k.Takt() < v.mattTakt {
		v.mattTakt, v.mattTid = k.Takt(), nu
		return
	}
	if d := nu.Sub(v.mattTid); d >= time.Second/2 {
		v.takterPS = float64(k.Takt()-v.mattTakt) / d.Seconds()
		v.mattTakt, v.mattTid = k.Takt(), nu
	}
}

// installningar tar emot inställningarna: nattens längd, för nästa
// vandring. Språket går inte att byta mitt i en vandring.
func (v *vard) installningar(w http.ResponseWriter, r *http.Request) {
	var ny Installningar
	if json.NewDecoder(r.Body).Decode(&ny) != nil {
		v.fel(w, "server_inte_nu")
		return
	}
	ny = ny.normalisera()
	var data *Data
	if ny.Sprak != v.inst.Sprak {
		var err error
		if data, _, err = lasData(v.mapp, ny.Sprak); err != nil {
			v.fel(w, "server_fel_sprak", "fel", err.Error())
			return
		}
	}
	inteNu := false
	v.k.Gor(func() {
		if data != nil && v.k.Fas() == grund.FasOmgang {
			inteNu = true
			return
		}
		if data != nil {
			v.l.data = data
		}
		v.inst = ny
		if !v.l.nattLast {
			v.l.natt = v.l.data.nattMinuter(ny.Natt)
		}
		v.k.Sand()
	})
	if inteNu {
		v.fel(w, "server_inte_nu")
		return
	}
	if err := v.spara(ny); err != nil {
		v.fel(w, "server_sparas_inte", "fel", err.Error())
		return
	}
	v.status(w, r)
}

// fro sätter nästa vandrings frö, eller slumpar ett nytt med 0.
func (v *vard) fro(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Fro uint64 `json:"fro"`
	}
	ok := false
	if json.NewDecoder(r.Body).Decode(&b) == nil {
		v.k.Gor(func() {
			ok = v.k.Fro.SattNasta(b.Fro)
			v.k.Andrad()
		})
	}
	if !ok {
		v.fel(w, "server_fel_fro", "max", strconv.Itoa(grund.MaxFro))
		return
	}
	v.status(w, r)
}

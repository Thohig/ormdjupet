package main

// Värdsidan: det spelledaren ser och gör (klient/vardsida.html). Sidan
// frågar efter läget på /spelledare/status och gör det spelledaren väljer
// med POST till /spelledare/... (grund.Atgard). Sidornas texter på kvällens
// språk ligger på /texter/.

import (
	"encoding/json"
	"net/http"
	"strconv"

	"djupet/grund"
)

// vard är det värdsidan behöver.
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
}

func (v *vard) rutter(mux *http.ServeMux) {
	mux.HandleFunc("GET /texter/{sida}", v.texter)
	mux.HandleFunc("GET /spelledare/status", grund.BaraLokal(v.status))
	mux.HandleFunc("/spelledare/installningar", grund.Atgard(v.installningar))
	mux.HandleFunc("/spelledare/fro", grund.Atgard(v.fro))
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

// Vardplats är en plats som värdsidan visar den.
type Vardplats struct {
	grund.PlatsVy
	Redo bool `json:"redo,omitempty"`
}

// Vardvy är läget på värdsidan. Den visar inget av vandringen, så att
// spelledaren kan spela med.
type Vardvy struct {
	Fas           grund.Fas     `json:"fas"`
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
}

func (v *vard) status(w http.ResponseWriter, _ *http.Request) {
	var vy Vardvy
	v.k.Gor(func() {
		k := v.k
		vy = Vardvy{
			Fas: k.Fas(), AllaRedo: v.l.allaRedo(k), Minst: v.l.min,
			Platser: []Vardplats{}, Installningar: v.inst, Stangd: k.Stangd(),
		}
		for _, p := range k.Platser() {
			vy.Platser = append(vy.Platser, Vardplats{
				PlatsVy: grund.PlatsVy{
					Nr: p.Nr, Namn: p.Namn, AI: p.AI, Overtagen: p.Overtagen,
					Ansluten: p.AI || p.Ansluten(), Spelledare: p.Spelledare(),
				},
				Redo: v.l.arRedo(p),
			})
		}
		vy.Fro.Nu, vy.Fro.Nasta, vy.Fro.Max = k.Fro.Nu, k.Fro.Nasta, grund.MaxFro
	})
	vy.Adresser = v.adresser()
	vy.Sida = v.sida
	grund.SkrivJSON(w, http.StatusOK, vy)
}

// installningar tar emot det spelledaren valde under Inför nästa vandring.
// AI-kamraten gäller direkt i lobbyn, och språket i lobbyn och slutet.
// Frånvaron sparas och gäller när vandringen finns (steg 2).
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
		v.k.SattAI(ny.AI)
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

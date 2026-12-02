package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"djupet/grund"
)

func provdata(t *testing.T, sprak string) *Data {
	t.Helper()
	d, _, err := lasData("", sprak)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDatafilernaPaBadaSpraken(t *testing.T) {
	for _, s := range sprakkoder {
		d := provdata(t, s)
		if d.Sprak != s || d.Text("redo") == "" || d.Vardtext("rubrik") == "" {
			t.Errorf("%s: texterna saknas", s)
		}
	}
}

func TestAlltArOversatt(t *testing.T) {
	kalla := datakalla("")
	for _, s := range sprakkoder[1:] {
		for _, namn := range datafiler {
			orig, _, _ := kalla.LasFil(namn)
			tr, _, _ := kalla.LasOversattning(s, namn)
			rp, err := grund.JamforOversattning(orig, tr, oversattning)
			if err != nil {
				t.Fatal(err)
			}
			if len(rp.Saknas) > 0 {
				t.Errorf("%s/%s är inte översatt: %s", s, namn, strings.Join(rp.Saknas, ", "))
			}
		}
	}
}

func TestNamnenArOlika(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() { k.SattAI(1) })
	forn := map[string]bool{}
	for _, p := range k.Platser() {
		f := strings.SplitN(p.Namn, " ", 2)[0]
		if forn[f] {
			t.Fatalf("två har förnamnet %s", f)
		}
		forn[f] = true
	}
}

// provanslutning är en anslutning genom kanaler, för att prova lobbyn utan
// nätverk.
type provanslutning struct {
	in     chan []byte
	ut     chan []byte
	stangd chan struct{}
}

func nyAnslutning() *provanslutning {
	return &provanslutning{in: make(chan []byte), ut: make(chan []byte, 1000), stangd: make(chan struct{})}
}

func (a *provanslutning) LasMeddelande() ([]byte, error) {
	select {
	case b := <-a.in:
		return b, nil
	case <-a.stangd:
		return nil, http.ErrServerClosed
	}
}

// SkrivText lägger meddelandet i kön, och kastar det när kön är full, så
// att ett test som kör många takter utan att läsa inte stänger
// anslutningen.
func (a *provanslutning) SkrivText(b []byte) error {
	select {
	case a.ut <- append([]byte(nil), b...):
	default:
	}
	return nil
}

func (a *provanslutning) Stang() error {
	select {
	case <-a.stangd:
	default:
		close(a.stangd)
	}
	return nil
}

func (a *provanslutning) skicka(s string) { a.in <- []byte(s) }

// vanta läser tills ett tillstånd uppfyller ok.
func (a *provanslutning) vanta(t *testing.T, ok func(grund.Vy, spelarvy) bool) (grund.Vy, spelarvy) {
	t.Helper()
	slut := time.After(3 * time.Second)
	for {
		select {
		case b := <-a.ut:
			var m struct {
				T     string   `json:"t"`
				Grund grund.Vy `json:"grund"`
				Spel  spelarvy `json:"spel"`
			}
			json.Unmarshal(b, &m)
			if m.T == "tillstand" && ok(m.Grund, m.Spel) {
				return m.Grund, m.Spel
			}
		case <-slut:
			t.Fatal("tillståndet kom aldrig")
		}
	}
}

func TestAllaRedo(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a, b := nyAnslutning(), nyAnslutning()
	go k.Betjana(a, false)
	go k.Betjana(b, false)
	a.skicka(`{"t":"anslut"}`)
	b.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return len(g.Platser) == 2 })
	a.skicka(`{"t":"klass","klass":"legoknekt"}`)
	a.skicka(`{"t":"redo"}`)
	_, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Redo) == 1 })
	if s.AllaRedo {
		t.Fatal("alla är redo fast en inte har tryckt")
	}
	b.skicka(`{"t":"klass","klass":"legoknekt"}`)
	b.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.AllaRedo })
	// Den som går räknas inte, men då är de för få.
	b.Stang()
	a.vanta(t, func(g grund.Vy, s spelarvy) bool { return len(s.Redo) == 1 && !s.AllaRedo })
	a.Stang()
}

// Med AI-kamraten räcker det att människan är redo.
func TestRedoMedAIKamraten(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() { k.SattAI(1) })
	a := nyAnslutning()
	go k.Betjana(a, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return len(g.Platser) == 2 && g.Du >= 0 })
	a.skicka(`{"t":"klass","klass":"legoknekt"}`)
	a.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.AllaRedo })
	// En tredje kommer inte in: AI-kamraten kliver åt sidan.
	b := nyAnslutning()
	go k.Betjana(b, false)
	b.skicka(`{"t":"anslut"}`)
	g, _ := b.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	for _, p := range g.Platser {
		if p.AI {
			t.Fatal("AI-kamraten är kvar fast två människor har kommit")
		}
	}
	a.Stang()
	b.Stang()
}

func TestLoggenFoljerSpraket(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() { k.SattAI(1) })
	l.data = provdata(t, "en")
	var v spelarvy
	k.Gor(func() { v = l.Tillstand(k, nil).(spelarvy) })
	if len(v.Logg) == 0 || !strings.Contains(v.Logg[0], "came in") {
		t.Fatalf("loggen är inte på engelska: %v", v.Logg)
	}
}

// provvard ger värdsidans adresser för en kväll.
func provvard(t *testing.T) (*vard, *http.ServeMux) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	v := &vard{
		k: k, l: l, inst: standard,
		spara:    func(Installningar) error { return nil },
		adresser: func() []string { return []string{"http://192.168.1.2:8080/"} },
		stang:    func() {},
	}
	mux := http.NewServeMux()
	v.rutter(mux)
	return v, mux
}

func fraga(mux *http.ServeMux, metod, vag, kropp, adress string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metod, vag, strings.NewReader(kropp))
	r.RemoteAddr = adress
	if metod == "POST" {
		r.Header.Set(grund.Spelledarhuvud, "1")
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestVardsidan(t *testing.T) {
	v, mux := provvard(t)
	if w := fraga(mux, "GET", "/spelledare/status", "", "192.0.2.1:1"); w.Code != http.StatusForbidden {
		t.Fatalf("en spelare fick se värdsidan: %d", w.Code)
	}
	w := fraga(mux, "POST", "/spelledare/installningar", `{"ai":3,"franvaro":15,"sprak":"en"}`, "127.0.0.1:1")
	if w.Code != http.StatusOK {
		t.Fatalf("inställningarna: %d %s", w.Code, w.Body)
	}
	var vy Vardvy
	json.Unmarshal(w.Body.Bytes(), &vy)
	if len(vy.Platser) != 1 || vy.Installningar.Sallskap != "ai" || vy.Installningar.Sprak != "en" || vy.Installningar.Franvaro != 15 {
		t.Fatalf("inställningarna gällde inte: %+v", vy)
	}
	if w := fraga(mux, "GET", "/texter/spelarsidan.json", "", "192.0.2.1:1"); !strings.Contains(w.Body.String(), `"sprak":"en"`) {
		t.Fatalf("texterna är inte på engelska: %s", w.Body)
	}
	if w := fraga(mux, "POST", "/spelledare/fro", `{"fro":1000000000}`, "127.0.0.1:1"); w.Code != http.StatusBadRequest {
		t.Fatalf("ett för stort frö gick igenom: %d", w.Code)
	}
	fraga(mux, "POST", "/spelledare/fro", `{"fro":4711}`, "127.0.0.1:1")
	if v.k.Fro.Nasta != 4711 {
		t.Fatalf("nästa frö var %d", v.k.Fro.Nasta)
	}
	// Ett okänt val av frånvaro blir standard.
	w = fraga(mux, "POST", "/spelledare/installningar", `{"ai":0,"franvaro":7,"sprak":"sv"}`, "127.0.0.1:1")
	json.Unmarshal(w.Body.Bytes(), &vy)
	if vy.Installningar.Franvaro != standard.Franvaro || len(vy.Platser) != 0 {
		t.Fatalf("inställningarna: %+v", vy.Installningar)
	}
}

func TestLobbynIBilden(t *testing.T) {
	d := provdata(t, "sv")
	l := nyLobby(d, 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, true)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"klass","klass":"legoknekt"}`)
	a.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Redo) == 1 })
	var bild []byte
	var err error
	rader := 0
	k.Gor(func() {
		bild, err = k.Bild()
		rader = len(l.logg)
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Stang()

	l2 := nyLobby(d, 2)
	k2 := grund.NyKvall(l2, l2.regler(30), 1)
	k2.Gor(func() { err = k2.Atersta(bild) })
	if err != nil {
		t.Fatal(err)
	}
	if len(l2.logg) != rader || rader == 0 {
		t.Fatalf("loggen följde inte med: %d rader, ville ha %d", len(l2.logg), rader)
	}
	if len(l2.redo) != 1 {
		t.Fatalf("Redo följde inte med: %v", l2.redo)
	}
}

func TestKlassForeRedo(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 1)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"redo"}`)
	a.skicka(`{"t":"klass","klass":"finnsinte"}`)
	a.skicka(`{"t":"puls"}`)
	if gor(k, func() bool { return l.redo[0] }) {
		t.Fatal("redo utan klass")
	}
	a.skicka(`{"t":"klass","klass":"magiker"}`)
	a.skicka(`{"t":"redo"}`)
	a.skicka(`{"t":"puls"}`)
	if !gor(k, func() bool { return l.redo[0] && l.klass[0] == "magiker" }) {
		t.Fatal("klassen och Redo gick inte igenom")
	}
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	v := vandrareNr(k, l, 0)
	if v.Klass != "magiker" || v.MaxLiv != l.data.Strid.Liv-1 || v.Liv != v.MaxLiv {
		t.Fatalf("vandraren: %s med %d av %d liv", v.Klass, v.Liv, v.MaxLiv)
	}
	a.Stang()
}

// Sällskapet (docs/sallskapet.md): ett gammalt val blir rätt sällskap.
func TestSallskapFranGamlaAI(t *testing.T) {
	for _, f := range []struct {
		in   Installningar
		vill string
	}{
		{Installningar{AI: 1}, "ai"},
		{Installningar{AI: 0}, "tva"},
		{Installningar{Sallskap: "ensam"}, "ai"},
		{Installningar{Sallskap: "ensam", AI: 1}, "ai"},
		{Installningar{Sallskap: "okant"}, "tva"},
	} {
		if s := f.in.normalisera(); s.Sallskap != f.vill || s.AI != 0 {
			t.Errorf("%+v blev %+v, ville ha %s", f.in, s, f.vill)
		}
	}
}

// Ensam med -min 1: en redo människa räcker, och ingen AI-kamrat kommer.
// Sällskapet Ensam på värdsidan är borttaget (docs/motet.md).
func TestEnsam(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 1)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() { l.sattSallskap(k, Installningar{Sallskap: "tva"}) })
	a := nyAnslutning()
	go k.Betjana(a, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"klass","klass":"tjuv"}`)
	a.skicka(`{"t":"redo"}`)
	g, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.AllaRedo })
	if len(g.Platser) != 1 || s.Minst != 1 {
		t.Fatalf("ensam: %d platser, minst %d", len(g.Platser), s.Minst)
	}
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	a.Stang()
}

// Två AI-vandrare: lobbyn är redo utan människor, och den som var där
// tittar.
func TestTvaAIVandrare(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	k.Gor(func() { l.sattSallskap(k, Installningar{Sallskap: "tvaai"}) })
	g, s := a.vanta(t, func(g grund.Vy, s spelarvy) bool { return s.Provlage && len(g.Platser) == 2 })
	if g.Du >= 0 || !s.AllaRedo {
		t.Fatalf("två AI-vandrare: du %d, alla redo %v", g.Du, s.AllaRedo)
	}
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	a.skicka(`{"t":"titta","nr":1}`)
	_, s = a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Tittar != nil })
	if *s.Tittar != 1 {
		t.Fatalf("åskådaren tittar på %d", *s.Tittar)
	}
	a.Stang()
}

// Spelledarens flik som tittar på två AI-vandrare behåller sina knappar,
// och en annan dators flik får dem inte.
func TestAskadarenSomArSpelledare(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() { l.sattSallskap(k, Installningar{Sallskap: "tvaai"}) })
	for _, lokal := range []bool{true, false} {
		a := nyAnslutning()
		go k.Betjana(a, lokal)
		a.skicka(`{"t":"anslut"}`)
		g, s := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return s.Provlage })
		if g.Du >= 0 || s.Spelledare != lokal {
			t.Fatalf("lokal %v: du %d, spelledare %v", lokal, g.Du, s.Spelledare)
		}
		a.Stang()
	}
}

// TestLoggradernaHarNummer: varje rad i loggen får ett nummer som växer
// också när de äldsta glöms, och vyn har ett nummer och en sekund för
// varje rad, för journalen (docs/kolumnen.md).
func TestLoggradernaHarNummer(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	k.Gor(func() {
		for i := 0; i < loggrader+5; i++ {
			l.logga("tillbaka_lobbyn")
		}
	})
	var v spelarvy
	k.Gor(func() { v = l.Tillstand(k, nil).(spelarvy) })
	if len(v.LoggN) != len(v.Logg) || len(v.LoggSek) != len(v.Logg) {
		t.Fatalf("%d rader, %d nummer och %d sekunder", len(v.Logg), len(v.LoggN), len(v.LoggSek))
	}
	if n := v.LoggN[len(v.LoggN)-1]; n != l.loggN || n < loggrader+5 {
		t.Fatalf("den sista raden har nummer %d, loggen %d", n, l.loggN)
	}
	for i := 1; i < len(v.LoggN); i++ {
		if v.LoggN[i] != v.LoggN[i-1]+1 {
			t.Fatalf("numren följer inte på varandra: %v", v.LoggN)
		}
	}
	// Numret finns kvar efter en omladdning av skalet.
	var bild []byte
	k.Gor(func() { b, _ := l.Bild(k); bild = b })
	l2 := nyLobby(provdata(t, "sv"), 2)
	if err := l2.Atersta(k, bild); err != nil || l2.loggN != l.loggN {
		t.Fatalf("efter bilden är numret %d, ville ha %d (%v)", l2.loggN, l.loggN, err)
	}
}

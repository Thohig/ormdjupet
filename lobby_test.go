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
	// Proven av temana lottar efter avståndet, som en nivå utan egna
	// teman; TestNivaernasTeman provar nivåernas (docs/botten.md).
	d.Djupet.Nivaer.Teman = nil
	return d
}

// utanRam ger djupets siffror med nivåer utan slut, för proven av
// generatorn långt från ingångarna, där en nivå med en ram bara har berg
// (docs/storleken.md).
func utanRam(d *Djupdata) *Djupdata {
	u := *d
	u.Nivaer.Storlek = nil
	return &u
}

func TestDatafilerna(t *testing.T) {
	d := provdata(t, "sv")
	if d.Text("redo") == "" || d.Vardtext("rubrik") == "" {
		t.Error("texterna saknas")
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

func TestLobbynIBilden(t *testing.T) {
	d := provdata(t, "sv")
	l := nyLobby(d, 2)
	k := grund.NyKvall(l, l.regler(30), 1)
	a := nyAnslutning()
	go k.Betjana(a, true)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, _ spelarvy) bool { return g.Du >= 0 })
	a.skicka(`{"t":"klass","klass":"vandraren"}`)
	a.skicka(`{"t":"redo"}`)
	a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Redo) == 1 })
	var bild []byte
	var err error
	rader := 0
	k.Gor(func() {
		l.logga("logg_lobbyn") // en rad i loggen, som ska följa med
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
	// Med en enda klass, vandraren, finns inget att välja
	// (docs/en-vandrare.md): Redo går direkt, och en okänd klass ändrar
	// inget.
	a.skicka(`{"t":"klass","klass":"finnsinte"}`)
	a.skicka(`{"t":"redo"}`)
	a.skicka(`{"t":"puls"}`)
	if !gor(k, func() bool { return l.redo[0] && l.klass[0] == "" }) {
		t.Fatal("Redo gick inte igenom utan klassval")
	}
	var err error
	k.Gor(func() { err = l.gaNer(k) })
	if err != nil {
		t.Fatal(err)
	}
	v := vandrareNr(k, l, 0)
	if c := l.data.klass("vandraren"); v.Klass != "vandraren" || v.MaxLiv != l.data.Strid.Liv+c.Liv || v.Liv != v.MaxLiv {
		t.Fatalf("vandraren: %s med %d av %d liv", v.Klass, v.Liv, v.MaxLiv)
	}
	a.Stang()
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

// TestAllaRedo: spelet är för en (docs/ensam.md) med en enda klass
// (docs/en-vandrare.md), så den som har anslutit är redo.
func TestAllaRedo(t *testing.T) {
	l := nyLobby(provdata(t, "sv"), 1)
	k := grund.NyKvall(l, l.regler(0), 1)
	a := nyAnslutning()
	go k.Betjana(a, false)
	a.skicka(`{"t":"anslut"}`)
	a.vanta(t, func(g grund.Vy, s spelarvy) bool { return len(g.Platser) == 1 && s.AllaRedo })
	a.Stang()
}

//go:build js && wasm

// Paketet wasm kör kvällen i webbläsaren. Skalet
// (klient/src/grund/skal.ts) startar en Web Worker (arbetare.ts) som
// laddar spelet byggt till WebAssembly, och sidorna i webbläsaren når
// kvällen genom skalet. Det som står nedan om skalet görs av workern, som
// för det vidare.
//
// Go ger workern det globala objektet Grunden:
//
//	Grunden.fraga(metod, vag, huvud, kropp, klar, lokal)
//	                         en förfrågan som /spelledare/status;
//	                         klar(status, typ, kropp). lokal är sant när
//	                         den kommer från spelledarens egen webbläsare
//	Grunden.anslut(id, lokal) en sida ansluter
//	Grunden.taEmot(id, text)  sidan skickar
//	Grunden.kopplaNer(id)     sidan är borta
//
// och anropar workerns grundenSkickar(id, text), grundenKopplarNer(id),
// grundenSparar(bild), grundenRedo(), grundenStangd() och grundenFel(fel).
//
// Ögonblicksbilden (grund/bild.go): skalet ger workern den senast sparade
// bilden som GRUNDEN_BILD, och kvällen startar från den. Varje gång något
// ändras skickar kvällen en ny bild med grundenSparar, och skalet sparar
// den i sessionStorage, så att en omladdning inte stänger kvällen.
package wasm

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"djupet/grund"
)

var (
	stangdMu sync.Mutex
	stangd   bool
)

func arStangd() bool {
	stangdMu.Lock()
	defer stangdMu.Unlock()
	return stangd
}

// Fel säger till skalet att kvällen inte kunde starta.
func Fel(err error) {
	js.Global().Call("grundenFel", err.Error())
}

// Adress är länken spelarna öppnar, som skalet gav workern.
func Adress() string {
	return js.Global().Get("GRUNDEN_ADRESS").String()
}

var stangEn sync.Once

// Stang stänger kvällen: sidorna får beskedet, och efter en stund säger
// skalet att kvällen är stängd.
func Stang(k *grund.Kvall) {
	stangEn.Do(func() {
		go stangNu(k)
	})
}

func stangNu(k *grund.Kvall) {
	k.Gor(k.Stang)
	time.Sleep(1500 * time.Millisecond) // låt beskedet nå fram
	stangdMu.Lock()
	stangd = true
	stangdMu.Unlock()
	js.Global().Call("grundenStangd")
}

// Kor ger skalet kvällen k med förfrågningarna i mux, och stannar sedan
// för alltid.
func Kor(k *grund.Kvall, mux *http.ServeMux) {
	if bild := js.Global().Get("GRUNDEN_BILD"); bild.Type() == js.TypeString && bild.String() != "" {
		var err error
		k.Gor(func() { err = k.Atersta([]byte(bild.String())) })
		if err != nil {
			// En bild som inte går att läsa ger en ny kväll i stället.
			js.Global().Get("console").Call("warn", "Kvällen kunde inte återställas: "+err.Error())
		}
	}
	k.Gor(func() {
		k.SparaMed(func(b []byte) { js.Global().Call("grundenSparar", string(b)) }, 250*time.Millisecond)
	})
	var sidorMu sync.Mutex
	sidor := map[string]*sidanslutning{}

	api := js.Global().Get("Object").New()
	api.Set("fraga", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 5 {
			return nil
		}
		metod, vag, kropp, klar := args[0].String(), args[1].String(), args[3].String(), args[4]
		lokal := len(args) > 5 && args[5].Truthy()
		huvud := http.Header{}
		if h := args[2]; h.Type() == js.TypeObject {
			nycklar := js.Global().Get("Object").Call("keys", h)
			for i := 0; i < nycklar.Length(); i++ {
				n := nycklar.Index(i).String()
				huvud.Set(n, h.Get(n).String())
			}
		}
		go func() {
			if arStangd() {
				klar.Invoke(503, "text/plain", "")
				return
			}
			status, typ, ut := Fraga(mux, metod, vag, huvud, kropp, lokal)
			klar.Invoke(status, typ, ut)
		}()
		return nil
	}))
	api.Set("anslut", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 2 || arStangd() {
			return false
		}
		id, lokal := args[0].String(), args[1].Truthy()
		s := nySidanslutning(id)
		sidorMu.Lock()
		if gammal := sidor[id]; gammal != nil {
			gammal.Stang()
		}
		sidor[id] = s
		sidorMu.Unlock()
		go func() {
			k.Betjana(s, lokal)
			sidorMu.Lock()
			if sidor[id] == s {
				delete(sidor, id)
			}
			sidorMu.Unlock()
		}()
		return true
	}))
	api.Set("taEmot", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 2 {
			return nil
		}
		sidorMu.Lock()
		s := sidor[args[0].String()]
		sidorMu.Unlock()
		if s != nil {
			s.taEmot([]byte(args[1].String()))
		}
		return nil
	}))
	api.Set("kopplaNer", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return nil
		}
		sidorMu.Lock()
		s := sidor[args[0].String()]
		sidorMu.Unlock()
		if s != nil {
			s.Stang()
		}
		return nil
	}))
	js.Global().Set("Grunden", api)
	js.Global().Call("grundenRedo")
	select {}
}

// Fraga låter mux svara på en förfrågan från en sida i webbläsaren.
// Förfrågningar från spelledarens egen webbläsare (lokal) räknas som från
// spelledarens dator (grund.ArLokal). De som kommer över WebRTC från
// spelarna får en adress som inte är det.
func Fraga(mux *http.ServeMux, metod, vag string, huvud http.Header, kropp string, lokal bool) (int, string, string) {
	r, err := http.NewRequest(metod, "http://kvallen"+vag, strings.NewReader(kropp))
	if err != nil {
		return http.StatusBadRequest, "text/plain", err.Error()
	}
	r.Header = huvud
	r.RemoteAddr = "192.0.2.1:1" // en adress som bara finns i exempel (RFC 5737)
	if lokal {
		r.RemoteAddr = "127.0.0.1:1"
	}
	w := &svarIMinnet{huvud: http.Header{}, status: http.StatusOK}
	mux.ServeHTTP(w, r)
	return w.status, w.huvud.Get("Content-Type"), w.kropp.String()
}

// svarIMinnet samlar ett svar i minnet.
type svarIMinnet struct {
	huvud  http.Header
	status int
	skrev  bool
	kropp  bytes.Buffer
}

func (w *svarIMinnet) Header() http.Header { return w.huvud }

func (w *svarIMinnet) WriteHeader(kod int) {
	if !w.skrev {
		w.status, w.skrev = kod, true
	}
}

func (w *svarIMinnet) Write(b []byte) (int, error) {
	w.skrev = true
	return w.kropp.Write(b)
}

// sidanslutning är en sidas anslutning genom skalet.
type sidanslutning struct {
	id     string
	inkorg chan []byte
	klar   chan struct{}
	en     sync.Once
}

func nySidanslutning(id string) *sidanslutning {
	return &sidanslutning{id: id, inkorg: make(chan []byte, 64), klar: make(chan struct{})}
}

// taEmot tar emot ett meddelande från sidan. Den anropas från JavaScript
// och får inte vänta; hänger kvällen inte med stängs anslutningen, som en
// websocket som inte hinner läsas.
func (s *sidanslutning) taEmot(b []byte) {
	if len(b) > grund.MaxMeddelande {
		s.Stang()
		return
	}
	select {
	case <-s.klar:
	case s.inkorg <- b:
	default:
		s.Stang()
	}
}

func (s *sidanslutning) LasMeddelande() ([]byte, error) {
	select {
	case b := <-s.inkorg:
		return b, nil
	case <-s.klar:
		return nil, io.EOF
	}
}

func (s *sidanslutning) SkrivText(b []byte) error {
	select {
	case <-s.klar:
		return errors.New("anslutningen är stängd")
	default:
	}
	js.Global().Call("grundenSkickar", s.id, string(b))
	return nil
}

func (s *sidanslutning) Stang() error {
	s.en.Do(func() {
		close(s.klar)
		js.Global().Call("grundenKopplarNer", s.id)
	})
	return nil
}

// LasLagring läser nyckeln ur skalets localStorage, som workern fick med
// sig när den startade.
func LasLagring(nyckel string) (string, bool) {
	v := lagring("getItem", nyckel)
	if v.Type() != js.TypeString {
		return "", false
	}
	return v.String(), true
}

// SparaLagring sparar i skalets localStorage genom workern.
func SparaLagring(nyckel, varde string) error {
	if v := lagring("setItem", nyckel, varde); v.Type() == js.TypeString && v.String() == "fel" {
		return errors.New("webbläsaren sparar inte")
	}
	return nil
}

// lagring anropar workerns localStorage, som kan saknas. Svarar strängen
// "fel" när anropet inte gick.
func lagring(metod string, args ...any) (v js.Value) {
	defer func() {
		if recover() != nil {
			v = js.ValueOf("fel")
		}
	}()
	return js.Global().Get("localStorage").Call(metod, args...)
}

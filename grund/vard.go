package grund

// Det värdsidan behöver: att veta när en
// förfrågan kommer från spelledarens dator, och att bara låta den göra det
// spelledaren gör. Med den lokala servern är det förfrågningar från den
// här datorn; i skalet är det sidorna i spelledarens egen webbläsare
// (grund/wasm), medan allt som kommer över WebRTC är spelarnas.

import (
	"encoding/json"
	"net"
	"net/http"
)

// Spelledarhuvud är huvudet som värdsidans åtgärder skickar, så att en
// annan webbsida i samma webbläsare inte kan göra något (den stoppas av
// CORS innan den får skicka huvudet).
const Spelledarhuvud = "X-Spelledare"

// ArLokal är sant när förfrågan kommer från spelledarens dator, oavsett om
// den gick via localhost, datorns namn eller dess IP-adress.
func ArLokal(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	adresser, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range adresser {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	return false
}

// BaraLokal släpper bara fram förfrågningar från spelledarens dator.
func BaraLokal(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ArLokal(r) {
			http.Error(w, "Den här sidan visas bara på spelledarens dator.", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

// Atgard är något spelledaren gör från värdsidan. Den kräver förutom att
// förfrågan kommer från spelledarens dator att den är en POST med
// Spelledarhuvud.
func Atgard(h http.HandlerFunc) http.HandlerFunc {
	return BaraLokal(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get(Spelledarhuvud) != "1" {
			http.Error(w, "fel förfrågan", http.StatusBadRequest)
			return
		}
		h(w, r)
	})
}

// SkrivJSON svarar med v som JSON.
func SkrivJSON(w http.ResponseWriter, kod int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(kod)
	json.NewEncoder(w).Encode(v)
}

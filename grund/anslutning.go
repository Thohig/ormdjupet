package grund

// Anslutningen till en sida: en websocket från den lokala servern, eller
// en sida som når skalet genom en BroadcastChannel eller WebRTC
// (grund/wasm). Kvällen ser ingen skillnad.

import (
	"encoding/json"
)

// Anslutning är det kvällen behöver av en sida.
type Anslutning interface {
	LasMeddelande() ([]byte, error)
	SkrivText([]byte) error
	Stang() error
}

// Klient är en ansluten sida. Den kan sitta på en plats eller stå utanför,
// till exempel när en omgång pågår och den inte har någon plats.
type Klient struct {
	anslutning Anslutning
	sand       chan []byte
	// Lokal är sant för en sida från spelledarens dator, som får göra det
	// spelledaren gör.
	Lokal bool
	plats *Plats
	borta bool // anslutningen är stängd; inget mer skickas
	titta bool // sidan tittar bara på och vill ingen plats
	paus  bool // spelaren har pausat, med pausmenyn öppen
}

// Plats är platsen klienten sitter på, eller nil.
func (kl *Klient) Plats() *Plats { return kl.plats }

// Borta är sant när sidan har stängt.
func (kl *Klient) Borta() bool { return kl.borta }

// Skicka skickar v som JSON. Hinner sidan inte ta emot stängs anslutningen,
// så att en långsam sida aldrig håller uppe kvällen. Anropas med låset
// taget.
func (kl *Klient) Skicka(v any) {
	if kl.borta {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	select {
	case kl.sand <- b:
	default:
		kl.anslutning.Stang()
	}
}

// meddelande är det en sida skickar. T säger vad det är; resten läser den
// som tar hand om det.
type meddelande struct {
	T      string `json:"t"`
	Nyckel string `json:"nyckel,omitempty"`
	// Egen är sant när nyckeln är flikens egen. En lånad nyckel, från en
	// annan flik i samma webbläsare, ger bara platsen om ingen sitter där.
	Egen   bool   `json:"egen,omitempty"`
	Onskan string `json:"onskan,omitempty"`
	// Titta är sant för en sida som bara tittar på, utan att ta en plats.
	Titta bool `json:"titta,omitempty"`
	// Paus är sant när spelaren vill att takten står still (meddelandet
	// paus), och falskt när hen vill fortsätta.
	Paus bool `json:"paus,omitempty"`
}

// Betjana tar hand om en sida tills den stänger. lokal är sant när sidan
// kommer från spelledarens dator.
func (k *Kvall) Betjana(a Anslutning, lokal bool) {
	kl := &Klient{anslutning: a, sand: make(chan []byte, 64), Lokal: lokal}
	go func() {
		for b := range kl.sand {
			if err := a.SkrivText(b); err != nil {
				a.Stang()
				for range kl.sand {
				}
				return
			}
		}
	}()
	k.Gor(func() { k.klienter[kl] = true })
	for {
		raw, err := a.LasMeddelande()
		if err != nil {
			break
		}
		var m meddelande
		if json.Unmarshal(raw, &m) != nil || m.T == "" {
			continue
		}
		k.Gor(func() { k.taEmot(kl, m, raw) })
	}
	k.Gor(func() {
		k.lamna(kl)
		delete(k.klienter, kl)
		kl.borta = true
		close(kl.sand)
	})
	a.Stang()
}

// taEmot tar hand om ett meddelande. Grunden känner till anslut, onskan,
// paus och puls; resten går till spelet.
func (k *Kvall) taEmot(kl *Klient, m meddelande, raw []byte) {
	if k.stangd {
		return
	}
	switch m.T {
	case "anslut":
		if m.Titta {
			kl.titta = true
			k.skickaTill(kl) // en åskådare får tillståndet utan plats
			return
		}
		k.anslut(kl, m.Nyckel, m.Egen)
	case "onskan":
		k.valjOnskan(kl, m.Onskan)
	case "paus":
		k.pausa(kl, m.Paus)
	case "puls":
		// sidan syns; inget mer än så än
	default:
		k.spel.Meddelande(k, kl, m.T, raw)
	}
}

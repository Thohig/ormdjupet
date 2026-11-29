package grund

// Ögonblicksbilden: kvällen som JSON, så att spelledarens flik kan laddas
// om utan att kvällen stänger (docs/grunden.md, steg 5). Skalet sparar
// bilden i sessionStorage varje gång något har ändrats, och när fliken
// har laddats om startar kvällen från den. Spelarnas sidor hittar skalet
// igen och tar tillbaka sina platser med platsnyckeln.
//
// Bilden har allt grunden vet: platserna med nycklarna, fasen, rundan,
// dragen, tiden som var kvar och fröets slump, så att omgången fortsätter
// som om inget hänt. Spelets egen del kommer från Spel, om spelet har en
// (Bildbar).

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// bildversion ändras när bilden ändras så att en gammal inte går att läsa.
const bildversion = 1

// Bildbar är det spel som har något eget att spara i ögonblicksbilden.
// Båda anropas med låset taget.
type Bildbar interface {
	Bild(k *Kvall) (json.RawMessage, error)
	Atersta(k *Kvall, raw json.RawMessage) error
}

type platsbild struct {
	Nr            int    `json:"nr"`
	Namn          string `json:"namn"`
	AI            bool   `json:"ai,omitempty"`
	Overtagen     bool   `json:"overtagen,omitempty"`
	VarSpelledare bool   `json:"varSpelledare,omitempty"`
	Nyckel        string `json:"nyckel,omitempty"`
	BortaRunda    int    `json:"bortaRunda,omitempty"`
	Stilla        int    `json:"stilla,omitempty"`
	Ansluten      bool   `json:"ansluten,omitempty"`
}

type frobild struct {
	Nu    uint64 `json:"nu"`
	Nasta uint64 `json:"nasta"`
	Slump []byte `json:"slump"`
}

type kvallsbild struct {
	Version  int             `json:"version"`
	Fas      Fas             `json:"fas"`
	Runda    int             `json:"runda,omitempty"`
	Drag     map[int]string  `json:"drag,omitempty"`
	Kvar     int64           `json:"kvarMs,omitempty"` // tiden som var kvar av rundan
	AIAntal  int             `json:"aiAntal"`
	Platser  []platsbild     `json:"platser"`
	Fro      frobild         `json:"fro"`
	Spel     json.RawMessage `json:"spel,omitempty"`
	Franvaro int             `json:"franvaro"`
}

// Bild ger kvällen som JSON. Anropas med låset taget.
func (k *Kvall) Bild() ([]byte, error) {
	o := &k.omgang
	b := kvallsbild{
		Version: bildversion, Fas: o.fas, Runda: o.runda, Drag: o.drag,
		Kvar: k.Kvar().Milliseconds(), AIAntal: k.aiAntal, Platser: []platsbild{},
		Fro: frobild{Nu: k.Fro.Nu, Nasta: k.Fro.Nasta}, Franvaro: k.regler.Franvaro,
	}
	slump, err := k.Fro.pcg.MarshalBinary()
	if err != nil {
		return nil, err
	}
	b.Fro.Slump = slump
	for _, p := range k.Platser() {
		b.Platser = append(b.Platser, platsbild{
			Nr: p.Nr, Namn: p.Namn, AI: p.AI, Overtagen: p.Overtagen, VarSpelledare: p.varSpelledare,
			Nyckel: p.nyckel, BortaRunda: p.bortaRunda, Stilla: p.stilla, Ansluten: p.Ansluten(),
		})
	}
	if s, ok := k.spel.(Bildbar); ok {
		if b.Spel, err = s.Bild(k); err != nil {
			return nil, err
		}
	}
	return json.Marshal(b)
}

// Atersta läser in en ögonblicksbild i en ny kväll, innan någon sida har
// anslutit. Alla människor är då borta tills de ansluter igen; under en
// omgång står rundan pausad tills någon gör det. Anropas med låset taget.
func (k *Kvall) Atersta(raw []byte) error {
	var b kvallsbild
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	if b.Version != bildversion {
		return fmt.Errorf("bilden har version %d, inte %d", b.Version, bildversion)
	}
	if len(k.klienter) > 0 {
		return errors.New("sidor har redan anslutit")
	}
	switch b.Fas {
	case FasLobby, FasOmgang, FasSlut:
	default:
		return fmt.Errorf("okänd fas %q", b.Fas)
	}
	platser := make([]*Plats, len(k.platser))
	for _, pb := range b.Platser {
		if pb.Nr < 0 || pb.Nr >= len(platser) || platser[pb.Nr] != nil {
			return fmt.Errorf("plats %d går inte att återställa", pb.Nr)
		}
		p := &Plats{
			Nr: pb.Nr, Namn: pb.Namn, AI: pb.AI, Overtagen: pb.Overtagen, varSpelledare: pb.VarSpelledare,
			nyckel: pb.Nyckel, bortaRunda: pb.BortaRunda, stilla: pb.Stilla,
		}
		// Den som satt här när fliken laddades om räknas som borta från
		// den rundan, så att AI:n tar över som vanligt om hen inte kommer
		// tillbaka.
		if pb.Ansluten && b.Fas == FasOmgang && p.bortaRunda == 0 {
			p.bortaRunda = max(1, b.Runda)
		}
		platser[pb.Nr] = p
	}
	k.Fro.Nu, k.Fro.Nasta = b.Fro.Nu, b.Fro.Nasta
	if err := k.Fro.pcg.UnmarshalBinary(b.Fro.Slump); err != nil {
		return fmt.Errorf("fröets slump: %w", err)
	}
	k.platser = platser
	k.aiAntal = b.AIAntal
	k.regler.Franvaro = max(0, b.Franvaro)
	k.omgang = omgangsdata{fas: b.Fas, runda: b.Runda, drag: b.Drag}
	if s, ok := k.spel.(Bildbar); ok && len(b.Spel) > 0 {
		if err := s.Atersta(k, b.Spel); err != nil {
			return fmt.Errorf("spelets del: %w", err)
		}
	}
	if b.Fas == FasOmgang {
		if k.omgang.drag == nil {
			k.omgang.drag = map[int]string{}
		}
		// Rundan står pausad med tiden som var kvar, tills en människa
		// ansluter (kollaPaus). En omgång med bara AI-spelare fortsätter.
		kvar := time.Duration(b.Kvar) * time.Millisecond
		if kvar <= 0 {
			kvar = k.regler.Turtid
		}
		k.omgang.borjade = time.Time{}
		k.startaKlockan(kvar)
		k.kollaPaus()
		k.fortsatt()
	}
	return nil
}

// sparing håller reda på när bilden ska sparas.
type sparing struct {
	spara    func([]byte) // tar emot bilden; nil när inget sparas
	fordrojd time.Duration
	vantar   bool // en sparning är på väg
}

// SparaMed låter kvällen ge en ny bild till spara, högst en gång per
// fordrojd, varje gång något har ändrats. spara anropas utan låset.
func (k *Kvall) SparaMed(spara func([]byte), fordrojd time.Duration) {
	k.sparing = sparing{spara: spara, fordrojd: max(fordrojd, 10*time.Millisecond)}
	k.Andrad()
}

// Andrad säger att något har ändrats som ska med i bilden. Sand gör det
// av sig själv; spelet behöver bara anropa den när det ändrar något utan
// att skicka tillståndet. Anropas med låset taget.
func (k *Kvall) Andrad() {
	s := &k.sparing
	if s.spara == nil || s.vantar || k.stangd {
		return
	}
	s.vantar = true
	time.AfterFunc(s.fordrojd, func() {
		var b []byte
		var spara func([]byte)
		k.Gor(func() {
			k.sparing.vantar = false
			if k.stangd {
				return
			}
			var err error
			if b, err = k.Bild(); err == nil {
				spara = k.sparing.spara
			}
		})
		if spara != nil {
			spara(b)
		}
	})
}

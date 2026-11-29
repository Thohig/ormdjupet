package grund

// Provspelet: det minsta spel som har rundor, så att kvällen, platserna,
// övertagandet och pausen går att prova utan spelet. Dragen är vanta,
// vinka och ut; den som väljer ut är inte längre med i omgången.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

type provspel struct {
	rundor    int // omgången slutar efter så många rundor
	namn      int
	ute       map[int]bool
	historia  []string
	handelser []Handelse
	meddelat  []string
}

func nyttProvspel(rundor int) *provspel { return &provspel{rundor: rundor, ute: map[int]bool{}} }

func (s *provspel) NyttNamn(*Kvall) string {
	s.namn++
	return fmt.Sprintf("Gäst %d", s.namn)
}

func (s *provspel) Meddelande(_ *Kvall, _ *Klient, typ string, _ []byte) {
	s.meddelat = append(s.meddelat, typ)
}

func (s *provspel) Tillstand(_ *Kvall, p *Plats) any {
	return map[string]any{"rundor": len(s.historia), "harPlats": p != nil}
}

func (s *provspel) BorjaOmgang(*Kvall) {
	s.ute = map[int]bool{}
	s.historia = nil
}

func (s *provspel) ArKvar(_ *Kvall, p *Plats) bool { return !s.ute[p.Nr] }

func (s *provspel) GiltigtDrag(_ *Kvall, _ *Plats, drag string) bool {
	return drag == "vanta" || drag == "vinka" || drag == "ut"
}

func (s *provspel) AIDrag(k *Kvall, _ *Plats) string {
	return []string{"vanta", "vinka"}[k.Fro.Slump.IntN(2)]
}

func (s *provspel) Avgor(k *Kvall, drag map[int]string) bool {
	var rad []string
	for nr, d := range drag {
		rad = append(rad, fmt.Sprintf("%d:%s", nr, d))
		if d == "ut" {
			s.ute[nr] = true
		}
	}
	slices.Sort(rad)
	s.historia = append(s.historia, strings.Join(rad, " "))
	kvar := 0
	for _, p := range k.Platser() {
		if !s.ute[p.Nr] {
			kvar++
		}
	}
	return k.Runda() >= s.rundor || kvar == 0
}

func (s *provspel) Handelse(_ *Kvall, h Handelse) { s.handelser = append(s.handelser, h) }

func (s *provspel) harHandelse(t HandelseTyp, nr int) bool {
	return slices.ContainsFunc(s.handelser, func(h Handelse) bool { return h.Typ == t && h.Plats.Nr == nr })
}

// tyst är en anslutning som inget gör; testerna läser det som skickas
// direkt ur klientens kanal.
type tyst struct{}

func (tyst) LasMeddelande() ([]byte, error) { select {} }
func (tyst) SkrivText([]byte) error         { return nil }
func (tyst) Stang() error                   { return nil }

// provkvall ger en kväll med provspelet. Klockan är avstängd, så rundorna
// avgörs bara när alla har valt eller med AvgorNu.
func provkvall(t *testing.T, r Regler) (*Kvall, *provspel) {
	t.Helper()
	s := nyttProvspel(5)
	return NyKvall(s, r, 42), s
}

// sida är en ansluten sida i testerna.
type sida struct {
	k  *Kvall
	kl *Klient
	t  *testing.T
}

func ny(t *testing.T, k *Kvall, lokal bool) *sida {
	kl := &Klient{anslutning: tyst{}, sand: make(chan []byte, 4096), Lokal: lokal}
	k.Gor(func() { k.klienter[kl] = true })
	return &sida{k: k, kl: kl, t: t}
}

func (s *sida) skicka(rad string) {
	s.t.Helper()
	var m meddelande
	if err := json.Unmarshal([]byte(rad), &m); err != nil {
		s.t.Fatal(err)
	}
	s.k.Gor(func() { s.k.taEmot(s.kl, m, []byte(rad)) })
}

// anslut ansluter med flikens egen nyckel.
func (s *sida) anslut(nyckel string) *sida {
	s.skicka(fmt.Sprintf(`{"t":"anslut","nyckel":%q,"egen":true}`, nyckel))
	return s
}

// lanad ansluter med en nyckel lånad från en annan flik.
func (s *sida) lanad(nyckel string) *sida {
	s.skicka(fmt.Sprintf(`{"t":"anslut","nyckel":%q}`, nyckel))
	return s
}

func (s *sida) drag(d string) { s.skicka(fmt.Sprintf(`{"t":"drag","drag":%q}`, d)) }

func (s *sida) lamna() {
	s.k.Gor(func() {
		s.k.lamna(s.kl)
		delete(s.k.klienter, s.kl)
		s.kl.borta = true
	})
}

// senaste ger det senaste meddelandet av typen typ som sidan har fått, och
// tömmer det som har kommit.
func (s *sida) senaste(typ string) map[string]any {
	var ut map[string]any
	for {
		select {
		case b := <-s.kl.sand:
			var m map[string]any
			json.Unmarshal(b, &m)
			if m["t"] == typ {
				ut = m
			}
		default:
			return ut
		}
	}
}

// nyckel ger platsnyckeln som sidan fick.
func (s *sida) nyckel() string {
	s.t.Helper()
	m := s.senaste("plats")
	if m == nil {
		s.t.Fatal("sidan fick ingen plats")
	}
	return m["nyckel"].(string)
}

func (s *sida) plats() *Plats {
	var p *Plats
	s.k.Gor(func() { p = s.kl.plats })
	return p
}

func gor[T any](k *Kvall, f func() T) T {
	var v T
	k.Gor(func() { v = f() })
	return v
}

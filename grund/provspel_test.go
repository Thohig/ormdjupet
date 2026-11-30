package grund

// Provspelet: det minsta spel som går i takt, så att kvällen, platserna,
// övertagandet och pausen går att prova utan spelet. Varje plats är en
// prick på en linje som går ett steg per takt åt det håll den senast
// önskade: h (höger), v (vänster) eller sta (stanna). ut tar pricken ur
// omgången. AI:n önskar ett nytt håll var femte takt.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type provspel struct {
	takter    int // omgången slutar efter så många takter
	namn      int
	ute       map[int]bool
	hall      map[int]string   // det senaste önskemålet, som gäller tills ett nytt kommer
	ko        map[int][]string // önskemålen som kom till den senaste takten
	x         map[int]int
	historia  []string // var prickarna stod efter varje takt
	handelser []Handelse
	meddelat  []string
}

func nyttProvspel(takter int) *provspel {
	return &provspel{takter: takter, ute: map[int]bool{}, hall: map[int]string{}, x: map[int]int{}}
}

func (s *provspel) NyttNamn(*Kvall) string {
	s.namn++
	return fmt.Sprintf("Gäst %d", s.namn)
}

func (s *provspel) Meddelande(_ *Kvall, _ *Klient, typ string, _ []byte) {
	s.meddelat = append(s.meddelat, typ)
}

func (s *provspel) Tillstand(_ *Kvall, p *Plats) any {
	return map[string]any{"takter": len(s.historia), "harPlats": p != nil}
}

func (s *provspel) BorjaOmgang(*Kvall) {
	s.ute, s.hall, s.x = map[int]bool{}, map[int]string{}, map[int]int{}
	s.historia = nil
}

func (s *provspel) ArKvar(_ *Kvall, p *Plats) bool { return !s.ute[p.Nr] }

func (s *provspel) GiltigOnskan(_ *Kvall, _ *Plats, onskan string) bool {
	return onskan == "h" || onskan == "v" || onskan == "sta" || onskan == "ut"
}

func (s *provspel) AIOnskan(k *Kvall, _ *Plats) string {
	if k.Takt()%5 != 1 {
		return ""
	}
	return []string{"h", "v", "sta"}[k.Fro.Slump.IntN(3)]
}

func (s *provspel) Takt(k *Kvall, onskan map[int][]string) bool {
	s.ko = onskan
	for nr, ko := range onskan {
		for _, o := range ko {
			if o == "ut" {
				s.ute[nr] = true
			} else {
				s.hall[nr] = o
			}
		}
	}
	var rad []string
	kvar := 0
	for _, p := range k.Platser() {
		if s.ute[p.Nr] {
			continue
		}
		kvar++
		switch s.hall[p.Nr] {
		case "h":
			s.x[p.Nr]++
		case "v":
			s.x[p.Nr]--
		}
		rad = append(rad, fmt.Sprintf("%d:%d", p.Nr, s.x[p.Nr]))
	}
	slices.Sort(rad)
	s.historia = append(s.historia, strings.Join(rad, " "))
	return k.Takt() >= s.takter || kvar == 0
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

// provkvall ger en kväll med provspelet. Klockan är avstängd, så takterna
// kommer bara med TaktNu (takter). En takt är en sekund, så att
// frånvaron räknas i hela takter.
func provkvall(t *testing.T, r Regler) (*Kvall, *provspel) {
	t.Helper()
	s := nyttProvspel(100)
	r.UtanKlocka = true
	if r.Takt == 0 {
		r.Takt = time.Second
	}
	return NyKvall(s, r, 42), s
}

// takter avgör n takter.
func takter(k *Kvall, n int) {
	for range n {
		k.Gor(k.TaktNu)
	}
}

func starta(t *testing.T, k *Kvall) {
	t.Helper()
	if err := gor(k, k.StartaOmgang); err != nil {
		t.Fatal(err)
	}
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

func (s *sida) onska(o string) { s.skicka(fmt.Sprintf(`{"t":"onskan","onskan":%q}`, o)) }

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

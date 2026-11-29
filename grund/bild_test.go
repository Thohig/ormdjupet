package grund

import (
	"encoding/json"
	"testing"
	"time"
)

// bildbart provspel: historien följer med i bilden.
func (s *provspel) Bild(*Kvall) (json.RawMessage, error) {
	return json.Marshal(map[string]any{"historia": s.historia, "ute": s.ute, "hall": s.hall, "x": s.x})
}

func (s *provspel) Atersta(_ *Kvall, raw json.RawMessage) error {
	var b struct {
		Historia []string       `json:"historia"`
		Ute      map[int]bool   `json:"ute"`
		Hall     map[int]string `json:"hall"`
		X        map[int]int    `json:"x"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	s.historia, s.ute, s.hall, s.x = b.Historia, b.Ute, b.Hall, b.X
	if s.ute == nil {
		s.ute = map[int]bool{}
	}
	if s.hall == nil {
		s.hall = map[int]string{}
	}
	if s.x == nil {
		s.x = map[int]int{}
	}
	return nil
}

// omladdad ger en ny kväll som har läst in bilden av k, som när skalet
// laddas om.
func omladdad(t *testing.T, k *Kvall, r Regler) (*Kvall, *provspel) {
	t.Helper()
	b, err := gorFel(k, k.Bild)
	if err != nil {
		t.Fatal(err)
	}
	s := nyttProvspel(100)
	r.UtanKlocka = true
	if r.Takt == 0 {
		r.Takt = time.Second
	}
	ny := NyKvall(s, r, 1)
	var fel error
	ny.Gor(func() { fel = ny.Atersta(b) })
	if fel != nil {
		t.Fatal(fel)
	}
	return ny, s
}

func gorFel[T any](k *Kvall, f func() (T, error)) (T, error) {
	var v T
	var err error
	k.Gor(func() { v, err = f() })
	return v, err
}

func TestBildenILobbyn(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	k.Gor(func() { k.SattAI(2) })
	a := ny(t, k, true).anslut("")
	nyckel := a.nyckel()
	p := a.plats()
	k.Gor(func() { k.Fro.SattNasta(4711) })

	k2, _ := omladdad(t, k, Regler{})
	if n := len(gor(k2, k2.Platser)); n != 3 {
		t.Fatalf("%d platser efter omladdningen", n)
	}
	if gor(k2, k2.AIAntal) != 2 || k2.Fro.Nasta != 4711 {
		t.Fatal("AI-spelarna eller fröet följde inte med")
	}
	b := ny(t, k2, true).anslut(nyckel)
	if b.plats() == nil || b.plats().Nr != p.Nr || b.plats().Namn != p.Namn {
		t.Fatal("platsnyckeln gav inte tillbaka platsen")
	}
}

func TestBildenUnderOmgangen(t *testing.T) {
	r := Regler{Franvaro: 5 * time.Second}
	k, s := provkvall(t, r)
	a := ny(t, k, true).anslut("")
	b := ny(t, k, false).anslut("")
	na, nb := a.nyckel(), b.nyckel()
	starta(t, k)
	a.onska("h")
	b.onska("v")
	takter(k, 3)
	a.onska("v") // ett önskemål som inte är avgjort ska följa med
	if gor(k, k.Takt) != 3 {
		t.Fatalf("takt %d", gor(k, k.Takt))
	}

	k2, s2 := omladdad(t, k, r)
	if gor(k2, k2.Fas) != FasOmgang || gor(k2, k2.Takt) != 3 || len(s2.historia) != 3 {
		t.Fatalf("fasen %s, takt %d, %d rader historia", gor(k2, k2.Fas), gor(k2, k2.Takt), len(s2.historia))
	}
	if !gor(k2, k2.Pausad) {
		t.Fatal("takten står inte pausad när ingen människa är ansluten")
	}
	if gor(k2, func() time.Duration { return k2.Regler().Franvaro }) != 5*time.Second {
		t.Fatal("frånvaron följde inte med")
	}
	a2 := ny(t, k2, true).anslut(na)
	if gor(k2, k2.Pausad) {
		t.Fatal("pausen släppte inte när spelaren kom tillbaka")
	}
	b2 := ny(t, k2, false).anslut(nb)

	// Samma önskemål efteråt ger samma vandring som om fliken aldrig
	// laddades om: önskemålet och fröets slump följde med.
	for _, k := range []*Kvall{k, k2} {
		takter(k, 2)
	}
	for _, par := range [][2]*sida{{a, b}, {a2, b2}} {
		par[0].onska("sta")
		par[1].onska("h")
	}
	for _, k := range []*Kvall{k, k2} {
		takter(k, 3)
	}
	k.Gor(func() {
		k2.Gor(func() {
			if len(s.historia) != 8 || len(s.historia) != len(s2.historia) {
				t.Fatalf("%d och %d takter", len(s.historia), len(s2.historia))
			}
			for i := range s.historia {
				if s.historia[i] != s2.historia[i] {
					t.Fatalf("takt %d skiljer: %q och %q", i+1, s.historia[i], s2.historia[i])
				}
			}
		})
	})
}

func TestDenSomSattInneArBortaEfterOmladdningen(t *testing.T) {
	r := Regler{Franvaro: 2 * time.Second}
	k, _ := provkvall(t, r)
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	q := b.plats()
	starta(t, k)
	takter(k, 1)
	k2, _ := omladdad(t, k, r)
	// a kommer tillbaka, b gör det inte: AI:n tar över b efter två sekunder.
	ny(t, k2, false).anslut(nyckel)
	takter(k2, 2)
	if p := gor(k2, func() *Plats { return k2.Plats(q.Nr) }); !gor(k2, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog inte över den som inte kom tillbaka")
	}
}

func TestBildSparasNarNagotAndras(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	bilder := make(chan []byte, 10)
	k.Gor(func() { k.SparaMed(func(b []byte) { bilder <- b }, 10*time.Millisecond) })
	<-bilder // den första bilden när sparandet börjar
	ny(t, k, false).anslut("")
	select {
	case b := <-bilder:
		var kb kvallsbild
		json.Unmarshal(b, &kb)
		if len(kb.Platser) != 1 {
			t.Fatalf("bilden har %d platser", len(kb.Platser))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ingen bild sparades")
	}
}

func TestTrasigBildGerFel(t *testing.T) {
	for _, raw := range []string{`{`, `{"version":99}`, `{"version":1,"fas":"dans","fro":{}}`} {
		k, _ := provkvall(t, Regler{})
		var err error
		k.Gor(func() { err = k.Atersta([]byte(raw)) })
		if err == nil {
			t.Errorf("%s gick att läsa", raw)
		}
	}
}

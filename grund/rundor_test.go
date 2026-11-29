package grund

import (
	"testing"
	"time"
)

func starta(t *testing.T, k *Kvall) {
	t.Helper()
	if err := gor(k, k.StartaOmgang); err != nil {
		t.Fatal(err)
	}
}

func TestRundanAvgorsNarAllaHarValt(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	starta(t, k)
	a.drag("vinka")
	if gor(k, k.Runda) != 1 {
		t.Fatal("rundan avgjordes innan alla hade valt")
	}
	b.drag("vanta")
	if gor(k, k.Runda) != 2 || len(s.historia) != 1 {
		t.Fatalf("runda %d, historia %v", gor(k, k.Runda), s.historia)
	}
}

func TestOgiltigtDragRaknasInte(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	a.drag("dansa")
	if gor(k, k.Runda) != 1 {
		t.Fatal("ett ogiltigt drag avgjorde rundan")
	}
}

func TestOmgangenTarSlut(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	for i := 0; i < 5; i++ {
		a.drag("vanta")
	}
	if gor(k, k.Fas) != FasSlut {
		t.Fatalf("fasen är %s efter fem rundor", gor(k, k.Fas))
	}
	k.Gor(k.TillLobby)
	if gor(k, k.Fas) != FasLobby {
		t.Fatal("kom inte till lobbyn")
	}
}

func TestDenSomArUteValjerInte(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	starta(t, k)
	a.drag("ut")
	b.drag("vanta")
	b.drag("vanta") // runda 2: a är ute, så b ensam avgör
	if gor(k, k.Runda) != 3 {
		t.Fatalf("runda %d, ville ha 3", gor(k, k.Runda))
	}
}

func TestBaraAIGarDirekt(t *testing.T) {
	k, s := provkvall(t, Regler{Turtid: time.Hour})
	k.Gor(func() { k.SattAI(3) })
	starta(t, k)
	if gor(k, k.Fas) != FasSlut || len(s.historia) != 5 {
		t.Fatalf("fasen %s efter %d rundor", gor(k, k.Fas), len(s.historia))
	}
}

func TestNyUnderOmgangenFarVanta(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	ny(t, k, false).anslut("")
	starta(t, k)
	b := ny(t, k, false).anslut("")
	if b.plats() != nil || b.senaste("pagar") == nil {
		t.Fatal("en ny sida fick en plats mitt i omgången")
	}
}

func TestTidenUte(t *testing.T) {
	k, s := provkvall(t, Regler{Turtid: 30 * time.Millisecond})
	a := ny(t, k, false).anslut("")
	ny(t, k, false).anslut("")
	starta(t, k)
	a.drag("vinka")
	deadline := time.Now().Add(2 * time.Second)
	for gor(k, k.Runda) < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if gor(k, k.Runda) < 2 {
		t.Fatal("tiden gick ut utan att rundan avgjordes")
	}
	k.Gor(func() {
		if s.historia[0] != "0:vinka 1:" {
			t.Errorf("fel drag: %q", s.historia[0])
		}
	})
}

func TestMinstaRunda(t *testing.T) {
	k, _ := provkvall(t, Regler{MinstaRunda: 40 * time.Millisecond})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	a.drag("vanta")
	if gor(k, k.Runda) != 1 {
		t.Fatal("rundan avgjordes före sin kortaste tid")
	}
	deadline := time.Now().Add(2 * time.Second)
	for gor(k, k.Runda) < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if gor(k, k.Runda) != 2 {
		t.Fatal("rundan avgjordes inte efter sin kortaste tid")
	}
}

func TestSammaFroSammaOmgang(t *testing.T) {
	spela := func(fro uint64) []string {
		s := nyttProvspel(20)
		k := NyKvall(s, Regler{}, fro)
		k.Gor(func() {
			k.SattAI(4)
			k.StartaOmgang()
		})
		return s.historia
	}
	a, b, c := spela(7), spela(7), spela(8)
	if len(a) != 20 || len(b) != 20 {
		t.Fatalf("%d och %d rundor", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("runda %d skiljer: %q och %q", i+1, a[i], b[i])
		}
	}
	lika := true
	for i := range a {
		lika = lika && a[i] == c[i]
	}
	if lika {
		t.Error("två olika frön gav samma omgång")
	}
}

func TestNastaFro(t *testing.T) {
	f := NyttFro(123)
	f.Borja()
	if f.Nu != 123 || f.Nasta == 0 || f.Nasta > MaxFro {
		t.Fatalf("nu %d, nästa %d", f.Nu, f.Nasta)
	}
	if f.SattNasta(MaxFro + 1) {
		t.Fatal("ett för stort frö gick att sätta")
	}
	f.SattNasta(55)
	f.Borja()
	if f.Nu != 55 {
		t.Fatalf("nästa frö gällde inte: %d", f.Nu)
	}
}

func TestSimulering(t *testing.T) {
	omgangar := 0
	err := Simulera(func() Spel { return nyttProvspel(10) }, Regler{}, 1000, 4, 1, func(_ int, k *Kvall) {
		omgangar++
		if k.Runda() != 10 {
			t.Fatalf("omgången slutade efter %d rundor", k.Runda())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if omgangar != 1000 {
		t.Fatalf("%d omgångar", omgangar)
	}
}

type evigt struct{ *provspel }

func (evigt) Avgor(*Kvall, map[int]string) bool { return false }

func TestOmgangSomAldrigTarSlut(t *testing.T) {
	err := Simulera(func() Spel { return evigt{nyttProvspel(1)} }, Regler{}, 1, 2, 1, nil)
	if err == nil {
		t.Fatal("en omgång som aldrig tar slut gav inget fel")
	}
}

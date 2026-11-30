package grund

import (
	"strings"
	"testing"
	"time"
)

func TestTaktenVantarPaIngen(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	ny(t, k, false).anslut("")
	starta(t, k)
	a.onska("h")
	takter(k, 3)
	if gor(k, k.Takt) != 3 || len(s.historia) != 3 {
		t.Fatalf("takt %d, %d rader", gor(k, k.Takt), len(s.historia))
	}
	// a går åt höger varje takt; b har inte önskat något och står still.
	if s.historia[2] != "0:3 1:0" {
		t.Fatalf("efter tre takter: %q", s.historia[2])
	}
}

func TestDetSenasteOnskemaletGaller(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	a.onska("h")
	a.onska("v")
	a.onska("v")
	takter(k, 1)
	a.onska("sta")
	takter(k, 2)
	if s.historia[0] != "0:-1" || s.historia[2] != "0:-1" {
		t.Fatalf("historien: %v", s.historia)
	}
}

func TestOnskemalenKommerIOrdning(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	a.onska("h")
	a.onska("sta")
	a.onska("v")
	takter(k, 1)
	if got := strings.Join(s.ko[0], ","); got != "h,sta,v" {
		t.Fatalf("kön till takten: %q", got)
	}
	takter(k, 1)
	if len(s.ko[0]) != 0 {
		t.Fatalf("kön tömdes inte: %v", s.ko[0])
	}
}

func TestKonHallerGransen(t *testing.T) {
	k, s := provkvall(t, Regler{OnskemalPerTakt: 3})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	for _, o := range []string{"h", "v", "h", "sta", "v"} {
		a.onska(o)
	}
	takter(k, 1)
	if got := strings.Join(s.ko[0], ","); got != "h,sta,v" {
		t.Fatalf("de äldsta skulle släppas: %q", got)
	}
}

func TestOgiltigtOnskemalGallerInte(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	a.onska("hopp")
	a.skicka(`{"t":"onskan"}`)
	takter(k, 1)
	if s.historia[0] != "0:0" {
		t.Fatalf("ett ogiltigt önskemål flyttade pricken: %q", s.historia[0])
	}
}

func TestOmgangenSlutar(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	takter(k, 2)
	a.onska("ut")
	takter(k, 1)
	if gor(k, k.Fas) != FasSlut {
		t.Fatalf("fasen är %s när ingen är kvar", gor(k, k.Fas))
	}
	takter(k, 3) // gör inget efter slutet
	if len(s.historia) != 3 {
		t.Fatalf("%d takter", len(s.historia))
	}
	k.Gor(k.TillLobby)
	if gor(k, k.Fas) != FasLobby || gor(k, k.Takt) != 0 {
		t.Fatal("kvällen kom inte till lobbyn")
	}
}

func TestAvslutaNu(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	ny(t, k, false).anslut("")
	starta(t, k)
	k.Gor(k.AvslutaNu)
	if gor(k, k.Fas) != FasSlut {
		t.Fatal("omgången slutade inte")
	}
}

func TestVynHarTakten(t *testing.T) {
	k, _ := provkvall(t, Regler{Takt: 100 * time.Millisecond})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	takter(k, 2)
	m := a.senaste("tillstand")
	g := m["grund"].(map[string]any)
	if g["takt"] != 2.0 || g["taktMs"] != 100.0 || g["fas"] != "omgang" {
		t.Fatalf("grundens vy: %v", g)
	}
}

// Med klockan på kommer takterna av sig själva, ungefär tio i sekunden.
func TestKlockan(t *testing.T) {
	s := nyttProvspel(1000)
	k := NyKvall(s, Regler{Takt: 10 * time.Millisecond}, 1)
	ny(t, k, false).anslut("")
	starta(t, k)
	time.Sleep(300 * time.Millisecond)
	n := gor(k, k.Takt)
	k.Gor(k.AvslutaNu)
	if n < 15 || n > 35 {
		t.Fatalf("%d takter på 300 ms med 10 ms per takt", n)
	}
	// Efter slutet kommer inga fler takter.
	time.Sleep(50 * time.Millisecond)
	if m := gor(k, k.Takt); m > n+1 {
		t.Fatalf("takten gick vidare efter slutet: %d, sedan %d", n, m)
	}
}

// Ligger klockan långt efter rusar den inte ikapp.
func TestKlockanRusarInteIkapp(t *testing.T) {
	s := nyttProvspel(100000)
	k := NyKvall(s, Regler{Takt: 10 * time.Millisecond}, 1)
	ny(t, k, false).anslut("")
	starta(t, k)
	k.Gor(func() { time.Sleep(1500 * time.Millisecond) }) // fliken sover
	fore := gor(k, k.Takt)
	time.Sleep(100 * time.Millisecond)
	efter := gor(k, k.Takt)
	k.Gor(k.AvslutaNu)
	if efter-fore > 30 {
		t.Fatalf("%d takter på 100 ms efter att fliken sov", efter-fore)
	}
}

func TestSimuleringenGerSammaUtfall(t *testing.T) {
	kor := func() []string {
		var ut []string
		err := Simulera(func() Spel { return nyttProvspel(50) }, Regler{}, 20, 2, 7, func(_ int, k *Kvall) {
			s := k.spel.(*provspel)
			ut = append(ut, s.historia[len(s.historia)-1])
		})
		if err != nil {
			t.Fatal(err)
		}
		return ut
	}
	a, b := kor(), kor()
	if len(a) != 20 {
		t.Fatalf("%d omgångar", len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("omgång %d skiljer: %q och %q", i+1, a[i], b[i])
		}
	}
}

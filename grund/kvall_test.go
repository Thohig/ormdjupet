package grund

import (
	"testing"
)

func TestNyPlatsFarNyckelOchNamn(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	if len(nyckel) < 20 {
		t.Fatalf("platsnyckeln %q är för kort", nyckel)
	}
	p := a.plats()
	if p == nil || p.Namn == "" || p.AI {
		t.Fatalf("fel plats: %+v", p)
	}
	if !s.harHandelse(HandelseNy, p.Nr) {
		t.Error("ingen händelse om den nya platsen")
	}
}

func TestSammaNyckelGerSammaPlats(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	forut := a.plats()
	a.lamna()
	if gor(k, forut.Ansluten) {
		t.Fatal("platsen är fortfarande ansluten")
	}
	b := ny(t, k, false).anslut(nyckel)
	if b.plats() != forut {
		t.Fatal("samma nyckel gav inte samma plats")
	}
	if !s.harHandelse(HandelseTillbaka, forut.Nr) {
		t.Error("ingen händelse om att hen är tillbaka")
	}
	c := ny(t, k, false).anslut("fel-nyckel")
	if c.plats() == forut || c.plats() == nil {
		t.Fatal("en okänd nyckel ska ge en ny plats")
	}
}

func TestNamnetGerIngenPlats(t *testing.T) {
	// Platsen tas tillbaka med nyckeln, aldrig med namnet, som alla ser.
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	namn := a.plats().Namn
	a.lamna()
	b := ny(t, k, false).anslut(namn)
	if b.plats().Namn == namn {
		t.Fatal("namnet gav platsen")
	}
}

func TestNyasteFlikenVinner(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	p := a.plats()
	b := ny(t, k, false).anslut(nyckel)
	if b.plats() != p || a.plats() != nil {
		t.Fatal("den nya fliken fick inte platsen")
	}
	if a.senaste("annanflik") == nil {
		t.Error("den gamla fliken fick inget besked")
	}
	if !s.harHandelse(HandelseAnnanFlik, p.Nr) {
		t.Error("ingen händelse om den andra fliken")
	}
	// Den gamla fliken stänger sedan: platsen ska stå kvar hos den nya.
	a.lamna()
	if !gor(k, p.Ansluten) {
		t.Fatal("den gamla flikens stängning tog platsen från den nya")
	}
}

func TestLanadNyckelGerEgenPlats(t *testing.T) {
	// En ny flik i samma webbläsare lånar nyckeln, men platsen är upptagen:
	// den nya fliken blir en ny spelare.
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	b := ny(t, k, false).lanad(nyckel)
	if b.plats() == nil || b.plats() == a.plats() || a.plats() == nil {
		t.Fatal("den lånade nyckeln tog platsen från den andra fliken")
	}
	// Har den andra fliken gått ger den lånade nyckeln platsen tillbaka.
	p := a.plats()
	a.lamna()
	c := ny(t, k, false).lanad(nyckel)
	if c.plats() != p {
		t.Fatal("den lånade nyckeln gav inte tillbaka den tomma platsen")
	}
}

func TestFullKvall(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2})
	ny(t, k, false).anslut("")
	ny(t, k, false).anslut("")
	c := ny(t, k, false).anslut("")
	if c.plats() != nil || c.senaste("full") == nil {
		t.Fatal("en tredje ska inte få plats av två")
	}
}

func TestAIKliverAtSidan(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2})
	k.Gor(func() { k.SattAI(1) })
	ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	if b.plats() == nil {
		t.Fatal("AI-spelaren klev inte åt sidan")
	}
	for _, p := range gor(k, k.Platser) {
		if p.AI {
			t.Fatal("AI-spelaren är kvar")
		}
	}
	// När en plats blir ledig i lobbyn kommer AI-spelaren tillbaka.
	b.lamna()
	k.Gor(k.TillLobby)
	ai := 0
	for _, p := range gor(k, k.Platser) {
		if p.AI {
			ai++
		}
	}
	if ai != 1 {
		t.Fatalf("%d AI-spelare, ville ha 1", ai)
	}
}

func TestDenSomGickKliverAtSidan(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2})
	ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	b.lamna()
	c := ny(t, k, false).anslut("")
	if c.plats() == nil {
		t.Fatal("den som gick klev inte åt sidan för en ny människa")
	}
}

func TestSattAI(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 4})
	k.Gor(func() { k.SattAI(9) })
	if n := len(gor(k, k.Platser)); n != 3 {
		t.Fatalf("%d platser, en ska stå ledig åt en människa", n)
	}
	k.Gor(func() { k.SattAI(1) })
	if n := len(gor(k, k.Platser)); n != 1 {
		t.Fatalf("%d platser efter att AI-spelarna blev en", n)
	}
}

func TestTillstandetHarPlatserna(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	k.Gor(func() { k.SattAI(1) })
	a := ny(t, k, true).anslut("")
	m := a.senaste("tillstand")
	if m == nil {
		t.Fatal("inget tillstånd")
	}
	g := m["grund"].(map[string]any)
	if g["fas"] != "lobby" || len(g["platser"].([]any)) != 2 {
		t.Fatalf("fel tillstånd: %v", g)
	}
	if int(g["du"].(float64)) != a.plats().Nr {
		t.Fatalf("du är %v, platsen %d", g["du"], a.plats().Nr)
	}
	var spelledare bool
	for _, e := range g["platser"].([]any) {
		if e.(map[string]any)["spelledare"] == true {
			spelledare = true
		}
		if _, ok := e.(map[string]any)["nyckel"]; ok {
			t.Fatal("platsnyckeln syns för alla")
		}
	}
	if !spelledare {
		t.Error("spelledarens plats är inte märkt")
	}
}

func TestOkantMeddelandeGarTillSpelet(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	a.skicka(`{"t":"redo"}`)
	if len(s.meddelat) != 1 || s.meddelat[0] != "redo" {
		t.Fatalf("spelet fick %v", s.meddelat)
	}
}

func TestStangd(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	k.Gor(k.Stang)
	if a.senaste("stangt") == nil {
		t.Fatal("inget besked om att kvällen stänger")
	}
	b := ny(t, k, false).anslut("")
	if b.plats() != nil {
		t.Fatal("en stängd kväll gav en plats")
	}
}

func TestSpelledarensPlatsStarKvar(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 1})
	a := ny(t, k, true).anslut("") // spelledaren
	nyckel := a.nyckel()
	p := a.plats()
	b := ny(t, k, false).anslut("")
	q := b.plats()
	a.lamna() // till värdsidan
	b.lamna()
	ny(t, k, false).anslut("")
	starta(t, k)
	if gor(k, func() *Plats { return k.Plats(p.Nr) }) != p {
		t.Fatal("spelledarens plats togs bort när omgången började")
	}
	if gor(k, func() *Plats { return k.Plats(q.Nr) }) == q {
		t.Fatal("en spelare som gick står kvar")
	}
	ny(t, k, true).anslut(nyckel)
	if !gor(k, p.Ansluten) {
		t.Fatal("spelledaren fick inte tillbaka sin plats")
	}
}

func TestBaraAI(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2})
	k.Gor(func() { k.SattAI(2) })
	if n := len(gor(k, k.Platser)); n != 1 {
		t.Fatalf("%d platser utan BaraAI, ville ha 1", n)
	}
	k2, _ := provkvall(t, Regler{MaxPlatser: 2, BaraAI: true})
	k2.Gor(func() { k2.SattAI(2) })
	if n := len(gor(k2, k2.Platser)); n != 2 {
		t.Fatalf("%d platser med BaraAI, ville ha 2", n)
	}
}

func TestAskadarenTarIngenPlats(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	k.Gor(func() { k.SattAI(1) })
	a := ny(t, k, false)
	a.skicka(`{"t":"anslut","titta":true}`)
	if a.plats() != nil || len(gor(k, k.Platser)) != 1 {
		t.Fatal("åskådaren fick en plats")
	}
	if a.senaste("tillstand") == nil {
		t.Fatal("åskådaren fick inget tillstånd")
	}
}

func TestBaraAIStarKvar(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2, BaraAI: true})
	k.Gor(func() { k.SattAI(2) })
	a := ny(t, k, false).anslut("")
	if a.plats() != nil || a.senaste("full") == nil {
		t.Fatal("en människa tog en AI-spelares plats med BaraAI")
	}
}

// SattBaraAI i lobbyn: människorna kliver av och tittar, och får en plats
// igen när spelledaren väljer människor. En åskådare får ingen.
func TestSattBaraAI(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false)
	b.skicka(`{"t":"anslut","titta":true}`)
	k.Gor(func() { k.SattBaraAI(true); k.SattAI(2) })
	if a.plats() != nil {
		t.Fatal("människan satt kvar med BaraAI")
	}
	for _, p := range gor(k, k.Platser) {
		if !p.AI {
			t.Fatalf("plats %d är inte AI", p.Nr)
		}
	}
	if n := len(gor(k, k.Platser)); n != 2 {
		t.Fatalf("%d AI-platser, ville ha 2", n)
	}
	k.Gor(func() { k.SattBaraAI(false); k.SattAI(1) })
	if a.plats() == nil || a.plats().AI {
		t.Fatal("människan fick ingen plats igen")
	}
	if b.plats() != nil {
		t.Fatal("åskådaren fick en plats")
	}
	if n := len(gor(k, k.Platser)); n != 2 {
		t.Fatalf("%d platser, ville ha människan och AI-kamraten", n)
	}
}

// Under en omgång gäller SattBaraAI från nästa.
func TestSattBaraAIUnderOmgangen(t *testing.T) {
	k, _ := provkvall(t, Regler{MaxPlatser: 2, UtanKlocka: true})
	ny(t, k, false).anslut("")
	k.Gor(func() { k.SattAI(1) })
	if err := gor(k, k.StartaOmgang); err != nil {
		t.Fatal(err)
	}
	k.Gor(func() { k.SattBaraAI(true) })
	if gor(k, k.BaraAI) || !gor(k, k.BaraAINasta) {
		t.Fatal("BaraAI gällde mitt i omgången")
	}
	k.Gor(func() { k.AvslutaNu(); k.TillLobby() })
	if !gor(k, k.BaraAI) {
		t.Fatal("BaraAI gällde inte i lobbyn efter omgången")
	}
}

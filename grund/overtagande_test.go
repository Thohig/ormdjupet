package grund

import (
	"testing"
	"time"
)

func TestAITarOverDenSomGick(t *testing.T) {
	k, s := provkvall(t, Regler{Franvaro: 3 * time.Second})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	nyckel := b.nyckel()
	p := b.plats()
	starta(t, k)
	takter(k, 1)
	b.lamna() // går i takt 1
	takter(k, 2)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog över för tidigt")
	}
	takter(k, 1) // tre sekunder borta
	if !gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog inte över efter tre sekunder")
	}
	if !s.harHandelse(HandelseOvertagen, p.Nr) {
		t.Error("ingen händelse om övertagandet")
	}
	// AI:n önskar åt b från nu.
	takter(k, 10)
	if s.hall[p.Nr] == "" {
		t.Fatal("AI:n önskade inget åt b")
	}
	// b kommer tillbaka och spelar själv igen.
	ny(t, k, false).anslut(nyckel)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("b fick inte tillbaka platsen")
	}
	if !s.harHandelse(HandelseAterfick, p.Nr) {
		t.Error("ingen händelse om att b fick tillbaka platsen")
	}
	_ = a
}

func TestDenSomStarStillaTasInteOver(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 2 * time.Second})
	a := ny(t, k, false).anslut("")
	p := ny(t, k, false).anslut("").plats()
	starta(t, k)
	a.onska("h")
	takter(k, 20) // b önskar aldrig något men är kvar
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog över den som stod still")
	}
}

func TestEgetOnskemalGerTillbakaPlatsen(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	nyckel := b.nyckel()
	p := b.plats()
	starta(t, k)
	b.lamna()
	if !gor(k, func() bool { return k.TaOverNu(p.Nr) }) {
		t.Fatal("spelledaren kunde inte låta AI:n ta över")
	}
	b2 := ny(t, k, false).anslut(nyckel)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("återkomsten gav inte tillbaka platsen")
	}
	// En plats som AI:n har tagit över medan sidan är ansluten (till
	// exempel en annan flik) får tillbaka den med ett eget önskemål.
	k.Gor(func() { p.Overtagen = true })
	b2.onska("h")
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("ett eget önskemål gav inte tillbaka platsen")
	}
	_ = a
}

func TestFranvaroNollTarAldrigOver(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 0})
	ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	b.lamna()
	takter(k, 50)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog över fast frånvaron är av")
	}
}

func TestTaOverNuBaraForDenSomArBorta(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	nr := ny(t, k, false).anslut("").plats().Nr
	starta(t, k)
	if gor(k, func() bool { return k.TaOverNu(nr) }) {
		t.Fatal("AI:n tog över en ansluten spelare")
	}
}

func TestPausNarIngenManniskaArKvar(t *testing.T) {
	k, s := provkvall(t, Regler{Franvaro: time.Second})
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	k.Gor(func() { k.SattAI(1) })
	starta(t, k)
	a.lamna()
	if !gor(k, k.Pausad) {
		t.Fatal("takten pausades inte när den sista människan gick")
	}
	takter(k, 5)
	if gor(k, k.Takt) != 0 || len(s.historia) != 0 {
		t.Fatal("takten gick under pausen")
	}
	ny(t, k, false).anslut(nyckel)
	if gor(k, k.Pausad) {
		t.Fatal("pausen släppte inte när spelaren kom tillbaka")
	}
	takter(k, 1)
	if gor(k, k.Takt) != 1 {
		t.Fatal("takten gick inte efter pausen")
	}
}

func TestBaraAIPausarInte(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	k.Gor(func() { k.SattAI(2) })
	starta(t, k)
	if gor(k, k.Pausad) {
		t.Fatal("en omgång med bara AI-spelare pausades")
	}
}

func TestOmgangensSlutSlapperOvertagna(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: time.Second})
	ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	b.lamna()
	takter(k, 3)
	if !gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog inte över")
	}
	k.Gor(k.AvslutaNu)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n släppte inte platsen när omgången slutade")
	}
	k.Gor(k.TillLobby)
	if gor(k, func() *Plats { return k.Plats(p.Nr) }) != nil {
		t.Fatal("den som gick står kvar i lobbyn")
	}
}

func TestSpelarenPausar(t *testing.T) {
	k, s := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	starta(t, k)
	takter(k, 2)
	a.skicka(`{"t":"paus","paus":true}`)
	if !gor(k, k.Pausad) {
		t.Fatal("takten pausades inte när spelaren bad om det")
	}
	fore := len(s.historia)
	takter(k, 5)
	if gor(k, k.Takt) != 2 || len(s.historia) != fore {
		t.Fatal("takten gick under pausen")
	}
	a.skicka(`{"t":"paus"}`)
	if gor(k, k.Pausad) {
		t.Fatal("pausen släppte inte när spelaren fortsatte")
	}
	takter(k, 1)
	if gor(k, k.Takt) != 3 {
		t.Fatal("takten gick inte efter pausen")
	}
}

func TestPausenGallerBaraDenSomPausar(t *testing.T) {
	k, _ := provkvall(t, Regler{})
	a := ny(t, k, false).anslut("")
	ny(t, k, false).anslut("")
	starta(t, k)
	a.skicka(`{"t":"paus","paus":true}`)
	if gor(k, k.Pausad) {
		t.Fatal("takten stod still fast den andra inte hade pausat")
	}
}

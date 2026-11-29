package grund

import "testing"

func TestAITarOverDenSomGick(t *testing.T) {
	k, s := provkvall(t, Regler{Franvaro: 2})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	nyckel := b.nyckel()
	p := b.plats()
	starta(t, k)
	b.lamna() // går i runda 1
	a.drag("vanta")
	k.Gor(k.AvgorNu) // runda 1 → 2: inte två hela rundor än
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog över för tidigt")
	}
	a.drag("vanta") // runda 2 → 3
	k.Gor(k.AvgorNu)
	if !gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog inte över efter två rundor")
	}
	if !gor(k, func() bool { return k.HarValt(p) }) {
		t.Fatal("AI:n valde inget drag")
	}
	if !s.harHandelse(HandelseOvertagen, p.Nr) {
		t.Error("ingen händelse om övertagandet")
	}
	// Med AI:n på b:s plats avgörs rundorna när a har valt.
	a.drag("vanta")
	if gor(k, k.Runda) != 4 {
		t.Fatalf("runda %d, ville ha 4", gor(k, k.Runda))
	}
	// b kommer tillbaka och spelar själv igen.
	ny(t, k, false).anslut(nyckel)
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("b fick inte tillbaka platsen")
	}
	if !s.harHandelse(HandelseAterfick, p.Nr) {
		t.Error("ingen händelse om att b fick tillbaka platsen")
	}
}

func TestAITarOverDenSomStarStilla(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 2})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	for i := 0; i < 2; i++ {
		a.drag("vanta")
		k.Gor(k.AvgorNu)
	}
	if !gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog inte över den som stod still")
	}
	b.drag("vinka")
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("ett eget drag gav inte tillbaka platsen")
	}
}

func TestFranvaroNollTarAldrigOver(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 0})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	b.lamna()
	for i := 0; i < 4; i++ {
		a.drag("vanta")
		k.Gor(k.AvgorNu)
	}
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n tog över fast det var avstängt")
	}
}

func TestSpelledarenTarOverDirekt(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 0})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	if gor(k, func() bool { return k.TaOverNu(p.Nr) }) {
		t.Fatal("AI:n tog över en som är ansluten")
	}
	b.lamna()
	if !gor(k, func() bool { return k.TaOverNu(p.Nr) }) {
		t.Fatal("AI:n tog inte över")
	}
	a.drag("vanta")
	if gor(k, k.Runda) != 2 {
		t.Fatal("rundan avgjordes inte när AI:n hade valt åt b")
	}
}

func TestPausNarIngenManniskaArKvar(t *testing.T) {
	k, s := provkvall(t, Regler{Franvaro: 1})
	k.Gor(func() { k.SattAI(1) })
	a := ny(t, k, false).anslut("")
	nyckel := a.nyckel()
	starta(t, k)
	a.lamna()
	if !gor(k, k.Pausad) {
		t.Fatal("rundan pausades inte")
	}
	k.Gor(k.AvgorNu)
	if gor(k, k.Runda) != 1 || len(s.historia) != 0 {
		t.Fatal("rundan avgjordes under pausen")
	}
	ny(t, k, false).anslut(nyckel)
	if gor(k, k.Pausad) {
		t.Fatal("pausen släppte inte när människan kom tillbaka")
	}
}

func TestOmgangensSlutSlapperOvertagna(t *testing.T) {
	k, _ := provkvall(t, Regler{Franvaro: 1})
	a := ny(t, k, false).anslut("")
	b := ny(t, k, false).anslut("")
	p := b.plats()
	starta(t, k)
	b.lamna()
	for i := 0; i < 10 && gor(k, k.Fas) == FasOmgang; i++ {
		a.drag("vanta")
		k.Gor(k.AvgorNu) // b:s plats väntar på tiden tills AI:n har tagit över
	}
	if gor(k, func() bool { return p.Overtagen }) {
		t.Fatal("AI:n släppte inte platsen när omgången var slut")
	}
	k.Gor(k.TillLobby)
	if gor(k, func() *Plats { return k.Plats(p.Nr) }) != nil {
		t.Fatal("den som gick står kvar i lobbyn efter omgången")
	}
}

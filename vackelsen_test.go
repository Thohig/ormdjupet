package main

import (
	"testing"
)

func TestVackelsen(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var barare *varelse
	k.Gor(func() {
		bredvidVarandra(l)
		l.vandrarenDor(k, 1, l.vand.V[1], "v:krypare")
		for _, e := range l.vand.Varelser {
			if e.Laga == 2 {
				barare = e
			}
		}
	})
	if barare == nil {
		t.Fatal("ingen lågbärare")
	}
	d := gor(k, func() int { return avstand([2]int{barare.X, barare.Y}, l.vand.V[1].kropp()) })
	if d < 2 {
		t.Fatalf("lågbäraren dök upp %d rutor från kroppen", d)
	}
	// Irrblosset går, men inte längre bort än radien från den levande.
	onska(t, a, k, "sta")
	k.Gor(func() {
		w := l.vand.V[1]
		w.Hall = "o"
	})
	takter(k, 30)
	k.Gor(func() {
		w, v := l.vand.V[1], l.vand.V[0]
		if avstand([2]int{w.X, w.Y}, [2]int{v.X, v.Y}) > l.data.Vackelsen.IrrblossRadie+1 {
			t.Errorf("irrblosset gick %d rutor bort", avstand([2]int{w.X, w.Y}, [2]int{v.X, v.Y}))
		}
		// Lågbäraren faller, och lågan ligger i högen.
		barare.Liv = 0
		l.vand.dor(barare, k.Takt(), l.data.varelsetyp(barare.Typ), l.data)
	})
	var laga foremal
	k.Gor(func() {
		for _, h := range l.vand.Hogar {
			for _, f := range h.Foremal {
				if f.Dod == 2 {
					laga = f
				}
			}
		}
	})
	if laga.ID == 0 {
		t.Fatal("lågbäraren tappade ingen låga")
	}
	// Den levande bär lågan till kroppen.
	k.Gor(func() {
		v := l.vand.V[0]
		v.Ryggsack = append(v.Ryggsack, laga)
		p := l.vand.V[1].kropp()
		v.X, v.Y = p[0]+1, p[1]
		if !l.vand.djup.Gangbar(v.X, v.Y) {
			v.X, v.Y = p[0], p[1]
		}
	})
	takter(k, 1)
	w := vandrareNr(k, l, 1)
	if w.Dod || !w.Vackt || w.Liv != 1 || w.Fackla == 0 {
		t.Fatalf("efter lågan: död %v, väckt %v, liv %d, fackla %d", w.Dod, w.Vackt, w.Liv, w.Fackla)
	}
	if n := gor(k, func() int { return len(l.vand.Mitt) }); n != 1 {
		t.Fatalf("%d rader i krönikan", n)
	}
	// En gång per natt: nästa död får ingen låga.
	k.Gor(func() { l.vandrarenDor(k, 1, l.vand.V[1], "") })
	if gor(k, func() bool { return l.vand.V[1].irrbloss() }) {
		t.Fatal("den väckta fick en låga till")
	}
}

func TestIngenVackelseEnsamEllerEfterDanet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	k.Gor(func() {
		lugn(l)
		l.vand.V[0].Uppe = true
		l.vandrarenDor(k, 1, l.vand.V[1], "")
	})
	if gor(k, func() bool { return l.vand.V[1].irrbloss() }) {
		t.Fatal("en låga utan någon som kan väcka")
	}
}

func TestAIBarLaganTillKroppen(t *testing.T) {
	_, l, _, _ := provvandring(t)
	lugn(l)
	v, w := l.vand.V[0], l.vand.V[1]
	w.Dod, w.Laga = true, true
	w.Kropp = &[2]int{w.X, w.Y}
	f := l.vand.nyttForemal("lagan")
	f.Dod = 2
	v.Ryggsack = []foremal{f}
	if o := l.vand.aiVackelse(0, v, l.data); o != "m:"+itoa(w.X)+","+itoa(w.Y) {
		t.Fatalf("AI:n med lågan önskar %q", o)
	}
}

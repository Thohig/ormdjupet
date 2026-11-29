package main

import (
	"slices"
	"testing"

	"djupet/grund"
)

// klar ger en vandrare med klassen och föremålen i ryggsäcken.
func klar(l *lobby, klass string, typer ...string) *vandrare {
	d := l.data
	c := d.klass(klass)
	v := &vandrare{Klass: klass, Liv: d.Strid.Liv + c.Liv, MaxLiv: d.Strid.Liv + c.Liv, Fackla: d.takter(d.Sikten.Brinntid)}
	for _, typ := range typer {
		v.Ryggsack = append(v.Ryggsack, l.vand.nyttForemal(typ))
	}
	return v
}

func idFor(v *vandrare, typ string) int {
	for _, f := range slices.Concat(v.Ryggsack, v.Pa) {
		if f.Typ == typ {
			return f.ID
		}
	}
	return 0
}

func TestVardenaFranDockan(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := klar(l, "magiker", "kortsvard", "ringbrynja", "mjuka_stovlar", "kopparring")
	for _, typ := range []string{"kortsvard", "ringbrynja", "kopparring"} {
		l.taPa(v, idFor(v, typ))
	}
	if got := d.varde(v, "kraft", 0); got != 1 {
		t.Errorf("kraften blev %g", got)
	}
	if got := d.varde(v, "forsvar", 0); got != 2 {
		t.Errorf("försvaret blev %g", got)
	}
	// Ringbrynjan: ljudet är en faktor, och Magikern slår kortare.
	if got := d.varde(v, "ljud", 1); got != 2 {
		t.Errorf("ljudet blev %g", got)
	}
	if got, klass := d.varde(v, "avstand", 0), d.klass("magiker").varde("avstand", 0); got != klass-2 {
		t.Errorf("Magikern i ringbrynja slår på %g rutor, utan på %g", got, klass)
	}
	if got := d.varde(v, "vila", 1); got != 0.75 {
		t.Errorf("vilan blev %g", got)
	}
	// Stövlarna halverar ljudet från brynjan.
	l.taPa(v, idFor(v, "mjuka_stovlar"))
	if got := d.varde(v, "ljud", 1); got != 1 {
		t.Errorf("med stövlarna blev ljudet %g", got)
	}
}

func TestTaPaOchAvPaSammaPlats(t *testing.T) {
	_, l, _, _ := provvandring(t)
	v := klar(l, "legoknekt", "laderhuva", "jarnhjalm", "kortsvard", "rund_skold", "stridsyxa")
	l.taPa(v, idFor(v, "laderhuva"))
	l.taPa(v, idFor(v, "jarnhjalm"))
	if len(v.Pa) != 1 || v.Pa[0].Typ != "jarnhjalm" || idFor(v, "laderhuva") == 0 || !slices.ContainsFunc(v.Ryggsack, func(f foremal) bool { return f.Typ == "laderhuva" }) {
		t.Fatalf("på huvudet: %+v, i ryggsäcken %+v", v.Pa, v.Ryggsack)
	}
	l.taPa(v, idFor(v, "kortsvard"))
	l.taPa(v, idFor(v, "rund_skold"))
	// Yxan tar båda händerna: svärdet och skölden hamnar i ryggsäcken.
	l.taPa(v, idFor(v, "stridsyxa"))
	if got := v.bar(); !slices.Equal(got, []string{"jarnhjalm", "stridsyxa"}) {
		t.Fatalf("vandraren har på sig %v", got)
	}
	l.taAv(v, idFor(v, "stridsyxa"))
	if got := v.bar(); !slices.Equal(got, []string{"jarnhjalm"}) || len(v.Ryggsack) != 4 {
		t.Fatalf("efter att ha tagit av yxan: %v och %d i ryggsäcken", got, len(v.Ryggsack))
	}
	// Det man har på sig väger också, och facklan som skölden släckte.
	if v.Slackt == 0 || v.tyngd(l.data) != 1+3+2+3+4+l.data.Foremal.TyngdFackla {
		t.Fatalf("tyngden blev %g", v.tyngd(l.data))
	}
}

func TestSkoldenSlackerFacklan(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := klar(l, "legoknekt", "rund_skold")
	v.Fackla = 500
	v.Facklor = 1
	l.taPa(v, idFor(v, "rund_skold"))
	if v.Fackla != 0 || v.Slackt != 500 || v.radie(d) != d.Sikten.RadieSlocknad {
		t.Fatalf("med skölden: facklan %d, släckt %d, radien %d", v.Fackla, v.Slackt, v.radie(d))
	}
	// Ingen ny tänds av sig själv medan handen är upptagen.
	v.branna(d)
	if v.Fackla != 0 || v.Facklor != 1 {
		t.Fatalf("en fackla tändes med skölden i handen: %d, %d kvar", v.Fackla, v.Facklor)
	}
	l.tandFacklan(v)
	if v.Fackla != 500 || v.Slackt != 0 || len(v.Pa) != 0 || v.Facklor != 1 {
		t.Fatalf("T: facklan %d, släckt %d, på sig %v, i packningen %d", v.Fackla, v.Slackt, v.bar(), v.Facklor)
	}
}

func TestLyktanBrinnerLangre(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := klar(l, "tjuv", "oljelykta")
	l.taPa(v, idFor(v, "oljelykta"))
	if v.handenUpptagen(d) || v.Fackla == 0 {
		t.Fatal("lyktan släckte facklan")
	}
	forut := v.Fackla
	for range 100 {
		v.branna(d)
	}
	if brunnit := forut - v.Fackla; brunnit != 50 {
		t.Fatalf("på 100 takter brann lyktan %d", brunnit)
	}
}

func TestAmulettenGerEttLiv(t *testing.T) {
	_, l, _, _ := provvandring(t)
	v := klar(l, "legoknekt", "benamulett")
	forut := v.MaxLiv
	l.taPa(v, idFor(v, "benamulett"))
	if v.MaxLiv != forut+1 {
		t.Fatalf("med amuletten har vandraren %d liv, förut %d", v.MaxLiv, forut)
	}
	v.Liv = v.MaxLiv
	l.taAv(v, idFor(v, "benamulett"))
	if v.MaxLiv != forut || v.Liv != forut {
		t.Fatalf("utan amuletten: %d av %d liv", v.Liv, v.MaxLiv)
	}
}

func TestDenAndraSerDetManHarPaSig(t *testing.T) {
	k, l, a, b := provvandring(t)
	k.Gor(func() {
		lugn(l)
		v, w := l.vand.V[0], l.vand.V[1]
		w.X, w.Y = v.X+1, v.Y
		v.Ryggsack = []foremal{l.vand.nyttForemal("laderhuva"), l.vand.nyttForemal("kortsvard")}
	})
	onska(t, a, k, "pa:"+itoa(gor(k, func() int { return l.vand.V[0].Ryggsack[0].ID })))
	takter(k, 2)
	_, s := b.vanta(t, func(_ grund.Vy, s spelarvy) bool {
		for _, w := range s.Vandrare {
			if w.Nr == 0 && len(w.Bar) > 0 {
				return true
			}
		}
		return false
	})
	if len(s.Ryggsack) != 0 || len(s.Pa) != 0 {
		t.Fatalf("den andra fick ryggsäcken eller dockan: %+v %+v", s.Ryggsack, s.Pa)
	}
	for _, w := range s.Vandrare {
		if w.Nr == 0 && !slices.Equal(w.Bar, []string{"laderhuva"}) {
			t.Fatalf("den andra ser %v", w.Bar)
		}
	}
	_, egen := a.vanta(t, func(_ grund.Vy, s spelarvy) bool { return len(s.Pa) == 1 })
	if egen.Pa[0].Plats != "huvudet" || len(egen.Ryggsack) != 1 {
		t.Fatalf("den egna dockan: %+v, ryggsäcken %+v", egen.Pa, egen.Ryggsack)
	}
}

func TestAIGarPaSigDetBasta(t *testing.T) {
	_, l, _, _ := provvandring(t)
	d := l.data
	v := klar(l, "legoknekt", "laderhuva", "rund_skold")
	v.Personlighet = "girig"
	o := l.vand.aiTaForemal(v, d)
	if o != "pa:"+itoa(idFor(v, "laderhuva")) {
		t.Fatalf("AI:n önskade %q", o)
	}
	l.taPa(v, idFor(v, "laderhuva"))
	if o := l.vand.aiTaForemal(v, d); o != "" {
		t.Fatalf("AI:n önskade %q, och skölden släcker facklan", o)
	}
}

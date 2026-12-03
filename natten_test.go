package main

import (
	"slices"
	"testing"

	"djupet/grund"
)

// provnatt ger en vandring med en kort natt: 0,2 minuter är 120 takter,
// och djupet dånar en tredjedel före slutet.
func provnatt(t *testing.T) (*grund.Kvall, *lobby, *provanslutning, *provanslutning) {
	t.Helper()
	k, l, a, b := provvandring(t)
	k.Gor(func() { l.vand.Natt = l.data.nyNatt(0.2) })
	return k, l, a, b
}

// stall ställer vandraren på plats nr på rutan.
func stall(k *grund.Kvall, l *lobby, nr int, p [2]int) {
	k.Gor(func() {
		v := l.vand.V[nr]
		v.X, v.Y, v.FranX, v.FranY, v.Hall, v.Mal = p[0], p[1], p[0], p[1], "", nil
	})
}

// TestGryningen: när natten är slut blir den som är nere kvar, och
// vandringen är slut.
func TestGryningen(t *testing.T) {
	k, l, a, _ := provnatt(t)
	onska(t, a, k, "upp") // a går upp vid sin ingång
	takter(k, 121)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s efter gryningen", gor(k, k.Fas))
	}
	k.Gor(func() {
		a, b := l.vand.V[0], l.vand.V[1]
		if !a.Uppe || a.Kvar || b.Uppe || !b.Kvar {
			t.Fatalf("uppe %v %v, kvar %v %v", a.Uppe, b.Uppe, a.Kvar, b.Kvar)
		}
		if !l.vand.Kronika.Vandrare[1].Kvar {
			t.Fatal("krönikan säger inte att b blev kvar")
		}
	})
}

// TestNattenIBilden: natten och ljusschaktet överlever en omladdning.
func TestNattenIBilden(t *testing.T) {
	k, l, _, _ := provnatt(t)
	takter(k, 82)
	k.Gor(func() {
		raw, err := l.Bild(k)
		if err != nil {
			t.Fatal(err)
		}
		l2 := nyLobby(l.data, 2)
		if err := l2.Atersta(k, raw); err != nil {
			t.Fatal(err)
		}
		n, n2 := l.vand.Natt, l2.vand.Natt
		if n2 == nil || n2.Schakt == nil || *n2.Schakt != *n.Schakt || n2.Danat != n.Danat || n2.Rader != n.Rader {
			t.Fatalf("natten blev %+v, var %+v", n2, n)
		}
		if l2.vand.djup.uppgangVid(n.Schakt[0], n.Schakt[1]) != uppgangSchakt {
			t.Fatal("ljusschaktet är inte en väg upp efter omladdningen")
		}
	})
}

// TestIngenGrans: utan gräns finns ingen natt, men värdsidan kan inte
// välja den (docs/motet.md).
func TestIngenGrans(t *testing.T) {
	d := provdata(t, "sv")
	if d.nattMinuter(d.Natten.ProvMinuter) != float64(d.Natten.ProvMinuter) {
		t.Fatal("provlängden blev förvalet")
	}
	if d.nyNatt(0) != nil || d.nattMinuter(7) != float64(d.Natten.Forval) {
		t.Fatal("ingen gräns ger en natt, eller ett okänt val blir inte förvalet")
	}
	if slices.Contains(d.Natten.Langder, 0) || d.nattMinuter(0) != float64(d.Natten.Forval) {
		t.Fatal("ingen gräns går att välja på värdsidan")
	}
	if s := (Installningar{Natt: 0}).normalisera(); s.Natt != standard.Natt {
		t.Fatalf("en sparad natt utan gräns blev %d", s.Natt)
	}
}

// TestEnRuta: när {n} är 1 står det ”en ruta”, inte ”1 rutor”.
func TestEnRuta(t *testing.T) {
	for _, s := range sprakkoder {
		d := provdata(t, s)
		if en, fler := d.Text("kronika_langst", "n", "1", "tid", "X"), d.Text("kronika_langst", "n", "2", "tid", "X"); en == fler || en != d.Text("kronika_langst_en", "tid", "X") {
			t.Fatalf("%s: %q och %q", s, en, fler)
		}
	}
}

// TestDanet: raderna kommer, djupet dånar en gång, och ljusschaktet
// ligger på golv och är en väg upp.
func TestDanet(t *testing.T) {
	k, l, a, b := provnatt(t)
	var n natt
	k.Gor(func() { n = *l.vand.Natt })
	if n.Langd != 120 || n.Danet != 80 {
		t.Fatalf("natten är %d takter och dånar vid %d", n.Langd, n.Danet)
	}
	takter(k, n.Danet+1)
	var schakt [2]int
	k.Gor(func() {
		w := l.vand
		if w.Natt.Danat == 0 || w.Natt.Schakt == nil {
			t.Fatal("djupet dånade inte, eller inget ljusschakt")
		}
		vantade := 0
		for _, r := range l.data.Stamningen.Natten {
			if r.Del <= float64(n.Danet+1)/float64(n.Langd) {
				vantade++
			}
		}
		if w.Natt.Rader != vantade {
			t.Fatalf("%d av raderna under natten kom", w.Natt.Rader)
		}
		schakt = *w.Natt.Schakt
		if w.djup.Ruta(schakt[0], schakt[1]) != rutaGolv || w.djup.uppgangVid(schakt[0], schakt[1]) != uppgangSchakt {
			t.Fatalf("ljusschaktet %v är inte en väg upp på golv", schakt)
		}
		for nr, v := range w.vandrare() {
			harKort := false
			for _, c := range v.kort {
				harKort = harKort || c.Bild == "danet"
			}
			if !harKort {
				t.Fatalf("%d fick inget kort när djupet dånade", nr)
			}
		}
	})
	danat := n.Danet
	takter(k, 5)
	k.Gor(func() {
		if l.vand.Natt.Danat > danat+1 {
			t.Fatal("djupet dånade två gånger")
		}
	})
	// Båda går upp vid schaktet.
	stall(k, l, 0, schakt)
	onska(t, a, k, "upp")
	takter(k, 1)
	stall(k, l, 1, schakt)
	onska(t, b, k, "upp")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s när båda är uppe", gor(k, k.Fas))
	}
	if gor(k, func() string { return l.vand.Kronika.Vandrare[0].UppVid }) != gor(k, func() string { return l.data.Text("kronika_upp_schaktet") }) {
		t.Fatal("krönikan säger inte att vandraren gick upp vid schaktet")
	}
}

// TestLamnaVandringen: den som lämnar vandringen i pausmenyn blir kvar,
// som vid gryningen, och vandringen slutar när ingen annan är nere
// (docs/ljudet.md).
func TestLamnaVandringen(t *testing.T) {
	k, l, a, b := provnatt(t)
	onska(t, a, k, "lamna")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasOmgang {
		t.Fatal("vandringen slutade fast b är kvar nere")
	}
	onska(t, b, k, "upp")
	takter(k, 1)
	if gor(k, k.Fas) != grund.FasSlut {
		t.Fatalf("fasen är %s", gor(k, k.Fas))
	}
	k.Gor(func() {
		v := l.vand.V[0]
		if !v.Kvar || !v.Lamnade || v.Uppe || v.Dod {
			t.Fatalf("a: kvar %v lämnade %v uppe %v död %v", v.Kvar, v.Lamnade, v.Uppe, v.Dod)
		}
		if kv := l.vand.Kronika.Vandrare[0]; !kv.Kvar || !kv.Lamnade {
			t.Fatal("krönikan säger inte att a lämnade vandringen")
		}
	})
}

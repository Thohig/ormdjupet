package main

import "testing"

// rutparUtomSikt ger två rutor bredvid varandra en bit från vandraren,
// som hen inte ser och som inte ligger i ett ingångsrum.
func rutparUtomSikt(t *testing.T, l *lobby, v *vandrare) ([2]int, [2]int) {
	t.Helper()
	dj := l.vand.djup
	for r := 12; r < 40; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				x, y := v.X+dx, v.Y+dy
				if max(abs(dx), abs(dy)) != r || !dj.Gangbar(x, y) || !dj.Gangbar(x+1, y) || v.ser(x, y) || v.ser(x+1, y) ||
					dj.iIngangsrum(x, y) || dj.iIngangsrum(x+1, y) || l.vand.upptagen(-1, x, y) || l.vand.upptagen(-1, x+1, y) {
					continue
				}
				return [2]int{x, y}, [2]int{x + 1, y}
			}
		}
	}
	t.Skip("hittade inga rutor att pröva")
	return [2]int{}, [2]int{}
}

// TestSlagsmalet: två fiender bredvid varandra slåss tills den ena har
// fallit, och den som faller lämnar en hög.
func TestSlagsmalet(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var a, b *varelse
	k.Gor(func() {
		lugn(l)
		w := l.vand
		p, q := rutparUtomSikt(t, l, w.V[0])
		d := l.data
		a = w.lagVarelse(d, d.varelsetyp("benvaktare"), p)
		b = w.lagVarelse(d, d.varelsetyp("krypare"), q)
		a.Syssla, b.Syssla = "", ""
	})
	for range 120 {
		takter(k, 10)
		klar := false
		k.Gor(func() { klar = a.Liv <= 0 || b.Liv <= 0 })
		if klar {
			break
		}
	}
	k.Gor(func() {
		if a.Liv > 0 && b.Liv > 0 {
			t.Fatalf("ingen föll: %d och %d liv, slass %d och %d", a.Liv, b.Liv, a.Slass, b.Slass)
		}
		fallen := a
		if b.Liv <= 0 {
			fallen = b
		}
		if fallen.Dog == 0 || a.Slass != 0 || b.Slass != 0 {
			t.Fatalf("den fallna har inget spår, eller slagsmålet pågår: dog %d, slass %d och %d", fallen.Dog, a.Slass, b.Slass)
		}
	})
}

// TestIngetSlagsmal: det som inte är fiender, och det som sover i
// hjärtat, slåss inte.
func TestIngetSlagsmal(t *testing.T) {
	k, l, _, _ := provvandring(t)
	var a, b *varelse
	k.Gor(func() {
		lugn(l)
		w := l.vand
		p, q := rutparUtomSikt(t, l, w.V[0])
		d := l.data
		a = w.lagVarelse(d, d.varelsetyp("benvaktare"), p)
		b = w.lagVarelse(d, d.varelsetyp("fjallvakt"), q)
		a.Syssla, b.Syssla = "", ""
	})
	takter(k, 100)
	k.Gor(func() {
		if a.Slass != 0 || b.Slass != 0 || a.Liv < l.data.varelsetyp("benvaktare").Liv {
			t.Fatal("benväktaren och fjällvakten slogs, fast de inte är fiender")
		}
		d := l.data
		h := d.hjartatsTyp()
		for _, typ := range d.Varelser.Typer {
			if typ.Hjartat && len(typ.Fiender) > 0 || h != nil && len(h.Fiender) > 0 {
				t.Fatal("det som sover har fiender")
			}
		}
	})
}

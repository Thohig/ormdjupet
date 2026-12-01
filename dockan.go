package main

// Dockan (docs/foremalen.md, steg 2): det vandraren har på sig, på
// platserna huvudet, halsen, kroppen, manteln, händerna, fingret, bältet
// och fötterna. Ett föremål för båda händerna tar båda. Det man har på sig
// lägger sina värden till klassens, och syns på figuren för båda. Facklan
// sitter i vänster hand: en sköld eller ett vapen för båda händerna
// släcker den, och T tänder den igen och tar av det som satt där.

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// platserFor ger händerna ett föremål tar: bada är båda.
func platserFor(plats string) []string {
	if plats == "bada" {
		return []string{"vanster", "hoger"}
	}
	return []string{plats}
}

// faktorVarden är värdena som multipliceras, inte läggs till: 1 är som
// utan.
var faktorVarden = map[string]bool{"brinntid": true, "ljud": true, "vila": true, "fast": true, "kisttid": true, "vatten": true}

// varde ger vandrarens värde: klassens, och det hen har på sig, med
// straffet för klassen, det som har vänt, gåvans värde och det hen har
// druckit (drycker.go).
func (d *Data) varde(v *vandrare, namn string, annars float64) float64 {
	x := d.klass(v.Klass).varde(namn, annars)
	lagg := func(varden map[string]float64) {
		if y, ok := varden[namn]; ok {
			if faktorVarden[namn] {
				x *= y
			} else {
				x += y
			}
		}
	}
	for _, f := range v.Pa {
		t := d.foremalstyp(f.Typ)
		if t == nil {
			continue
		}
		varden := t.aktiva(f)
		lagg(varden)
		lagg(t.Straff[v.Klass])
		if f.Fick > 0 && gavansVarde(varden) == namn {
			x++
		}
	}
	for _, e := range v.Verkan {
		if e.Till > v.nu {
			lagg(e.Varden)
		}
	}
	return x
}

// aktiva är föremålets värden just nu: de vända när det har vänt.
func (t *Foremalstyp) aktiva(f foremal) map[string]float64 {
	if f.Vant && t.Vander != nil {
		return t.Vander.Varden
	}
	return t.Varden
}

// gavansVarde är värdet en gåva ger ett till: det största som läggs
// till, eller "" för inget.
func gavansVarde(varden map[string]float64) string {
	bast, storst := "", 0.0
	for _, namn := range slices.Sorted(maps.Keys(varden)) {
		if x := varden[namn]; !faktorVarden[namn] && x > storst {
			bast, storst = namn, x
		}
	}
	return bast
}

// blockerar är sant för ett föremål i vänster hand som inte själv bär
// lågan, som en sköld eller ett vapen för båda händerna. Lyktan och
// fackelskölden låter facklan sitta kvar.
func (t *Foremalstyp) blockerar() bool {
	_, lyser := t.Varden["brinntid"]
	return slices.Contains(platserFor(t.Plats), "vanster") && !lyser && !t.Lagan
}

// handenUpptagen är sant när vänster hand har något som facklan inte får
// plats bredvid.
func (v *vandrare) handenUpptagen(d *Data) bool {
	for _, f := range v.Pa {
		if t := d.foremalstyp(f.Typ); t != nil && t.blockerar() {
			return true
		}
	}
	return false
}

// taPa tar på föremålet ur ryggsäcken; det som satt på samma plats läggs i
// ryggsäcken där det nya låg. Tar man något i vänster hand som facklan
// inte ryms bredvid släcks den och läggs i ryggsäcken med tiden den hade
// kvar.
func (l *lobby) taPa(v *vandrare, id int) bool {
	d := l.data
	i := slices.IndexFunc(v.Ryggsack, func(f foremal) bool { return f.ID == id })
	if i < 0 {
		return false
	}
	f := v.Ryggsack[i]
	t := d.foremalstyp(f.Typ)
	if t == nil {
		return false
	}
	platser := platserFor(t.Plats)
	if t.Dryck != nil || t.Laga || l.sitterFast(v, platser) {
		return false
	}
	v.Ryggsack = slices.Delete(v.Ryggsack, i, i+1)
	v.Pa = slices.DeleteFunc(v.Pa, func(g foremal) bool {
		gt := d.foremalstyp(g.Typ)
		if gt == nil || !overlappar(platser, platserFor(gt.Plats)) {
			return false
		}
		g.X, g.Y = f.X, f.Y
		v.Ryggsack = append(v.Ryggsack, g)
		return true
	})
	f.X, f.Y, f.Buren = 0, 0, 0
	if t.Vander == nil || !t.Vander.fastnar() {
		f.Vant = false
	}
	v.Pa = append(v.Pa, f)
	if t.blockerar() && v.Fackla > 0 {
		v.Slackt, v.Fackla = v.Fackla, 0
	}
	l.efterDockan(v)
	return true
}

// taAv tar av föremålet och lägger det i ryggsäcken, utom det som är
// förbannat (verkan.go).
func (l *lobby) taAv(v *vandrare, id int) bool {
	i := slices.IndexFunc(v.Pa, func(f foremal) bool { return f.ID == id })
	if i < 0 {
		return false
	}
	if t := l.data.foremalstyp(v.Pa[i].Typ); t != nil && t.Forbannad && l.vand.annanNere(v) {
		return false
	}
	f := v.Pa[i]
	v.Pa = slices.Delete(v.Pa, i, i+1)
	f.X, f.Y = nyttLage(len(v.Ryggsack))
	v.Ryggsack = append(v.Ryggsack, f)
	l.efterDockan(v)
	return true
}

func overlappar(a, b []string) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

// efterDockan räknar om det som beror på det man har på sig: liven och
// sikten.
func (l *lobby) efterDockan(v *vandrare) {
	d := l.data
	v.MaxLiv = max(1, d.Strid.Liv+d.klass(v.Klass).Liv+int(d.varde(v, "liv", 0)))
	v.Liv = max(1, min(v.Liv, v.MaxLiv))
	v.sikt = nil
}

// tandFacklan är T: den tar av det som sitter i vänster hand, och tänder
// den släckta facklan igen eller en ny ur packningen.
func (l *lobby) tandFacklan(v *vandrare) {
	d := l.data
	if v.Slackt == 0 && v.Facklor == 0 {
		return
	}
	l.avBlockerande(v)
	if v.Slackt > 0 {
		v.Fackla, v.Slackt = max(v.Fackla, v.Slackt), 0
		return
	}
	v.tand(d)
}

// tolkaDockan läser pa:id och av:id.
func tolkaDockan(o string) (sort string, id int, ok bool) {
	sort, rest, hittad := strings.Cut(o, ":")
	if !hittad || (sort != "pa" && sort != "av") {
		return "", 0, false
	}
	id, err := strconv.Atoi(rest)
	return sort, id, err == nil && id > 0
}

// avBlockerande tar av det som sitter i vänster hand och inte bär lågan.
func (l *lobby) avBlockerande(v *vandrare) {
	for _, f := range slices.Clone(v.Pa) {
		if t := l.data.foremalstyp(f.Typ); t != nil && t.blockerar() {
			l.taAv(v, f.ID)
		}
	}
}

// taVaggfackla tar väggfacklan i vänster hand, och tar av det som satt
// där.
func (l *lobby) taVaggfackla(v *vandrare) bool {
	l.avBlockerande(v)
	return l.vand.ta(v, l.data)
}

// bar ger typerna vandraren har på sig, sorterade, för figuren.
func (v *vandrare) bar() []string {
	var ut []string
	for _, f := range v.Pa {
		ut = append(ut, f.Typ)
	}
	slices.Sort(ut)
	return ut
}

package main

// Krönikan (docs/slutet.md): när vandringen är slut berättar den båda
// vägarna bredvid varandra, med var de möttes, korsades och nästan möttes,
// var och ens höjdpunkter med sina spelkort, och hur det slutade. Vägen och
// spelkorten sparas medan vandringen pågår, och krönikan byggs en gång när
// den är slut och sparas som den är.

import (
	"slices"
	"sort"
	"strconv"

	"djupet/grund"
)

// Kronikdata är krönikans siffror ur data/kronikan.json.
type Kronikdata struct {
	HojdMax   int      `json:"hojdpunkter_max"`
	Alltid    []string `json:"alltid"`
	Utan      []string `json:"utan"`
	NaraRutor int      `json:"nara_rutor"`
}

func (d *Data) kontrolleraKronikan(k *grund.Kontroll) {
	const fil = "kronikan.json"
	c := d.Kronikan
	if c.HojdMax < 1 || c.HojdMax > 30 || c.NaraRutor < 1 || c.NaraRutor > 100 {
		k.Fel(fil, "hojdpunkter_max ska vara 1–30 och nara_rutor 1–100")
	}
	for _, s := range append(slices.Clone(c.Alltid), c.Utan...) {
		if !slices.Contains(d.Spelkort.Ordning, s) {
			k.Fel(fil, "sorten %q står inte i ordningen i spelkort.json", s)
		}
	}
}

// hojd är ett spelkort vandraren fick, med takten.
type hojd struct {
	Takt int      `json:"takt"`
	Kort spelkort `json:"kort"`
}

// hojdMax är hur många spelkort vandraren sparar till krönikan.
const hojdMax = 400

// kronvandrare är en vandrare i krönikan.
type kronvandrare struct {
	Nr           int      `json:"nr"`
	Namn         string   `json:"namn"`
	Klass        string   `json:"klass"`
	Personlighet string   `json:"personlighet,omitempty"`
	Ingang       [2]int   `json:"ingang"`
	Vag          [][2]int `json:"vag"`
	Hojd         []hojd   `json:"hojd"`
	Uppe         bool     `json:"uppe,omitempty"`
	Dod          bool     `json:"dod,omitempty"`
	Orsak        string   `json:"orsak,omitempty"` // vad som dödade henom
	Guld         int      `json:"guld"`
	LangstBort   int      `json:"langstBort"`
	Takter       int      `json:"takter"` // hur länge hen var nere
	// Foremal är föremålen hen bar upp, i ryggsäcken och på sig.
	Foremal []foremalvy `json:"foremal,omitempty"`
	// UppVid säger var hen gick upp, och UppX och UppY rutan, för kartan
	// (uppgangar.go).
	UppVid string `json:"uppVid,omitempty"`
	// Kvar är sant för den som blev kvar i djupet när natten tog slut
	// (natten.go).
	Kvar bool `json:"kvar,omitempty"`
	UppX int  `json:"uppX,omitempty"`
	UppY int  `json:"uppY,omitempty"`
}

// kronhandelse är det som står mitt emellan spalterna: mötet, en
// korsning eller där de var närmast varandra.
type kronhandelse struct {
	Takt int    `json:"takt"`
	Typ  string `json:"typ"` // mote, korsning eller narmast
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Tal  int    `json:"tal,omitempty"` // takter emellan för en korsning, rutor för närmast, guldet i en gåva
	// En gåva (gavor.go): platsen plus ett för den som gav, och föremålet.
	Fran int    `json:"fran,omitempty"`
	Sak  string `json:"sak,omitempty"`
	// Plats är landmärket mötet var vid, med sitt namn (platser.go).
	Plats string `json:"plats,omitempty"`
}

// kronika är krönikan som den byggdes när vandringen tog slut.
type kronika struct {
	Takter   int            `json:"takter"`
	Vandrare []kronvandrare `json:"vandrare"`
	Mitt     []kronhandelse `json:"mitt"`
	Tecken   []teckenvy     `json:"tecken,omitempty"` // tecknen båda ristade
}

// laggVag lägger rutan vandraren gick till på vägen, med takten.
func (v *vandrare) laggVag(takt int) {
	v.Vag = append(v.Vag, [3]int{v.X, v.Y, takt})
}

// byggKronika bygger krönikan när vandringen är slut, en gång.
func (l *lobby) byggKronika(k *grund.Kvall) {
	w := l.vand
	if w == nil || w.Kronika != nil {
		return
	}
	takt := k.Takt()
	c := &kronika{Takter: takt}
	for _, t := range w.Tecken {
		c.Tecken = append(c.Tecken, teckenvy{t.X, t.Y, t.Hall, t.Typ, t.Nr, t.DX, t.DY})
	}
	nr := make([]int, 0, len(w.V))
	for n := range w.vandrare() {
		nr = append(nr, n)
	}
	sort.Ints(nr)
	for _, n := range nr {
		v := w.V[n]
		kv := kronvandrare{Nr: n, Klass: l.data.klass(v.Klass).Namn, Ingang: v.Ingang, Uppe: v.Uppe, Dod: v.Dod, Kvar: v.Kvar, Guld: v.Guld, LangstBort: v.LangstBort, Takter: takt}
		if p := k.Plats(n); p != nil {
			kv.Namn = p.Namn
			if p.AI && v.Personlighet != "" {
				kv.Personlighet = v.pers(l.data).Namn
			}
		}
		for _, s := range v.Vag {
			kv.Vag = append(kv.Vag, [2]int{s[0], s[1]})
		}
		kv.Hojd = l.hojdpunkter(v)
		switch {
		case v.Dod:
			kv.Takter = v.DogTakt
			kv.Orsak = l.data.orsak(v.DogAv)
		case v.Uppe:
			kv.Takter = v.UppeTakt
			kv.Foremal = l.data.foremalvyer(slices.Concat(v.Pa, v.Ryggsack))
			kv.UppVid, kv.UppX, kv.UppY = l.uppVid(v), v.X, v.Y
		}
		c.Vandrare = append(c.Vandrare, kv)
	}
	if len(nr) == 2 {
		a, b := w.V[nr[0]], w.V[nr[1]]
		if w.Motet > 0 {
			x, y := a.platsVid(w.Motet)
			h := kronhandelse{Takt: w.Motet, Typ: "mote", X: x, Y: y}
			if p := w.djup.platsVid(x, y); p != nil {
				h.Plats = l.data.platsNamn(p.ID)
			}
			c.Mitt = append(c.Mitt, h)
		} else if h, ok := narmast(a, b, l.data.Kronikan.NaraRutor); ok {
			c.Mitt = append(c.Mitt, h)
		}
		if h, ok := vagarnasKorsning(a, b); ok {
			c.Mitt = append(c.Mitt, h)
		}
		for _, g := range w.Gavor {
			h := kronhandelse{Takt: g.Takt, Typ: "gava", X: g.X, Y: g.Y, Tal: g.Guld, Fran: g.Fran + 1}
			if t := l.data.foremalstyp(g.Typ); t != nil {
				h.Sak = t.Namn
			}
			c.Mitt = append(c.Mitt, h)
		}
		// Skålen, medaljongen, de delade händelserna och väckelsen.
		c.Mitt = append(c.Mitt, w.Mitt...)
		// Gick de upp tillsammans vid ljusschaktet (natten.go).
		if n := w.Natt; n != nil && n.Tillsammans > 0 && n.Schakt != nil {
			c.Mitt = append(c.Mitt, kronhandelse{Takt: n.Tillsammans, Typ: "tillsammans", X: n.Schakt[0], Y: n.Schakt[1]})
		}
		sort.SliceStable(c.Mitt, func(i, j int) bool { return c.Mitt[i].Takt < c.Mitt[j].Takt })
	}
	w.Kronika = c
}

// hojdpunkter väljer vandrarens höjdpunkter: alltid korten av sorterna i
// alltid, aldrig de i utan, annars de viktigaste efter ordningen, högst
// hojdpunkter_max, i den ordning de hände.
func (l *lobby) hojdpunkter(v *vandrare) []hojd {
	c := l.data.Kronikan
	vikt := func(h hojd) int {
		if slices.Contains(c.Alltid, h.Kort.Slag) {
			return -1
		}
		if i := slices.Index(l.data.Spelkort.Ordning, h.Kort.Slag); i >= 0 {
			return i
		}
		return len(l.data.Spelkort.Ordning)
	}
	var alla []hojd
	for _, h := range v.Hojd {
		if !slices.Contains(c.Utan, h.Kort.Slag) {
			alla = append(alla, h)
		}
	}
	sort.SliceStable(alla, func(i, j int) bool { return vikt(alla[i]) < vikt(alla[j]) })
	if len(alla) > c.HojdMax {
		alla = alla[:c.HojdMax]
	}
	sort.SliceStable(alla, func(i, j int) bool { return alla[i].Takt < alla[j].Takt })
	return alla
}

// orsak ger namnet på det som dödade vandraren.
func (d *Data) orsak(dogAv string) string {
	typ, id := "", ""
	if len(dogAv) > 2 {
		typ, id = dogAv[:1], dogAv[2:]
	}
	if t := d.varelsetyp(id); typ == "v" && t != nil {
		return t.Namn
	}
	if f := d.fallatyp(id); typ == "f" && f != nil {
		return f.Namn
	}
	return ""
}

// uppVid säger var vandraren gick upp: för sin egen trappa, den andras,
// eller en väg upp i djupet, med temat.
func (l *lobby) uppVid(v *vandrare) string {
	dj := l.vand.djup
	sort := dj.uppgangVid(v.X, v.Y)
	switch {
	case [2]int{v.X, v.Y} == v.Ingang:
		return l.data.Text("kronika_upp_egen")
	case sort == uppgangIngang:
		return l.data.Text("kronika_upp_andras")
	case sort == uppgangSchakt:
		return l.data.Text("kronika_upp_schaktet")
	case sort != "":
		tema := dj.Chunk(golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)).Tema
		key := "kronika_upp_" + sort
		return l.data.Text(key, "tema", l.data.temaNamn(tema))
	}
	return ""
}

// platsVid ger var vandraren stod vid takten.
func (v *vandrare) platsVid(takt int) (int, int) {
	x, y := v.Ingang[0], v.Ingang[1]
	for _, s := range v.Vag {
		if s[2] > takt {
			break
		}
		x, y = s[0], s[1]
	}
	return x, y
}

// narmast ger takten och platsen där två som aldrig möttes var närmast
// varandra, om det var inom nara rutor. Det räknas bara så länge båda var
// nere: den som har dött eller gått upp står inte kvar där hen var.
func narmast(a, b *vandrare, nara int) (kronhandelse, bool) {
	nere := func(v *vandrare) int {
		switch {
		case v.Dod:
			return v.DogTakt
		case v.Uppe:
			return v.UppeTakt
		case len(v.Vag) > 0:
			return v.Vag[len(v.Vag)-1][2]
		}
		return 0
	}
	slutet := min(nere(a), nere(b))
	bast, bastA := kronhandelse{}, 1<<30
	for t := 0; t <= slutet; t += 5 {
		ax, ay := a.platsVid(t)
		bx, by := b.platsVid(t)
		if d := avstand([2]int{ax, ay}, [2]int{bx, by}); d < bastA {
			bastA = d
			bast = kronhandelse{Takt: t, Typ: "narmast", X: (ax + bx) / 2, Y: (ay + by) / 2, Tal: d}
		}
	}
	return bast, bastA <= nara
}

// vagarnasKorsning ger rutan båda har gått på med den kortaste tiden emellan.
func vagarnasKorsning(a, b *vandrare) (kronhandelse, bool) {
	ta := map[[2]int][]int{}
	for _, s := range a.Vag {
		p := [2]int{s[0], s[1]}
		ta[p] = append(ta[p], s[2])
	}
	bast, hittad := kronhandelse{Typ: "korsning", Tal: 1 << 30}, false
	for _, s := range b.Vag {
		for _, t := range ta[[2]int{s[0], s[1]}] {
			if g := abs(t - s[2]); g < bast.Tal {
				bast = kronhandelse{Takt: max(t, s[2]), Typ: "korsning", X: s[0], Y: s[1], Tal: g}
				hittad = true
			}
		}
	}
	return bast, hittad
}

// kronikaChunkar ger chunkarna någon av vandrarna har utforskat, med det
// båda har sett, till krönikans karta.
func (l *lobby) kronikaChunkar() []chunkvy {
	w := l.vand
	n := w.djup.n
	sett := map[string]bool{}
	var ut []chunkvy
	var nycklar []string
	for _, v := range w.vandrare() {
		for k := range v.Sett {
			if !sett[k] {
				sett[k] = true
				nycklar = append(nycklar, k)
			}
		}
	}
	sort.Strings(nycklar)
	for _, k := range nycklar {
		cx, cy, ok := tolkaChunkNyckel(k)
		if !ok {
			continue
		}
		var tom vandrare
		c := l.chunkvy(&tom, cx, cy)
		c.Sett = bitar(n*n, func(i int) bool {
			for _, v := range w.vandrare() {
				if b := v.Sett[k]; b != nil && b[i/64]&(1<<(i%64)) != 0 {
					return true
				}
			}
			return false
		})
		c.Avritat = ""
		ut = append(ut, c)
	}
	return ut
}

// tidText ger en tid i takter som sekunder eller minuter.
func (d *Data) tidText(takter int) string {
	s := takter / d.Takt.TakterISekunden
	if s < 60 {
		return d.Text("kronika_sek", "n", strconv.Itoa(s))
	}
	return d.Text("kronika_min", "n", strconv.Itoa(s/60))
}

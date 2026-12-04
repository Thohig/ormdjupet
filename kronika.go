package main

// Krönikan (docs/slutet.md, docs/ensam.md): när vandringen är slut
// berättar den vägen, höjdpunkterna med sina spelkort och hur det
// slutade. Vägen och
// spelkorten sparas medan vandringen pågår, och krönikan byggs en gång när
// den är slut och sparas som den är.

import (
	"math"
	"slices"
	"sort"
	"strconv"

	"djupet/grund"
)

// Kronikdata är krönikans siffror ur data/kronikan.json.
type Kronikdata struct {
	HojdMax int      `json:"hojdpunkter_max"`
	Alltid  []string `json:"alltid"`
	Utan    []string `json:"utan"`
	// Talet för en vandring som kom upp (docs/botten.md, steg 6): guldet
	// gånger 1 + per_niva för varje nivå under den första, och gånger
	// hjarta med hjärtstenen.
	Talet struct {
		PerNiva float64 `json:"per_niva"`
		Hjarta  float64 `json:"hjarta"`
	} `json:"talet"`
}

func (d *Data) kontrolleraKronikan(k *grund.Kontroll) {
	const fil = "kronikan.json"
	c := d.Kronikan
	if c.HojdMax < 1 || c.HojdMax > 30 {
		k.Fel(fil, "hojdpunkter_max ska vara 1–30")
	}
	if c.Talet.PerNiva < 0 || c.Talet.PerNiva > 10 || c.Talet.Hjarta < 1 || c.Talet.Hjarta > 10 {
		k.Fel(fil, "talet: per_niva ska vara 0–10 och hjarta 1–10")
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
	Nr     int      `json:"nr"`
	Namn   string   `json:"namn"`
	Klass  string   `json:"klass"`
	Ingang [2]int   `json:"ingang"`
	Vag    [][2]int `json:"vag"`
	Hojd   []hojd   `json:"hojd"`
	Uppe   bool     `json:"uppe,omitempty"`
	Dod    bool     `json:"dod,omitempty"`
	Orsak  string   `json:"orsak,omitempty"` // vad som dödade henom
	Guld   int      `json:"guld"`
	// Djupast är den djupaste nivån, 1 överst, och Niva nivån vägen och
	// kartan visar: den hen var på sist (nivaer.go).
	Djupast int `json:"djupast"`
	Niva    int `json:"niva"`
	// Sedd är hur många procent av den djupaste nivån hen såg, när den
	// har en ram (docs/storleken.md).
	Sedd int `json:"sedd,omitempty"`
	// Borjan är nivån vandringen började på med -niva, 1 överst, och 0
	// för en vandring från toppen (docs/djupet-och-tyngden.md, steg 3).
	Borjan int `json:"borjan,omitempty"`
	// Gavs är sant när hen fick föremål från början med -ge.
	Gavs       bool `json:"gavs,omitempty"`
	LangstBort int  `json:"langstBort"`
	Takter     int  `json:"takter"` // hur länge hen var nere
	// Foremal är föremålen hen bar upp, i ryggsäcken och på sig.
	Foremal []foremalvy `json:"foremal,omitempty"`
	// UppVid säger var hen gick upp, och UppX och UppY rutan, för kartan
	// (uppgangar.go).
	UppVid string `json:"uppVid,omitempty"`
	// Kvar är sant för den som blev kvar i djupet när natten tog slut
	// (natten.go).
	Kvar bool `json:"kvar,omitempty"`
	// Lamnade är sant för den som lämnade vandringen i pausmenyn
	// (docs/ljudet.md).
	Lamnade bool `json:"lamnade,omitempty"`
	// Hjarta är sant för den som bar upp det som låg längst ner
	// (docs/botten.md, steg 4).
	Hjarta bool `json:"hjarta,omitempty"`
	// Vackte är sant när djupet vaknade under vandringen, och Botten när
	// vandraren stod på den nedersta nivån (docs/hjartstenen.md, steg 3).
	Vackte bool `json:"vackte,omitempty"`
	Botten bool `json:"botten,omitempty"`
	// Tal är vandringens tal, för den som kom upp (talet).
	Tal  int `json:"tal,omitempty"`
	UppX int `json:"uppX,omitempty"`
	UppY int `json:"uppY,omitempty"`
}

// kronika är krönikan som den byggdes när vandringen tog slut.
type kronika struct {
	Takter int `json:"takter"`
	// Fro är vandringens frö, för länken som delar den (docs/botten.md,
	// steg 6).
	Fro      uint64         `json:"fro"`
	Vandrare []kronvandrare `json:"vandrare"`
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
	c := &kronika{Takter: takt, Fro: k.Fro.Nu}
	nr := make([]int, 0, len(w.V))
	for n := range w.vandrare() {
		nr = append(nr, n)
	}
	sort.Ints(nr)
	for _, n := range nr {
		v := w.V[n]
		kv := kronvandrare{Nr: n, Klass: l.data.klass(v.Klass).Namn, Ingang: v.Ingang, Uppe: v.Uppe, Dod: v.Dod, Kvar: v.Kvar, Lamnade: v.Lamnade, Guld: v.Guld, LangstBort: v.LangstBort, Takter: takt}
		if p := k.Plats(n); p != nil {
			kv.Namn = p.Namn
		}
		// Vägen på den nivå vandraren var på sist, som kartan visar.
		niva := w.djup.nivaFor(v.Y)
		kv.Djupast, kv.Niva = v.Djupast+1, niva+1
		if a, ok := w.djup.andelSedd(v, v.Djupast); ok {
			kv.Sedd = max(1, int(math.Round(100*a)))
		}
		if v.Borjan > 0 {
			kv.Borjan = v.Borjan + 1
		}
		kv.Gavs = v.Gavs
		for _, s := range v.Vag {
			if w.djup.nivaFor(s[1]) == niva {
				kv.Vag = append(kv.Vag, [2]int{s[0], s[1]})
			}
		}
		// På en nivå längre ner börjar kartan vid trappan man kom ner för,
		// inte vid ingången överst.
		if w.djup.nivaFor(v.Ingang[1]) != niva && len(kv.Vag) > 0 {
			kv.Ingang = kv.Vag[0]
		}
		kv.Hojd = l.hojdpunkter(v)
		kv.Vackte = w.Vaknat
		kv.Botten = w.djup.begransad() && v.Djupast+1 >= l.data.Djupet.Nivaer.Max
		switch {
		case v.Dod:
			kv.Takter = v.DogTakt
			kv.Orsak = l.data.orsak(v.DogAv)
		case v.Uppe:
			kv.Takter = v.UppeTakt
			kv.Foremal = l.data.foremalvyer(slices.Concat(v.Pa, v.Ryggsack))
			if b := l.data.Platser.botten(); b != nil && b.KistForemal != "" {
				kv.Hjarta = slices.ContainsFunc(slices.Concat(v.Pa, v.Ryggsack), func(f foremal) bool { return f.Typ == b.KistForemal })
			}
			kv.UppVid, kv.UppX, kv.UppY = l.uppVid(v), v.X, v.Y
			kv.Tal = l.data.Kronikan.tal(kv.Guld, kv.Djupast, kv.Hjarta)
		}
		c.Vandrare = append(c.Vandrare, kv)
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

// kronikaChunkar ger chunkarna någon av vandrarna har utforskat, med det
// båda har sett, till krönikans karta.
func (l *lobby) kronikaChunkar() []chunkvy {
	w := l.vand
	n := w.djup.n
	sett := map[string]bool{}
	var ut []chunkvy
	var nycklar []string
	// Bara nivån vandrarna var på sist (nivaer.go).
	nivaer := map[int]bool{}
	for _, v := range w.vandrare() {
		nivaer[w.djup.nivaFor(v.Y)] = true
	}
	for _, v := range w.vandrare() {
		for k := range v.Sett {
			if _, cy, ok := tolkaChunkNyckel(k); !ok || !nivaer[w.djup.niva(cy)] {
				continue
			}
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

// tal ger vandringens tal: guldet gånger 1 + per_niva för varje nivå under
// den första, och gånger hjarta med hjärtstenen (docs/botten.md, steg 6).
func (c *Kronikdata) tal(guld, djupast int, hjarta bool) int {
	f := 1 + c.Talet.PerNiva*float64(max(0, djupast-1))
	if hjarta {
		f *= c.Talet.Hjarta
	}
	return int(math.Round(float64(guld) * f))
}

package main

// Temana (docs/miljoerna.md): djupets karaktär i ett område, som
// kryptorna eller gruvan. Djupet delas i trakter om några chunks; varje
// trakt lottar en mittpunkt och ett tema med vikterna för avståndet, och
// en chunk får temat från den närmaste mittpunkten. Gränserna blir ojämna
// fläckar och beror bara på fröet och chunkens läge. Temat avgör hur
// chunkarna byggs (sorten, rummens storlek och former), dekoren och hur
// ofta varelserna lottas. Hur temana ser ut står i data/kartan.json.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"djupet/grund"
)

// Temadata är ett tema ur data/djupet.json.
type Temadata struct {
	ID string `json:"id"`
	// Vikter är hur ofta temat lottas, från så många chunks från närmaste
	// ingång.
	Vikter []Temavikt `json:"vikter"`
	// Chunks är hur ofta salar och grottor lottas inom temat.
	Chunks struct {
		Salar   float64 `json:"salar"`
		Grottor float64 `json:"grottor"`
	} `json:"chunks"`
	// Salar och Grottor är de siffror som skiljer sig från djupets egna;
	// resten tas därifrån.
	Salar   json.RawMessage `json:"salar,omitempty"`
	Grottor json.RawMessage `json:"grottor,omitempty"`
	// Former är rumsformerna och hur ofta de lottas.
	Former map[string]float64 `json:"former"`
	// Dekor är hur många saker per chunk och hur ofta varje typ lottas.
	Dekor struct {
		Antal [2]int             `json:"antal"`
		Typer map[string]float64 `json:"typer"`
	} `json:"dekor"`
	// Varelser är en faktor på varelsetypernas vikter; saknas en typ är
	// faktorn 1.
	Varelser map[string]float64 `json:"varelser,omitempty"`
	// Terrang är det som ändrar hur man rör sig (terrang.go).
	Terrang Terrangdata `json:"terrang"`
	// Varianter är temats varianter (docs/rummen.md): varje chunk i ett
	// tema med varianter lottar en.
	Varianter []Variantdata `json:"varianter,omitempty"`
}

// Variantdata är en variant av ett tema: hur ofta den lottas, en faktor på
// chansen för en väg upp (uppgangar.go), och det den ändrar, med samma
// fält som temat. Det den ändrar läggs ovanpå temats: ett tal eller en
// lista byts, och en vikt i en tabell (som dekorens typer) läggs till eller
// byts, medan de andra står kvar.
type Variantdata struct {
	ID      string          `json:"id"`
	Vikt    float64         `json:"vikt"`
	Uppgang float64         `json:"uppgang,omitempty"`
	Andrar  json.RawMessage `json:"andrar"`
	// Frater är hur många gånger fortare facklan brinner i grunt vatten i
	// varianten, 0 för som vanligt (magen i det levande, docs/punkterna.md).
	Frater float64 `json:"frater,omitempty"`
}

// Temavikt är hur ofta ett tema lottas från Fran chunks från ingången.
type Temavikt struct {
	Fran int     `json:"fran"`
	Vikt float64 `json:"vikt"`
}

// Dekortyp är en sorts dekor: låg ligger på golvet intill en mur, hög står
// mot en mur som vetter mot kameran. En hög som Lyser har ett sken med den
// radien i rutor (sikt.go, docs/miljoerna-b.md).
type Dekortyp struct {
	Hog   bool `json:"hog"`
	Lyser int  `json:"lyser,omitempty"`
}

// rumsformer är formerna ett rum kan ha.
var rumsformer = []string{"rektangel", "rund", "kors", "pelare", "nischer", "orter"}

// tema är ett tema som djupet bygger med: datan och siffrorna för salar och
// grottor med temats egna ovanpå djupets.
type tema struct {
	*Temadata
	salar   Salardata
	grottor Grottdata
	// varianter är temats varianter, byggda på samma sätt, och för en
	// variant variant dess id, vikt och faktorn på vägarna upp.
	varianter   []tema
	variant     string
	variantVikt float64
	uppgang     float64
}

// byggTeman lägger temats siffror ovanpå djupets.
func byggTeman(d *Djupdata) ([]tema, error) {
	var ut []tema
	for i := range d.Teman {
		t := tema{Temadata: &d.Teman[i], salar: d.Salar, grottor: d.Grottor}
		if len(t.Temadata.Salar) > 0 {
			if err := json.Unmarshal(t.Temadata.Salar, &t.salar); err != nil {
				return nil, err
			}
		}
		if len(t.Temadata.Grottor) > 0 {
			if err := json.Unmarshal(t.Temadata.Grottor, &t.grottor); err != nil {
				return nil, err
			}
		}
		for _, v := range t.Varianter {
			vt, err := byggVariant(t, v)
			if err != nil {
				return nil, fmt.Errorf("varianten %s: %w", v.ID, err)
			}
			t.varianter = append(t.varianter, vt)
		}
		ut = append(ut, t)
	}
	return ut, nil
}

// byggVariant lägger variantens ändringar ovanpå temat t.
func byggVariant(t tema, v Variantdata) (tema, error) {
	rad, err := json.Marshal(t.Temadata)
	if err != nil {
		return tema{}, err
	}
	td := &Temadata{}
	if err := json.Unmarshal(rad, td); err != nil {
		return tema{}, err
	}
	td.Varianter = nil
	las := json.NewDecoder(bytes.NewReader(v.Andrar))
	las.DisallowUnknownFields()
	if err := las.Decode(td); err != nil {
		return tema{}, err
	}
	vt := tema{Temadata: td, salar: t.salar, grottor: t.grottor, variant: v.ID, variantVikt: v.Vikt, uppgang: v.Uppgang}
	if vt.uppgang == 0 {
		vt.uppgang = 1
	}
	var del struct {
		Salar   json.RawMessage `json:"salar"`
		Grottor json.RawMessage `json:"grottor"`
	}
	if err := json.Unmarshal(v.Andrar, &del); err != nil {
		return tema{}, err
	}
	if len(del.Salar) > 0 {
		if err := json.Unmarshal(del.Salar, &vt.salar); err != nil {
			return tema{}, err
		}
	}
	if len(del.Grottor) > 0 {
		if err := json.Unmarshal(del.Grottor, &vt.grottor); err != nil {
			return tema{}, err
		}
	}
	return vt, nil
}

// variantFor ger varianten chunken (cx, cy) lottar av temat t, eller t
// självt när temat inte har några.
func (dj *Djup) variantFor(t *tema, cx, cy int) *tema {
	if len(t.varianter) == 0 {
		return t
	}
	summa := 0.0
	for _, v := range t.varianter {
		summa += v.variantVikt
	}
	x := dj.slump(delVariant, int64(cx), int64(cy)).Float64() * summa
	for i := range t.varianter {
		x -= t.varianter[i].variantVikt
		if x < 0 {
			return &t.varianter[i]
		}
	}
	return &t.varianter[len(t.varianter)-1]
}

// vikt är temats vikt på avståndet a.
func (t *Temadata) vikt(a int) float64 {
	v := 0.0
	for _, w := range t.Vikter {
		if a >= w.Fran {
			v = w.Vikt
		}
	}
	return v
}

// trakt är en trakts mittpunkt i chunks och temat den lottade.
type trakt struct {
	x, y float64
	tema int
}

// traktFor ger trakten (tx, ty).
func (dj *Djup) traktFor(tx, ty int) trakt {
	k := [2]int{tx, ty}
	if t, ok := dj.trakter[k]; ok {
		return t
	}
	s := dj.d.Trakt
	r := dj.slump(delTema, int64(tx), int64(ty))
	x := float64(tx*s) + r.Float64()*float64(s)
	y := float64(ty*s) + r.Float64()*float64(s)
	a := dj.Avstand(int(math.Floor(x)), int(math.Floor(y)))
	// En nivå kan ha egna vikter för temana (docs/botten.md, steg 3).
	nivan := dj.d.Nivaer.nivansTeman(dj.niva(int(math.Floor(y))))
	vikt := func(t *tema) float64 {
		if nivan != nil {
			return nivan[t.ID]
		}
		return t.vikt(a)
	}
	summa := 0.0
	for i := range dj.teman {
		summa += vikt(&dj.teman[i])
	}
	v := r.Float64() * summa
	val := 0
	for i := range dj.teman {
		v -= vikt(&dj.teman[i])
		if v < 0 {
			val = i
			break
		}
	}
	t := trakt{x, y, val}
	dj.trakter[k] = t
	return t
}

// temaFor ger temat för chunken (cx, cy): det från den närmaste trakternas
// mittpunkter. Ingångarna har alltid det första; trapporna mellan
// nivåerna har temat runt sig (nivaer.go).
func (dj *Djup) temaFor(cx, cy int) *tema {
	if dj.arHuvudingang(cx, cy) {
		return &dj.teman[0]
	}
	s := dj.d.Trakt
	tx, ty := golvdiv(cx, s), golvdiv(cy, s)
	mx, my := float64(cx)+0.5, float64(cy)+0.5
	bast, bastAvst := 0, math.Inf(1)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			t := dj.traktFor(tx+dx, ty+dy)
			if a := (t.x-mx)*(t.x-mx) + (t.y-my)*(t.y-my); a < bastAvst {
				bast, bastAvst = t.tema, a
			}
		}
	}
	return &dj.teman[bast]
}

// lottaNamn lottar en nyckel i vikter, i nycklarnas ordning, eller "" när
// alla vikter är 0.
func lottaNamn(r *rand.Rand, vikter map[string]float64) string {
	namn := make([]string, 0, len(vikter))
	summa := 0.0
	for n, v := range vikter {
		if v > 0 {
			namn = append(namn, n)
			summa += v
		}
	}
	if summa <= 0 {
		return ""
	}
	slices.Sort(namn)
	x := r.Float64() * summa
	for _, n := range namn {
		x -= vikter[n]
		if x < 0 {
			return n
		}
	}
	return namn[len(namn)-1]
}

// --- Rumsformerna -----------------------------------------------------

// rum är ett rum i en sal: rutan det ligger i och formen.
type rum struct {
	x, y, w, h int
	form       string
}

// lottaRum lottar formen och storleken för ett rum. En form som inte får
// plats blir en rektangel.
func lottaRum(r *rand.Rand, s Salardata, former map[string]float64) (form string, w, h int) {
	form = lottaNamn(r, former)
	w, h = mellan(r, s.Bredd), mellan(r, s.Hojd)
	switch form {
	case "orter":
		// Ett smalt rum, långt åt det ena eller andra hållet.
		smal, lang := 2+r.IntN(2), max(w, h, 9)+r.IntN(4)
		if r.IntN(2) == 0 {
			w, h = lang, smal
		} else {
			w, h = smal, lang
		}
	case "kors", "pelare":
		if w < 7 || h < 7 {
			form = "rektangel"
		}
	case "":
		form = "rektangel"
	}
	return form, w, h
}

// gravRum gräver rummets form. Mitten är alltid golv, så att korridorerna
// når fram.
func (b *bygget) gravRum(o rum) {
	switch o.form {
	case "rund":
		mx, my := float64(o.x)+float64(o.w)/2, float64(o.y)+float64(o.h)/2
		rx, ry := float64(o.w)/2, float64(o.h)/2
		for y := o.y; y < o.y+o.h; y++ {
			for x := o.x; x < o.x+o.w; x++ {
				dx, dy := (float64(x)+0.5-mx)/rx, (float64(y)+0.5-my)/ry
				if dx*dx+dy*dy <= 1.1 {
					b.grav(x, y, x, y)
				}
			}
		}
	case "kors":
		bw, bh := max(3, o.w/3), max(3, o.h/3)
		b.grav(o.x, o.y+(o.h-bh)/2, o.x+o.w-1, o.y+(o.h-bh)/2+bh-1)
		b.grav(o.x+(o.w-bw)/2, o.y, o.x+(o.w-bw)/2+bw-1, o.y+o.h-1)
	default:
		b.grav(o.x, o.y, o.x+o.w-1, o.y+o.h-1)
	}
	b.grav(o.x+o.w/2, o.y+o.h/2, o.x+o.w/2, o.y+o.h/2)
}

// efterRum lägger det som kommer efter korridorerna: pelarna, som aldrig
// står nära varandra eller vid muren så att rummet hänger ihop, och
// nischerna i murarna.
func (b *bygget) efterRum(o rum) {
	switch o.form {
	case "pelare":
		// Var tredje ruta, mitt i rummet, men aldrig vid muren.
		borjan := func(sida int) int { return 1 + ((sida-3)-((sida-3)/3)*3)/2 }
		for y := o.y + borjan(o.h); y < o.y+o.h-1; y += 3 {
			for x := o.x + borjan(o.w); x < o.x+o.w-1; x += 3 {
				if b.at(x, y) == rutaGolv {
					b.satt(x, y, rutaVagg)
				}
			}
		}
	case "nischer":
		var platser [][2]int // nischen och rutan bakom den
		for x := o.x + 1; x < o.x+o.w-1; x++ {
			platser = append(platser, [2]int{x, o.y - 1}, [2]int{x, o.y + o.h})
		}
		for y := o.y + 1; y < o.y+o.h-1; y++ {
			platser = append(platser, [2]int{o.x - 1, y}, [2]int{o.x + o.w, y})
		}
		antal := 2 + b.r.IntN(3)
		for range antal * 6 {
			if antal == 0 || len(platser) == 0 {
				break
			}
			i := b.r.IntN(len(platser))
			p := platser[i]
			platser = slices.Delete(platser, i, i+1)
			x, y := p[0], p[1]
			if !b.inne(x, y) || b.at(x, y) != rutaVagg {
				continue
			}
			// En nisch har mur på båda sidor och bakom.
			vagg := 0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if q := [2]int{x + d[0], y + d[1]}; !b.inne(q[0], q[1]) || b.at(q[0], q[1]) == rutaVagg {
					vagg++
				}
			}
			if vagg == 3 {
				b.satt(x, y, rutaGolv)
				antal--
			}
		}
	}
}

// --- Dekoren ----------------------------------------------------------

// ChunkDekor är en sak som bara syns: läget i chunken, om den är hög och
// hållet den då vetter åt (facklaSoder eller facklaOster), hur en låg är
// vriden (0–3) och typen.
type ChunkDekor struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Hog  bool   `json:"hog,omitempty"`
	Hall int    `json:"h,omitempty"`
	Vrid int    `json:"v,omitempty"`
	Typ  string `json:"t"`
	// Lyser är skenets radie i rutor för en lysande sak, 0 för en som inte
	// lyser (sikt.go).
	Lyser int `json:"l,omitempty"`
}

// lottaDekor lägger ut temats dekor i chunken. Låg dekor ligger på golvet
// intill en mur, hög står i en mur som vetter mot kameran med golv framför
// sig. Ingen ligger på en kista, en fälla, en lös fackla, en väggfackla,
// en trappa eller en port.
func (dj *Djup) lottaDekor(b *bygget, t *tema, losa [][2]int, fallor []ChunkFalla) []ChunkDekor {
	n := b.n
	upptagen := map[[2]int]bool{}
	for _, k := range b.kistor {
		upptagen[[2]int{k[0], k[1]}] = true
	}
	for _, l := range losa {
		upptagen[l] = true
	}
	for _, f := range fallor {
		upptagen[[2]int{f.X, f.Y}] = true
	}
	for _, f := range b.facklor {
		upptagen[[2]int{f[0], f[1]}] = true
	}
	// Rollernas inredning först, och temats dekor inte i deras rum
	// (rummen.go).
	ut := dj.inredning(b, upptagen)
	var laga, hoga [][3]int
	for y := 2; y < n-2; y++ {
		for x := 2; x < n-2; x++ {
			p := [2]int{x, y}
			if b.skyddad(x, y) || b.rollRuta(x, y) {
				continue // en plats har sin egen dekor (platser.go), och ett rum med en roll sin inredning
			}
			switch b.at(x, y) {
			case rutaGolv:
				if upptagen[p] {
					continue
				}
				mur := false
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					if b.at(x+d[0], y+d[1]) == rutaVagg {
						mur = true
					}
				}
				if mur {
					laga = append(laga, [3]int{x, y, 0})
				}
			case rutaVagg:
				if upptagen[p] {
					continue
				}
				if b.at(x, y+1) == rutaGolv && !upptagen[[2]int{x, y + 1}] && !b.skyddad(x, y+1) {
					hoga = append(hoga, [3]int{x, y, facklaSoder})
				} else if b.at(x+1, y) == rutaGolv && !upptagen[[2]int{x + 1, y}] && !b.skyddad(x+1, y) {
					hoga = append(hoga, [3]int{x, y, facklaOster})
				}
			}
		}
	}
	antal := mellan(b.r, t.Dekor.Antal)
	for range antal {
		typ := lottaNamn(b.r, t.Dekor.Typer)
		if typ == "" {
			break
		}
		hog := dj.d.Dekortyper[typ].Hog
		lista := &laga
		if hog {
			lista = &hoga
		}
		if len(*lista) == 0 {
			continue
		}
		i := b.r.IntN(len(*lista))
		p := (*lista)[i]
		*lista = slices.Delete(*lista, i, i+1)
		ut = append(ut, ChunkDekor{X: p[0], Y: p[1], Hog: hog, Hall: p[2], Vrid: b.r.IntN(4), Typ: typ, Lyser: dj.d.Dekortyper[typ].Lyser})
	}
	return ut
}

// --- Kontrollen -------------------------------------------------------

// kontrolleraTeman letar efter fel i temana och dekortyperna.
func (d *Djupdata) kontrolleraTeman(k *grund.Kontroll, par func(string, [2]int, int, int)) {
	const fil = "djupet.json"
	if d.Trakt < 1 || d.Trakt > 10 {
		k.Fel(fil, "trakt ska vara 1–10 (%d)", d.Trakt)
	}
	if len(d.Teman) == 0 {
		k.Fel(fil, "teman saknas")
		return
	}
	teman, err := byggTeman(d)
	if err != nil {
		k.Fel(fil, "teman: %v", err)
		return
	}
	if teman[0].Chunks.Salar <= 0 {
		k.Fel(fil, "det första temat (%s) har ingångarna och behöver salar", teman[0].ID)
	}
	sett := map[string]bool{}
	for _, t := range teman {
		namn := "teman." + t.ID
		if t.ID == "" || sett[t.ID] {
			k.Fel(fil, "teman: varje tema behöver ett eget id (%q)", t.ID)
		}
		sett[t.ID] = true
		for i, v := range t.Vikter {
			if v.Vikt < 0 || i > 0 && v.Fran <= t.Vikter[i-1].Fran {
				k.Fel(fil, "%s: vikterna ska ha fran i ordning och vikt 0 eller mer", namn)
			}
		}
		if t.Chunks.Salar < 0 || t.Chunks.Grottor < 0 || t.Chunks.Salar+t.Chunks.Grottor <= 0 {
			k.Fel(fil, "%s.chunks: salar och grottor ska vara 0 eller mer, och inte båda 0", namn)
		}
		kontrolleraSalar(k, namn+".salar", t.salar, d.Chunk, par)
		kontrolleraGrottor(k, namn+".grottor", t.grottor)
		summa := 0.0
		for f, v := range t.Former {
			if !slices.Contains(rumsformer, f) || v < 0 {
				k.Fel(fil, "%s.former: okänd form %q eller vikt under 0", namn, f)
			}
			summa += v
		}
		if t.Chunks.Salar > 0 && summa <= 0 {
			k.Fel(fil, "%s.former: ett tema med salar behöver minst en form", namn)
		}
		par(namn+".dekor.antal", t.Dekor.Antal, 0, 40)
		for typ, v := range t.Dekor.Typer {
			if _, ok := d.Dekortyper[typ]; !ok || v < 0 {
				k.Fel(fil, "%s.dekor: okänd typ %q eller vikt under 0", namn, typ)
			}
		}
		for typ, v := range t.Varelser {
			if v < 0 {
				k.Fel(fil, "%s.varelser.%s ska vara 0 eller mer", namn, typ)
			}
		}
		t.Terrang.kontrollera(k, namn, par)
		for _, v := range t.varianter {
			vn := namn + ".varianter." + v.variant
			if v.variant == "" || sett["variant:"+v.variant] || v.variantVikt <= 0 || v.uppgang < 0 || v.uppgang > 5 {
				k.Fel(fil, "%s: varje variant behöver ett eget id, en vikt över 0 och uppgang 0–5", vn)
			}
			sett["variant:"+v.variant] = true
			kontrolleraSalar(k, vn+".salar", v.salar, d.Chunk, par)
			kontrolleraGrottor(k, vn+".grottor", v.grottor)
			par(vn+".dekor.antal", v.Dekor.Antal, 0, 40)
			for typ, w := range v.Dekor.Typer {
				if _, ok := d.Dekortyper[typ]; !ok || w < 0 {
					k.Fel(fil, "%s.dekor: okänd typ %q eller vikt under 0", vn, typ)
				}
			}
			v.Terrang.kontrollera(k, vn, par)
		}
	}
	for a := range 30 {
		summa := 0.0
		for _, t := range teman {
			summa += t.vikt(a)
		}
		if summa <= 0 {
			k.Fel(fil, "teman: inget tema har en vikt över 0 på %d chunks från ingången", a)
			break
		}
	}
}

// kontrolleraMiljoerna letar efter teman och dekor som saknar något i de
// andra filerna: utseendet i kartan.json, namnet i spelarsidan.json och
// varelserna i varelser.json.
func (d *Data) kontrolleraMiljoerna(k *grund.Kontroll) {
	for _, t := range d.Djupet.Teman {
		if _, ok := d.Kartan.Farger.Teman[t.ID]; !ok {
			k.Fel("kartan.json", "farger.teman saknar temat %s", t.ID)
		}
		if d.Spelarsidan["tema_"+t.ID] == "" {
			k.Fel("spelarsidan.json", "tema_%s saknas", t.ID)
		}
		for _, v := range t.Varianter {
			if d.Spelarsidan["variant_"+v.ID] == "" {
				k.Fel("spelarsidan.json", "variant_%s saknas", v.ID)
			}
		}
		for typ := range t.Varelser {
			if d.varelsetyp(typ) == nil {
				k.Fel("djupet.json", "teman.%s.varelser: okänd varelse %q", t.ID, typ)
			}
		}
	}
	for id := range d.Kartan.Farger.Teman {
		if !slices.ContainsFunc(d.Djupet.Teman, func(t Temadata) bool { return t.ID == id }) {
			k.Fel("kartan.json", "farger.teman.%s finns inte i djupet.json", id)
		}
	}
	for typ, dt := range d.Djupet.Dekortyper {
		if len(d.Kartan.Farger.Dekor[typ]) == 0 {
			k.Fel("kartan.json", "farger.dekor saknar %s", typ)
		}
		if dt.Lyser < 0 || dt.Lyser > 6 || dt.Lyser > 0 && !dt.Hog {
			k.Fel("djupet.json", "dekortyper.%s: lyser ska vara 0–6, och bara för hög dekor", typ)
		}
		if dt.Lyser > 0 && d.Kartan.Farger.Sken[typ] == "" {
			k.Fel("kartan.json", "farger.sken saknar %s, som lyser", typ)
		}
	}
}

// loggaTeman säger till var och en, i loggen, första gången under
// vandringen hen kommer in i ett tema. Temat vid ingången räknas som känt
// utan en rad.
func (l *lobby) loggaTeman() {
	dj := l.vand.djup
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		c := dj.Chunk(golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n))
		t := c.Tema
		if !slices.Contains(v.Teman, t) {
			if len(v.Teman) > 0 {
				l.loggaTill(nr, loggrad{Tema: t})
			}
			v.Teman = append(v.Teman, t)
		}
		// Varianten säger loggen också, första gången (docs/rummen.md).
		if c.Variant != "" && !slices.Contains(v.Varianter, c.Variant) {
			v.Varianter = append(v.Varianter, c.Variant)
			l.loggaTill(nr, loggrad{Key: "logg_variant", Vars: []string{"variant", l.data.Spelarsidan["variant_"+c.Variant]}})
		}
	}
}

// temaNamn är temats namn i spelarsidan.json (tema_<id>), som
// kontrolleraMiljoerna ser till att det finns.
func (d *Data) temaNamn(id string) string { return d.Spelarsidan["tema_"+id] }

// frater låter facklan brinna fortare för den som står i grunt vatten i
// en variant med frater, som magen i det levande.
func (l *lobby) frater(v *vandrare) {
	dj := l.vand.djup
	if v.Fackla <= 0 || !dj.IVatten(v.X, v.Y) {
		return
	}
	c := dj.Chunk(golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n))
	if c.Variant == "" {
		return
	}
	for _, t := range l.data.Djupet.Teman {
		for _, vd := range t.Varianter {
			if vd.ID == c.Variant && vd.Frater > 1 {
				v.Brann += vd.Frater - 1
				for v.Brann >= 1 && v.Fackla > 1 {
					v.Fackla--
					v.Brann--
				}
				return
			}
		}
	}
}

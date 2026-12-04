package main

// Landmärkena (docs/miljoerna-c.md): färdigritade platser med namn, som
// den sjunkna brunnen eller det gamla lägret, som lottas in sällan. En
// plats ritas som rader av tecken i data/platser.json, vrids och speglas,
// och läggs mitt i en chunk när salarna eller grottorna är byggda. Resten
// av generatorn lägger inget eget innanför platsens ruta, och platsens
// öppningar binds ihop med chunken så att allt hänger ihop.

import (
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"

	"djupet/grund"
)

// Platsdata är platserna ur data/platser.json.
type Platsdata struct {
	Chans float64    `json:"chans"`
	Typer []Platstyp `json:"typer"`
}

// Platstyp är en plats: namnet, temana den kan ligga i, hur långt från
// ingångarna den tidigast kommer, hur ofta den lottas, ritningen och
// dekoren (bokstäverna i ritningen).
type Platstyp struct {
	ID      string            `json:"id"`
	Namn    string            `json:"namn"`
	Teman   []string          `json:"teman"`
	Fran    int               `json:"fran"`
	Vikt    float64           `json:"vikt"`
	Ritning []string          `json:"ritning"`
	Dekor   map[string]string `json:"dekor"`
	// Botten är platsen längst ner, mitt i den nedersta nivån (en i varje
	// kvarter när nivåerna är utan slut), som aldrig lottas (docs/botten.md, steg 4). KistForemal och
	// KistGuld är det som ligger i dess kista.
	Botten      bool   `json:"botten,omitempty"`
	KistForemal string `json:"kist_foremal,omitempty"`
	KistGuld    int    `json:"kist_guld,omitempty"`
}

// bottenTyp ger platsen längst ner, eller nil, också utan platser.
func (d *Platsdata) bottenTyp() *Platstyp {
	if d == nil {
		return nil
	}
	return d.botten()
}

// botten ger platsen längst ner, eller nil.
func (d *Platsdata) botten() *Platstyp {
	for i := range d.Typer {
		if d.Typer[i].Botten {
			return &d.Typer[i]
		}
	}
	return nil
}

// ChunkPlats är platsen i en chunk och rutan den har.
type ChunkPlats struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	W  int    `json:"w"`
	H  int    `json:"h"`
}

// Ritningens tecken som inte är dekor.
const platsTecken = "#.~w_+klF"

// platsLott är en chunks lottning av en plats: typen, eller nil, och talet
// den lottades med, så att den av två grannar med lägst tal får platsen.
type platsLott struct {
	typ *Platstyp
	tal float64
}

// lottaPlats lottar om chunken (cx, cy) får en plats, utan att se på
// grannarna.
func (dj *Djup) lottaPlats(cx, cy int) platsLott {
	k := [2]int{cx, cy}
	if l, ok := dj.platsLotter[k]; ok {
		return l
	}
	l := dj.lottaPlatsSjalv(cx, cy)
	// Med en ram har varje nivå minst ett landmärke (docs/storleken.md).
	if l.typ == nil && dj.inom(cx, cy) {
		if t := dj.tvingadPlats(dj.niva(cy)); t != nil && t.chunk == k {
			l = platsLott{t.typ, -0.5}
		}
	}
	if dj.platsLotter == nil {
		dj.platsLotter = map[[2]int]platsLott{}
	}
	dj.platsLotter[k] = l
	return l
}

// lottaPlatsSjalv lottar chunkens plats bara efter dess egen slump.
func (dj *Djup) lottaPlatsSjalv(cx, cy int) platsLott {
	d := dj.platser
	if b := d.bottenTyp(); b != nil && dj.arBotten(cx, cy) {
		// Botten går före grannarnas platser.
		return platsLott{b, -1}
	}
	if d == nil || dj.arIngang(cx, cy) || !dj.inom(cx, cy) {
		return platsLott{}
	}
	r := dj.slump(delPlats, int64(cx), int64(cy))
	if tal := r.Float64(); tal < d.Chans {
		if t := dj.lottaPlatstyp(r, cx, cy, false); t != nil {
			return platsLott{t, tal}
		}
	}
	return platsLott{}
}

// lottaPlatstyp lottar en plats som passar chunkens tema och avstånd, och
// utan avståndet när utanFran är sant.
func (dj *Djup) lottaPlatstyp(r *rand.Rand, cx, cy int, utanFran bool) *Platstyp {
	d := dj.platser
	a, tema := dj.Avstand(cx, cy), dj.temaFor(cx, cy).ID
	var passar []*Platstyp
	summa := 0.0
	for i := range d.Typer {
		t := &d.Typer[i]
		if (utanFran || a >= t.Fran) && t.Vikt > 0 && !t.Botten && slices.Contains(t.Teman, tema) {
			passar = append(passar, t)
			summa += t.Vikt
		}
	}
	v := r.Float64() * summa
	for _, t := range passar {
		v -= t.Vikt
		if v < 0 {
			return t
		}
	}
	return nil
}

// tvingad är en plats som en nivå får för att den annars inte hade fått
// någon: chunken och typen.
type tvingad struct {
	chunk [2]int
	typ   *Platstyp
}

// tvingadPlats ger platsen nivån får när ingen chunk på den har fått en av
// sin egen slump, eller nil. Den nedersta nivån har hjärtat.
func (dj *Djup) tvingadPlats(niva int) *tvingad {
	if t, ok := dj.tvingadePlatser[niva]; ok {
		return t
	}
	var ut *tvingad
	alla := dj.chunkarInom(niva)
	if dj.platser != nil && dj.d.Nivaer.MinstLandmarken > 0 && niva < dj.d.Nivaer.Max-1 {
		vinner := func(c [2]int) bool {
			l := dj.lottaPlatsSjalv(c[0], c[1])
			if l.typ == nil {
				return false
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					g := dj.lottaPlatsSjalv(c[0]+dx, c[1]+dy)
					if (dx != 0 || dy != 0) && g.typ != nil && g.tal <= l.tal {
						return false
					}
				}
			}
			return true
		}
		if !slices.ContainsFunc(alla, vinner) {
			r := dj.slump(delPlats, int64(niva), -2)
			for _, i := range r.Perm(len(alla)) {
				c := alla[i]
				if dj.arIngang(c[0], c[1]) {
					continue
				}
				if t := dj.lottaPlatstyp(r, c[0], c[1], true); t != nil {
					ut = &tvingad{c, t}
					break
				}
			}
		}
	}
	if dj.tvingadePlatser == nil {
		dj.tvingadePlatser = map[int]*tvingad{}
	}
	dj.tvingadePlatser[niva] = ut
	return ut
}

// platsFor ger platsen chunken (cx, cy) har, eller nil. Lottar två grannar
// en plats får den med lägst tal den.
func (dj *Djup) platsFor(cx, cy int) *Platstyp {
	l := dj.lottaPlats(cx, cy)
	if l.typ == nil {
		return nil
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			g := dj.lottaPlats(cx+dx, cy+dy)
			if g.typ != nil && (g.tal < l.tal || g.tal == l.tal && (dy < 0 || dy == 0 && dx < 0)) {
				return nil
			}
		}
	}
	return l.typ
}

// vrid ger ritningen vriden q kvarts varv medurs, och speglad.
func vrid(ritning []string, q int, spegla bool) [][]rune {
	g := make([][]rune, len(ritning))
	for i, rad := range ritning {
		g[i] = []rune(rad)
		if spegla {
			slices.Reverse(g[i])
		}
	}
	for range q % 4 {
		h, w := len(g), len(g[0])
		ny := make([][]rune, w)
		for x := range w {
			ny[x] = make([]rune, h)
			for y := range h {
				ny[x][h-1-y] = g[y][x]
			}
		}
		g = ny
	}
	return g
}

// lagPlats lägger platsen typ i chunken: ritningen vriden och speglad,
// mitt i chunken, och öppningarna bundna till resten. Den ger platsens
// ruta, dess lösa facklor och dess dekor. Den svarar nil när platsen inte
// får plats.
func (dj *Djup) lagPlats(b *bygget, typ *Platstyp, r *rand.Rand) (*ChunkPlats, [][2]int, []ChunkDekor) {
	n := b.n
	g := vrid(typ.Ritning, r.IntN(4), r.IntN(2) == 0)
	h, w := len(g), len(g[0])
	if w > n-6 || h > n-6 {
		return nil, nil, nil
	}
	x0, y0 := 3+r.IntN(n-6-w+1), 3+r.IntN(n-6-h+1)
	i := func(x, y int) bool { return x >= x0 && y >= y0 && x < x0+w && y < y0+h }
	b.skydd = make([]bool, n*n)
	// Det salarna redan har lagt innanför platsen försvinner.
	b.kistor = slices.DeleteFunc(b.kistor, func(k [3]int) bool { return i(k[0], k[1]) })
	b.facklor = slices.DeleteFunc(b.facklor, func(f [3]int) bool {
		p := facklansRuta(f[0], f[1], f[2])
		return i(f[0], f[1]) || i(p[0], p[1])
	})
	var kistor, losa, facklor, oppningar [][2]int
	type dekorPa struct {
		x, y int
		typ  string
		mur  bool
	}
	var dekor []dekorPa
	for y := range h {
		for x := range w {
			px, py := x0+x, y0+y
			b.skydd[py*n+px] = true
			ch := g[y][x]
			ruta := rutaGolv
			switch ch {
			case '#':
				ruta = rutaVagg
			case '~':
				ruta = rutaGrunt
			case 'w':
				ruta = rutaDjupt
			case '_':
				ruta = rutaKlyfta
			case '+':
				oppningar = append(oppningar, [2]int{px, py})
			case 'k':
				kistor = append(kistor, [2]int{px, py})
			case 'l':
				losa = append(losa, [2]int{px, py})
			case 'F':
				ruta = rutaVagg
				facklor = append(facklor, [2]int{px, py})
			case '.':
			default:
				if t, ok := typ.Dekor[string(ch)]; ok {
					mur := unicode.IsUpper(ch)
					if mur {
						ruta = rutaVagg
					}
					dekor = append(dekor, dekorPa{px, py, t, mur})
				}
			}
			b.rutor[py*n+px] = ruta
		}
	}
	// Öppningarna binds till närmaste golv utanför platsen, och sedan allt
	// som inte längre hänger ihop.
	for _, o := range oppningar {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{o[0] + d[0], o[1] + d[1]}
			if !i(q[0], q[1]) && b.inne(q[0], q[1]) {
				b.gravTillGolv(q)
			}
		}
	}
	b.bindIhop()

	// Facklorna och den höga dekoren vetter mot golvet söderut eller
	// österut, som allt på murarna; annars står dekoren på golvet bredvid.
	hall := func(x, y int) (int, bool) {
		if gangbar(b.at(x, y+1)) {
			return facklaSoder, true
		}
		if gangbar(b.at(x+1, y)) {
			return facklaOster, true
		}
		return 0, false
	}
	for _, f := range facklor {
		if h, ok := hall(f[0], f[1]); ok {
			b.facklor = append(b.facklor, [3]int{f[0], f[1], h})
		}
	}
	for _, k := range kistor {
		dj.kistaPa(b, k[0], k[1])
	}
	var ut []ChunkDekor
	upptagen := map[[2]int]bool{}
	for _, k := range kistor {
		upptagen[k] = true
	}
	for _, l := range losa {
		upptagen[l] = true
	}
	for _, d := range dekor {
		cd := ChunkDekor{X: d.x, Y: d.y, Vrid: r.IntN(4), Typ: d.typ, Lyser: dj.d.Dekortyper[d.typ].Lyser}
		if d.mur {
			h, ok := hall(d.x, d.y)
			if !ok {
				// Ingen vägg mot kameran: saken står på golvet bredvid.
				for _, q := range [][2]int{{d.x, d.y - 1}, {d.x - 1, d.y}} {
					if b.at(q[0], q[1]) == rutaGolv && !upptagen[q] {
						cd.X, cd.Y, ok = q[0], q[1], true
						break
					}
				}
				if !ok {
					continue
				}
			} else {
				cd.Hog, cd.Hall = true, h
			}
		}
		if !cd.Hog {
			upptagen[[2]int{cd.X, cd.Y}] = true
		}
		ut = append(ut, cd)
	}
	return &ChunkPlats{typ.ID, x0, y0, w, h}, losa, ut
}

// gravTillGolv gräver från rutan s den kortaste vägen till golv som inte
// hör till en plats, genom allt utom platsen och chunkens kant.
func (b *bygget) gravTillGolv(s [2]int) {
	n := b.n
	fran := map[[2]int][2]int{s: s}
	ko := [][2]int{s}
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		if p != s && gangbar(b.at(p[0], p[1])) {
			for q := p; q != s; q = fran[q] {
				if b.at(q[0], q[1]) == rutaVagg {
					b.rutor[q[1]*n+q[0]] = rutaGolv
				}
			}
			if b.at(s[0], s[1]) == rutaVagg {
				b.rutor[s[1]*n+s[0]] = rutaGolv
			}
			return
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if _, sett := fran[q]; sett || !b.inne(q[0], q[1]) || b.skyddad(q[0], q[1]) {
				continue
			}
			fran[q] = p
			ko = append(ko, q)
		}
	}
}

// bindIhop gräver gångar tills alla rutor man kan gå på i chunken når
// varandra igen, efter att en plats har skrivit över dem.
func (b *bygget) bindIhop() {
	n := b.n
	for range 12 {
		if b.hangerIhop() {
			return
		}
		// Den första rutan man kan gå på och allt den når.
		start := -1
		for i, r := range b.rutor {
			if gangbar(r) {
				start = i
				break
			}
		}
		nadd := map[[2]int]bool{}
		ko := [][2]int{{start % n, start / n}}
		nadd[ko[0]] = true
		for len(ko) > 0 {
			p := ko[0]
			ko = ko[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				q := [2]int{p[0] + d[0], p[1] + d[1]}
				if q[0] >= 0 && q[1] >= 0 && q[0] < n && q[1] < n && !nadd[q] && gangbar(b.at(q[0], q[1])) {
					nadd[q] = true
					ko = append(ko, q)
				}
			}
		}
		// Från en ruta den inte når gräver den till den närmaste den når,
		// utanför platserna.
		var fran [2]int
		for i, r := range b.rutor {
			if p := [2]int{i % n, i / n}; gangbar(r) && !nadd[p] && !b.skyddad(p[0], p[1]) {
				fran = p
				break
			}
		}
		spar := map[[2]int][2]int{fran: fran}
		ko = [][2]int{fran}
		for len(ko) > 0 {
			p := ko[0]
			ko = ko[1:]
			if nadd[p] {
				for q := p; q != fran; q = spar[q] {
					if b.at(q[0], q[1]) == rutaVagg {
						b.rutor[q[1]*n+q[0]] = rutaGolv
					}
				}
				break
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				q := [2]int{p[0] + d[0], p[1] + d[1]}
				if _, sett := spar[q]; sett || !b.inne(q[0], q[1]) || b.skyddad(q[0], q[1]) && !nadd[q] {
					continue
				}
				spar[q] = p
				ko = append(ko, q)
			}
		}
	}
}

// kontrollera letar efter fel i platserna.
func (d *Platsdata) kontrollera(k *grund.Kontroll, dj *Djupdata) {
	const fil = "platser.json"
	if d.Chans < 0 || d.Chans > 0.3 {
		k.Fel(fil, "chans ska vara 0–0,3 (%g)", d.Chans)
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] || t.Namn == "" {
			k.Fel(fil, "varje plats behöver ett eget id och ett namn (%q)", t.ID)
		}
		sett[t.ID] = true
		if t.Botten {
			if d.botten().ID != t.ID {
				k.Fel(fil, "%s: bara en plats kan vara botten", t.ID)
			}
			if t.KistGuld < 0 || strings.Count(strings.Join(t.Ritning, ""), "k") != 1 {
				k.Fel(fil, "%s: botten ska ha en kista och kist_guld 0 eller mer", t.ID)
			}
		} else if t.Fran < 1 || t.Vikt < 0 || len(t.Teman) == 0 {
			k.Fel(fil, "%s: fran ska vara minst 1, vikt 0 eller mer, och teman får inte saknas", t.ID)
		}
		for _, tema := range t.Teman {
			if !slices.ContainsFunc(dj.Teman, func(x Temadata) bool { return x.ID == tema }) {
				k.Fel(fil, "%s: okänt tema %q", t.ID, tema)
			}
		}
		for b, typ := range t.Dekor {
			if len([]rune(b)) != 1 || strings.ContainsAny(b, platsTecken) {
				k.Fel(fil, "%s: dekorens bokstav %q ska vara en bokstav som inte är ett tecken i ritningen", t.ID, b)
			}
			if _, ok := dj.Dekortyper[typ]; !ok {
				k.Fel(fil, "%s: okänd dekor %q", t.ID, typ)
			}
		}
		h := len(t.Ritning)
		if h < 3 || h > 18 {
			k.Fel(fil, "%s: ritningen ska ha 3–18 rader (%d)", t.ID, h)
			continue
		}
		w := len([]rune(t.Ritning[0]))
		oppningar := 0
		for y, rad := range t.Ritning {
			if len([]rune(rad)) != w || w < 3 || w > 18 {
				k.Fel(fil, "%s: raderna i ritningen ska vara lika långa, 3–18 tecken", t.ID)
				break
			}
			for x, ch := range []rune(rad) {
				if !strings.ContainsRune(platsTecken, ch) && t.Dekor[string(ch)] == "" {
					k.Fel(fil, "%s: okänt tecken %q i ritningen", t.ID, ch)
				}
				if ch == '+' {
					oppningar++
					if x != 0 && y != 0 && x != w-1 && y != h-1 {
						k.Fel(fil, "%s: en öppning ska ligga i kanten av ritningen", t.ID)
					}
				}
			}
		}
		if oppningar == 0 {
			k.Fel(fil, "%s: ritningen behöver minst en öppning (+)", t.ID)
		}
	}
}

// iBotten är sant när rutan ligger i botten, hjärtat.
func (dj *Djup) iBotten(p [2]int) bool {
	b := dj.platser.bottenTyp()
	pv := dj.platsVid(p[0], p[1])
	return b != nil && pv != nil && pv.ID == b.ID
}

// platsvy är platsen som sidan får den, med namnet.
type platsvy struct {
	ChunkPlats
	Namn string `json:"namn"`
}

// platsNamn är platsens namn på kvällens språk.
func (d *Data) platsNamn(id string) string {
	for _, t := range d.Platser.Typer {
		if t.ID == id {
			return t.Namn
		}
	}
	return id
}

// platsVid ger platsen rutan (x, y) ligger i, eller nil, och dess hörn i
// hela djupet.
func (dj *Djup) platsVid(x, y int) *ChunkPlats {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	p := dj.Chunk(cx, cy).Plats
	if p == nil {
		return nil
	}
	lx, ly := x-cx*n, y-cy*n
	if lx >= p.X && ly >= p.Y && lx < p.X+p.W && ly < p.Y+p.H {
		return p
	}
	return nil
}

// loggaPlatser säger till var och en, i loggen, första gången hen ser en
// plats under vandringen.
func (l *lobby) loggaPlatser() {
	dj := l.vand.djup
	n := dj.n
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod || v.sikt == nil {
			continue
		}
		cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
		for by := cy - 1; by <= cy+1; by++ {
			for bx := cx - 1; bx <= cx+1; bx++ {
				p := dj.Chunk(bx, by).Plats
				if p == nil || slices.Contains(v.Platser, chunkNyckel(bx, by)) {
					continue
				}
				if v.serNagot(bx*n+p.X, by*n+p.Y, p.W, p.H) {
					v.Platser = append(v.Platser, chunkNyckel(bx, by))
					l.loggaTill(nr, loggrad{Plats: p.ID})
				}
			}
		}
	}
}

// serNagot är sant när vandraren ser någon ruta i rektangeln.
func (v *vandrare) serNagot(x0, y0, w, h int) bool {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if v.ser(x, y) {
				return true
			}
		}
	}
	return false
}

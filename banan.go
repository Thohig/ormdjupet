package main

// Gruvbanan (docs/vagnen.md): några chunkar i gruvan har en nedfart, ett
// mörkt sluttande hål i golvet där rälsen slutar, med en vagn överst.
// Vagnen tar en två eller tre nivåer ner, till ändstationen rakt under,
// och vinschen får upp den igen. Rälsen går från ett rum, gärna en ort,
// genom gångarna till nedfarten, så att den som ser räls kan följa den.
//
// Nedfarten byggs av chunken själv, från fröet och chunkens läge, som
// resten av djupet. Ändstationen räknas fram när den behövs, från chunken
// ovanför, eftersom en chunk inte får bygga en annan medan den byggs.

import (
	"fmt"
	"slices"
	"strconv"

	"djupet/grund"
)

// Banadata är gruvbanans siffror ur data/djupet.json.
type Banadata struct {
	// Nivaer är nivåerna, 1 överst, som kan ha nedfarter, Teman temana, och
	// Chans chansen för en nedfart i en chunk som har ett av dem.
	Nivaer []int    `json:"nivaer"`
	Teman  []string `json:"teman"`
	Chans  float64  `json:"chans"`
	// KvarterNivaer är nivåerna där varje kvarter har en nedfart, i en
	// chunk med temana om det finns en, annars i någon annan, och Skrammel
	// hur många chunks bort man hör en nedfart man inte har sett
	// (docs/provspelet-6.md, fynd 2).
	KvarterNivaer []int `json:"kvarter_nivaer"`
	Skrammel      int   `json:"skrammel"`
	// Steg är hur ofta en nedfart tar en så många nivåer ner.
	Steg map[string]float64 `json:"steg"`
	// Rals är hur lång rälsen fram till nedfarten minst och högst är, i
	// rutor.
	Rals [2]int `json:"rals"`
	// Ljud är hur många rutor bort varelserna hör vagnen komma fram.
	Ljud float64 `json:"ljud"`
	// Vevning är hur många sekunder det tar att veva upp vagnen, Vevljud
	// hur många rutor bort kedjan hörs, och VevljudVar hur många sekunder
	// det går mellan gångerna den hörs.
	Vevning    float64 `json:"vevning"`
	Vevljud    float64 `json:"vevljud"`
	VevljudVar float64 `json:"vevljud_var"`
	// Slapp är hur många sekunder det tar för en vagn som släpps från
	// ändstationen att rulla ner.
	Slapp float64 `json:"slapp"`
}

func (d *Banadata) kontrollera(k *grund.Kontroll, dj *Djupdata) {
	const fil = "djupet.json"
	for _, n := range d.Nivaer {
		if n < 1 || n > dj.Nivaer.Max {
			k.Fel(fil, "gruvbanan.nivaer: nivå %d finns inte (1–%d)", n, dj.Nivaer.Max)
		}
	}
	for _, t := range d.Teman {
		if !slices.ContainsFunc(dj.Teman, func(m Temadata) bool { return m.ID == t }) {
			k.Fel(fil, "gruvbanan.teman: %q är inget tema", t)
		}
	}
	for _, n := range d.KvarterNivaer {
		if n < 1 || n > dj.Nivaer.Max-2 {
			k.Fel(fil, "gruvbanan.kvarter_nivaer: nivå %d kan inte ha en nedfart (1–%d)", n, dj.Nivaer.Max-2)
		}
	}
	if d.Skrammel < 0 || d.Skrammel > 4 {
		k.Fel(fil, "gruvbanan.skrammel ska vara 0–4")
	}
	if d.Chans < 0 || d.Chans > 1 {
		k.Fel(fil, "gruvbanan.chans ska vara 0–1")
	}
	summa := 0.0
	for s, v := range d.Steg {
		n, err := strconv.Atoi(s)
		if err != nil || n < 2 || n > 6 || v < 0 {
			k.Fel(fil, "gruvbanan.steg: %q ska vara 2–6 nivåer med en vikt 0 eller mer", s)
		}
		summa += v
	}
	if d.Chans > 0 && summa <= 0 {
		k.Fel(fil, "gruvbanan.steg: minst ett steg behöver en vikt över 0")
	}
	if d.Rals[0] < 2 || d.Rals[1] < d.Rals[0] || d.Rals[1] > 60 {
		k.Fel(fil, "gruvbanan.rals ska vara minst 2 och högst 60 rutor, det första inte större än det andra")
	}
	if d.Ljud < 0 || d.Ljud > 60 || d.Vevljud < 0 || d.Vevljud > 60 {
		k.Fel(fil, "gruvbanan: ljud och vevljud ska vara 0–60 rutor")
	}
	if d.Vevning < 1 || d.Vevning > 300 || d.VevljudVar <= 0 || d.VevljudVar > 60 || d.Slapp < 0 || d.Slapp > 60 {
		k.Fel(fil, "gruvbanan: vevning ska vara 1–300 sekunder, vevljud_var 0–60 och slapp 0–60")
	}
}

// Hållen som rälsen kan gå åt, i samma ordning som riktningarna i hall.
var banhall = [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} // n, o, s, v

// ChunkBana är nedfarten i en chunk: rutan där vagnen står överst, hållet
// nedfarten sluttar åt (ett index i banhall), vinschen bredvid, rälsen
// fram till nedfarten och hur många nivåer ner den tar en. Rutorna är x
// och y i chunken.
type ChunkBana struct {
	X      int      `json:"x"`
	Y      int      `json:"y"`
	Hall   int      `json:"hall"`
	Vinsch *[2]int  `json:"vinsch,omitempty"`
	Rals   [][2]int `json:"rals"`
	Steg   int      `json:"steg"`
}

// station är ändstationen för en nedfart: rutan där vagnen står nere,
// hållet bocken står åt, vinschen bredvid och rälsen bakom, i hela
// djupet, och chunken nedfarten ligger i.
type station struct {
	P      [2]int
	Hall   int
	Vinsch *[2]int
	Rals   [][2]int
	Bana   [2]int
}

// banaFor lägger en nedfart i chunken när den ska ha en, och svarar nil
// annars.
func (dj *Djup) banaFor(b *bygget, t *tema, upptagen func(x, y int) bool) *ChunkBana {
	d := dj.d.Gruvbanan
	niva := dj.niva(b.cy)
	tvingad := dj.arKvarterBana(b.cx, b.cy)
	if !tvingad && (d.Chans <= 0 || !slices.Contains(d.Nivaer, niva+1) || !slices.Contains(d.Teman, t.ID)) || dj.arIngang(b.cx, b.cy) {
		return nil
	}
	r := dj.slump(delBana, int64(b.cx), int64(b.cy))
	if r.Float64() >= d.Chans && !tvingad {
		return nil
	}
	// Hur många nivåer ner, men aldrig under botten (docs/vagnen.md).
	vikter := map[string]float64{}
	for s, v := range d.Steg {
		vikter[s] = v
	}
	steg, _ := strconv.Atoi(lottaNamn(r, vikter))
	steg = min(steg, dj.d.Nivaer.Max-1-niva)
	// Ändstationen ligger innanför nivån därnere (docs/storleken.md).
	for steg >= 2 && !dj.inom(b.cx, b.cy+steg*dj.d.Nivaer.Band) {
		steg--
	}
	if steg < 2 {
		return nil
	}
	n := b.n
	// Rälsen går på golv, inte närmare kanten än dekoren, och runt det
	// som redan ligger där.
	fri := func(x, y int) bool {
		return x >= 2 && y >= 2 && x < n-2 && y < n-2 && b.at(x, y) == rutaGolv && !b.skyddad(x, y) && !b.harKista(x, y) && !upptagen(x, y)
	}
	// Kandidaterna: en golvruta med mur åt ett håll och golv åt det
	// motsatta, där rälsen kommer in.
	type kandidat struct{ x, y, h int }
	var kand []kandidat
	for y := 3; y < n-3; y++ {
		for x := 3; x < n-3; x++ {
			if !fri(x, y) {
				continue
			}
			for h, s := range banhall {
				if b.at(x+s[0], y+s[1]) == rutaVagg && fri(x-s[0], y-s[1]) {
					kand = append(kand, kandidat{x, y, h})
				}
			}
		}
	}
	r.Shuffle(len(kand), func(i, j int) { kand[i], kand[j] = kand[j], kand[i] })
	for i, k := range kand {
		if i >= 40 && !tvingad {
			break
		}
		rals := dj.lagRals(b, r, [2]int{k.x, k.y}, k.h, fri)
		if rals == nil {
			continue
		}
		bana := &ChunkBana{X: k.x, Y: k.y, Hall: k.h, Rals: rals, Steg: steg}
		// Vinschen står bredvid nedfarten, åt sidan.
		for _, s := range []int{(k.h + 1) % 4, (k.h + 3) % 4} {
			q := [2]int{k.x + banhall[s][0], k.y + banhall[s][1]}
			if fri(q[0], q[1]) && !slices.Contains(rals, q) {
				bana.Vinsch = &q
				break
			}
		}
		return bana
	}
	return nil
}

// arKvarterBana är sant för chunken som har kvarterets nedfart på en nivå
// i kvarter_nivaer (docs/provspelet-6.md, fynd 2): den första i en ordning
// som fröet lottar som har ett av gruvbanans teman, och annars den första
// där en nedfart kan stå.
func (dj *Djup) arKvarterBana(cx, cy int) bool {
	d := dj.d.Gruvbanan
	niva := dj.niva(cy)
	k := dj.d.Nivaer.Kvarter
	if k <= 0 || !slices.Contains(d.KvarterNivaer, niva+1) || niva+2 >= dj.d.Nivaer.Max {
		return false
	}
	bx, by := golvdiv(cx, k), golvdiv(cy, k)
	ordning := dj.slump(delKvarterBana, int64(bx), int64(by)).Perm(k * k)
	kan := func(x, y int) bool {
		return dj.niva(y) == niva && dj.inom(x, y) && dj.inom(x, y+2*dj.d.Nivaer.Band) && !dj.arIngang(x, y)
	}
	for _, i := range ordning {
		x, y := bx*k+i%k, by*k+i/k
		if kan(x, y) && slices.Contains(d.Teman, dj.temaFor(x, y).ID) {
			return x == cx && y == cy
		}
	}
	for _, i := range ordning {
		x, y := bx*k+i%k, by*k+i/k
		if kan(x, y) {
			return x == cx && y == cy
		}
	}
	return false
}

// horSkrammel låter vandraren höra en nedfart hen inte har sett, en gång,
// inom skrammel chunks: ett skrammel av järn från det hållet, med en rad i
// journalen, så att hen kan gå dit (docs/provspelet-6.md, fynd 2). Bara
// från den närmaste, och en i taget: nästa hörs först när hen har sett den
// eller gått ifrån den, som draget (nivaer.go).
func (l *lobby) horSkrammel(nr int, v *vandrare) {
	dj := l.vand.djup
	r := dj.d.Gruvbanan.Skrammel
	if r <= 0 {
		return
	}
	cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
	if n := len(v.Skrammel); n > 0 {
		p := v.Skrammel[n-1]
		px, py := golvdiv(p[0], dj.n), golvdiv(p[1], dj.n)
		if !slices.Contains(v.Nedfarter, p) && max(abs(px-cx), abs(py-cy)) <= r {
			return
		}
	}
	var bast *[2]int
	bastAvst := 0
	for by := cy - r; by <= cy+r; by++ {
		for bx := cx - r; bx <= cx+r; bx++ {
			if dj.niva(by) != dj.niva(cy) {
				continue
			}
			b := dj.Chunk(bx, by).Bana
			if b == nil {
				continue
			}
			p := [2]int{bx*dj.n + b.X, by*dj.n + b.Y}
			if slices.Contains(v.Nedfarter, p) || slices.Contains(v.Skrammel, p) {
				continue
			}
			if a := abs(p[0]-v.X) + abs(p[1]-v.Y); bast == nil || a < bastAvst {
				bast, bastAvst = &p, a
			}
		}
	}
	if bast == nil {
		return
	}
	p := *bast
	v.Skrammel = append(v.Skrammel, p)
	v.later("kedja", p[0]-v.X, p[1]-v.Y)
	hall := "hall_" + vaderstreck(p[0]-v.X, p[1]-v.Y)
	l.loggaTill(nr, loggrad{Key: "logg_skrammel", Vars: []string{"hall", l.data.Text(hall)}})
}

// lagRals söker rälsens väg från ett rum, gärna en ort, till nedfarten p,
// in i den från motsatt håll mot h. Svarar nil när ingen väg är lagom lång.
func (dj *Djup) lagRals(b *bygget, r interface{ IntN(int) int }, p [2]int, h int, fri func(x, y int) bool) [][2]int {
	d := dj.d.Gruvbanan
	n := b.n
	in := [2]int{p[0] - banhall[h][0], p[1] - banhall[h][1]}
	// Avståndet från rutan före nedfarten, utan att gå genom nedfarten.
	fran := map[[2]int][2]int{in: in}
	avst := map[[2]int]int{in: 1}
	ko := [][2]int{in}
	for len(ko) > 0 {
		q := ko[0]
		ko = ko[1:]
		if avst[q] >= d.Rals[1] {
			continue
		}
		for _, s := range banhall {
			w := [2]int{q[0] + s[0], q[1] + s[1]}
			if _, sett := avst[w]; sett || w == p || !fri(w[0], w[1]) {
				continue
			}
			avst[w] = avst[q] + 1
			fran[w] = q
			ko = append(ko, w)
		}
	}
	// Målet: rutan närmast mitten i en ort, annars i ett annat rum,
	// annars den ruta längst bort.
	mal, bast := [2]int{}, -1
	for _, rum := range b.rum {
		mitt := [2]int{rum.x + rum.w/2, rum.y + rum.h/2}
		m, a, ok := mitt, 0, false
		for y := rum.y; y < rum.y+rum.h; y++ {
			for x := rum.x; x < rum.x+rum.w; x++ {
				q := [2]int{x, y}
				if aq, finns := avst[q]; finns && (!ok || avstand(q, mitt) < avstand(m, mitt)) {
					m, a, ok = q, aq, true
				}
			}
		}
		if !ok || a < d.Rals[0] {
			continue
		}
		poang := a
		if rum.roll != nil && rum.roll.ID == "orten" {
			poang += 1000
		}
		if poang > bast {
			mal, bast = m, poang
		}
	}
	if bast < 0 {
		for y := range n {
			for x := range n {
				q := [2]int{x, y}
				if a, ok := avst[q]; ok && a >= d.Rals[0] && (a > bast || a == bast && r.IntN(2) == 0) {
					mal, bast = q, a
				}
			}
		}
	}
	if bast < 0 {
		return nil
	}
	var rals [][2]int
	for q := mal; ; q = fran[q] {
		rals = append(rals, q)
		if q == in {
			break
		}
	}
	return append(rals, p)
}

// rensaBanan tar bort dekoren och fällorna som ligger där rälsen,
// nedfarten och vinschen ska vara, och lägger rälsens dekor.
func (c *Chunk) rensaBanan(dj *Djup) {
	bana := c.Bana
	if bana == nil {
		return
	}
	upptagen := map[[2]int]bool{}
	for _, q := range bana.Rals {
		upptagen[q] = true
	}
	if bana.Vinsch != nil {
		upptagen[*bana.Vinsch] = true
	}
	c.Dekor = slices.DeleteFunc(c.Dekor, func(d ChunkDekor) bool { return !d.Hog && upptagen[[2]int{d.X, d.Y}] })
	c.Fallor = slices.DeleteFunc(c.Fallor, func(f ChunkFalla) bool { return upptagen[[2]int{f.X, f.Y}] })
	c.Dekor = append(c.Dekor, ralsDekor(bana.Rals[:len(bana.Rals)-1], [2]int{bana.X, bana.Y}, -1)...)
	c.Dekor = append(c.Dekor, ChunkDekor{X: bana.X, Y: bana.Y, Vrid: nedfartVrid(bana.Hall), Typ: "nedfart"})
	if v := bana.Vinsch; v != nil {
		c.Dekor = append(c.Dekor, ChunkDekor{X: v[0], Y: v[1], Vrid: nedfartVrid(bana.Hall), Typ: "vinsch"})
	}
}

// nedfartVrid är vridningen (i kvarts varv, som dekoren vrids) för en sak
// som pekar åt hållet h: öster 0, norr 1, väster 2 och söder 3.
func nedfartVrid(h int) int { return [4]int{1, 0, 3, 2}[h] }

// ralsDekor ger rälsen längs vägen: raka bitar och kurvor. slut är rutan
// efter den sista, och forst hållet rälsen fortsätter åt före den första
// (-1 för samma som den andra).
func ralsDekor(vag [][2]int, slut [2]int, forst int) []ChunkDekor {
	var ut []ChunkDekor
	hallMellan := func(a, b [2]int) int {
		for h, s := range banhall {
			if b[0]-a[0] == s[0] && b[1]-a[1] == s[1] {
				return h
			}
		}
		return -1
	}
	for i, q := range vag {
		nasta := slut
		if i+1 < len(vag) {
			nasta = vag[i+1]
		}
		ut1 := hallMellan(q, nasta)
		in := forst
		if i > 0 {
			in = hallMellan(q, vag[i-1])
		} else if in < 0 {
			in = (ut1 + 2) % 4
		}
		if ut1 < 0 || in < 0 {
			continue
		}
		ut = append(ut, ralsBit(q, in, ut1))
	}
	return ut
}

// ralsBit är rälsen på rutan q, mellan hållen a och b: rak eller en kurva.
// En rak räls vrids 0 för öster–väster och 1 för norr–söder. En kurva
// (ralskurva i dekor.ts) binder ihop väster och norr, och vrids ett kvarts
// varv i taget: söder och väster, öster och söder, norr och öster.
func ralsBit(q [2]int, a, b int) ChunkDekor {
	if (a+2)%4 == b {
		return ChunkDekor{X: q[0], Y: q[1], Vrid: a%2 ^ 1, Typ: "rals"}
	}
	par := func(x, y int) bool { return a == x && b == y || a == y && b == x }
	vrid := 0
	switch {
	case par(3, 0):
		vrid = 0
	case par(2, 3):
		vrid = 1
	case par(1, 2):
		vrid = 2
	case par(0, 1):
		vrid = 3
	}
	return ChunkDekor{X: q[0], Y: q[1], Vrid: vrid, Typ: "ralskurva"}
}

// stationer ger ändstationerna i chunken (cx, cy), för nedfarterna i
// chunkarna rakt ovanför.
func (dj *Djup) stationer(cx, cy int) []station {
	nyckel := [2]int{cx, cy}
	if s, ok := dj.banstationer[nyckel]; ok {
		return s
	}
	var ut []station
	band := dj.d.Nivaer.Band
	for steg := 2; steg <= 6 && band > 0; steg++ {
		upp := [2]int{cx, cy - steg*band}
		if dj.niva(upp[1]) != dj.niva(cy)-steg {
			continue
		}
		bana := dj.Chunk(upp[0], upp[1]).Bana
		if bana == nil || bana.Steg != steg {
			continue
		}
		n := dj.n
		p, ok := dj.landningDar(upp[0]*n+bana.X, upp[1]*n+bana.Y, steg, dj.ledigt)
		if !ok {
			continue
		}
		ut = append(ut, dj.byggStation(p, upp))
	}
	if dj.banstationer == nil {
		dj.banstationer = map[[2]int][]station{}
	}
	dj.banstationer[nyckel] = ut
	return ut
}

// byggStation lägger bocken mot en mur, rälsen bakom och vinschen bredvid
// ändstationen p.
func (dj *Djup) byggStation(p [2]int, bana [2]int) station {
	s := station{P: p, Hall: -1, Bana: bana}
	golv := func(q [2]int) bool { return dj.Ruta(q[0], q[1]) == rutaGolv && dj.ledigt(q) }
	for h, d := range banhall {
		fram := [2]int{p[0] + d[0], p[1] + d[1]}
		bak := [2]int{p[0] - d[0], p[1] - d[1]}
		if !golv(fram) && golv(bak) {
			s.Hall = h
			s.Rals = append(s.Rals, bak)
			if bak2 := [2]int{bak[0] - d[0], bak[1] - d[1]}; golv(bak2) {
				s.Rals = append(s.Rals, bak2)
			}
			break
		}
	}
	if s.Hall < 0 {
		s.Hall = 2
	}
	for _, sida := range []int{(s.Hall + 1) % 4, (s.Hall + 3) % 4} {
		q := [2]int{p[0] + banhall[sida][0], p[1] + banhall[sida][1]}
		if golv(q) && !slices.Contains(s.Rals, q) {
			s.Vinsch = &q
			break
		}
	}
	return s
}

// stationsDekor ger dekoren för ändstationerna i chunken (cx, cy): bocken,
// rälsen och vinschen, x och y i chunken.
func (dj *Djup) stationsDekor(cx, cy int) []ChunkDekor {
	var ut []ChunkDekor
	n := dj.n
	i := func(q [2]int) [2]int { return [2]int{q[0] - cx*n, q[1] - cy*n} }
	for _, s := range dj.stationer(cx, cy) {
		p := i(s.P)
		vrid := nedfartVrid(s.Hall)
		ut = append(ut, ChunkDekor{X: p[0], Y: p[1], Vrid: vrid, Typ: "bock"})
		var vag [][2]int
		for j := len(s.Rals) - 1; j >= 0; j-- {
			vag = append(vag, i(s.Rals[j]))
		}
		ut = append(ut, ralsDekor(vag, p, -1)...)
		ut = append(ut, ralsBit(p, (s.Hall+2)%4, s.Hall))
		if v := s.Vinsch; v != nil {
			q := i(*v)
			ut = append(ut, ChunkDekor{X: q[0], Y: q[1], Vrid: vrid, Typ: "vinsch"})
		}
	}
	return ut
}

// banaVid ger nedfarten vid rutan (x, y): chunken den ligger i och om
// rutan är ändstationen (nere) eller nedfarten själv.
func (dj *Djup) banaVid(x, y int) (bana [2]int, nere, ok bool) {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	if b := dj.Chunk(cx, cy).Bana; b != nil && b.X == x-cx*n && b.Y == y-cy*n {
		return [2]int{cx, cy}, false, true
	}
	for _, s := range dj.stationer(cx, cy) {
		if s.P == [2]int{x, y} {
			return s.Bana, true, true
		}
	}
	return [2]int{}, false, false
}

// nedfarten ger rutan i hela djupet där vagnen står överst, för nedfarten
// i chunken c.
func (dj *Djup) nedfarten(c [2]int) ([2]int, bool) {
	b := dj.Chunk(c[0], c[1]).Bana
	if b == nil {
		return [2]int{}, false
	}
	return [2]int{c[0]*dj.n + b.X, c[1]*dj.n + b.Y}, true
}

// stationen ger ändstationen för nedfarten i chunken c.
func (dj *Djup) stationen(c [2]int) (station, bool) {
	b := dj.Chunk(c[0], c[1]).Bana
	if b == nil {
		return station{}, false
	}
	for _, s := range dj.stationer(c[0], c[1]+b.Steg*dj.d.Nivaer.Band) {
		if s.Bana == c {
			return s, true
		}
	}
	return station{}, false
}

// ledigt är sant för en ruta där ingen låg dekor, lös fackla, kista eller
// fälla ligger, så att ändstationens räls och vinsch får plats.
func (dj *Djup) ledigt(q [2]int) bool {
	n := dj.n
	cx, cy := golvdiv(q[0], n), golvdiv(q[1], n)
	x, y := q[0]-cx*n, q[1]-cy*n
	if x < 2 || y < 2 || x >= n-2 || y >= n-2 {
		return false
	}
	c := dj.Chunk(cx, cy)
	return !slices.ContainsFunc(c.Dekor, func(d ChunkDekor) bool { return !d.Hog && d.X == x && d.Y == y }) &&
		!slices.Contains(c.Losa, [2]int{x, y}) &&
		!slices.ContainsFunc(c.Kistor, func(k [3]int) bool { return k[0] == x && k[1] == y }) &&
		!slices.ContainsFunc(c.Fallor, func(f ChunkFalla) bool { return f.X == x && f.Y == y })
}

// Åkturen (docs/vagnen.md, steg 2 och 3). Vagnen står överst tills någon
// åker ner med den, och står sedan nere tills vinschen har dragit upp den.

// banlage är var vagnen för en nedfart står och hur långt vinschen har
// vevat, så att den som slutar kan fortsätta. Slapps är takten då en vagn
// som släpptes från ändstationen är nere, 0 för ingen.
type banlage struct {
	Nere   bool `json:"nere,omitempty"`
	Vevat  int  `json:"vevat,omitempty"`
	Slapps int  `json:"slapps,omitempty"`
}

// banNyckel är nyckeln för nedfarten i chunken c i vandringens Banor.
func banNyckel(c [2]int) string { return strconv.Itoa(c[0]) + "," + strconv.Itoa(c[1]) }

// lage ger läget för vagnen vid nedfarten i chunken c.
func (w *vandring) lage(c [2]int) *banlage {
	if w.Banor == nil {
		w.Banor = map[string]*banlage{}
	}
	k := banNyckel(c)
	if w.Banor[k] == nil {
		w.Banor[k] = &banlage{}
	}
	return w.Banor[k]
}

// skrammel är ett ljud som varelserna hör: rutan och hur många rutor bort.
type skrammel struct {
	P     [2]int
	Radie float64
}

// skramla låter varelserna som inte jagar och som är inom radien gå mot
// ljudet, om det inte är för långt hemifrån. Ljuden höras efter att
// varelserna nära har vaknat, och glöms sedan.
func (w *vandring) skramla(d *Data) {
	for _, s := range w.ljudet {
		for _, e := range w.Varelser {
			if e.Liv <= 0 || e.Jagar >= 0 {
				continue
			}
			if float64(avstand([2]int{e.X, e.Y}, s.P)) <= s.Radie && avstand(s.P, e.Hem) <= d.Varelser.Koppel {
				p := s.P
				e.Mal = &p
			}
		}
	}
	w.ljudet = nil
}

// akNer tar vandraren med vagnen från nedfarten i chunken c till
// ändstationen. Svarar falskt när vagnen inte står där.
func (l *lobby) akNer(nr int, v *vandrare, c [2]int, takt int) bool {
	w, d := l.vand, l.data
	lage := w.lage(c)
	s, ok := w.djup.stationen(c)
	if lage.Nere || !ok {
		return false
	}
	lage.Nere, lage.Vevat = true, 0
	w.flyttaTill(v, s.P, takt)
	l.framme(nr, v, s.P, d.Djupet.Gruvbanan.Ljud)
	if !slices.Contains(v.Uppgangar, s.P) {
		v.Uppgangar = append(v.Uppgangar, s.P)
	}
	niva := strconv.Itoa(w.djup.nivaFor(v.Y) + 1)
	l.loggaTill(nr, loggrad{Key: "logg_vagnen_ner", Vars: []string{"niva", niva}})
	l.kortUr(v, "gruvbanan", kortrad{Text: d.Text("rad_niva", "niva", niva)})
	w.sikten(v, d)
	return true
}

// framme låter vagnen komma fram med ett dån vid p, som varelserna hör.
func (l *lobby) framme(nr int, v *vandrare, p [2]int, radie float64) {
	if radie > 0 {
		l.vand.ljudet = append(l.vand.ljudet, skrammel{p, radie})
	}
}

// loggaNedfarter säger till i loggen första gången vandraren ser en
// nedfart, och hur långt ner den går.
func (l *lobby) loggaNedfarter(nr int, v *vandrare) {
	dj := l.vand.djup
	cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			b := dj.Chunk(bx, by).Bana
			if b == nil {
				continue
			}
			p := [2]int{bx*dj.n + b.X, by*dj.n + b.Y}
			if slices.Contains(v.Nedfarter, p) || !v.ser(p[0], p[1]) {
				continue
			}
			v.Nedfarter = append(v.Nedfarter, p)
			l.loggaTill(nr, loggrad{Key: "logg_nedfart_" + strconv.Itoa(b.Steg)})
		}
	}
}

// vagnvy är en vagn som sidan ritar: rutan den står på, och om den står
// vid ändstationen.
type vagnvy struct {
	X    int  `json:"x"`
	Y    int  `json:"y"`
	Nere bool `json:"nere,omitempty"`
	// Vrid är vridningen längs rälsen, som dekorens (nedfartVrid).
	Vrid int `json:"v,omitempty"`
}

// vagnarNara ger vagnarna i chunkarna runt rutan p, överst och nere.
func (w *vandring) vagnarNara(p [2]int) []vagnvy {
	dj := w.djup
	var ut []vagnvy
	cx, cy := golvdiv(p[0], dj.n), golvdiv(p[1], dj.n)
	for by := cy - chunkRadie; by <= cy+chunkRadie; by++ {
		for bx := cx - chunkRadie; bx <= cx+chunkRadie; bx++ {
			c := [2]int{bx, by}
			if topp, ok := dj.nedfarten(c); ok && !w.lageNere(c) {
				ut = append(ut, vagnvy{X: topp[0], Y: topp[1], Vrid: nedfartVrid(dj.Chunk(bx, by).Bana.Hall)})
			}
			for _, s := range dj.stationer(bx, by) {
				if w.lageNere(s.Bana) {
					ut = append(ut, vagnvy{X: s.P[0], Y: s.P[1], Nere: true, Vrid: nedfartVrid(s.Hall)})
				}
			}
		}
	}
	return ut
}

// lageNere är sant när vagnen för nedfarten i chunken c står nere, utan att
// lägga till ett läge.
func (w *vandring) lageNere(c [2]int) bool {
	l := w.Banor[banNyckel(c)]
	return l != nil && l.Nere
}

// paBana säger vad vandraren kan göra med gruvbanan där hen står: "ner"
// vid nedfarten med vagnen, "upp_tom" vid nedfarten när vagnen står nere,
// "upp" vid ändstationen med vagnen och "slapp" vid ändstationen när
// vagnen står överst. Tomt när hen inte står vid någon.
func (w *vandring) paBana(v *vandrare) string {
	c, nere, ok := w.djup.banaVid(v.X, v.Y)
	switch {
	case !ok:
		return ""
	case !nere && !w.lageNere(c):
		return "ner"
	case !nere:
		return "upp_tom"
	case w.lageNere(c):
		return "upp"
	default:
		return "slapp"
	}
}

// vevning är vinschen vandraren vevar: nedfarten den hör till, rutan hen
// står på, och takten hen började.
type vevning struct {
	Bana  [2]int `json:"bana"`
	Fran  [2]int `json:"fran"`
	Start int    `json:"start"`
}

// borjaVeva låter vandraren börja veva vid vinschen där hen står, eller
// släppa ner vagnen från ändstationen när den står överst. Svarar falskt
// när det inte finns något att göra med gruvbanan där.
func (l *lobby) borjaVeva(p *grund.Plats, v *vandrare, takt int) bool {
	w, d, nr := l.vand, l.data, p.Nr
	c, _, ok := w.djup.banaVid(v.X, v.Y)
	if !ok {
		return false
	}
	lage := w.lage(c)
	switch w.paBana(v) {
	case "upp", "upp_tom":
		if v.Vevar != nil {
			return true
		}
		v.Vevar = &vevning{Bana: c, Fran: [2]int{v.X, v.Y}, Start: takt}
		v.Hall, v.Mal, v.Minst, v.Anfaller = "", nil, "", 0
		l.loggaTill(nr, loggrad{Key: "logg_vevar"})
		return true
	case "slapp":
		if lage.Slapps > 0 {
			l.svara(p, v, takt, "logg_vagnen_kommer")
			return true
		}
		lage.Slapps = takt + max(1, d.takter(d.Djupet.Gruvbanan.Slapp))
		l.loggaTill(nr, loggrad{Key: "logg_slapper"})
		return true
	}
	return false
}

// slutaVeva gör att vandraren slutar veva, och säger det.
func (l *lobby) slutaVeva(nr int, v *vandrare) {
	if v.Vevar == nil {
		return
	}
	v.Vevar = nil
	l.loggaTill(nr, loggrad{Key: "logg_slutar_veva"})
}

// veva vevar ett varv till i takten. Den som har gått, anfaller eller har
// blivit träffad slutar, men det som är vevat står kvar. När vinschen är
// klar åker vandraren upp med vagnen från ändstationen, eller så kommer
// den tomma vagnen upp till nedfarten.
func (l *lobby) veva(nr int, v *vandrare, takt int) {
	g := v.Vevar
	if g == nil {
		return
	}
	w, d := l.vand, l.data
	b := d.Djupet.Gruvbanan
	if [2]int{v.X, v.Y} != g.Fran || v.Anfaller != 0 || v.Traffad > g.Start {
		l.slutaVeva(nr, v)
		return
	}
	lage := w.lage(g.Bana)
	_, nere, _ := w.djup.banaVid(v.X, v.Y)
	if !lage.Nere {
		v.Vevar = nil
		return
	}
	lage.Vevat++
	if var_ := max(1, d.takter(b.VevljudVar)); (takt-g.Start)%var_ == 0 && b.Vevljud > 0 {
		w.ljudet = append(w.ljudet, skrammel{g.Fran, b.Vevljud})
	}
	if lage.Vevat < max(1, d.takter(b.Vevning)) {
		return
	}
	v.Vevar = nil
	lage.Nere, lage.Vevat = false, 0
	if !nere {
		l.loggaTill(nr, loggrad{Key: "logg_vagnen_uppe"})
		return
	}
	topp, ok := w.djup.nedfarten(g.Bana)
	if !ok {
		return
	}
	w.flyttaTill(v, topp, takt)
	niva := strconv.Itoa(w.djup.nivaFor(v.Y) + 1)
	l.loggaTill(nr, loggrad{Key: "logg_vagnen_upp", Vars: []string{"niva", niva}})
	l.kortUr(v, "gruvbanan_upp", kortrad{Text: d.Text("rad_niva", "niva", niva)})
	w.sikten(v, d)
}

// vevat ger hur långt vinschen vandraren vevar har kommit, 0–1, och 0 när
// hen inte vevar.
func (l *lobby) vevat(v *vandrare) float64 {
	if v.Vevar == nil {
		return 0
	}
	alla := max(1, l.data.takter(l.data.Djupet.Gruvbanan.Vevning))
	return float64(l.vand.lage(v.Vevar.Bana).Vevat) / float64(alla)
}

// banornasTakt låter vagnarna som har släppts från ändstationerna komma
// ner med ett dån.
func (l *lobby) banornasTakt(takt int) {
	w := l.vand
	for k, lage := range w.Banor {
		if lage.Slapps == 0 || takt < lage.Slapps {
			continue
		}
		lage.Slapps, lage.Nere, lage.Vevat = 0, true, 0
		var c [2]int
		if _, err := fmt.Sscanf(k, "%d,%d", &c[0], &c[1]); err != nil {
			continue
		}
		if s, ok := w.djup.stationen(c); ok {
			w.ljudet = append(w.ljudet, skrammel{s.P, l.data.Djupet.Gruvbanan.Ljud})
			for nr, v := range w.vandrare() {
				if !v.Uppe && !v.Dod && avstand([2]int{v.X, v.Y}, s.P) <= 2*w.djup.n {
					l.loggaTill(nr, loggrad{Key: "logg_vagnen_nere"})
				}
			}
		}
	}
}

// banrutor ger nedfarten och ändstationerna i chunken (cx, cy), x och y i
// chunken.
func (dj *Djup) banrutor(cx, cy int) [][2]int {
	var ut [][2]int
	if b := dj.Chunk(cx, cy).Bana; b != nil {
		ut = append(ut, [2]int{b.X, b.Y})
	}
	for _, s := range dj.stationer(cx, cy) {
		ut = append(ut, [2]int{s.P[0] - cx*dj.n, s.P[1] - cy*dj.n})
	}
	return ut
}

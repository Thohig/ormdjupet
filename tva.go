package main

// Det som kräver två (docs/motet.md, steg 2): delar i djupet som ingen
// klarar ensam. Generatorn lägger dem i chunkarna nära linjen mellan
// ingångarna, en i några av dem, med det bästa innehållet bakom sig:
//
//   - det tunga gallret, som står öppet så länge någon står på plattan
//     framför, med en kammare och en kista bakom;
//   - de dubbla spakarna, utom synhåll för varandra, som öppnar en
//     skattkammare med en kista för var och en när båda dras inom några
//     sekunder, av två;
//   - tvillingkistan, som bara öppnas när båda står vid den, och ger var
//     och en sitt eget.
//
// Kamrarna grävs in i berget bakom en mur, så att ingen av dem stänger en
// väg. Portarna med galler (rutaGaller) får också en sida: F från den
// olåsta sidan drar regeln åt sidan och öppnar gallret för båda.
//
// Det som öppnas sparas i bilden (vandring.Tva och Oppnade) och syns för
// båda.

import (
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"

	"djupet/grund"
)

// rutaTungt är ett tungt galler som är nere. Det går inte att gå igenom,
// men man ser genom det.
const rutaTungt byte = '+'

// Sorterna av det som kräver två.
const (
	tvaPlatta   = "platta"
	tvaSpakar   = "spakar"
	tvaTvilling = "tvilling"
)

// tvaSorter är sorterna i en fast ordning, så att samma frö ger samma.
var tvaSorter = []string{tvaPlatta, tvaSpakar, tvaTvilling}

// Tvadata är siffrorna ur data/tva.json.
type Tvadata struct {
	// Chans är chansen att en chunk nära linjen mellan ingångarna får
	// något, och Linjen hur många chunks från linjen det räknas som nära.
	Chans  float64            `json:"chans"`
	Linjen float64            `json:"linjen"`
	Sorter map[string]float64 `json:"sorter"`
	// Kammare är kammarens bredd och djup inuti, från minst till mest.
	Kammare [2]int `json:"kammare"`
	// Platta är hur många steg från gallret plattan ligger, och Spakar hur
	// många steg isär spakarna är.
	Platta [2]int `json:"platta"`
	Spakar [2]int `json:"spakar"`
	// SpakSek är hur många sekunder den andra spaken har på sig, och Hora
	// hur många rutor bort den andra hör en spak.
	SpakSek float64 `json:"spakar_sekunder"`
	Hora    int     `json:"hora"`
	// Guld är faktorn på guldet i kistorna bakom gallren, och Foremal
	// chansen att de har ett föremål.
	Guld    float64 `json:"guld"`
	Foremal float64 `json:"foremal"`
	// Tvilling är guldet och chansen till ett föremål för var och en ur
	// tvillingkistan.
	Tvilling struct {
		Guld    float64 `json:"guld"`
		Foremal float64 `json:"foremal"`
	} `json:"tvilling"`
}

func (d *Tvadata) kontrollera(k *grund.Kontroll) {
	const fil = "tva.json"
	if d.Chans < 0 || d.Chans > 1 || d.Linjen < 0 || d.Linjen > 5 {
		k.Fel(fil, "chans ska vara 0–1 och linjen 0–5")
	}
	summa := 0.0
	for namn, v := range d.Sorter {
		if !slices.Contains(tvaSorter, namn) || v < 0 {
			k.Fel(fil, "sorter: %q är ingen sort, eller har en vikt under 0", namn)
		}
		summa += v
	}
	if summa <= 0 {
		k.Fel(fil, "sorter: minst en sort behöver en vikt över 0")
	}
	if d.Kammare[0] < 3 || d.Kammare[1] < d.Kammare[0] || d.Kammare[1] > 6 {
		k.Fel(fil, "kammare ska vara två tal 3–6, det minsta först (%v)", d.Kammare)
	}
	if d.Platta[0] < 2 || d.Platta[1] < d.Platta[0] || d.Platta[1] > 10 {
		k.Fel(fil, "platta ska vara två tal 2–10, det minsta först (%v)", d.Platta)
	}
	if d.Spakar[0] < 3 || d.Spakar[1] < d.Spakar[0] || d.Spakar[1] > 30 {
		k.Fel(fil, "spakar ska vara två tal 3–30, det minsta först (%v)", d.Spakar)
	}
	if d.SpakSek < 2 || d.SpakSek > 120 || d.Hora < 0 || d.Hora > 200 {
		k.Fel(fil, "spakar_sekunder ska vara 2–120 och hora 0–200")
	}
	if d.Guld < 1 || d.Guld > 10 || d.Foremal < 0 || d.Foremal > 1 || d.Tvilling.Guld < 0 || d.Tvilling.Guld > 10 || d.Tvilling.Foremal < 0 || d.Tvilling.Foremal > 1 {
		k.Fel(fil, "guld ska vara 1–10, tvilling.guld 0–10 och chanserna till föremål 0–1")
	}
}

// ChunkTva är det som kräver två i en chunk. X och Y är gallret, eller
// tvillingkistan, i chunken.
type ChunkTva struct {
	Sort string `json:"sort"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	// Kammare är rummet bakom gallret, x0, y0, x1 och y1 i chunken.
	Kammare [4]int `json:"kammare,omitzero"`
	// Platta är plattan framför det tunga gallret, och Spakar de två
	// spakarna.
	Platta [2]int   `json:"platta,omitzero"`
	Spakar [][2]int `json:"spakar,omitempty"`
}

// tvalage är det som har hänt vid en del: om den är öppnad, och när och av
// vem (platsen + 1) spakarna drogs.
type tvalage struct {
	Oppen bool   `json:"oppen,omitempty"`
	Drogs [2]int `json:"drogs,omitzero"`
	Av    [2]int `json:"av,omitzero"`
}

// naraLinjen är sant när chunken ligger nära linjen mellan ingångarnas
// chunks, men inte är någon av dem.
func (dj *Djup) naraLinjen(cx, cy int, radie float64) bool {
	if dj.arIngang(cx, cy) {
		return false
	}
	ax, ay := float64(dj.ingangX[0]), float64(dj.ingangY[0])
	bx, by := float64(dj.ingangX[1]), float64(dj.ingangY[1])
	px, py := float64(cx), float64(cy)
	dx, dy := bx-ax, by-ay
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = min(1, max(0, ((px-ax)*dx+(py-ay)*dy)/l))
	}
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy)) <= radie+0.01
}

// lottaTva lägger kanske något som kräver två i chunken, med en egen
// slump. Det gräver kamrarna och ställer kistorna; dekoren och kistornas
// rutor kommer tillbaka.
func (dj *Djup) lottaTva(b *bygget) (*ChunkTva, []ChunkDekor, [][2]int) {
	d := dj.tva
	if d == nil || !dj.naraLinjen(b.cx, b.cy, d.Linjen) {
		return nil, nil, nil
	}
	r := dj.slump(delTva, int64(b.cx), int64(b.cy))
	if r.Float64() >= d.Chans {
		return nil, nil, nil
	}
	vikter := map[string]float64{}
	for _, s := range tvaSorter {
		vikter[s] = d.Sorter[s]
	}
	switch lottaNamn(r, vikter) {
	case tvaPlatta:
		return dj.lagPlatta(b, r)
	case tvaSpakar:
		return dj.lagSpakar(b, r)
	case tvaTvilling:
		return dj.lagTvilling(b, r)
	}
	return nil, nil, nil
}

// ledig är sant för en golvruta där generatorn får lägga något eget.
func (b *bygget) ledig(x, y int) bool {
	return x >= 2 && y >= 2 && x < b.n-2 && y < b.n-2 && b.at(x, y) == rutaGolv &&
		!b.skyddad(x, y) && !b.harKista(x, y) && !b.rollRuta(x, y)
}

// skydda markerar rutan som upptagen, så att resten av generatorn inte
// lägger något där.
func (b *bygget) skydda(x, y int) {
	if b.skydd == nil {
		b.skydd = make([]bool, b.n*b.n)
	}
	if x >= 0 && y >= 0 && x < b.n && y < b.n {
		b.skydd[y*b.n+x] = true
	}
}

// kammare är en kammare som går att gräva: golvet framför, gallret, hållet
// in och storleken.
type kammare struct {
	fram, galler [2]int
	in, sida     [2]int
	w, h         int
}

// ruta ger kammarens ruta på djupet k (0 är gallret) och sidan j (0 är mitt
// för gallret).
func (k kammare) ruta(djup, j int) [2]int {
	return [2]int{k.galler[0] + k.in[0]*djup + k.sida[0]*j, k.galler[1] + k.in[1]*djup + k.sida[1]*j}
}

// hittaKammare letar efter ett ställe där en kammare w × h kan grävas in i
// berget, bakom en mur med golv framför, och lottar ett.
func (dj *Djup) hittaKammare(b *bygget, r *rand.Rand, w, h int) (kammare, bool) {
	var alla []kammare
	a := w / 2
	for y := 2; y < b.n-2; y++ {
		for x := 2; x < b.n-2; x++ {
			if !b.ledig(x, y) {
				continue
			}
			for _, in := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
				k := kammare{fram: [2]int{x, y}, galler: [2]int{x + in[0], y + in[1]}, in: in, sida: [2]int{abs(in[1]), abs(in[0])}, w: w, h: h}
				ok := true
				for djup := 0; djup <= h+1 && ok; djup++ {
					for j := -a - 1; j <= w-a && ok; j++ {
						q := k.ruta(djup, j)
						ok = b.inne(q[0], q[1]) && b.at(q[0], q[1]) == rutaVagg && !b.skyddad(q[0], q[1])
					}
				}
				if ok {
					alla = append(alla, k)
				}
			}
		}
	}
	if len(alla) == 0 {
		return kammare{}, false
	}
	return alla[r.IntN(len(alla))], true
}

// grav gräver kammaren, sätter det tunga gallret och skyddar allt.
func (k kammare) grav(b *bygget) [4]int {
	a := k.w / 2
	x0, y0, x1, y1 := b.n, b.n, -1, -1
	for djup := 0; djup <= k.h+1; djup++ {
		for j := -a - 1; j <= k.w-a; j++ {
			q := k.ruta(djup, j)
			b.skydda(q[0], q[1])
			if djup >= 1 && djup <= k.h && j >= -a && j < k.w-a {
				b.satt(q[0], q[1], rutaGolv)
				x0, y0, x1, y1 = min(x0, q[0]), min(y0, q[1]), max(x1, q[0]), max(y1, q[1])
			}
		}
	}
	b.satt(k.galler[0], k.galler[1], rutaTungt)
	b.skydda(k.fram[0], k.fram[1])
	return [4]int{x0, y0, x1, y1}
}

// stegFran ger hur många steg varje golvruta i chunken är från p, utan att
// gå ut ur den.
func (b *bygget) stegFran(p [2]int) map[[2]int]int {
	avst := map[[2]int]int{p: 0}
	ko := [][2]int{p}
	for len(ko) > 0 {
		q := ko[0]
		ko = ko[1:]
		for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			s := [2]int{q[0] + h[0], q[1] + h[1]}
			if _, sett := avst[s]; sett || !b.inne(s[0], s[1]) || !gangbar(b.at(s[0], s[1])) {
				continue
			}
			avst[s] = avst[q] + 1
			ko = append(ko, s)
		}
	}
	return avst
}

// lediga ger de lediga rutorna som är inom stegen från en sökning, i en fast
// ordning.
func (b *bygget) lediga(avst map[[2]int]int, steg [2]int, ok func([2]int) bool) [][2]int {
	var ut [][2]int
	for y := 0; y < b.n; y++ {
		for x := 0; x < b.n; x++ {
			p := [2]int{x, y}
			if s, finns := avst[p]; finns && s >= steg[0] && s <= steg[1] && b.ledig(x, y) && (ok == nil || ok(p)) {
				ut = append(ut, p)
			}
		}
	}
	return ut
}

// friSikt är sant när inget skymmer mellan a och b i chunken.
func (b *bygget) friSikt(a, c [2]int) bool {
	dx, dy := c[0]-a[0], c[1]-a[1]
	steg := max(abs(dx), abs(dy))
	for i := 1; i < steg; i++ {
		x := a[0] + int(math.Round(float64(dx*i)/float64(steg)))
		y := a[1] + int(math.Round(float64(dy*i)/float64(steg)))
		if skymmer(b.at(x, y)) {
			return false
		}
	}
	return true
}

// tvaKista ställer en kista bakom ett galler, med mer guld.
func (dj *Djup) tvaKista(b *bygget, q [2]int) {
	dj.kistaMedGuld(b, q[0], q[1], dj.tva.Guld)
}

// lagPlatta gräver en kammare med ett tungt galler och en kista, och lägger
// plattan några steg från gallret.
func (dj *Djup) lagPlatta(b *bygget, r *rand.Rand) (*ChunkTva, []ChunkDekor, [][2]int) {
	d := dj.tva
	k, ok := dj.hittaKammare(b, r, mellan(r, d.Kammare), mellan(r, [2]int{2, max(2, d.Kammare[0]-1)}))
	if !ok {
		return nil, nil, nil
	}
	plattor := b.lediga(b.stegFran(k.fram), d.Platta, nil)
	if len(plattor) == 0 {
		return nil, nil, nil
	}
	p := plattor[r.IntN(len(plattor))]
	rum := k.grav(b)
	b.skydda(p[0], p[1])
	kista := k.ruta(k.h, 0)
	dj.tvaKista(b, kista)
	t := &ChunkTva{Sort: tvaPlatta, X: k.galler[0], Y: k.galler[1], Kammare: rum, Platta: p}
	return t, []ChunkDekor{{X: p[0], Y: p[1], Typ: "platta"}}, [][2]int{kista}
}

// lagSpakar gräver en skattkammare med två kistor bakom ett tungt galler,
// och ställer två spakar som inte ser varandra.
func (dj *Djup) lagSpakar(b *bygget, r *rand.Rand) (*ChunkTva, []ChunkDekor, [][2]int) {
	d := dj.tva
	k, ok := dj.hittaKammare(b, r, mellan(r, [2]int{max(3, d.Kammare[0]), d.Kammare[1]}), mellan(r, [2]int{2, max(2, d.Kammare[0]-1)}))
	if !ok {
		return nil, nil, nil
	}
	forsta := b.lediga(b.stegFran(k.fram), [2]int{1, 4}, func(p [2]int) bool { return p != k.fram })
	if len(forsta) == 0 {
		return nil, nil, nil
	}
	s1 := forsta[r.IntN(len(forsta))]
	andra := b.lediga(b.stegFran(s1), d.Spakar, func(p [2]int) bool {
		return !b.friSikt(s1, p) && avstand(p, k.fram) > 1
	})
	if len(andra) == 0 {
		return nil, nil, nil
	}
	s2 := andra[r.IntN(len(andra))]
	rum := k.grav(b)
	for _, s := range [][2]int{s1, s2} {
		b.skydda(s[0], s[1])
	}
	a := k.w / 2
	kistor := [][2]int{k.ruta(k.h, -a), k.ruta(k.h, k.w-1-a)}
	for _, q := range kistor {
		dj.tvaKista(b, q)
	}
	t := &ChunkTva{Sort: tvaSpakar, X: k.galler[0], Y: k.galler[1], Kammare: rum, Spakar: [][2]int{s1, s2}}
	dekor := []ChunkDekor{{X: s1[0], Y: s1[1], Typ: "dubbelspak"}, {X: s2[0], Y: s2[1], Typ: "dubbelspak"}}
	return t, dekor, kistor
}

// lagTvilling ställer tvillingkistan på en golvruta med plats runt om, så
// att två kan stå vid den.
func (dj *Djup) lagTvilling(b *bygget, r *rand.Rand) (*ChunkTva, []ChunkDekor, [][2]int) {
	var alla [][2]int
	for y := 2; y < b.n-2; y++ {
		for x := 2; x < b.n-2; x++ {
			if !b.ledig(x, y) {
				continue
			}
			golv := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if (dx != 0 || dy != 0) && b.at(x+dx, y+dy) == rutaGolv {
						golv++
					}
				}
			}
			if golv >= 7 {
				alla = append(alla, [2]int{x, y})
			}
		}
	}
	if len(alla) == 0 {
		return nil, nil, nil
	}
	p := alla[r.IntN(len(alla))]
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			b.skydda(p[0]+dx, p[1]+dy)
		}
	}
	return &ChunkTva{Sort: tvaTvilling, X: p[0], Y: p[1]}, []ChunkDekor{{X: p[0], Y: p[1], Typ: "tvillingkista"}}, nil
}

// tvaForemal ger kistorna bakom gallren ett föremål oftare, ur en egen
// slump.
func (dj *Djup) tvaForemal(c *Chunk, kistor [][2]int) {
	f, d := dj.foremal, dj.tva
	if f == nil || d == nil || len(kistor) == 0 {
		return
	}
	r := dj.slump(delTva, int64(c.CX), int64(c.CY), 1)
	for i, k := range c.Kistor {
		if i < len(c.KistForemal) && slices.Contains(kistor, [2]int{k[0], k[1]}) && c.KistForemal[i] == "" && r.Float64() < d.Foremal {
			c.KistForemal[i] = lottaForemal(f.Typer, dj.Avstand(c.CX, c.CY), c.Tema, r)
		}
	}
}

// gallerSida ger sidan av porten med galler på rutan q som regeln sitter
// på: 0 för norr eller väster, 1 för söder eller öster. Alla galler längs
// samma kant har samma sida.
func (dj *Djup) gallerSida(q [2]int) int {
	n := dj.n
	cx, cy := golvdiv(q[0], n), golvdiv(q[1], n)
	kant := int64(0)
	if q[0]-cx*n == 0 {
		kant = 1
	}
	return dj.slump(delGaller, int64(cx), int64(cy), kant).IntN(2)
}

// gallerKant är sant när gallret på q sitter i en kant i väster, så att
// sidorna är väster och öster.
func (dj *Djup) gallerKant(q [2]int) bool {
	return q[0]-golvdiv(q[0], dj.n)*dj.n == 0
}

// tvaIChunkar går igenom det som kräver två i chunkarna runt p, med rutorna
// i hela djupet.
func (w *vandring) tvaIChunkar(p [2]int, f func(t *ChunkTva, ox, oy int) bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			c := dj.Chunk(bx, by)
			if c.Tva != nil && !f(c.Tva, bx*n, by*n) {
				return
			}
		}
	}
}

// tvaLage ger läget för delen med gallret eller kistan på q.
func (w *vandring) tvaLage(q [2]int) *tvalage {
	if w.Tva == nil {
		w.Tva = map[string]*tvalage{}
	}
	k := chunkNyckel(q[0], q[1])
	if w.Tva[k] == nil {
		w.Tva[k] = &tvalage{}
	}
	return w.Tva[k]
}

// tvaOppen är sant när delen på q är öppnad.
func (w *vandring) tvaOppen(q [2]int) bool {
	s := w.Tva[chunkNyckel(q[0], q[1])]
	return s != nil && s.Oppen
}

// tvaTa gör det F gör vid det som kräver två: drar i en spak, öppnar
// tvillingkistan med den andra, eller säger varför gallret inte går upp.
// Svarar sant när vandraren stod vid något.
func (l *lobby) tvaTa(k *grund.Kvall, p *grund.Plats, v *vandrare) bool {
	w := l.vand
	har := [2]int{v.X, v.Y}
	gjort := false
	w.tvaIChunkar(har, func(t *ChunkTva, ox, oy int) bool {
		q := [2]int{ox + t.X, oy + t.Y}
		switch t.Sort {
		case tvaSpakar:
			for i, s := range t.Spakar {
				if avstand([2]int{ox + s[0], oy + s[1]}, har) <= 1 && !w.tvaOppen(q) {
					l.dra(k, p.Nr, v, t, ox, oy, i)
					gjort = true
					return false
				}
			}
		case tvaTvilling:
			if avstand(q, har) <= 1 && !w.tvaOppen(q) {
				l.tvillingkistan(k, p, v, q)
				gjort = true
				return false
			}
		}
		if t.Sort != tvaTvilling && avstand(q, har) == 1 && w.djup.Ruta(q[0], q[1]) == rutaTungt {
			l.svara(p, v, k.Takt(), "logg_tungt_"+t.Sort)
			gjort = true
			return false
		}
		return true
	})
	return gjort
}

// dra drar spak i, och öppnar skattkammaren när den andra spaken drogs av
// någon annan nyss.
func (l *lobby) dra(k *grund.Kvall, nr int, v *vandrare, t *ChunkTva, ox, oy, i int) {
	w := l.vand
	d := l.data
	takt := k.Takt()
	q := [2]int{ox + t.X, oy + t.Y}
	s := w.tvaLage(q)
	fonster := d.takter(d.Tva.SpakSek)
	if s.Drogs[i] > 0 && takt-s.Drogs[i] <= fonster {
		l.loggaTill(nr, loggrad{Key: "logg_spak_nere"})
		return
	}
	s.Drogs[i], s.Av[i] = takt, nr+1
	l.skickaChunkIgen(q)
	j := 1 - i
	egen, annan := [2]int{ox + t.Spakar[i][0], oy + t.Spakar[i][1]}, [2]int{ox + t.Spakar[j][0], oy + t.Spakar[j][1]}
	if s.Drogs[j] > 0 && takt-s.Drogs[j] <= fonster && s.Av[j] != nr+1 {
		s.Oppen = true
		w.Oppnade = append(w.Oppnade, q)
		w.djup.oppna(q)
		for m, a := range w.vandrare() {
			if a.Uppe || a.Dod {
				continue
			}
			if m == nr || m+1 == s.Av[j] || avstand([2]int{a.X, a.Y}, q) <= d.Tva.Hora {
				tvaLjud(a, "ras", q, takt)
				l.loggaTill(m, loggrad{Key: "logg_skattkammaren"})
				l.kortUr(a, "skattkammaren")
			}
		}
		return
	}
	hall := vaderstreck(annan[0]-v.X, annan[1]-v.Y)
	tvaLjud(v, "kedja", annan, takt)
	if s.Drogs[j] > 0 && takt-s.Drogs[j] <= fonster {
		// Samma hand på båda spakarna räcker inte.
		l.loggaTill(nr, loggrad{Key: "logg_spak_samma"})
		return
	}
	l.loggaTill(nr, loggrad{Key: "logg_spak_dragen", Vars: []string{"hall", d.Text(nyckel("hall_", hall))}})
	l.kortUr(v, "spaken")
	// Den andra hör kedjan genom väggarna, om hen inte ser spaken.
	for m, a := range w.vandrare() {
		if m == nr || a.Uppe || a.Dod || a.ser(egen[0], egen[1]) || avstand([2]int{a.X, a.Y}, egen) > d.Tva.Hora {
			continue
		}
		tvaLjud(a, "kedja", egen, takt)
		l.loggaTill(m, loggrad{Key: "logg_spak_andra", Vars: []string{"hall", d.Text(nyckel("hall_", vaderstreck(egen[0]-a.X, egen[1]-a.Y)))}})
	}
}

// tvaLjud låter vandraren höra ljudet från p.
func tvaLjud(a *vandrare, sort string, p [2]int, takt int) {
	dx, dy := max(-12, min(12, p[0]-a.X)), max(-12, min(12, p[1]-a.Y))
	a.ljud = append(a.ljud, ljudvy{sort, takt, 0.7, dx, dy})
	if len(a.ljud) > 6 {
		a.ljud = a.ljud[len(a.ljud)-6:]
	}
}

// tvillingkistan öppnar tvillingkistan på q när någon annan står vid den
// också. Var och en får sitt eget guld och kanske ett föremål, ur en egen
// slump.
func (l *lobby) tvillingkistan(k *grund.Kvall, p *grund.Plats, v *vandrare, q [2]int) {
	w := l.vand
	d := l.data
	var vid []int
	for m, a := range w.vandrare() {
		if !a.Uppe && !a.Dod && avstand([2]int{a.X, a.Y}, q) <= 1 {
			vid = append(vid, m)
		}
	}
	if len(vid) < 2 {
		l.svara(p, v, k.Takt(), "logg_tvilling_ensam")
		return
	}
	w.tvaLage(q).Oppen = true
	l.skickaChunkIgen(q)
	s := d.Skatter
	n := w.djup.n
	cx, cy := golvdiv(q[0], n), golvdiv(q[1], n)
	avst := w.djup.Avstand(cx, cy)
	for _, m := range vid {
		a := w.V[m]
		r := taktslump(k, slumpTva, int64(m))
		guld := d.Tva.Tvilling.Guld * (s.GuldBas + s.GuldPerChunkBort*float64(avst)) * (1 + s.GuldSlump*(2*r.Float64()-1))
		g := max(1, int(guld*d.varde(a, "kistguld", 1)))
		a.Guld += g
		l.loggaTill(m, loggrad{Key: "logg_tvillingkistan"})
		rader := []kortrad{l.radGuld(a, g)}
		if r.Float64() < d.Tva.Tvilling.Foremal {
			if typ := lottaForemal(d.Foremal.Typer, avst, w.djup.Chunk(cx, cy).Tema, r); typ != "" {
				f := w.nyttForemal(typ)
				f.X, f.Y = nyttLage(len(a.Ryggsack))
				a.Ryggsack = append(a.Ryggsack, f)
				if t := d.foremalstyp(typ); t != nil {
					rader = append(rader, kortrad{Text: t.Namn})
					l.loggaTill(m, loggrad{Key: "logg_tvilling_foremal", Vars: []string{"sak", t.Namn}})
				}
			}
		}
		l.kortUr(a, "tvillingkistan", rader...)
	}
}

// tvaTakt lyfter och sänker de tunga gallren vid plattorna efter vem som
// står där, och låter spakarna gå tillbaka när tiden har gått.
func (l *lobby) tvaTakt(k *grund.Kvall) {
	w := l.vand
	dj := w.djup
	takt := k.Takt()
	sedda := map[[2]int]bool{}
	for _, v := range w.vandrare() {
		w.tvaIChunkar([2]int{v.X, v.Y}, func(t *ChunkTva, ox, oy int) bool {
			q := [2]int{ox + t.X, oy + t.Y}
			if t.Sort != tvaPlatta || sedda[q] {
				return true
			}
			sedda[q] = true
			oppet := false
			for _, a := range w.vandrare() {
				if a.Uppe || a.Dod {
					continue
				}
				x, y := a.X-ox, a.Y-oy
				pa := [2]int{x, y} == t.Platta || [2]int{a.X, a.Y} == q ||
					x >= t.Kammare[0] && y >= t.Kammare[1] && x <= t.Kammare[2] && y <= t.Kammare[3]
				oppet = oppet || pa
			}
			ruta := dj.Ruta(q[0], q[1])
			switch {
			case oppet && ruta == rutaTungt:
				dj.sattRuta(q, rutaGolv)
				l.skickaChunkIgen(q)
				for m, a := range w.vandrare() {
					if !a.Uppe && !a.Dod && [2]int{a.X - ox, a.Y - oy} == t.Platta {
						l.loggaTill(m, loggrad{Key: "logg_platta"})
						if s := w.tvaLage(q); !s.Oppen {
							s.Oppen = true // första gången kommer kortet
							l.kortUr(a, "tunga_gallret")
						}
					}
				}
			case !oppet && ruta == rutaGolv:
				dj.sattRuta(q, rutaTungt)
				l.skickaChunkIgen(q)
			}
			return true
		})
	}
	// Spakarna som drogs för länge sedan går tillbaka upp.
	fonster := l.data.takter(l.data.Tva.SpakSek)
	for _, nyckel := range slices.Sorted(maps.Keys(w.Tva)) {
		s := w.Tva[nyckel]
		if s.Oppen {
			continue
		}
		for i := range s.Drogs {
			if s.Drogs[i] > 0 && takt-s.Drogs[i] > fonster {
				s.Drogs[i] = 0
				if q, ok := tolkaRuta(nyckel); ok {
					l.skickaChunkIgen(q)
				}
				if s.Av[i] > 0 {
					l.loggaTill(s.Av[i]-1, loggrad{Key: "logg_spak_upp"})
				}
			}
		}
	}
}

// tolkaRuta läser en ruta skriven med chunkNyckel.
func tolkaRuta(s string) ([2]int, bool) {
	for i := range len(s) {
		if s[i] == ',' {
			x, e1 := strconv.Atoi(s[:i])
			y, e2 := strconv.Atoi(s[i+1:])
			return [2]int{x, y}, e1 == nil && e2 == nil
		}
	}
	return [2]int{}, false
}

// sattRuta ändrar rutan i chunken. Det tunga gallret skymmer inte, så
// ljuset behöver inte räknas om.
func (dj *Djup) sattRuta(q [2]int, r byte) {
	n := dj.n
	cx, cy := golvdiv(q[0], n), golvdiv(q[1], n)
	dj.Chunk(cx, cy).Rutor[(q[1]-cy*n)*n+(q[0]-cx*n)] = r
}

// regeln öppnar porten med galler bredvid vandraren när hen står på den
// olåsta sidan: regeln dras åt sidan och gallret går upp för båda. På fel
// sida får hen veta vilken sida som går, om dyrkarna inte tar det.
func (l *lobby) regeln(k *grund.Kvall, p *grund.Plats, v *vandrare) bool {
	w := l.vand
	dj := w.djup
	for _, h := range [][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		q := [2]int{v.X + h[0], v.Y + h[1]}
		if dj.Ruta(q[0], q[1]) != rutaGaller {
			continue
		}
		vast := dj.gallerKant(q)
		// Sidan vandraren står på: 0 för norr eller väster.
		sida := boolInt(v.Y > q[1])
		if vast {
			sida = boolInt(v.X > q[0])
		}
		if (vast && h[0] == 0) || (!vast && h[1] == 0) {
			continue // bredvid gallret längs kanten, inte framför
		}
		oppen := dj.gallerSida(q)
		if sida != oppen {
			if l.borjaDyrka(p.Nr, v, k.Takt()) {
				return true
			}
			hall := map[[2]bool]string{{false, false}: "n", {false, true}: "s", {true, false}: "v", {true, true}: "o"}[[2]bool{vast, oppen == 1}]
			if !p.AIStyr() && (v.SvarTakt == 0 || k.Takt()-v.SvarTakt >= l.data.takter(l.data.Takt.SvarSek)) {
				v.SvarTakt = k.Takt()
				l.loggaTill(p.Nr, loggrad{Key: "logg_regel_last", Vars: []string{"hall", l.data.Text(nyckel("hall_", hall))}})
			}
			return true
		}
		// Hela porten går upp, längs kanten åt båda hållen.
		langs := [2]int{1, 0}
		if vast {
			langs = [2]int{0, 1}
		}
		portar := [][2]int{q}
		for _, rikt := range []int{-1, 1} {
			for s := q; ; {
				s = [2]int{s[0] + langs[0]*rikt, s[1] + langs[1]*rikt}
				if dj.Ruta(s[0], s[1]) != rutaGaller {
					break
				}
				portar = append(portar, s)
			}
		}
		for _, s := range portar {
			w.Oppnade = append(w.Oppnade, s)
			dj.oppna(s)
		}
		l.skickaChunkIgen(q)
		l.loggaTill(p.Nr, loggrad{Key: "logg_regel_upp"})
		l.kortUr(v, "regeln")
		return true
	}
	return false
}

// tvaDekor ger chunkens dekor som sidan ritar den: en öppnad tvillingkista
// och en dragen spak syns som det.
func (w *vandring) tvaDekor(c *Chunk) []ChunkDekor {
	t := c.Tva
	if t == nil {
		return c.Dekor
	}
	n := w.djup.n
	q := [2]int{c.CX*n + t.X, c.CY*n + t.Y}
	s := w.Tva[chunkNyckel(q[0], q[1])]
	if s == nil {
		return c.Dekor
	}
	ut := slices.Clone(c.Dekor)
	for i, d := range ut {
		switch {
		case d.Typ == "tvillingkista" && s.Oppen && d.X == t.X && d.Y == t.Y:
			ut[i].Typ = "tvillingkista_oppen"
		case d.Typ == "dubbelspak":
			for j, sp := range t.Spakar {
				if sp == [2]int{d.X, d.Y} && (s.Oppen || s.Drogs[j] > 0) {
					ut[i].Typ = "dubbelspak_nere"
				}
			}
		}
	}
	return ut
}

// gallervy ger portarna med galler i chunken och sidan regeln sitter på,
// så att sidan kan rita den: x och y i chunken, och 0 för norr eller väster.
func (dj *Djup) gallervy(c *Chunk) [][3]int {
	var ut [][3]int
	n := dj.n
	for i, r := range c.Rutor {
		if r == rutaGaller {
			x, y := i%n, i/n
			ut = append(ut, [3]int{x, y, dj.gallerSida([2]int{c.CX*n + x, c.CY*n + y})})
		}
	}
	return ut
}

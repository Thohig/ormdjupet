package main

// Sikten (docs/sikten.md): var och en ser det den har fri sikt till som
// antingen ligger inom den egna facklans radie eller är upplyst av en
// väggfackla, aldrig längre än sikt_max rutor. Det man har sett minns man,
// som en bitmask per chunk. Murar, gömda portar och ras skymmer;
// gallren gör det inte.
//
// Sikten räknas med skuggkastning på rutnätet, åtta oktanter, och bara när
// vandraren har flyttat sig eller ljuset har ändrats.

import (
	"encoding/base64"
	"strconv"
	"strings"

	"djupet/grund"
)

// Siktdata är siffrorna ur data/sikten.json.
type Siktdata struct {
	Brinntid        float64 `json:"brinntid"`
	SlocknarSista   float64 `json:"slocknar_sista"`
	Radie           int     `json:"radie"`
	RadieSlocknande int     `json:"radie_slocknande"`
	RadieSlocknad   int     `json:"radie_slocknad"`
	FacklorMax      int     `json:"facklor_max"`
	VaggfacklaRadie int     `json:"vaggfackla_radie"`
	SiktMax         int     `json:"sikt_max"`
}

func (d *Siktdata) kontrollera(k *grund.Kontroll) {
	const fil = "sikten.json"
	if d.Brinntid < 10 || d.Brinntid > 3600 {
		k.Fel(fil, "brinntid ska vara 10–3600 sekunder (%g)", d.Brinntid)
	}
	if d.SlocknarSista < 0 || d.SlocknarSista > d.Brinntid {
		k.Fel(fil, "slocknar_sista ska vara 0 till brinntid (%g)", d.SlocknarSista)
	}
	if !(d.RadieSlocknad >= 0 && d.RadieSlocknad <= d.RadieSlocknande && d.RadieSlocknande <= d.Radie && d.Radie <= d.SiktMax) {
		k.Fel(fil, "radierna ska växa: radie_slocknad ≤ radie_slocknande ≤ radie ≤ sikt_max")
	}
	if d.SiktMax < 2 || d.SiktMax > 40 {
		k.Fel(fil, "sikt_max ska vara 2–40 (%d)", d.SiktMax)
	}
	if d.VaggfacklaRadie < 1 || d.VaggfacklaRadie > 12 {
		k.Fel(fil, "vaggfackla_radie ska vara 1–12 (%d)", d.VaggfacklaRadie)
	}
	if d.FacklorMax < 0 || d.FacklorMax > 9 {
		k.Fel(fil, "facklor_max ska vara 0–9 (%d)", d.FacklorMax)
	}
}

// skymmer är sant för en ruta man inte ser igenom.
func skymmer(r byte) bool { return r == rutaVagg || r == rutaDold || r == rutaRas }

// oktanterna: hur en oktants rader och kolumner vänds till x och y.
var oktanter = [4][8]int{
	{1, 0, 0, -1, -1, 0, 0, 1},
	{0, 1, -1, 0, 0, -1, 1, 0},
	{0, 1, 1, 0, 0, -1, -1, 0},
	{1, 0, 0, 1, -1, 0, 0, -1},
}

// synfalt anropar ser för varje ruta med fri sikt från (ox, oy) inom
// radie rutor, också murarna som skymmer.
func (dj *Djup) synfalt(ox, oy, radie int, ser func(x, y int)) {
	ser(ox, oy)
	for o := range 8 {
		dj.kasta(ox, oy, 1, 1, 0, radie, oktanter[0][o], oktanter[1][o], oktanter[2][o], oktanter[3][o], ser)
	}
}

// kasta går en oktant rad för rad och följer skuggorna rekursivt
// (skuggkastning).
func (dj *Djup) kasta(ox, oy, rad int, start, slut float64, radie, xx, xy, yx, yy int, ser func(x, y int)) {
	if start < slut {
		return
	}
	r2 := radie * radie
	for j := rad; j <= radie; j++ {
		dx, dy := -j-1, -j
		skymd := false
		nyStart := 0.0
		for dx <= 0 {
			dx++
			x, y := ox+dx*xx+dy*xy, oy+dx*yx+dy*yy
			vanster := (float64(dx) - 0.5) / (float64(dy) + 0.5)
			hoger := (float64(dx) + 0.5) / (float64(dy) - 0.5)
			if start < hoger {
				continue
			}
			if slut > vanster {
				break
			}
			if dx*dx+dy*dy <= r2 {
				ser(x, y)
			}
			vagg := skymmer(dj.Ruta(x, y))
			if skymd {
				if vagg {
					nyStart = hoger
					continue
				}
				skymd = false
				start = nyStart
			} else if vagg && j < radie {
				skymd = true
				dj.kasta(ox, oy, j+1, start, vanster, radie, xx, xy, yx, yy, ser)
				nyStart = hoger
			}
		}
		if skymd {
			break
		}
	}
}

// facklansRuta är rutan framför en väggfackla, där ljuset utgår och där man
// står för att ta den.
func facklansRuta(x, y, hall int) [2]int {
	if hall == facklaSoder {
		return [2]int{x, y + 1}
	}
	return [2]int{x + 1, y}
}

// ljusFran ger rutorna en väggfackla lyser upp, och sparar dem.
func (dj *Djup) ljusFran(x, y, hall int) map[[2]int]bool {
	k := [3]int{x, y, hall}
	if l, ok := dj.ljus[k]; ok {
		return l
	}
	l := map[[2]int]bool{{x, y}: true}
	f := facklansRuta(x, y, hall)
	dj.synfalt(f[0], f[1], dj.vaggfacklaRadie, func(a, b int) { l[[2]int{a, b}] = true })
	dj.ljus[k] = l
	return l
}

// skenFran ger rutorna ett sken lyser upp: det den lysande saken på muren
// (x, y) ser från rutan framför sig inom radien, eller en sak på golvet
// från sin egen ruta, och sparar dem.
func (dj *Djup) skenFran(x, y, hall, radie int, hog bool) map[[2]int]bool {
	k := [2]int{x, y}
	if l, ok := dj.sken[k]; ok {
		return l
	}
	l := map[[2]int]bool{}
	f := [2]int{x, y}
	if hog {
		f = facklansRuta(x, y, hall)
	}
	dj.synfalt(f[0], f[1], radie, func(a, b int) { l[[2]int{a, b}] = true })
	if dj.sken == nil {
		dj.sken = map[[2]int]map[[2]int]bool{}
	}
	dj.sken[k] = l
	return l
}

// iSken är sant när ett sken lyser upp rutan: lysande svampar och
// kristaller, som aldrig slocknar och inte går att ta.
func (dj *Djup) iSken(x, y int) bool {
	if dj.typer == nil {
		return false
	}
	n := dj.n
	// Ljusschaktet efter dånet (natten.go).
	if s, r := dj.schakt, dj.schaktSken; s != nil && r > 0 && abs(s[0]-x) <= r && abs(s[1]-y) <= r && dj.skenFran(s[0], s[1], 0, r, false)[[2]int{x, y}] {
		return true
	}
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			// Dagsljuset ner genom en uppgång (uppgangar.go).
			if u, r := dj.Chunk(bx, by).Uppgang, dj.d.Uppgangar.Sken; u != nil && r > 0 {
				ux, uy := bx*n+u.X, by*n+u.Y
				if abs(ux-x) <= r && abs(uy-y) <= r && dj.skenFran(ux, uy, 0, r, false)[[2]int{x, y}] {
					return true
				}
			}
			for _, d := range dj.Chunk(bx, by).Dekor {
				r := dj.typer[d.Typ].Lyser
				if r <= 0 {
					continue
				}
				dx, dy := bx*n+d.X, by*n+d.Y
				if abs(dx-x) > r+1 || abs(dy-y) > r+1 {
					continue
				}
				if dj.skenFran(dx, dy, d.Hall, r, d.Hog)[[2]int{x, y}] {
					return true
				}
			}
		}
	}
	return false
}

// upplyst är sant när en väggfackla som sitter kvar, eller ett sken,
// lyser upp rutan.
func (dj *Djup) upplyst(x, y int) bool {
	if dj.upplysta == nil || dj.upplystaFor != dj.ljusversion {
		dj.upplysta, dj.upplystaFor = map[[2]int]bool{}, dj.ljusversion
	}
	p := [2]int{x, y}
	if u, ok := dj.upplysta[p]; ok {
		return u
	}
	u := dj.upplystNu(x, y) || dj.iSken(x, y)
	dj.upplysta[p] = u
	return u
}

// upplystNu prövar rutan mot väggfacklorna runt den.
func (dj *Djup) upplystNu(x, y int) bool {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	r := dj.vaggfacklaRadie + 1
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Facklor {
				fx, fy := bx*n+f[0], by*n+f[1]
				if abs(fx-x) > r || abs(fy-y) > r || dj.borta[[2]int{fx, fy}] {
					continue
				}
				if dj.ljusFran(fx, fy, f[2])[[2]int{x, y}] {
					return true
				}
			}
		}
	}
	// Facklorna vandrarna har satt upp (sparen.go).
	for p := range dj.uppsatta {
		if abs(p[0]-x) <= r && abs(p[1]-y) <= r && dj.ljusFran(p[0], p[1], dj.uppsattHall[p])[[2]int{x, y}] {
			return true
		}
	}
	return false
}

// sikt är det en vandrare ser just nu. Den sparas inte; den räknas igen
// när den behövs.
type sikt struct {
	nyckel [4]int          // läget, radien och ljusets version den räknades för
	fri    map[[2]int]bool // fri sikt inom sikt_max
	ser    map[[2]int]bool // det vandraren ser
	ram    [4]int          // det sedda: x0, y0, bredd, höjd
}

// uppdateraSikt räknar vad vandraren ser, om läget, radien eller ljuset
// har ändrats, och lägger det till det utforskade. Svarar sant när sikten
// ändrades.
func (w *vandring) uppdateraSikt(v *vandrare, radie, siktMax int) bool {
	dj := w.djup
	nyckel := [4]int{v.X, v.Y, radie, dj.ljusversion}
	if v.sikt != nil && v.sikt.nyckel == nyckel {
		return false
	}
	s := &sikt{nyckel: nyckel, fri: map[[2]int]bool{}, ser: map[[2]int]bool{}}
	r2 := radie * radie
	x0, y0, x1, y1 := v.X, v.Y, v.X, v.Y
	dj.synfalt(v.X, v.Y, siktMax, func(x, y int) {
		p := [2]int{x, y}
		s.fri[p] = true
		dx, dy := x-v.X, y-v.Y
		if dx*dx+dy*dy <= r2 || dj.upplyst(x, y) {
			s.ser[p] = true
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			v.markera(dj.n, x, y)
		}
	})
	s.ram = [4]int{x0, y0, x1 - x0 + 1, y1 - y0 + 1}
	v.sikt = s
	return true
}

// ser är sant när vandraren ser rutan.
func (v *vandrare) ser(x, y int) bool { return v.sikt != nil && v.sikt.ser[[2]int{x, y}] }

// friSikt är sant när vandraren har fri sikt till rutan, inom sikt_max.
func (v *vandrare) friSikt(x, y int) bool { return v.sikt != nil && v.sikt.fri[[2]int{x, y}] }

// chunkNyckel skriver en chunks läge som nyckel i det utforskade.
func chunkNyckel(cx, cy int) string { return strconv.Itoa(cx) + "," + strconv.Itoa(cy) }

// markera lägger rutan till det utforskade.
func (v *vandrare) markera(n, x, y int) {
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	k := chunkNyckel(cx, cy)
	if v.Sett == nil {
		v.Sett = map[string][]uint64{}
	}
	b := v.Sett[k]
	if b == nil {
		b = make([]uint64, (n*n+63)/64)
		v.Sett[k] = b
	}
	i := (y-cy*n)*n + (x - cx*n)
	b[i/64] |= 1 << (i % 64)
}

// harSett är sant när vandraren har sett rutan någon gång.
func (v *vandrare) harSett(n, x, y int) bool {
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	b := v.Sett[chunkNyckel(cx, cy)]
	if b == nil {
		return false
	}
	i := (y-cy*n)*n + (x - cx*n)
	return b[i/64]&(1<<(i%64)) != 0
}

// bitar skriver en bitmask som base64, en bit per ruta, rad för rad, med
// den första rutan i den lägsta biten i den första byten.
func bitar(antal int, ar func(i int) bool) string {
	b := make([]byte, (antal+7)/8)
	for i := range antal {
		if ar(i) {
			b[i/8] |= 1 << (i % 8)
		}
	}
	return base64.StdEncoding.EncodeToString(b)
}

// siktvy är det en vandrare ser, som sidan ritar: en ram och en bit per
// ruta i den.
type siktvy struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	B     int    `json:"b"`
	H     int    `json:"h"`
	Bitar string `json:"bitar"`
}

func (s *sikt) vy() *siktvy {
	x0, y0, b, h := s.ram[0], s.ram[1], s.ram[2], s.ram[3]
	return &siktvy{x0, y0, b, h, bitar(b*h, func(i int) bool { return s.ser[[2]int{x0 + i%b, y0 + i/b}] })}
}

// settBitar ger chunkens utforskade rutor som base64, som chunkvy.
func (v *vandrare) settBitar(n, cx, cy int) string {
	b := v.Sett[chunkNyckel(cx, cy)]
	return bitar(n*n, func(i int) bool { return b != nil && b[i/64]&(1<<(i%64)) != 0 })
}

// tolkaChunkNyckel läser en nyckel i det utforskade.
func tolkaChunkNyckel(k string) (int, int, bool) {
	a, b, ok := strings.Cut(k, ",")
	x, e1 := strconv.Atoi(a)
	y, e2 := strconv.Atoi(b)
	return x, y, ok && e1 == nil && e2 == nil
}

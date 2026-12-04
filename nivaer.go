package main

// Nivåerna (docs/ensam.md, steg 4): djupet går nedåt. Varje nivå är ett
// eget band av chunks i samma djup, band chunkrader söder om nivån ovanför,
// så att allt som sparas efter läget i djupet (de tagna facklorna,
// kistorna, varelserna, fällorna, det man har sett) fungerar som förut.
//
// En chunk med en trappa ner byggs som ett ingångsrum med trappan i
// mitten, och chunken rakt under den, på nästa nivå, blir ett ingångsrum
// med en trappa upp: dit kommer man när man går ner, och därifrån går man
// upp igen. Längre ner räknas djupet som längre bort, så att varelserna,
// skatterna och temana blir som långt ut på nivån ovanför. De lottade
// vägarna upp, repet och rötterna, finns bara på den översta nivån; längre
// ner är trappan man kom ner för, och ljusschaktet efter dånet, vägen upp.

import (
	"math"
	"math/bits"
	"slices"
	"strconv"

	"djupet/grund"
)

// Nivadata är nivåernas siffror ur data/djupet.json.
type Nivadata struct {
	// Band är hur många chunkrader isär nivåerna ligger, Kvarter sidan i
	// chunks på kvarteren som har en trappa ner var (docs/trapporna.md),
	// Drag hur många chunks bort vandraren känner draget från en trappa
	// ner, Avstand hur många chunks längre bort en nivå längre ner räknas
	// som, och Max hur många nivåer det finns.
	Band    int `json:"band"`
	Kvarter int `json:"kvarter"`
	Drag    int `json:"drag"`
	Avstand int `json:"avstand"`
	Max     int `json:"max"`
	// TrappaVidIngangen ger varje ingång en trappa ner i en chunk
	// bredvid, DragIgen hur många chunks man ska ha gått för att känna
	// draget igen, och DragSek hur länge den kalla pilen pekar dit
	// (docs/provspelet-6.md, fynd 1).
	TrappaVidIngangen bool `json:"trappa_vid_ingangen"`
	DragIgen          int  `json:"drag_igen"`
	DragSek           int  `json:"drag_sek"`
	// Teman är temanas vikter på varje nivå, överst först, i stället för
	// vikterna efter avståndet, och Facklor en faktor per nivå på hur
	// många väggfacklor salarna får (docs/botten.md, steg 3). En nivå
	// utan teman lottar efter avståndet, och utan faktor får den alla.
	Teman   []map[string]float64 `json:"teman"`
	Facklor []float64            `json:"facklor"`
	// Storlek är bredden och höjden i chunks på varje nivå, överst först,
	// och utanför den är berget (docs/storleken.md). Utan storlek är
	// nivåerna utan slut. Horn är hur djupt hörnen högst lottas bort, i
	// chunks, och MinstNer hur många trappor ner en nivå har minst.
	Storlek  [][2]int `json:"storlek"`
	Horn     int      `json:"horn"`
	MinstNer int      `json:"minst_ner"`
	// MinstLandmarken och MinstHandlare är hur många landmärken och
	// handelsresande en nivå med en ram har minst, 0 eller 1: får ingen
	// chunk ett av sin egen slump, får en lottad chunk ett ändå.
	MinstLandmarken int `json:"minst_landmarken"`
	MinstHandlare   int `json:"minst_handlare"`
}

func (d *Nivadata) kontrollera(k *grund.Kontroll) {
	if d.Band < 64 || d.Band > 4096 || d.Kvarter < 2 || d.Kvarter > 16 || d.Drag < 0 || d.Drag > 8 || d.Avstand < 0 || d.Avstand > 50 || d.Max < 1 || d.Max > 50 {
		k.Fel("djupet.json", "nivaer: band ska vara 64–4096, kvarter 2–16, drag 0–8, avstand 0–50 och max 1–50")
	}
	if d.DragIgen < 0 || d.DragIgen > 8 || d.DragSek < 0 || d.DragSek > 120 {
		k.Fel("djupet.json", "nivaer: drag_igen ska vara 0–8 och drag_sek 0–120")
	}
	if len(d.Teman) > d.Max || len(d.Facklor) > d.Max {
		k.Fel("djupet.json", "nivaer: teman och facklor har fler nivåer än max")
	}
	for _, f := range d.Facklor {
		if f < 0 || f > 1 {
			k.Fel("djupet.json", "nivaer.facklor: varje faktor ska vara 0–1 (%g)", f)
		}
	}
	if len(d.Storlek) > 0 && len(d.Storlek) != d.Max {
		k.Fel("djupet.json", "nivaer.storlek ska ha en storlek för var och en av de %d nivåerna", d.Max)
	}
	for i, s := range d.Storlek {
		if s[0] < 3 || s[1] < 3 || s[0] > 64 || s[1] > 64 {
			k.Fel("djupet.json", "nivaer.storlek: bredd och höjd ska vara 3–64 (nivå %d)", i+1)
		}
		// Tratten: ingen nivå är större än den ovanför, så att allt som
		// leder ner landar innanför.
		if i > 0 && (s[0] > d.Storlek[i-1][0] || s[1] > d.Storlek[i-1][1]) {
			k.Fel("djupet.json", "nivaer.storlek: nivå %d är större än nivån ovanför", i+1)
		}
	}
	if d.Horn < 0 || d.Horn > 4 || d.MinstNer < 0 || d.MinstNer > 8 || d.MinstLandmarken < 0 || d.MinstLandmarken > 1 || d.MinstHandlare < 0 || d.MinstHandlare > 1 {
		k.Fel("djupet.json", "nivaer: horn ska vara 0–4, minst_ner 0–8, och minst_landmarken och minst_handlare 0 eller 1")
	}
}

// Ramen (docs/storleken.md): varje nivå är en rektangel av chunks med
// hörnen bortlottade, och utanför den är berget. Nivåerna ligger mitt
// under varandra, runt mitten mellan ingångarna, och blir smalare nedåt,
// som en tratt mot hjärtat. Den översta är alltid så stor att ingångarna
// har en chunk innanför kanten.

// ram är en nivås ram: chunkarna x0–x1 och y0–y1, båda ändarna med, och
// hur djupt hörnen nordväst, nordost, sydost och sydväst är bortlottade.
type ram struct {
	x0, y0, x1, y1 int
	horn           [4]int
}

// begransad är sant när nivåerna har en storlek.
func (dj *Djup) begransad() bool { return len(dj.d.Nivaer.Storlek) > 0 && dj.d.Nivaer.Band > 0 }

// mitt ger chunken mitt i nivån niva, rakt under mitten mellan ingångarna.
func (dj *Djup) mitt(niva int) [2]int {
	return [2]int{golvdiv(dj.ingangX[0]+dj.ingangX[1], 2), golvdiv(dj.ingangY[0]+dj.ingangY[1], 2) + niva*dj.d.Nivaer.Band}
}

// ramFor ger ramen för nivån, och falskt när nivån inte finns eller är
// utan slut.
func (dj *Djup) ramFor(niva int) (ram, bool) {
	nv := dj.d.Nivaer
	if !dj.begransad() || niva < 0 || niva >= len(nv.Storlek) {
		return ram{}, false
	}
	if r, ok := dj.ramar[niva]; ok {
		return r, true
	}
	w, h := nv.Storlek[niva][0], nv.Storlek[niva][1]
	m := dj.mitt(niva)
	r := ram{x0: m[0] - (w-1)/2, y0: m[1] - (h-1)/2}
	r.x1, r.y1 = r.x0+w-1, r.y0+h-1
	if niva == 0 {
		// Ingångarna har en chunk innanför kanten.
		r.x0 = min(r.x0, min(dj.ingangX[0], dj.ingangX[1])-1)
		r.x1 = max(r.x1, max(dj.ingangX[0], dj.ingangX[1])+1)
		r.y0 = min(r.y0, min(dj.ingangY[0], dj.ingangY[1])-1)
		r.y1 = max(r.y1, max(dj.ingangY[0], dj.ingangY[1])+1)
	}
	// Hörnen lottas bort, men aldrig så djupt att nivån går isär eller
	// att en ingång hamnar i berget.
	hogst := min(nv.Horn, (min(r.x1-r.x0, r.y1-r.y0))/2)
	sl := dj.slump(delRam, int64(niva))
	for i := range r.horn {
		d := sl.IntN(hogst + 1)
		for d > 0 && niva == 0 && (r.iHorn(i, d, dj.ingangX[0], dj.ingangY[0]) || r.iHorn(i, d, dj.ingangX[1], dj.ingangY[1])) {
			d--
		}
		r.horn[i] = d
	}
	if dj.ramar == nil {
		dj.ramar = map[int]ram{}
	}
	dj.ramar[niva] = r
	return r, true
}

// iHorn är sant när chunken ligger i hörnet i, när det är bortlottat d
// chunks djupt.
func (r ram) iHorn(i, d, cx, cy int) bool {
	dx, dy := cx-r.x0, cy-r.y0
	switch i {
	case 1:
		dx = r.x1 - cx
	case 2:
		dx, dy = r.x1-cx, r.y1-cy
	case 3:
		dy = r.y1 - cy
	}
	return dx+dy < d
}

// har är sant när chunken ligger innanför ramen.
func (r ram) har(cx, cy int) bool {
	if cx < r.x0 || cx > r.x1 || cy < r.y0 || cy > r.y1 {
		return false
	}
	for i, d := range r.horn {
		if r.iHorn(i, d, cx, cy) {
			return false
		}
	}
	return true
}

// inom är sant för en chunk innanför sin nivås ram, och alltid när
// nivåerna är utan slut.
func (dj *Djup) inom(cx, cy int) bool {
	if !dj.begransad() {
		return true
	}
	r, ok := dj.ramFor(dj.niva(cy))
	return ok && r.har(cx, cy)
}

// narmastInom ger chunken innanför ramen närmast (cx, cy) på samma nivå.
func (dj *Djup) narmastInom(cx, cy int) (int, int) {
	r, ok := dj.ramFor(dj.niva(cy))
	if !ok || r.har(cx, cy) {
		return cx, cy
	}
	bx, by, bast := cx, cy, -1
	for y := r.y0; y <= r.y1; y++ {
		for x := r.x0; x <= r.x1; x++ {
			if a := max(abs(x-cx), abs(y-cy))*4 + abs(x-cx) + abs(y-cy); r.har(x, y) && (bast < 0 || a < bast) {
				bx, by, bast = x, y, a
			}
		}
	}
	return bx, by
}

// inomRutor flyttar rutan p in i ramen på sin nivå, några rutor från
// kanten, när den ligger utanför.
func (dj *Djup) inomRutor(p [2]int) [2]int {
	n := dj.n
	cx, cy := golvdiv(p[0], n), golvdiv(p[1], n)
	nx, ny := dj.narmastInom(cx, cy)
	if nx == cx && ny == cy {
		return p
	}
	return [2]int{min(max(p[0], nx*n+3), nx*n+n-4), min(max(p[1], ny*n+3), ny*n+n-4)}
}

// chunkarInom ger alla chunkar innanför ramen på nivån, rad för rad.
func (dj *Djup) chunkarInom(niva int) [][2]int {
	r, ok := dj.ramFor(niva)
	if !ok {
		return nil
	}
	var ut [][2]int
	for y := r.y0; y <= r.y1; y++ {
		for x := r.x0; x <= r.x1; x++ {
			if r.har(x, y) {
				ut = append(ut, [2]int{x, y})
			}
		}
	}
	return ut
}

// golvmask ger chunkens golv som en bitmask, en bit per ruta som sett
// (sikt.go): det man kan gå på, vattnet och klyftorna.
func (dj *Djup) golvmask(cx, cy int) []uint64 {
	k := [2]int{cx, cy}
	if m, ok := dj.golvmasker[k]; ok {
		return m
	}
	n := dj.n
	m := make([]uint64, (n*n+63)/64)
	for i, r := range dj.Chunk(cx, cy).Rutor {
		if gangbar(r) || r == rutaDjupt || r == rutaKlyfta {
			m[i/64] |= 1 << (i % 64)
		}
	}
	if dj.golvmasker == nil {
		dj.golvmasker = map[[2]int][]uint64{}
	}
	dj.golvmasker[k] = m
	return m
}

// andelSedd ger hur stor del av golvet på nivån vandraren har sett, 0–1,
// och falskt när nivån är utan slut (docs/storleken.md).
func (dj *Djup) andelSedd(v *vandrare, niva int) (float64, bool) {
	alla := dj.chunkarInom(niva)
	if len(alla) == 0 {
		return 0, false
	}
	sett, golv := 0, 0
	for _, k := range alla {
		m := dj.golvmask(k[0], k[1])
		s := v.Sett[chunkNyckel(k[0], k[1])]
		for i, g := range m {
			golv += bits.OnesCount64(g)
			if s != nil {
				sett += bits.OnesCount64(g & s[i])
			}
		}
	}
	return float64(sett) / float64(max(1, golv)), true
}

// nerPaNiva ger trapporna ner på en nivå med en ram: en i varje kvarter
// som ramen rör vid, där en kan stå, och fler tills nivån har minst_ner.
func (dj *Djup) nerPaNiva(niva int) map[[2]int]bool {
	if s, ok := dj.nerNiva[niva]; ok {
		return s
	}
	ut := map[[2]int]bool{}
	if r, ok := dj.ramFor(niva); ok {
		k := max(1, dj.d.Nivaer.Kvarter)
		for by := golvdiv(r.y0, k); by <= golvdiv(r.y1, k); by++ {
			for bx := golvdiv(r.x0, k); bx <= golvdiv(r.x1, k); bx++ {
				for _, i := range dj.slump(delNer, int64(bx), int64(by)).Perm(k * k) {
					if x, y := bx*k+i%k, by*k+i/k; dj.kanNer(x, y) {
						ut[[2]int{x, y}] = true
						break
					}
				}
			}
		}
		alla := dj.chunkarInom(niva)
		for _, i := range dj.slump(delNer, int64(niva), -1).Perm(len(alla)) {
			if len(ut) >= dj.d.Nivaer.MinstNer {
				break
			}
			if c := alla[i]; !ut[c] && dj.kanNer(c[0], c[1]) {
				ut[c] = true
			}
		}
	}
	for _, c := range dj.nerVidIngang {
		if dj.niva(c[1]) == niva {
			ut[c] = true
		}
	}
	if dj.nerNiva == nil {
		dj.nerNiva = map[int]map[[2]int]bool{}
	}
	dj.nerNiva[niva] = ut
	return ut
}

// nivansTeman ger temanas vikter på nivån, eller nil när nivån lottar
// efter avståndet.
func (d *Nivadata) nivansTeman(niva int) map[string]float64 {
	if niva < 0 || niva >= len(d.Teman) {
		return nil
	}
	return d.Teman[niva]
}

// facklor ger faktorn för väggfacklorna på nivån.
func (d *Nivadata) facklor(niva int) float64 {
	if niva < 0 || niva >= len(d.Facklor) {
		return 1
	}
	return d.Facklor[niva]
}

// Sorten för trappan upp på en nivå längre ner, som tar en upp en nivå.
const uppgangNiva = "nivatrappan"

// niva ger nivån för chunkraden cy, 0 överst.
func (dj *Djup) niva(cy int) int {
	b := dj.d.Nivaer.Band
	if b <= 0 {
		return 0
	}
	return golvdiv(cy+b/2, b)
}

// nivaFor ger nivån för rutan (x, y).
func (dj *Djup) nivaFor(y int) int { return dj.niva(golvdiv(y, dj.n)) }

// arNer är sant för en chunk med en trappa ner (docs/trapporna.md): varje
// kvarter av kvarter × kvarter chunks har en, i den första chunken i en
// ordning som fröet lottar där en trappa kan stå.
func (dj *Djup) arNer(cx, cy int) bool {
	if dj.begransad() {
		return dj.nerPaNiva(dj.niva(cy))[[2]int{cx, cy}]
	}
	if slices.Contains(dj.nerVidIngang, [2]int{cx, cy}) {
		return true
	}
	k := dj.d.Nivaer.Kvarter
	if k <= 0 || !dj.kanNer(cx, cy) {
		return false
	}
	bx, by := golvdiv(cx, k), golvdiv(cy, k)
	for _, i := range dj.slump(delNer, int64(bx), int64(by)).Perm(k * k) {
		x, y := bx*k+i%k, by*k+i/k
		if dj.kanNer(x, y) {
			return x == cx && y == cy
		}
	}
	return false
}

// lottaNerVidIngang lägger en trappa ner i en chunk bredvid varje ingång,
// med en kant gemensam så att en port leder dit (docs/provspelet-6.md,
// fynd 1). Den står där x är jämnt, som de andra trapporna ner överst.
func (dj *Djup) lottaNerVidIngang() {
	nv := dj.d.Nivaer
	if !nv.TrappaVidIngangen || nv.Band <= 0 || nv.Max < 2 {
		return
	}
	for i := range dj.ingangX {
		ix, iy := dj.ingangX[i], dj.ingangY[i]
		granne := [][2]int{{ix, iy - 1}, {ix + 1, iy}, {ix, iy + 1}, {ix - 1, iy}}
		r := dj.slump(delNerVidIngang, int64(i))
		r.Shuffle(len(granne), func(a, b int) { granne[a], granne[b] = granne[b], granne[a] })
		for _, c := range granne {
			if c[0]%2 == 0 && dj.niva(c[1]) == 0 && !dj.arHuvudingang(c[0], c[1]) && !slices.Contains(dj.nerVidIngang, c) && dj.inom(c[0], c[1]) && dj.inom(c[0], c[1]+nv.Band) {
				dj.nerVidIngang = append(dj.nerVidIngang, c)
				break
			}
		}
	}
}

// kanNer är sant för en chunk där en trappa ner kan stå: aldrig på den
// nedersta nivån, aldrig nära ingången överst och aldrig i ett
// ingångsrum. Trappan upp står rakt under en trappa ner, där x plus nivån
// är udda, så en trappa ner står bara där det är jämnt. Då krockar de
// aldrig, och ingen trappa behöver fråga nivån ovanför.
func (dj *Djup) kanNer(cx, cy int) bool {
	nv := dj.d.Nivaer
	niva := dj.niva(cy)
	if nv.Band <= 0 || niva < 0 || niva >= nv.Max-1 || (cx+niva)%2 != 0 || dj.arHuvudingang(cx, cy) {
		return false
	}
	if dj.begransad() {
		// Med en ram står trappan innanför, och leder till en chunk
		// innanför nivån under, men aldrig till hjärtat mitt på botten.
		// Bara överst ska den stå en bit från ingången.
		if !dj.inom(cx, cy) || !dj.inom(cx, cy+nv.Band) || niva == nv.Max-2 && [2]int{cx, cy + nv.Band} == dj.mitt(nv.Max-1) {
			return false
		}
		return niva > 0 || dj.Avstand(cx, cy) >= 2
	}
	return dj.Avstand(cx, cy)-niva*nv.Avstand >= 2
}

// arAnkomst är sant för chunken rakt under en trappa ner, där man kommer
// in på nivån.
func (dj *Djup) arAnkomst(cx, cy int) bool {
	b := dj.d.Nivaer.Band
	return b > 0 && dj.niva(cy) > 0 && dj.arNer(cx, cy-b)
}

// mitten ger mittrutan i chunken (cx, cy), där trapporna står.
func (dj *Djup) mitten(cx, cy int) [2]int {
	return [2]int{cx*dj.n + dj.n/2, cy*dj.n + dj.n/2}
}

// nerVid är sant när rutan (x, y) är en trappa ner.
func (dj *Djup) nerVid(x, y int) bool {
	cx, cy := golvdiv(x, dj.n), golvdiv(y, dj.n)
	return dj.mitten(cx, cy) == [2]int{x, y} && dj.arNer(cx, cy) && dj.Ruta(x, y) == rutaNer
}

// nivatrappaVid är sant när rutan (x, y) är trappan upp på en nivå längre
// ner.
func (dj *Djup) nivatrappaVid(x, y int) bool {
	cx, cy := golvdiv(x, dj.n), golvdiv(y, dj.n)
	return dj.mitten(cx, cy) == [2]int{x, y} && dj.arAnkomst(cx, cy)
}

// paNer är sant när vandraren står på en trappa ner.
func (w *vandring) paNer(v *vandrare) bool { return w.djup.nerVid(v.X, v.Y) }

// bytNiva tar vandraren en nivå ner (steg 1) eller upp (steg −1), från
// trappan hen står på till trappan rakt under eller över.
func (w *vandring) bytNiva(v *vandrare, steg, takt int) {
	b := w.djup.d.Nivaer.Band
	cx, cy := golvdiv(v.X, w.djup.n), golvdiv(v.Y, w.djup.n)
	p := w.djup.mitten(cx, cy+steg*b)
	w.flyttaTill(v, p, takt)
	if steg > 0 {
		// Trappan upp är vägen hem på den nya nivån.
		v.Uppgangar = append(v.Uppgangar, p)
	}
}

// flyttaTill ställer vandraren på rutan p, på en annan nivå.
func (w *vandring) flyttaTill(v *vandrare, p [2]int, takt int) {
	v.X, v.Y, v.FranX, v.FranY = p[0], p[1], p[0], p[1]
	v.Steg = takt
	v.Hall, v.Mal, v.Minst, v.vag = "", nil, "", nil
	v.Anfaller = 0
	v.Vevar = nil
	v.laggVag(takt)
	// Avståndet räknas från ingången överst, och längre ner från trappan
	// man kom in genom.
	v.NivaStart = nil
	if w.djup.nivaFor(p[1]) > 0 {
		v.NivaStart = &p
	}
	if n := w.djup.nivaFor(p[1]); n > v.Djupast {
		v.Djupast = n
	}
}

// bytNiva tar vandraren en nivå ner eller upp och säger det i loggen och
// med ett kort. Anropas med låset taget.
func (l *lobby) bytNiva(p *grund.Plats, v *vandrare, steg, takt int) {
	l.vand.bytNiva(v, steg, takt)
	niva := strconv.Itoa(l.vand.djup.nivaFor(v.Y) + 1)
	if steg > 0 {
		l.loggaTill(p.Nr, loggrad{Key: "logg_ner", Vars: []string{"niva", niva}})
		l.kortUr(v, "ner", kortrad{Text: l.data.Text("rad_niva", "niva", niva)})
	} else {
		l.loggaTill(p.Nr, loggrad{Key: "logg_upp_niva", Vars: []string{"niva", niva}})
		l.kortUr(v, "upp_niva", kortrad{Text: l.data.Text("rad_niva", "niva", niva)})
	}
	l.vand.sikten(v, l.data)
}

// loggaNertrappor säger till i loggen första gången vandraren ser en
// trappa ner.
func (l *lobby) loggaNertrappor() {
	dj := l.vand.djup
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod || v.sikt == nil {
			continue
		}
		cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
		for by := cy - 1; by <= cy+1; by++ {
			for bx := cx - 1; bx <= cx+1; bx++ {
				p := dj.mitten(bx, by)
				if !dj.arNer(bx, by) || slices.Contains(v.Nertrappor, p) || !v.ser(p[0], p[1]) {
					continue
				}
				v.Nertrappor = append(v.Nertrappor, p)
				l.loggaTill(nr, loggrad{Key: "logg_trappa_ner"})
			}
		}
		l.loggaNedfarter(nr, v)
		l.horSkrammel(nr, v)
		l.kannDraget(nr, v)
	}
}

// kannDraget säger en gång i loggen när vandraren kommer inom drag chunks
// från en trappa ner hen inte har sett, och åt vilket håll den är
// (docs/trapporna.md). Bara ett drag i taget, från den närmaste: nästa
// känns först när hen har sett den trappan eller gått ifrån den.
func (l *lobby) kannDraget(nr int, v *vandrare) {
	dj := l.vand.djup
	r := dj.d.Nivaer.Drag
	if r <= 0 {
		return
	}
	cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
	if n := len(v.Drag); n > 0 {
		p := v.Drag[n-1]
		px, py := golvdiv(p[0], dj.n), golvdiv(p[1], dj.n)
		if !slices.Contains(v.Nertrappor, p) && max(abs(px-cx), abs(py-cy)) <= r {
			// Draget känns igen när hen har gått drag_igen chunks utan att
			// komma närmare.
			igen := dj.d.Nivaer.DragIgen
			avst := abs(p[0]-v.X) + abs(p[1]-v.Y)
			if igen > 0 && max(abs(v.DragFran[0]-cx), abs(v.DragFran[1]-cy)) >= igen && avst >= v.DragAvst {
				v.DragFran, v.DragAvst, v.DragTakt = [2]int{cx, cy}, avst, v.nu
				hall := "hall_" + vaderstreck(p[0]-v.X, p[1]-v.Y)
				l.loggaTill(nr, loggrad{Key: "logg_drag_igen", Vars: []string{"hall", l.data.Text(hall)}})
			}
			return
		}
	}
	var bast *[2]int
	bastAvst := 0
	for by := cy - r; by <= cy+r; by++ {
		for bx := cx - r; bx <= cx+r; bx++ {
			if !dj.arNer(bx, by) {
				continue
			}
			p := dj.mitten(bx, by)
			if slices.Contains(v.Nertrappor, p) || slices.Contains(v.Drag, p) {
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
	v.Drag = append(v.Drag, *bast)
	v.DragFran, v.DragAvst, v.DragTakt = [2]int{cx, cy}, bastAvst, v.nu
	// Texterna hall_n … hall_nv i spelarsidan.json.
	hall := "hall_" + vaderstreck(bast[0]-v.X, bast[1]-v.Y)
	l.loggaTill(nr, loggrad{Key: "logg_drag", Vars: []string{"hall", l.data.Text(hall)}})
}

// vaderstreck ger ett av de åtta väderstrecken för steget (dx, dy), där y
// växer söderut: n, no, o, so, s, sv, v eller nv.
func vaderstreck(dx, dy int) string {
	if dx == 0 && dy == 0 {
		return "n"
	}
	// En åttondel av varvet, med norr först och medsols.
	v := math.Atan2(float64(dx), float64(-dy))
	i := int(math.Round(v/(math.Pi/4))+8) % 8
	return [...]string{"n", "no", "o", "so", "s", "sv", "v", "nv"}[i]
}

// borjaPa ställer vandraren vid trappan upp på nivån niva (0 överst), för
// att pröva djupet med -niva (docs/djupet-och-tyngden.md, steg 3). Hen går
// ner genom den närmaste trappan ner på varje nivå, så att trapporna upp
// är vägen hem som om hen hade gått ner själv.
func (w *vandring) borjaPa(v *vandrare, niva, takt int) bool {
	niva = min(niva, w.djup.d.Nivaer.Max-1)
	for w.djup.nivaFor(v.Y) < niva {
		p, ok := w.djup.narmasteNer(v.X, v.Y)
		if !ok {
			return false
		}
		v.X, v.Y = p[0], p[1]
		w.bytNiva(v, 1, takt)
	}
	v.Borjan = w.djup.nivaFor(v.Y)
	return v.Borjan > 0
}

// narmasteNer ger trappan ner närmast rutan (x, y) på samma nivå, sökt i
// ringar av chunks, men inte en som har rasat (docs/hjartstenen.md).
func (dj *Djup) narmasteNer(x, y int) ([2]int, bool) {
	oppen := func(cx, cy int) bool {
		m := dj.mitten(cx, cy)
		return dj.arNer(cx, cy) && dj.Ruta(m[0], m[1]) == rutaNer
	}
	return dj.narmasteChunk(x, y, oppen, dj.mitten)
}

// narmasteBotten ger kistan i botten närmast rutan (x, y) på den nedersta
// nivån (docs/botten.md).
func (dj *Djup) narmasteBotten(x, y int) ([2]int, bool) {
	return dj.narmasteChunk(x, y, dj.arBotten, func(cx, cy int) [2]int {
		for _, k := range dj.Chunk(cx, cy).Kistor {
			if p := [2]int{cx*dj.n + k[0], cy*dj.n + k[1]}; dj.iBotten(p) {
				return p
			}
		}
		return dj.mitten(cx, cy)
	})
}

// narmasteChunk ger rutan i den chunk där ar är sant som ligger närmast
// rutan (x, y) på samma nivå.
func (dj *Djup) narmasteChunk(x, y int, ar func(cx, cy int) bool, ruta func(cx, cy int) [2]int) ([2]int, bool) {
	cx, cy := golvdiv(x, dj.n), golvdiv(y, dj.n)
	niva := dj.niva(cy)
	for r := 0; r <= 4*dj.d.Nivaer.Kvarter; r++ {
		bast, bastAvst := [2]int{}, -1
		for by := cy - r; by <= cy+r; by++ {
			for bx := cx - r; bx <= cx+r; bx++ {
				if max(abs(bx-cx), abs(by-cy)) != r || dj.niva(by) != niva || !ar(bx, by) {
					continue
				}
				p := ruta(bx, by)
				if a := avstand(p, [2]int{x, y}); bastAvst < 0 || a < bastAvst {
					bast, bastAvst = p, a
				}
			}
		}
		if bastAvst >= 0 {
			return bast, true
		}
	}
	return [2]int{}, false
}

// arBotten är sant för chunken med botten, hjärtat, på den nedersta
// nivån (docs/botten.md, steg 4): på nivåer utan slut en i varje
// kvarter, i en chunk som fröet lottar och som inte är ett ingångsrum. Med en ram är det bara
// ett, mitt i den nedersta nivån (docs/storleken.md).
func (dj *Djup) arBotten(cx, cy int) bool {
	nv := dj.d.Nivaer
	if dj.begransad() {
		return dj.niva(cy) == nv.Max-1 && [2]int{cx, cy} == dj.mitt(nv.Max-1)
	}
	k := nv.Kvarter
	if k <= 0 || nv.Band <= 0 || dj.niva(cy) != nv.Max-1 {
		return false
	}
	kan := func(x, y int) bool { return !dj.arAnkomst(x, y) && !dj.arHuvudingang(x, y) }
	if !kan(cx, cy) {
		return false
	}
	bx, by := golvdiv(cx, k), golvdiv(cy, k)
	for _, i := range dj.slump(delBotten, int64(bx), int64(by)).Perm(k * k) {
		x, y := bx*k+i%k, by*k+i/k
		if kan(x, y) {
			return x == cx && y == cy
		}
	}
	return false
}

// Klyftorna (docs/botten.md, steg 5): vid en klyfta tar N en ner. Utan
// kroken hoppar man en eller två nivåer och förlorar ett liv, men inte
// det sista. Med kroken klättrar man ner en nivå, och repet sitter kvar
// som en väg upp till kanten man klättrade från.

// Sorten för ett rep man har klättrat ner längs, som tar en upp en nivå.
const uppgangRep = "klatterrepet"

// repNer är ett rep ner i en klyfta: rutan där det hänger nere, och kanten
// det sitter fast i, en nivå upp.
type repNer struct {
	Ner [2]int `json:"ner"`
	Upp [2]int `json:"upp"`
}

// lagRep hänger repet i djupet, så att det är en väg upp och syns i
// chunken där det hänger.
func (dj *Djup) lagRep(r repNer) {
	if dj.rep == nil {
		dj.rep = map[[2]int][2]int{}
	}
	dj.rep[r.Ner] = r.Upp
	n := dj.n
	cx, cy := golvdiv(r.Ner[0], n), golvdiv(r.Ner[1], n)
	if c := dj.Chunk(cx, cy); c.Uppgang == nil {
		c.Uppgang = &ChunkUppgang{r.Ner[0] - cx*n, r.Ner[1] - cy*n, "repet"}
	}
	dj.ljus = map[[3]int]map[[2]int]bool{}
	dj.sken = nil
	dj.ljusversion++
}

// vidKlyfta är sant när vandraren står bredvid en klyfta.
func (w *vandring) vidKlyfta(v *vandrare) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if w.djup.Ruta(v.X+dx, v.Y+dy) == rutaKlyfta {
				return true
			}
		}
	}
	return false
}

// landning ger golvrutan närmast rakt under (x, y), steg nivåer ner, i
// chunken där.
func (dj *Djup) landning(x, y, steg int) ([2]int, bool) {
	return dj.landningDar(x, y, steg, nil)
}

// landningDar är landning, men bara på rutor där passar är sant, när det
// inte är nil.
func (dj *Djup) landningDar(x, y, steg int, passar func([2]int) bool) ([2]int, bool) {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)+steg*dj.d.Nivaer.Band
	lx, ly := x-golvdiv(x, n)*n, y-golvdiv(y, n)*n
	// Under en smalare nivå landar man i den närmaste chunken innanför.
	cx, cy = dj.narmastInom(cx, cy)
	c := dj.Chunk(cx, cy)
	harKista := func(px, py int) bool {
		return slices.ContainsFunc(c.Kistor, func(k [3]int) bool { return k[0] == px && k[1] == py })
	}
	for r := 0; r < n; r++ {
		for py := max(0, ly-r); py <= min(n-1, ly+r); py++ {
			for px := max(0, lx-r); px <= min(n-1, lx+r); px++ {
				if max(abs(px-lx), abs(py-ly)) != r || c.Rutor[py*n+px] != rutaGolv || harKista(px, py) {
					continue
				}
				p := [2]int{cx*n + px, cy*n + py}
				if !dj.nerVid(p[0], p[1]) && !dj.nivatrappaVid(p[0], p[1]) && (passar == nil || passar(p)) {
					return p, true
				}
			}
		}
	}
	return [2]int{}, false
}

// nerIKlyftan tar vandraren ner i klyftan bredvid, med kroken eller utan.
// Svarar falskt när det inte finns någon klyfta bredvid.
func (l *lobby) nerIKlyftan(k *grund.Kvall, p *grund.Plats, v *vandrare, takt int) bool {
	w, d := l.vand, l.data
	if !w.vidKlyfta(v) {
		return false
	}
	dj := w.djup
	niva, sista := dj.nivaFor(v.Y), d.Djupet.Nivaer.Max-1
	if niva >= sista {
		l.svara(p, v, takt, "logg_klyftan_botten")
		return true
	}
	kroken := d.varde(v, "klattra", 0) > 0
	repet := !kroken && l.harRepet(v) // ett rep ur säcken (bruket.go)
	kroken = kroken || repet
	steg := 1
	if !kroken && niva+2 <= sista && taktslump(k, slumpKlyfta, int64(p.Nr)).IntN(2) == 0 {
		steg = 2
	}
	mal, ok := dj.landning(v.X, v.Y, steg)
	if !ok {
		l.svara(p, v, takt, "logg_klyftan_botten")
		return true
	}
	fran := [2]int{v.X, v.Y}
	w.flyttaTill(v, mal, takt)
	ny := strconv.Itoa(dj.nivaFor(v.Y) + 1)
	if kroken {
		sak := ""
		if repet {
			sak = l.taRepet(v)
		} else if t := l.tappaKroken(v); t != nil {
			sak = t.Namn
		}
		r := repNer{mal, fran}
		w.Rep = append(w.Rep, r)
		dj.lagRep(r)
		v.Uppgangar = append(v.Uppgangar, mal)
		l.skickaChunkIgen(mal)
		l.loggaTill(p.Nr, loggrad{Key: "logg_klattrar_ner", Vars: []string{"niva", ny, "sak", sak}})
		l.kortUr(v, "klattrar_ner", kortrad{Text: d.Text("rad_niva", "niva", ny)})
	} else {
		rader := []kortrad{{Text: d.Text("rad_niva", "niva", ny)}}
		if v.Liv > 1 {
			v.Liv--
			rader = append(rader, kortrad{Text: d.Text("rad_liv", "n", "1", "kvar", strconv.Itoa(v.Liv))})
		}
		l.loggaTill(p.Nr, loggrad{Key: "logg_hoppar", Vars: []string{"niva", ny}})
		l.kortUr(v, "hoppar", rader...)
	}
	l.trappaUppHall(p.Nr, v)
	w.sikten(v, d)
	return true
}

// trappaUppHall säger i journalen åt vilket håll den närmaste trappan upp
// ligger, efter ett hopp eller en klättring, och lägger den bland vägarna
// hem, så att pilen pekar dit.
func (l *lobby) trappaUppHall(nr int, v *vandrare) {
	dj := l.vand.djup
	u, ok := dj.narmasteChunk(v.X, v.Y, dj.arAnkomst, dj.mitten)
	if !ok {
		return
	}
	if !slices.Contains(v.Uppgangar, u) {
		v.Uppgangar = append(v.Uppgangar, u)
	}
	hall := "hall_" + vaderstreck(u[0]-v.X, u[1]-v.Y)
	l.loggaTill(nr, loggrad{Key: "logg_trappa_upp_hall", Vars: []string{"hall", l.data.Text(hall)}})
}

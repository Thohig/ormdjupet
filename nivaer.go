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
	// Teman är temanas vikter på varje nivå, överst först, i stället för
	// vikterna efter avståndet, och Facklor en faktor per nivå på hur
	// många väggfacklor salarna får (docs/botten.md, steg 3). En nivå
	// utan teman lottar efter avståndet, och utan faktor får den alla.
	Teman   []map[string]float64 `json:"teman"`
	Facklor []float64            `json:"facklor"`
}

func (d *Nivadata) kontrollera(k *grund.Kontroll) {
	if d.Band < 64 || d.Band > 4096 || d.Kvarter < 2 || d.Kvarter > 16 || d.Drag < 0 || d.Drag > 8 || d.Avstand < 0 || d.Avstand > 50 || d.Max < 1 || d.Max > 50 {
		k.Fel("djupet.json", "nivaer: band ska vara 64–4096, kvarter 2–16, drag 0–8, avstand 0–50 och max 1–50")
	}
	if len(d.Teman) > d.Max || len(d.Facklor) > d.Max {
		k.Fel("djupet.json", "nivaer: teman och facklor har fler nivåer än max")
	}
	for _, f := range d.Facklor {
		if f < 0 || f > 1 {
			k.Fel("djupet.json", "nivaer.facklor: varje faktor ska vara 0–1 (%g)", f)
		}
	}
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
	return dj.mitten(cx, cy) == [2]int{x, y} && dj.arNer(cx, cy)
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
	v.X, v.Y, v.FranX, v.FranY = p[0], p[1], p[0], p[1]
	v.Steg = takt
	v.Hall, v.Mal, v.Minst, v.vag = "", nil, "", nil
	v.Anfaller = 0
	v.laggVag(takt)
	if steg > 0 {
		// Trappan upp är vägen hem på den nya nivån.
		v.Uppgangar = append(v.Uppgangar, p)
	}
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
// ringar av chunks.
func (dj *Djup) narmasteNer(x, y int) ([2]int, bool) {
	return dj.narmasteChunk(x, y, dj.arNer, dj.mitten)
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
// nivån (docs/botten.md, steg 4): en i varje kvarter, i en chunk som
// fröet lottar och som inte är ett ingångsrum.
func (dj *Djup) arBotten(cx, cy int) bool {
	nv := dj.d.Nivaer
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

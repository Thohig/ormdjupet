package main

// Djupet (docs/generatorn.md): en värld i chunks som byggs från fröet och
// chunkens läge. Varje nivå har en ram, och utanför den är berget
// (nivaer.go, docs/storleken.md); utan ram tar den aldrig slut. Varje kant mellan två chunks har
// portar som båda är överens om, eftersom de lottas från kanten själv, och
// allt inuti en chunk binds ihop, så att hela djupet hänger ihop. Några
// portar är stängda (rasade, låsta eller gömda), men bara där kanten har
// en öppen till. Mötesläget bestämmer hur långt isär ingångarna ligger
// (docs/oppet-djup.md).

import (
	"math/rand/v2"
	"slices"
	"sort"

	"djupet/grund"
)

// Rutorna i en chunk.
const (
	rutaVagg   byte = '#'
	rutaGolv   byte = '.'
	rutaTrappa byte = '<' // ingången, där man går upp
	rutaNer    byte = '>' // en trappa ner till nästa nivå (nivaer.go)
	rutaRas    byte = '%' // en rasad port
	rutaGaller byte = '=' // en port låst från andra sidan
	rutaDold   byte = '?' // en gömd port, som ser ut som vägg
	rutaGrunt  byte = '~' // grunt vatten, där ett steg tar dubbelt så lång tid
	rutaDjupt  byte = 'w' // djupt vatten, som man inte kan gå i men ser över
	rutaKlyfta byte = '_' // en klyfta, som man inte kan gå över men ser över
)

// gangbar är sant för en ruta man kan stå på.
func gangbar(r byte) bool { return r == rutaGolv || r == rutaTrappa || r == rutaNer || r == rutaGrunt }

// IVatten är sant när rutan är grunt vatten, där ett steg tar dubbelt så
// lång tid (docs/miljoerna-b.md).
func (dj *Djup) IVatten(x, y int) bool { return dj.Ruta(x, y) == rutaGrunt }

// Sorterna av chunks. Berget är det som ligger utanför en nivås ram
// (docs/storleken.md).
const (
	sortSalar   = "salar"
	sortGrottor = "grottor"
	sortBerg    = "berg"
)

// Det slumpen för olika delar av djupet lottas med, så att de aldrig får
// samma slump (grund.Delslump).
const (
	delChunk int64 = iota + 1
	delKant
	delIngangar
	_ // förut korsningarna över rämnan, som är borta
	_
	delForemal
	delTappar
	delTema
	delStamning
	delPlats
	delUppgang
	delVariant
	delRoll
	delHandelse
	// Slumpen under vandringen (taktslump i vandring.go).
	delTaktslump
	// Trapporna ner till nästa nivå (nivaer.go).
	delNer
	// Väggfacklorna som tas bort längre ner (docs/botten.md).
	delNivaFacklor
	// Botten, hjärtat, på den nedersta nivån (docs/botten.md).
	delBotten
	// Gruvbanans nedfarter (banan.go).
	delBana
	// Djupet lever (lever.go, djuren.go, framlingar.go): varelsernas
	// sysslor, varelserna som vaknar sent, väggfacklorna som slocknar,
	// djuren, främlingarna och den handelsresandes packning.
	delSyssla
	delSenVarelse
	delSlocknar
	delDjur
	delFramling
	delHandlare
	// Trappan ner bredvid ingångarna (nivaer.go, docs/provspelet-6.md).
	delNerVidIngang
	// Kvarterens nedfarter till gruvbanan (banan.go).
	delKvarterBana
	// Vad kistorna har (skatter.go).
	delKistSort
	// Hörnen som lottas bort ur nivåernas ramar (nivaer.go).
	delRam
)

// Djupdata är djupets siffror ur data/djupet.json.
type Djupdata struct {
	Chunk       int       `json:"chunk"`
	Portar      [2]int    `json:"portar"`
	Portbredd   [2]int    `json:"portbredd"`
	Ingangsrum  int       `json:"ingangsrum"`
	Salar       Salardata `json:"salar"`
	LosaFacklor struct {
		Bas          float64 `json:"bas"`
		PerChunkBort float64 `json:"per_chunk_bort"`
		Hogst        int     `json:"hogst"`
	} `json:"losa_facklor"`
	Grottor Grottdata            `json:"grottor"`
	Motet   map[string]Motesdata `json:"motet"`
	// Trakt är trakternas sida i chunks, Teman temana (teman.go) och
	// Dekortyper dekorens sorter.
	Trakt      int                 `json:"trakt"`
	Teman      []Temadata          `json:"teman"`
	Dekortyper map[string]Dekortyp `json:"dekortyper"`
	// StangdPort är chansen att en port är stängd, där kanten har minst
	// två, och Stangda hur ofta varje sort lottas.
	StangdPort float64            `json:"stangd_port"`
	Stangda    map[string]float64 `json:"stangda"`
	// Uppgangar är vägarna upp i djupet (uppgangar.go).
	Uppgangar Uppgangsdata `json:"uppgangar"`
	// Nivaer är nivåerna nedåt (nivaer.go).
	Nivaer Nivadata `json:"nivaer"`
	// Gruvbanan är nedfarterna med vagnen (banan.go).
	Gruvbanan Banadata `json:"gruvbanan"`
}

// Salardata är siffrorna för salar: hur många rum, hur stora, och
// korridorerna mellan dem.
type Salardata struct {
	Rum             [2]int  `json:"rum"`
	Bredd           [2]int  `json:"bredd"`
	Hojd            [2]int  `json:"hojd"`
	Korridor        [2]int  `json:"korridor"`
	ExtraKorridorer float64 `json:"extra_korridorer"`
	Facklor         [2]int  `json:"facklor"`
}

// Grottdata är siffrorna för grottor: hur tätt det är från början, hur
// många varv cellautomaten går, och hur små grottor som fylls igen.
type Grottdata struct {
	VaggFranBorjan float64 `json:"vagg_fran_borjan"`
	Varv           int     `json:"varv"`
	MinstaGrotta   int     `json:"minsta_grotta"`
}

// Motesdata är ett mötesläge: hur många chunks isär ingångarna ligger, och
// hur många chunkrader isär norr–söder, båda lottade mellan lägst och högst.
type Motesdata struct {
	IngangarAvstand [2]int `json:"ingangar_avstand"`
	IngangarRader   [2]int `json:"ingangar_rader"`
}

// moteslagen är mötesläget i den ordning de visas.
var moteslagen = []string{"sallan", "ibland", "ofta"}

// Chunk är en byggd chunk.
type Chunk struct {
	CX, CY int
	Sort   string
	Tema   string // temat (teman.go)
	// Variant är temats variant i chunken, "" för ingen (docs/rummen.md).
	Variant string
	Rutor   []byte // n × n, rad för rad
	// Facklor är facklorna på murarna: x och y i chunken, och åt vilket
	// håll de vetter (facklaSoder eller facklaOster), mot kameran.
	Facklor [][3]int
	// Losa är de släckta facklorna på golvet: x och y i chunken.
	Losa [][2]int
	// Varelser är varelserna som vaknar när någon kommer nära.
	Varelser []ChunkVarelse
	// Kistor är kistorna i salarnas rum: x och y i chunken, och guldet, och
	// KistForemal föremålet i varje kista, "" för inget (foremal.go).
	Kistor      [][3]int
	KistForemal []string
	// KistSort är vad varje kista har (skatter.go): guld, foremal, tom,
	// facklor (antalet står där guldet står), nal eller rik.
	KistSort []string
	// Fallor är fällorna på golvet.
	Fallor []ChunkFalla
	// Dekor är det som bara syns (teman.go).
	Dekor []ChunkDekor
	// Plats är landmärket i chunken och dess ruta, nil för ingen
	// (platser.go).
	Plats *ChunkPlats
	// Rum är rummen med en roll (rummen.go), och Handelser
	// händelsepunkterna (handelser.go).
	Rum       []ChunkRum
	Handelser []ChunkHandelse
	// Uppgang är chunkens väg upp, nil för ingen (uppgangar.go).
	Uppgang *ChunkUppgang
	// Bana är chunkens nedfart med vagnen, nil för ingen (banan.go).
	Bana *ChunkBana
	// Djur är djuren i chunken (djuren.go), och Framling främlingen, nil
	// för ingen (framlingar.go).
	Djur     []ChunkDjur
	Framling *ChunkFramling
}

// Hållen en fackla vetter åt. Kameran tittar från sydost, så facklorna
// sitter på murarnas södra och östra sidor, på rummens norra och västra
// murar.
const (
	facklaSoder = 0
	facklaOster = 1
)

// Djup är djupet för ett frö och ett mötesläge.
type Djup struct {
	fro    uint64
	d      *Djupdata
	mote   Motesdata
	n      int
	chunks map[[2]int]*Chunk
	// teman är temana med sina siffror, och trakter trakterna som har
	// lottats (teman.go).
	teman   []tema
	trakter map[[2]int]trakt
	// typer är dekorens typer, och sken rutorna varje lysande sak lyser
	// upp (sikt.go).
	typer map[string]Dekortyp
	sken  map[[2]int]map[[2]int]bool
	// platser är landmärkena, nil för ett djup utan dem, och platsLotter
	// det varje chunk har lottat (platser.go).
	platser     *Platsdata
	platsLotter map[[2]int]platsLott

	// Ingångarnas chunks. Den första ligger på chunkrad 0.
	ingangX [2]int
	ingangY [2]int

	// Ljuset (sikt.go): rutorna varje väggfackla lyser upp, väggfacklorna
	// som har tagits, hur långt de lyser, och en version som ökar när
	// ljuset ändras.
	ljus            map[[3]int]map[[2]int]bool
	borta           map[[2]int]bool
	vaggfacklaRadie int
	ljusversion     int
	// uppsatta är murarna där en fackla som vandrarna har satt upp lyser,
	// och uppsattHall åt vilket håll (sparen.go).
	uppsatta    map[[2]int]bool
	uppsattHall map[[2]int]int
	// upplysta är rutor som har prövats mot ljuset, för den ljusversion
	// som står i upplystaFor.
	upplysta    map[[2]int]bool
	upplystaFor int
	// banstationer är ändstationerna i varje chunk, när de har räknats
	// fram (banan.go).
	banstationer map[[2]int][]station
	// varelser är varelsetyperna som generatorn lägger ut, nil för ett
	// djup utan varelser (kartverktyget och generatorns tester).
	varelser *Varelsedata
	// skatter är kistornas siffror, nil för ett djup utan kistor.
	skatter *Skattdata
	// fallor är fällornas siffror, nil för ett djup utan fällor.
	fallor *Falldata
	// foremal är föremålen, nil för ett djup utan föremål i kistorna.
	foremal *Foremaldata
	// rummen är rumsrollerna, nil för ett djup utan dem (rummen.go), och
	// handelser händelserna (handelser.go).
	rummen    *Rumdata
	handelser *Handelsedata
	// djur är djuren och framlingar främlingarna, nil för ett djup utan
	// dem (djuren.go, framlingar.go).
	djur       *Djurdata
	framlingar *Framlingsdata
	// schakt är ljusschaktet efter dånet, och schaktSken hur långt det
	// lyser (natten.go).
	schakt *[2]int
	// rep är repen man har klättrat ner längs i klyftorna, från rutan nere
	// till kanten uppe (nivaer.go).
	rep        map[[2]int][2]int
	schaktSken int
	// nerVidIngang är chunkarna med trappan ner bredvid ingångarna
	// (nivaer.go).
	nerVidIngang [][2]int
	// ramar är nivåernas ramar, och nerNiva trapporna ner på varje nivå
	// med en ram, när de har räknats fram (nivaer.go, docs/storleken.md).
	ramar   map[int]ram
	nerNiva map[int]map[[2]int]bool
	// golvmasker är golvet i varje chunk som en bitmask, för hur mycket
	// av en nivå vandraren har sett.
	golvmasker map[[2]int][]uint64
	// tvingadePlatser är landmärket varje nivå får när ingen chunk fick ett
	// av sin egen slump, och handlarChunk chunken där en handelsresande
	// alltid står (platser.go, framlingar.go).
	tvingadePlatser map[int]*tvingad
	handlarChunk    map[int]*[2]int
}

// nyttDjup lägger ut ingångarna och rämnan för fröet. Chunkarna byggs när
// de behövs.
func nyttDjup(fro uint64, d *Djupdata, mote string) *Djup {
	m, ok := d.Motet[mote]
	if !ok {
		m = d.Motet["ibland"]
	}
	dj := &Djup{
		fro: fro, d: d, mote: m, n: d.Chunk, chunks: map[[2]int]*Chunk{},
		ljus: map[[3]int]map[[2]int]bool{}, borta: map[[2]int]bool{}, vaggfacklaRadie: 5,
	}
	dj.teman, _ = byggTeman(d) // felen hittar kontrollen
	if len(dj.teman) == 0 {
		t := &Temadata{Former: map[string]float64{"rektangel": 1}}
		t.Chunks.Salar = 1
		dj.teman = []tema{{Temadata: t, salar: d.Salar, grottor: d.Grottor}}
	}
	dj.trakter = map[[2]int]trakt{}
	dj.typer = d.Dekortyper
	r := dj.slump(delIngangar)
	avst := mellan(r, m.IngangarAvstand)
	dj.ingangX = [2]int{-avst / 2, -avst/2 + avst}
	// Den andra ingången kan ligga några rader norr eller söder om den
	// första.
	rader := mellan(r, m.IngangarRader)
	if r.IntN(2) == 0 {
		rader = -rader
	}
	dj.ingangY = [2]int{0, rader}
	dj.lottaNerVidIngang()
	return dj
}

func (dj *Djup) slump(delar ...int64) *rand.Rand { return grund.Delslump(dj.fro, delar...) }

// mellan lottar ett heltal från lägst till högst.
func mellan(r *rand.Rand, v [2]int) int { return v[0] + r.IntN(v[1]-v[0]+1) }

// golvdiv delar och avrundar nedåt, också för negativa tal.
func golvdiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// Ingang ger ingångens ruta i hela djupet för plats nr (0 eller 1).
func (dj *Djup) Ingang(nr int) [2]int {
	c := dj.n / 2
	return [2]int{dj.ingangX[nr%2]*dj.n + c, dj.ingangY[nr%2]*dj.n + c}
}

// arHuvudingang är sant för en chunk med en av ingångarna på den översta
// nivån.
func (dj *Djup) arHuvudingang(cx, cy int) bool {
	return cx == dj.ingangX[0] && cy == dj.ingangY[0] || cx == dj.ingangX[1] && cy == dj.ingangY[1]
}

// arIngang är sant för en chunk med ett ingångsrum: en ingång, en trappa
// ner eller trappan upp på en nivå längre ner (nivaer.go).
func (dj *Djup) arIngang(cx, cy int) bool {
	return dj.arHuvudingang(cx, cy) || dj.arAnkomst(cx, cy) || dj.arNer(cx, cy)
}

// iIngangsrum är sant när rutan (x, y) ligger i ett ingångsrum, där inga
// varelser finns.
func (dj *Djup) iIngangsrum(x, y int) bool {
	cx, cy := golvdiv(x, dj.n), golvdiv(y, dj.n)
	m := dj.mitten(cx, cy)
	h := dj.d.Ingangsrum / 2
	return abs(x-m[0]) <= h && abs(y-m[1]) <= h && dj.arIngang(cx, cy)
}

// Avstand är hur många chunks det är till närmaste ingång, räknat på
// nivån, och för varje nivå längre ner nivaer.avstand chunks till
// (nivaer.go).
func (dj *Djup) Avstand(cx, cy int) int {
	niva := dj.niva(cy)
	cy -= niva * dj.d.Nivaer.Band
	b := 1 << 30
	for i, ix := range dj.ingangX {
		b = min(b, max(abs(cx-ix), abs(cy-dj.ingangY[i])))
	}
	return b + max(0, niva)*dj.d.Nivaer.Avstand
}

// Ruta ger rutan i hela djupet.
func (dj *Djup) Ruta(x, y int) byte {
	cx, cy := golvdiv(x, dj.n), golvdiv(y, dj.n)
	c := dj.Chunk(cx, cy)
	return c.Rutor[(y-cy*dj.n)*dj.n+(x-cx*dj.n)]
}

// Gangbar är sant när man kan stå på rutan.
func (dj *Djup) Gangbar(x, y int) bool { return gangbar(dj.Ruta(x, y)) }

// Chunk ger chunken på läget, och bygger den första gången.
func (dj *Djup) Chunk(cx, cy int) *Chunk {
	if c := dj.chunks[[2]int{cx, cy}]; c != nil {
		return c
	}
	c := dj.bygg(cx, cy)
	dj.chunks[[2]int{cx, cy}] = c
	return c
}

// port är en öppning på en kant: var längs kanten den börjar, hur bred
// den är, och rutan på kantens södra eller östra sida: golv för en öppen,
// annars ras, galler eller en gömd.
type port struct {
	fran, bredd int
	ruta        byte
}

// kantportar ger portarna på kanten öster om (cx, cy) när ost är sant,
// annars söder om. Båda chunkarna vid kanten får samma.
func (dj *Djup) kantportar(cx, cy int, ost bool) []port {
	// Mot berget utanför ramen finns inga portar.
	if ox, oy := cx+boolInt(ost), cy+boolInt(!ost); !dj.inom(cx, cy) || !dj.inom(ox, oy) {
		return nil
	}
	riktning := int64(0)
	if ost {
		riktning = 1
	}
	r := dj.slump(delKant, int64(cx), int64(cy), riktning)
	antal := mellan(r, dj.d.Portar)
	var ut []port
	for range antal * 4 { // några försök att få plats
		if len(ut) == antal {
			break
		}
		b := mellan(r, dj.d.Portbredd)
		f := 2 + r.IntN(dj.n-3-b)
		krock := false
		for _, p := range ut {
			if f < p.fran+p.bredd+2 && p.fran < f+b+2 {
				krock = true
			}
		}
		if !krock {
			ut = append(ut, port{f, b, rutaGolv})
		}
	}
	// Några portar är stängda, men minst en på kanten är öppen.
	oppna := len(ut)
	for i := range ut {
		if oppna > 1 && r.Float64() < dj.d.StangdPort {
			ut[i].ruta = dj.lottaStangd(r)
			oppna--
		}
	}
	return ut
}

// lottaStangd lottar sorten för en stängd port med vikterna, i en fast
// ordning.
func (dj *Djup) lottaStangd(r *rand.Rand) byte {
	sorter := []struct {
		namn string
		ruta byte
	}{{"rasad", rutaRas}, {"last", rutaGaller}, {"gomd", rutaDold}}
	summa := 0.0
	for _, s := range sorter {
		summa += dj.d.Stangda[s.namn]
	}
	v := r.Float64() * summa
	for _, s := range sorter {
		v -= dj.d.Stangda[s.namn]
		if v < 0 {
			return s.ruta
		}
	}
	return rutaDold
}

// sortFor lottar chunkens sort med temats vikter.
func (dj *Djup) sortFor(cx, cy int, r *rand.Rand, t *tema) string {
	if dj.arIngang(cx, cy) {
		return sortSalar
	}
	if r.Float64()*(t.Chunks.Salar+t.Chunks.Grottor) < t.Chunks.Salar {
		return sortSalar
	}
	return sortGrottor
}

// bygget är en chunk under bygget.
type bygget struct {
	n       int
	rutor   []byte
	r       *rand.Rand
	facklor [][3]int
	kistor  [][3]int
	cx, cy  int
	// skydd är rutorna en plats har (platser.go), där resten av
	// generatorn inte lägger något eget.
	skydd []bool
	// rum är salarnas rum och deras roller (rummen.go).
	rum []rumMedRoll
}

// skyddad är sant för en ruta i en plats.
func (b *bygget) skyddad(x, y int) bool {
	return b.skydd != nil && x >= 0 && y >= 0 && x < b.n && y < b.n && b.skydd[y*b.n+x]
}

func (b *bygget) satt(x, y int, v byte) {
	if x >= 0 && y >= 0 && x < b.n && y < b.n {
		b.rutor[y*b.n+x] = v
	}
}

func (b *bygget) at(x, y int) byte { return b.rutor[y*b.n+x] }

// inne är sant för en ruta som inte ligger på chunkens kant.
func (b *bygget) inne(x, y int) bool { return x >= 1 && y >= 1 && x < b.n-1 && y < b.n-1 }

// grav gräver golv i rektangeln, men aldrig på kanten.
func (b *bygget) grav(x0, y0, x1, y1 int) {
	for y := max(1, min(y0, y1)); y <= min(b.n-2, max(y0, y1)); y++ {
		for x := max(1, min(x0, x1)); x <= min(b.n-2, max(x0, x1)); x++ {
			if b.at(x, y) == rutaVagg {
				b.rutor[y*b.n+x] = rutaGolv
			}
		}
	}
}

// korridor gräver en vinkel mellan två punkter, först längs den ena axeln
// och sedan den andra, bred rutor bred.
func (b *bygget) korridor(a, c [2]int, bred int) {
	if b.r.IntN(2) == 0 {
		b.grav(a[0], a[1], c[0], a[1]+bred-1)
		b.grav(c[0], a[1], c[0]+bred-1, c[1])
	} else {
		b.grav(a[0], a[1], a[0]+bred-1, c[1])
		b.grav(a[0], c[1], c[0], c[1]+bred-1)
	}
}

// bind binder ihop punkterna med korridorer: ett träd över de närmaste,
// och några till som slingor.
func (b *bygget) bind(punkter [][2]int, bred [2]int, extra float64) {
	if len(punkter) < 2 {
		return
	}
	type par struct{ a, c, d int }
	var alla []par
	for i := range punkter {
		for j := i + 1; j < len(punkter); j++ {
			d := abs(punkter[i][0]-punkter[j][0]) + abs(punkter[i][1]-punkter[j][1])
			alla = append(alla, par{i, j, d})
		}
	}
	sort.SliceStable(alla, func(i, j int) bool { return alla[i].d < alla[j].d })
	grupp := make([]int, len(punkter))
	for i := range grupp {
		grupp[i] = i
	}
	var rot func(int) int
	rot = func(i int) int {
		for grupp[i] != i {
			i = grupp[i]
		}
		return i
	}
	for _, p := range alla {
		ra, rc := rot(p.a), rot(p.c)
		if ra != rc {
			grupp[ra] = rc
			b.korridor(punkter[p.a], punkter[p.c], mellan(b.r, bred))
		} else if b.r.Float64() < extra/float64(len(punkter)) {
			b.korridor(punkter[p.a], punkter[p.c], mellan(b.r, bred))
		}
	}
}

// bygg bygger chunken (cx, cy).
func (dj *Djup) bygg(cx, cy int) *Chunk {
	n := dj.n
	if !dj.inom(cx, cy) {
		return dj.berg(cx, cy)
	}
	r := dj.slump(delChunk, int64(cx), int64(cy))
	b := &bygget{n: n, rutor: make([]byte, n*n), r: r}
	for i := range b.rutor {
		b.rutor[i] = rutaVagg
	}
	t := dj.variantFor(dj.temaFor(cx, cy), cx, cy)
	sorten := dj.sortFor(cx, cy, r, t)
	b.cx, b.cy = cx, cy

	// Portarna: rutan på kanten blir golv, och punkten innanför binds ihop
	// med resten. En stängd port har sin ruta på kantens södra eller östra
	// sida, och en gång som slutar vid den på båda.
	var punkter [][2]int
	oppna := func(x, y, ix, iy int, v byte) {
		b.satt(x, y, v)
		punkter = append(punkter, [2]int{ix, iy})
	}
	for _, p := range dj.kantportar(cx, cy-1, false) { // norr
		for i := range p.bredd {
			oppna(p.fran+i, 0, p.fran+i, 1, p.ruta)
		}
	}
	for _, p := range dj.kantportar(cx, cy, false) { // söder
		for i := range p.bredd {
			oppna(p.fran+i, n-1, p.fran+i, n-2, rutaGolv)
		}
	}
	for _, p := range dj.kantportar(cx-1, cy, true) { // väster
		for i := range p.bredd {
			oppna(0, p.fran+i, 1, p.fran+i, p.ruta)
		}
	}
	for _, p := range dj.kantportar(cx, cy, true) { // öster
		for i := range p.bredd {
			oppna(n-1, p.fran+i, n-2, p.fran+i, rutaGolv)
		}
	}
	for _, p := range punkter {
		b.grav(p[0], p[1], p[0], p[1])
	}

	ingang := dj.arIngang(cx, cy)
	switch sorten {
	case sortSalar:
		dj.salar(b, &punkter, ingang, t)
	case sortGrottor:
		dj.grottor(b, &punkter, t)
	}
	var plats *ChunkPlats
	var platsLosa [][2]int
	var platsDekor []ChunkDekor
	var uppgang *ChunkUppgang
	if ingang {
		if dj.arNer(cx, cy) {
			b.satt(n/2, n/2, rutaNer)
		} else {
			b.satt(n/2, n/2, rutaTrappa)
		}
	} else {
		if typ := dj.platsFor(cx, cy); typ != nil {
			plats, platsLosa, platsDekor = dj.lagPlats(b, typ, dj.slump(delPlats, int64(cx), int64(cy), 1))
			b.tappaRollerI(plats)
		}
		dj.lagKlyftor(b, t, punkter)
		dj.lagVatten(b, t, punkter)
		uppgang = dj.lagUppgang(b, t, dj.slump(delUppgang, int64(cx), int64(cy), 1))
	}
	// Längre ner finns färre väggfacklor, utom i ingångsrummen (docs/botten.md).
	if f := dj.d.Nivaer.facklor(dj.niva(cy)); f < 1 && !ingang {
		fr := dj.slump(delNivaFacklor, int64(cx), int64(cy))
		b.facklor = slices.DeleteFunc(b.facklor, func([3]int) bool { return fr.Float64() >= f })
	}
	losa := append(dj.losaFacklor(b, cx, cy), platsLosa...)
	losa = append(losa, dj.rollensFacklor(b, losa)...)
	c := &Chunk{
		CX: cx, CY: cy, Sort: sorten, Tema: t.ID, Variant: t.variant, Rutor: b.rutor, Facklor: b.facklor, Kistor: b.kistor,
		KistForemal: dj.kistforemal(cx, cy, t.ID, b.kistor), Losa: losa, Fallor: dj.lottaFallor(b, cx, cy, losa),
	}
	dj.lottaKistorna(c)
	c.Varelser = dj.rollensVarelser(b, dj.lottaVarelser(b, cx, cy, t.Varelser))
	c.Rum = b.chunkRum()
	c.Dekor = append(dj.lottaDekor(b, t, losa, c.Fallor), platsDekor...)
	c.Plats = plats
	if b := dj.platser.bottenTyp(); plats != nil && b != nil && plats.ID == b.ID {
		// Bottens kista har hjärtstenen och mycket guld.
		for i, k := range c.Kistor {
			if k[0] >= plats.X && k[1] >= plats.Y && k[0] < plats.X+plats.W && k[1] < plats.Y+plats.H {
				c.Kistor[i][2] = b.KistGuld
				for len(c.KistForemal) <= i {
					c.KistForemal = append(c.KistForemal, "")
				}
				c.KistForemal[i] = b.KistForemal
				if i < len(c.KistSort) {
					c.KistSort[i] = "guld"
				}
			}
		}
	}
	c.Uppgang = uppgang
	c.Handelser = dj.lottaHandelse(b, t.ID, t.variant)
	// Rälsen går runt dekoren, de lösa facklorna, fällorna och
	// händelsepunkterna (banan.go).
	upptagen := map[[2]int]bool{}
	for _, e := range c.Dekor {
		if !e.Hog {
			upptagen[[2]int{e.X, e.Y}] = true
		}
	}
	for _, f := range c.Losa {
		upptagen[f] = true
	}
	for _, f := range c.Fallor {
		upptagen[[2]int{f.X, f.Y}] = true
	}
	for _, h := range c.Handelser {
		upptagen[[2]int{h.X, h.Y}] = true
	}
	c.Bana = dj.banaFor(b, t, func(x, y int) bool { return upptagen[[2]int{x, y}] })
	c.rensaBanan(dj)
	// Djuren och främlingen läggs sist, med egna slumpar, så att resten av
	// chunken blir som förut (djuren.go, framlingar.go). Främlingen står
	// inte på något annat.
	c.Djur = dj.lottaDjur(c)
	for _, k := range c.Kistor {
		upptagen[[2]int{k[0], k[1]}] = true
	}
	if ba := c.Bana; ba != nil {
		upptagen[[2]int{ba.X, ba.Y}] = true
		for _, r := range ba.Rals {
			upptagen[r] = true
		}
		if ba.Vinsch != nil {
			upptagen[*ba.Vinsch] = true
		}
	}
	if u := c.Uppgang; u != nil {
		upptagen[[2]int{u.X, u.Y}] = true
	}
	if p := c.Plats; p != nil {
		for y := p.Y; y < p.Y+p.H; y++ {
			for x := p.X; x < p.X+p.W; x++ {
				upptagen[[2]int{x, y}] = true
			}
		}
	}
	c.Framling = dj.lottaFramling(b, c, upptagen)
	return c
}

// berg är en chunk utanför nivåns ram: bara berg, med temat från trakten
// så att murarna har samma färg som innanför.
func (dj *Djup) berg(cx, cy int) *Chunk {
	rutor := make([]byte, dj.n*dj.n)
	for i := range rutor {
		rutor[i] = rutaVagg
	}
	return &Chunk{CX: cx, CY: cy, Sort: sortBerg, Tema: dj.temaFor(cx, cy).ID, Rutor: rutor}
}

// losaFacklor lägger släckta facklor på golvet, fler längre från
// ingångarna.
func (dj *Djup) losaFacklor(b *bygget, cx, cy int) [][2]int {
	l := dj.d.LosaFacklor
	snitt := l.Bas + l.PerChunkBort*float64(dj.Avstand(cx, cy))
	antal := min(l.Hogst, int(snitt))
	if b.r.Float64() < snitt-float64(int(snitt)) {
		antal = min(l.Hogst, antal+1)
	}
	var ut [][2]int
	for range antal * 20 {
		if len(ut) == antal {
			break
		}
		x, y := 1+b.r.IntN(b.n-2), 1+b.r.IntN(b.n-2)
		if b.at(x, y) == rutaGolv && !slices.Contains(ut, [2]int{x, y}) && !b.harKista(x, y) && !b.skyddad(x, y) {
			ut = append(ut, [2]int{x, y})
		}
	}
	return ut
}

// salar lägger ut rum och binder ihop dem och portarna med korridorer.
func (dj *Djup) salar(b *bygget, punkter *[][2]int, ingang bool, t *tema) {
	s := t.salar
	n := b.n
	var lagda []rum
	if ingang {
		g := dj.d.Ingangsrum
		lagda = append(lagda, rum{n/2 - g/2, n/2 - g/2, g, g, "rektangel"})
	}
	antal := mellan(b.r, s.Rum)
	for range antal * 8 {
		if len(lagda) >= antal+boolInt(ingang) {
			break
		}
		form, w, h := lottaRum(b.r, s, t.Former)
		if w > n-6 || h > n-6 {
			continue
		}
		x, y := 2+b.r.IntN(n-3-w), 2+b.r.IntN(n-3-h)
		krock := false
		for _, o := range lagda {
			if x < o.x+o.w+2 && o.x < x+w+2 && y < o.y+o.h+2 && o.y < y+h+2 {
				krock = true
			}
		}
		if !krock {
			lagda = append(lagda, rum{x, y, w, h, form})
		}
	}
	// Rummen lottar sina roller, alla utom ingångsrummet (rummen.go).
	for i, o := range lagda {
		var roll *Rumsroll
		if !ingang || i > 0 {
			roll = dj.lottaRoll(t.ID, o, b.cx, b.cy, i)
		}
		b.rum = append(b.rum, rumMedRoll{o, roll})
	}
	for _, o := range lagda {
		b.gravRum(o)
		*punkter = append(*punkter, [2]int{o.x + o.w/2, o.y + o.h/2})
	}
	b.bind(*punkter, s.Korridor, s.ExtraKorridorer)
	for _, o := range lagda {
		b.efterRum(o)
	}

	// Kistorna står i rummen, mot en mur.
	for i, o := range lagda {
		if ingang && i == 0 {
			continue // ingångsrummet har ingen
		}
		kista, guld := b.rum[i].roll.faktorer()
		dj.lagKista(b, o.x, o.y, o.w, o.h, kista, guld)
	}

	// Facklorna sitter på rummens norra och västra murar, där muren har golv
	// framför sig, och aldrig två bredvid varandra.
	for _, o := range lagda {
		var platser [][3]int
		for x := o.x; x < o.x+o.w; x++ {
			if y := o.y - 1; b.at(x, y) == rutaVagg && b.at(x, y+1) == rutaGolv && !b.harKista(x, y+1) {
				platser = append(platser, [3]int{x, y, facklaSoder})
			}
		}
		for y := o.y; y < o.y+o.h; y++ {
			if x := o.x - 1; b.at(x, y) == rutaVagg && b.at(x+1, y) == rutaGolv && !b.harKista(x+1, y) {
				platser = append(platser, [3]int{x, y, facklaOster})
			}
		}
		antal := mellan(b.r, s.Facklor)
		for range antal {
			if len(platser) == 0 {
				break
			}
			i := b.r.IntN(len(platser))
			f := platser[i]
			b.facklor = append(b.facklor, f)
			// Platserna bredvid den här tas bort.
			kvar := platser[:0]
			for _, p := range platser {
				if abs(p[0]-f[0])+abs(p[1]-f[1]) > 1 {
					kvar = append(kvar, p)
				}
			}
			platser = kvar
		}
	}
}

// grottor låter grottorna växa fram, fyller igen de minsta och binder ihop
// resten med portarna.
func (dj *Djup) grottor(b *bygget, punkter *[][2]int, t *tema) {
	g := t.grottor
	n := b.n
	for y := 1; y < n-1; y++ {
		for x := 1; x < n-1; x++ {
			if b.at(x, y) == rutaVagg && b.r.Float64() >= g.VaggFranBorjan {
				b.rutor[y*n+x] = rutaGolv
			}
		}
	}
	for range g.Varv {
		ny := make([]byte, len(b.rutor))
		copy(ny, b.rutor)
		for y := 1; y < n-1; y++ {
			for x := 1; x < n-1; x++ {
				vaggar := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if (dx != 0 || dy != 0) && b.at(x+dx, y+dy) != rutaGolv {
							vaggar++
						}
					}
				}
				if vaggar >= 5 {
					ny[y*n+x] = rutaVagg
				} else if vaggar <= 3 {
					ny[y*n+x] = rutaGolv
				}
			}
		}
		b.rutor = ny
	}
	// Portarnas rutor på kanten och innanför står kvar.
	for _, p := range *punkter {
		b.grav(p[0], p[1], p[0], p[1])
	}
	// Grottorna: de små fylls igen, och en punkt i var och en av de andra
	// binds ihop med portarna.
	sett := make([]bool, n*n)
	for y := 1; y < n-1; y++ {
		for x := 1; x < n-1; x++ {
			if sett[y*n+x] || b.at(x, y) != rutaGolv {
				continue
			}
			grotta := fyllGrotta(b, x, y, sett)
			harPort := false
			for _, p := range *punkter {
				for _, q := range grotta {
					if q == p {
						harPort = true
					}
				}
			}
			if len(grotta) < g.MinstaGrotta && !harPort {
				for _, q := range grotta {
					b.rutor[q[1]*n+q[0]] = rutaVagg
				}
				continue
			}
			if !harPort {
				*punkter = append(*punkter, grotta[b.r.IntN(len(grotta))])
			}
		}
	}
	b.bind(*punkter, [2]int{1, 1}, 0)
}

// fyllGrotta ger alla golvrutor inne i chunken som hänger ihop med (x, y).
func fyllGrotta(b *bygget, x, y int, sett []bool) [][2]int {
	var ut [][2]int
	ko := [][2]int{{x, y}}
	sett[y*b.n+x] = true
	for len(ko) > 0 {
		p := ko[0]
		ko = ko[1:]
		ut = append(ut, p)
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if b.inne(q[0], q[1]) && !sett[q[1]*b.n+q[0]] && b.at(q[0], q[1]) == rutaGolv {
				sett[q[1]*b.n+q[0]] = true
				ko = append(ko, q)
			}
		}
	}
	return ut
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// kontrollera letar efter värden i data/djupet.json som generatorn inte
// klarar av.
func (d *Djupdata) kontrollera(k *grund.Kontroll) {
	const fil = "djupet.json"
	par := func(namn string, v [2]int, lagst, hogst int) {
		if v[0] < lagst || v[1] < v[0] || v[1] > hogst {
			k.Fel(fil, "%s ska vara två tal från lägst till högst, %d–%d (%v)", namn, lagst, hogst, v)
		}
	}
	if d.Chunk < 16 || d.Chunk > 64 {
		k.Fel(fil, "chunk ska vara 16–64 (%d)", d.Chunk)
		return
	}
	par("portar", d.Portar, 1, 4)
	par("portbredd", d.Portbredd, 1, 3)
	if d.Ingangsrum < 3 || d.Ingangsrum%2 == 0 || d.Ingangsrum > d.Chunk-6 {
		k.Fel(fil, "ingangsrum ska vara ett udda tal, 3–%d (%d)", d.Chunk-6, d.Ingangsrum)
	}
	kontrolleraSalar(k, "salar", d.Salar, d.Chunk, par)
	if l := d.LosaFacklor; l.Bas < 0 || l.PerChunkBort < 0 || l.Hogst < 0 || l.Hogst > 10 {
		k.Fel(fil, "losa_facklor: bas och per_chunk_bort ska vara 0 eller mer, hogst 0–10")
	}
	kontrolleraGrottor(k, "grottor", d.Grottor)
	d.kontrolleraTeman(k, par)
	for _, namn := range moteslagen {
		m, ok := d.Motet[namn]
		if !ok {
			k.Fel(fil, "motet saknar %s", namn)
			continue
		}
		par("motet."+namn+".ingangar_avstand", m.IngangarAvstand, 2, 40)
		par("motet."+namn+".ingangar_rader", m.IngangarRader, 0, 20)
	}
	if len(d.Motet) != len(moteslagen) {
		k.Fel(fil, "motet ska ha precis %v", moteslagen)
	}
	if d.StangdPort < 0 || d.StangdPort > 0.5 {
		k.Fel(fil, "stangd_port ska vara 0–0,5 (%g)", d.StangdPort)
	}
	summa := 0.0
	for namn, v := range d.Stangda {
		if namn != "rasad" && namn != "last" && namn != "gomd" {
			k.Fel(fil, "stangda: okänd sort %q", namn)
		}
		if v < 0 {
			k.Fel(fil, "stangda.%s ska vara 0 eller mer", namn)
		}
		summa += v
	}
	if summa <= 0 {
		k.Fel(fil, "stangda: minst en sort behöver en vikt över 0")
	}
	d.Uppgangar.kontrollera(k, d.Teman)
	d.Gruvbanan.kontrollera(k, d)
}

// kontrolleraSalar letar efter siffror för salar som generatorn inte
// klarar av.
func kontrolleraSalar(k *grund.Kontroll, namn string, s Salardata, chunk int, par func(string, [2]int, int, int)) {
	par(namn+".rum", s.Rum, 1, 12)
	par(namn+".bredd", s.Bredd, 2, chunk/2)
	par(namn+".hojd", s.Hojd, 2, chunk/2)
	par(namn+".korridor", s.Korridor, 1, 3)
	par(namn+".facklor", s.Facklor, 0, 6)
	if s.ExtraKorridorer < 0 || s.ExtraKorridorer > 5 {
		k.Fel("djupet.json", "%s.extra_korridorer ska vara 0–5 (%g)", namn, s.ExtraKorridorer)
	}
}

// kontrolleraGrottor letar efter siffror för grottor som generatorn inte
// klarar av.
func kontrolleraGrottor(k *grund.Kontroll, namn string, g Grottdata) {
	const fil = "djupet.json"
	if g.VaggFranBorjan < 0.2 || g.VaggFranBorjan > 0.7 {
		k.Fel(fil, "%s.vagg_fran_borjan ska vara 0,2–0,7 (%g)", namn, g.VaggFranBorjan)
	}
	if g.Varv < 0 || g.Varv > 10 {
		k.Fel(fil, "%s.varv ska vara 0–10 (%d)", namn, g.Varv)
	}
	if g.MinstaGrotta < 0 || g.MinstaGrotta > 200 {
		k.Fel(fil, "%s.minsta_grotta ska vara 0–200 (%d)", namn, g.MinstaGrotta)
	}
}

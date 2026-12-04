package main

// Vandringen i djupet (docs/takten.md, docs/generatorn.md): var och en går
// ner vid sin ingång och går i realtid, ett steg i taget, åt ett håll
// eller mot en ruta runt väggarna. Den som står på sin ingång kan gå upp,
// och vandringen är slut när båda är uppe.
//
// Allt räknas i takter. Ett steg tar takter_per_steg takter, och sidan
// glider från rutan före steget till rutan efter på den tiden.

import (
	"container/heap"
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"djupet/grund"
)

// hallen är de fyra riktningarna, med hur ett steg ändrar rutan.
var hallen = map[string][2]int{"n": {0, -1}, "o": {1, 0}, "s": {0, 1}, "v": {-1, 0}}

// langstBort är hur långt bort en ruta i ett önskemål får ligga, i rutor
// åt varje håll.
const langstBort = 1 << 20

// sokgrans är hur många rutor sökningen efter en väg högst går igenom.
const sokgrans = 20000

// vandrare är en plats i djupet.
type vandrare struct {
	Klass  string `json:"klass"`
	Liv    int    `json:"liv"`
	MaxLiv int    `json:"maxLiv"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	FranX  int    `json:"franX"` // rutan före det senaste steget
	FranY  int    `json:"franY"`
	Steg   int    `json:"steg"`           // takten då det senaste steget togs
	Hall   string `json:"hall,omitempty"` // går åt det här hållet tills något annat önskas
	// Minst är hållet från det senaste g:, tills ett steg åt det hållet är
	// taget. Ett kort tryck på en piltangent, där sta kommer i samma takt
	// som g:, ger på så sätt ändå ett steg.
	Minst string  `json:"minst,omitempty"`
	Mal   *[2]int `json:"mal,omitempty"` // går mot den här rutan
	Uppe  bool    `json:"uppe,omitempty"`
	Dod   bool    `json:"dod,omitempty"`
	// Kvar är sant för den som var nere när natten tog slut (natten.go),
	// eller som lämnade vandringen i pausmenyn (Lamnade, docs/ljudet.md).
	Kvar    bool `json:"kvar,omitempty"`
	Lamnade bool `json:"lamnade,omitempty"`
	// Sporer är takterna facklan lyser kortare för sporerna, och
	// HandelseTakt takten för den senaste händelsen (handelser.go).
	Sporer       int `json:"sporer,omitempty"`
	HandelseTakt int `json:"handelseTakt,omitempty"`

	// Striden (strid.go): takten för det senaste slaget, den senaste
	// striden, när vandraren senast träffades och när hen dog; varelsen
	// hen anfaller; och guldet hen bär.
	Slag     int `json:"slag"`
	Strid    int `json:"strid"`
	Traffad  int `json:"traffad,omitempty"`
	DogTakt  int `json:"dogTakt,omitempty"`
	Anfaller int `json:"anfaller,omitempty"`
	Guld     int `json:"guld,omitempty"`
	// Fällorna: de vandraren känner till, och till vilken takt hen sitter
	// fast eller går långsamt (fallor.go).
	Kanda       map[string]bool `json:"kanda,omitempty"`
	FastTill    int             `json:"fastTill,omitempty"`
	LangsamTill int             `json:"langsamTill,omitempty"`
	// Oppnar är kistan vandraren håller på att öppna (skatter.go).
	Oppnar *oppning `json:"oppnar,omitempty"`
	Ingang [2]int   `json:"ingang"`
	// Uppgangar är vägarna upp vandraren har sett, utom den egna ingången
	// (uppgangar.go).
	Uppgangar [][2]int `json:"uppgangar,omitempty"`

	// Djupast är den djupaste nivån vandraren har kommit till, och
	// Nertrappor trapporna ner hen har sett (nivaer.go).
	Djupast int `json:"djupast,omitempty"`
	// Borjan är nivån vandringen började på med -niva, 0 överst
	// (docs/djupet-och-tyngden.md, steg 3).
	Borjan     int      `json:"borjan,omitempty"`
	Nertrappor [][2]int `json:"nertrappor,omitempty"`
	// Nedfarter är gruvbanans nedfarter hen har sett (banan.go).
	Nedfarter [][2]int `json:"nedfarter,omitempty"`
	// Skrammel är nedfarterna hen har hört innan hen såg dem (banan.go).
	Skrammel [][2]int `json:"skrammel,omitempty"`
	// Drag är trapporna ner hen har känt draget från (docs/trapporna.md).
	Drag [][2]int `json:"drag,omitempty"`
	// DragFran är chunken där hen kände draget senast, DragAvst hur långt
	// det var till trappan då, och DragTakt takten (docs/provspelet-6.md):
	// draget känns igen när hen har gått ifrån utan att komma närmare.
	DragFran [2]int `json:"dragFran,omitempty"`
	DragAvst int    `json:"dragAvst,omitempty"`
	DragTakt int    `json:"dragTakt,omitempty"`
	// På en nivå längre ner är NivaStart trappan hen kom ner för, som
	// avståndet räknas från (nivaer.go).
	NivaStart *[2]int `json:"nivaStart,omitempty"`
	// Det simuleringen räknar: hur långt från ingången vandraren kom som
	// längst, hur många facklor hen tog, och om hen har gått i mörker.
	LangstBort int  `json:"langstBort,omitempty"`
	TogFacklor int  `json:"togFacklor,omitempty"`
	Morker     bool `json:"morker,omitempty"`

	// Sett är det vandraren har sett, en bitmask per chunk (sikt.go).
	Sett map[string][]uint64 `json:"sett,omitempty"`
	// Teman är temana vandraren har kommit in i under vandringen, i den
	// ordningen (teman.go), och Platser chunkarna med de platser hen har
	// sett (platser.go).
	Teman []string `json:"teman,omitempty"`
	// Varianter är temanas varianter vandraren har kommit in i
	// (docs/rummen.md).
	Varianter []string `json:"varianter,omitempty"`
	Platser   []string `json:"platser,omitempty"`
	// Nalar är nålarna vandraren har satt på pergamentet (pergamentet.go).
	Nalar []nal `json:"nalar,omitempty"`
	// Vag är vandrarens väg, en ruta per steg med takten, Hojd spelkorten
	// hen fick, och UppeTakt när hen gick upp (kronika.go).
	Vag      [][3]int `json:"vag,omitempty"`
	Hojd     []hojd   `json:"hojd,omitempty"`
	UppeTakt int      `json:"uppeTakt,omitempty"`
	// SaltaHjartan är hur många hjärtan vandraren har sålt till den
	// handelsresande (framlingar.go).
	SaltaHjartan int `json:"saltaHjartan,omitempty"`
	// Fangade är takten då håven senast fångade ett djur, och KanarieTyst
	// och KanarieLat om kanariefågeln har tystnat och när den senast
	// sjöng (bruket.go).
	Fangade     int  `json:"fangade,omitempty"`
	KanarieTyst bool `json:"kanarieTyst,omitempty"`
	KanarieLat  int  `json:"kanarieLat,omitempty"`
	// SvarTakt är takten då vandraren senast fick veta att ett önskemål
	// inte gjorde något (lobby.svara).
	SvarTakt int `json:"svarTakt,omitempty"`
	// ForTung är om packningen var för tung förra takten, så att journalen
	// säger det när det ändras (kannaTyngden i foremal.go).
	ForTung bool `json:"forTung,omitempty"`
	// DogAv är vad som dödade vandraren (v:varelse eller f:fälla).
	DogAv string `json:"dogAv,omitempty"`
	// HorsTakt är takten då journalen senast sa att vandraren hörde något
	// genom väggarna, och Samtal främlingen hen talar med (lever.go,
	// framlingar.go).
	HorsTakt int     `json:"horsTakt,omitempty"`
	Samtal   *samtal `json:"samtal,omitempty"`

	// Fackla är så många takter den tända facklan har kvar, och Facklor
	// hur många släckta vandraren bär.
	Fackla  int `json:"fackla"`
	Facklor int `json:"facklor"`
	// Ryggsack är föremålen vandraren bär (foremal.go), och StegTakter hur
	// många takter det senaste steget tog, så att sidan låter figuren glida
	// lika länge.
	Ryggsack   []foremal `json:"ryggsack,omitempty"`
	StegTakter int       `json:"stegTakter,omitempty"`
	// Gavs är sant när vandraren fick föremål från början med -ge.
	Gavs bool `json:"gavs,omitempty"`
	// Pa är det vandraren har på sig (dockan.go), Slackt takterna som är
	// kvar på facklan som släcktes när vänster hand togs, och Brann hur
	// långt facklan har kommit mot nästa takt när den brinner långsammare.
	Pa     []foremal `json:"pa,omitempty"`
	Slackt int       `json:"slackt,omitempty"`
	Brann  float64   `json:"brann,omitempty"`
	// Verkan är det vandraren har druckit och som verkar en stund
	// (drycker.go).
	Verkan []verkan `json:"verkan,omitempty"`
	// Dyrkar är gallret vandraren dyrkar upp (verkan.go).
	Dyrkar *dyrkning `json:"dyrkar,omitempty"`
	// Vevar är vinschen vandraren vevar vid gruvbanan (banan.go).
	Vevar *vevning `json:"vevar,omitempty"`
	// nu är takten just nu, för det som verkar en stund.
	nu int
	// vag är vägen till målet, som söks en gång och följs steg för steg,
	// och sikt det vandraren ser. De sparas inte i bilden; de räknas igen
	// när de behövs.
	vag    [][2]int
	vagMal [2]int
	sikt   *sikt
	// kort är de senaste spelkorten (spelkort.go), och ljud de senaste
	// ljuden från händelserna, som sidan spelar (handelser.go).
	kort []spelkort
	ljud []ljudvy
}

// vandring är en vandring i djupet. Djupet själv sparas inte; det byggs
// igen från fröet och mötesläget.
type vandring struct {
	V    map[int]*vandrare `json:"v"` // på plats
	Mote string            `json:"mote"`
	// Borta är facklorna som har tagits från väggarna eller golvet, på
	// sina rutor i djupet. Det är det enda i djupet som ändras än.
	Borta [][2]int `json:"borta,omitempty"`
	// Varelser är varelserna som har vaknat, Vakna chunkarna vars varelser
	// har vaknat, och NastaID numret nästa varelse får.
	Varelser []*varelse      `json:"varelser,omitempty"`
	Vakna    map[string]bool `json:"vakna,omitempty"`
	// Vaknat är sant när någon har tagit ur kistan längst ner och djupet
	// har vaknat (docs/botten.md, steg 4).
	Vaknat bool `json:"vaknat,omitempty"`
	// Hogar är guld och packningar som ligger på golvet (strid.go), och
	// Utlosta fällorna som har slagit till (fallor.go).
	Hogar   []*hog          `json:"hogar,omitempty"`
	Utlosta map[string]bool `json:"utlosta,omitempty"`
	// NastaForemal är numret det senaste föremålet fick (foremal.go).
	NastaForemal int `json:"nastaForemal,omitempty"`
	// Uppsatta är facklorna vandrarna har satt upp på murarna (sparen.go).
	Uppsatta []*uppsatt `json:"uppsatta,omitempty"`
	// Kronika är krönikan, byggd när vandringen tog slut (kronika.go).
	Kronika *kronika `json:"kronika,omitempty"`
	// Natt är natten, nil för en vandring utan gräns (natten.go).
	Natt *natt `json:"natt,omitempty"`
	// Handelser är händelsepunkterna som har skett, och Oppnade de gömda
	// portarna de har öppnat (handelser.go).
	Handelser map[string]bool `json:"handelser,omitempty"`
	Oppnade   [][2]int        `json:"oppnade,omitempty"`
	// Rasade är trapporna ner som vandraren har fått att rasa med spaden
	// (docs/hjartstenen.md, steg 2).
	Rasade [][2]int `json:"rasade,omitempty"`
	// Rep är repen man har klättrat ner längs i klyftorna (nivaer.go).
	Rep []repNer `json:"rep,omitempty"`
	// Banor är var gruvbanans vagnar står och hur långt vinscharna har
	// vevat, efter chunken med nedfarten (banan.go), och ljudet det som
	// varelserna hör i takten.
	Banor map[string]*banlage `json:"banor,omitempty"`
	// HandelseNar är takten då en händelse som kan ske igen senast skedde
	// (handelser.go, igen_sekunder).
	HandelseNar map[string]int `json:"handelseNar,omitempty"`
	// Djur är djuren som har vaknat (djuren.go), Framlingar det som har
	// hänt med främlingarna och Handlare den handelsresandes packning
	// (framlingar.go).
	Djur       []*djur                  `json:"djur,omitempty"`
	Framlingar map[string]*framlingLage `json:"framlingar,omitempty"`
	Handlare   *handlare                `json:"handlare,omitempty"`
	// Det vandraren har lagt ut, elden som brinner, betena, väggfacklorna
	// som har slocknat (och kan tändas igen) och de som har tänts igen
	// (bruket.go).
	Utlagda   []*utlagd  `json:"utlagda,omitempty"`
	Eldar     []*eld     `json:"eldar,omitempty"`
	Beten     []*bete    `json:"beten,omitempty"`
	Slocknade [][2]int   `json:"slocknade,omitempty"`
	Atertanda []atertand `json:"atertanda,omitempty"`
	// kom är det som sover i hjärtat när det just har kommit upp efter
	// vandraren, så att lobbyn säger det (lever.go).
	kom     []*varelse
	ljudet  []skrammel
	nastaID int
	djup    *Djup
}

// vandrare går igenom vandrarna i platsernas ordning. En map går igenom
// i slumpad ordning, och samma frö ska ge samma vandring.
func (w *vandring) vandrare() iter.Seq2[int, *vandrare] {
	return func(yield func(int, *vandrare) bool) {
		for _, nr := range slices.Sorted(maps.Keys(w.V)) {
			if !yield(nr, w.V[nr]) {
				return
			}
		}
	}
}

// nyVandring bygger djupet och ställer var och en vid sin ingång.
func nyVandring(k *grund.Kvall, d *Data, mote string, klass map[int]string) *vandring {
	w := &vandring{V: map[int]*vandrare{}, Mote: mote}
	w.byggDjupet(k, d)
	for _, p := range k.Platser() {
		g := w.djup.Ingang(p.Nr)
		// Steg står så långt bak att det första steget kan tas direkt.
		c := d.klass(klass[p.Nr])
		v := &vandrare{
			Klass: c.ID, Liv: d.Strid.Liv + c.Liv, MaxLiv: d.Strid.Liv + c.Liv, Slag: -1000,
			X: g[0], Y: g[1], FranX: g[0], FranY: g[1], Ingang: g, Steg: -d.Takt.TakterPerSteg, Fackla: d.takter(d.Sikten.Brinntid),
		}
		w.V[p.Nr] = v
	}
	return w
}

// byggDjupet lägger ut djupet för vandringens frö och mötesläge.
func (w *vandring) byggDjupet(k *grund.Kvall, d *Data) {
	w.djup = nyttDjup(k.Fro.Nu, &d.Djupet, w.Mote)
	w.djup.vaggfacklaRadie = d.Sikten.VaggfacklaRadie
	w.djup.varelser = &d.Varelser
	w.djup.skatter = &d.Skatter
	w.djup.platser = &d.Platser
	w.djup.rummen = &d.Rummen
	w.djup.handelser = &d.Handelser
	w.djup.fallor = &d.Fallor
	w.djup.foremal = &d.Foremal
	w.djup.djur = &d.Djuren
	w.djup.framlingar = &d.Framlingarna
	// Portarna öppnas sist: oppna bygger chunken, och den ska byggas med
	// fällorna och föremålen, som när porten öppnades (docs/provspelet-5.md).
	for _, q := range w.Oppnade {
		w.djup.oppna(q)
	}
	for _, q := range w.Rasade {
		w.djup.rasa(q)
	}
	for _, r := range w.Rep {
		w.djup.lagRep(r)
	}
	for _, e := range w.Varelser {
		w.nastaID = max(w.nastaID, e.ID)
	}
	for _, p := range w.Borta {
		w.djup.borta[p] = true
	}
	w.djup.schaktSken = d.Natten.SchaktSken
	if w.Natt != nil {
		w.djup.schakt = w.Natt.Schakt
	}
	w.djup.uppsatta, w.djup.uppsattHall = map[[2]int]bool{}, map[[2]int]int{}
	for _, u := range w.Uppsatta {
		p := [2]int{u.X, u.Y}
		w.djup.uppsattHall[p] = u.Hall
		if u.Slocknar > k.Takt() {
			w.djup.uppsatta[p] = true
		}
	}
}

// takter räknar om sekunder till takter med takten i data/takt.json.
func (d *Data) takter(s float64) int { return int(s*float64(d.Takt.TakterISekunden) + 0.5) }

// branna låter facklan brinna en takt. När den slocknar tänds nästa ur
// packningen.
func (v *vandrare) branna(d *Data) {
	if v.Fackla > 0 {
		// En lykta brinner långsammare (brinntid i foremal.json).
		v.Brann += 1 / max(0.1, d.varde(v, "brinntid", 1))
		for v.Brann >= 1 && v.Fackla > 0 {
			v.Fackla--
			v.Brann--
		}
	}
	if v.Fackla == 0 && v.Facklor == 0 && v.Slackt == 0 {
		v.Morker = true
	}
	// Med en sköld i vänster hand tänds ingen ny av sig själv.
	if v.Fackla == 0 && v.Facklor > 0 && !v.handenUpptagen(d) {
		v.Facklor--
		v.Fackla = d.takter(d.Sikten.Brinntid)
	}
}

// tand tänder en ny fackla ur packningen; den gamla kastas.
func (v *vandrare) tand(d *Data) {
	if v.Facklor > 0 {
		v.Facklor--
		v.Fackla = d.takter(d.Sikten.Brinntid)
	}
}

// vaggfackla ger väggfacklan vandraren står framför, om det finns någon
// som sitter kvar: rutan den sitter på.
func (w *vandring) vaggfackla(v *vandrare) ([2]int, bool) {
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Facklor {
				p := [2]int{bx*n + f[0], by*n + f[1]}
				if facklansRuta(p[0], p[1], f[2]) == [2]int{v.X, v.Y} && !dj.borta[p] {
					return p, true
				}
			}
		}
	}
	return [2]int{}, false
}

// taBort tar en fackla ur djupet, för båda.
func (w *vandring) taBort(p [2]int, vagg bool) {
	w.djup.borta[p] = true
	w.Borta = append(w.Borta, p)
	if vagg {
		w.djup.ljusversion++
	}
}

// ta tar väggfacklan vandraren står framför: den egna facklan blir full,
// och väggen blir mörk.
func (w *vandring) ta(v *vandrare, d *Data) bool {
	p, ok := w.vaggfackla(v)
	if !ok {
		return false
	}
	w.taBort(p, true)
	v.Fackla = d.takter(d.Sikten.Brinntid)
	v.TogFacklor++
	return true
}

// plocka tar upp en släckt fackla där vandraren står, om packningen har
// plats.
func (w *vandring) plocka(v *vandrare, d *Data) bool {
	if v.Facklor >= d.Sikten.FacklorMax {
		return false
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for _, l := range dj.Chunk(cx, cy).Losa {
		p := [2]int{cx*n + l[0], cy*n + l[1]}
		if p == [2]int{v.X, v.Y} && !dj.borta[p] {
			w.taBort(p, false)
			v.Facklor++
			return true
		}
	}
	return false
}

// sikten ger det vandraren ser, och räknar det om det behövs.
func (w *vandring) sikten(v *vandrare, d *Data) *sikt {
	w.uppdateraSikt(v, v.radie(d), max(2, d.Sikten.SiktMax+int(d.varde(v, "sikt", 0))))
	return v.sikt
}

// radie är hur långt vandrarens fackla lyser: hela radien tills den börjar
// slockna, sedan mindre och mindre, och när den har slocknat bara det
// närmaste.
func (v *vandrare) radie(d *Data) int {
	// Sporerna gör att facklan lyser kortare en stund (handelser.go).
	if m := v.sporerMinus(d); m > 0 {
		return max(1, v.radieUtanSporer(d)-m)
	}
	return v.radieUtanSporer(d)
}

// radieUtanSporer är hur långt facklan lyser, utan sporerna.
func (v *vandrare) radieUtanSporer(d *Data) int {
	s := d.Sikten
	if v.Fackla <= 0 {
		// Ugglemasken och ugglebrygden ser i mörkret (docs/fler-foremal.md).
		return min(s.SiktMax, s.RadieSlocknad+int(d.varde(v, "morker", 0)))
	}
	sista := d.takter(s.SlocknarSista)
	full := min(s.SiktMax, s.Radie+int(d.varde(v, "radie", 0)))
	if v.Fackla >= sista || sista == 0 {
		return full
	}
	return s.RadieSlocknande + ((full-s.RadieSlocknande)*v.Fackla+sista-1)/sista
}

// taktslump ger slumpen för något under vandringen: den beror bara på
// fröet, takten och delarna (vem det gäller och varför), så att samma frö
// ger samma vandring. En gemensam slump gjorde att en dragning till, som
// ett namn när en sida ansluter, ändrade allt efter den
// (docs/losa-tradar-2.md).
func taktslump(k *grund.Kvall, delar ...int64) *rand.Rand {
	return grund.Delslump(k.Fro.Nu, append([]int64{delTaktslump, int64(k.Takt())}, delar...)...)
}

// Vad slumpen under vandringen gäller, som en av delarna i taktslump.
const (
	slumpAIVanta int64 = iota + 1
	slumpAIUtforska
	slumpAILyssna
	slumpAIGe
	slumpAIFolja
	slumpVarelse
	slumpStrid
	slumpNatt
	slumpDryck
	_ // förut väckelsen, som är borta
	slumpKlyfta
	slumpTva
	slumpDjur
	slumpHandlare
	slumpKanarie
)

// lotta ger ett tal mellan de två, med slumpen r.
func lotta(r *rand.Rand, mellan [2]float64) float64 {
	return mellan[0] + r.Float64()*(mellan[1]-mellan[0])
}

// tolkaOnskan läser ett önskemål. Svarar med vad det är och, för en ruta,
// vilken: g (gå åt hall), m (gå till rutan), sta eller upp.
func tolkaOnskan(o string) (typ, hall string, ruta [2]int, ok bool) {
	switch {
	case o == "sta" || o == "upp" || o == "ta" || o == "tand" || o == "l" || o == "ner" || o == "lamna":
		return o, "", ruta, true
	case strings.HasPrefix(o, "nal:"):
		_, ok := tolkaNal(o)
		return "nal", "", ruta, ok
	case strings.HasPrefix(o, "a:"):
		_, ok := tolkaAnfall(o)
		return "a", "", ruta, ok
	case strings.HasPrefix(o, "pa:") || strings.HasPrefix(o, "av:"):
		sort, _, ok := tolkaDockan(o)
		return sort, "", ruta, ok
	case strings.HasPrefix(o, "k:") || strings.HasPrefix(o, "p:") || strings.HasPrefix(o, "s:"):
		sort, _, _, _, ok := tolkaForemal(o)
		return sort, "", ruta, ok
	case strings.HasPrefix(o, "t:"):
		_, ok := tolkaVal(o)
		return "t", "", ruta, ok
	case strings.HasPrefix(o, "kk:"):
		_, _, ok := tolkaKast(o)
		return "kk", "", ruta, ok
	case strings.HasPrefix(o, "b:"):
		_, _, ok := tolkaBlanda(o)
		return "b", "", ruta, ok
	case strings.HasPrefix(o, "g:"):
		h := o[2:]
		_, ok := hallen[h]
		return "g", h, ruta, ok
	case strings.HasPrefix(o, "m:"):
		x, y, hittad := strings.Cut(o[2:], ",")
		if !hittad {
			return "", "", ruta, false
		}
		xi, err1 := strconv.Atoi(x)
		yi, err2 := strconv.Atoi(y)
		if err1 != nil || err2 != nil || abs(xi) > langstBort || abs(yi) > langstBort {
			return "", "", ruta, false
		}
		return "m", "", [2]int{xi, yi}, true
	}
	return "", "", ruta, false
}

// onska tar ett önskemål som redan är kontrollerat. Svarar sant när
// vandraren gick upp.
// kanUpp är sant när vandraren står på en uppgång (uppgangar.go).
func (v *vandrare) onska(o string, kanUpp bool) bool {
	typ, hall, ruta, _ := tolkaOnskan(o)
	switch typ {
	case "g":
		v.Hall, v.Mal, v.Minst = hall, nil, hall
	case "m":
		v.Hall, v.Mal, v.Minst = "", &ruta, ""
		if ruta == [2]int{v.X, v.Y} {
			v.Mal = nil
		}
	case "sta":
		v.Hall, v.Mal = "", nil
	case "upp":
		if kanUpp {
			v.Uppe = true
			v.Hall, v.Mal, v.Minst = "", nil, ""
			v.FranX, v.FranY = v.X, v.Y
			return true
		}
	}
	return false
}

// upptagen är sant när en annan vandrare som är nere står på rutan.
func (w *vandring) upptagen(nr, x, y int) bool {
	for n, v := range w.vandrare() {
		if n != nr && !v.Uppe && !v.Dod && v.X == x && v.Y == y {
			return true
		}
	}
	return false
}

// nastaRuta ger rutan vandraren vill ta nästa steg till, och om den vill
// gå. Mot en ruta är det första steget på den kortaste vägen runt
// väggarna; finns ingen väg glömmer vandraren målet.
func (w *vandring) nastaRuta(v *vandrare) (int, int, bool) {
	if d, ok := hallen[v.Hall]; ok {
		return v.X + d[0], v.Y + d[1], true
	}
	if d, ok := hallen[v.Minst]; ok && v.Mal == nil {
		return v.X + d[0], v.Y + d[1], true
	}
	if v.Mal == nil {
		return 0, 0, false
	}
	har := [2]int{v.X, v.Y}
	if len(v.vag) == 0 || v.vagMal != *v.Mal || avstand(v.vag[0], har) != 1 || !w.djup.Gangbar(v.vag[0][0], v.vag[0][1]) {
		if !w.djup.Gangbar(v.Mal[0], v.Mal[1]) {
			v.Mal, v.vag = nil, nil // en mur går man inte till
			return 0, 0, false
		}
		// Vägen går runt fällor vandraren känner till och som inte har
		// slagit till, och runt en varelse som inte jagar och inte är
		// målet, så att den som går förbi något som sover inte väcker det.
		mal := *v.Mal
		undvik := func(p [2]int) bool {
			if e := w.varelseVid(p[0], p[1]); e != nil && e.Jagar < 0 && p != mal {
				return true
			}
			return v.Kanda[chunkNyckel(p[0], p[1])] && !w.Utlosta[chunkNyckel(p[0], p[1])] || w.framlingVid(p) != nil
		}
		vag, ok := w.djup.vagenUndvik(har, *v.Mal, undvik)
		if !ok {
			// Ingen hel väg inom sökgränsen: gå mot den ruta som ligger
			// närmast målet, och sök igen därifrån.
			vag = w.djup.narmare(har, *v.Mal, undvik)
			if len(vag) == 0 {
				v.Mal, v.vag = nil, nil
				return 0, 0, false
			}
		}
		v.vag, v.vagMal = vag, *v.Mal
	}
	return v.vag[0][0], v.vag[0][1], true
}

// stega tar ett steg för vandraren om det är dags och rutan är fri. Står
// en varelse där svarar den med varelsen, som vandraren då anfaller.
func (w *vandring) stega(nr int, v *vandrare, takt int, d *Data) *varelse {
	tps := d.Takt.TakterPerSteg
	if takt < v.LangsamTill {
		tps *= 2
	}
	tps += v.extraTakter(d) // den som bär för mycket
	// I grunt vatten tar steget dubbelt så lång tid: steget dit glider
	// långsamt, och nästa får vänta lika länge (terrang.go).
	// Vadarstövlarna gör det mindre (vatten i foremal.json).
	vatten := int(float64(tps)*d.varde(v, "vatten", 1) + 0.5)
	vantar := tps
	if w.djup.IVatten(v.X, v.Y) {
		vantar += vatten
	}
	if v.Uppe || v.Dod || takt < v.FastTill || takt-v.Steg < vantar {
		return nil
	}
	x, y, ska := w.nastaRuta(v)
	// Steget för ett kort tryck tas en gång, eller inte alls om det inte
	// går: mot en mur, en varelse (som då får ett slag) eller den andra.
	minst := v.Hall == "" && v.Mal == nil && v.Minst != ""
	if minst || v.Hall == v.Minst {
		v.Minst = ""
	}
	// En främling står i vägen som en vägg (framlingar.go).
	if !ska || !w.djup.Gangbar(x, y) || w.framlingVid([2]int{x, y}) != nil {
		return nil // väntar, som mot en vägg
	}
	if e := w.varelseVid(x, y); e != nil {
		// På väg till en annan ruta går vandraren runt en varelse som inte
		// jagar, i stället för att slå den; vägen söks om i nästa takt.
		if v.Hall == "" && v.Mal != nil && *v.Mal != [2]int{x, y} && e.Jagar < 0 {
			v.vag = nil
			return nil
		}
		return e
	}
	if w.upptagen(nr, x, y) {
		// Två som möts ansikte mot ansikte tränger sig förbi varandra och
		// byter ruta; annars väntar den här.
		w.forbi(nr, v, x, y, takt, d)
		return nil
	}
	w.flytta(v, x, y, takt)
	v.StegTakter = tps
	if w.djup.IVatten(x, y) {
		v.StegTakter += vatten
	}
	return nil
}

// forbi låter vandraren och den som står på (x, y) byta ruta, om den andra
// också är redo att ta ett steg och vill till vandrarens ruta.
func (w *vandring) forbi(nr int, v *vandrare, x, y, takt int, d *Data) {
	for n, o := range w.vandrare() {
		if n == nr || o.Uppe || o.Dod || o.X != x || o.Y != y || takt-o.Steg < d.Takt.TakterPerSteg {
			continue
		}
		ox, oy, ska := w.nastaRuta(o)
		if !ska || ox != v.X || oy != v.Y {
			return
		}
		vx, vy := v.X, v.Y
		w.flytta(v, x, y, takt)
		w.flytta(o, vx, vy, takt)
		v.StegTakter, o.StegTakter = d.Takt.TakterPerSteg, d.Takt.TakterPerSteg
		return
	}
}

// flytta tar vandraren ett steg till (x, y).
func (w *vandring) flytta(v *vandrare, x, y, takt int) {
	v.FranX, v.FranY = v.X, v.Y
	v.X, v.Y = x, y
	v.Steg = takt
	v.laggVag(takt)
	fran := v.Ingang
	if v.NivaStart != nil {
		fran = *v.NivaStart
	}
	v.LangstBort = max(v.LangstBort, avstand([2]int{x, y}, fran))
	if len(v.vag) > 0 && v.vag[0] == [2]int{x, y} {
		v.vag = v.vag[1:]
	}
	if v.Mal != nil && *v.Mal == [2]int{x, y} {
		v.Mal = nil
	}
}

// vagen ger den kortaste vägen från a till b runt väggarna (A*), utan a
// och med b, och om det finns någon väg inom sökgränsen.
func (dj *Djup) vagen(a, b [2]int) ([][2]int, bool) { return dj.vagenUndvik(a, b, nil) }

// vagenUndvik är vagen, men går inte genom rutor där undvik är sant, utom
// målet självt.
func (dj *Djup) vagenUndvik(a, b [2]int, undvik func([2]int) bool) ([][2]int, bool) {
	if a == b || !dj.Gangbar(b[0], b[1]) {
		return nil, false
	}
	fran := map[[2]int][2]int{a: a}
	kostnad := map[[2]int]int{a: 0}
	ko := &sokko{{a, avstand(a, b)}}
	ordning := 0
	for ko.Len() > 0 && ordning < sokgrans {
		p := heap.Pop(ko).(soknod).p
		ordning++
		if p == b {
			var vag [][2]int
			for ; p != a; p = fran[p] {
				vag = append(vag, p)
			}
			slices.Reverse(vag)
			return vag, true
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + d[0], p[1] + d[1]}
			if !dj.Gangbar(q[0], q[1]) || undvik != nil && q != b && undvik(q) {
				continue
			}
			ny := kostnad[p] + 1
			if dj.IVatten(q[0], q[1]) {
				ny++ // grunt vatten tar dubbelt så lång tid
			}
			if g, sett := kostnad[q]; sett && g <= ny {
				continue
			}
			kostnad[q], fran[q] = ny, p
			heap.Push(ko, soknod{q, ny + avstand(q, b)})
		}
	}
	return nil, false
}

// narmare ger vägen till den ruta inom sökgränsen som ligger närmast b,
// för ett mål som ligger för långt bort för att hitta hela vägen, eller
// ingenting om ingen ruta ligger närmare än a.
func (dj *Djup) narmare(a, b [2]int, undvik func([2]int) bool) [][2]int {
	fran := map[[2]int][2]int{a: a}
	ko := [][2]int{a}
	bast, bastAvst := a, avstand(a, b)
	for len(ko) > 0 && len(fran) < sokgrans/4 {
		p := ko[0]
		ko = ko[1:]
		if d := avstand(p, b); d < bastAvst {
			bast, bastAvst = p, d
		}
		for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{p[0] + h[0], p[1] + h[1]}
			if _, sett := fran[q]; sett || !dj.Gangbar(q[0], q[1]) || undvik != nil && undvik(q) {
				continue
			}
			fran[q] = p
			ko = append(ko, q)
		}
	}
	var vag [][2]int
	for p := bast; p != a; p = fran[p] {
		vag = append(vag, p)
	}
	slices.Reverse(vag)
	return vag
}

func avstand(a, b [2]int) int { return abs(a[0]-b[0]) + abs(a[1]-b[1]) }

// soknod och sokko är kön i sökningen, med den lägsta uppskattningen först
// och, vid lika, den som kom först.
type soknod struct {
	p [2]int
	f int
}

type sokko []soknod

func (s sokko) Len() int { return len(s) }
func (s sokko) Less(i, j int) bool {
	if s[i].f != s[j].f {
		return s[i].f < s[j].f
	}
	if s[i].p[1] != s[j].p[1] {
		return s[i].p[1] < s[j].p[1]
	}
	return s[i].p[0] < s[j].p[0]
}
func (s sokko) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s *sokko) Push(x any)   { *s = append(*s, x.(soknod)) }
func (s *sokko) Pop() any {
	gammal := *s
	n := len(gammal)
	x := gammal[n-1]
	*s = gammal[:n-1]
	return x
}

// sekunder ger en tid från sekunder.
func sekunder(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

func abs(n int) int { return max(n, -n) }

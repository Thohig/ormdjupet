package main

// Lobbyn: Ormdjupet som spel ovanpå grunden (grund.Spel). I lobbyn har var
// och en av de två en prick och ett slumpat namn och trycker Redo, och
// spelledaren tar er ner. Vandringen i djupet står i vandring.go.

import (
	"encoding/json"
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	"djupet/grund"
)

// loggrader är så många rader av loggen som sidorna får.
const loggrader = 12

type lobby struct {
	data *Data
	min  int          // så många som behövs för att båda ska vara redo
	redo map[int]bool // platserna som har tryckt Redo
	logg []loggrad
	vand *vandring // vandringen, nil innan den första
	// klass är klassen varje plats har valt i lobbyn (klasser.go).
	klass map[int]string
	mote  string // mötesläget nästa vandring får
	// natt är längden i minuter på nästa vandrings natt, 0 för ingen
	// gräns (natten.go).
	natt float64
	// nattLast är sant när -natt har bestämt längden, så att värdsidan inte
	// ändrar den.
	nattLast bool
	// niva är nivån vandringen börjar på, 1 överst, med -niva för att
	// pröva djupet (docs/djupet-och-tyngden.md, steg 3).
	niva int
	// ge är föremålen vandraren har i säcken från början, med -ge
	// (docs/punkterna.md, T1).
	ge []string
	// ai är provspelaren (provspel.go), som spelar en AI-plats. Spelet
	// har annars ingen AI.
	ai func(*grund.Kvall, *grund.Plats, *lobby) string
	// skickat är chunkarna varje sida har fått, så att de bara skickas en
	// gång, och serSkickad sikten den senast fick. En sida som ansluter
	// igen är en ny sida och får allt på nytt.
	skickat map[*grund.Klient]map[[2]int]bool
	// kortNr är numret det senaste spelkortet fick (spelkort.go), och
	// vandTakt takten just nu, för höjdpunkterna i krönikan.
	kortNr   int
	vandTakt int
	// loggN är numret på den senaste raden i loggen.
	loggN int
	// kronikaSkickad är sidorna som har fått krönikans karta (kronika.go).
	kronikaSkickad map[*grund.Klient]bool
	serSkickad     map[*grund.Klient][4]int
}

// loggrad är en rad i loggen: nyckeln och värdena, så att raden skrivs
// på kvällens språk när den skickas, också efter ett språkbyte.
type loggrad struct {
	// N är radens nummer i kvällen, från 1, och Takt vandringens takt när
	// den kom, så att journalen kan samla hela vandringen fast bara de
	// senaste raderna skickas (docs/kolumnen.md).
	N    int      `json:"n,omitempty"`
	Takt int      `json:"takt,omitempty"`
	Key  string   `json:"key,omitempty"`
	Vars []string `json:"vars,omitempty"`
	// Till är platsens nummer plus ett för en rad som bara den vandraren
	// ser, och 0 för en rad som alla ser.
	Till int `json:"till,omitempty"`
	// Varelse och Text är en rad ur data/varelser.json (dyker_upp eller
	// dor), och Nr vilken av raderna.
	Varelse string `json:"varelse,omitempty"`
	Text    string `json:"text,omitempty"`
	Nr      int    `json:"nr,omitempty"`
	// Kort är numret på spelkortet som kom med raden, för minikortet i
	// journalen (docs/botten.md, steg 7).
	Kort int `json:"kort,omitempty"`
	// Falla är en rad ur data/fallor.json, när en fälla slog till.
	Falla string `json:"falla,omitempty"`
	// Tema är temat vandraren kom in i (teman.go), och Plats landmärket hen
	// kom till (platser.go).
	Tema  string `json:"tema,omitempty"`
	Plats string `json:"plats,omitempty"`
	// Natt är en rad under natten (natten.go), och Handelse en händelse,
	// Sen sant när den skedde sent på natten (handelser.go).
	Natt     string `json:"natt,omitempty"`
	Handelse string `json:"handelse,omitempty"`
	Sen      bool   `json:"sen,omitempty"`
	// Framling är en rad om en främling (framlingar.go).
	Framling string `json:"framling,omitempty"`
}

func nyLobby(d *Data, min int) *lobby {
	return &lobby{data: d, min: max(1, min), redo: map[int]bool{}, mote: motesStandard}
}

// regler ger kvällens regler. franvaro är sekunder innan AI:n tar över en
// frånvarande vandrare, 0 för aldrig.
func (l *lobby) regler(franvaro int) grund.Regler {
	return grund.Regler{
		MaxPlatser: maxPlatser,
		Takt:       l.data.Takt.takt(),
		Franvaro:   time.Duration(franvaro) * time.Second,

		OnskemalPerTakt: l.data.Takt.OnskemalPerTakt,
	}
}

func (l *lobby) logga(key string, vars ...string) {
	l.loggaRad(loggrad{Key: key, Vars: vars})
}

// loggaTill lägger till en rad som bara vandraren på plats nr ser.
func (l *lobby) loggaTill(nr int, r loggrad) {
	r.Till = nr + 1
	l.loggaRad(r)
}

// svara säger i den egnas logg varför ett önskemål inte gjorde något, som F
// utan något att ta eller U utan att stå på ingången, högst en gång var
// svar_sekunder (takt.json). AI:n får inga sådana rader.
func (l *lobby) svara(p *grund.Plats, v *vandrare, takt int, nyckel string) {
	if p.AIStyr() || v.SvarTakt > 0 && takt-v.SvarTakt < l.data.takter(l.data.Takt.SvarSek) {
		return
	}
	v.SvarTakt = takt
	l.loggaTill(p.Nr, loggrad{Key: nyckel})
}

// loggaRad lägger till en rad och glömmer de äldsta.
func (l *lobby) loggaRad(r loggrad) {
	l.loggN++
	r.N, r.Takt = l.loggN, l.vandTakt
	l.logg = append(l.logg, r)
	if len(l.logg) > loggrader {
		l.logg = l.logg[len(l.logg)-loggrader:]
	}
}

func (l *lobby) Meddelande(k *grund.Kvall, kl *grund.Klient, typ string, raw []byte) {
	p := kl.Plats()
	if p == nil || k.Fas() != grund.FasLobby {
		return
	}
	switch typ {
	case "redo":
		if !l.arRedo(p) {
			return // först en klass
		}
		l.redo[p.Nr] = !l.redo[p.Nr]
	case "klass":
		if !l.valjKlass(p.Nr, raw) {
			return
		}
	default:
		return
	}
	k.Sand()
}

// arRedo är sant för AI-kamraten och för en människa som har valt sin
// klass: spelet är för en, och ingen behöver vänta på någon annan
// (docs/ensam.md). Med en enda klass, vandraren, finns inget att välja
// (docs/en-vandrare.md).
func (l *lobby) arRedo(p *grund.Plats) bool {
	return p.AI || l.klass[p.Nr] != "" || len(l.data.Klasser) == 1
}

// allaRedo är sant när alla anslutna människor har tryckt Redo och de är
// minst så många som behövs, AI-kamraten inräknad.
func (l *lobby) allaRedo(k *grund.Kvall) bool {
	antal, manniskor := 0, 0
	for _, p := range k.Platser() {
		switch {
		case p.AI:
			antal++
		case p.Ansluten():
			if !l.arRedo(p) {
				return false
			}
			antal++
			manniskor++
		}
	}
	return (manniskor > 0 || k.BaraAI()) && antal >= l.minst()
}

// minst är så många som behövs för att gå ner: två, eller en med -min 1.
func (l *lobby) minst() int {
	return l.min
}

// spelarvy är Ormdjupets del av det spelarsidan får.
type spelarvy struct {
	Sprak      string   `json:"sprak"`
	Spelledare bool     `json:"spelledare,omitempty"`
	Redo       []int    `json:"redo"`
	Minst      int      `json:"minst"`
	AllaRedo   bool     `json:"allaRedo,omitempty"`
	Logg       []string `json:"logg"`
	// LoggN är radernas nummer och LoggSek sekunden i vandringen när de
	// kom, för journalen (docs/kolumnen.md).
	LoggN   []int `json:"loggN"`
	LoggSek []int `json:"loggSek"`
	// LoggKort är numret på spelkortet som kom med varje rad, 0 för ingen
	// (docs/botten.md, steg 7).
	LoggKort []int          `json:"loggKort,omitempty"`
	Klasser  []klassvy      `json:"klasser"`         // klasserna att välja mellan
	Klass    map[int]string `json:"klass,omitempty"` // klassen varje plats har valt

	// Introt (docs/stamningen.md): styckena att lotta bland och hur länge
	// varje rad står, bara i lobbyn. Sidan visar det första gången.
	Intro         []string `json:"intro,omitempty"`
	IntroMsPerRad int      `json:"introMsPerRad,omitempty"`
	// Forsmak är vad trappans topp får visa om vandringen som väntar, bara
	// i lobbyn (forsmak.go).
	Forsmak *forsmakvy `json:"forsmak,omitempty"`

	// Under vandringen och i slutet.
	TakterPerSteg int `json:"takterPerSteg,omitempty"`
	// Nedstigningen (docs/stamningen.md): raden från djupet och hur länge
	// den varar, bara de första sekunderna av vandringen, så att den inte
	// kommer igen efter en omladdning senare.
	Nedstigning   string      `json:"nedstigning,omitempty"`
	NedstigningMs int         `json:"nedstigningMs,omitempty"`
	Vandrare      []vandrarvy `json:"vandrare,omitempty"`
	ChunkSida     int         `json:"chunkSida,omitempty"` // rutor längs en chunks sida
	Chunks        []chunkvy   `json:"chunks,omitempty"`    // de nya chunkarna nära den egna vandraren
	Ser           *siktvy     `json:"ser,omitempty"`       // det den egna vandraren ser, när det har ändrats
	Borta         [][2]int    `json:"borta,omitempty"`     // facklorna som har tagits, på sina rutor
	Fackla        float64     `json:"fackla"`              // hur mycket som är kvar av den egna facklan, 0–1
	Facklor       int         `json:"facklor"`             // släckta facklor i packningen
	FacklorMax    int         `json:"facklorMax,omitempty"`
	Radie         int         `json:"radie,omitempty"`     // hur långt den egna facklan lyser
	KanTa         bool        `json:"kanTa,omitempty"`     // den egna vandraren står framför en väggfackla
	KanOppna      bool        `json:"kanOppna,omitempty"`  // den egna vandraren står vid en kista
	PaUppgang     bool        `json:"paUppgang,omitempty"` // den egna vandraren står på en väg upp (uppgangar.go)
	// PaNer är sant när vandraren står på en trappa ner, Niva nivån hen är
	// på (1 överst), och NivaBand hur många chunkrader isär nivåerna ligger
	// (nivaer.go).
	PaNer bool `json:"paNer,omitempty"`
	// KanRasa är sant när spaden kan få trappan ner att rasa bakom en
	// (docs/hjartstenen.md, steg 2).
	KanRasa bool `json:"kanRasa,omitempty"`
	// PaBana är det den egna vandraren kan göra med gruvbanan där hen
	// står, och Vagnar vagnarna nära (banan.go).
	PaBana string   `json:"paBana,omitempty"`
	Vagnar []vagnvy `json:"vagnar,omitempty"`
	// VidKlyfta är sant när vandraren står vid en klyfta, där N tar en ner
	// (docs/botten.md, steg 5).
	VidKlyfta bool    `json:"vidKlyfta,omitempty"`
	Niva      int     `json:"niva,omitempty"`
	NivaBand  int     `json:"nivaBand,omitempty"`
	Sedd      int     `json:"sedd,omitempty"` // hur många procent av nivån vandraren har sett (docs/storleken.md)
	Hem       *[2]int `json:"hem,omitempty"`  // den närmaste väg upp den egna vandraren känner till
	// Ner är den närmaste trappan ner, för den som har kompassen
	// (docs/botten.md, steg 2).
	Ner *[2]int `json:"ner,omitempty"`
	// Sovaren är där det som sover i hjärtat är, när djupet har vaknat och
	// vandraren hör det på samma nivå (docs/hjartstenen.md, steg 2).
	Sovaren *[2]int `json:"sovaren,omitempty"`
	// Varde är vad guldet vandraren bär är värt uppe, med talet för den
	// djupaste nivån och hjärtstenen (docs/hjartstenen.md, steg 3).
	Varde    int         `json:"varde,omitempty"`
	Natt     *nattvy     `json:"natt,omitempty"`     // natten, nil utan gräns (natten.go)
	Oppnar   float64     `json:"oppnar,omitempty"`   // hur långt den har kommit med kistan, 0–1
	Vevar    float64     `json:"vevar,omitempty"`    // hur långt vinschen har kommit, 0–1 (banan.go)
	Nalar    []nal       `json:"nalar,omitempty"`    // nålarna man har satt på pergamentet
	Uppsatta []uppsattvy `json:"uppsatta,omitempty"` // facklorna vandrarna har satt upp, nära
	KanSatta bool        `json:"kanSatta,omitempty"` // F sätter upp en fackla på muren
	Kort     []spelkort  `json:"kort,omitempty"`     // de senaste spelkorten (spelkort.go)
	Ljud     []ljudvy    `json:"ljud,omitempty"`     // de senaste ljuden från händelserna
	// Kronika är krönikan när vandringen är slut, och KronikaChunkar det
	// som är utforskat; båda skickas en gång (kronika.go).
	Kronika        *kronika    `json:"kronika,omitempty"`
	KronikaChunkar []chunkvy   `json:"kronikaChunkar,omitempty"`
	Varelser       []varelsevy `json:"varelser,omitempty"` // varelserna man ser
	Guld           int         `json:"guld"`               // guldet den egna vandraren bär
	Hogar          []hog       `json:"hogar,omitempty"`    // guld och packningar man ser
	Fallor         []fallvy    `json:"fallor,omitempty"`   // fällorna man känner till
	// Ryggsäcken, det man bär, gränsen och föremålen i en hög eller en
	// öppen kista bredvid (foremal.go).
	Ryggsack   []foremalvy `json:"ryggsack,omitempty"`
	Tyngd      float64     `json:"tyngd,omitempty"`
	TyngdGrans float64     `json:"tyngdGrans,omitempty"`
	Bredvid    []foremalvy `json:"bredvid,omitempty"`
	// Pa är det man har på sig, och Slackt sant när facklan släcktes av
	// något i vänster hand (dockan.go).
	Pa     []foremalvy `json:"pa,omitempty"`
	Slackt bool        `json:"slackt,omitempty"`
	// Djupet lever (docs/djupet-lever.md): djuren och främlingarna man
	// ser, samtalet man har öppnat, och främlingen bredvid som F talar med.
	Djur       []djurvy     `json:"djur,omitempty"`
	Framlingar []framlingvy `json:"framlingar,omitempty"`
	Samtal     *samtalvy    `json:"samtal,omitempty"`
	Bruk       []brukvy     `json:"bruk,omitempty"` // det utlagda, elden och betena (bruket.go)
	KanTala    string       `json:"kanTala,omitempty"`
}

// chunkvy är en chunk som sidan ritar: en bokstav per ruta, rad för rad
// (rutorna i djupet.go). En gömd port skickas som vägg.
type chunkvy struct {
	CX      int      `json:"cx"`
	CY      int      `json:"cy"`
	Sort    string   `json:"sort"`
	Tema    string   `json:"tema"`
	Rutor   string   `json:"rutor"`
	Facklor [][3]int `json:"facklor"` // x och y i chunken, och hållet (djupet.go); de tagna står i borta
	Sett    string   `json:"sett"`    // det vandraren har sett i chunken, en bit per ruta (sikt.go)
	Losa    [][2]int `json:"losa"`    // släckta facklor på golvet, x och y i chunken
	Kistor  [][3]int `json:"kistor"`  // kistorna: x och y i chunken, och guldet; de öppnade står i borta
	// Dekor är det som bara syns (teman.go), och Plats landmärket i chunken
	// med sitt namn (platser.go).
	Dekor []ChunkDekor `json:"dekor,omitempty"`
	Plats *platsvy     `json:"plats,omitempty"`
	// Uppgang är chunkens väg upp (uppgangar.go).
	Uppgang *ChunkUppgang `json:"uppgang,omitempty"`
	// Banor är gruvbanans nedfart och ändstationer i chunken, x och y i
	// chunken, som minikartan och pergamentet ritar (banan.go).
	Banor [][2]int `json:"banor,omitempty"`
}

// chunkRadie är hur många chunks åt varje håll från den egna vandraren
// som sidan får.
const chunkRadie = 2

// vandrarvy är det sidan behöver för att rita en vandrare och låta den
// glida från rutan före steget.
type vandrarvy struct {
	Nr     int    `json:"nr"`
	Klass  string `json:"klass"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	FranX  int    `json:"franX"`
	FranY  int    `json:"franY"`
	Steg   int    `json:"steg"`
	Uppe   bool   `json:"uppe,omitempty"`
	Ingang [2]int `json:"ingang"`
	// Striden: liven, om och när vandraren dog, och när hen senast slog
	// och träffades, så att sidan kan visa det.
	Liv     int  `json:"liv"`
	MaxLiv  int  `json:"maxLiv"`
	Dod     bool `json:"dod,omitempty"`
	DogTakt int  `json:"dogTakt,omitempty"`
	Slag    int  `json:"slag"`
	Traffad int  `json:"traffad,omitempty"`
	// Tid är hur många takter det senaste steget tog, 0 för som vanligt.
	Tid int `json:"tid,omitempty"`
	// Bar är det vandraren har på sig, som figuren visar, och Slocknad
	// sant när facklan inte brinner (dockan.go).
	Bar      []string `json:"bar,omitempty"`
	Slocknad bool     `json:"slocknad,omitempty"`
}

func (l *lobby) Tillstand(k *grund.Kvall, p *grund.Plats) any {
	v := spelarvy{Sprak: l.data.Sprak, Redo: []int{}, Minst: l.minst(), AllaRedo: l.allaRedo(k), Logg: []string{}, LoggN: []int{}, LoggSek: []int{}, Klass: l.klass}
	for _, c := range l.data.Klasser {
		v.Klasser = append(v.Klasser, klassvy{c.ID, motivFor(c.Bild, c.ID), c.Namn, c.Text, c.Styrka, c.Svaghet})
	}
	if k.Fas() == grund.FasLobby {
		for _, t := range l.data.Stamningen.Intro {
			v.Intro = append(v.Intro, t.Text)
		}
		v.IntroMsPerRad = l.data.Stamningen.IntroMsPerRad
		v.Forsmak = l.data.forsmak(k.Fro.Nasta, l.mote, l.niva)
	}
	for _, r := range l.logg {
		if r.Till != 0 && (p == nil || r.Till != p.Nr+1) {
			continue
		}
		fore := len(v.Logg)
		if r.Varelse != "" {
			v.Logg = append(v.Logg, fyll(l.data.varelseText(r.Varelse, r.Text, r.Nr), r.Vars...))
		} else if r.Framling != "" {
			v.Logg = append(v.Logg, l.data.framlingText(r))
		} else if r.Falla != "" {
			v.Logg = append(v.Logg, l.data.fallaText(r.Falla, r.Nr))
		} else if r.Handelse != "" {
			v.Logg = append(v.Logg, l.data.handelseText(r))
		} else if r.Natt != "" {
			v.Logg = append(v.Logg, l.data.nattRad(r.Natt))
		} else if r.Plats != "" {
			v.Logg = append(v.Logg, l.data.Text("logg_plats", "plats", l.data.platsNamn(r.Plats)))
		} else if r.Tema != "" {
			v.Logg = append(v.Logg, l.data.Text("logg_tema", "tema", l.data.temaNamn(r.Tema)))
		} else {
			v.Logg = append(v.Logg, l.data.Text(r.Key, r.Vars...))
		}
		if len(v.Logg) > fore {
			v.LoggN = append(v.LoggN, r.N)
			v.LoggSek = append(v.LoggSek, r.Takt/max(1, l.data.Takt.TakterISekunden))
			v.LoggKort = append(v.LoggKort, r.Kort)
		}
	}
	for _, q := range k.Platser() {
		if l.arRedo(q) {
			v.Redo = append(v.Redo, q.Nr)
		}
	}
	if p != nil {
		v.Spelledare = p.Spelledare()
	}
	if k.Fas() != grund.FasLobby && l.vand != nil {
		v.TakterPerSteg = l.data.Takt.TakterPerSteg
		v.ChunkSida = l.vand.djup.n
		if s := &l.data.Stamningen; k.Fas() == grund.FasOmgang && s.NedstigningMs > 0 && k.Takt() < l.data.takter(float64(s.NedstigningMs)/1000+3) {
			v.Nedstigning, v.NedstigningMs = s.radFranDjupet(k.Fro.Nu, 0), s.NedstigningMs
		}

	}
	return v
}

// BorjaOmgang ställer var och en vid sin ingång.
func (l *lobby) BorjaOmgang(k *grund.Kvall) {
	l.redo = map[int]bool{}
	l.vandTakt = 0 // journalens tider räknas från vandringens början
	// Den som inte har valt får en klass av slumpen.
	if l.klass == nil {
		l.klass = map[int]string{}
	}
	for _, p := range k.Platser() {
		if l.klass[p.Nr] == "" {
			l.klass[p.Nr] = l.data.Klasser[k.Fro.Slump.IntN(len(l.data.Klasser))].ID
		}
	}
	l.vand = nyVandring(k, l.data, l.mote, l.klass)
	l.vand.Natt = l.data.nyNatt(l.natt)
	if l.niva > 1 {
		for _, v := range l.vand.vandrare() {
			l.vand.borjaPa(v, l.niva-1, k.Takt())
		}
	}
	for _, v := range l.vand.vandrare() {
		for _, typ := range l.ge {
			v.Ryggsack = append(v.Ryggsack, l.vand.nyttForemal(typ))
			v.Gavs = true
		}
	}
	// Sikten från början, så att den första takten inte beror på om en
	// sida redan har räknat den (docs/samma-fro.md).
	for _, v := range l.vand.vandrare() {
		l.vand.sikten(v, l.data)
	}
	l.skickat = nil
	l.serSkickad = nil
	l.kronikaSkickad = nil
	l.logga("logg_gar_ner_ensam")
	for nr, v := range l.vand.vandrare() {
		if v.Borjan > 0 {
			l.loggaTill(nr, loggrad{Key: "logg_borjar_niva", Vars: []string{"niva", strconv.Itoa(v.Borjan + 1)}})
		}
	}
}

// vandrare ger platsens vandrare, eller nil.
func (l *lobby) vandrare(p *grund.Plats) *vandrare {
	if l.vand == nil {
		return nil
	}
	return l.vand.V[p.Nr]
}

func (l *lobby) ArKvar(_ *grund.Kvall, p *grund.Plats) bool {
	v := l.vandrare(p)
	return v != nil && !v.Uppe && !v.Dod
}

// forfolj håller fast vid varelsen vandraren anfaller: Magikern slår på
// avstånd när den är inom räckhåll, och annars går vandraren mot den, så
// att steget mot den blir ett slag.
func (l *lobby) forfolj(k *grund.Kvall, nr int, v *vandrare) {
	if v.Anfaller == 0 {
		return
	}
	e := l.vand.varelseMedID(v.Anfaller)
	if e == nil || e.Liv <= 0 || !v.ser(e.X, e.Y) {
		v.Anfaller = 0
		return
	}
	if l.avstandsAnfall(k, nr, v, e.ID) {
		v.Mal = nil
		return
	}
	v.Mal = &[2]int{e.X, e.Y}
}

func (l *lobby) GiltigOnskan(_ *grund.Kvall, _ *grund.Plats, onskan string) bool {
	_, _, _, ok := tolkaOnskan(onskan)
	return ok
}

// AIOnskan ger inget: spelet har ingen AI (docs/ensam.md).
func (l *lobby) AIOnskan(k *grund.Kvall, p *grund.Plats) string {
	if l.ai == nil || l.vand == nil {
		return ""
	}
	return l.ai(k, p, l)
}

// Takt tar de nya önskemålen och låter var och en ta ett steg om det är
// dags, i platsernas ordning så att samma önskemål ger samma vandring.
func (l *lobby) Takt(k *grund.Kvall, onskan map[int][]string) bool {
	takt := k.Takt()
	l.vandTakt = takt
	slut := true
	for _, p := range k.Platser() {
		v := l.vandrare(p)
		if v == nil {
			continue
		}
		// Önskemålen i den ordning de kom, så att Esc och sedan F både
		// stannar och tar facklan. Nålarna går att sätta också uppe och
		// efter döden.
		v.nu = takt
		borta := v.Uppe || v.Dod
		for _, o := range onskan[p.Nr] {
			if n, ar := tolkaNal(o); ar {
				v.sattNal(n, l.data)
				continue
			}
			if v.Uppe || v.Dod {
				continue
			}
			switch o {
			case "lamna":
				// Att lämna vandringen i pausmenyn räknas som att bli kvar
				// när det gryr (docs/ljudet.md).
				v.Kvar, v.Lamnade = true, true
				v.Hall, v.Mal, v.Minst, v.Anfaller = "", nil, "", 0
				v.FranX, v.FranY = v.X, v.Y
				l.logga("logg_lamnade", "namn", p.Namn)
			case "ta":
				// F vevar vid gruvbanans vinsch (banan.go), öppnar en kista
				// bredvid, tar en väggfackla, eller sätter upp en fackla ur
				// packningen på muren.
				if l.borjaVeva(p, v, takt) {
				} else if v.Samtal == nil && l.tala(p.Nr, v) {
					// F bredvid en främling öppnar samtalet (framlingar.go).
				} else if l.vand.borjaOppna(v, takt, l.data) {
					v.later("knarr", 0, 0)
				} else if _, vagg := l.vand.vaggfackla(v); vagg && l.taVaggfackla(v) {
					l.kortUr(v, "fackla_tagen", l.radFacklor(v))
				} else if l.brukaPaDjupet(p.Nr, v, takt) {
					// Oljan i en släckt väggfackla, eller spegeln (bruket.go).
				} else if l.rasaTrappan(p.Nr, v, takt) {
					// Spaden får trappan att rasa bakom en (lever.go).
				} else if l.borjaDyrka(p.Nr, v, takt) {
				} else if !l.taTillbaka(p.Nr, v) {
					if l.vand.sattUpp(p.Nr, v, takt, l.data) {
						l.kortUr(v, "uppsatt", l.radFacklor(v))
					} else if v.Oppnar == nil {
						l.svara(p, v, takt, "logg_inget_att_ta")
					}
				}
			case "l":
				l.laggFackla(p.Nr, v)
			case "tand":
				l.tandFacklan(v)
			default:
				if o == "ner" {
					// En trappa ner tar en till nästa nivå (nivaer.go), och
					// gruvbanans vagn två eller tre (banan.go).
					if c, nere, ok := l.vand.djup.banaVid(v.X, v.Y); ok && !nere {
						if !l.akNer(p.Nr, v, c, takt) {
							l.svara(p, v, takt, "logg_vagnen_ar_nere")
						}
					} else if l.vand.paNer(v) {
						l.bytNiva(p, v, 1, takt)
					} else if l.nerIKlyftan(k, p, v, takt) {
					} else {
						l.svara(p, v, takt, "logg_inte_ner")
					}
				} else if o == "upp" && l.vand.paBana(v) == "upp" && l.borjaVeva(p, v, takt) {
					// U vid ändstationen vevar upp vagnen, som F (banan.go).
				} else if o == "upp" && l.vand.djup.nivatrappaVid(v.X, v.Y) {
					l.bytNiva(p, v, -1, takt)
				} else if upp, ok := l.vand.djup.rep[[2]int{v.X, v.Y}]; o == "upp" && ok {
					// Ett rep i en klyfta tar en upp till kanten (nivaer.go).
					l.vand.flyttaTill(v, upp, takt)
					niva := strconv.Itoa(l.vand.djup.nivaFor(v.Y) + 1)
					l.loggaTill(p.Nr, loggrad{Key: "logg_klattrar_upp", Vars: []string{"niva", niva}})
					l.kortUr(v, "upp_niva", kortrad{Text: l.data.Text("rad_niva", "niva", niva)})
					l.vand.sikten(v, l.data)
				} else if sort, id, ok := tolkaDockan(o); ok {
					switch {
					case sort == "pa" && l.bruka(k, p, v, id):
						// Det som läggs ut, släpps eller kastas (bruket.go).
					case sort == "pa" && l.arDryck(v, id):
						l.drick(k, p, v, id)
					case sort == "pa":
						if l.taPa(v, id) {
							v.later("klader", 0, 0)
						} else if l.forbannadPa(v, id) {
							l.svara(p, v, takt, "logg_sitter_fast")
						}
					case l.taAv(v, id):
						v.later("klader", 0, 0)
					case l.forbannadAv(v, id):
						l.svara(p, v, takt, "logg_sitter_fast")
					}
				} else if sort, id, x, y, ok := tolkaForemal(o); ok {
					switch sort {
					case "k":
						l.taForemal(v, id)
					case "p":
						v.flyttaForemal(id, x, y)
					case "s":
						if !l.slappLevande(k, p.Nr, v, id) {
							l.slappaForemal(v, id)
						}
					}
				} else if id, mal, ok := tolkaKast(o); ok {
					l.kasta(k, p, v, id, mal)
				} else if a, b, ok := tolkaBlanda(o); ok {
					l.blanda(p, v, a, b, takt)
				} else if val, ok := tolkaVal(o); ok {
					l.valj(p.Nr, v, val)
				} else if id, ok := tolkaAnfall(o); ok {
					v.Anfaller = id
					v.Hall, v.Minst = "", ""
				} else {
					v.Anfaller = 0
					if o == "sta" {
						l.slutaVeva(p.Nr, v)
					}
					kanUpp := l.vand.paUppgang(v)
					if o == "upp" && !kanUpp {
						l.svara(p, v, takt, "logg_inte_ingangen")
					}
					if v.onska(o, kanUpp) {
						v.UppeTakt = takt
						guld, niva := strconv.Itoa(v.Guld), strconv.Itoa(v.Djupast+1)
						l.logga("logg_upp", "namn", p.Namn, "guld", guld, "niva", niva)
						l.kortUr(v, "uppe", kortrad{l.data.Text("rad_uppe", "guld", guld, "niva", niva), "gold"})
					}
				}
			}
		}
		if borta {
			continue
		}
		l.forfolj(k, p.Nr, v)
		l.klattra(p.Nr, v)
		// Ett steg mot en varelse är ett slag.
		if e := l.vand.stega(p.Nr, v, takt, l.data); e != nil {
			l.anfall(k, p.Nr, v, e)
		}
		l.samtalensTakt(p.Nr, v)
		forut := v.Fackla
		v.branna(l.data)
		l.frater(v)
		if forut > 0 && v.Fackla == 0 {
			l.kortUr(v, "slocknad")
		} else if forut == 1 && v.Fackla > 1 {
			l.kortUr(v, "fackla_ny", l.radFacklor(v))
		}
		v.vila(takt, l.data, l.vand.djup.iIngangsrum(v.X, v.Y))
		l.oppna(p.Nr, v, takt)
		l.veva(p.Nr, v, takt)
		if l.vand.plocka(v, l.data) {
			l.kortUr(v, "fackla_hittad", l.radFacklor(v))
		}
		l.plockaHog(p.Nr, v)
		l.foremalensTakt(k, p.Nr, v)
		l.levandesTakt(k, p.Nr, v)
		l.dyrka(p.Nr, v, takt)
		l.vand.sikten(v, l.data)
		l.vand.upptacka(v, l.data, l)
		l.utlos(k, p.Nr, v)
		l.kannaTyngden(p, v)
	}
	l.vand.slocknaUppsatta(takt)
	l.banornasTakt(takt)
	l.vand.vakna(l.data, takt)
	l.vand.skramla(l.data)
	l.slackarna(takt)
	l.vand.varelsernasTakt(k, l.data)
	l.slagsmalen(k)
	l.utlagdasTakt(k)
	l.loggaKom()
	l.loggaReste(takt)
	l.djurensTakt(k)
	l.horDjupet(takt)
	for _, e := range l.vand.Varelser {
		if e.Liv > 0 && l.vand.nara(e) {
			if t := l.data.varelsetyp(e.Typ); t != nil {
				l.varelsenSlar(k, e, t)
			}
		}
	}
	for _, v := range l.vand.vandrare() {
		slut = slut && (v.Uppe || v.Dod || v.Lamnade)
	}
	l.loggaSedda()
	l.loggaFramlingar()
	l.loggaTeman()
	l.loggaPlatser()
	l.loggaUppgangar()
	l.loggaNertrappor()
	l.handelserna(k)
	l.nattensTakt(k)
	slut = slut || l.vand.Natt != nil && l.vand.Natt.Grytt
	if takt%600 == 0 {
		l.glomStangda()
	}
	// Sikten räknas om efter hela takten, med varelserna och ljuset som de
	// blev (docs/samma-fro.md).
	for _, v := range l.vand.vandrare() {
		l.vand.sikten(v, l.data)
	}
	if slut {
		l.logga("logg_slut")
		l.byggKronika(k)
	}
	return slut
}

// Handelse tar hand om det som händer med platsen. Spelet är för en
// (docs/ensam.md): att sidan försvinner och kommer tillbaka, som vid en
// omladdning, står inte i journalen, eftersom det bara gäller en själv.
func (l *lobby) Handelse(_ *grund.Kvall, h grund.Handelse) {
	switch h.Typ {
	case grund.HandelseBort:
		delete(l.redo, h.Plats.Nr)
		delete(l.klass, h.Plats.Nr)
	case grund.HandelseBorta:
		delete(l.redo, h.Plats.Nr)
	case grund.HandelseAnnanFlik:
		l.logga("logg_annanflik", "namn", h.Plats.Namn)
	}
}

// TillstandFor är det sidan kl ser: det platsen ser.
func (l *lobby) TillstandFor(k *grund.Kvall, kl *grund.Klient) any {
	p := kl.Plats()
	v := l.Tillstand(k, p).(spelarvy)
	if p == nil {
		// Spelledaren som tittar från sin egen dator behåller sina knappar.
		v.Spelledare = kl.Lokal
	}
	if k.Fas() == grund.FasLobby || l.vand == nil {
		return v
	}
	if p != nil {
		l.sikt(k, &v, kl, p.Nr, k.Takt())
	}
	return v
}

// glomStangda glömmer det som skickats till sidor som har stängt.
func (l *lobby) glomStangda() {
	for kl := range l.skickat {
		if kl.Borta() {
			delete(l.skickat, kl)
			delete(l.serSkickad, kl)
		}
	}
}

// sikt lägger det platsens vandrare ser i vyn: chunkarna den inte har
// fått och sikten när den har ändrats.
func (l *lobby) sikt(k *grund.Kvall, v *spelarvy, kl *grund.Klient, nr, takt int) {
	jag := l.vand.V[nr]
	if jag == nil {
		return
	}
	v.Chunks = l.nyaChunks(kl, jag)
	v.Borta = l.vand.Borta
	v.Nalar = jag.Nalar
	// Krönikan och dess karta, en gång till varje sida (kronika.go).
	if l.vand.Kronika != nil && !l.kronikaSkickad[kl] {
		if l.kronikaSkickad == nil {
			l.kronikaSkickad = map[*grund.Klient]bool{}
		}
		l.kronikaSkickad[kl] = true
		v.Kronika, v.KronikaChunkar = l.vand.Kronika, l.kronikaChunkar()
	}
	v.Uppsatta = l.uppsattaNara(jag)
	v.Ljud = jag.ljud
	v.Kort = jag.kort
	if !jag.Uppe && !jag.Dod && !v.KanTa && !v.KanOppna && jag.Facklor > 0 {
		_, v.KanSatta = l.vand.murForFackla(jag)
	}

	v.Varelser = l.syndaVarelser(jag, takt)
	v.Djur = l.syndaDjur(jag)
	v.Framlingar = l.syndaFramlingar(jag)
	v.Samtal = l.samtalet(jag)
	v.Bruk = l.brukNara(jag)
	if f, ok := l.vand.framlingBredvid(jag); ok && !jag.Uppe && !jag.Dod {
		v.KanTala = f.t.Namn
	}
	v.Guld = jag.Guld
	if !jag.Uppe && !jag.Dod {
		v.Varde = l.data.Kronikan.tal(jag.Guld, jag.Djupast+1, l.barHjartstenen(jag))
		v.Sovaren = l.horSovaren(jag)
	}
	// Ryggsäcken och det som ligger bredvid i en hög eller en öppen kista
	// (foremal.go).
	v.Ryggsack = l.data.foremalvyer(jag.Ryggsack)
	v.Pa, v.Slackt = l.data.foremalvyer(jag.Pa), jag.Slackt > 0
	v.Tyngd, v.TyngdGrans = jag.tyngd(l.data), l.data.Foremal.TyngdGrans
	if !jag.Uppe && !jag.Dod {
		for _, h := range l.vand.hogarBredvid(jag) {
			v.Bredvid = append(v.Bredvid, l.data.foremalvyer(h.Foremal)...)
		}
	}
	v.Fallor = l.kandaFallor(jag)
	for _, h := range l.vand.Hogar {
		if jag.ser(h.X, h.Y) {
			v.Hogar = append(v.Hogar, *h)
		}
	}
	v.Fackla = float64(jag.Fackla) / float64(max(1, l.data.takter(l.data.Sikten.Brinntid)))
	v.Facklor, v.FacklorMax, v.Radie = jag.Facklor, l.data.Sikten.FacklorMax, jag.radie(l.data)
	_, v.KanTa = l.vand.vaggfackla(jag)
	v.PaUppgang = !jag.Uppe && !jag.Dod && l.vand.paUppgang(jag)
	v.PaNer = !jag.Uppe && !jag.Dod && l.vand.paNer(jag)
	v.KanRasa = l.kanRasa(jag) != nil
	v.VidKlyfta = !jag.Uppe && !jag.Dod && !v.PaNer && l.vand.vidKlyfta(jag)
	if !jag.Uppe && !jag.Dod {
		v.PaBana = l.vand.paBana(jag)
		v.Vagnar = l.vand.vagnarNara([2]int{jag.X, jag.Y})
	}
	v.Niva, v.NivaBand = l.vand.djup.nivaFor(jag.Y)+1, l.data.Djupet.Nivaer.Band
	// Hur mycket av nivån vandraren har sett, när den har en ram
	// (docs/storleken.md).
	if a, ok := l.vand.djup.andelSedd(jag, v.Niva-1); ok && !jag.Uppe {
		v.Sedd = max(1, int(math.Round(100*a)))
	}
	if !jag.Uppe && !jag.Dod {
		// Efter dånet pekar pilen mot ljusschaktet (natten.go).
		hem := jag.hem(l.vand.djup)
		if n := l.vand.Natt; n != nil && n.Schakt != nil {
			hem = *n.Schakt
		}
		v.Hem = &hem
		if l.data.varde(jag, "kompass", 0) > 0 {
			if p, ok := l.vand.djup.narmasteNer(jag.X, jag.Y); ok {
				v.Ner = &p
			}
		} else if n := len(jag.Drag); n > 0 && !slices.Contains(jag.Nertrappor, jag.Drag[n-1]) && takt-jag.DragTakt < l.data.takter(float64(l.data.Djupet.Nivaer.DragSek)) {
			// En stund efter draget pekar den kalla pilen dit
			// (docs/provspelet-6.md).
			p := jag.Drag[n-1]
			v.Ner = &p
		}
	}
	v.Natt = l.nattvy(takt)
	_, _, v.KanOppna = l.vand.kistaNara(jag)
	v.Vevar = l.vevat(jag)
	if o := jag.Oppnar; o != nil && o.Klar > o.Start {
		v.Oppnar = float64(takt-o.Start) / float64(o.Klar-o.Start)
	}
	s := l.vand.sikten(jag, l.data)
	if l.serSkickad == nil {
		l.serSkickad = map[*grund.Klient][4]int{}
	}
	if !jag.Uppe && l.serSkickad[kl] != s.nyckel {
		l.serSkickad[kl] = s.nyckel
		v.Ser = s.vy()
	}
	for n, w := range l.vand.vandrare() {
		vy := vandrarvy{
			Nr: n, Klass: w.Klass, X: w.X, Y: w.Y, FranX: w.FranX, FranY: w.FranY, Steg: w.Steg, Uppe: w.Uppe, Ingang: w.Ingang,
			Liv: w.Liv, MaxLiv: w.MaxLiv, Dod: w.Dod, DogTakt: w.DogTakt, Slag: w.Slag, Traffad: w.Traffad, Tid: w.StegTakter,
			Bar: w.bar(), Slocknad: w.Fackla <= 0,
		}
		v.Vandrare = append(v.Vandrare, vy)
	}
	sort.Slice(v.Vandrare, func(i, j int) bool { return v.Vandrare[i].Nr < v.Vandrare[j].Nr })
}

// nyaChunks ger chunkarna nära platsens vandrare som sidan inte har fått.
func (l *lobby) nyaChunks(kl *grund.Klient, v *vandrare) []chunkvy {
	if l.skickat == nil {
		l.skickat = map[*grund.Klient]map[[2]int]bool{}
	}
	har := l.skickat[kl]
	if har == nil {
		har = map[[2]int]bool{}
		l.skickat[kl] = har
	}
	dj := l.vand.djup
	cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
	var ut []chunkvy
	for y := cy - chunkRadie; y <= cy+chunkRadie; y++ {
		for x := cx - chunkRadie; x <= cx+chunkRadie; x++ {
			if har[[2]int{x, y}] {
				continue
			}
			har[[2]int{x, y}] = true
			ut = append(ut, l.chunkvy(v, x, y))
		}
	}
	// Efter en omladdning kommer de utforskade chunkarna längre bort, några
	// i taget, till pergamentet.
	for _, p := range v.utforskadeChunkar(dj.n) {
		if len(ut) >= chunkarPerTakt {
			break
		}
		if !har[p] {
			har[p] = true
			ut = append(ut, l.chunkvy(v, p[0], p[1]))
		}
	}
	return ut
}

// chunkvy ger chunken som sidan får den, med det vandraren har sett i den.
func (l *lobby) chunkvy(v *vandrare, x, y int) chunkvy {
	dj := l.vand.djup
	c := dj.Chunk(x, y)
	rutor := []byte(string(c.Rutor))
	for i, r := range rutor {
		if r == rutaDold {
			rutor[i] = rutaVagg
		}
	}
	// Alla väggfacklor, också de tagna, som sidan ritar som tomma fästen.
	facklor := append([][3]int{}, c.Facklor...)
	losa := [][2]int{}
	for _, f := range c.Losa {
		if !dj.borta[[2]int{x*dj.n + f[0], y*dj.n + f[1]}] {
			losa = append(losa, f)
		}
	}
	// Alla kistor, också de öppnade, som sidan känner igen på borta.
	kistor := append([][3]int{}, c.Kistor...)
	var plats *platsvy
	if p := c.Plats; p != nil {
		plats = &platsvy{*p, l.data.platsNamn(p.ID)}
	}
	// Ändstationerna för gruvbanan ritas med chunken under (banan.go).
	dekor := c.Dekor
	if s := dj.stationsDekor(x, y); len(s) > 0 {
		dekor = append(append([]ChunkDekor{}, dekor...), s...)
	}
	return chunkvy{x, y, c.Sort, c.Tema, string(rutor), facklor, v.settBitar(dj.n, x, y), losa, kistor, dekor, plats, c.Uppgang, dj.banrutor(x, y)}
}

// tillLobbyn tar kvällen från slutet till lobbyn. Anropas med låset taget.
func (l *lobby) tillLobbyn(k *grund.Kvall) error {
	if k.Fas() != grund.FasSlut {
		return grund.ErrInteNu
	}
	l.redo = map[int]bool{}
	l.logga("logg_lobbyn")
	k.TillLobby()
	return nil
}

// avsluta gör slut på vandringen åt spelledaren. Anropas med låset taget.
func (l *lobby) avsluta(k *grund.Kvall) error {
	if k.Fas() != grund.FasOmgang {
		return grund.ErrInteNu
	}
	l.logga("logg_avslutad")
	l.byggKronika(k)
	k.AvslutaNu()
	return nil
}

// gaNer tar båda ner när de är redo. Anropas med låset taget.
func (l *lobby) gaNer(k *grund.Kvall) error {
	if k.Fas() != grund.FasLobby || !l.allaRedo(k) {
		return grund.ErrInteNu
	}
	return k.StartaOmgang()
}

// lobbybild är lobbyns del av ögonblicksbilden (grund/bild.go).
type lobbybild struct {
	Redo  []int          `json:"redo"`
	Logg  []loggrad      `json:"logg"`
	LoggN int            `json:"loggN,omitempty"`
	Vand  *vandring      `json:"vandring,omitempty"`
	Mote  string         `json:"mote,omitempty"`
	Klass map[int]string `json:"klass,omitempty"`
	// KortNr är numret det senaste spelkortet fick, så att korten efter
	// en omladdning inte börjar om på 1 (docs/provspelet-5.md).
	KortNr int `json:"kortNr,omitempty"`
}

func (l *lobby) Bild(*grund.Kvall) (json.RawMessage, error) {
	b := lobbybild{Redo: []int{}, Logg: l.logg, LoggN: l.loggN, Vand: l.vand, Mote: l.mote, Klass: l.klass, KortNr: l.kortNr}
	for nr, r := range l.redo {
		if r {
			b.Redo = append(b.Redo, nr)
		}
	}
	return json.Marshal(b)
}

func (l *lobby) Atersta(k *grund.Kvall, raw json.RawMessage) error {
	var b lobbybild
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	l.redo = map[int]bool{}
	for _, nr := range b.Redo {
		l.redo[nr] = true
	}
	l.logg = b.Logg
	l.loggN = b.LoggN
	for _, r := range l.logg {
		l.loggN = max(l.loggN, r.N)
	}
	l.vand = b.Vand
	l.klass = b.Klass
	l.kortNr = b.KortNr
	if b.Mote != "" {
		l.mote = b.Mote
	}
	if l.vand != nil {
		l.vand.byggDjupet(k, l.data)
	}
	return nil
}

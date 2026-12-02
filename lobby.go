package main

// Lobbyn: Ormdjupet som spel ovanpå grunden (grund.Spel). I lobbyn har var
// och en av de två en prick och ett slumpat namn och trycker Redo, och
// spelledaren tar er ner. Vandringen i djupet står i vandring.go.

import (
	"encoding/json"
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
	// personlighet är AI-kamratens personlighet nästa vandring, eller
	// slump (ai.go).
	personlighet string
	// provPers är personligheten för varje plats i simuleringen
	// (-personlighet), som går före personlighet.
	provPers map[int]string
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
	// utanSpar stänger av att AI:n följer spår, för simuleringen.
	utanSpar bool
	// avritatSkickad är när varje sida senast fick det avritade.
	avritatSkickad map[*grund.Klient]int
	serSkickad     map[*grund.Klient][4]int

	// provmote är provet av mötet (-provmote mote eller nara, provmote.go),
	// tomt annars.
	provmote string
	// avtryck är den senaste vandringens avtryck (avtryck.go).
	avtryck *avtryck
	// tittar är vandraren varje åskådare följer när båda platserna är
	// AI-vandrare (docs/sallskapet.md).
	tittar map[*grund.Klient]int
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
	// Falla är en rad ur data/fallor.json, när en fälla slog till, och
	// Tecken ett ristat tecken vandraren hittade (sparen.go).
	Falla  string `json:"falla,omitempty"`
	Tecken string `json:"tecken,omitempty"`
	// Tema är temat vandraren kom in i (teman.go), och Plats landmärket hen
	// kom till (platser.go).
	Tema  string `json:"tema,omitempty"`
	Plats string `json:"plats,omitempty"`
	// Natt är en rad under natten (natten.go), och Handelse en händelse,
	// Sen sant när den skedde sent på natten (handelser.go).
	Natt     string `json:"natt,omitempty"`
	Handelse string `json:"handelse,omitempty"`
	Sen      bool   `json:"sen,omitempty"`
	// Andra är sant för raden den andra får av en delad händelse
	// (delade.go).
	Andra bool `json:"andra,omitempty"`
	// Ljud är ett ljud genom väggarna, med hållet och avståndet.
	Ljud string `json:"ljud,omitempty"`
	Hall string `json:"hall,omitempty"`
	Avst string `json:"avst,omitempty"`
	// Viskning är den dödas plats plus ett, och Orsak vad som dödade henom
	// (sparen.go).
	Viskning int    `json:"viskning,omitempty"`
	Orsak    string `json:"orsak,omitempty"`
}

func nyLobby(d *Data, min int) *lobby {
	return &lobby{data: d, min: max(1, min), redo: map[int]bool{}, mote: standard.Mote}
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
	if typ == "titta" && k.BaraAI() && kl.Plats() == nil {
		var m struct {
			Nr int `json:"nr"`
		}
		if json.Unmarshal(raw, &m) == nil {
			if l.tittar == nil {
				l.tittar = map[*grund.Klient]int{}
			}
			l.tittar[kl] = m.Nr
			delete(l.skickat, kl)
			delete(l.serSkickad, kl)
			delete(l.kronikaSkickad, kl)
			k.Sand()
		}
		return
	}
	p := kl.Plats()
	if p == nil || k.Fas() != grund.FasLobby {
		return
	}
	switch typ {
	case "redo":
		if l.klass[p.Nr] == "" {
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
// (docs/ensam.md).
func (l *lobby) arRedo(p *grund.Plats) bool { return p.AI || l.klass[p.Nr] != "" }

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
	LoggN   []int          `json:"loggN"`
	LoggSek []int          `json:"loggSek"`
	Klasser []klassvy      `json:"klasser"`         // klasserna att välja mellan
	Klass   map[int]string `json:"klass,omitempty"` // klassen varje plats har valt
	// Personligheter är AI-platsernas personligheter: platsen som id och
	// namnet (ai.go).
	Personligheter []personlighetvy `json:"personligheter,omitempty"`

	// Introt (docs/stamningen.md): styckena att lotta bland och hur länge
	// varje rad står, bara i lobbyn. Sidan visar det första gången.
	Intro         []string `json:"intro,omitempty"`
	IntroMsPerRad int      `json:"introMsPerRad,omitempty"`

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
	Hem           *[2]int     `json:"hem,omitempty"`       // den närmaste väg upp den egna vandraren känner till
	Natt          *nattvy     `json:"natt,omitempty"`      // natten, nil utan gräns (natten.go)
	Oppnar        float64     `json:"oppnar,omitempty"`    // hur långt den har kommit med kistan, 0–1
	Tittar        *int        `json:"tittar,omitempty"`    // vandraren en åskådare följer
	Provlage      bool        `json:"provlage,omitempty"`  // båda platserna får vara AI-vandrare
	Sken          [][2]int    `json:"sken,omitempty"`      // facklor man ser på avstånd utan att se den som bär dem
	Senast        *senast     `json:"senast,omitempty"`    // var och när man senast såg den andra (pergamentet.go)
	Nalar         []nal       `json:"nalar,omitempty"`     // nålarna man har satt på pergamentet
	Spar          []sparvy    `json:"spar,omitempty"`      // den andras fotspår där man ser (sparen.go)
	Uppsatta      []uppsattvy `json:"uppsatta,omitempty"`  // facklorna vandrarna har satt upp, nära
	KanSatta      bool        `json:"kanSatta,omitempty"`  // F sätter upp en fackla på muren
	Tecken        []teckenvy  `json:"tecken,omitempty"`    // tecknen man har ristat eller sett, nära
	Teckenlista   []Teckentyp `json:"teckenlista,omitempty"`
	Ljud          []ljudvy    `json:"ljud,omitempty"` // de senaste ljuden genom väggarna
	Kort          []spelkort  `json:"kort,omitempty"` // de senaste spelkorten (spelkort.go)
	// Kronika är krönikan när vandringen är slut, och KronikaChunkar det
	// båda har utforskat; båda skickas en gång (kronika.go).
	Kronika        *kronika    `json:"kronika,omitempty"`
	KronikaChunkar []chunkvy   `json:"kronikaChunkar,omitempty"`
	Avritat        []avritatvy `json:"avritat,omitempty"`  // det man har ritat av vid mötena, när det har ändrats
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
	// KanGe är namnet på den andra när hen står bredvid och kan få en
	// gåva, och BredvidDod namnet på den döda vars packning ligger
	// bredvid (gavor.go).
	KanGe      string `json:"kanGe,omitempty"`
	BredvidDod string `json:"bredvidDod,omitempty"`
	// Nära varandra (nara.go): KanLaka när den andra står bredvid och kan
	// läkas, Laker hur långt läkningen har kommit (0–1), KanElda när F
	// lägger en fackla i en eldstad, Eldar eldstäderna som brinner, och
	// Varme det som är kvar av mötets värme (0–1).
	KanLaka bool     `json:"kanLaka,omitempty"`
	Laker   float64  `json:"laker,omitempty"`
	KanElda bool     `json:"kanElda,omitempty"`
	Eldar   [][2]int `json:"eldar,omitempty"`
	Varme   float64  `json:"varme,omitempty"`
}

// chunkvy är en chunk som sidan ritar: en bokstav per ruta, rad för rad
// (rutorna i djupet.go). En gömd port skickas som vägg.
type chunkvy struct {
	CX      int      `json:"cx"`
	CY      int      `json:"cy"`
	Sort    string   `json:"sort"`
	Tema    string   `json:"tema"`
	Rutor   string   `json:"rutor"`
	Facklor [][3]int `json:"facklor"`           // x och y i chunken, och hållet (djupet.go); de tagna står i borta
	Sett    string   `json:"sett"`              // det vandraren har sett i chunken, en bit per ruta (sikt.go)
	Losa    [][2]int `json:"losa"`              // släckta facklor på golvet, x och y i chunken
	Kistor  [][3]int `json:"kistor"`            // kistorna: x och y i chunken, och guldet; de öppnade står i borta
	Avritat string   `json:"avritat,omitempty"` // det man har ritat av vid mötena (sparen.go)
	// Dekor är det som bara syns (teman.go), och Plats landmärket i chunken
	// med sitt namn (platser.go).
	Dekor []ChunkDekor `json:"dekor,omitempty"`
	Plats *platsvy     `json:"plats,omitempty"`
	// Uppgang är chunkens väg upp (uppgangar.go).
	Uppgang *ChunkUppgang `json:"uppgang,omitempty"`
	// Galler är portarna med galler och sidan regeln sitter på (tva.go).
	Galler [][3]int `json:"galler,omitempty"`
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
	// Irr är irrblosset för en död vars låga brinner (vackelsen.go); X och
	// Y är då kroppen.
	Irr *irrvy `json:"irr,omitempty"`
	// Bar är det vandraren har på sig, som figuren visar, och Slocknad
	// sant när facklan inte brinner (dockan.go).
	Bar      []string `json:"bar,omitempty"`
	Slocknad bool     `json:"slocknad,omitempty"`
}

// irrvy är irrblosset som sidan ritar: där det är, rutan före steget,
// takten för steget och när lågan slocknar.
type irrvy struct {
	X        int `json:"x"`
	Y        int `json:"y"`
	FranX    int `json:"franX"`
	FranY    int `json:"franY"`
	Steg     int `json:"steg"`
	Slocknar int `json:"slocknar"`
}

func (l *lobby) Tillstand(k *grund.Kvall, p *grund.Plats) any {
	v := spelarvy{Sprak: l.data.Sprak, Redo: []int{}, Minst: l.minst(), AllaRedo: l.allaRedo(k), Logg: []string{}, LoggN: []int{}, LoggSek: []int{}, Provlage: k.BaraAI(), Klass: l.klass}
	// AI-kamratens personlighet och klass: i lobbyn den den kommer att få,
	// sedan den den har.
	if k.Fas() == grund.FasLobby {
		klass := map[int]string{}
		for nr, c := range l.klass {
			klass[nr] = c
		}
		for _, q := range k.Platser() {
			if q.AI {
				delete(klass, q.Nr)
			}
		}
		for _, q := range k.Platser() {
			if q.AI {
				var pers string
				pers, klass[q.Nr] = l.aiVal(k.Fro.Nasta, q.Nr, klass)
				v.Personligheter = append(v.Personligheter, personlighetvy{strconv.Itoa(q.Nr), l.data.AI.personlighet(pers).Namn})
			}
		}
		v.Klass = klass
	} else if l.vand != nil {
		for nr, w := range l.vand.vandrare() {
			if q := k.Plats(nr); q != nil && q.AI && w.Personlighet != "" {
				v.Personligheter = append(v.Personligheter, personlighetvy{strconv.Itoa(nr), w.pers(l.data).Namn})
			}
		}
	}
	for _, c := range l.data.Klasser {
		v.Klasser = append(v.Klasser, klassvy{c.ID, motivFor(c.Bild, c.ID), c.Namn, c.Text, c.Styrka, c.Svaghet})
	}
	v.Teckenlista = l.data.Sparen.Tecken
	if k.Fas() == grund.FasLobby {
		for _, t := range l.data.Stamningen.Intro {
			v.Intro = append(v.Intro, t.Text)
		}
		v.IntroMsPerRad = l.data.Stamningen.IntroMsPerRad
	}
	for _, r := range l.logg {
		if r.Till != 0 && (p == nil || r.Till != p.Nr+1) {
			continue
		}
		fore := len(v.Logg)
		if r.Varelse != "" {
			v.Logg = append(v.Logg, l.data.varelseText(r.Varelse, r.Text, r.Nr))
		} else if r.Falla != "" {
			v.Logg = append(v.Logg, l.data.fallaText(r.Falla, r.Nr))
		} else if r.Viskning > 0 {
			namn := ""
			if q := k.Plats(r.Viskning - 1); q != nil {
				namn = q.Namn
			}
			v.Logg = append(v.Logg, l.data.viskText(namn, r))
		} else if r.Ljud != "" {
			v.Logg = append(v.Logg, l.data.ljudText(r))
		} else if r.Handelse != "" {
			v.Logg = append(v.Logg, l.data.handelseText(r))
		} else if r.Natt != "" {
			v.Logg = append(v.Logg, l.data.nattRad(r.Natt))
		} else if r.Plats != "" {
			v.Logg = append(v.Logg, l.data.Text("logg_plats", "plats", l.data.platsNamn(r.Plats)))
		} else if r.Tema != "" {
			v.Logg = append(v.Logg, l.data.Text("logg_tema", "tema", l.data.temaNamn(r.Tema)))
		} else if r.Tecken != "" {
			if t := l.data.teckentyp(r.Tecken); t != nil {
				v.Logg = append(v.Logg, l.data.Text("logg_tecken", "text", t.Text))
			}
		} else {
			v.Logg = append(v.Logg, l.data.Text(r.Key, r.Vars...))
		}
		if len(v.Logg) > fore {
			v.LoggN = append(v.LoggN, r.N)
			v.LoggSek = append(v.LoggSek, r.Takt/max(1, l.data.Takt.TakterISekunden))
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
	// Den som inte har valt får en klass av slumpen, och AI-kamraten sin
	// personlighet och klassen den väljer (ai.go).
	if l.klass == nil {
		l.klass = map[int]string{}
	}
	pers := map[int]string{}
	for _, p := range k.Platser() {
		if p.AI {
			delete(l.klass, p.Nr)
		} else if l.klass[p.Nr] == "" {
			l.klass[p.Nr] = l.data.Klasser[k.Fro.Slump.IntN(len(l.data.Klasser))].ID
		}
	}
	for _, p := range k.Platser() {
		if p.AI {
			pers[p.Nr], l.klass[p.Nr] = l.aiVal(k.Fro.Nu, p.Nr, l.klass)
		}
	}
	l.vand = nyVandring(k, l.data, l.mote, l.klass)
	if l.provmote != "" {
		l.vand.provmote(l.provmote)
		// Den andra dör när ni går ner, för viskningen (provmote.go).
		if v := l.vand.V[1]; l.provmote == "viskning" && v != nil {
			l.vandrarenDor(k, 1, v, "")
		}
	}
	for nr, id := range pers {
		if v := l.vand.V[nr]; v != nil {
			v.Personlighet = id
		}
	}
	l.vand.utanSpar = l.utanSpar
	l.vand.Natt = l.data.nyNatt(l.natt)
	l.borjaAvtryck(k)
	// Sikten från början, så att den första takten inte beror på om en
	// sida redan har räknat den (docs/samma-fro.md).
	for _, v := range l.vand.vandrare() {
		l.vand.sikten(v, l.data)
	}
	l.skickat = nil
	l.serSkickad = nil
	l.kronikaSkickad = nil
	if len(k.Platser()) == 1 {
		l.logga("logg_gar_ner_ensam")
	} else {
		l.logga("logg_gar_ner")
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
	// Ett irrbloss är kvar och går (vackelsen.go).
	return v != nil && !v.Uppe && (!v.Dod || v.irrbloss())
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

func (l *lobby) AIOnskan(k *grund.Kvall, p *grund.Plats) string {
	return l.vand.aiOnskan(k, p, l.data)
}

// Takt tar de nya önskemålen och låter var och en ta ett steg om det är
// dags, i platsernas ordning så att samma önskemål ger samma vandring.
func (l *lobby) Takt(k *grund.Kvall, onskan map[int][]string) bool {
	takt := k.Takt()
	l.vandTakt = takt
	slut := true
	// Det som beror på att vara nära varandra räknas för alla innan någon
	// rör sig (nara.go).
	l.vand.nu = takt
	vilar := l.vand.facklorSomVilar(l.data)
	varme := l.vand.varme(takt, l.data)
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
			if v.irrbloss() {
				// Irrblosset går, men gör inget annat (vackelsen.go).
				if typ, _, _, _ := tolkaOnskan(o); typ == "g" || typ == "m" || typ == "sta" {
					v.onska(o, false)
				}
				continue
			}
			if v.Uppe || v.Dod {
				continue
			}
			switch o {
			case "ta":
				// F öppnar en kista bredvid, tar en väggfackla, eller sätter
				// upp en fackla ur packningen på muren.
				if l.vand.borjaOppna(v, takt, l.data) {
				} else if _, vagg := l.vand.vaggfackla(v); vagg && l.taVaggfackla(v) {
					l.kortUr(v, "fackla_tagen", l.radFacklor(v))
				} else if l.elda(k, p, v) {
				} else if l.delad(k, p, v) {
				} else if l.tvaTa(k, p, v) {
				} else if l.regeln(k, p, v) {
				} else if l.borjaDyrka(p.Nr, v, takt) {
				} else if !l.taTillbaka(p.Nr, v) {
					if l.vand.sattUpp(p.Nr, v, takt, l.data) {
						l.kortUr(v, "uppsatt", l.radFacklor(v))
					} else if v.Oppnar == nil {
						l.svara(p, v, takt, "logg_inget_att_ta")
					}
				}
			case "l":
				l.laggFackla(k, p.Nr, v)
			case "tand":
				l.tandFacklan(v)
			case "lk":
				l.borjaLaka(k, p, v)
			default:
				if sort, n, ok := tolkaGava(o); ok {
					if sort == "ge" {
						l.geForemal(k, p.Nr, v, n)
					} else {
						l.geGuld(k, p.Nr, v, n)
					}
				} else if sort, id, ok := tolkaDockan(o); ok {
					switch {
					case sort == "pa" && l.arDryck(v, id):
						l.drick(k, p, v, id)
					case sort == "pa":
						if !l.taPa(v, id) && l.forbannadPa(v, id) {
							l.svara(p, v, takt, "logg_sitter_fast")
						}
					case !l.taAv(v, id) && l.forbannadAv(v, id):
						l.svara(p, v, takt, "logg_sitter_fast")
					}
				} else if sort, id, x, y, ok := tolkaForemal(o); ok {
					switch sort {
					case "k":
						l.taForemal(v, id)
					case "p":
						v.flyttaForemal(id, x, y)
					case "s":
						l.slappaForemal(v, id)
					}
				} else if typ, ok := tolkaRista(o); ok {
					l.vand.rista(p.Nr, v, typ, l.data)
				} else if id, ok := tolkaAnfall(o); ok {
					v.Anfaller = id
					v.Hall, v.Minst = "", ""
				} else {
					v.Anfaller = 0
					kanUpp := l.vand.paUppgang(v)
					if o == "upp" && !kanUpp {
						l.svara(p, v, takt, "logg_inte_ingangen")
					}
					if v.onska(o, kanUpp) {
						v.UppeTakt = takt
						l.uppVidSchaktet(p.Nr, v, takt)
						l.logga("logg_upp", "namn", p.Namn, "guld", strconv.Itoa(v.Guld))
						l.kortUr(v, "uppe", kortrad{l.data.Text("rad_uppe", "guld", strconv.Itoa(v.Guld)), "gold"})
					}
				}
			}
		}
		if borta {
			if v.irrbloss() {
				l.irrblossTakt(p.Nr, v, takt)
			}
			continue
		}
		l.forfolj(k, p.Nr, v)
		l.klattra(p.Nr, v)
		// Ett steg mot en varelse är ett slag.
		if e := l.vand.stega(p.Nr, v, takt, l.data); e != nil {
			l.anfall(k, p.Nr, v, e, true)
		}
		l.laka(k, p.Nr, v)
		v.facklaVilar, v.varme = vilar[p.Nr], varme
		forut := v.Fackla
		v.branna(l.data)
		if forut > 0 && v.Fackla == 0 {
			l.kortUr(v, "slocknad")
		} else if forut == 1 && v.Fackla > 1 {
			l.kortUr(v, "fackla_ny", l.radFacklor(v))
		}
		v.vila(takt, l.data, l.vand.tillsammans(v, l.data))
		l.oppna(p.Nr, v, takt)
		if l.vand.plocka(v, l.data) {
			l.kortUr(v, "fackla_hittad", l.radFacklor(v))
		}
		l.plockaHog(p.Nr, v)
		l.foremalensTakt(k, p.Nr, v)
		l.klinga(k, p.Nr, v)
		l.dyrka(p.Nr, v, takt)
		l.vand.sikten(v, l.data)
		l.vand.upptacka(v, l.data, l)
		l.utlos(k, p.Nr, v)
		l.kannaTyngden(p, v)
	}
	l.lyftForbannelser(k)
	l.tvaTakt(k)
	l.eldstadernasTakt(k)
	l.vackelsensTakt(k)
	l.vand.minnasAndra(takt)
	l.vand.glomSpar(takt, l.data)
	l.vand.slocknaUppsatta(takt)
	l.upptackaTecken()
	l.viskningar(k)
	l.sagSpar(takt)
	l.vand.vakna(l.data)
	l.vand.varelsernasTakt(k, l.data)
	for _, e := range l.vand.Varelser {
		if e.Liv > 0 && l.vand.nara(e) {
			if t := l.data.varelsetyp(e.Typ); t != nil {
				l.varelsenSlar(k, e, t)
			}
		}
	}
	for _, v := range l.vand.vandrare() {
		slut = slut && (v.Uppe || v.Dod)
	}
	l.loggaSedda()
	l.loggaTeman()
	l.loggaPlatser()
	l.loggaUppgangar()
	l.handelserna(k)
	l.kollaMotet(k)
	l.nattensTakt(k)
	slut = slut || l.vand.Natt != nil && l.vand.Natt.Grytt
	if takt%600 == 0 {
		l.glomStangda()
	}
	// Sikten räknas om efter hela takten, med varelserna och ljuset som de
	// blev. Annars gjorde sidan det när den byggde vyn, och AI:n såg olika
	// beroende på om någon tittade (docs/samma-fro.md).
	for _, v := range l.vand.vandrare() {
		l.vand.sikten(v, l.data)
	}
	l.taAvtryck(k, takt)
	if slut {
		l.logga("logg_slut")
		l.byggKronika(k)
	}
	return slut
}

func (l *lobby) Handelse(_ *grund.Kvall, h grund.Handelse) {
	namn := h.Plats.Namn
	switch h.Typ {
	case grund.HandelseNy:
		l.logga("logg_ny", "namn", namn)
	case grund.HandelseBort:
		delete(l.redo, h.Plats.Nr)
		delete(l.klass, h.Plats.Nr)
		l.logga("logg_bort", "namn", namn)
	case grund.HandelseBorta:
		delete(l.redo, h.Plats.Nr)
		l.logga("logg_borta", "namn", namn)
	case grund.HandelseTillbaka:
		l.logga("logg_tillbaka", "namn", namn)
	case grund.HandelseOvertagen:
		l.logga("logg_overtagen", "namn", namn)
	case grund.HandelseAterfick:
		l.logga("logg_aterfick", "namn", namn)
	case grund.HandelseAnnanFlik:
		l.logga("logg_annanflik", "namn", namn)
	}
}

// TillstandFor är det sidan kl ser: det platsen ser, eller för en
// åskådare i provläget det vandraren den följer ser.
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
	} else if nr, ok := l.tittar[kl]; ok && k.BaraAI() {
		// Åskådaren ser loggen för vandraren den följer.
		v = l.Tillstand(k, k.Plats(nr)).(spelarvy)
		v.Spelledare = kl.Lokal
		v.Tittar = &nr
		l.sikt(k, &v, kl, nr, k.Takt())
	}
	return v
}

// glomStangda glömmer det som skickats till sidor som har stängt.
func (l *lobby) glomStangda() {
	for kl := range l.skickat {
		if kl.Borta() {
			delete(l.skickat, kl)
			delete(l.serSkickad, kl)
			delete(l.tittar, kl)
		}
	}
}

// sikt lägger det platsens vandrare ser i vyn: chunkarna den inte har
// fått, sikten när den har ändrats, den andra bara när den syns, och
// skenet från den andras fackla när den syns på avstånd.
func (l *lobby) sikt(k *grund.Kvall, v *spelarvy, kl *grund.Klient, nr, takt int) {
	jag := l.vand.V[nr]
	if jag == nil {
		return
	}
	v.Chunks = l.nyaChunks(kl, jag)
	v.Borta = l.vand.Borta
	v.Senast, v.Nalar = jag.Senast, jag.Nalar
	v.Spar = l.syndaSpar(jag, nr, takt)
	// Krönikan och dess karta, en gång till varje sida (kronika.go).
	if l.vand.Kronika != nil && !l.kronikaSkickad[kl] {
		if l.kronikaSkickad == nil {
			l.kronikaSkickad = map[*grund.Klient]bool{}
		}
		l.kronikaSkickad[kl] = true
		v.Kronika, v.KronikaChunkar = l.vand.Kronika, l.kronikaChunkar()
	}
	v.Uppsatta = l.uppsattaNara(jag)
	v.Tecken = l.kandaTecken(jag)
	v.Ljud = jag.ljud
	v.Kort = jag.kort
	if l.avritatSkickad == nil {
		l.avritatSkickad = map[*grund.Klient]int{}
	}
	if jag.AvritadVid > 0 && l.avritatSkickad[kl] != jag.AvritadVid {
		l.avritatSkickad[kl] = jag.AvritadVid
		v.Avritat = jag.allaAvritade(l.vand.djup.n)
	}
	if !jag.Uppe && !jag.Dod && !v.KanTa && !v.KanOppna && jag.Facklor > 0 {
		_, v.KanSatta = l.vand.murForFackla(jag)
	}

	v.Varelser = l.syndaVarelser(jag, takt)
	v.Guld = jag.Guld
	// Ryggsäcken och det som ligger bredvid i en hög eller en öppen kista
	// (foremal.go). Den andra får aldrig ens ryggsäck.
	v.Ryggsack = l.data.foremalvyer(jag.Ryggsack)
	v.Pa, v.Slackt = l.data.foremalvyer(jag.Pa), jag.Slackt > 0
	v.Tyngd, v.TyngdGrans = jag.tyngd(l.data), l.data.Foremal.TyngdGrans
	if !jag.Uppe && !jag.Dod {
		for _, h := range l.vand.hogarBredvid(jag) {
			v.Bredvid = append(v.Bredvid, l.data.foremalvyer(h.Foremal)...)
			if h.Dod > 0 {
				v.BredvidDod = platsnamn(k, h.Dod-1)
			}
		}
		if n, _ := l.vand.bredvid(nr, jag); n >= 0 {
			v.KanGe = platsnamn(k, n)
		}
		_, _, v.KanLaka = l.vand.kanLaka(nr, jag)
		v.Laker = jag.lakningsDel(takt)
		_, v.KanElda = l.vand.eldstadVid(jag, l.data)
		v.Varme = l.vand.varme(takt, l.data)
	}
	v.Eldar = l.vand.eldar(jag, takt, l.data)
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
	if !jag.Uppe && !jag.Dod {
		// Efter dånet pekar pilen mot ljusschaktet (natten.go).
		hem := jag.hem()
		if n := l.vand.Natt; n != nil && n.Schakt != nil {
			hem = *n.Schakt
		}
		v.Hem = &hem
	}
	v.Natt = l.nattvy(takt)
	_, _, v.KanOppna = l.vand.kistaNara(jag)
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
		kropp := w.kropp()
		syns := n == nr || w.Uppe || jag.Uppe || jag.Dod || jag.ser(kropp[0], kropp[1]) || w.irrbloss()
		if !syns {
			if jag.friSikt(w.X, w.Y) && w.radie(l.data) > 1 {
				v.Sken = append(v.Sken, [2]int{w.X, w.Y})
			}
			continue
		}
		vy := vandrarvy{
			Nr: n, Klass: w.Klass, X: w.X, Y: w.Y, FranX: w.FranX, FranY: w.FranY, Steg: w.Steg, Uppe: w.Uppe, Ingang: w.Ingang,
			Liv: w.Liv, MaxLiv: w.MaxLiv, Dod: w.Dod, DogTakt: w.DogTakt, Slag: w.Slag, Traffad: w.Traffad, Tid: w.StegTakter,
			Bar: w.bar(), Slocknad: w.Fackla <= 0,
		}
		if w.Dod {
			// Kroppen ligger där hen föll, och irrblosset går för sig.
			vy.X, vy.Y, vy.FranX, vy.FranY = kropp[0], kropp[1], kropp[0], kropp[1]
			if w.irrbloss() {
				vy.Irr = &irrvy{w.X, w.Y, w.FranX, w.FranY, w.Steg, w.LagaTill}
			}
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
	return chunkvy{x, y, c.Sort, c.Tema, string(rutor), facklor, v.settBitar(dj.n, x, y), losa, kistor, v.avritatBitar(dj.n, x, y), l.vand.tvaDekor(c), plats, c.Uppgang, dj.gallervy(c)}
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
}

func (l *lobby) Bild(*grund.Kvall) (json.RawMessage, error) {
	b := lobbybild{Redo: []int{}, Logg: l.logg, LoggN: l.loggN, Vand: l.vand, Mote: l.mote, Klass: l.klass}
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
	if b.Mote != "" {
		l.mote = b.Mote
	}
	if l.vand != nil {
		l.vand.byggDjupet(k, l.data)
	}
	return nil
}

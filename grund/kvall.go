package grund

// Kvällen: allt som händer så länge skalet (eller den lokala servern) är
// öppet. Den håller platserna, vilka sidor som är anslutna, omgångens
// takt, fröet och AI som tar över en frånvarande spelare. Spelet kopplas
// in genom Spel och vet själv vad ett önskemål gör.
//
// Allt i en kväll sker med låset taget. Gor tar låset; metoderna som spelet
// anropar från sina egna anrop (de i Spel) förutsätter att det redan är
// taget.

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"sync"
	"time"
)

// Fas är var kvällen står.
type Fas string

const (
	FasLobby  Fas = "lobby"  // innan en omgång; platser kommer och går
	FasOmgang Fas = "omgang" // en omgång pågår, takt för takt
	FasSlut   Fas = "slut"   // omgången är slut; nästa kan börja
)

// Spel är det kvällen behöver av spelet. Alla anrop sker med låset taget,
// så spelet får anropa kvällens metoder direkt men inte Gor.
type Spel interface {
	// NyttNamn ger ett namn till en ny plats.
	NyttNamn(k *Kvall) string
	// Meddelande tar hand om ett meddelande från en sida som grunden inte
	// känner till. raw är hela meddelandet.
	Meddelande(k *Kvall, kl *Klient, typ string, raw []byte)
	// Tillstand är det som platsen p ser av spelet. p är nil för en sida
	// utan plats. Ett spel som behöver veta vilken sida det skriver till
	// fyller i KlientTillstand i stället.
	Tillstand(k *Kvall, p *Plats) any
	// BorjaOmgang körs när en omgång börjar, efter att fröet är satt.
	BorjaOmgang(k *Kvall)
	// ArKvar säger om platsen fortfarande är med i omgången. Den som har
	// gått upp är inte kvar.
	ArKvar(k *Kvall, p *Plats) bool
	// GiltigOnskan säger om p får önska det här just nu.
	GiltigOnskan(k *Kvall, p *Plats, onskan string) bool
	// AIOnskan ger ett önskemål åt en plats som AI:n spelar, precis före
	// varje takt. Tomt betyder att fortsätta som förut.
	AIOnskan(k *Kvall, p *Plats) string
	// Takt avgör en takt. onskan har de nya önskemålen sedan förra takten,
	// i den ordning de kom,
	// bara för de platser som har något nytt. Svarar sant när omgången är
	// slut.
	Takt(k *Kvall, onskan map[int][]string) bool
	// Handelse säger att något har hänt med en plats, så att spelet kan
	// berätta det.
	Handelse(k *Kvall, h Handelse)
}

// KlientTillstand är det spel som skriver tillståndet för varje sida, till
// exempel för att skicka något en gång per sida eller för att en åskådare
// utan plats ska få något eget. Grunden använder den före Tillstand.
type KlientTillstand interface {
	TillstandFor(k *Kvall, kl *Klient) any
}

// Regler är det kvällen behöver veta från början.
type Regler struct {
	MaxPlatser int           // högst så många platser, förval 8
	Takt       time.Duration // en takts längd, förval 100 ms
	Franvaro   time.Duration // så länge en sida får vara borta innan AI tar över; 0 = aldrig
	// OnskemalPerTakt är hur många önskemål en plats högst får ha i kön
	// mellan två takter, förval 8. Kommer fler släpps de äldsta.
	OnskemalPerTakt int
	// UtanKlocka stänger av klockan: takterna kommer bara med TaktNu. För
	// testerna och simuleringen.
	UtanKlocka bool
	// BaraAI låter alla platser vara AI-spelare, för att prova spelet utan
	// människor. Annars står alltid en plats kvar åt en människa. Det går
	// att ändra under kvällen med SattBaraAI.
	BaraAI bool
}

// Kvall är kvällen.
type Kvall struct {
	mu       sync.Mutex
	spel     Spel
	regler   Regler
	Fro      *Fro
	platser  []*Plats // nil är en ledig plats
	klienter map[*Klient]bool
	aiAntal  int // så många AI-spelare som spelledaren vill ha
	// baraAINasta är BaraAI som spelledaren vill ha; under en omgång
	// gäller det från nästa.
	baraAINasta bool
	stangd      bool
	omgang      omgangsdata
	sparing     sparing // ögonblicksbilden som sparas när något ändras (bild.go)
}

// NyKvall ger en kväll i lobbyn. fro är den första omgångens frö, 0 för
// ett slumpat.
func NyKvall(spel Spel, r Regler, fro uint64) *Kvall {
	if r.MaxPlatser <= 0 {
		r.MaxPlatser = 8
	}
	if r.Takt <= 0 {
		r.Takt = 100 * time.Millisecond
	}
	if r.OnskemalPerTakt <= 0 {
		r.OnskemalPerTakt = 8
	}
	k := &Kvall{
		spel:     spel,
		regler:   r,
		Fro:      NyttFro(fro),
		platser:  make([]*Plats, r.MaxPlatser),
		klienter: map[*Klient]bool{},
	}
	k.baraAINasta = r.BaraAI
	k.omgang.fas = FasLobby
	return k
}

// Gor kör f med låset taget.
func (k *Kvall) Gor(f func()) {
	k.mu.Lock()
	defer k.mu.Unlock()
	f()
}

// Spel ger spelet som kvällen kör.
func (k *Kvall) Spel() Spel { return k.spel }

// Regler ger kvällens regler.
func (k *Kvall) Regler() Regler { return k.regler }

// SattFranvaro ändrar hur länge en sida får vara borta innan AI:n tar
// över, 0 för aldrig.
func (k *Kvall) SattFranvaro(d time.Duration) { k.regler.Franvaro = max(0, d) }

// Plats är en av kvällens platser, som en människa eller en AI-spelare
// sitter på.
type Plats struct {
	Nr   int    // 0 till MaxPlatser-1
	Namn string // slumpat av spelet
	// AI är sant för en AI-spelare, som datorn spelar från början.
	AI bool
	// Overtagen är sant när AI:n spelar åt en människa som har gått.
	Overtagen bool

	// varSpelledare är sant när sidan som senast satt här var
	// spelledarens. Den platsen står kvar när en omgång börjar, även om
	// spelledaren är på värdsidan just då.
	varSpelledare bool
	nyckel        string  // platsnyckeln; bara den spelarens webbläsare har den
	klient        *Klient // sidan som sitter här, nil när den är borta
	bortaTakt     int     // takten människan gick, 0 när hen är här
}

// Ansluten är sant när en sida sitter på platsen.
func (p *Plats) Ansluten() bool { return p.klient != nil }

// Klient är sidan som sitter på platsen, eller nil.
func (p *Plats) Klient() *Klient { return p.klient }

// Spelledare är sant när sidan på platsen kommer från spelledarens dator.
func (p *Plats) Spelledare() bool { return p.klient != nil && p.klient.Lokal }

// AIStyr är sant när datorn ger platsens önskemål.
func (p *Plats) AIStyr() bool { return p.AI || p.Overtagen }

// Platser ger alla platser som någon sitter på, i ordning.
func (k *Kvall) Platser() []*Plats {
	var ut []*Plats
	for _, p := range k.platser {
		if p != nil {
			ut = append(ut, p)
		}
	}
	return ut
}

// Plats ger platsen nr, eller nil.
func (k *Kvall) Plats(nr int) *Plats {
	if nr < 0 || nr >= len(k.platser) {
		return nil
	}
	return k.platser[nr]
}

// Manniskor räknar platserna med människor, anslutna och inte.
func (k *Kvall) Manniskor() (anslutna, borta int) {
	for _, p := range k.Platser() {
		switch {
		case p.AI:
		case p.Ansluten():
			anslutna++
		default:
			borta++
		}
	}
	return
}

// HandelseTyp är vad som har hänt med en plats.
type HandelseTyp string

const (
	HandelseNy        HandelseTyp = "ny"        // en ny plats
	HandelseBort      HandelseTyp = "bort"      // platsen är borta ur kvällen
	HandelseBorta     HandelseTyp = "borta"     // människan har gått
	HandelseTillbaka  HandelseTyp = "tillbaka"  // människan är tillbaka
	HandelseOvertagen HandelseTyp = "overtagen" // AI:n spelar åt människan
	HandelseAterfick  HandelseTyp = "aterfick"  // människan spelar själv igen
	HandelseAnnanFlik HandelseTyp = "annanflik" // en annan flik tog platsen
)

// Handelse är något som har hänt med en plats.
type Handelse struct {
	Typ   HandelseTyp
	Plats *Plats
}

func (k *Kvall) handelse(t HandelseTyp, p *Plats) {
	k.spel.Handelse(k, Handelse{Typ: t, Plats: p})
}

// nyNyckel ger en slumpad platsnyckel.
func nyNyckel() string {
	b := make([]byte, 15)
	rand.Read(b)
	return strings.ToLower(base32.StdEncoding.EncodeToString(b))
}

// anslut sätter sidan på en plats. Har sidan en platsnyckel som hör till
// en plats får den tillbaka platsen. Är nyckeln flikens egen (egen) tar
// den platsen även om en annan anslutning sitter där, eftersom det är
// samma flik som har laddats om eller tappat anslutningen; den nyaste
// vinner. En lånad nyckel, från en annan flik i samma webbläsare, ger bara
// platsen när ingen sitter där, så att två flikar blir två spelare.
// Annars får sidan en ny plats om det går.
func (k *Kvall) anslut(kl *Klient, nyckel string, egen bool) {
	if kl.plats != nil {
		return
	}
	if p := k.platsMedNyckel(nyckel); p != nil && (egen || !p.Ansluten()) {
		k.tillbaka(kl, p)
		return
	}
	if k.omgang.fas == FasOmgang {
		kl.Skicka(map[string]string{"t": "pagar"})
		k.skickaTill(kl)
		return
	}
	nr := k.ledigPlats()
	if nr < 0 {
		kl.Skicka(map[string]string{"t": "full"})
		k.skickaTill(kl)
		return
	}
	p := &Plats{Nr: nr, Namn: k.spel.NyttNamn(k), nyckel: nyNyckel(), klient: kl, varSpelledare: kl.Lokal}
	k.platser[nr] = p
	kl.plats = p
	kl.Skicka(map[string]any{"t": "plats", "nr": p.Nr, "nyckel": p.nyckel})
	k.handelse(HandelseNy, p)
	k.Sand()
}

func (k *Kvall) platsMedNyckel(nyckel string) *Plats {
	if nyckel == "" {
		return nil
	}
	for _, p := range k.Platser() {
		if !p.AI && p.nyckel == nyckel {
			return p
		}
	}
	return nil
}

// tillbaka ger sidan tillbaka sin plats.
func (k *Kvall) tillbaka(kl *Klient, p *Plats) {
	if gammal := p.klient; gammal != nil && gammal != kl {
		gammal.plats = nil
		gammal.Skicka(map[string]string{"t": "annanflik"})
		k.handelse(HandelseAnnanFlik, p)
	}
	varBorta := p.klient == nil
	p.klient, kl.plats = kl, p
	p.varSpelledare = kl.Lokal
	p.bortaTakt = 0
	kl.Skicka(map[string]any{"t": "plats", "nr": p.Nr, "nyckel": p.nyckel})
	if p.Overtagen {
		p.Overtagen = false
		k.handelse(HandelseAterfick, p)
	} else if varBorta {
		k.handelse(HandelseTillbaka, p)
	}
	k.kollaPaus()
	k.Sand()
}

// ledigPlats ger en ledig plats för en ny människa. Är alla upptagna får
// en människa som har gått, eller sist en AI-spelare, kliva åt sidan; med
// BaraAI står AI-spelarna kvar.
// Svarar -1 när det inte går.
func (k *Kvall) ledigPlats() int {
	for i, p := range k.platser {
		if p == nil {
			return i
		}
	}
	for i, p := range k.platser {
		if !p.AI && !p.Ansluten() {
			k.taBort(i)
			return i
		}
	}
	for i := len(k.platser) - 1; i >= 0 && !k.regler.BaraAI; i-- {
		if k.platser[i].AI {
			k.taBort(i)
			return i
		}
	}
	return -1
}

func (k *Kvall) taBort(nr int) {
	p := k.platser[nr]
	if p == nil {
		return
	}
	k.platser[nr] = nil
	if p.klient != nil {
		p.klient.plats = nil
	}
	k.handelse(HandelseBort, p)
}

// lamna körs när en sida stänger. Platsen står kvar, så att samma
// webbläsare kan komma tillbaka till den.
func (k *Kvall) lamna(kl *Klient) {
	p := kl.plats
	if p == nil || p.klient != kl {
		return
	}
	p.klient, kl.plats = nil, nil
	if k.omgang.fas == FasOmgang {
		p.bortaTakt = max(1, k.omgang.takt)
	}
	k.handelse(HandelseBorta, p)
	k.kollaPaus()
	k.Sand()
}

// rensaBorta tar bort människor som har gått och inte kommit tillbaka.
// Körs när en omgång börjar och när kvällen går till lobbyn. Spelledarens
// plats står kvar, eftersom spelledaren ofta är på värdsidan när omgången
// startar; AI:n tar över tills hen går in själv igen.
func (k *Kvall) rensaBorta() {
	for i, p := range k.platser {
		if p != nil && !p.AI && !p.Ansluten() && !p.varSpelledare {
			k.taBort(i)
		}
	}
}

// AIAntal är så många AI-spelare som spelledaren vill ha.
func (k *Kvall) AIAntal() int { return k.aiAntal }

// SattAI sätter hur många AI-spelare som ska vara med. De kommer och går
// direkt i lobbyn och i slutet; under en omgång gäller det från nästa.
func (k *Kvall) SattAI(n int) {
	hogst := len(k.platser) - 1
	if k.baraAINasta {
		hogst = len(k.platser)
	}
	k.aiAntal = max(0, min(hogst, n))
	if k.omgang.fas != FasOmgang {
		k.fyllAI()
		k.Sand()
	}
}

// BaraAI är sant när alla platser är AI-spelare, och BaraAINasta när de
// ska vara det från nästa omgång.
func (k *Kvall) BaraAI() bool      { return k.regler.BaraAI }
func (k *Kvall) BaraAINasta() bool { return k.baraAINasta }

// SattBaraAI ändrar Regler.BaraAI. Det gäller direkt i lobbyn och i
// slutet; under en omgång från nästa. Med BaraAI kliver människorna av
// sina platser och tittar på; utan får de en plats igen.
func (k *Kvall) SattBaraAI(b bool) {
	k.baraAINasta = b
	if k.omgang.fas != FasOmgang {
		k.tillampaBaraAI()
		k.Sand()
	}
}

// tillampaBaraAI gör BaraAI till det spelledaren vill ha.
func (k *Kvall) tillampaBaraAI() {
	if k.regler.BaraAI == k.baraAINasta {
		return
	}
	k.regler.BaraAI = k.baraAINasta
	if k.regler.BaraAI {
		for i, p := range k.platser {
			if p != nil && !p.AI {
				k.taBort(i)
			}
		}
		k.fyllAI()
		return
	}
	k.aiAntal = min(k.aiAntal, len(k.platser)-1)
	k.fyllAI()
	for kl := range k.klienter {
		if kl.plats == nil && !kl.titta && !kl.borta {
			k.anslut(kl, "", false)
		}
	}
}

// fyllAI lägger till eller tar bort AI-spelare tills de är så många som
// spelledaren vill, så långt platserna räcker.
func (k *Kvall) fyllAI() {
	ai := 0
	for _, p := range k.Platser() {
		if p.AI {
			ai++
		}
	}
	for i := len(k.platser) - 1; i >= 0 && ai > k.aiAntal; i-- {
		if p := k.platser[i]; p != nil && p.AI {
			k.taBort(i)
			ai--
		}
	}
	for i := 0; i < len(k.platser) && ai < k.aiAntal; i++ {
		if k.platser[i] == nil {
			p := &Plats{Nr: i, Namn: k.spel.NyttNamn(k), AI: true}
			k.platser[i] = p
			k.handelse(HandelseNy, p)
			ai++
		}
	}
}

// Stang säger till alla sidor att kvällen är slut. De slutar då försöka
// ansluta på nytt.
func (k *Kvall) Stang() {
	k.stangd = true
	k.stoppaKlockan()
	for kl := range k.klienter {
		kl.Skicka(map[string]string{"t": "stangt"})
	}
}

// Stangd är sant när kvällen är stängd.
func (k *Kvall) Stangd() bool { return k.stangd }

// ErrInteNu: det går inte i den här fasen.
var ErrInteNu = errors.New("det går inte just nu")

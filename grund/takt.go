package grund

// Vandringen och takten. Kvällen avgör världen en takt i taget, tio gånger
// i sekunden, utan att vänta på någon. Det en spelare vill göra är ett
// önskemål som tas emot mellan takterna; grunden lämnar över det senaste
// för varje plats till nästa takt, och spelet minns det så länge det
// gäller. AI:n ger sina önskemål precis före takten. Spelet räknar all tid
// i takter, så att samma frö och samma önskemål i samma takter ger samma
// vandring (docs/takten.md).

import (
	"errors"
	"time"
)

// taktak stoppar en vandring som aldrig tar slut, så att ett fel i spelet
// inte låser kvällen.
const taktak = 24 * time.Hour

// efterslapp är hur långt efter klockan får ligga innan den släpper det
// och fortsätter därifrån, så att en flik som har sovit inte rusar ikapp.
const efterslapp = time.Second

// ErrForMangaTakter: vandringen tog aldrig slut.
var ErrForMangaTakter = errors.New("vandringen tog aldrig slut")

type omgangsdata struct {
	fas    Fas
	takt   int              // 1, 2 … under omgången, 0 innan första takten
	onskan map[int][]string // nya önskemål sedan förra takten, på plats, i den ordning de kom
	nasta  time.Time        // när nästa takt ska avgöras
	timer  *time.Timer
	gang   int  // ökar när klockan startas om, så att en gammal timer inget gör
	pausad bool // ingen människa är ansluten, eller alla har pausat
	fel    error
}

// Fas ger var kvällen står.
func (k *Kvall) Fas() Fas { return k.omgang.fas }

// Takt ger takten under omgången, 0 innan den första och utanför.
func (k *Kvall) Takt() int { return k.omgang.takt }

// Pausad är sant när takten står still för att ingen människa är ansluten
// eller alla har pausat.
func (k *Kvall) Pausad() bool { return k.omgang.pausad }

// Fel ger varför den senaste omgången stoppades, eller nil.
func (k *Kvall) Fel() error { return k.omgang.fel }

// Takter räknar om en tid till takter, avrundat uppåt.
func (k *Kvall) Takter(d time.Duration) int {
	t := k.regler.Takt
	return int((d + t - 1) / t)
}

// StartaOmgang börjar en omgång från lobbyn eller slutet: de som har gått
// tas bort, AI-spelarna fylls på, fröet sätts och takten börjar gå.
func (k *Kvall) StartaOmgang() error {
	if k.omgang.fas == FasOmgang || k.stangd {
		return ErrInteNu
	}
	k.tillampaBaraAI()
	k.rensaBorta()
	k.fyllAI()
	if len(k.Platser()) == 0 {
		return ErrInteNu
	}
	k.Fro.Borja()
	gang := k.omgang.gang
	k.omgang = omgangsdata{fas: FasOmgang, onskan: map[int][]string{}, gang: gang}
	k.spel.BorjaOmgang(k)
	k.kollaPaus()
	if !k.omgang.pausad {
		k.startaKlockan()
	}
	k.Sand()
	return nil
}

// AvslutaNu gör slut på omgången direkt. För spelledaren.
func (k *Kvall) AvslutaNu() {
	if k.omgang.fas == FasOmgang {
		k.avsluta()
	}
}

// TillLobby går från slutet till lobbyn.
func (k *Kvall) TillLobby() {
	if k.omgang.fas == FasOmgang {
		return
	}
	gang := k.omgang.gang
	k.omgang = omgangsdata{fas: FasLobby, gang: gang}
	k.tillampaBaraAI()
	k.rensaBorta()
	k.fyllAI()
	k.Sand()
}

// startaKlockan låter nästa takt komma om en takt. Utan klocka
// (Regler.UtanKlocka) kommer takterna bara med TaktNu.
func (k *Kvall) startaKlockan() {
	k.stoppaKlockan()
	if k.regler.UtanKlocka {
		return
	}
	k.omgang.nasta = time.Now().Add(k.regler.Takt)
	k.planera()
}

// planera ställer timern till nästa takt.
func (k *Kvall) planera() {
	o := &k.omgang
	gang := o.gang
	o.timer = time.AfterFunc(max(0, time.Until(o.nasta)), func() {
		k.Gor(func() {
			if k.omgang.gang != gang || k.omgang.fas != FasOmgang || k.omgang.pausad {
				return
			}
			k.takt()
			if k.omgang.fas != FasOmgang {
				return
			}
			// Nästa takt räknas från när den här skulle komma, så att
			// takten håller sig till sin längd. Ligger klockan för långt
			// efter fortsätter den härifrån.
			o := &k.omgang
			o.nasta = o.nasta.Add(k.regler.Takt)
			if time.Since(o.nasta) > efterslapp {
				o.nasta = time.Now()
			}
			k.planera()
		})
	})
}

func (k *Kvall) stoppaKlockan() {
	o := &k.omgang
	o.gang++
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
}

// TaktNu avgör en takt direkt. För testerna och simuleringen, där
// klockan är avstängd.
func (k *Kvall) TaktNu() {
	if k.omgang.fas == FasOmgang && !k.omgang.pausad {
		k.takt()
	}
}

// takt avgör en takt: AI:n tar över dem som har varit borta, AI:n ger
// sina önskemål, och spelet avgör takten med de nya önskemålen.
func (k *Kvall) takt() {
	o := &k.omgang
	o.takt++
	if time.Duration(o.takt)*k.regler.Takt > taktak {
		o.fel = ErrForMangaTakter
		k.avsluta()
		return
	}
	k.taOverFranvarande()
	for _, p := range k.Platser() {
		if p.AIStyr() && k.spel.ArKvar(k, p) {
			if onskan := k.spel.AIOnskan(k, p); onskan != "" {
				k.koa(p.Nr, onskan)
			}
		}
	}
	nya := o.onskan
	o.onskan = map[int][]string{}
	if k.spel.Takt(k, nya) {
		k.avsluta()
		return
	}
	k.Sand()
}

// valjOnskan tar emot en människas önskemål. Spelade AI:n åt hen får hen
// tillbaka platsen.
func (k *Kvall) valjOnskan(kl *Klient, onskan string) {
	p := kl.plats
	o := &k.omgang
	if p == nil || o.fas != FasOmgang || p.AI || !k.spel.ArKvar(k, p) || !k.spel.GiltigOnskan(k, p, onskan) {
		return
	}
	if p.Overtagen {
		p.Overtagen = false
		k.handelse(HandelseAterfick, p)
	}
	k.koa(p.Nr, onskan)
	k.Andrad()
}

// koa lägger ett önskemål sist i platsens kö till nästa takt. Två
// önskemål mellan samma takter kommer alltså båda fram, i ordning. Kön
// håller högst OnskemalPerTakt; kommer fler släpps de äldsta.
func (k *Kvall) koa(nr int, onskan string) {
	o := &k.omgang
	ko := append(o.onskan[nr], onskan)
	if n := k.regler.OnskemalPerTakt; len(ko) > n {
		ko = ko[len(ko)-n:]
	}
	o.onskan[nr] = ko
}

// avsluta gör slut på omgången. AI:n släpper de platser den har tagit
// över, så att de blir lediga om människorna inte kommer tillbaka.
func (k *Kvall) avsluta() {
	k.stoppaKlockan()
	o := &k.omgang
	o.fas = FasSlut
	o.pausad = false
	o.onskan = nil
	for _, p := range k.Platser() {
		p.Overtagen = false
		p.bortaTakt = 0
	}
	k.Sand()
}

// Sand skickar tillståndet till alla sidor.
func (k *Kvall) Sand() {
	k.Andrad()
	for kl := range k.klienter {
		k.skickaTill(kl)
	}
}

func (k *Kvall) skickaTill(kl *Klient) {
	var spel any
	if s, ok := k.spel.(KlientTillstand); ok {
		spel = s.TillstandFor(k, kl)
	} else {
		spel = k.spel.Tillstand(k, kl.plats)
	}
	kl.Skicka(map[string]any{"t": "tillstand", "grund": k.vy(kl), "spel": spel})
}

// PlatsVy är det alla ser om en plats: pricken och namnet.
type PlatsVy struct {
	Nr         int    `json:"nr"`
	Namn       string `json:"namn"`
	AI         bool   `json:"ai,omitempty"`
	Overtagen  bool   `json:"overtagen,omitempty"`
	Ansluten   bool   `json:"ansluten"`
	Spelledare bool   `json:"spelledare,omitempty"`
}

// Vy är grundens del av tillståndet som varje sida får.
type Vy struct {
	Fas     Fas       `json:"fas"`
	Takt    int       `json:"takt,omitempty"`
	TaktMs  int       `json:"taktMs"` // en takts längd, så att sidan kan glida mellan takterna
	Pausad  bool      `json:"pausad,omitempty"`
	Du      int       `json:"du"` // ens egen plats, -1 utan plats
	Platser []PlatsVy `json:"platser"`
}

// PlatsVy ger det alla ser om p.
func (p *Plats) Vy() PlatsVy {
	return PlatsVy{
		Nr: p.Nr, Namn: p.Namn, AI: p.AI, Overtagen: p.Overtagen,
		Ansluten: p.AI || p.Ansluten(), Spelledare: p.Spelledare(),
	}
}

func (k *Kvall) vy(kl *Klient) Vy {
	v := Vy{
		Fas: k.omgang.fas, Takt: k.omgang.takt, TaktMs: int(k.regler.Takt / time.Millisecond),
		Pausad: k.omgang.pausad, Du: -1, Platser: []PlatsVy{},
	}
	if kl.plats != nil {
		v.Du = kl.plats.Nr
	}
	for _, p := range k.Platser() {
		v.Platser = append(v.Platser, p.Vy())
	}
	return v
}

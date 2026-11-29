package grund

// Omgången och rundorna. Alla väljer drag samtidigt, och rundan avgörs när
// alla som spelar själva har valt eller tiden är slut. AI:n väljer direkt
// när rundan börjar. Spelet avgör vad dragen gör (Spel.Avgor).

import (
	"errors"
	"time"
)

// rundtak stoppar en omgång som aldrig tar slut, så att ett fel i spelet
// inte låser kvällen.
const rundtak = 100000

// ErrForMangaRundor: omgången tog aldrig slut.
var ErrForMangaRundor = errors.New("omgången tog aldrig slut")

type omgangsdata struct {
	fas      Fas
	runda    int            // 1, 2 … under omgången
	drag     map[int]string // rundans drag, på plats
	borjade  time.Time      // när rundan började
	slutar   time.Time      // när tiden för rundan är slut
	timer    *time.Timer    // tiden för rundan
	mintimer *time.Timer    // den kortaste tiden för rundan
	pausad   bool           // ingen människa är ansluten
	kvarPaus time.Duration  // tiden som var kvar när pausen började
	fel      error          // varför omgången stoppades, om den stoppades
}

// Fas ger var kvällen står.
func (k *Kvall) Fas() Fas { return k.omgang.fas }

// Runda ger rundan under omgången, 0 utanför.
func (k *Kvall) Runda() int { return k.omgang.runda }

// Pausad är sant när rundan står still för att ingen människa är ansluten.
func (k *Kvall) Pausad() bool { return k.omgang.pausad }

// Fel ger varför den senaste omgången stoppades, eller nil.
func (k *Kvall) Fel() error { return k.omgang.fel }

// HarValt är sant när platsen har ett drag den här rundan.
func (k *Kvall) HarValt(p *Plats) bool {
	_, ok := k.omgang.drag[p.Nr]
	return ok && k.omgang.fas == FasOmgang
}

// Drag ger platsens drag den här rundan, och om den har något.
func (k *Kvall) Drag(p *Plats) (string, bool) {
	if k.omgang.fas != FasOmgang {
		return "", false
	}
	d, ok := k.omgang.drag[p.Nr]
	return d, ok
}

// StartaOmgang börjar en omgång från lobbyn eller slutet: de som har gått
// tas bort, AI-spelarna fylls på, fröet sätts och första rundan börjar.
func (k *Kvall) StartaOmgang() error {
	if k.omgang.fas == FasOmgang || k.stangd {
		return ErrInteNu
	}
	k.rensaBorta()
	k.fyllAI()
	if len(k.Platser()) == 0 {
		return ErrInteNu
	}
	k.Fro.Borja()
	k.omgang = omgangsdata{fas: FasOmgang}
	k.spel.BorjaOmgang(k)
	k.nyRunda()
	k.fortsatt()
	return nil
}

// TillLobby går från slutet till lobbyn.
func (k *Kvall) TillLobby() {
	if k.omgang.fas == FasOmgang {
		return
	}
	k.omgang = omgangsdata{fas: FasLobby}
	k.rensaBorta()
	k.fyllAI()
	k.Sand()
}

// nyRunda börjar nästa runda: AI:n tar över dem som har varit borta,
// AI:n väljer sina drag och klockan börjar gå.
func (k *Kvall) nyRunda() {
	o := &k.omgang
	o.runda++
	o.drag = map[int]string{}
	k.taOverFranvarande()
	for _, p := range k.Platser() {
		if p.AIStyr() && k.spel.ArKvar(k, p) {
			o.drag[p.Nr] = k.spel.AIDrag(k, p)
		}
	}
	o.borjade = time.Now()
	k.startaKlockan(k.regler.Turtid)
	if d := k.regler.MinstaRunda; d > 0 {
		runda := o.runda
		o.mintimer = time.AfterFunc(d, func() {
			k.Gor(func() {
				if k.omgang.fas == FasOmgang && k.omgang.runda == runda {
					k.fortsatt()
				}
			})
		})
	}
	k.kollaPaus()
	k.Sand()
}

// startaKlockan låter rundan gå i d, eller utan gräns när d är 0.
func (k *Kvall) startaKlockan(d time.Duration) {
	o := &k.omgang
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
	o.slutar = time.Time{}
	if d <= 0 {
		return
	}
	o.slutar = time.Now().Add(d)
	runda := o.runda
	o.timer = time.AfterFunc(d, func() { k.Gor(func() { k.tidenUte(runda) }) })
}

func (k *Kvall) stoppaKlockan() {
	o := &k.omgang
	for _, t := range []*time.Timer{o.timer, o.mintimer} {
		if t != nil {
			t.Stop()
		}
	}
	o.timer, o.mintimer = nil, nil
}

// Kvar är tiden som är kvar av rundan, 0 när den inte har någon gräns.
func (k *Kvall) Kvar() time.Duration {
	o := &k.omgang
	if o.pausad {
		return o.kvarPaus
	}
	if o.slutar.IsZero() {
		return 0
	}
	return max(0, time.Until(o.slutar))
}

// tidenUte avgör rundan när tiden är slut, om det fortfarande är samma
// runda och den inte står pausad.
func (k *Kvall) tidenUte(runda int) {
	o := &k.omgang
	if o.fas != FasOmgang || o.runda != runda || o.pausad {
		return
	}
	k.avgor()
	k.fortsatt()
}

// AvgorNu avgör rundan direkt, som om tiden var slut. För spelledaren och
// testerna.
func (k *Kvall) AvgorNu() {
	if k.omgang.fas == FasOmgang {
		k.tidenUte(k.omgang.runda)
	}
}

// valjDrag tar emot en människas drag. Spelade AI:n åt hen för att hen
// stod still får hen tillbaka platsen med draget.
func (k *Kvall) valjDrag(kl *Klient, drag string) {
	p := kl.plats
	o := &k.omgang
	if p == nil || o.fas != FasOmgang || p.AI || !k.spel.ArKvar(k, p) || !k.spel.GiltigtDrag(k, p, drag) {
		return
	}
	if p.Overtagen {
		p.Overtagen = false
		k.handelse(HandelseAterfick, p)
	}
	p.stilla = 0
	o.drag[p.Nr] = drag
	k.Sand()
	k.fortsatt()
}

// allaHarValt är sant när alla som är kvar har ett drag.
func (k *Kvall) allaHarValt() bool {
	for _, p := range k.Platser() {
		if _, ok := k.omgang.drag[p.Nr]; !ok && k.spel.ArKvar(k, p) {
			return false
		}
	}
	return true
}

// fortsatt avgör rundor så länge alla har valt, rundan har stått sin
// kortaste tid och ingen paus hindrar. Med bara AI-spelare och utan kortaste
// tid går hela omgången här.
func (k *Kvall) fortsatt() {
	o := &k.omgang
	for o.fas == FasOmgang && !o.pausad && k.allaHarValt() {
		if d := k.regler.MinstaRunda; d > 0 && time.Since(o.borjade) < d {
			return // mintimer kommer tillbaka hit
		}
		if o.runda >= rundtak {
			o.fel = ErrForMangaRundor
			k.avsluta()
			return
		}
		k.avgor()
	}
}

// avgor avgör rundan och börjar nästa, eller avslutar omgången.
func (k *Kvall) avgor() {
	o := &k.omgang
	k.stoppaKlockan()
	drag := map[int]string{}
	for _, p := range k.Platser() {
		if !k.spel.ArKvar(k, p) {
			continue
		}
		d, ok := o.drag[p.Nr]
		drag[p.Nr] = d
		if !p.AIStyr() && p.Ansluten() && !ok {
			p.stilla++
		}
	}
	if k.spel.Avgor(k, drag) {
		k.avsluta()
		return
	}
	k.nyRunda()
}

// avsluta gör slut på omgången. AI:n släpper de platser den har tagit
// över, så att de blir lediga om människorna inte kommer tillbaka.
func (k *Kvall) avsluta() {
	k.stoppaKlockan()
	o := &k.omgang
	o.fas = FasSlut
	o.pausad = false
	o.drag = nil
	for _, p := range k.Platser() {
		p.Overtagen = false
		p.bortaRunda, p.stilla = 0, 0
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
	kl.Skicka(map[string]any{
		"t":     "tillstand",
		"grund": k.vy(kl),
		"spel":  k.spel.Tillstand(k, kl.plats),
	})
}

// PlatsVy är det alla ser om en plats: pricken och namnet.
type PlatsVy struct {
	Nr         int    `json:"nr"`
	Namn       string `json:"namn"`
	AI         bool   `json:"ai,omitempty"`
	Overtagen  bool   `json:"overtagen,omitempty"`
	Ansluten   bool   `json:"ansluten"`
	Valt       bool   `json:"valt,omitempty"`
	Spelledare bool   `json:"spelledare,omitempty"`
}

// Vy är grundens del av tillståndet som varje sida får.
type Vy struct {
	Fas     Fas       `json:"fas"`
	Runda   int       `json:"runda,omitempty"`
	Kvar    float64   `json:"kvar,omitempty"` // sekunder kvar av rundan
	Pausad  bool      `json:"pausad,omitempty"`
	Du      int       `json:"du"` // ens egen plats, -1 utan plats
	Platser []PlatsVy `json:"platser"`
}

func (k *Kvall) vy(kl *Klient) Vy {
	v := Vy{Fas: k.omgang.fas, Runda: k.omgang.runda, Pausad: k.omgang.pausad, Du: -1, Platser: []PlatsVy{}}
	if kvar := k.Kvar(); kvar > 0 {
		v.Kvar = kvar.Seconds()
	}
	if kl.plats != nil {
		v.Du = kl.plats.Nr
	}
	for _, p := range k.Platser() {
		v.Platser = append(v.Platser, PlatsVy{
			Nr: p.Nr, Namn: p.Namn, AI: p.AI, Overtagen: p.Overtagen,
			Ansluten: p.AI || p.Ansluten(), Valt: k.HarValt(p), Spelledare: p.Spelledare(),
		})
	}
	return v
}

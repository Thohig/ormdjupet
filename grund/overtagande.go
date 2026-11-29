package grund

// Frånvarande spelare. När en människa har
// gått mitt i en omgång tar AI:n över platsen efter så många hela rundor
// som spelledaren har valt (Regler.Franvaro). Detsamma gäller den som är
// kvar men står still och låter tiden gå ut utan att välja något drag.
// Kommer människan tillbaka med sin platsnyckel får hen genast tillbaka
// platsen; den som stod still får tillbaka den med nästa eget drag.
//
// Är ingen människa ansluten alls står rundan pausad, så att AI:n inte
// spelar klart omgången ensam. En omgång med bara AI-spelare går som vanligt.

import "time"

// kanTasOver är sant för en människas plats som är kvar i omgången men
// vars sida är borta.
func (k *Kvall) kanTasOver(p *Plats) bool {
	return k.omgang.fas == FasOmgang && p != nil && !p.AI && !p.Overtagen &&
		!p.Ansluten() && k.spel.ArKvar(k, p)
}

// starStilla är sant för en ansluten människa som har stått still så länge
// att AI:n ska ta över.
func (k *Kvall) starStilla(p *Plats) bool {
	return k.omgang.fas == FasOmgang && !p.AI && !p.Overtagen && p.Ansluten() &&
		k.regler.Franvaro > 0 && p.stilla >= k.regler.Franvaro && k.spel.ArKvar(k, p)
}

// taOverFranvarande körs när en runda börjar.
func (k *Kvall) taOverFranvarande() {
	n := k.regler.Franvaro
	if n <= 0 {
		return
	}
	for _, p := range k.Platser() {
		if k.kanTasOver(p) && p.bortaRunda > 0 && k.omgang.runda-p.bortaRunda >= n {
			k.taOver(p)
		} else if k.starStilla(p) {
			k.taOver(p)
		}
	}
}

// taOver låter AI:n spela åt människan på platsen. Har rundan redan börjat
// väljer AI:n ett drag direkt.
func (k *Kvall) taOver(p *Plats) {
	p.Overtagen = true
	p.stilla = 0
	if _, ok := k.omgang.drag[p.Nr]; !ok && k.omgang.drag != nil && k.spel.ArKvar(k, p) {
		k.omgang.drag[p.Nr] = k.spel.AIDrag(k, p)
	}
	k.handelse(HandelseOvertagen, p)
}

// TaOverNu låter spelledaren be AI:n ta över en frånvarande plats direkt.
func (k *Kvall) TaOverNu(nr int) bool {
	p := k.Plats(nr)
	if !k.kanTasOver(p) {
		return false
	}
	k.taOver(p)
	k.kollaPaus()
	k.Sand()
	k.fortsatt()
	return true
}

// skaPausa är sant när ingen människa är ansluten men någon människas
// plats fortfarande är med i omgången.
func (k *Kvall) skaPausa() bool {
	if k.omgang.fas != FasOmgang {
		return false
	}
	vantar := false
	for _, p := range k.Platser() {
		if p.AI {
			continue
		}
		if p.Ansluten() {
			return false
		}
		if k.spel.ArKvar(k, p) {
			vantar = true
		}
	}
	return vantar
}

// kollaPaus pausar rundan när den sista människan har gått, och låter den
// fortsätta när någon kommer tillbaka.
func (k *Kvall) kollaPaus() {
	o := &k.omgang
	switch ska := k.skaPausa(); {
	case ska && !o.pausad:
		o.pausad = true
		o.kvarPaus = 0
		if !o.slutar.IsZero() {
			o.kvarPaus = max(time.Second, time.Until(o.slutar))
		}
		k.stoppaKlockan()
	case !ska && o.pausad:
		o.pausad = false
		k.startaKlockan(o.kvarPaus)
		o.kvarPaus = 0
		o.borjade = time.Time{} // den kortaste tiden har redan gått
		k.fortsatt()
	}
}

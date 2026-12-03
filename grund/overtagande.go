package grund

// Frånvarande spelare. När en människas sida har varit borta mitt i en
// omgång så länge som spelledaren har valt (Regler.Franvaro) tar AI:n
// över platsen. Kommer människan tillbaka med sin platsnyckel får hen
// genast tillbaka platsen, och ett eget önskemål från den som AI:n har
// tagit över ger också tillbaka den. Att stå still räknas inte: i takten
// väntar ingen på någon.
//
// Är ingen människa ansluten alls står takten still, så att AI:n inte
// spelar klart omgången ensam. En omgång med bara AI-spelare går som vanligt.

// kanTasOver är sant för en människas plats som är kvar i omgången men
// vars sida är borta.
func (k *Kvall) kanTasOver(p *Plats) bool {
	return k.omgang.fas == FasOmgang && p != nil && !p.AI && !p.Overtagen &&
		!p.Ansluten() && k.spel.ArKvar(k, p)
}

// taOverFranvarande körs i början av varje takt.
func (k *Kvall) taOverFranvarande() {
	if k.regler.Franvaro <= 0 {
		return
	}
	n := k.Takter(k.regler.Franvaro)
	for _, p := range k.Platser() {
		if k.kanTasOver(p) && p.bortaTakt > 0 && k.omgang.takt-p.bortaTakt >= n {
			k.taOver(p)
		}
	}
}

// taOver låter AI:n spela åt människan på platsen.
func (k *Kvall) taOver(p *Plats) {
	p.Overtagen = true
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
	return true
}

// skaPausa är sant när ingen människa är ansluten, eller alla som är
// anslutna har pausat, men någon människas plats fortfarande är med i
// omgången och inte spelas av AI:n.
func (k *Kvall) skaPausa() bool {
	if k.omgang.fas != FasOmgang {
		return false
	}
	vantar := false
	for _, p := range k.Platser() {
		if p.AI {
			continue
		}
		if p.Ansluten() && !p.klient.paus {
			return false
		}
		if k.spel.ArKvar(k, p) {
			vantar = true
		}
	}
	return vantar
}

// pausa låter en sida be om paus, eller fortsätta (docs/ljudet.md). En
// paus ändrar inte vad som räknas i takter, så samma frö och samma
// önskemål ger samma vandring.
func (k *Kvall) pausa(kl *Klient, paus bool) {
	if kl.paus == paus {
		return
	}
	kl.paus = paus
	if kl.plats == nil {
		return
	}
	k.kollaPaus()
	k.Sand()
}

// kollaPaus pausar takten när den sista människan har gått eller pausat,
// och låter den gå igen när någon kommer tillbaka.
func (k *Kvall) kollaPaus() {
	o := &k.omgang
	switch ska := k.skaPausa(); {
	case ska && !o.pausad:
		o.pausad = true
		k.stoppaKlockan()
	case !ska && o.pausad:
		o.pausad = false
		k.startaKlockan()
	}
}

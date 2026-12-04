package main

// Provspelaren (docs/djupet-och-tyngden.md, steg 3): `go run . -provspel 20`
// spelar så många nätter utan webbläsare och skriver hur djupt den kom,
// hur många som dog och på vilken nivå. Den spelar som en AI-plats i
// grunden (AIOnskan), med ett önskemål per takt, och ser vandringen som
// spelet har den. Med -niva börjar den längre ner.
//
// Den spelar enkelt, som en spelare som vill ner: en stund på varje nivå
// går den runt till det den inte har sett, tar ur kistorna och tar på
// sig det den hittar, och sedan går den till den närmaste trappan ner.
// När halva natten har gått vänder den hem, trappa för trappa.
// Den slåss med det som jagar den, dricker en läkedryck med halva liven,
// flyr till trappan med ett liv kvar och vilar när inget syns. När djupet
// dånar går den till ljusschaktet. En nedfart till gruvbanan som den har
// sett tar den hellre än trappan, och vid ändstationen vevar den sig upp
// (docs/vagnen.md). Vägen hittar spelet självt (m:x,y),
// så provspelaren går vilse lika lite som en spelare med kartan.
//
// Med -vander n vänder den hem när guldet den bär är värt n uppe, eller
// när den har kommit till botten, och öppnar aldrig kistan i hjärtat
// (docs/hjartstenen.md, steg 4). Så går det att jämföra talet för den
// som vänder tidigt, den som låter kistan vara och den som tar
// hjärtstenen.

import (
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"

	"djupet/grund"
)

// provspelare är det provspelaren minns under en vandring.
type provspelare struct {
	r        *rand.Rand
	niva     int    // nivån den är på
	nivaTakt int    // takten den kom till nivån
	mal      [2]int // där den är på väg för att utforska
	harMal   bool
	stilla   int // takter på samma ruta med ett mål
	senast   [2]int
	kistor   map[[2]int]bool // kistorna den har försökt nå
	taAlla   bool            // en kista öppnades, ta det som ligger i den
	oppnade  bool
	utforska int         // takter på varje nivå innan den går ner
	paNiva   map[int]int // takter levande på varje nivå, 1 överst
	akNer    int         // åkturer ner med gruvbanan
	akUpp    int         // åkturer upp med gruvbanan
	vidVagn  bool        // stod vid ändstationen med vagnen förra takten
	vander   int         // vänder hem när guldet är värt så mycket uppe, och låter kistan i hjärtat vara
	vant     bool        // har vänt hem med -vander
	// kom är rutan där den kom ner på varje nivå (0 överst), så att den
	// hittar tillbaka till trappan eller ändstationen när den ska upp.
	kom map[int][2]int
}

// provspelsresultat är hur en natt gick.
type provspelsresultat struct {
	fro     uint64
	djupast int // 1 överst
	hur     string
	niva    int // nivån det slutade på
	orsak   string
	guld    int
	hjarta  bool // öppnade kistan i botten
	// hjartaSek är sekunden då kistan i botten öppnades (docs/punkterna.md,
	// T8), så att vägen hem därifrån kan mätas.
	hjartaSek int
	// trappaSek är sekunden då den kom upp från botten efter att ha väckt
	// djupet, och tal talet för den som kom upp (docs/hjartstenen.md).
	trappaSek int
	tal       int
	sek       int
	paNiva    map[int]int // takter på varje nivå
	akNer     int         // åkturer ner med gruvbanan
	akUpp     int         // åkturer upp med gruvbanan
	// sedd är hur stor del av varje nivå provspelaren hade sett när natten
	// var slut, för nivåerna med en ram (docs/storleken.md).
	sedd map[int]float64
}

// provspela spelar natter nätter från fröet fro, med en natt på minuter
// minuter, och skriver hur det gick.
//
// Med hjartat börjar den på den nedersta nivån och går direkt till kistan
// i hjärtat, för att mäta vägen hem (docs/botten.md, Vägen hem).
func provspela(d *Data, natter int, fro uint64, niva int, minuter float64, hjartat bool, vander int, ut io.Writer) {
	if hjartat {
		niva = d.Djupet.Nivaer.Max
	}
	fmt.Fprintf(ut, "Provspelet, %d nätter på %g minuter från frö %d", natter, minuter, fro)
	if hjartat {
		fmt.Fprint(ut, ", direkt till hjärtat")
	} else if niva > 1 {
		fmt.Fprintf(ut, ", från nivå %d", niva)
	}
	if vander > 0 {
		fmt.Fprintf(ut, ", vänder vid %d", vander)
	}
	fmt.Fprintln(ut, ":")
	var alla []provspelsresultat
	for i := range natter {
		r := provspelaNatt(d, fro+uint64(i), niva, minuter, hjartat, vander)
		alla = append(alla, r)
		rad := fmt.Sprintf("  frö %d: nivå %d som djupast, %s på nivå %d", r.fro, r.djupast, r.hur, r.niva)
		if r.orsak != "" {
			rad += " (" + r.orsak + ")"
		}
		if r.hur == "uppe" {
			rad += fmt.Sprintf(" med %d guld (talet %d)", r.guld, r.tal)
		}
		if r.hjarta {
			rad += fmt.Sprintf(", väckte djupet efter %d:%02d", r.hjartaSek/60, r.hjartaSek%60)
		}
		fmt.Fprintf(ut, "%s efter %d:%02d\n", rad, r.sek/60, r.sek%60)
	}
	skrivProvspel(alla, ut, d.Takt.TakterISekunden)
}

// skrivProvspel skriver det som är gemensamt för nätterna.
func skrivProvspel(alla []provspelsresultat, ut io.Writer, tps int) {
	if len(alla) == 0 {
		return
	}
	hur := map[string]int{}
	dog := map[int]int{}
	orsak := map[string]int{}
	summa, vackte, vackteUppe := 0, 0, 0
	paNiva := map[int]int{}
	sedd, seddAntal := map[int]float64{}, map[int]int{}
	for _, r := range alla {
		for n, a := range r.sedd {
			sedd[n] += a
			seddAntal[n]++
		}
		if r.hjarta {
			vackte++
			if r.hur == "uppe" {
				vackteUppe++
			}
		}
		for n, t := range r.paNiva {
			paNiva[n] += t
		}
		hur[r.hur]++
		summa += r.djupast
		if r.hur == "dog" {
			dog[r.niva]++
			orsak[r.orsak]++
		}
	}
	fmt.Fprintf(ut, "Uppe %d, dog %d, blev kvar %d av %d. Djupast i snitt nivå %.1f.\n",
		hur["uppe"], hur["dog"], hur["kvar"], len(alla), float64(summa)/float64(len(alla)))
	// Vägen hem från hjärtat, för dem som kom upp med hjärtstenen.
	hem, tal, talUppe := 0, 0, 0
	for _, r := range alla {
		if r.hjarta && r.hur == "uppe" {
			hem += r.sek - r.hjartaSek
		}
		if r.hur == "uppe" {
			tal += r.tal
			talUppe++
		}
	}
	if talUppe > 0 {
		fmt.Fprintf(ut, "Talet i snitt: %d för dem som kom upp, %d för alla.\n", tal/talUppe, tal/len(alla))
	}

	akNer, akUpp, dogEfter := 0, 0, 0
	for _, r := range alla {
		akNer += r.akNer
		akUpp += r.akUpp
		if r.akNer > 0 && r.hur == "dog" {
			dogEfter++
		}
	}
	if akNer > 0 {
		fmt.Fprintf(ut, "Åkte gruvbanan ner %d gånger och upp %d. Dog efter en åktur ner: %d.\n", akNer, akUpp, dogEfter)
	}
	if vackte > 0 {
		fmt.Fprintf(ut, "Öppnade kistan i botten %d gånger och kom upp med den %d.\n", vackte, vackteUppe)
		// Hur många som kom upp från botten efter kistan, och hur fort.
		nadde, sek := 0, 0
		for _, r := range alla {
			if r.trappaSek > 0 {
				nadde++
				sek += r.trappaSek - r.hjartaSek
			}
		}
		if nadde > 0 {
			fmt.Fprintf(ut, "Kom upp från botten efter kistan %d gånger, efter %d sekunder i snitt.\n", nadde, sek/nadde)
		}
		if vackteUppe > 0 {
			snitt := hem / vackteUppe
			fmt.Fprintf(ut, "Vägen hem från hjärtat tog %d:%02d i snitt.\n", snitt/60, snitt%60)
		}
	}
	if len(dog) > 0 {
		fmt.Fprint(ut, "Dog på nivå:")
		for _, n := range slices.Sorted(maps.Keys(dog)) {
			fmt.Fprintf(ut, " %d (%d)", n, dog[n])
		}
		fmt.Fprintln(ut)
		fmt.Fprint(ut, "Dog av:")
		for _, o := range slices.Sorted(maps.Keys(orsak)) {
			fmt.Fprintf(ut, " %s (%d)", o, orsak[o])
		}
		fmt.Fprintln(ut)
	}
	// Hur farlig varje nivå är: döda per tio minuter där, så att det inte
	// beror på hur länge provspelaren stannade.
	// Med en ram: hur stor del av nivån de som kom dit hade sett.
	fmt.Fprintln(ut, "Nivå  minuter där  dog  dog per 10 minuter  sett av nivån")
	for _, n := range slices.Sorted(maps.Keys(paNiva)) {
		min := float64(paNiva[n]) / float64(max(1, tps)) / 60
		per := 0.0
		if min > 0 {
			per = float64(dog[n]) / min * 10
		}
		andel := "-"
		if seddAntal[n] > 0 {
			andel = fmt.Sprintf("%.0f %%", 100*sedd[n]/float64(seddAntal[n]))
		}
		fmt.Fprintf(ut, "%4d  %11.1f  %3d  %17.2f  %13s\n", n, min, dog[n], per, andel)
	}
}

// provspelaNatt spelar en natt och svarar med hur den gick.
func provspelaNatt(d *Data, fro uint64, niva int, minuter float64, hjartat bool, vander int) provspelsresultat {
	l := nyLobby(d, 1)
	l.natt, l.niva = minuter, niva
	s := &provspelare{r: rand.New(rand.NewPCG(fro, 7)), kistor: map[[2]int]bool{}, utforska: d.takter(60), paNiva: map[int]int{}, vander: vander}
	if hjartat {
		s.utforska = 0 // ingen stund att utforska först
	}
	l.ai = s.onskan
	r := l.regler(0)
	r.UtanKlocka, r.BaraAI = true, true
	k := grund.NyKvall(l, r, fro)
	res := provspelsresultat{fro: fro, hur: "kvar", paNiva: s.paNiva}
	k.Gor(func() {
		k.SattAI(1)
		if err := l.gaNer(k); err != nil {
			panic(err)
		}
	})
	// Utan gräns för natten slutar provet efter två timmar.
	grans := d.takter(minuter*60) + 100
	if minuter <= 0 {
		grans = d.takter(2 * 3600)
	}
	for i := 0; i < grans; i++ {
		slut := false
		k.Gor(func() {
			k.TaktNu()
			slut = k.Fas() != grund.FasOmgang
			if l.vand != nil && l.vand.Vaknat && res.hjartaSek == 0 {
				res.hjartaSek = max(1, k.Takt()/max(1, d.Takt.TakterISekunden))
			}
			if l.vand != nil && res.hjartaSek > 0 && res.trappaSek == 0 {
				for _, v := range l.vand.vandrare() {
					if v.Uppe || !v.Dod && l.vand.djup.nivaFor(v.Y) < d.Djupet.Nivaer.Max-1 {
						res.trappaSek = max(1, k.Takt()/max(1, d.Takt.TakterISekunden))
					}
				}
			}
		})
		if slut {
			break
		}
	}
	k.Gor(func() {
		res.hjarta = l.vand.Vaknat
		for _, v := range l.vand.vandrare() {
			res.akNer, res.akUpp = s.akNer, s.akUpp
			res.djupast = v.Djupast + 1
			res.niva = l.vand.djup.nivaFor(v.Y) + 1
			res.sedd = map[int]float64{}
			for n := range v.Djupast + 1 {
				if a, ok := l.vand.djup.andelSedd(v, n); ok {
					res.sedd[n+1] = a
				}
			}
			res.sek = k.Takt() / max(1, d.Takt.TakterISekunden)
			switch {
			case v.Uppe:
				res.hur, res.guld = "uppe", v.Guld
				res.tal = d.Kronikan.tal(v.Guld, v.Djupast+1, l.barHjartstenen(v))
			case v.Dod:
				res.hur, res.orsak = "dog", v.DogAv
			}
		}
	})
	return res
}

// onskan är provspelarens önskemål i takten: ett, eller inget.
func (s *provspelare) onskan(k *grund.Kvall, p *grund.Plats, l *lobby) string {
	w, d := l.vand, l.data
	v := w.V[p.Nr]
	if v == nil || v.Uppe || v.Dod || v.Oppnar != nil {
		s.oppnade = s.oppnade || v != nil && v.Oppnar != nil
		return ""
	}
	takt := k.Takt()
	har := [2]int{v.X, v.Y}
	s.paNiva[w.djup.nivaFor(v.Y)+1]++
	if s.vidVagn && w.djup.nivaFor(v.Y) < s.niva {
		s.akUpp++
	}
	s.vidVagn = w.paBana(v) == "upp"
	if n := w.djup.nivaFor(v.Y); n != s.niva || s.nivaTakt == 0 {
		if n > s.niva && s.nivaTakt > 0 {
			if s.kom == nil {
				s.kom = map[int][2]int{}
			}
			s.kom[n] = har
		}
		s.niva, s.nivaTakt, s.harMal = n, takt, false
	}
	gaTill := func(m [2]int) string {
		if v.Mal != nil && *v.Mal == m {
			return ""
		}
		return "m:" + strconv.Itoa(m[0]) + "," + strconv.Itoa(m[1])
	}

	// En kista som just öppnades: ta det som ligger i den.
	if s.oppnade {
		s.oppnade = false
		return "k:alla"
	}
	// Facklan.
	if v.Fackla == 0 && v.Facklor > 0 {
		return "tand"
	}
	if _, ok := w.vaggfackla(v); ok && v.Fackla < d.takter(d.Sikten.Brinntid)/2 {
		return "ta"
	}

	// När djupet har dånat går den till ljusschaktet.
	if w.danat() && w.Natt.Schakt != nil {
		if w.paUppgang(v) {
			return "upp"
		}
		return gaTill(*w.Natt.Schakt)
	}
	// När halva natten har gått, eller djupet har vaknat, vänder den hem,
	// trappa för trappa.
	hem := w.Natt != nil && takt*2 >= w.Natt.Langd || w.Vaknat
	// Med -vander vänder den när guldet är värt nog uppe, eller på botten.
	if s.vander > 0 && (d.Kronikan.tal(v.Guld, v.Djupast+1, false) >= s.vander || s.niva == d.Djupet.Nivaer.Max-1) {
		s.vant = true
	}
	hem = hem || s.vant

	// Läkedrycken med halva liven.
	if v.Liv*2 <= v.MaxLiv {
		for _, f := range v.Ryggsack {
			if f.Typ == "lakedryck" {
				return "pa:" + strconv.Itoa(f.ID)
			}
		}
	}

	// Varelserna den ser.
	var fiende *varelse
	flyr := false
	for _, e := range w.Varelser {
		if e.Liv <= 0 || !v.ser(e.X, e.Y) || avstand(har, [2]int{e.X, e.Y}) > 8 {
			continue
		}
		// Det som sover i hjärtat slåss den inte med: sovande väcker ett
		// slag det, och vaket vinner det. Den flyr i stället, för den är
		// snabbare (docs/botten.md, Vägen hem).
		if t := d.varelsetyp(e.Typ); t != nil && t.Hjartat {
			flyr = flyr || e.Syssla != "sover"
			continue
		}
		if fiende == nil || avstand(har, [2]int{e.X, e.Y}) < avstand(har, [2]int{fiende.X, fiende.Y}) {
			fiende = e
		}
	}
	if flyr {
		if l.kanRasa(v) != nil {
			return "ta"
		}
		if o, ok := s.hemat(w, v, gaTill); ok {
			return o
		}
	}
	if fiende != nil {
		nara := avstand(har, [2]int{fiende.X, fiende.Y})
		// Med ett liv kvar kastar den rökpulver, om den har, och flyr till
		// trappan den kom ner för.
		if v.Liv <= 1 && fiende.Jagar == p.Nr {
			for _, f := range v.Ryggsack {
				if f.Typ == "rokpulver" {
					return "pa:" + strconv.Itoa(f.ID)
				}
			}
		}
		if v.Liv <= 1 && nara > 1 {
			if v.NivaStart != nil {
				if *v.NivaStart == har {
					return "upp"
				}
				return gaTill(*v.NivaStart)
			}
			if w.paUppgang(v) {
				return "upp"
			}
			return gaTill(v.hem(w.djup))
		}
		if fiende.Jagar >= 0 || nara <= 3 {
			if v.Anfaller != fiende.ID {
				return "a:" + strconv.Itoa(fiende.ID)
			}
			return ""
		}
	}

	// Vilan när inget syns och liven är halva, vid trappan den kom ner för
	// om den är nära, där vilan går fortare.
	if v.Liv*2 <= v.MaxLiv && v.NivaStart != nil && !w.djup.iIngangsrum(v.X, v.Y) && avstand(har, *v.NivaStart) <= 20 {
		return gaTill(*v.NivaStart)
	}
	if v.Liv < v.MaxLiv && (v.Liv*2 <= v.MaxLiv || v.Mal == nil && v.Hall == "") {
		if v.Mal != nil || v.Hall != "" {
			return "sta"
		}
		return ""
	}

	// Det den hittade och kan ta på sig, men inte i händerna där facklan
	// sitter eller som släcker den.
	upptagna := map[string]bool{}
	for _, f := range v.Pa {
		if t := d.foremalstyp(f.Typ); t != nil {
			upptagna[t.Plats] = true
			if t.Plats == "bada" {
				upptagna["vanster"], upptagna["hoger"] = true, true
			}
		}
	}
	for _, f := range v.Ryggsack {
		t := d.foremalstyp(f.Typ)
		if t == nil || t.Dryck != nil || t.Plats == "" || t.Plats == "vanster" || t.Plats == "bada" || upptagna[t.Plats] {
			continue
		}
		return "pa:" + strconv.Itoa(f.ID)
	}

	// Kistorna den ser i närheten, men med -vander aldrig den i hjärtat.
	if p, _, ok := w.kistaNara(v); ok && !(s.vander > 0 && w.djup.iBotten(p)) {
		return "ta"
	}
	if m, ok := s.kistaAttNa(w, v); ok {
		return gaTill(m)
	}

	if hem {
		// Med spaden får den trappan att rasa bakom sig (docs/hjartstenen.md).
		if l.kanRasa(v) != nil {
			return "ta"
		}
		// Känner den ingen väg upp på nivån utforskar den, nedan, tills
		// den ser en.
		if o, ok := s.hemat(w, v, gaTill); ok {
			return o
		}
	}

	// På den nedersta nivån går den till hjärtat och öppnar kistan
	// (docs/botten.md).
	if !hem && s.niva == d.Djupet.Nivaer.Max-1 && takt-s.nivaTakt > s.utforska {
		if m, ok := w.djup.narmasteBotten(v.X, v.Y); ok {
			if _, _, nara := w.kistaNara(v); nara {
				return "ta"
			}
			for _, h := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
				if q := [2]int{m[0] + h[0], m[1] + h[1]}; w.djup.Gangbar(q[0], q[1]) {
					return gaTill(q)
				}
			}
		}
	}

	// Efter en stund på nivån går den ner.
	if !hem && takt-s.nivaTakt > s.utforska && s.niva < d.Djupet.Nivaer.Max-1 {
		if w.paBana(v) == "ner" {
			s.akNer++
			return "ner"
		}
		if w.paNer(v) {
			return "ner"
		}
		m, ok := w.djup.narmasteNer(v.X, v.Y)
		// En nedfart den har sett, med vagnen överst, tar den hellre än en
		// trappa som inte är mycket närmare (docs/vagnen.md).
		if f, fok := s.nedfart(w, v); fok && (!ok || avstand(har, f) < avstand(har, m)+40) {
			m, ok = f, true
		}
		if ok {
			return gaTill(m)
		}
	}

	// Annars går den till något den inte har sett.
	if har == s.senast && v.Mal != nil {
		s.stilla++
	} else {
		s.stilla = 0
	}
	s.senast = har
	if !s.harMal || har == s.mal || v.Mal == nil || s.stilla > 30 {
		s.harMal = s.nyttMal(w, v)
		s.stilla = 0
	}
	if s.harMal {
		return gaTill(s.mal)
	}
	return ""
}

// hemat tar provspelaren ett steg hemåt, trappa för trappa, och svarar
// falskt när den inte känner någon väg upp på nivån.
func (s *provspelare) hemat(w *vandring, v *vandrare, gaTill func([2]int) string) (string, bool) {
	// Vid ändstationen med vagnen vevar den sig upp (docs/vagnen.md).
	if w.paBana(v) == "upp" {
		if v.Vevar != nil {
			return "", true
		}
		return "ta", true
	}
	if w.paUppgang(v) || w.djup.nivatrappaVid(v.X, v.Y) {
		return "upp", true
	}
	m, ok := s.vagUpp(w, v)
	if !ok {
		return "", false
	}
	return gaTill(m), true
}

// vagUpp ger den närmaste väg upp på nivån vandraren är på som hen känner
// till: överst ingången, de uppgångar hen har sett, och trappan upp eller
// ändstationen där hen kom ner på nivån. Aldrig en ruta på en annan nivå.
func (s *provspelare) vagUpp(w *vandring, v *vandrare) ([2]int, bool) {
	dj := w.djup
	har := [2]int{v.X, v.Y}
	var kand [][2]int
	if dj.nivaFor(v.Ingang[1]) == s.niva {
		kand = append(kand, v.Ingang)
	}
	kand = append(kand, v.Uppgangar...)
	if k, ok := s.kom[s.niva]; ok {
		// Ändstationen bara när vagnen står där, så att den kan vevas upp.
		if c, nere, bana := dj.banaVid(k[0], k[1]); dj.nivatrappaVid(k[0], k[1]) || bana && nere && w.lageNere(c) {
			kand = append(kand, k)
		}
	}
	bast, bastAvst := [2]int{}, -1
	for _, u := range kand {
		if dj.nivaFor(u[1]) != s.niva {
			continue
		}
		if a := avstand(har, u); bastAvst < 0 || a < bastAvst {
			bast, bastAvst = u, a
		}
	}
	return bast, bastAvst >= 0
}

// nedfart ger den närmaste nedfarten på nivån som vandraren har sett och
// där vagnen står överst.
func (s *provspelare) nedfart(w *vandring, v *vandrare) ([2]int, bool) {
	dj := w.djup
	har := [2]int{v.X, v.Y}
	bast, ok := [2]int{}, false
	for _, f := range v.Nedfarter {
		c, _, finns := dj.banaVid(f[0], f[1])
		if !finns || w.lageNere(c) || dj.nivaFor(f[1]) != s.niva {
			continue
		}
		if !ok || avstand(har, f) < avstand(har, bast) {
			bast, ok = f, true
		}
	}
	return bast, ok
}

// kistaAttNa ger rutan bredvid en kista som vandraren ser och inte har
// försökt nå, om det finns någon nära.
func (s *provspelare) kistaAttNa(w *vandring, v *vandrare) ([2]int, bool) {
	dj := w.djup
	n := dj.n
	har := [2]int{v.X, v.Y}
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, kista := range dj.Chunk(bx, by).Kistor {
				p := [2]int{bx*n + kista[0], by*n + kista[1]}
				if dj.borta[p] || s.kistor[p] || avstand(p, har) > 12 || !v.harSett(n, p[0], p[1]) || s.vander > 0 && dj.iBotten(p) {
					continue
				}
				s.kistor[p] = true
				for _, h := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
					q := [2]int{p[0] + h[0], p[1] + h[1]}
					if dj.Gangbar(q[0], q[1]) {
						return q, true
					}
				}
			}
		}
	}
	return [2]int{}, false
}

// nyttMal lottar en ruta som vandraren inte har sett, nära henom.
func (s *provspelare) nyttMal(w *vandring, v *vandrare) bool {
	dj := w.djup
	for range 60 {
		x, y := v.X+s.r.IntN(41)-20, v.Y+s.r.IntN(41)-20
		if dj.nivaFor(y) != s.niva || !dj.Gangbar(x, y) || v.harSett(dj.n, x, y) {
			continue
		}
		s.mal = [2]int{x, y}
		return true
	}
	for range 20 {
		x, y := v.X+s.r.IntN(61)-30, v.Y+s.r.IntN(61)-30
		if dj.nivaFor(y) == s.niva && dj.Gangbar(x, y) {
			s.mal = [2]int{x, y}
			return true
		}
	}
	return false
}

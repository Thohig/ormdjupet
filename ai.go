package main

// AI-kamratens personligheter (docs/ai.md): den försiktiga, den giriga och
// den nyfikna ur data/ai.json. Personligheten avgör hur långt AI:n går, när
// den vänder och flyr, hur gärna den går efter guld, letar efter den andra
// och följer spår, och hur den beter sig som en person. Spelledaren väljer
// den på värdsidan, eller slumpen; den och AI:ns klass syns i lobbyn.

import (
	"fmt"
	"slices"
	"strconv"

	"djupet/grund"
)

// AIdata är AI-kamraten ur data/ai.json.
type AIdata struct {
	VantarSek      [2]float64     `json:"vantar_sekunder"`
	TaFackla       float64        `json:"ta_fackla"`
	UtIgen         int            `json:"ut_igen"`
	Personligheter []Personlighet `json:"personligheter"`
}

// Personlighet är ett sätt AI:n kan vara på.
type Personlighet struct {
	ID          string   `json:"id"`
	Namn        string   `json:"namn"`
	Klasser     []string `json:"klasser"`
	LangstBort  int      `json:"langst_bort"`
	Marginal    float64  `json:"marginal"`
	FlyVid      float64  `json:"fly_vid"`
	GuldOmvag   int      `json:"guld_omvag"`
	TyngdOver   float64  `json:"tyngd_over"`
	Ge          float64  `json:"ge"`
	Leta        float64  `json:"leta"`
	Folja       float64  `json:"folja"`
	VantaSek    float64  `json:"vanta_sekunder"`
	PlatsSek    float64  `json:"vanta_plats_sekunder"`
	FoljaMedSek float64  `json:"folja_med_sekunder"`
	Lyssna      float64  `json:"lyssna"`
	TittaRunt   float64  `json:"titta_runt"`
	Omvag       float64  `json:"omvag"`
	// NattHem och SchaktOmvag är hur AI:n gör när natten är sen
	// (natten.go).
	NattHem     float64 `json:"natt_hem"`
	SchaktOmvag float64 `json:"schakt_omvag"`
}

// slumpPersonlighet är valet på värdsidan som låter slumpen välja.
const slumpPersonlighet = "slump"

func (d *AIdata) kontrollera(k *grund.Kontroll, klasser []Klass) {
	const fil = "ai.json"
	if d.VantarSek[0] < 0 || d.VantarSek[1] < d.VantarSek[0] || d.VantarSek[1] > 60 {
		k.Fel(fil, "vantar_sekunder ska vara två tal från lägst till högst, 0–60 (%v)", d.VantarSek)
	}
	if d.TaFackla < 0 || d.TaFackla > 1 {
		k.Fel(fil, "ta_fackla ska vara 0–1 (%g)", d.TaFackla)
	}
	if d.UtIgen < 0 || d.UtIgen > 10 {
		k.Fel(fil, "ut_igen ska vara 0–10 (%d)", d.UtIgen)
	}
	if len(d.Personligheter) == 0 {
		k.Fel(fil, "inga personligheter")
	}
	sett := map[string]bool{}
	for _, p := range d.Personligheter {
		if p.ID == "" || p.ID == slumpPersonlighet || sett[p.ID] || p.Namn == "" {
			k.Fel(fil, "en personlighet saknar id eller namn, eller har samma id som en annan (%q)", p.ID)
		}
		sett[p.ID] = true
		if p.LangstBort < 10 || p.Marginal < 1 || p.Marginal > 5 || p.FlyVid < 0 || p.FlyVid > 1 || p.GuldOmvag < 0 || p.TyngdOver < 0 || p.TyngdOver > 50 {
			k.Fel(fil, "%s: langst_bort minst 10, marginal 1–5, fly_vid 0–1, guld_omvag 0 eller mer och tyngd_over 0–50", p.ID)
		}
		for _, v := range []float64{p.Leta, p.Folja, p.Lyssna, p.TittaRunt, p.Omvag, p.Ge} {
			if v < 0 || v > 1 {
				k.Fel(fil, "%s: leta, folja, lyssna, titta_runt, omvag och ge ska vara 0–1", p.ID)
				break
			}
		}
		if p.VantaSek < 0 || p.VantaSek > 600 || p.FoljaMedSek < 0 || p.FoljaMedSek > 600 || p.PlatsSek < 0 || p.PlatsSek > 600 {
			k.Fel(fil, "%s: vanta_sekunder, folja_med_sekunder och vanta_plats_sekunder ska vara 0–600", p.ID)
		}
		if p.NattHem < 0.3 || p.NattHem > 1 || p.SchaktOmvag < 1 || p.SchaktOmvag > 1000 {
			k.Fel(fil, "%s: natt_hem ska vara 0,3–1 och schakt_omvag 1–1000", p.ID)
		}
		if len(p.Klasser) == 0 {
			k.Fel(fil, "%s saknar klasser", p.ID)
		}
		for _, c := range p.Klasser {
			if !slices.ContainsFunc(klasser, func(k Klass) bool { return k.ID == c }) {
				k.Fel(fil, "%s: klassen %q finns inte", p.ID, c)
			}
		}
	}
}

// personlighet ger personligheten med id:t, eller den första.
func (d *AIdata) personlighet(id string) *Personlighet {
	for i := range d.Personligheter {
		if d.Personligheter[i].ID == id {
			return &d.Personligheter[i]
		}
	}
	return &d.Personligheter[0]
}

// aiVal är personligheten och klassen en AI-plats får med fröet: det
// spelledaren har valt, eller slumpen, och den första klassen i
// personlighetens ordning som den andra inte har valt.
func (l *lobby) aiVal(fro uint64, nr int, valt map[int]string) (string, string) {
	r := grund.Delslump(fro, 8, int64(nr))
	pers := l.personlighet
	if p, ok := l.provPers[nr]; ok {
		pers = p // simuleringen väljer för varje plats
	}
	if pers == "" || pers == slumpPersonlighet || !slices.ContainsFunc(l.data.AI.Personligheter, func(p Personlighet) bool { return p.ID == pers }) {
		pers = l.data.AI.Personligheter[r.IntN(len(l.data.AI.Personligheter))].ID
	}
	p := l.data.AI.personlighet(pers)
	klass := p.Klasser[0]
	for _, c := range p.Klasser {
		upptagen := false
		for n, k := range valt {
			upptagen = upptagen || n != nr && k == c
		}
		if !upptagen {
			klass = c
			break
		}
	}
	return pers, klass
}

// pers är vandrarens personlighet, eller den första för den som inte har
// någon.
func (v *vandrare) pers(d *Data) *Personlighet { return d.AI.personlighet(v.Personlighet) }

// aiNamn ger personlighetens namn för AI-platsen: i lobbyn den den kommer
// att få, sedan den den har.
func (l *lobby) aiNamn(k *grund.Kvall, nr int) string {
	if k.Fas() != grund.FasLobby && l.vand != nil {
		if w := l.vand.V[nr]; w != nil && w.Personlighet != "" {
			return w.pers(l.data).Namn
		}
		return ""
	}
	pers, _ := l.aiVal(k.Fro.Nasta, nr, l.klass)
	return l.data.AI.personlighet(pers).Namn
}

// personlighetvy är en personlighet att välja på värdsidan.
type personlighetvy struct {
	ID   string `json:"id"`
	Namn string `json:"namn"`
}

// aiTeckenOchMote läser tecknen den andra har ristat och följer med den
// andra en stund vid ett möte. Svarar med ett önskemål, eller "".
//
//   - Fara: AI:n undviker trakten runt tecknet när den utforskar.
//   - Vänta: den står kvar en stund (vanta_sekunder).
//   - Pilen: den går åt hållet pilen pekar.
//   - Hem: den vänder när den har gått mer än halva sin väg.
func (w *vandring) aiTeckenOchMote(k *grund.Kvall, nr int, v *vandrare, d *Data) string {
	takt := k.Takt()
	p := v.pers(d)
	if v.AIHem {
		return ""
	}
	w.aiPerson(k, nr, v, d)
	// Den väntar, eller följer med den andra.
	if takt < v.aiVantaTill {
		if v.Hall != "" || v.Mal != nil {
			return "sta"
		}
		return ""
	}
	if takt < v.aiFoljaTill {
		for n, a := range w.vandrare() {
			if n == nr || a.Uppe || a.Dod {
				continue
			}
			// Två AI-vandrare följer inte båda med varandra: då går båda mot
			// den andra och byter ruta om och om igen. Den med lägst plats
			// går först, som vanligt, och den andra följer.
			if q := k.Plats(n); q != nil && q.AIStyr() && a.Personlighet != "" && takt < a.aiFoljaTill && nr < n {
				break
			}
			har := [2]int{v.X, v.Y}
			if avstand(har, [2]int{a.X, a.Y}) <= 2 {
				// Nära nog: den står kvar, och glömmer målet den hade, så att
				// den inte går förbi den andra.
				if v.Mal != nil || v.Hall != "" {
					return "sta"
				}
				return ""
			}
			if takt-v.aiFoljTakt >= d.takter(1) {
				v.aiFoljTakt = takt
				// Till rutan bredvid den andra som ligger närmast, inte till
				// hens ruta.
				mal, bast := [2]int{a.X, a.Y}, 1<<30
				for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					p := [2]int{a.X + h[0], a.Y + h[1]}
					if w.djup.Gangbar(p[0], p[1]) && avstand(har, p) < bast {
						mal, bast = p, avstand(har, p)
					}
				}
				return fmt.Sprintf("m:%d,%d", mal[0], mal[1])
			}
			return ""
		}
	}
	for _, t := range w.Tecken {
		key := t.nyckel()
		if t.Nr == nr || v.aiLast[key] || !v.ser(t.X, t.Y) {
			continue
		}
		if v.aiLast == nil {
			v.aiLast = map[string]bool{}
		}
		v.aiLast[key] = true
		v.AILaste++
		switch t.Typ {
		case "fara":
			v.aiUndvik = append(v.aiUndvik, [2]int{t.X, t.Y})
			v.Mal, v.vag = nil, nil
		case "vanta":
			v.aiVantaTill = takt + d.takter(p.VantaSek)
			return "sta"
		case "hem":
			if 2*avstand([2]int{v.X, v.Y}, v.Ingang) >= p.LangstBort {
				v.AIHem = true
				v.Mal = nil
			}
		case "pil":
			mal := [2]int{v.X, v.Y}
			for i := 1; i <= 10; i++ {
				q := [2]int{t.X + t.DX*i, t.Y + t.DY*i}
				if !gangbar(w.djup.Ruta(q[0], q[1])) {
					break
				}
				mal = q
			}
			if mal != [2]int{v.X, v.Y} {
				return fmt.Sprintf("m:%d,%d", mal[0], mal[1])
			}
		}
	}
	return ""
}

// aiPerson låter AI:n stanna och lyssna en stund när den hör något genom
// väggarna, så gärna som personligheten vill.
func (w *vandring) aiPerson(k *grund.Kvall, nr int, v *vandrare, d *Data) {
	for _, l := range v.ljud {
		if l.Takt <= v.aiHorde {
			continue
		}
		v.aiHorde = l.Takt
		if r := taktslump(k, slumpAILyssna, int64(nr)); r.Float64() < v.pers(d).Lyssna {
			v.aiVantaTill = max(v.aiVantaTill, k.Takt()+k.Takter(sekunder(1.5+1.5*r.Float64())))
		}
	}
}

// aiBacka låter en AI som slår på avstånd backa från en varelse som står
// bredvid och jagar den: ett steg till den ruta bredvid som ligger längst
// från varelsen.
func (w *vandring) aiBacka(nr int, v *vandrare, d *Data) string {
	if d.varde(v, "avstand", 1) <= 1 {
		return ""
	}
	for _, e := range w.Varelser {
		if e.Liv <= 0 || e.Jagar != nr || avstand([2]int{v.X, v.Y}, [2]int{e.X, e.Y}) > 1 {
			continue
		}
		bast, bastAvst := [2]int{}, 1
		for _, h := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := [2]int{v.X + h[0], v.Y + h[1]}
			if !w.djup.Gangbar(q[0], q[1]) || w.varelseVid(q[0], q[1]) != nil || w.upptagen(nr, q[0], q[1]) {
				continue
			}
			if a := avstand(q, [2]int{e.X, e.Y}); a > bastAvst {
				bast, bastAvst = q, a
			}
		}
		if bastAvst > 1 {
			v.AIBackade++
			return fmt.Sprintf("m:%d,%d", bast[0], bast[1])
		}
		return ""
	}
	return ""
}

// undviker är sant när rutan ligger nära ett Fara-tecken AI:n har läst.
func (v *vandrare) undviker(p [2]int) bool {
	for _, u := range v.aiUndvik {
		if avstand(p, u) <= 8 {
			return true
		}
	}
	return false
}

// aiTaForemal tar ett föremål ur en hög eller kista bredvid, om det inte
// gör AI:n tyngre än gränsen och personlighetens tyngd_over. Den som flyr
// tar ingenting.
func (w *vandring) aiTaForemal(v *vandrare, d *Data) string {
	if v.AIFlydde {
		return ""
	}
	// Det som är bättre än det den har på sig tar den på, utom det som
	// släcker facklan (dockan.go).
	for _, f := range v.Ryggsack {
		t := d.foremalstyp(f.Typ)
		if t == nil || t.blockerar() || t.Forbannad || t.Dryck != nil || t.Laga {
			continue
		}
		if aiVinst(t, v, d) > 0 {
			return "pa:" + strconv.Itoa(f.ID)
		}
	}
	tal := v.tyngd(d)
	for _, h := range w.hogarBredvid(v) {
		for _, f := range h.Foremal {
			t := d.foremalstyp(f.Typ)
			if t != nil && tal+t.Tyngd <= d.Foremal.TyngdGrans+v.pers(d).TyngdOver {
				return "k:" + strconv.Itoa(f.ID)
			}
		}
	}
	return ""
}

// aiVinst är hur mycket bättre vandraren blir av att ta på föremålet,
// mot det hen har på sig på samma plats.
func aiVinst(t *Foremalstyp, v *vandrare, d *Data) float64 {
	vinst := aiPoang(t, v, d)
	for _, g := range v.Pa {
		if gt := d.foremalstyp(g.Typ); gt != nil && overlappar(platserFor(t.Plats), platserFor(gt.Plats)) {
			vinst -= aiPoang(gt, v, d)
		}
	}
	return vinst
}

// aiVikter är hur mycket AI:n bryr sig om varje värde; för en faktor
// räknas hur långt den är från 1.
var aiVikter = map[string]float64{
	"kraft": 2, "forsvar": 2, "liv": 3, "radie": 1, "sikt": 1, "syn_mot": -1, "kistguld": 2,
	"brinntid": 2, "vila": -2, "fast": -1, "ljud": -0.5, "vatten": -1, "morker": 0.5, "klattra": 0.5,
}

// aiPoang är hur bra föremålet är för AI-vandraren och dess klass.
func aiPoang(t *Foremalstyp, v *vandrare, d *Data) float64 {
	p := 0.0
	alla := []map[string]float64{t.Varden, t.Straff[v.Klass]}
	if t.Vander != nil {
		// Det som kan vända räknas till hälften.
		halva := map[string]float64{}
		for namn, x := range t.Vander.Varden {
			if faktorVarden[namn] {
				halva[namn] = 1 + (x-1)/2
			} else {
				halva[namn] = x / 2
			}
		}
		alla = append(alla, halva)
	}
	for _, varden := range alla {
		for namn, x := range varden {
			if faktorVarden[namn] {
				x--
			}
			vikt := aiVikter[namn]
			if namn == "avstand" && d.klass(v.Klass).varde("avstand", 0) > 0 {
				vikt = 1
			}
			p += vikt * x
		}
	}
	return p
}

// aiPlats låter AI:n, innan den har mött den andra, gå till en plats den
// har sett och vänta där en stund (vanta_plats_sekunder), en gång vid
// varje, som en människa som tänker att den andra kanske kommer förbi
// (docs/miljoerna-c.md).
func (w *vandring) aiPlats(k *grund.Kvall, v *vandrare, d *Data) string {
	sek := v.pers(d).PlatsSek
	if sek <= 0 || v.AIHem || w.Motet > 0 {
		return ""
	}
	dj := w.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	har := [2]int{v.X, v.Y}
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			p := dj.Chunk(bx, by).Plats
			nyckel := chunkNyckel(bx, by)
			if p == nil || v.aiPlatser[nyckel] || !slices.Contains(v.Platser, nyckel) {
				continue
			}
			// Rutan man kan stå på närmast platsens mitt.
			mitt := [2]int{bx*n + p.X + p.W/2, by*n + p.Y + p.H/2}
			mal, bast := [2]int{}, 1<<30
			for y := by*n + p.Y; y < by*n+p.Y+p.H; y++ {
				for x := bx*n + p.X; x < bx*n+p.X+p.W; x++ {
					if a := avstand([2]int{x, y}, mitt); a < bast && dj.Gangbar(x, y) {
						mal, bast = [2]int{x, y}, a
					}
				}
			}
			if bast == 1<<30 {
				continue
			}
			if avstand(har, mal) <= 1 {
				if v.aiPlatser == nil {
					v.aiPlatser = map[string]bool{}
				}
				v.aiPlatser[nyckel] = true
				v.aiVantaTill = k.Takt() + d.takter(sek)
				v.Mal, v.vag = nil, nil
				return "sta"
			}
			if v.Mal == nil || *v.Mal != mal {
				return fmt.Sprintf("m:%d,%d", mal[0], mal[1])
			}
			return ""
		}
	}
	return ""
}

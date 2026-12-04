package main

// Varelserna (docs/varelserna.md): generatorn lägger ut dem per chunk, fler
// och farligare längre från ingångarna. En chunks varelser vaknar första
// gången en vandrare kommer inom två chunks, och sedan finns de i
// vandringen och sparas i bilden. En varelse som ser en vandrare jagar
// henom; annars vandrar den ibland runt där den vaknade. Varelser längre
// än två chunks från alla vandrare står stilla.

import (
	"math/rand/v2"
	"slices"
	"strings"

	"djupet/grund"
)

// Varelsetyp är en sorts varelse ur data/varelser.json.
type Varelsetyp struct {
	ID       string     `json:"id"`
	Namn     string     `json:"namn"`
	Kort     string     `json:"kort"`
	Bild     string     `json:"bild,omitempty"` // spelkortets motiv, annars id:t
	Liv      int        `json:"liv"`
	Skada    int        `json:"skada"`
	Kraft    int        `json:"kraft"`
	Forsvar  int        `json:"forsvar"`
	Guld     int        `json:"guld"`
	Tappar   float64    `json:"tappar,omitempty"` // chansen att den tappar ett föremål (foremal.go)
	StegSek  float64    `json:"steg_sekunder"`
	SlagSek  float64    `json:"slag_sekunder"`
	Syn      int        `json:"syn"`
	Jagar    float64    `json:"jagar"`
	Vandrar  float64    `json:"vandrar"`
	Vikter   []Avstvikt `json:"vikter"`
	DykerUpp []string   `json:"dyker_upp"`
	// Vaken är raderna när man ser det som sov i hjärtat efter att det
	// har vaknat, i stället för dyker_upp (docs/hjartstenen.md).
	Vaken []string `json:"vaken,omitempty"`
	Dor   []string `json:"dor"`
	// Late är ljudet den gör när den rör sig, som vandraren hör genom
	// väggarna, och Hors raderna när hen hör den (lever.go).
	Late string   `json:"late"`
	Hors []string `json:"hors"`
	// Sysslor är hur ofta varelsen har var och en av sysslorna när den
	// vaknar (docs/djupet-lever.md, A2).
	Sysslor map[string]float64 `json:"sysslor,omitempty"`
	// Hjartat är sant för det som sover i hjärtat (A5): det läggs bara
	// vid hjärtat, sover tills djupet vaknar och följer sedan efter
	// vandraren uppåt. HorsRutor är hur långt den hörs, i stället för hors.
	// VaknarSek är hur länge det reser sig när djupet vaknar, innan det rör
	// sig, och SoverAvstand hur många rutor från kistan det sover minst
	// (docs/hjartstenen.md, steg 1).
	Hjartat      bool    `json:"hjartat,omitempty"`
	HorsRutor    int     `json:"hors_rutor,omitempty"`
	VaknarSek    float64 `json:"vaknar_sekunder,omitempty"`
	SoverAvstand int     `json:"sover_avstand,omitempty"`
	// Fruktar är det varelsen inte går över eller flyr från (bruket.go):
	// salt, spegel och vigt (vatten).
	Fruktar []string `json:"fruktar,omitempty"`
	// Fiender är varelserna den slåss med när de ser varandra
	// (slagsmal.go).
	Fiender []string `json:"fiender,omitempty"`
	// BaraTeman är sant för en varelse som bara finns i de teman som
	// nämner den under varelser, som iglen i det levande.
	BaraTeman bool `json:"bara_teman,omitempty"`
	// Fackla är hur många sekunder av facklan ett slag tar i stället för
	// liv, när facklan brinner (iglen).
	Fackla float64 `json:"fackla,omitempty"`
}

// Syssla är det en varelse gör medan den inte jagar (lever.go): Hor är
// en faktor på hur långt den hör, Syn hur mycket längre den ser (en
// varelse med syn under 1 ser inget), Hors en faktor på hur långt den
// hörs, och Rad raden när vandraren ser den, med {kort}.
type Syssla struct {
	Hor  float64 `json:"hor"`
	Syn  int     `json:"syn"`
	Hors float64 `json:"hors"`
	Rad  string  `json:"rad,omitempty"`
}

// sysslorna är sysslorna koden kan.
var sysslorna = []string{"sover", "ater", "vaktar", "slacker", "vandrar"}

// Avstvikt är hur ofta något lottas från Fran chunks från ingången.
type Avstvikt struct {
	Fran int     `json:"fran"`
	Vikt float64 `json:"vikt"`
}

// Varelsedata är varelserna ur data/varelser.json.
type Varelsedata struct {
	PerChunk struct {
		Bas          float64 `json:"bas"`
		PerChunkBort float64 `json:"per_chunk_bort"`
		Hogst        int     `json:"hogst"`
	} `json:"per_chunk"`
	// Koppel är hur långt från där den vaknade en varelse jagar, i rutor.
	Koppel int `json:"koppel"`
	// Hor är hur många rutor bort en varelse hör ett steg genom väggarna,
	// gånger vandrarens ljud (docs/botten.md, steg 1).
	Hor float64 `json:"hor"`
	// Hörseln åt andra hållet (lever.go): hur många rutor bort vandraren
	// hör en varelse, och hur långt när hen har stått still i
	// stilla_sekunder; hur ofta en varelse hörs, och hur ofta det blir en
	// rad i journalen.
	Hors       float64 `json:"hors"`
	HorsStilla float64 `json:"hors_stilla"`
	StillaSek  float64 `json:"stilla_sekunder"`
	LateSek    float64 `json:"late_sekunder"`
	HorsRadSek float64 `json:"hors_rad_sekunder"`
	// Sysslorna (A2), hur långt från där den vaknade en varelse som
	// släcker letar efter ljus, och hur länge det som sover i hjärtat
	// dröjer innan det kommer efter till en annan nivå (A5).
	Sysslor      map[string]Syssla `json:"sysslor"`
	SlackerRadie int               `json:"slacker_radie"`
	FoljerSek    float64           `json:"foljer_sekunder"`
	// FoljerNara är hur många rutor bort det som sover är när journalen
	// säger att det är nära, när det kommer upp efter vandraren
	// (docs/hjartstenen.md, steg 2).
	FoljerNara int `json:"foljer_nara"`
	// Slagsmal är hur nära två fiender ser varandra och hur långt
	// slagsmålet hörs, i rutor (slagsmal.go).
	Slagsmal struct {
		Syn  int `json:"syn"`
		Hors int `json:"hors"`
	} `json:"slagsmal"`
	Typer []Varelsetyp `json:"typer"`
}

func (d *Varelsedata) kontrollera(k *grund.Kontroll) {
	const fil = "varelser.json"
	if p := d.PerChunk; p.Bas < 0 || p.PerChunkBort < 0 || p.Hogst < 0 || p.Hogst > 20 {
		k.Fel(fil, "per_chunk: bas och per_chunk_bort ska vara 0 eller mer, hogst 0–20")
	}
	if d.Koppel < 1 || d.Koppel > 100 {
		k.Fel(fil, "koppel ska vara 1–100 (%d)", d.Koppel)
	}
	if d.Hor < 0 || d.Hor > 20 {
		k.Fel(fil, "hor ska vara 0–20 (%g)", d.Hor)
	}
	if d.Hors < 1 || d.Hors > 40 || d.HorsStilla < d.Hors || d.HorsStilla > 60 || d.StillaSek < 0 || d.StillaSek > 30 ||
		d.LateSek < 0.5 || d.LateSek > 60 || d.HorsRadSek < 0 || d.HorsRadSek > 600 {
		k.Fel(fil, "hors ska vara 1–40, hors_stilla minst hors och högst 60, stilla_sekunder 0–30, late_sekunder 0,5–60 och hors_rad_sekunder 0–600")
	}
	if d.SlackerRadie < 1 || d.SlackerRadie > 20 || d.FoljerSek < 1 || d.FoljerSek > 300 || d.FoljerNara < 1 || d.FoljerNara > 100 {
		k.Fel(fil, "slacker_radie ska vara 1–20, foljer_sekunder 1–300 och foljer_nara 1–100")
	}
	for id, s := range d.Sysslor {
		if !slices.Contains(sysslorna, id) {
			k.Fel(fil, "okänd syssla %q, ska vara en av %v", id, sysslorna)
		}
		if s.Hor < 0 || s.Hor > 3 || s.Hors < 0 || s.Hors > 3 || s.Syn < -30 || s.Syn > 10 {
			k.Fel(fil, "sysslan %s: hor och hors ska vara 0–3 och syn -30–10", id)
		}
	}
	if len(d.Typer) == 0 {
		k.Fel(fil, "inga typer")
	}
	if d.Slagsmal.Syn < 1 || d.Slagsmal.Syn > 20 || d.Slagsmal.Hors < 1 || d.Slagsmal.Hors > 60 {
		k.Fel(fil, "slagsmal: syn ska vara 1–20 och hors 1–60")
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] {
			k.Fel(fil, "en typ saknar id eller har samma som en annan (%q)", t.ID)
		}
		sett[t.ID] = true
		if t.Liv < 1 || t.Skada < 0 || t.Kraft < 0 || t.Forsvar < 0 || t.Guld < 0 {
			k.Fel(fil, "%s: liv ska vara minst 1 och skada, kraft, forsvar och guld 0 eller mer", t.ID)
		}
		if t.StegSek < 0.1 || t.SlagSek < 0.2 || t.Syn < 1 || t.Syn > 30 {
			k.Fel(fil, "%s: steg_sekunder minst 0,1, slag_sekunder minst 0,2 och syn 1–30", t.ID)
		}
		if t.Jagar < 0 || t.Jagar > 1 || t.Vandrar < 0 || t.Vandrar > 1 {
			k.Fel(fil, "%s: jagar och vandrar ska vara 0–1", t.ID)
		}
		if len(t.Vikter) == 0 || len(t.DykerUpp) == 0 || len(t.Dor) == 0 {
			k.Fel(fil, "%s saknar vikter, dyker_upp eller dor", t.ID)
		}
		if t.Late == "" || len(t.Hors) == 0 {
			k.Fel(fil, "%s: late ska vara ett ljud i ljuden.json, och hors behöver minst en rad", t.ID)
		}
		for id, v := range t.Sysslor {
			if _, ok := d.Sysslor[id]; !ok || v < 0 {
				k.Fel(fil, "%s: sysslan %q finns inte under sysslor, eller har en vikt under 0", t.ID, id)
			}
		}
		for _, f := range t.Fiender {
			if !slices.ContainsFunc(d.Typer, func(u Varelsetyp) bool { return u.ID == f && !u.Hjartat }) || f == t.ID || t.Hjartat {
				k.Fel(fil, "%s: fienden %q finns inte, är den själv eller det som sover", t.ID, f)
			}
		}
		if t.Fackla < 0 || t.Fackla > 600 {
			k.Fel(fil, "%s: fackla ska vara 0–600 sekunder", t.ID)
		}
		if t.HorsRutor < 0 || t.HorsRutor > 100 {
			k.Fel(fil, "%s: hors_rutor ska vara 0–100", t.ID)
		}
		if t.VaknarSek < 0 || t.VaknarSek > 60 || t.SoverAvstand < 0 || t.SoverAvstand > 6 {
			k.Fel(fil, "%s: vaknar_sekunder ska vara 0–60 och sover_avstand 0–6", t.ID)
		}
		for i, v := range t.Vikter {
			if v.Vikt < 0 || i > 0 && v.Fran <= t.Vikter[i-1].Fran {
				k.Fel(fil, "%s: vikterna ska ha fran i ordning och vikt 0 eller mer", t.ID)
			}
		}
	}
}

// typ ger varelsetypen med id, eller nil.
func (d *Data) varelsetyp(id string) *Varelsetyp {
	for i := range d.Varelser.Typer {
		if d.Varelser.Typer[i].ID == id {
			return &d.Varelser.Typer[i]
		}
	}
	return nil
}

// ChunkVarelse är en varelse som generatorn har lagt i en chunk.
type ChunkVarelse struct {
	Typ  string
	X, Y int // i chunken
}

// lottaVarelser lägger ut varelserna i en chunk, inte i ingångschunkarna.
// faktor är temats faktor på varelsetypernas vikter (teman.go).
func (dj *Djup) lottaVarelser(b *bygget, cx, cy int, faktor map[string]float64) []ChunkVarelse {
	d := dj.varelser
	a := dj.Avstand(cx, cy)
	if d == nil || a == 0 || dj.arIngang(cx, cy) {
		return nil
	}
	p := d.PerChunk
	snitt := p.Bas + p.PerChunkBort*float64(a)
	antal := min(p.Hogst, int(snitt))
	if b.r.Float64() < snitt-float64(int(snitt)) {
		antal = min(p.Hogst, antal+1)
	}
	var ut []ChunkVarelse
	for range antal {
		typ := lottaTyp(d.Typer, a, b.r, faktor)
		if typ == "" {
			break
		}
		for range 20 {
			x, y := 1+b.r.IntN(b.n-2), 1+b.r.IntN(b.n-2)
			if b.at(x, y) == rutaGolv && !b.skyddad(x, y) {
				ut = append(ut, ChunkVarelse{typ, x, y})
				break
			}
		}
	}
	return ut
}

// lottaTyp lottar en typ med vikterna för avståndet a, gånger faktorn för
// typen när den finns.
func lottaTyp(typer []Varelsetyp, a int, r *rand.Rand, faktor map[string]float64) string {
	vikt := func(t Varelsetyp) float64 {
		v := 0.0
		for _, w := range t.Vikter {
			if a >= w.Fran {
				v = w.Vikt
			}
		}
		if f, ok := faktor[t.ID]; ok {
			v *= f
		} else if t.BaraTeman {
			v = 0
		}
		return v
	}
	summa := 0.0
	for _, t := range typer {
		summa += vikt(t)
	}
	if summa <= 0 {
		return ""
	}
	x := r.Float64() * summa
	for _, t := range typer {
		x -= vikt(t)
		if x < 0 {
			return t.ID
		}
	}
	// Avrundningen kan lämna lite över: den sista som kan lottas.
	for i := len(typer) - 1; i >= 0; i-- {
		if vikt(typer[i]) > 0 {
			return typer[i].ID
		}
	}
	return ""
}

// varelse är en varelse som har vaknat.
type varelse struct {
	ID    int    `json:"id"`
	Typ   string `json:"typ"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	FranX int    `json:"franX"`
	FranY int    `json:"franY"`
	Steg  int    `json:"steg"`
	Slag  int    `json:"slag"` // takten då den senast slog
	Liv   int    `json:"liv"`
	Hem   [2]int `json:"hem"` // där den vaknade
	// Traffad är takten då den senast träffades, och Dog då den dog.
	Traffad int `json:"traffad,omitempty"`
	Dog     int `json:"dog,omitempty"`
	// Jagar är vandraren den jagar, -1 när den inte jagar, och Mal rutan
	// den är på väg till.
	Jagar int     `json:"jagar"`
	Mal   *[2]int `json:"mal,omitempty"`
	// Sedd är de vandrare som har sett den, så att loggen bara säger till
	// första gången.
	Sedd map[int]bool `json:"sedd,omitempty"`
	// Syssla är det den gör medan den inte jagar, "" när den är vaken och
	// bara vandrar; Lat takten då vandraren senast hörde den; Slackte sant
	// när den har släckt en fackla (lever.go).
	Syssla  string `json:"syssla,omitempty"`
	Lat     int    `json:"lat,omitempty"`
	Slackte bool   `json:"slackte,omitempty"`
	// Foljer är takten då det som sover i hjärtat kommer upp efter
	// vandraren, och FoljerTill rutan där hen kom till den nya nivån (A5).
	Foljer     int     `json:"foljer,omitempty"`
	FoljerTill *[2]int `json:"foljerTill,omitempty"`
	// Reser är takten då det som sover i hjärtat har rest sig, medan det
	// reser sig (docs/hjartstenen.md, steg 1).
	Reser int `json:"reser,omitempty"`
	// Fast är takten en fälla håller den till, och Radd takten den flyr
	// från spegeln till (bruket.go).
	Fast int `json:"fast,omitempty"`
	Radd int `json:"radd,omitempty"`
	// Slass är id:t på fienden den slåss med, annars 0 (slagsmal.go).
	Slass int `json:"slass,omitempty"`
}

// vakna väcker varelserna i chunkarna nära vandrarna som inte har vaknat.
func (w *vandring) vakna(d *Data, takt int) {
	dj := w.djup
	if w.Vakna == nil {
		w.Vakna = map[string]bool{}
	}
	for _, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		cx, cy := golvdiv(v.X, dj.n), golvdiv(v.Y, dj.n)
		for y := cy - chunkRadie; y <= cy+chunkRadie; y++ {
			for x := cx - chunkRadie; x <= cx+chunkRadie; x++ {
				k := chunkNyckel(x, y)
				if w.Vakna[k] {
					continue
				}
				w.Vakna[k] = true
				for _, cv := range dj.Chunk(x, y).Varelser {
					t := d.varelsetyp(cv.Typ)
					if t == nil {
						continue
					}
					w.lagVarelse(d, t, [2]int{x*dj.n + cv.X, y*dj.n + cv.Y})
				}
				// Det som sover i hjärtat, och varelserna som vaknar sent på
				// natten (lever.go).
				w.vaknaHjartat(d, x, y)
				w.vaknaSent(d, x, y, takt)
				// Djuren och främlingarna i chunken (djuren.go).
				w.vaknaDjur(d, x, y)
			}
		}
	}
}

// varelseVid ger den levande varelsen på rutan, eller nil.
func (w *vandring) varelseVid(x, y int) *varelse {
	for _, e := range w.Varelser {
		if e.Liv > 0 && e.X == x && e.Y == y {
			return e
		}
	}
	return nil
}

// nara är sant när någon vandrare som är nere är inom två chunks.
func (w *vandring) nara(e *varelse) bool {
	n := w.djup.n
	for _, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		if max(abs(golvdiv(v.X, n)-golvdiv(e.X, n)), abs(golvdiv(v.Y, n)-golvdiv(e.Y, n))) <= chunkRadie {
			return true
		}
	}
	return false
}

// fritt är sant när inget skymmer linjen mellan a och b.
func (dj *Djup) fritt(a, b [2]int) bool {
	x0, y0, x1, y1 := a[0], a[1], b[0], b[1]
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	fel := dx + dy
	for {
		if [2]int{x0, y0} != a && [2]int{x0, y0} != b && skymmer(dj.Ruta(x0, y0)) {
			return false
		}
		if x0 == x1 && y0 == y1 {
			return true
		}
		e2 := 2 * fel
		if e2 >= dy {
			fel += dy
			x0 += sx
		}
		if e2 <= dx {
			fel += dx
			y0 += sy
		}
	}
}

// serVandrare ger den närmaste vandraren varelsen ser, eller -1. En
// vandrare utan tänd fackla syns bara på nära håll, utom i ett sken, och
// den som smyger (klassens syn_mot) på kortare håll.
func (w *vandring) serVandrare(e *varelse, t *Varelsetyp, d *Data) int {
	bast, bastAvst := -1, 1<<30
	for nr, v := range w.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		// Den som sover ser inget, och den som äter sämre (lever.go).
		plus := d.Varelser.Sysslor[e.Syssla].Syn
		if t.Syn+plus < 1 || e.Syssla == "sover" {
			return -1
		}
		syn := max(1, t.Syn+plus+int(d.varde(v, "syn_mot", 0)))
		if v.Fackla <= 0 && !w.djup.iSken(v.X, v.Y) {
			syn = min(syn, 2)
		}
		a := avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y})
		if a <= syn && a < bastAvst && w.djup.fritt([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) {
			bast, bastAvst = nr, a
		}
	}
	return bast
}

// ljud är hur mycket vandraren hörs: 1, gånger det hen har på sig och
// det hen har druckit.
func (d *Data) ljud(v *vandrare) float64 { return d.varde(v, "ljud", 1) }

// horVandrare ger rutan där varelsen hör en vandrare ta ett steg i takten,
// inom hor rutor gånger vandrarens ljud, genom väggarna.
func (w *vandring) horVandrare(e *varelse, takt int, d *Data) ([2]int, bool) {
	for _, v := range w.vandrare() {
		if v.Uppe || v.Dod || v.Steg != takt {
			continue
		}
		p := [2]int{v.X, v.Y}
		hor := d.Varelser.Hor
		if s, ok := d.Varelser.Sysslor[e.Syssla]; ok {
			hor *= s.Hor
		}
		if float64(avstand([2]int{e.X, e.Y}, p)) <= hor*d.ljud(v) {
			return p, true
		}
	}
	return [2]int{}, false
}

// varelsernasTakt låter varelserna nära vandrarna se, jaga och vandra.
func (w *vandring) varelsernasTakt(k *grund.Kvall, d *Data) {
	takt := k.Takt()
	for _, e := range w.Varelser {
		if e.Liv <= 0 {
			continue
		}
		t := d.varelsetyp(e.Typ)
		if t == nil {
			continue
		}
		// Det som sover i hjärtat följer efter, var det än är (lever.go).
		if t.Hjartat && w.foljHjartat(e, t, takt, d) {
			continue
		}
		if !w.nara(e) || takt < e.Fast {
			continue
		}
		// Den som är rädd för spegeln går hem och ser ingen (bruket.go).
		if takt < e.Radd {
			e.Jagar, e.Mal = -1, &[2]int{e.Hem[0], e.Hem[1]}
			w.stegaVarelse(e, t, takt, d)
			continue
		}
		// Långt hemifrån ger den upp jakten och går tillbaka.
		if e.Jagar >= 0 && avstand([2]int{e.X, e.Y}, e.Hem) > d.Varelser.Koppel {
			e.Jagar, e.Mal = -1, &[2]int{e.Hem[0], e.Hem[1]}
		}
		// Varelsens egen slump för takten (vandring.go).
		r := taktslump(k, slumpVarelse, int64(e.ID))
		// Ser den någon, jagar den kanske; den som redan jagar fortsätter.
		if nr := w.serVandrare(e, t, d); nr >= 0 && avstand([2]int{e.X, e.Y}, e.Hem) <= d.Varelser.Koppel {
			// Den som slåss och ser vandraren lämnar slagsmålet och jagar
			// henom (slagsmal.go).
			if e.Jagar == nr || e.Jagar < 0 && (e.Slass > 0 || r.Float64() < t.Jagar/float64(d.Takt.TakterISekunden)) {
				if e.Jagar < 0 {
					// Den skriker när den börjar jaga (docs/ljudet.md).
					v := w.V[nr]
					v.later("skrik", e.X-v.X, e.Y-v.Y)
				}
				e.Jagar = nr
				e.Syssla = "" // den som jagar har lämnat det den gjorde
				e.Slass = 0
			}
			if e.Jagar == nr {
				v := w.V[nr]
				e.Mal = &[2]int{v.X, v.Y}
			}
		} else if e.Jagar >= 0 && e.Mal == nil {
			e.Jagar = -1 // tappade bort den och kom fram dit den sågs sist
		}
		// Den som inte jagar hör stegen genom väggarna och går dit.
		// Det som sover i hjärtat vaknar bara när djupet vaknar.
		if e.Jagar < 0 && e.Slass == 0 && !(t.Hjartat && e.Syssla == "sover") {
			if p, ok := w.horVandrare(e, takt, d); ok && avstand(p, e.Hem) <= d.Varelser.Koppel {
				e.Mal = &p
				// Den som sover eller äter vaknar av stegen; den som vaktar
				// går dit och sedan tillbaka.
				if e.Syssla == "sover" || e.Syssla == "ater" {
					e.Syssla = ""
				}
			}
		}
		// Den som sover, äter eller vaktar vandrar inte, och den som
		// vaktar går tillbaka till sin plats.
		if e.Jagar < 0 && e.Mal == nil && e.Syssla == "vaktar" && [2]int{e.X, e.Y} != e.Hem {
			e.Mal = &[2]int{e.Hem[0], e.Hem[1]}
		}
		stilla := e.Syssla == "sover" || e.Syssla == "ater" || e.Syssla == "vaktar"
		// Annars vandrar den ibland runt där den vaknade.
		// Efter dånet är de oroliga och vandrar oftare (natten.go).
		oro := 1.0
		if w.danat() {
			oro = d.Natten.DanetOro
		}
		if !stilla && e.Jagar < 0 && e.Mal == nil && r.Float64() < oro*t.Vandrar/float64(5*d.Takt.TakterISekunden) {
			for range 10 {
				x, y := e.Hem[0]-4+r.IntN(9), e.Hem[1]-4+r.IntN(9)
				if w.djup.Gangbar(x, y) {
					e.Mal = &[2]int{x, y}
					break
				}
			}
		}
		w.slassMal(e)
		w.stegaVarelse(e, t, takt, d)
	}
}

// stegaVarelse tar ett steg mot målet, om det är dags och rutan är fri.
// Bredvid den den jagar stannar den.
func (w *vandring) stegaVarelse(e *varelse, t *Varelsetyp, takt int, d *Data) {
	if e.Mal == nil || takt-e.Steg < w.varelsensSteg(e, t, d) {
		return
	}
	har := [2]int{e.X, e.Y}
	if (e.Jagar >= 0 || e.Slass > 0) && avstand(har, *e.Mal) <= 1 {
		return
	}
	if har == *e.Mal {
		e.Mal = nil
		return
	}
	vag, ok := w.djup.vagen(har, *e.Mal)
	if !ok || len(vag) == 0 {
		e.Mal = nil
		return
	}
	x, y := vag[0][0], vag[0][1]
	if w.upptagen(-1, x, y) || w.varelseVid(x, y) != nil {
		return
	}
	// Elden och saltet stoppar den (bruket.go).
	if w.sparrad(t, [2]int{x, y}, takt) {
		if e.Jagar < 0 {
			e.Mal = nil
		}
		return
	}
	e.FranX, e.FranY = e.X, e.Y
	e.X, e.Y = x, y
	e.Steg = takt
	if [2]int{x, y} == *e.Mal && e.Jagar < 0 {
		e.Mal = nil
	}
}

// varelsevy är en varelse som sidan ritar.
type varelsevy struct {
	ID    int    `json:"id"`
	Typ   string `json:"typ"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	FranX int    `json:"franX"`
	FranY int    `json:"franY"`
	Steg  int    `json:"steg"`
	Tps   int    `json:"tps"` // takter per steg
	Liv   int    `json:"liv"`
	Max   int    `json:"max"`
	Slag  int    `json:"slag"`
	Traff int    `json:"traffad"`
	Dog   int    `json:"dog,omitempty"` // takten då den dog
	// Syssla är det den gör medan den inte jagar (lever.go), som figuren
	// visar.
	Syssla string `json:"syssla,omitempty"`
	// Jagar är sant när den jagar, för musiken (docs/ljudet.md).
	Jagar bool `json:"jagar,omitempty"`
	// Slass är fienden den slåss med (slagsmal.go), som den vänder sig mot.
	Slass int `json:"slass,omitempty"`
}

// syndaVarelser ger varelserna vandraren ser.
func (l *lobby) syndaVarelser(jag *vandrare, takt int) []varelsevy {
	var ut []varelsevy
	for _, e := range l.vand.Varelser {
		// En död varelse ligger kvar där den föll (docs/sparen.md).
		if !jag.ser(e.X, e.Y) {
			continue
		}
		if t := l.data.varelsetyp(e.Typ); t != nil {
			ut = append(ut, varelsevy{e.ID, e.Typ, e.X, e.Y, e.FranX, e.FranY, e.Steg, l.vand.varelsensSteg(e, t, l.data), e.Liv, t.Liv, e.Slag, e.Traffad, e.Dog, e.Syssla, e.Jagar >= 0 && e.Liv > 0, e.Slass})
		}
	}
	return ut
}

// loggaSedda säger till var och en, i loggen, första gången den ser en
// varelse.
func (l *lobby) loggaSedda() {
	for nr, v := range l.vand.vandrare() {
		if v.Uppe || v.Dod {
			continue
		}
		for _, e := range l.vand.Varelser {
			if e.Liv <= 0 || e.Sedd[nr] || !v.ser(e.X, e.Y) {
				continue
			}
			if e.Sedd == nil {
				e.Sedd = map[int]bool{}
			}
			e.Sedd[nr] = true
			// Den som sover, äter eller vaktar syns med det den gör
			// (lever.go); det som sover i hjärtat har sina egna rader.
			slag := "dyker_upp"
			if t := l.data.varelsetyp(e.Typ); t != nil && !t.Hjartat && l.data.Varelser.Sysslor[e.Syssla].Rad != "" {
				slag = "syssla:" + e.Syssla
			} else if t != nil && t.Hjartat && e.Syssla != "sover" && len(t.Vaken) > 0 {
				slag = "vaken"
			}
			l.loggaTill(nr, loggrad{Varelse: e.Typ, Text: slag, Nr: e.ID})
			l.kortVarelse(v, e, "varelsen", false, l.data.varelseText(e.Typ, slag, e.ID))
		}
	}
}

// varelseText ger en rad om en varelse ur data/varelser.json.
func (d *Data) varelseText(typ, slag string, nr int) string {
	t := d.varelsetyp(typ)
	if t == nil {
		return ""
	}
	if s, ok := strings.CutPrefix(slag, "syssla:"); ok {
		return storForsta(fyll(d.Varelser.Sysslor[s].Rad, "kort", t.Kort))
	}
	rader := t.DykerUpp
	switch slag {
	case "dor":
		rader = t.Dor
	case "hors":
		rader = t.Hors
	case "vaken":
		rader = t.Vaken
	}
	if len(rader) == 0 {
		return ""
	}
	return rader[nr%len(rader)]
}

// varelsensSteg är hur många takter varelsens senaste steg tar: dubbelt
// så många när den står i grunt vatten (terrang.go).
func (w *vandring) varelsensSteg(e *varelse, t *Varelsetyp, d *Data) int {
	s := d.takter(t.StegSek)
	if w.djup.IVatten(e.X, e.Y) {
		s *= 2
	}
	// Efter dånet går de fortare (natten.go).
	if w.danat() {
		s = max(1, int(float64(s)/d.Natten.DanetFart+0.5))
	}
	return s
}

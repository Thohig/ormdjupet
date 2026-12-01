package main

// Fällorna (docs/varelserna.md): generatorn lägger ut dem per chunk, fler
// längre bort. En fälla syns när den ligger inom den egna facklans radie;
// en gömd först när man står bredvid den, och för Tjuven på längre håll.
// Den som kliver på en fälla utlöser den, en gång: den tar liv, håller en
// kvar, gör en långsam, släcker facklan eller väcker varelserna runt
// omkring. En utlöst fälla syns för båda, och vägsökningen går runt de
// fällor man känner till.

import "djupet/grund"

// Fallatyp är en sorts fälla ur data/fallor.json.
type Fallatyp struct {
	ID       string     `json:"id"`
	Namn     string     `json:"namn"`
	Kort     string     `json:"kort"`
	Skada    int        `json:"skada"`
	FastSek  float64    `json:"fast_sekunder"`
	LangsSek float64    `json:"langsam_sekunder"`
	Slack    bool       `json:"slack"`
	Larm     bool       `json:"larm"`
	Gomd     float64    `json:"gomd"`
	Bild     string     `json:"bild,omitempty"` // spelkortets motiv, annars id:t
	Vikter   []Avstvikt `json:"vikter"`
	Texter   []string   `json:"texter"`
}

// Falldata är fällorna ur data/fallor.json.
type Falldata struct {
	PerChunk struct {
		Bas          float64 `json:"bas"`
		PerChunkBort float64 `json:"per_chunk_bort"`
		Hogst        int     `json:"hogst"`
	} `json:"per_chunk"`
	LarmRadie int        `json:"larm_radie"`
	Typer     []Fallatyp `json:"typer"`
}

func (d *Falldata) kontrollera(k *grund.Kontroll) {
	const fil = "fallor.json"
	if p := d.PerChunk; p.Bas < 0 || p.PerChunkBort < 0 || p.Hogst < 0 || p.Hogst > 20 {
		k.Fel(fil, "per_chunk: bas och per_chunk_bort ska vara 0 eller mer, hogst 0–20")
	}
	if d.LarmRadie < 1 || d.LarmRadie > 60 {
		k.Fel(fil, "larm_radie ska vara 1–60 (%d)", d.LarmRadie)
	}
	sett := map[string]bool{}
	for _, t := range d.Typer {
		if t.ID == "" || sett[t.ID] {
			k.Fel(fil, "en fälla saknar id eller har samma som en annan (%q)", t.ID)
		}
		sett[t.ID] = true
		if t.Skada < 0 || t.FastSek < 0 || t.LangsSek < 0 || t.Gomd < 0 || t.Gomd > 1 {
			k.Fel(fil, "%s: skada och tiderna ska vara 0 eller mer, gomd 0–1", t.ID)
		}
		if t.Skada == 0 && t.FastSek == 0 && t.LangsSek == 0 && !t.Slack && !t.Larm {
			k.Fel(fil, "%s gör ingenting", t.ID)
		}
		if len(t.Vikter) == 0 || len(t.Texter) == 0 {
			k.Fel(fil, "%s saknar vikter eller texter", t.ID)
		}
	}
}

func (d *Data) fallatyp(id string) *Fallatyp {
	for i := range d.Fallor.Typer {
		if d.Fallor.Typer[i].ID == id {
			return &d.Fallor.Typer[i]
		}
	}
	return nil
}

// ChunkFalla är en fälla som generatorn har lagt i en chunk.
type ChunkFalla struct {
	Typ  string
	X, Y int // i chunken
	Gomd bool
}

// lottaFallor lägger ut fällorna i en chunk, inte i ingångschunkarna och
// inte där något annat redan ligger.
func (dj *Djup) lottaFallor(b *bygget, cx, cy int, losa [][2]int) []ChunkFalla {
	d := dj.fallor
	a := dj.Avstand(cx, cy)
	if d == nil || a == 0 {
		return nil
	}
	p := d.PerChunk
	snitt := p.Bas + p.PerChunkBort*float64(a)
	antal := min(p.Hogst, int(snitt))
	if b.r.Float64() < snitt-float64(int(snitt)) {
		antal = min(p.Hogst, antal+1)
	}
	vikt := func(t Fallatyp) float64 {
		v := 0.0
		for _, w := range t.Vikter {
			if a >= w.Fran {
				v = w.Vikt
			}
		}
		return v
	}
	var ut []ChunkFalla
	for range antal {
		summa := 0.0
		for _, t := range d.Typer {
			summa += vikt(t)
		}
		if summa <= 0 {
			break
		}
		x := b.r.Float64() * summa
		typ := d.Typer[len(d.Typer)-1]
		for _, t := range d.Typer {
			if x -= vikt(t); x < 0 {
				typ = t
				break
			}
		}
		gomd := b.r.Float64() < typ.Gomd
		for range 20 {
			fx, fy := 1+b.r.IntN(b.n-2), 1+b.r.IntN(b.n-2)
			upptagen := b.harKista(fx, fy)
			for _, l := range losa {
				upptagen = upptagen || l == [2]int{fx, fy}
			}
			for _, f := range ut {
				upptagen = upptagen || f.X == fx && f.Y == fy
			}
			if b.at(fx, fy) == rutaGolv && !upptagen && !b.skyddad(fx, fy) {
				ut = append(ut, ChunkFalla{typ.ID, fx, fy, gomd})
				break
			}
		}
	}
	return ut
}

// fallaVid ger fällan på rutan, om det finns någon.
func (dj *Djup) fallaVid(x, y int) (ChunkFalla, bool) {
	n := dj.n
	cx, cy := golvdiv(x, n), golvdiv(y, n)
	for _, f := range dj.Chunk(cx, cy).Fallor {
		if cx*n+f.X == x && cy*n+f.Y == y {
			return f, true
		}
	}
	return ChunkFalla{}, false
}

// upptacka låter vandraren upptäcka fällorna runt sig: de synliga inom
// facklans radie, de gömda bredvid, och för den som ser fällor längre.
func (w *vandring) upptacka(v *vandrare, d *Data, l *lobby) {
	dj := w.djup
	n := dj.n
	radie := v.radie(d)
	serGomda := max(1, int(d.varde(v, "ser_fallor", 1)))
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	for by := cy - 1; by <= cy+1; by++ {
		for bx := cx - 1; bx <= cx+1; bx++ {
			for _, f := range dj.Chunk(bx, by).Fallor {
				x, y := bx*n+f.X, by*n+f.Y
				dx, dy := x-v.X, y-v.Y
				nara := max(abs(dx), abs(dy))
				synlig := !f.Gomd && dx*dx+dy*dy <= radie*radie && v.ser(x, y) || nara <= serGomda && v.ser(x, y)
				if synlig && !v.Kanda[chunkNyckel(x, y)] {
					if v.Kanda == nil {
						v.Kanda = map[string]bool{}
					}
					v.Kanda[chunkNyckel(x, y)] = true
					// Vägen kan gå genom fällan; nästa steg söker en ny
					// runt den, mot samma mål (docs/provspelet-2.md).
					v.vag = nil
					// En gömd fälla man upptäcker blir ett nedtonat kort.
					if t := d.fallatyp(f.Typ); f.Gomd && t != nil && l != nil {
						l.kortFalla(v, t, true, d.Text("kort_falla_upptackt"))
					}
				}
			}
		}
	}
}

// kanner är sant när vandraren känner till fällan på rutan, eller den är
// utlöst.
func (w *vandring) kanner(v *vandrare, x, y int) bool {
	k := chunkNyckel(x, y)
	return v.Kanda[k] || w.Utlosta[k]
}

// utlos utlöser fällan där vandraren står, om det finns någon som inte
// redan är utlöst.
func (l *lobby) utlos(k *grund.Kvall, nr int, v *vandrare) {
	f, ok := l.vand.djup.fallaVid(v.X, v.Y)
	nyckel := chunkNyckel(v.X, v.Y)
	if !ok || l.vand.Utlosta[nyckel] {
		return
	}
	t := l.data.fallatyp(f.Typ)
	if t == nil {
		return
	}
	if l.vand.Utlosta == nil {
		l.vand.Utlosta = map[string]bool{}
	}
	l.vand.Utlosta[nyckel] = true
	takt := k.Takt()
	if t.Larm {
		l.hor(k, "klocka", v.X, v.Y, nr)
	} else {
		l.hor(k, "falla", v.X, v.Y, nr)
	}
	l.loggaTill(nr, loggrad{Falla: t.ID, Nr: takt})
	var rader []kortrad
	if t.Skada > 0 {
		rader = append(rader, l.radLiv(&vandrare{Liv: v.Liv - t.Skada}, t.Skada))
	}
	for _, r := range []struct {
		pa  bool
		key string
	}{{t.FastSek > 0, "rad_fast"}, {t.LangsSek > 0, "rad_langsam"}, {t.Slack, "rad_slack"}, {t.Larm, "rad_larm"}} {
		if r.pa {
			rader = append(rader, kortrad{l.data.Text(r.key), "varn"})
		}
	}
	l.kortFalla(v, t, false, l.data.fallaText(t.ID, takt), rader...)
	v.Hall, v.Mal, v.vag = "", nil, nil
	if t.FastSek > 0 {
		v.FastTill = takt + l.data.takter(t.FastSek*l.data.varde(v, "fast", 1))
	}
	if t.LangsSek > 0 {
		v.LangsamTill = takt + l.data.takter(t.LangsSek)
	}
	if t.Slack {
		v.Fackla = 0
		v.branna(l.data) // nästa tänds ur packningen, om det finns någon
	}
	if t.Larm {
		for _, e := range l.vand.Varelser {
			if e.Liv > 0 && avstand([2]int{e.X, e.Y}, [2]int{v.X, v.Y}) <= l.data.Fallor.LarmRadie {
				e.Jagar, e.Mal = nr, &[2]int{v.X, v.Y}
			}
		}
	}
	if t.Skada > 0 {
		v.Liv -= t.Skada
		v.Traffad, v.Strid = takt, takt
		if v.Liv <= 0 {
			l.vandrarenDor(k, nr, v, "f:"+t.ID)
		}
	}
}

// fallaText ger en rad om en fälla som slog till.
func (d *Data) fallaText(id string, nr int) string {
	t := d.fallatyp(id)
	if t == nil || len(t.Texter) == 0 {
		return ""
	}
	return t.Texter[nr%len(t.Texter)]
}

// fallvy är en fälla man känner till.
type fallvy struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Typ    string `json:"typ"`
	Utlost bool   `json:"utlost,omitempty"`
}

// kandaFallor ger fällorna vandraren känner till i chunkarna nära.
func (l *lobby) kandaFallor(v *vandrare) []fallvy {
	dj := l.vand.djup
	n := dj.n
	cx, cy := golvdiv(v.X, n), golvdiv(v.Y, n)
	var ut []fallvy
	for by := cy - chunkRadie; by <= cy+chunkRadie; by++ {
		for bx := cx - chunkRadie; bx <= cx+chunkRadie; bx++ {
			for _, f := range dj.Chunk(bx, by).Fallor {
				x, y := bx*n+f.X, by*n+f.Y
				utlost := l.vand.Utlosta[chunkNyckel(x, y)]
				if v.Kanda[chunkNyckel(x, y)] || utlost && v.harSett(n, x, y) {
					ut = append(ut, fallvy{x, y, f.Typ, utlost})
				}
			}
		}
	}
	return ut
}

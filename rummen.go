package main

// Rumsrollerna (docs/rummen.md): salarnas rum lottar en roll efter temat,
// som matsalen eller gravkammaren, med sin inredning och små regler: en
// kista oftare eller aldrig, guldet i den, en varelse till eller färre, och
// en lös fackla. Inredningen bara syns, som dekoren, och står där rollen
// säger: längs murarna, längs rummets mitt, i rader eller mitt i. Ett rum
// utan roll får temats dekor som förut. Rollen lottas med en egen slump,
// så att resten av chunken byggs som utan den.

import (
	"slices"

	"djupet/grund"
)

// Rumdata är rumsrollerna ur data/rummen.json.
type Rumdata struct {
	// UtanRoll är vikten för ett rum utan roll i varje tema.
	UtanRoll map[string]float64 `json:"utan_roll"`
	Roller   []Rumsroll         `json:"roller"`
}

// Rumsroll är en roll: temana den lottas i med sina vikter, hur stort
// rummet minst ska vara (den kortare och den längre sidan), inredningen och
// reglerna.
type Rumsroll struct {
	ID        string             `json:"id"`
	Teman     map[string]float64 `json:"teman"`
	Minst     [2]int             `json:"minst"`
	Inredning []Inredning        `json:"inredning"`
	// Kista och Guld är faktorer på chansen för en kista och på guldet i
	// den; Varelser en varelse till (1) eller ingen i rummet (-1); LosFackla
	// chansen för en lös fackla i rummet.
	Kista     float64 `json:"kista"`
	Guld      float64 `json:"guld"`
	Varelser  int     `json:"varelser"`
	LosFackla float64 `json:"los_fackla"`
}

// Inredning är en sorts inredning i en roll: dekortypen, hur den står och
// hur många (för mur och rader).
//
//   - mur: längs rummets murar, på golvet eller, för hög dekor, i muren.
//   - langs: längs rummets mitt åt det långa hållet, kant rutor från
//     ändarna.
//   - bredvid: på båda sidor om mitten, som bänkar vid ett bord.
//   - rader: i rader tvärs över rummets södra del, med en gång i mitten.
//   - norr: en, mitt vid den norra muren.
//   - mitt: en, så nära mitten som går.
type Inredning struct {
	Typ   string `json:"typ"`
	Hur   string `json:"hur"`
	Antal [2]int `json:"antal,omitempty"`
	Kant  int    `json:"kant,omitempty"`
}

// inredningssatt är sätten inredningen kan stå på.
var inredningssatt = []string{"mur", "langs", "bredvid", "rader", "norr", "mitt"}

// ChunkRum är ett rum med en roll i en chunk: rutan och rollen.
type ChunkRum struct {
	X, Y, W, H int
	Roll       string
}

// rumMedRoll är ett rum under bygget och dess roll, nil för ingen.
type rumMedRoll struct {
	rum
	roll *Rumsroll
}

// lottaRoll lottar rollen för rum nummer i i chunken, efter temat och
// rummets storlek.
func (dj *Djup) lottaRoll(tema string, o rum, cx, cy, i int) *Rumsroll {
	d := dj.rummen
	if d == nil {
		return nil
	}
	kort, lang := min(o.w, o.h), max(o.w, o.h)
	vikter := map[string]float64{"": d.UtanRoll[tema]}
	for _, r := range d.Roller {
		if v := r.Teman[tema]; v > 0 && kort >= r.Minst[0] && lang >= r.Minst[1] {
			vikter[r.ID] = v
		}
	}
	id := lottaNamn(dj.slump(delRoll, int64(cx), int64(cy), int64(i)), vikter)
	for i := range d.Roller {
		if d.Roller[i].ID == id {
			return &d.Roller[i]
		}
	}
	return nil
}

// rollensFaktorer ger rollens faktorer på kistan och guldet, 1 utan roll.
func (r *Rumsroll) faktorer() (kista, guld float64) {
	if r == nil {
		return 1, 1
	}
	return r.Kista, r.Guld
}

// iRum är sant när rutan ligger i rummets ruta.
func (o rum) har(x, y int) bool { return x >= o.x && y >= o.y && x < o.x+o.w && y < o.y+o.h }

// tappaRollerI tar bort rollen från rummen som en plats har lagt sig över.
func (b *bygget) tappaRollerI(p *ChunkPlats) {
	if p == nil {
		return
	}
	for i, o := range b.rum {
		if o.x < p.X+p.W && p.X < o.x+o.w && o.y < p.Y+p.H && p.Y < o.y+o.h {
			b.rum[i].roll = nil
		}
	}
}

// rollRuta är sant när rutan ligger i ett rum med en roll, eller i muren
// runt det, där temats dekor inte läggs.
func (b *bygget) rollRuta(x, y int) bool {
	for _, o := range b.rum {
		if o.roll != nil && x >= o.x-1 && y >= o.y-1 && x <= o.x+o.w && y <= o.y+o.h {
			return true
		}
	}
	return false
}

// rollensFacklor lägger de lösa facklorna rollerna har, på golvet i
// rummet.
func (dj *Djup) rollensFacklor(b *bygget, losa [][2]int) [][2]int {
	var ut [][2]int
	for i, o := range b.rum {
		if o.roll == nil || o.roll.LosFackla <= 0 {
			continue
		}
		r := dj.slump(delRoll, int64(b.cx), int64(b.cy), int64(i), 1)
		if r.Float64() >= o.roll.LosFackla {
			continue
		}
		for range 20 {
			x, y := o.x+r.IntN(o.w), o.y+r.IntN(o.h)
			p := [2]int{x, y}
			if b.at(x, y) == rutaGolv && !b.skyddad(x, y) && !b.harKista(x, y) && !slices.Contains(losa, p) && !slices.Contains(ut, p) {
				ut = append(ut, p)
				break
			}
		}
	}
	return ut
}

// rollensVarelser flyttar en av chunkens varelser in i rummen med en
// till, så att de inte blir fler i djupet, och tar bort dem i rummen utan.
func (dj *Djup) rollensVarelser(b *bygget, varelser []ChunkVarelse) []ChunkVarelse {
	if dj.varelser == nil || dj.arIngang(b.cx, b.cy) {
		return varelser
	}
	iRoll := func(v ChunkVarelse) bool {
		for _, o := range b.rum {
			if o.roll != nil && o.har(v.X, v.Y) {
				return true
			}
		}
		return false
	}
	for i, o := range b.rum {
		switch {
		case o.roll == nil:
		case o.roll.Varelser < 0:
			varelser = slices.DeleteFunc(varelser, func(v ChunkVarelse) bool { return o.har(v.X, v.Y) })
		case o.roll.Varelser > 0:
			r := dj.slump(delRoll, int64(b.cx), int64(b.cy), int64(i), 2)
			for range o.roll.Varelser {
				j := slices.IndexFunc(varelser, func(v ChunkVarelse) bool { return !iRoll(v) })
				if j < 0 {
					break
				}
				for range 20 {
					x, y := o.x+r.IntN(o.w), o.y+r.IntN(o.h)
					if b.at(x, y) == rutaGolv && !b.skyddad(x, y) {
						varelser[j].X, varelser[j].Y = x, y
						break
					}
				}
			}
		}
	}
	return varelser
}

// inredning lägger rollernas inredning i rummen. Den står bara på golv som
// ingen annan har tagit, eller i muren som hög dekor.
func (dj *Djup) inredning(b *bygget, upptagen map[[2]int]bool) []ChunkDekor {
	var ut []ChunkDekor
	fri := func(x, y int) bool {
		return b.inne(x, y) && b.at(x, y) == rutaGolv && !upptagen[[2]int{x, y}] && !b.skyddad(x, y)
	}
	lagg := func(x, y, vrid int, typ string) {
		upptagen[[2]int{x, y}] = true
		ut = append(ut, ChunkDekor{X: x, Y: y, Vrid: vrid, Typ: typ, Lyser: dj.d.Dekortyper[typ].Lyser})
	}
	for i, o := range b.rum {
		if o.roll == nil {
			continue
		}
		r := dj.slump(delRoll, int64(b.cx), int64(b.cy), int64(i), 3)
		// Längs mitten åt det långa hållet; vrid 1 för en sak längs y.
		langsX := o.w >= o.h
		vrid := 0
		if !langsX {
			vrid = 1
		}
		mx, my := o.x+o.w/2, o.y+o.h/2
		for _, ir := range o.roll.Inredning {
			hog := dj.d.Dekortyper[ir.Typ].Hog
			hur := ir.Hur
			if hur == "rader" {
				// Rader tvärs över de södra två tredjedelarna, en gång i
				// mitten och längs murarna. Får inget plats står de längs
				// murarna i stället.
				antal, lagda := mellan(r, ir.Antal), 0
				for y := o.y + o.h/3 + 1; y < o.y+o.h-1 && lagda < antal; y += 2 {
					for x := o.x + 1; x < o.x+o.w-1 && lagda < antal; x++ {
						if x != mx && fri(x, y) {
							lagg(x, y, 0, ir.Typ)
							lagda++
						}
					}
				}
				if lagda > 0 {
					continue
				}
				hur = "mur"
			}
			switch hur {
			case "mur":
				var platser [][3]int
				if hog {
					for x := o.x; x < o.x+o.w; x++ {
						if y := o.y - 1; b.at(x, y) == rutaVagg && fri(x, y+1) && !upptagen[[2]int{x, y}] {
							platser = append(platser, [3]int{x, y, facklaSoder})
						}
					}
					for y := o.y; y < o.y+o.h; y++ {
						if x := o.x - 1; b.at(x, y) == rutaVagg && fri(x+1, y) && !upptagen[[2]int{x, y}] {
							platser = append(platser, [3]int{x, y, facklaOster})
						}
					}
				} else {
					for y := o.y; y < o.y+o.h; y++ {
						for x := o.x; x < o.x+o.w; x++ {
							mur := b.at(x-1, y) == rutaVagg || b.at(x+1, y) == rutaVagg || b.at(x, y-1) == rutaVagg || b.at(x, y+1) == rutaVagg
							if mur && fri(x, y) {
								platser = append(platser, [3]int{x, y, 0})
							}
						}
					}
					// Ett rum utan plats mot muren, som en bit av en bred
					// gång, får saken på golvet i stället.
					if len(platser) == 0 {
						for y := o.y; y < o.y+o.h; y++ {
							for x := o.x; x < o.x+o.w; x++ {
								if fri(x, y) {
									platser = append(platser, [3]int{x, y, 0})
								}
							}
						}
					}
				}
				for range mellan(r, ir.Antal) {
					if len(platser) == 0 {
						break
					}
					j := r.IntN(len(platser))
					p := platser[j]
					platser = slices.Delete(platser, j, j+1)
					if hog {
						upptagen[[2]int{p[0], p[1]}] = true
						ut = append(ut, ChunkDekor{X: p[0], Y: p[1], Hog: true, Hall: p[2], Typ: ir.Typ, Lyser: dj.d.Dekortyper[ir.Typ].Lyser})
					} else {
						lagg(p[0], p[1], r.IntN(4), ir.Typ)
					}
				}
			case "langs", "bredvid":
				forskjut := []int{0}
				if ir.Hur == "bredvid" {
					forskjut = []int{-1, 1}
				}
				for _, f := range forskjut {
					if langsX {
						for x := o.x + ir.Kant; x < o.x+o.w-ir.Kant; x++ {
							if fri(x, my+f) {
								lagg(x, my+f, vrid, ir.Typ)
							}
						}
					} else {
						for y := o.y + ir.Kant; y < o.y+o.h-ir.Kant; y++ {
							if fri(mx+f, y) {
								lagg(mx+f, y, vrid, ir.Typ)
							}
						}
					}
				}
			case "norr":
				if fri(mx, o.y) {
					lagg(mx, o.y, 0, ir.Typ)
				}
			case "mitt":
				// Den fria rutan närmast mitten.
				bast, bastA := [2]int{}, 1<<30
				for y := o.y; y < o.y+o.h; y++ {
					for x := o.x; x < o.x+o.w; x++ {
						if a := abs(x-mx) + abs(y-my); a < bastA && fri(x, y) {
							bast, bastA = [2]int{x, y}, a
						}
					}
				}
				if bastA < 1<<30 {
					lagg(bast[0], bast[1], vrid, ir.Typ)
				}
			}
		}
	}
	return ut
}

// chunkRum ger rummen med en roll, till chunken.
func (b *bygget) chunkRum() []ChunkRum {
	var ut []ChunkRum
	for _, o := range b.rum {
		if o.roll != nil {
			ut = append(ut, ChunkRum{o.x, o.y, o.w, o.h, o.roll.ID})
		}
	}
	return ut
}

// kontrollera letar efter fel i rollerna.
func (d *Rumdata) kontrollera(k *grund.Kontroll, dj *Djupdata) {
	const fil = "rummen.json"
	tema := func(id string) bool {
		return slices.ContainsFunc(dj.Teman, func(t Temadata) bool { return t.ID == id })
	}
	for id, v := range d.UtanRoll {
		if !tema(id) || v < 0 {
			k.Fel(fil, "utan_roll: okänt tema %q eller vikt under 0", id)
		}
	}
	sett := map[string]bool{}
	for _, r := range d.Roller {
		if r.ID == "" || sett[r.ID] {
			k.Fel(fil, "varje roll behöver ett eget id (%q)", r.ID)
		}
		sett[r.ID] = true
		for id, v := range r.Teman {
			if !tema(id) || v < 0 {
				k.Fel(fil, "%s.teman: okänt tema %q eller vikt under 0", r.ID, id)
			}
		}
		if r.Minst[0] < 2 || r.Minst[1] < r.Minst[0] || r.Minst[1] > 20 {
			k.Fel(fil, "%s.minst ska vara den kortare och den längre sidan, 2–20 (%v)", r.ID, r.Minst)
		}
		if r.Kista < 0 || r.Kista > 5 || r.Guld < 0 || r.Guld > 5 || r.Varelser < -1 || r.Varelser > 3 || r.LosFackla < 0 || r.LosFackla > 1 {
			k.Fel(fil, "%s: kista och guld ska vara 0–5, varelser -1–3 och los_fackla 0–1", r.ID)
		}
		for _, ir := range r.Inredning {
			if _, ok := dj.Dekortyper[ir.Typ]; !ok {
				k.Fel(fil, "%s.inredning: okänd dekortyp %q", r.ID, ir.Typ)
			}
			if !slices.Contains(inredningssatt, ir.Hur) {
				k.Fel(fil, "%s.inredning: okänt sätt %q, ska vara ett av %v", r.ID, ir.Hur, inredningssatt)
			}
			if (ir.Hur == "mur" || ir.Hur == "rader") && (ir.Antal[0] < 0 || ir.Antal[1] < ir.Antal[0] || ir.Antal[1] > 30) {
				k.Fel(fil, "%s.inredning.%s: antal ska vara två tal från lägst till högst, 0–30", r.ID, ir.Typ)
			}
			if ir.Kant < 0 || ir.Kant > 5 {
				k.Fel(fil, "%s.inredning.%s: kant ska vara 0–5", r.ID, ir.Typ)
			}
		}
	}
}

// rumsroll ger rollen med id:t, eller en tom roll.
func (d *Data) rumsroll(id string) *Rumsroll {
	for i := range d.Rummen.Roller {
		if d.Rummen.Roller[i].ID == id {
			return &d.Rummen.Roller[i]
		}
	}
	return &Rumsroll{}
}

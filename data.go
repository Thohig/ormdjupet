package main

// Djupets datafiler i data/, med översättningarna i data/en/ (grund/sprak.go).
// De är inbyggda i programmet och kan också läsas från en mapp med -data,
// så att en ändring syns utan att bygga om.

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"djupet/grund"
)

// langstaNamn är så många tecken ett namn får ha, med mellanslaget.
const langstaNamn = 16

//go:embed data
var inbyggdData embed.FS

// sprakkoder är språken Djupet kan visas på, med grundspråket först.
var sprakkoder = []string{grund.Grundsprak, "en"}

// sprakEllerSvenska ger sprak om Djupet kan visas på det, annars svenska.
func sprakEllerSvenska(sprak string) string {
	for _, s := range sprakkoder {
		if s == sprak {
			return s
		}
	}
	return grund.Grundsprak
}

// datafiler är filerna i data/, i den ordning de läses.
var datafiler = []string{"spelarsidan.json", "vardsidan.json", "namn.json", "natet.json", "takt.json", "ytan.json", "djupet.json"}

// Data är allt innehåll på ett språk.
type Data struct {
	Sprak       string            `json:"-"`
	Spelarsidan map[string]string `json:"spelarsidan"`
	Vardsidan   map[string]string `json:"vardsidan"`
	Namn        Namndata          `json:"namn"`
	Natet       Natet             `json:"natet"`
	Takt        Taktdata          `json:"takt"`
	Ytan        Ytdata            `json:"ytan"`
	Djupet      Djupdata          `json:"djupet"`
}

// Taktdata är takten och rörelsen (vandring.go).
type Taktdata struct {
	TakterISekunden int        `json:"takter_i_sekunden"`
	TakterPerSteg   int        `json:"takter_per_steg"`
	AINere          [2]float64 `json:"ai_nere_sekunder"`
	AIVantar        [2]float64 `json:"ai_vantar_sekunder"`
}

// takt ger en takts längd.
func (t Taktdata) takt() time.Duration { return time.Second / time.Duration(t.TakterISekunden) }

// Ytdata är den tillfälliga ytan som vandrarna går på (vandring.go).
type Ytdata struct {
	Bredd    int      `json:"bredd"`
	Hojd     int      `json:"hojd"`
	Ingangar [][2]int `json:"ingangar"`
}

// pa är sant när rutan ligger på ytan.
func (y Ytdata) pa(x, yy int) bool { return x >= 0 && yy >= 0 && x < y.Bredd && yy < y.Hojd }

// Natet är reläerna som skalet och spelarna hittar varandra genom. Go
// läser dem bara för att kontrollera dem; sidorna har dem inbyggda.
type Natet struct {
	Relaer []string `json:"relaer"`
}

// Namndata är förnamnen och tillnamnen som vandrarna får (namn.go).
type Namndata struct {
	Fornamn  []string `json:"fornamn"`
	Tillnamn []string `json:"tillnamn"`
}

// oversattning säger vilka fält som inte är texter att översätta.
var oversattning = grund.Oversattningsregler{
	Kod:  func(s string) bool { return s == ".natet.relaer" },
	Utan: func(s string) bool { return s == ".namn.fornamn" },
}

func datakalla(mapp string) grund.Datakalla {
	sub, _ := fs.Sub(inbyggdData, "data")
	return grund.Datakalla{Mapp: mapp, Inbyggd: sub}
}

// lasData läser datafilerna på sprak och kontrollerar dem. Den andra
// strängen säger var de kom ifrån.
func lasData(mapp, sprak string) (*Data, string, error) {
	kalla := datakalla(mapp)
	d := &Data{Sprak: sprakEllerSvenska(sprak)}
	var kallor []string
	for _, namn := range datafiler {
		var del Data
		k, err := kalla.Las(namn, d.Sprak, oversattning, &del)
		if err != nil {
			return nil, "", err
		}
		laggTill(d, &del)
		kallor = append(kallor, k)
	}
	if err := d.kontrollera(); err != nil {
		return nil, "", err
	}
	return d, strings.Join(kallor, ", "), nil
}

// laggTill kopierar det som är satt i del till d.
func laggTill(d, del *Data) {
	if del.Spelarsidan != nil {
		d.Spelarsidan = del.Spelarsidan
	}
	if del.Vardsidan != nil {
		d.Vardsidan = del.Vardsidan
	}
	if len(del.Namn.Fornamn) > 0 {
		d.Namn = del.Namn
	}
	if len(del.Natet.Relaer) > 0 {
		d.Natet = del.Natet
	}
	if del.Takt.TakterISekunden != 0 {
		d.Takt = del.Takt
	}
	if del.Ytan.Bredd != 0 {
		d.Ytan = del.Ytan
	}
	if del.Djupet.Chunk != 0 {
		d.Djupet = del.Djupet
	}
}

// kontrollera letar efter värden utanför det tillåtna, så att felen syns
// när programmet startar.
func (d *Data) kontrollera() error {
	var k grund.Kontroll
	if len(d.Spelarsidan) == 0 {
		k.Fel("spelarsidan.json", "inga texter")
	}
	if len(d.Vardsidan) == 0 {
		k.Fel("vardsidan.json", "inga texter")
	}
	if n := len(d.Namn.Fornamn); n < maxPlatser {
		k.Fel("namn.json", "minst %d förnamn behövs, så att alla får ett eget (%d)", maxPlatser, n)
	}
	if len(d.Namn.Tillnamn) == 0 {
		k.Fel("namn.json", "inga tillnamn")
	}
	langst := 0
	for _, f := range d.Namn.Fornamn {
		langst = max(langst, utf8.RuneCountInString(f))
	}
	for _, t := range d.Namn.Tillnamn {
		if n := langst + 1 + utf8.RuneCountInString(t); n > langstaNamn {
			k.Fel("namn.json", "%q blir för långt med det längsta förnamnet (%d tecken, högst %d)", t, n, langstaNamn)
		}
	}
	if n := len(d.Natet.Relaer); n < 3 {
		k.Fel("natet.json", "minst tre reläer behövs, så att det håller när ett slutar svara (%d)", n)
	}
	t := d.Takt
	if t.TakterISekunden < 2 || t.TakterISekunden > 30 {
		k.Fel("takt.json", "takter_i_sekunden ska vara 2–30 (%d)", t.TakterISekunden)
	}
	if t.TakterPerSteg < 1 || t.TakterPerSteg > 20 {
		k.Fel("takt.json", "takter_per_steg ska vara 1–20 (%d)", t.TakterPerSteg)
	}
	for _, sp := range []struct {
		namn string
		v    [2]float64
	}{{"ai_nere_sekunder", t.AINere}, {"ai_vantar_sekunder", t.AIVantar}} {
		if sp.v[0] < 0 || sp.v[1] < sp.v[0] || sp.v[1] > 3600 {
			k.Fel("takt.json", "%s ska vara två tal från lägst till högst, 0–3600 (%v)", sp.namn, sp.v)
		}
	}
	y := d.Ytan
	if y.Bredd < 4 || y.Hojd < 4 || y.Bredd > 256 || y.Hojd > 256 {
		k.Fel("ytan.json", "bredd och hojd ska vara 4–256 (%d × %d)", y.Bredd, y.Hojd)
	}
	if len(y.Ingangar) != maxPlatser {
		k.Fel("ytan.json", "det ska finnas en ingång för varje plats, %d (%d)", maxPlatser, len(y.Ingangar))
	}
	for i, g := range y.Ingangar {
		if !y.pa(g[0], g[1]) {
			k.Fel("ytan.json", "ingång %d, %v, ligger inte på ytan", i+1, g)
		}
		for _, h := range y.Ingangar[:i] {
			if h == g {
				k.Fel("ytan.json", "två ingångar ligger på %v", g)
			}
		}
	}
	d.Djupet.kontrollera(&k)
	sett := map[string]bool{}
	for _, r := range d.Natet.Relaer {
		if !strings.HasPrefix(r, "wss://") || len(r) < 10 {
			k.Fel("natet.json", "%q ska vara en adress som börjar med wss://", r)
		}
		if sett[r] {
			k.Fel("natet.json", "%q står två gånger", r)
		}
		sett[r] = true
	}
	return k.Resultat()
}

// Text ger spelarsidans text med nyckeln key, med {namn} och liknande
// ifyllda från par av namn och värde.
func (d *Data) Text(key string, vars ...string) string {
	return fyll(d.Spelarsidan[key], vars...)
}

// Vardtext ger värdsidans text med nyckeln key.
func (d *Data) Vardtext(key string, vars ...string) string {
	return fyll(d.Vardsidan[key], vars...)
}

func fyll(s string, vars ...string) string {
	for i := 0; i+1 < len(vars); i += 2 {
		s = strings.ReplaceAll(s, "{"+vars[i]+"}", vars[i+1])
	}
	return s
}

// oversattningsstatus skriver hur mycket av varje datafil som är översatt
// till sprak, för -kontrollera.
func oversattningsstatus(mapp, sprak string) (string, error) {
	kalla := datakalla(mapp)
	var b strings.Builder
	texter, klara := 0, 0
	for _, namn := range datafiler {
		orig, _, err := kalla.LasFil(namn)
		if err != nil {
			return "", err
		}
		tr, _, err := kalla.LasOversattning(sprak, namn)
		if err != nil {
			return "", err
		}
		rp, err := grund.JamforOversattning(orig, tr, oversattning)
		if err != nil {
			return "", fmt.Errorf("%s/%s: %w", sprak, namn, err)
		}
		texter += rp.Texter
		klara += rp.Klara
		fmt.Fprintf(&b, "  %-18s %4d av %4d\n", namn, rp.Klara, rp.Texter)
	}
	return fmt.Sprintf("%s: %d av %d texter är översatta.\n%s", sprak, klara, texter, b.String()), nil
}

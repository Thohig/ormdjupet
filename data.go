package main

// Ormdjupets datafiler i data/, med översättningarna i data/en/ (grund/sprak.go).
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

// sprakkoder är språken Ormdjupet kan visas på, med grundspråket först.
var sprakkoder = []string{grund.Grundsprak, "en"}

// sprakEllerSvenska ger sprak om Ormdjupet kan visas på det, annars svenska.
func sprakEllerSvenska(sprak string) string {
	for _, s := range sprakkoder {
		if s == sprak {
			return s
		}
	}
	return grund.Grundsprak
}

// datafiler är filerna i data/, i den ordning de läses.
var datafiler = []string{"spelarsidan.json", "vardsidan.json", "namn.json", "natet.json", "takt.json", "djupet.json", "kartan.json", "sikten.json", "klasser.json", "strid.json", "varelser.json", "skatter.json", "fallor.json", "sparen.json", "spelkort.json", "ai.json", "kronikan.json", "foremal.json", "stamningen.json", "platser.json", "natten.json", "rummen.json", "handelser.json", "vackelsen.json", "tva.json"}

// Data är allt innehåll på ett språk.
type Data struct {
	Sprak       string            `json:"-"`
	Spelarsidan map[string]string `json:"spelarsidan"`
	Vardsidan   map[string]string `json:"vardsidan"`
	Namn        Namndata          `json:"namn"`
	Natet       Natet             `json:"natet"`
	Takt        Taktdata          `json:"takt"`
	Djupet      Djupdata          `json:"djupet"`
	Kartan      Kartdata          `json:"kartan"`
	Sikten      Siktdata          `json:"sikten"`
	Klasser     []Klass           `json:"klasser"`
	Strid       Striddata         `json:"strid"`
	Varelser    Varelsedata       `json:"varelser"`
	Skatter     Skattdata         `json:"skatter"`
	Fallor      Falldata          `json:"fallor"`
	Sparen      Spardata          `json:"sparen"`
	Spelkort    Kortdata          `json:"spelkort"`
	AI          AIdata            `json:"ai"`
	Kronikan    Kronikdata        `json:"kronikan"`
	Foremal     Foremaldata       `json:"foremal"`
	Stamningen  Stamningdata      `json:"stamningen"`
	Platser     Platsdata         `json:"platser"`
	Natten      Nattdata          `json:"natten"`
	Rummen      Rumdata           `json:"rummen"`
	Handelser   Handelsedata      `json:"handelser"`
	Vackelsen   Vackelsedata      `json:"vackelsen"`
	Tva         Tvadata           `json:"tva"`
}

// Striddata är siffrorna för striden ur data/strid.json (strid.go).
type Striddata struct {
	Liv   int `json:"liv"`
	Traff struct {
		Bas     float64 `json:"bas"`
		PerSteg float64 `json:"per_steg"`
		Min     float64 `json:"min"`
		Max     float64 `json:"max"`
	} `json:"traff"`
	MorkerKraft int     `json:"morker_kraft"`
	VilaSek     float64 `json:"vila_sekunder"`
	// LakaSek är hur länge det tar att läka den andra (nara.go).
	LakaSek float64 `json:"laka_sekunder"`
	FallSek float64 `json:"fall_sekunder"`
}

// Taktdata är takten och rörelsen (vandring.go).
type Taktdata struct {
	TakterISekunden int `json:"takter_i_sekunden"`
	TakterPerSteg   int `json:"takter_per_steg"`
	// OnskemalPerTakt är hur många önskemål en sida högst får ha i kön
	// mellan två takter (grund.Regler).
	OnskemalPerTakt int `json:"onskemal_per_takt"`
	// SvarSek är hur ofta en vandrare högst får veta att F eller U inte
	// gjorde något (lobby.svara).
	SvarSek float64 `json:"svar_sekunder"`
}

// takt ger en takts längd.
func (t Taktdata) takt() time.Duration { return time.Second / time.Duration(t.TakterISekunden) }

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
	Kod: func(s string) bool {
		return s == ".natet.relaer" || strings.HasPrefix(s, ".kartan.") || strings.HasPrefix(s, ".djupet.uppgangar.") || strings.HasPrefix(s, ".djupet.eldstader.") ||
			strings.HasPrefix(s, ".handelser.typer[") && !strings.HasSuffix(s, "].text") && !strings.HasSuffix(s, "].text_sen") && !strings.HasSuffix(s, "].text_andra") ||
			strings.HasPrefix(s, ".klasser[") && (strings.HasSuffix(s, "].id") || strings.Contains(s, "].varden")) ||
			(strings.HasPrefix(s, ".varelser.typer[") || strings.HasPrefix(s, ".fallor.typer[")) && strings.HasSuffix(s, "].id") ||
			strings.HasPrefix(s, ".spelkort.") || strings.HasPrefix(s, ".kronikan.") || strings.HasPrefix(s, ".vackelsen.") ||
			strings.HasPrefix(s, ".ai.personligheter[") && (strings.HasSuffix(s, "].id") || strings.Contains(s, "].klasser")) || strings.HasSuffix(s, "].bild") ||
			strings.HasPrefix(s, ".sparen.tecken[") && (strings.HasSuffix(s, "].id") || strings.HasSuffix(s, "].glyf")) ||
			strings.HasPrefix(s, ".platser.typer[") && !strings.HasSuffix(s, "].namn") ||
			(strings.HasPrefix(s, ".stamningen.intro[") || strings.HasPrefix(s, ".stamningen.djupet[") || strings.HasPrefix(s, ".stamningen.natten[")) && strings.HasSuffix(s, "].id") ||
			strings.HasPrefix(s, ".foremal.typer[") && (strings.HasSuffix(s, "].id") || strings.HasSuffix(s, "].plats") || strings.Contains(s, "].varden") || strings.Contains(s, "].vikter") || strings.Contains(s, "].straff") ||
				strings.Contains(s, "].vander") || strings.Contains(s, "].teman") || strings.Contains(s, "].dryck") && !strings.HasSuffix(s, ".text") && !strings.HasSuffix(s, ".dryck") && !strings.HasSuffix(s, ".slump"))
	},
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
	if del.Djupet.Chunk != 0 {
		d.Djupet = del.Djupet
	}
	if len(del.Kartan.Nivaer) > 0 {
		d.Kartan = del.Kartan
	}
	if del.Sikten.Brinntid != 0 {
		d.Sikten = del.Sikten
	}
	if len(del.Klasser) > 0 {
		d.Klasser = del.Klasser
	}
	if del.Strid.Liv != 0 {
		d.Strid = del.Strid
	}
	if len(del.Varelser.Typer) > 0 {
		d.Varelser = del.Varelser
	}
	if del.Skatter.OppnaSek != 0 {
		d.Skatter = del.Skatter
	}
	if len(del.Fallor.Typer) > 0 {
		d.Fallor = del.Fallor
	}
	if del.Sparen.FotsparSek != 0 {
		d.Sparen = del.Sparen
	}
	if len(del.Spelkort.Ordning) > 0 {
		d.Spelkort = del.Spelkort
	}
	if len(del.AI.Personligheter) > 0 {
		d.AI = del.AI
	}
	if del.Kronikan.HojdMax != 0 {
		d.Kronikan = del.Kronikan
	}
	if len(del.Foremal.Typer) > 0 {
		d.Foremal = del.Foremal
	}
	if len(del.Stamningen.Djupet) > 0 {
		d.Stamningen = del.Stamningen
	}
	if len(del.Platser.Typer) > 0 {
		d.Platser = del.Platser
	}
	if len(del.Natten.Langder) > 0 {
		d.Natten = del.Natten
	}
	if len(del.Rummen.Roller) > 0 {
		d.Rummen = del.Rummen
	}
	if len(del.Handelser.Typer) > 0 {
		d.Handelser = del.Handelser
	}
	if del.Vackelsen.LagaSek != 0 {
		d.Vackelsen = del.Vackelsen
	}
	if del.Tva.SpakSek != 0 {
		d.Tva = del.Tva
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
	if t.OnskemalPerTakt < 2 || t.OnskemalPerTakt > 32 {
		k.Fel("takt.json", "onskemal_per_takt ska vara 2–32 (%d)", t.OnskemalPerTakt)
	}
	if t.SvarSek < 0 || t.SvarSek > 60 {
		k.Fel("takt.json", "svar_sekunder ska vara 0–60 (%g)", t.SvarSek)
	}
	d.AI.kontrollera(&k, d.Klasser)
	d.Djupet.kontrollera(&k)
	d.kontrolleraMiljoerna(&k)
	d.Stamningen.kontrollera(&k)
	d.Natten.kontrollera(&k)
	d.Rummen.kontrollera(&k, &d.Djupet)
	d.Handelser.kontrollera(&k, &d.Djupet, d.Spelkort.Motiv)
	d.Platser.kontrollera(&k, &d.Djupet)
	d.Kartan.kontrollera(&k, d.Spelarsidan)
	d.Sikten.kontrollera(&k)
	kontrolleraKlasser(&k, d.Klasser)
	d.Varelser.kontrollera(&k)
	d.Skatter.kontrollera(&k)
	d.Sparen.kontrollera(&k)
	d.kontrolleraLjud(&k)
	d.kontrolleraKorten(&k)
	d.kontrolleraKronikan(&k)
	d.Fallor.kontrollera(&k)
	d.kontrolleraForemal(&k)
	d.kontrolleraVackelsen(&k)
	d.Tva.kontrollera(&k)
	if d.Strid.Liv < 1 || d.Strid.Liv > 20 {
		k.Fel("strid.json", "liv ska vara 1–20 (%d)", d.Strid.Liv)
	}
	if t := d.Strid.Traff; t.Min < 0 || t.Max > 100 || t.Min > t.Max || t.Bas < t.Min || t.Bas > t.Max {
		k.Fel("strid.json", "traff: min ≤ bas ≤ max, inom 0–100")
	}
	if d.Strid.VilaSek < 1 || d.Strid.FallSek < 0 || d.Strid.MorkerKraft < 0 {
		k.Fel("strid.json", "vila_sekunder minst 1, fall_sekunder och morker_kraft 0 eller mer")
	}
	if d.Strid.LakaSek < 0.5 || d.Strid.LakaSek > 60 {
		k.Fel("strid.json", "laka_sekunder ska vara 0,5–60 (%g)", d.Strid.LakaSek)
	}
	for _, c := range d.Klasser {
		if d.Strid.Liv+c.Liv < 1 {
			k.Fel("klasser.json", "%s börjar utan liv", c.ID)
		}
	}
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
	return fyll(d.Spelarsidan[enTal(d.Spelarsidan, key, vars)], vars...)
}

// Vardtext ger värdsidans text med nyckeln key.
func (d *Data) Vardtext(key string, vars ...string) string {
	return fyll(d.Vardsidan[enTal(d.Vardsidan, key, vars)], vars...)
}

// enTal ger nyckeln för texten när {n} är 1: key_en när den finns, så att
// det står ”en ruta” och inte ”1 rutor” (docs/losa-tradar-2.md).
func enTal(texter map[string]string, key string, vars []string) string {
	for i := 0; i+1 < len(vars); i += 2 {
		if vars[i] == "n" && vars[i+1] == "1" {
			if _, ok := texter[key+"_en"]; ok {
				return key + "_en"
			}
		}
	}
	return key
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

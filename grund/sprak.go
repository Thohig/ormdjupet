package grund

// Datafilerna och språken. De
// svenska filerna i data/ är grunden. En översättning ligger i en
// undermapp med språkets kod, till exempel data/en/, med samma filnamn.
// Den innehåller bara texter; siffror och val finns bara i de svenska
// filerna, så att en ändring görs på ett ställe. Listor med objekt kopplas
// ihop med sina id:n. Text som saknas i översättningen står kvar på
// svenska.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Grundsprak är språket som datafilerna är skrivna på.
const Grundsprak = "sv"

// Datakalla är var datafilerna läses: ur en mapp på disk, och annars ur
// kopian som är inbyggd i programmet. I webbläsaren finns bara den
// inbyggda.
type Datakalla struct {
	Mapp    string // mappen på disk, tom för bara den inbyggda
	Inbyggd fs.FS  // datafilerna, med översättningarna i undermappar
}

// LasFil läser datafilen namn på grundspråket. Den andra strängen säger
// var den kom ifrån.
func (d Datakalla) LasFil(namn string) ([]byte, string, error) {
	if d.Mapp != "" {
		sokvag := filepath.Join(d.Mapp, namn)
		raw, err := os.ReadFile(sokvag)
		if err == nil || !errors.Is(err, os.ErrNotExist) || d.Inbyggd == nil {
			return raw, sokvag, err
		}
	}
	if d.Inbyggd == nil {
		return nil, "", fmt.Errorf("%s: ingen datamapp", namn)
	}
	raw, err := fs.ReadFile(d.Inbyggd, namn)
	return raw, namn + " (inbyggd)", err
}

// LasOversattning läser översättningen av datafilen namn till sprak.
// Svarar nil när det inte finns någon.
func (d Datakalla) LasOversattning(sprak, namn string) ([]byte, string, error) {
	if sprak == Grundsprak {
		return nil, "", nil
	}
	if d.Mapp != "" {
		sokvag := filepath.Join(d.Mapp, sprak, namn)
		raw, err := os.ReadFile(sokvag)
		if err == nil {
			return raw, sokvag, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, "", err
		}
	}
	if d.Inbyggd == nil {
		return nil, "", nil
	}
	raw, err := fs.ReadFile(d.Inbyggd, sprak+"/"+namn)
	if err != nil {
		return nil, "", nil // ingen översättning; texterna står kvar på svenska
	}
	return raw, sprak + "/" + namn + " (inbyggd)", nil
}

// Oversattningsregler säger vilka fält som inte är texter att översätta.
// Sökvägarna ser ut som ".vardsidan.rubrik" och ".lista[id].namn".
type Oversattningsregler struct {
	// Kod är fält som ser ut som text men är ett val som koden läser.
	// Översättningen får inte ändra dem. id är alltid kod.
	Kod func(sokvag string) bool
	// Utan är fält som inte ska översättas, till exempel namn. De räknas
	// inte när det räknas hur mycket som är översatt.
	Utan func(sokvag string) bool
}

func (r Oversattningsregler) arKod(sokvag string) bool {
	return r.Kod != nil && r.Kod(sokvag)
}

func (r Oversattningsregler) arUtan(sokvag string) bool {
	return r.Utan != nil && r.Utan(sokvag)
}

// Las läser datafilen namn till v med översättningen till sprak lagd över,
// strikt. Den andra strängen säger var filen kom ifrån.
func (d Datakalla) Las(namn, sprak string, r Oversattningsregler, v any) (string, error) {
	raw, kalla, err := d.LasFil(namn)
	if err != nil {
		return "", err
	}
	tr, trKalla, err := d.LasOversattning(sprak, namn)
	if err != nil {
		return "", err
	}
	if tr != nil {
		rapport, err := JamforOversattning(raw, tr, r)
		if err == nil && len(rapport.Problem) > 0 {
			err = errors.New(strings.Join(rapport.Problem, "; "))
		}
		if err == nil {
			raw, err = Oversatt(raw, tr, r)
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", trKalla, err)
		}
		kalla += " + " + trKalla
	}
	if err := AvkodaStrikt(raw, v); err != nil {
		return "", fmt.Errorf("%s: %w", kalla, err)
	}
	return kalla, nil
}

// Oversatt lägger texterna i tr över originalet och ger den sammanslagna
// filen. Översättningen får bara innehålla texter som finns i originalet.
func Oversatt(orig, tr []byte, r Oversattningsregler) ([]byte, error) {
	o, err := lasTrad(orig)
	if err != nil {
		return nil, err
	}
	t, err := lasTrad(tr)
	if err != nil {
		return nil, err
	}
	ihop, err := lagOver(o, t, "", r)
	if err != nil {
		return nil, err
	}
	return json.Marshal(ihop)
}

// lasTrad läser JSON utan att röra talen.
func lasTrad(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var trad any
	if err := dec.Decode(&trad); err != nil {
		return nil, forklaraJSON(raw, err)
	}
	return trad, nil
}

// lagOver lägger t över o. Objekt slås ihop fält för fält, listor med
// objekt kopplas ihop med id, och listor med texter byts ut helt.
func lagOver(o, t any, sokvag string, r Oversattningsregler) (any, error) {
	switch tv := t.(type) {
	case map[string]any:
		ov, ok := o.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s: ska inte vara ett objekt", faltnamn(sokvag))
		}
		for k, e := range tv {
			if strings.HasPrefix(k, "_") {
				continue // kommentar
			}
			oe, finns := ov[k]
			if !finns {
				return nil, fmt.Errorf("%s: finns inte i den svenska filen", faltnamn(sokvag+"."+k))
			}
			if k == "id" || r.arKod(sokvag+"."+k) {
				if fmt.Sprint(e) != fmt.Sprint(oe) {
					return nil, fmt.Errorf("%s: är ingen text och översätts inte", faltnamn(sokvag+"."+k))
				}
			}
			ihop, err := lagOver(oe, e, sokvag+"."+k, r)
			if err != nil {
				return nil, err
			}
			ov[k] = ihop
		}
		return ov, nil
	case []any:
		ol, ok := o.([]any)
		if !ok {
			return nil, fmt.Errorf("%s: ska inte vara en lista", faltnamn(sokvag))
		}
		if harIdn(ol) {
			for _, e := range tv {
				id := idFor(e)
				i := slices.IndexFunc(ol, func(x any) bool { return idFor(x) == id })
				if id == "" || i < 0 {
					return nil, fmt.Errorf("%s: id %q finns inte i den svenska filen", faltnamn(sokvag), id)
				}
				ihop, err := lagOver(ol[i], e, fmt.Sprintf("%s[%s]", sokvag, id), r)
				if err != nil {
					return nil, err
				}
				ol[i] = ihop
			}
			return ol, nil
		}
		if !baraTexter(tv) {
			return nil, fmt.Errorf("%s: en översättning får bara innehålla texter", faltnamn(sokvag))
		}
		return tv, nil
	case string:
		if _, ok := o.(string); !ok {
			return nil, fmt.Errorf("%s: ska inte vara en text", faltnamn(sokvag))
		}
		return tv, nil
	}
	return nil, fmt.Errorf("%s: en översättning får bara innehålla texter, inte tal eller sant/falskt", faltnamn(sokvag))
}

func faltnamn(sokvag string) string {
	if sokvag == "" {
		return "filen"
	}
	return strings.TrimPrefix(sokvag, ".")
}

// harIdn svarar om listan består av objekt med id.
func harIdn(l []any) bool {
	return len(l) > 0 && idFor(l[0]) != ""
}

func idFor(v any) string {
	if m, ok := v.(map[string]any); ok {
		if id, ok := m["id"].(string); ok {
			return id
		}
	}
	return ""
}

// baraTexter svarar om listan bara innehåller texter, eller listor med
// texter.
func baraTexter(l []any) bool {
	for _, e := range l {
		switch ev := e.(type) {
		case string:
		case []any:
			if !baraTexter(ev) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

var platshallareRe = regexp.MustCompile(`\{[^{}\s]+\}`)

// platshallare samlar platshållarna i texterna under v, till exempel
// {namn}.
func platshallare(v any, in map[string]bool) {
	switch tv := v.(type) {
	case string:
		for _, p := range platshallareRe.FindAllString(tv, -1) {
			in[p] = true
		}
	case []any:
		for _, e := range tv {
			platshallare(e, in)
		}
	}
}

// Oversattningsrapport säger hur mycket av en datafil som är översatt, och
// vilka platshållare översättningen har som originalet saknar. De skulle
// synas som de står i spelet.
type Oversattningsrapport struct {
	Texter, Klara int
	Problem       []string
	// Saknas är texterna som inte är översatta, med sökväg.
	Saknas []string
}

func (rp *Oversattningsrapport) jamfor(o, t any, sokvag string, r Oversattningsregler) {
	switch ov := o.(type) {
	case map[string]any:
		tm, _ := t.(map[string]any)
		for k, e := range ov {
			s := sokvag + "." + k
			if strings.HasPrefix(k, "_") || k == "id" || r.arKod(s) || r.arUtan(s) {
				continue
			}
			var te any
			if tm != nil {
				te = tm[k]
			}
			rp.jamfor(e, te, s, r)
		}
	case []any:
		if harIdn(ov) {
			tl, _ := t.([]any)
			for _, e := range ov {
				id := idFor(e)
				var te any
				if i := slices.IndexFunc(tl, func(x any) bool { return idFor(x) == id }); i >= 0 {
					te = tl[i]
				}
				rp.jamfor(e, te, fmt.Sprintf("%s[%s]", sokvag, id), r)
			}
			return
		}
		if !baraTexter(ov) {
			return
		}
		n := raknaTexter(ov)
		rp.Texter += n
		if t == nil {
			rp.Saknas = append(rp.Saknas, faltnamn(sokvag))
			return
		}
		rp.Klara += n
		rp.kollaPlatshallare(o, t, sokvag)
	case string:
		rp.Texter++
		if t == nil {
			rp.Saknas = append(rp.Saknas, faltnamn(sokvag))
			return
		}
		rp.Klara++
		rp.kollaPlatshallare(o, t, sokvag)
	}
}

func (rp *Oversattningsrapport) kollaPlatshallare(o, t any, sokvag string) {
	har := map[string]bool{}
	platshallare(o, har)
	fick := map[string]bool{}
	platshallare(t, fick)
	var extra []string
	for p := range fick {
		if !har[p] {
			extra = append(extra, p)
		}
	}
	slices.Sort(extra)
	if len(extra) > 0 {
		rp.Problem = append(rp.Problem, fmt.Sprintf("%s: %s finns inte i den svenska texten", faltnamn(sokvag), strings.Join(extra, ", ")))
	}
}

func raknaTexter(l []any) int {
	n := 0
	for _, e := range l {
		if sub, ok := e.([]any); ok {
			n += raknaTexter(sub)
		} else {
			n++
		}
	}
	return n
}

// JamforOversattning jämför översättningen tr av en datafil med
// originalet. tr får vara nil.
func JamforOversattning(orig, tr []byte, r Oversattningsregler) (Oversattningsrapport, error) {
	var rp Oversattningsrapport
	o, err := lasTrad(orig)
	if err != nil {
		return rp, err
	}
	var t any
	if tr != nil {
		if t, err = lasTrad(tr); err != nil {
			return rp, err
		}
	}
	rp.jamfor(o, t, "", r)
	slices.Sort(rp.Saknas)
	return rp, nil
}

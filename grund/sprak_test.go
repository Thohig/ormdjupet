package grund

import (
	"strings"
	"testing"
	"testing/fstest"
)

type provdata struct {
	Sidan struct {
		Rubrik string `json:"rubrik"`
		Halsa  string `json:"halsa"`
		Antal  int    `json:"antal"`
	} `json:"sidan"`
	Lista []struct {
		ID   string `json:"id"`
		Namn string `json:"namn"`
		Typ  string `json:"typ"`
	} `json:"lista"`
	Namn []string `json:"namn"`
}

const provfil = `{
  "_om": "en kommentar",
  "sidan": { "rubrik": "Djupet", "halsa": "Hej {namn}", "antal": 3 },
  "lista": [ { "id": "a", "namn": "Räven", "typ": "mask" }, { "id": "b", "namn": "Ugglan", "typ": "mask" } ],
  "namn": ["Ebba", "Carl"]
}`

var provregler = Oversattningsregler{
	Kod:  func(s string) bool { return strings.HasSuffix(s, "].typ") },
	Utan: func(s string) bool { return s == ".namn" },
}

func provkalla(en string) Datakalla {
	m := fstest.MapFS{"prov.json": {Data: []byte(provfil)}}
	if en != "" {
		m["en/prov.json"] = &fstest.MapFile{Data: []byte(en)}
	}
	return Datakalla{Inbyggd: m}
}

func TestLasPaSvenska(t *testing.T) {
	var d provdata
	if _, err := provkalla("").Las("prov.json", "sv", provregler, &d); err != nil {
		t.Fatal(err)
	}
	if d.Sidan.Rubrik != "Djupet" || d.Sidan.Antal != 3 || len(d.Lista) != 2 {
		t.Fatalf("fel data: %+v", d)
	}
}

func TestOversattningLaggsOver(t *testing.T) {
	en := `{"sidan": {"halsa": "Hello {namn}"}, "lista": [{"id": "b", "namn": "The Owl"}]}`
	var d provdata
	kalla, err := provkalla(en).Las("prov.json", "en", provregler, &d)
	if err != nil {
		t.Fatal(err)
	}
	if d.Sidan.Halsa != "Hello {namn}" || d.Sidan.Rubrik != "Djupet" {
		t.Fatalf("fel texter: %+v", d.Sidan)
	}
	if d.Lista[1].Namn != "The Owl" || d.Lista[0].Namn != "Räven" || d.Lista[1].Typ != "mask" {
		t.Fatalf("fel lista: %+v", d.Lista)
	}
	if !strings.Contains(kalla, "en/prov.json") {
		t.Errorf("källan säger inte att översättningen lästes: %s", kalla)
	}
}

func TestOversattningFarInteAndraKod(t *testing.T) {
	fall := map[string]string{
		"ett tal":            `{"sidan": {"antal": 4}}`,
		"ett okänt fält":     `{"sidan": {"rubriken": "x"}}`,
		"ett okänt id":       `{"lista": [{"id": "c", "namn": "x"}]}`,
		"ett fält med kod":   `{"lista": [{"id": "a", "typ": "hatt"}]}`,
		"en ny platshållare": `{"sidan": {"halsa": "Hello {vem}"}}`,
		"trasig JSON":        `{"sidan": `,
	}
	for namn, en := range fall {
		var d provdata
		if _, err := provkalla(en).Las("prov.json", "en", provregler, &d); err == nil {
			t.Errorf("%s gick igenom", namn)
		}
	}
}

func TestRapportenRaknarTexterna(t *testing.T) {
	en := `{"sidan": {"halsa": "Hello {namn}"}}`
	rp, err := JamforOversattning([]byte(provfil), []byte(en), provregler)
	if err != nil {
		t.Fatal(err)
	}
	// rubrik, halsa och två namn i listan; namn-listan och typ räknas inte.
	if rp.Texter != 4 || rp.Klara != 1 {
		t.Fatalf("%d av %d", rp.Klara, rp.Texter)
	}
	if len(rp.Saknas) != 3 {
		t.Fatalf("saknas: %v", rp.Saknas)
	}
}

func TestStriktLasning(t *testing.T) {
	var d provdata
	err := AvkodaStrikt([]byte(`{"sidan": {"rubrk": "x"}}`), &d)
	if err == nil || !strings.Contains(err.Error(), "okänt fält") {
		t.Fatalf("ett felstavat fält gav %v", err)
	}
	err = AvkodaStrikt([]byte("{\n\"sidan\": {\n\"rubrik\": \"x\",\n}}"), &d)
	if err == nil || !strings.Contains(err.Error(), "rad 4") {
		t.Fatalf("ett syntaxfel gav %v", err)
	}
}

func TestMappenGarForeDenInbyggda(t *testing.T) {
	dir := t.TempDir()
	k := provkalla("")
	k.Mapp = dir
	raw, kalla, err := k.LasFil("prov.json")
	if err != nil || !strings.Contains(kalla, "inbyggd") || len(raw) == 0 {
		t.Fatalf("utan fil i mappen: %q %v", kalla, err)
	}
}

func TestKontroll(t *testing.T) {
	var k Kontroll
	if k.Resultat() != nil {
		t.Fatal("en tom kontroll gav fel")
	}
	k.Fel("namn.json", "för få förnamn (%d)", 3)
	err := k.Resultat()
	if err == nil || !strings.Contains(err.Error(), "namn.json: för få förnamn (3)") {
		t.Fatalf("fick %v", err)
	}
}

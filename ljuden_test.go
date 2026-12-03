package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"djupet/grund"
)

// TestLjudenSomSaknas: ett ljud som datan nämner men som saknas i
// ljuden.json, och ett recept som inte går att spela, märks när
// programmet startar (docs/ljudet.md).
func TestLjudenSomSaknas(t *testing.T) {
	d := provdata(t, "sv")
	var k grund.Kontroll
	d.kontrolleraLjuden(&k)
	if err := k.Resultat(); err != nil {
		t.Fatal(err)
	}
	delete(d.Ljuden.Ljud, "pip")
	r := d.Ljuden.Ljud["vas"]
	r.Delar = []Ljuddel{{Typ: "brus", Form: "allpass", Hz: 4200, Langd: 0.9, Styrka: 0.3}}
	d.Ljuden.Ljud["vas"] = r
	var k2 grund.Kontroll
	d.kontrolleraLjuden(&k2)
	err := k2.Resultat()
	if err == nil || !strings.Contains(err.Error(), `"pip"`) || !strings.Contains(err.Error(), "vas, del 1") {
		t.Fatalf("felen märktes inte: %v", err)
	}
}

// TestSpeletsLjudStarIListan: varje ljud koden låter vandraren höra
// (v.later) står i spelLjud, så att kontrollen ser att det finns.
func TestSpeletsLjudStarIListan(t *testing.T) {
	filer, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	later := regexp.MustCompile(`\.later\("([a-z_]+)"`)
	for _, f := range filer {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range later.FindAllStringSubmatch(string(b), -1) {
			if !slices.Contains(spelLjud, m[1]) {
				t.Errorf("%s: ljudet %q står inte i spelLjud", f, m[1])
			}
		}
	}
}

// TestVandrarenHorSinaSlag: hugget, hugget i ryggen och varelsen som dör hörs, och
// varelsens håll följer med (docs/ljudet.md).
func TestVandrarenHorSinaSlag(t *testing.T) {
	k, l, a, _ := provvandring(t)
	var e *varelse
	k.Gor(func() {
		sakerTraff(l)
		e = vidVandraren(t, l, 0, 1)
	})
	onska(t, a, k, "g:o")
	sorter := map[string]ljudvy{}
	for range 60 {
		takter(k, 1)
		k.Gor(func() {
			for _, lj := range l.vand.V[0].ljud {
				sorter[lj.Sort] = lj
			}
		})
		if gor(k, func() bool { return e.Liv <= 0 }) {
			break
		}
	}
	// Varelsen jagade inte, så slaget blev ett hugg i ryggen.
	for _, s := range []string{"hugg", "rygg", "dor"} {
		if _, ok := sorter[s]; !ok {
			t.Errorf("%s hördes inte (%v)", s, sorter)
		}
	}
	if lj := sorter["rygg"]; lj.DX != 1 || lj.DY != 0 {
		t.Errorf("träffen hördes från %d,%d och inte från öster", lj.DX, lj.DY)
	}
}

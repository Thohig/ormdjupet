package grund

// Kontrollen av datafilerna. Ett felstavat
// fält eller en hänvisning till något som inte finns ska synas när spelet
// startar, inte mitt i en omgång. Grunden läser JSON strikt och samlar
// felen; vad som är rätt bestämmer spelet.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// AvkodaStrikt läser JSON till v och nekar fält som inte finns i
// strukturen. Fält som börjar med _ är kommentarer och hoppas över.
func AvkodaStrikt(raw []byte, v any) error {
	var trad any
	if err := json.Unmarshal(raw, &trad); err != nil {
		return forklaraJSON(raw, err)
	}
	ren, err := json.Marshal(utanKommentarer(trad))
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(ren))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return forklaraJSON(nil, err)
	}
	return nil
}

// utanKommentarer tar bort alla fält som börjar med _.
func utanKommentarer(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, e := range t {
			if strings.HasPrefix(k, "_") {
				delete(t, k)
			} else {
				t[k] = utanKommentarer(e)
			}
		}
	case []any:
		for i, e := range t {
			t[i] = utanKommentarer(e)
		}
	}
	return v
}

// forklaraJSON gör JSON-felen begripliga, med rad där det går.
func forklaraJSON(raw []byte, err error) error {
	msg := err.Error()
	if falt, ok := strings.CutPrefix(msg, "json: unknown field "); ok {
		return fmt.Errorf("okänt fält %s (felstavat, eller på fel ställe?)", falt)
	}
	var syn *json.SyntaxError
	if errors.As(err, &syn) {
		return fmt.Errorf("rad %d: %s", radVid(raw, syn.Offset), msg)
	}
	var typ *json.UnmarshalTypeError
	if errors.As(err, &typ) {
		return fmt.Errorf("fältet %s har fel sorts värde (%s, inte %s)", typ.Field, typ.Value, typ.Type)
	}
	return err
}

func radVid(raw []byte, offset int64) int {
	offset = min(offset, int64(len(raw)))
	return bytes.Count(raw[:offset], []byte("\n")) + 1
}

// Kontroll samlar felen i datafilerna, så att alla syns på en gång.
type Kontroll struct {
	fel []string
}

// Fel lägger till ett fel i filen fil.
func (k *Kontroll) Fel(fil, format string, args ...any) {
	k.fel = append(k.fel, fil+": "+fmt.Sprintf(format, args...))
}

// Alla ger alla fel, i den ordning de hittades.
func (k *Kontroll) Alla() []string { return k.fel }

// Resultat ger ett fel med alla fel, eller nil när allt är i ordning.
func (k *Kontroll) Resultat() error {
	if len(k.fel) == 0 {
		return nil
	}
	return fmt.Errorf("fel i datafilerna:\n  %s", strings.Join(k.fel, "\n  "))
}

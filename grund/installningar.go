package grund

// Spelledarens inställningar sparas till nästa gång: i en fil när spelet
// körs med den lokala servern, och i skalets localStorage i webbläsaren
// (grund/wasm). Vilka inställningar som finns bestämmer spelet; grunden
// läser och skriver bara JSON.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Installningsfil ger filen där spelet app sparar sina inställningar, till
// exempel ~/Library/Application Support/Djupet/installningar.json. Tom när
// det inte finns någon sådan mapp.
func Installningsfil(app string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, app, "installningar.json")
}

// LasJSONFil läser filen till v. Saknas filen, eller är sokvag tom, står v
// kvar som den var.
func LasJSONFil(sokvag string, v any) error {
	if sokvag == "" {
		return nil
	}
	b, err := os.ReadFile(sokvag)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// SparaJSONFil skriver v till filen, hela på en gång, så att en halv fil
// aldrig blir kvar. Med sokvag tom sparas inget.
func SparaJSONFil(sokvag string, v any) error {
	if sokvag == "" {
		return nil
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(sokvag), 0o755); err != nil {
		return err
	}
	tmp := sokvag + ".ny"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, sokvag)
}

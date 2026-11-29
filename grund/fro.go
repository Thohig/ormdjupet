package grund

// Fröet: samma frö och samma önskemål ger samma
// omgång. Kvällen vet alltid vilket frö nästa omgång får, så att
// spelledaren kan se det, skriva in ett eget eller slumpa ett nytt.

import "math/rand/v2"

// MaxFro är det största fröet som går att skriva in.
const MaxFro = 999999999

// SlumpatFro ger ett slumpat frö, 1–MaxFro.
func SlumpatFro() uint64 {
	return 1 + rand.Uint64()%MaxFro
}

// Fro är omgångens frö och slumpen som följer av det.
type Fro struct {
	Nu    uint64     // den här omgångens frö, 0 innan den första
	Nasta uint64     // nästa omgångs frö
	Slump *rand.Rand // all slump i omgången
	pcg   *rand.PCG  // källan till Slump, som sparas i ögonblicksbilden
}

// NyttFro ger ett frö där den första omgången får forsta, eller ett
// slumpat när det är 0.
func NyttFro(forsta uint64) *Fro {
	if forsta == 0 || forsta > MaxFro {
		forsta = SlumpatFro()
	}
	f := &Fro{Nasta: forsta}
	f.satt(forsta)
	f.Nu = 0
	return f
}

func (f *Fro) satt(fro uint64) {
	f.Nu = fro
	f.pcg = rand.NewPCG(fro, fro^0x9e3779b97f4a7c15)
	f.Slump = rand.New(f.pcg)
}

// Borja tar nästa frö när en omgång börjar och slumpar ett nytt till
// omgången efter.
func (f *Fro) Borja() {
	fro := f.Nasta
	f.Nasta = SlumpatFro()
	f.satt(fro)
}

// SattNasta sätter fröet nästa omgång får, eller slumpar ett nytt när fro
// är 0. Ett frö över MaxFro ger false.
func (f *Fro) SattNasta(fro uint64) bool {
	if fro > MaxFro {
		return false
	}
	if fro == 0 {
		fro = SlumpatFro()
	}
	f.Nasta = fro
	return true
}

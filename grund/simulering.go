package grund

// Simuleringen kör omgångar med bara AI-spelare, med takterna direkt efter
// varandra utan klocka, för att se hur siffrorna i spelets data verkar. Varje omgång får
// en egen kväll och ett frö i följd, så samma anrop ger samma utfall.

import "fmt"

// Simulera kör antal omgångar med ai AI-spelare. nytt ger ett nytt spel
// för varje omgång. efter får varje kväll när omgången är slut, så att
// spelet kan räkna hur det gick. fro är den första omgångens frö.
func Simulera(nytt func() Spel, r Regler, antal, ai int, fro uint64, efter func(nr int, k *Kvall)) error {
	if fro == 0 {
		fro = SlumpatFro()
	}
	r.UtanKlocka = true
	for i := 0; i < antal; i++ {
		k := NyKvall(nytt(), r, 1+(fro-1+uint64(i))%MaxFro)
		var err error
		k.Gor(func() {
			k.SattAI(ai)
			err = k.StartaOmgang()
			for err == nil && k.Fas() == FasOmgang && !k.Pausad() {
				k.TaktNu()
			}
			if err == nil && k.Fas() != FasSlut {
				err = fmt.Errorf("omgången stannade i fasen %s", k.Fas())
			}
			if err == nil {
				err = k.Fel()
			}
		})
		if err != nil {
			return fmt.Errorf("omgång %d (frö %d): %w", i+1, k.Fro.Nu, err)
		}
		if efter != nil {
			k.Gor(func() { efter(i, k) })
		}
	}
	return nil
}

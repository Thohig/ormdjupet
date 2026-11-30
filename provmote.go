package main

// Provet av mötet (verktyg/motesprov.mjs): med -provmote ställs den andra
// vandraren när ni går ner, så att mötet och krönikan kan provas i
// webbläsaren på en minut i stället för att vänta på att två vandrare
// hittar varandra. Bara med den lokala servern.
//
// Den andra står nära den första men bakom en mur, så att de inte ser
// varandra från början.
//
//   - mote: den andras ingång är rutan bredvid den första. Går hen dit
//     möts de, kan ge varandra något och kan gå upp där. Den första får
//     guld och ett föremål att ge.
//   - nara: den andras ingång är rutan hen står på, så att de kan gå upp
//     utan att någonsin se varandra.
//   - viskning: den andra står som i nara men dör när ni går ner, med
//     sitt guld i en hög, så att den första kan gå dit och få viskningen
//     (lobby.go).

// provmote ställer den andra vandraren efter sorten.
func (w *vandring) provmote(sort string) {
	a, b := w.V[0], w.V[1]
	if a == nil || b == nil {
		return
	}
	dj := w.djup
	har := [2]int{a.X, a.Y}
	// Den närmaste rutan man kan stå på som muren skymmer.
	ruta, bast := [2]int{}, 1<<30
	for y := a.Y - 9; y <= a.Y+9; y++ {
		for x := a.X - 9; x <= a.X+9; x++ {
			p := [2]int{x, y}
			if d := avstand(har, p); d >= 3 && d < bast && dj.Gangbar(x, y) && !dj.fritt(har, p) {
				ruta, bast = p, d
			}
		}
	}
	if bast == 1<<30 {
		return
	}
	b.X, b.Y, b.FranX, b.FranY, b.Ingang = ruta[0], ruta[1], ruta[0], ruta[1], ruta
	if sort == "viskning" {
		b.Guld += 15
	}
	if sort == "mote" {
		// Rutan bredvid den första som ligger närmast vägen från den andra,
		// så att den andra inte behöver gå förbi den första och byta plats.
		langd := 1 << 30
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			p := [2]int{a.X + d[0], a.Y + d[1]}
			if !dj.Gangbar(p[0], p[1]) {
				continue
			}
			if vag, ok := dj.vagenUndvik(ruta, p, func(q [2]int) bool { return q == har }); ok && len(vag) < langd {
				b.Ingang, langd = p, len(vag)
			}
		}
		a.Guld += 30
		a.Ryggsack = append(a.Ryggsack, w.nyttForemal("kortsvard"))
		// En fackla att ge också (docs/losa-tradar-2.md).
		a.Facklor = max(a.Facklor, 1)
		b.Facklor = 0
	}
}

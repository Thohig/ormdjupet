package main

// Kartverktyget (go run . -karta karta.png): djupet runt ingångarna som en
// bild, för att se vad ett frö ger utan att spela (docs/generatorn.md).
// Varje ruta är några bildpunkter; salar och grottor har lite olika golv,
// rämnan är ett rött streck och korsningarna har sin egen färg.

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

// kartfarger är rutornas färger på kartbilden.
var kartfarger = map[byte]color.RGBA{
	rutaVagg:   {28, 24, 34, 255},
	rutaTrappa: {240, 213, 142, 255},
	rutaRas:    {150, 100, 60, 255},
	rutaGaller: {90, 150, 220, 255},
	rutaDold:   {120, 70, 140, 255},
}

var (
	golvSalar    = color.RGBA{120, 112, 100, 255}
	golvGrottor  = color.RGBA{92, 104, 96, 255}
	ramnansFarg  = color.RGBA{200, 60, 60, 255}
	kantFarg     = color.RGBA{44, 38, 52, 255}
	facklansFarg = color.RGBA{255, 190, 80, 255}
)

// kartomrade ger chunkarna kartan visar: två kolumner utanför ingångarna
// och rader rader åt varje håll från dem.
func (dj *Djup) kartomrade(rader int) (cx0, cy0, cx1, cy1 int) {
	return dj.ingangX[0] - 2, -rader, dj.ingangX[1] + 2, rader
}

// ritaKarta skriver kartbilden som PNG, med punkter bildpunkter per ruta.
func ritaKarta(dj *Djup, w io.Writer, rader, punkter int) error {
	cx0, cy0, cx1, cy1 := dj.kartomrade(rader)
	n := dj.n
	bredd, hojd := (cx1-cx0+1)*n*punkter, (cy1-cy0+1)*n*punkter
	bild := image.NewRGBA(image.Rect(0, 0, bredd, hojd))
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			c := dj.Chunk(cx, cy)
			golv := golvSalar
			if c.Sort == sortGrottor {
				golv = golvGrottor
			}
			for y := range n {
				for x := range n {
					f, ok := kartfarger[c.Rutor[y*n+x]]
					if !ok {
						f = golv
					}
					// Chunkarnas kanter syns svagt, så att de går att räkna.
					if f == kartfarger[rutaVagg] && (x == 0 || y == 0) {
						f = kantFarg
					}
					px, py := ((cx-cx0)*n+x)*punkter, ((cy-cy0)*n+y)*punkter
					for dy := range punkter {
						for dx := range punkter {
							bild.SetRGBA(px+dx, py+dy, f)
						}
					}
				}
			}
		}
	}
	// Facklorna, som en gul prick på muren.
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			for _, f := range dj.Chunk(cx, cy).Facklor {
				px, py := ((cx-cx0)*n+f[0])*punkter, ((cy-cy0)*n+f[1])*punkter
				for d := range punkter {
					bild.SetRGBA(px+d, py+punkter/2, facklansFarg)
					bild.SetRGBA(px+punkter/2, py+d, facklansFarg)
				}
			}
		}
	}

	// Rämnan, utom där en korsning går över.
	rx := (dj.ramna - cx0) * n * punkter
	for py := range hojd {
		cy := cy0 + py/(n*punkter)
		k := dj.korsning(cy)
		yi := (py / punkter) % n
		if k.finns && yi == k.y {
			continue
		}
		bild.SetRGBA(rx, py, ramnansFarg)
		bild.SetRGBA(rx-1, py, ramnansFarg)
	}
	return png.Encode(w, bild)
}

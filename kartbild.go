package main

// Kartverktyget (go run . -karta karta.png): djupet runt ingångarna som en
// bild, för att se vad ett frö ger utan att spela (docs/generatorn.md).
// Varje ruta är några bildpunkter; golvet har temats färg (kartan.json),
// och de stängda portarna har sin egen.

import (
	"fmt"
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
	rutaGrunt:  {72, 112, 132, 255},
	rutaDjupt:  {36, 62, 92, 255},
	rutaKlyfta: {200, 70, 60, 255},
}

var (
	golvAnnars   = color.RGBA{120, 112, 100, 255}
	kantFarg     = color.RGBA{44, 38, 52, 255}
	facklansFarg = color.RGBA{255, 190, 80, 255}
)

// kartomrade ger chunkarna kartan visar: två kolumner utanför ingångarna
// och rader rader åt varje håll från dem.
// uppgangFarg är vägarna upp på bilden.
var uppgangFarg = color.RGBA{236, 240, 250, 255}

func (dj *Djup) kartomrade(rader int) (cx0, cy0, cx1, cy1 int) {
	return dj.ingangX[0] - 2, min(dj.ingangY[0], dj.ingangY[1]) - rader, dj.ingangX[1] + 2, max(dj.ingangY[0], dj.ingangY[1]) + rader
}

// golvfarger ger golvets färg för varje tema ur kartan.json, lite mörkare.
func golvfarger(k *Kartdata) map[string]color.RGBA {
	ut := map[string]color.RGBA{}
	for id, t := range k.Farger.Teman {
		var r, g, b uint8
		if _, err := fmt.Sscanf(t["golv"], "#%02x%02x%02x", &r, &g, &b); err == nil {
			ut[id] = color.RGBA{uint8(float64(r) * 0.8), uint8(float64(g) * 0.8), uint8(float64(b) * 0.8), 255}
		}
	}
	return ut
}

// ritaKarta skriver kartbilden som PNG, med punkter bildpunkter per ruta
// och golvet i temanas färger.
func ritaKarta(dj *Djup, w io.Writer, rader, punkter int, golvfarg map[string]color.RGBA) error {
	cx0, cy0, cx1, cy1 := dj.kartomrade(rader)
	n := dj.n
	bredd, hojd := (cx1-cx0+1)*n*punkter, (cy1-cy0+1)*n*punkter
	bild := image.NewRGBA(image.Rect(0, 0, bredd, hojd))
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			c := dj.Chunk(cx, cy)
			golv, ok := golvfarg[c.Tema]
			if !ok {
				golv = golvAnnars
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
	// Vägarna upp, som en ljus ruta med en ram (uppgangar.go).
	for cy := cy0; cy <= cy1; cy++ {
		for cx := cx0; cx <= cx1; cx++ {
			u := dj.Chunk(cx, cy).Uppgang
			if u == nil {
				continue
			}
			px, py := ((cx-cx0)*n+u.X-1)*punkter, ((cy-cy0)*n+u.Y-1)*punkter
			for dy := range 3 * punkter {
				for dx := range 3 * punkter {
					kant := dx == 0 || dy == 0 || dx == 3*punkter-1 || dy == 3*punkter-1
					if kant || dx >= punkter && dx < 2*punkter && dy >= punkter && dy < 2*punkter {
						bild.SetRGBA(px+dx, py+dy, uppgangFarg)
					}
				}
			}
		}
	}

	return png.Encode(w, bild)
}

package main

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

var (
	sampleOnce sync.Once
	sampleBmp  *ui.Bitmap
)

// getSamplePortraitBitmap generates a crisp dramatic monochrome-lit studio bust
// silhouette purely procedurally so Storybook has zero external image dependencies
// while demonstrating that vfx.Image stylization works dynamically on any *ui.Bitmap.
func getSamplePortraitBitmap() *ui.Bitmap {
	sampleOnce.Do(func() {
		const w, h = 240, 280
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			fy := float64(y) / float64(h)
			for x := 0; x < w; x++ {
				fx := float64(x) / float64(w)
				// Subtle studio spotlight backdrop.
				dx := (fx - 0.5) * 1.6
				dy := (fy - 0.42) * 1.3
				lum := math.Max(0.03, 0.28-0.38*math.Sqrt(dx*dx+dy*dy))

				// Dramatic side-lit head & shoulders silhouette.
				hx := (fx - 0.50) / 0.20
				hy := (fy - 0.36) / 0.23
				hd := hx*hx + hy*hy
				if hd <= 1.0 {
					nz := math.Sqrt(1.0 - hd)
					// Strong Rembrandt key light from upper-right.
					dot := math.Max(0, hx*0.58-hy*0.36+nz*0.72)
					lum = 0.08 + 0.88*math.Pow(dot, 1.35)
					// Subtle eye socket shading for sculpted editorial depth.
					el := math.Pow((fx-0.43)/0.045, 2) + math.Pow((fy-0.34)/0.025, 2)
					er := math.Pow((fx-0.57)/0.045, 2) + math.Pow((fy-0.34)/0.025, 2)
					if el < 1.0 || er < 1.0 {
						lum *= 0.28
					}
					// Subtle brow ridge & nose bridge highlight.
					nb := math.Pow((fx-0.50)/0.022, 2) + math.Pow((fy-0.39)/0.065, 2)
					if nb < 1.0 {
						lum = math.Min(1.0, lum+0.25*(1.0-nb))
					}
				}

				// Shoulders & lapels.
				sx := (fx - 0.50) / 0.42
				sy := (fy - 0.88) / 0.36
				if fy > 0.56 && sx*sx+sy*sy <= 1.0 {
					nz := math.Sqrt(math.Max(0, 1.0-(sx*sx+sy*sy)))
					dot := math.Max(0, sx*0.55-sy*0.18+nz*0.65)
					sl := 0.06 + 0.62*dot
					// Clean dark collar V cutout.
					if math.Abs(fx-0.50) < (0.14 - (fy-0.56)*0.28) {
						sl = 0.82
					}
					lum = sl
				}

				v := uint8(math.Max(0, math.Min(255, lum*255)))
				img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
			}
		}
		sampleBmp = ui.NewBitmap(img)
	})
	return sampleBmp
}

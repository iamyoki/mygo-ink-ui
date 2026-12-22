package vfx

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestVFXComponentsRender(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 16), G: uint8(y * 16), B: 180, A: 255})
		}
	}
	bmp := ui.NewBitmap(img)
	ink := ui.RGB(20, 20, 20)
	paper := ui.RGB(245, 245, 242)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Gap(8).Padding(12).Children(func() {
			Texture(c, nil, TextureProps{Variant: TextureHalftone, Color: ink, Density: 0.25}).Size(80, 40)
			Texture(c, nil, TextureProps{Variant: TextureFused, Color: ink, Density: 0.45}).Size(80, 40)
			Texture(c, nil, TextureProps{Variant: TextureDotField, Color: ink}).Size(80, 40)
			Shadow(c, func() {
				ui.Text(c, "Shadow")
			}, ShadowProps{
				Variant:     ShadowBloom,
				OffsetY:     4,
				Spread:      10,
				Color:       ui.RGBA(0, 0, 0, 0.3),
				Fill:        paper,
				BorderColor: ink,
				BorderWidth: 1.5,
			}).Size(80, 36)
			Gradient(c, nil, GradientProps{Mode: GradientLinearRight, ColorA: paper, ColorB: ink, Levels: 6}).Size(80, 36)
			Image(c, bmp, ImageProps{Mode: StylizeBayer, Strength: 1, Levels: 4, Saturation: 0, Contrast: 1.2, PaperColor: paper, InkColor: ink}).Size(48, 48)
			Filter(c, func() {
				ui.Text(c, "Filtered")
			}, FilterProps{Mode: StylizeBayer, Strength: 0.8, Levels: 3, Saturation: 0, Contrast: 1.2, DarkColor: ink, LightColor: paper})
		})
	}, 320, 480)
	tt.Frame()
}

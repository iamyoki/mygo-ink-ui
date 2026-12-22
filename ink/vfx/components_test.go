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
				Variant:     ShadowHalftone,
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
			}, FilterProps{Mode: StylizeBayer, Strength: 0.8, Levels: 3, Desaturate: true, Contrast: 1.2, DarkColor: ink, LightColor: paper})
		})
	}, 320, 480)
	tt.Frame()
}

func TestFilterZeroValueIsNoOpAndDesaturateWorks(t *testing.T) {
	blue := ui.RGB(30, 80, 220)
	sample := func(props FilterProps) color.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			Filter(c, func() {
				ui.Box(c).Size(40, 40).Background(blue)
			}, props)
		}, 60, 60)
		tt.Frame()
		return tt.Image().RGBAAt(20, 20)
	}

	raw := sample(FilterProps{})
	if int(raw.B)-int(raw.R) < 100 {
		t.Fatalf("FilterProps{} should be a no-op and preserve blue, got %+v", raw)
	}

	mono := sample(FilterProps{Desaturate: true})
	diff := int(mono.B) - int(mono.R)
	if diff < 0 {
		diff = -diff
	}
	if diff > 8 {
		t.Fatalf("FilterProps{Desaturate: true} should desaturate blue, got %+v", mono)
	}
}

func TestImageThresholdSuppressesLowToneBackground(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			v := uint8(70)
			if x >= 32 {
				v = 255
			}
			img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	bmp := ui.NewBitmap(img)
	ink := ui.RGB(240, 240, 240)
	paper := ui.RGB(10, 10, 10)
	tt := ui.NewTester(func(c *ui.Context) {
		Image(c, bmp, ImageProps{
			Mode: StylizeHalftone, HalftoneStyle: HalftoneLattice, CellSize: 2,
			Strength: 1, Levels: 4, Saturation: 0, Contrast: 1, Threshold: 0.5,
			PaperColor: paper, InkColor: ink,
		}).Size(64, 64)
	}, 64, 64)
	tt.Frame()
	out := tt.Image()
	var leftBright, rightBright int
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if x >= 28 && x <= 36 {
				continue
			}
			r, _, _, _ := out.RGBAAt(x, y).RGBA()
			if r>>8 > 60 {
				if x < 28 {
					leftBright++
				} else {
					rightBright++
				}
			}
		}
	}
	if leftBright != 0 {
		t.Fatalf("Threshold 0.5 should suppress low-tone background dots, got %d bright pixels", leftBright)
	}
	if rightBright == 0 {
		t.Fatal("Threshold should keep bright subject dots")
	}
}

func TestImageZeroStrengthDefaultsToFullStylize(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 30, G: 80, B: 220, A: 255})
		}
	}
	bmp := ui.NewBitmap(img)
	ink := ui.RGB(20, 20, 20)
	paper := ui.RGB(245, 245, 242)

	tt := ui.NewTester(func(c *ui.Context) {
		Image(c, bmp, ImageProps{Mode: StylizeBayer, Levels: 2, Saturation: 0, PaperColor: paper, InkColor: ink}).Size(32, 32)
	}, 40, 40)
	tt.Frame()
	px := tt.Image().RGBAAt(16, 16)
	diff := int(px.B) - int(px.R)
	if diff < 0 {
		diff = -diff
	}
	if diff > 10 {
		t.Fatalf("expected Strength omitted to default to 1.0 and stylize image, got %+v", px)
	}
}

func TestAngleZeroIsOrthogonal(t *testing.T) {
	_, _, _, rad := normalizeStylizeParams(1.5, 4, 1, 0)
	if rad != 0 {
		t.Fatalf("AngleDeg 0 should stay orthogonal, got rad=%v", rad)
	}
}

func TestTextureDotFieldCoversFullArea(t *testing.T) {
	ink := ui.RGB(10, 10, 10)
	paper := ui.RGB(255, 255, 255)
	countDark := func(density, seed float32) (top, bottom int) {
		tt := ui.NewTester(func(c *ui.Context) {
			Texture(c, nil, TextureProps{
				Variant: TextureDotField, Color: ink, Density: density, CellSize: 2, Seed: seed, Background: paper,
			}).Size(80, 80)
		}, 80, 80)
		tt.Frame()
		img := tt.Image()
		for y := 0; y < 80; y++ {
			for x := 0; x < 80; x++ {
				r, _, _, _ := img.RGBAAt(x, y).RGBA()
				if r>>8 < 160 {
					if y < 26 {
						top++
					} else if y >= 54 {
						bottom++
					}
				}
			}
		}
		return top, bottom
	}
	top, bottom := countDark(0.35, 7)
	if top == 0 || bottom == 0 {
		t.Fatalf("DotField must scatter dots across the whole area, got top=%d bottom=%d", top, bottom)
	}
	sparseTop, _ := countDark(0.08, 7)
	if sparseTop >= top {
		t.Fatalf("lower Density should scatter fewer dots: dense=%d sparse=%d", top, sparseTop)
	}
}

func TestShadowBayerCastsAroundSidesAndBlurExtends(t *testing.T) {
	ink := ui.RGBA(0, 0, 0, 0.9)
	darkAt := func(props ShadowProps) int {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(40).Background(ui.RGB(255, 255, 255)).Children(func() {
				Shadow(c, nil, props).Size(80, 40)
			})
		}, 180, 160)
		tt.Frame()
		img := tt.Image()
		sum := 0
		for y := 50; y < 70; y++ {
			for x := 26; x < 38; x++ {
				r, _, _, _ := img.RGBAAt(x, y).RGBA()
				sum += 255 - int(r>>8)
			}
		}
		return sum
	}
	base := ShadowProps{
		Variant: ShadowBayer, OffsetY: 8, Density: 0.9, CellSize: 1.2,
		Color: ink, Fill: ui.RGB(255, 255, 255),
	}
	base.Blur = 12
	side := darkAt(base)
	if side == 0 {
		t.Fatal("ShadowBayer should cast visible shadow left/right of the card")
	}
	base.Blur = 3
	tight := darkAt(base)
	if side <= tight {
		t.Fatalf("larger Blur should extend the shadow further: blur12=%d blur3=%d", side, tight)
	}
}

func TestShadowOpacityScalesShadow(t *testing.T) {
	ink := ui.RGBA(0, 0, 0, 0.8)
	sample := func(opacity float32) int {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Background(ui.RGB(255, 255, 255)).Children(func() {
				Shadow(c, nil, ShadowProps{
					Variant:  ShadowHalftone,
					OffsetY:  8,
					Spread:   10,
					Density:  0.9,
					CellSize: 1.5,
					Color:    ink,
					Opacity:  opacity,
				}).Size(80, 40)
			})
		}, 120, 120)
		tt.Frame()
		img := tt.Image()
		sum := 0
		for y := 0; y < 120; y++ {
			for x := 0; x < 120; x++ {
				r, _, _, _ := img.RGBAAt(x, y).RGBA()
				sum += int(r >> 8)
			}
		}
		return sum
	}
	full := sample(1)
	half := sample(0.5)
	if full >= half {
		t.Fatalf("expected opacity 0.5 to lighten shadow: full=%d half=%d", full, half)
	}
	if half >= 120*120*255 {
		t.Fatalf("expected half-opacity shadow to still darken pixels, got sum=%d", half)
	}
}

func TestSharedCoreVariantsRender(t *testing.T) {
	ink := ui.RGB(20, 20, 20)
	paper := ui.RGB(245, 245, 242)
	for _, style := range []HalftoneStyle{HalftoneLattice, HalftoneFused, HalftoneStipple} {
		st := style
		for _, mode := range []GradientMode{GradientLinearRight, GradientLinearDown, GradientLinearDiagonal, GradientRadial} {
			md := mode
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Gap(8).Padding(8).Children(func() {
					Gradient(c, nil, GradientProps{
						Mode: md, Effect: StylizeHalftone, ColorA: paper, ColorB: ink,
						CellSize: 1.5, Levels: 6, HalftoneStyle: st, AngleDeg: 10, Jitter: 0.2, Seed: 7,
					}).Size(80, 36)
					Texture(c, nil, TextureProps{Variant: TextureSurface, Color: ink, GrainAmount: 0.06, Background: paper}).Size(80, 24)
					Texture(c, nil, TextureProps{Variant: TextureRisograph, Color: ink, GrainAmount: 0.06, Background: paper}).Size(80, 24)
					Filter(c, func() {
						ui.Text(c, "可读中文")
					}, FilterProps{
						Mode: StylizeHalftone, HalftoneStyle: st, Jitter: 0.5, Seed: 7,
						CellSize: 1.5, Strength: 0.72, Levels: 4, Contrast: 1.1,
						DarkColor: ink, LightColor: paper,
					})
				})
			}, 200, 260)
			tt.Frame()
		}
	}
}

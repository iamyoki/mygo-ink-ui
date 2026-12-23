package data

import (
	"image"
	"image/color"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestAvatarInitialsVariantIgnoresSeedAndImage(t *testing.T) {
	tok := theme.LightPaper()
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		http.Error(w, "should not be called", http.StatusInternalServerError)
	}))
	defer srv.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{
				Variant:         AvatarInitials,
				Seed:            "ada",
				DiceBearBaseURL: srv.URL,
				Size:            40,
			})
			Avatar(c, "Grace Hopper", AvatarProps{
				Variant:         AvatarInitials,
				Seed:            "grace",
				DiceBearBaseURL: srv.URL,
				Size:            40,
			})
		})
	}, 200, 160)
	tt.Frame()
	time.Sleep(40 * time.Millisecond)
	tt.Frame()

	if !tt.HasText("AL") || !tt.HasText("GH") {
		t.Fatalf("expected initials AL and GH, got %v", tt.Texts())
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 0 {
		t.Fatalf("AvatarInitials should not request DiceBear, got %d requests", requests)
	}
}

func TestAvatarDiceBearVariantUsesNameAsSeed(t *testing.T) {
	tok := theme.LightPaper()
	var mu sync.Mutex
	seeds := []string{}
	styles := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seeds = append(seeds, r.URL.Query().Get("seed"))
		styles = append(styles, r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "image/svg+xml")
		io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="#00ff00"/></svg>`)
	}))
	defer srv.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{
				Variant:         AvatarDiceBear,
				Seed:            "",
				DiceBearStyle:   "bottts",
				DiceBearBaseURL: srv.URL,
				Size:            40,
			})
		})
	}, 160, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !ok {
		t.Fatal("missing accessible avatar")
	}
	waitForPixelColor(t, tt, int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y+info.Bounds.H/2), color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff})

	mu.Lock()
	defer mu.Unlock()
	if len(seeds) != 1 || seeds[0] != "Ada Lovelace" {
		t.Fatalf("expected seed to fall back to name, got %v", seeds)
	}
	if len(styles) != 1 || styles[0] != "/bottts/svg" {
		t.Fatalf("expected bottts style path, got %v", styles)
	}
}

func TestRegisterAvatarSVGResolvesOffline(t *testing.T) {
	tok := theme.LightPaper()
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="#2a9d8f"/></svg>`)
	if err := RegisterAvatarSVG("", "lorelei", "offline-register-seed", svg); err != nil {
		t.Fatalf("RegisterAvatarSVG: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{
				Variant:       AvatarDiceBear,
				Seed:          "offline-register-seed",
				DiceBearStyle: "lorelei",
				Size:          40,
			})
		})
	}, 160, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !ok {
		t.Fatal("missing accessible avatar")
	}
	if got := pixelColor(tt, int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y+info.Bounds.H/2)); got != (color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}) {
		t.Fatalf("preloaded avatar center = %+v, want registered SVG fill", got)
	}
	if err := RegisterAvatarSVG("", "lorelei", "bad-svg", []byte("not svg")); err == nil {
		t.Fatal("RegisterAvatarSVG should reject invalid SVG data")
	}
}

func TestAvatarShapeSquareAndCircle(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff})
		}
	}
	bmp := ui.NewBitmap(img)

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			ui.Box(c).Background(pal.Background).Padding(8).Children(func() {
				Avatar(c, "Square", AvatarProps{Variant: AvatarAuto, Image: bmp, Shape: AvatarSquare, Size: 40})
			})
			ui.Box(c).Background(pal.Background).Padding(8).Children(func() {
				Avatar(c, "Circle", AvatarProps{Variant: AvatarAuto, Image: bmp, Shape: AvatarCircle, Size: 40})
			})
		})
	}, 180, 220)
	tt.Frame()

	check := func(name string, shape AvatarShape, cornerBackground bool) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleImage, name)
		if !ok {
			t.Fatalf("missing accessible avatar %q", name)
		}
		cx := int(info.Bounds.X + info.Bounds.W/2)
		cy := int(info.Bounds.Y + info.Bounds.H/2)
		if got := pixelColor(tt, cx, cy); got != (color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}) {
			t.Fatalf("%s center = %+v, want image fill", name, got)
		}
		// (3,3) is inside a sharp square but outside a circle of radius 20.
		px, py := int(info.Bounds.X)+3, int(info.Bounds.Y)+3
		got := pixelColor(tt, px, py)
		cornerIsBg := got == color.RGBA{R: uint8(pal.Background.R), G: uint8(pal.Background.G), B: uint8(pal.Background.B), A: uint8(pal.Background.A)}
		if cornerBackground && !cornerIsBg {
			t.Fatalf("%s corner = %+v, want Background %+v", name, got, pal.Background)
		}
		if !cornerBackground {
			if got != (color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}) {
				t.Fatalf("%s corner = %+v, want image fill", name, got)
			}
		}
	}
	check("Square", AvatarSquare, false)
	check("Circle", AvatarCircle, true)
}

func TestDiceBearStylesIncludesDefault(t *testing.T) {
	styles := DiceBearStyles()
	if len(styles) < 3 {
		t.Fatalf("expected multiple DiceBear styles, got %v", styles)
	}
	found := false
	for _, s := range styles {
		if s == DefaultDiceBearStyle {
			found = true
		}
	}
	if !found {
		t.Fatalf("DiceBearStyles should include default style %q, got %v", DefaultDiceBearStyle, styles)
	}
}

package data

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestAvatarInitialsFallbackAndAccessibility(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{Size: 40})
			Avatar(c, "Grace Brewster Hopper", AvatarProps{Size: 56})
			Avatar(c, "", AvatarProps{Size: 24})
		})
	}, 240, 200)
	tt.Frame()

	if !tt.HasText("AL") {
		t.Fatalf("expected initials AL, got %v", tt.Texts())
	}
	if !tt.HasText("GH") {
		t.Fatalf("expected initials GH, got %v", tt.Texts())
	}
	if !tt.HasText("?") {
		t.Fatalf("expected empty-name placeholder ?, got %v", tt.Texts())
	}

	info, ok := tt.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !ok {
		t.Fatal("expected accessible RoleImage labeled Ada Lovelace")
	}
	if info.Bounds.W != 40 || info.Bounds.H != 40 {
		t.Fatalf("expected 40x40 avatar bounds, got %+v", info.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Grace Brewster Hopper"); !ok {
		t.Fatal("expected accessible RoleImage for Grace Brewster Hopper")
	}
}

func TestAvatarImageTakesPriorityOverSeed(t *testing.T) {
	tok := theme.LightPaper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff})
		}
	}
	bmp := ui.NewBitmap(img)

	var requests int
	var requestsMu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestsMu.Lock()
		requests++
		requestsMu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{
				Image:           bmp,
				Seed:            "ada",
				DiceBearBaseURL: srv.URL,
				Size:            40,
			})
		})
	}, 120, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !ok {
		t.Fatal("expected accessible RoleImage labeled Ada Lovelace")
	}
	cx := int(info.Bounds.X + info.Bounds.W/2)
	cy := int(info.Bounds.Y + info.Bounds.H/2)
	assertPixelColor(t, tt, cx, cy, color.RGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff})
	time.Sleep(30 * time.Millisecond)
	requestsMu.Lock()
	defer requestsMu.Unlock()
	if requests != 0 {
		t.Fatalf("expected Image to take priority over Seed without HTTP requests, got %d", requests)
	}
}

func TestAvatarDiceBearFetchesAsyncAndCaches(t *testing.T) {
	tok := theme.LightPaper()
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var blockOnce sync.Once
	var mu sync.Mutex
	requestSeeds := map[string]int{}
	styles := map[string]int{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seed := r.URL.Query().Get("seed")
		mu.Lock()
		requestSeeds[seed]++
		styles[r.URL.Path]++
		mu.Unlock()

		// Every request waits until the test releases it so all avatars show
		// their initials while the fetches are in flight, regardless of which
		// seed's goroutine reaches the server first.
		blockOnce.Do(func() { close(started) })
		<-release

		fill := "#00ff00"
		if seed == "grace" {
			fill = "#0000ff"
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="`+fill+`"/></svg>`)
	}))
	defer func() {
		unblock()
		srv.Close()
	}()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			Avatar(c, "Ada Lovelace", AvatarProps{Seed: "Ada Lovelace / 01", DiceBearBaseURL: srv.URL, Size: 40})
			Avatar(c, "Copy Cat", AvatarProps{Seed: "Ada Lovelace / 01", DiceBearBaseURL: srv.URL, Size: 40})
			Avatar(c, "Grace Hopper", AvatarProps{Seed: "grace", DiceBearBaseURL: srv.URL, Size: 40})
		})
	}, 240, 200)
	tt.Frame()

	// Fetch is in flight: the UI thread built the frame and shows initials.
	if !tt.HasText("AL") || !tt.HasText("CC") || !tt.HasText("GH") {
		t.Fatalf("expected initials while DiceBear loads, got %v", tt.Texts())
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("expected DiceBear HTTP request to start asynchronously")
	}
	unblock()

	for _, want := range []struct {
		name string
		col  color.RGBA
	}{
		{"Ada Lovelace", color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}},
		{"Copy Cat", color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}},
		{"Grace Hopper", color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff}},
	} {
		info, ok := tt.AccessByRole(ui.RoleImage, want.name)
		if !ok {
			t.Fatalf("missing accessible avatar %q", want.name)
		}
		waitForPixelColor(t, tt, int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y+info.Bounds.H/2), want.col)
	}

	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	mu.Lock()
	defer mu.Unlock()
	if requestSeeds["Ada Lovelace / 01"] != 1 {
		t.Fatalf("expected one shared request for duplicate seed URL, got %d", requestSeeds["Ada Lovelace / 01"])
	}
	if requestSeeds["grace"] != 1 {
		t.Fatalf("expected one request for grace seed, got %d", requestSeeds["grace"])
	}
	if styles["/lorelei/svg"] != 2 {
		t.Fatalf("expected default lorelei SVG paths, got %v", styles)
	}
}

func TestAvatarDiceBearSVGParseFailureFallsBackToPNG(t *testing.T) {
	tok := theme.LightPaper()
	var mu sync.Mutex
	counts := map[string]int{}
	var seedSeen string

	pngData := solidPNG(t, color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		counts[r.URL.Path]++
		seedSeen = r.URL.Query().Get("seed")
		mu.Unlock()
		switch strings.TrimPrefix(r.URL.Path, "/") {
		case "lorelei/svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			io.WriteString(w, "not an svg document")
		case "lorelei/png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(pngData)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Avatar(c, "Grace Hopper", AvatarProps{Seed: "grace hopper", DiceBearBaseURL: srv.URL, Size: 40})
		})
	}, 120, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleImage, "Grace Hopper")
	if !ok {
		t.Fatal("missing accessible Grace Hopper avatar")
	}
	waitForPixelColor(t, tt, int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y+info.Bounds.H/2), color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff})
	for i := 0; i < 3; i++ {
		tt.Frame()
	}

	mu.Lock()
	defer mu.Unlock()
	if counts["/lorelei/svg"] != 1 || counts["/lorelei/png"] != 1 {
		t.Fatalf("expected one SVG attempt and one PNG fallback, got %v", counts)
	}
	if seedSeen != "grace hopper" {
		t.Fatalf("expected decoded seed %q, got %q", "grace hopper", seedSeen)
	}
}

func TestAvatarDiceBearFailureFallsBackToInitials(t *testing.T) {
	tok := theme.LightPaper()

	t.Run("404", func(t *testing.T) {
		var mu sync.Mutex
		count := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			count++
			mu.Unlock()
			http.NotFound(w, r)
		}))
		defer srv.Close()

		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
				Avatar(c, "Ada Lovelace", AvatarProps{Seed: "ada", DiceBearBaseURL: srv.URL, Size: 40})
				Avatar(c, "", AvatarProps{Seed: "empty", DiceBearBaseURL: srv.URL, Size: 40})
			})
		}, 160, 140)
		tt.Frame()
		waitForRequests(t, &mu, &count, 2)
		time.Sleep(40 * time.Millisecond)
		for i := 0; i < 4; i++ {
			tt.Frame()
		}
		if !tt.HasText("AL") {
			t.Fatalf("expected initials AL after failed fetch, got %v", tt.Texts())
		}
		if !tt.HasText("?") {
			t.Fatalf("expected empty-name placeholder ? after failed fetch, got %v", tt.Texts())
		}
		mu.Lock()
		defer mu.Unlock()
		if count != 2 {
			t.Fatalf("expected failures to be cached (2 requests total), got %d", count)
		}
	})

	t.Run("invalid svg and missing png", func(t *testing.T) {
		var mu sync.Mutex
		counts := map[string]int{}
		svgCount := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			counts[r.URL.Path]++
			if strings.HasSuffix(r.URL.Path, "/svg") {
				svgCount++
			}
			mu.Unlock()
			if strings.HasSuffix(r.URL.Path, "/svg") {
				io.WriteString(w, "<svg><broken")
				return
			}
			http.NotFound(w, r)
		}))
		defer srv.Close()

		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(16).Children(func() {
				Avatar(c, "Ada Lovelace", AvatarProps{Seed: "ada", DiceBearBaseURL: srv.URL, Size: 40})
			})
		}, 120, 120)
		tt.Frame()
		waitForRequests(t, &mu, &svgCount, 1)
		time.Sleep(40 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("AL") {
			t.Fatalf("expected initials AL after SVG+PNG failure, got %v", tt.Texts())
		}
		mu.Lock()
		defer mu.Unlock()
		if counts["/lorelei/svg"] != 1 || counts["/lorelei/png"] != 1 {
			t.Fatalf("expected single failed SVG and PNG attempts, got %v", counts)
		}
	})

	t.Run("network error", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		url := srv.URL
		srv.Close()

		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(16).Children(func() {
				Avatar(c, "Ada Lovelace", AvatarProps{Seed: "ada", DiceBearBaseURL: url, Size: 40})
			})
		}, 120, 120)
		tt.Frame()
		time.Sleep(60 * time.Millisecond)
		tt.Frame()
		if !tt.HasText("AL") {
			t.Fatalf("expected initials AL after network error, got %v", tt.Texts())
		}
	})
}

func solidPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func pixelColor(tt *ui.Tester, x, y int) color.RGBA {
	r, g, b, a := tt.Image().At(x, y).RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func assertPixelColor(t *testing.T, tt *ui.Tester, x, y int, want color.RGBA) {
	t.Helper()
	if got := pixelColor(tt, x, y); got != want {
		t.Fatalf("pixel (%d,%d) = %+v, want %+v", x, y, got, want)
	}
}

func waitForPixelColor(t *testing.T, tt *ui.Tester, x, y int, want color.RGBA) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if pixelColor(tt, x, y) == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for pixel (%d,%d) to become %+v, last %+v", x, y, want, pixelColor(tt, x, y))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitForRequests(t *testing.T, mu *sync.Mutex, counter *int, want int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := *counter
		mu.Unlock()
		if n >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d requests, got %d", want, n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

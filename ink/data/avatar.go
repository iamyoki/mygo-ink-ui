package data

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

// DefaultAvatarSize is the sharp square edge length in DIPs when Size is unset.
const DefaultAvatarSize = 40

// Defaults for seed-generated DiceBear avatars.
const (
	DefaultDiceBearStyle   = "lorelei"
	DefaultDiceBearBaseURL = "https://api.dicebear.com/11.x"
)

// AvatarVariant selects which avatar source to render.
type AvatarVariant uint8

const (
	// AvatarAuto uses Image when present, otherwise DiceBear when Seed is set,
	// otherwise initials.
	AvatarAuto AvatarVariant = iota
	// AvatarInitials forces the initials monogram, ignoring Image and Seed.
	AvatarInitials
	// AvatarDiceBear forces a DiceBear avatar, using Seed or the Name as seed.
	AvatarDiceBear
)

// AvatarShape selects the corner geometry of an avatar.
type AvatarShape uint8

const (
	AvatarSquare AvatarShape = iota // Sharp 0px rectangle (default)
	AvatarCircle                    // Circular clip
)

// DiceBearStyles returns the recommended DiceBear style identifiers that can
// be passed as AvatarProps.DiceBearStyle. The public DiceBear API accepts many
// more style names; these are the curated defaults.
func DiceBearStyles() []string {
	return []string{
		"lorelei",
		"bottts",
		"thumbs",
		"adventurer",
		"avataaars",
		"micah",
		"notionists",
		"open-peeps",
	}
}

// AvatarProps configures optional properties for Avatar.
type AvatarProps struct {
	Image           *ui.Bitmap
	Variant         AvatarVariant
	Shape           AvatarShape
	Seed            string // DiceBear seed; generates a deterministic avatar when used
	DiceBearStyle   string // Defaults to lorelei
	DiceBearBaseURL string // Defaults to the public DiceBear 11.x API
	Size            int    // Defaults to 40
	Disabled        bool
	Tokens          *theme.Tokens
}

type avatarSource struct {
	svg *ui.SVG
	bmp *ui.Bitmap
}

type avatarCacheEntry struct {
	failed  bool
	src     *avatarSource
	waiters map[*ui.Context]struct{}
}

var avatarHTTPClient = &http.Client{Timeout: 10 * time.Second}

var avatarCache = struct {
	sync.Mutex
	entries map[string]*avatarCacheEntry
}{entries: map[string]*avatarCacheEntry{}}

// Avatar renders a sharp identity mark: Image > Seed-generated DiceBear avatar >
// initials in AvatarAuto mode, or the explicitly selected Initials / DiceBear
// variant. Square is the default 0px die-cut shape; AvatarCircle clips the same
// mark to a circle. DiceBear requests run off the UI thread, are cached in
// memory by URL, and silently fall back to initials while loading or when the
// request or decode fails.
func Avatar(c *ui.Context, name string, props ...AvatarProps) ui.Element {
	var p AvatarProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	size := p.Size
	if size <= 0 {
		size = DefaultAvatarSize
	}
	s := float32(size)
	bw := m.BorderDefault

	bg := pal.Background
	border := pal.Border
	fg := pal.Text
	if p.Disabled {
		border = pal.Divider
		fg = chrome.DisabledInk(pal)
	}

	label := name
	if label == "" {
		label = "Avatar"
	}

	root := ui.Row(c).
		Size(s, s).
		Shrink(0).
		Clip().
		Background(bg).
		Border(bw, border).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Role(ui.RoleImage).
		Label(label).
		FocusRingColor(pal.Accent)
	if p.Shape == AvatarCircle {
		root.Radius(s / 2)
	}
	if p.Disabled {
		root.Disabled(true)
	}
	if p.Shape == AvatarCircle {
		if pal.Dark {
			root.DrawOver(func(painter *ui.Painter, r ui.Rect) {
				inner := ui.Rect{
					X: r.X + bw,
					Y: r.Y + bw,
					W: max(0, r.W-bw*2),
					H: max(0, r.H-bw*2),
				}
				painter.Stroke(inner, pal.BorderSubtle, min(inner.W, inner.H)/2, 1)
			})
		}
	} else {
		chrome.ApplyDarkInnerRim(root, t, bw)
	}

	inner := s - bw*2
	root.Children(func() {
		var src ui.ImageSource
		switch p.Variant {
		case AvatarInitials:
			// Force the initials monogram.
		case AvatarDiceBear:
			seed := p.Seed
			if seed == "" {
				seed = name
			}
			if seed != "" {
				if asset := seedAvatarSource(c, p.DiceBearBaseURL, p.DiceBearStyle, seed); asset != nil {
					if asset.svg != nil {
						src = asset.svg
					} else if asset.bmp != nil {
						src = asset.bmp
					}
				}
			}
		default: // AvatarAuto
			if p.Image != nil {
				src = p.Image
			} else if p.Seed != "" {
				if asset := seedAvatarSource(c, p.DiceBearBaseURL, p.DiceBearStyle, p.Seed); asset != nil {
					if asset.svg != nil {
						src = asset.svg
					} else if asset.bmp != nil {
						src = asset.bmp
					}
				}
			}
		}
		if src != nil {
			ui.Image(c, src).Fit(ui.Cover).Size(inner, inner)
			return
		}
		ui.Text(c, avatarInitials(name)).
			Font(t.Typography.Sans).
			FontSize(avatarInitialsSize(t, size)).
			FontWeight(600).
			SingleLine().
			TextColor(fg)
	})
	return root
}

// seedAvatarSource returns the cached DiceBear image for seed, or nil while it
// loads or after a failure. The first call starts a background HTTP request;
// completion invalidates all contexts waiting on that URL.
func seedAvatarSource(c *ui.Context, base, style, seed string) *avatarSource {
	// Fetch failures are cached by URL so identical avatars never retry in a loop.
	svgURL := diceBearURL(base, style, seed, "svg")
	pngURL := diceBearURL(base, style, seed, "png")

	avatarCache.Lock()
	entry, ok := avatarCache.entries[svgURL]
	if !ok {
		entry = &avatarCacheEntry{waiters: map[*ui.Context]struct{}{}}
		if avatarCache.entries == nil {
			avatarCache.entries = map[string]*avatarCacheEntry{}
		}
		avatarCache.entries[svgURL] = entry
	}
	if entry.src != nil {
		src := entry.src
		avatarCache.Unlock()
		return src
	}
	if entry.failed {
		avatarCache.Unlock()
		return nil
	}
	if c != nil {
		entry.waiters[c] = struct{}{}
	}
	avatarCache.Unlock()

	if !ok {
		go fetchSeedAvatar(svgURL, pngURL)
	}
	return nil
}

func diceBearURL(base, style, seed, format string) string {
	if base == "" {
		base = DefaultDiceBearBaseURL
	}
	if style == "" {
		style = DefaultDiceBearStyle
	}
	return strings.TrimRight(base, "/") + "/" + url.PathEscape(style) + "/" + format + "?seed=" + url.QueryEscape(seed)
}

// RegisterAvatarSVG seeds the DiceBear URL cache for (base, style, seed) with
// already-fetched SVG bytes, so Avatar/AvatarDiceBear resolve synchronously and
// offline without a network request. base may be empty for the default public
// API, and style may be empty for the default style. It is intended for apps
// that bundle sample avatars or preload images fetched elsewhere.
func RegisterAvatarSVG(base, style, seed string, data []byte) error {
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return err
	}
	if svg == nil {
		return fmt.Errorf("avatar: parsed SVG is nil")
	}
	svgURL := diceBearURL(base, style, seed, "svg")
	avatarCache.Lock()
	entry := avatarCache.entries[svgURL]
	if entry == nil {
		entry = &avatarCacheEntry{waiters: map[*ui.Context]struct{}{}}
		avatarCache.entries[svgURL] = entry
	}
	entry.failed = false
	entry.src = &avatarSource{svg: svg}
	entry.waiters = nil
	avatarCache.Unlock()
	return nil
}

func fetchSeedAvatar(svgURL, pngURL string) {
	src, ok := loadSeedAvatar(svgURL, pngURL)

	avatarCache.Lock()
	entry := avatarCache.entries[svgURL]
	var waiters []*ui.Context
	if entry != nil {
		if ok {
			entry.src = src
		} else {
			entry.failed = true
		}
		for c := range entry.waiters {
			waiters = append(waiters, c)
		}
		entry.waiters = nil
	}
	avatarCache.Unlock()

	for _, c := range waiters {
		c.Invalidate()
	}
}

func loadSeedAvatar(svgURL, pngURL string) (*avatarSource, bool) {
	body, err := fetchAvatarBytes(svgURL)
	if err != nil {
		return nil, false
	}
	if svg, parseErr := ui.ParseSVG(body); parseErr == nil && svg != nil {
		return &avatarSource{svg: svg}, true
	}
	// SVG parse failure falls back to the PNG endpoint for the same seed.
	pngBody, err := fetchAvatarBytes(pngURL)
	if err != nil {
		return nil, false
	}
	bmp, err := ui.DecodeBitmap(pngBody)
	if err != nil || bmp == nil {
		return nil, false
	}
	return &avatarSource{bmp: bmp}, true
}

func fetchAvatarBytes(target string) ([]byte, error) {
	resp, err := avatarHTTPClient.Get(target)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("avatar: unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	return body, nil
}

func avatarInitialsSize(t theme.Tokens, size int) float32 {
	switch {
	case size >= 56:
		return t.Typography.SectionSize
	case size >= 32:
		return t.Typography.BodySize
	default:
		return t.Typography.CaptionSize
	}
}

// avatarInitials returns the uppercase first letters of the first and last words.
func avatarInitials(name string) string {
	var first, last rune
	inWord := false
	for _, r := range name {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if letter && !inWord {
			if first == 0 {
				first = unicode.ToUpper(r)
			} else {
				last = unicode.ToUpper(r)
			}
		}
		inWord = letter
	}
	switch {
	case first == 0:
		return "?"
	case last == 0:
		return string(first)
	default:
		return string([]rune{first, last})
	}
}

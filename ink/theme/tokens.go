package theme

import (
	"math"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"
)

// Elevation represents the three overlay-only vertical distance tiers in mygo-ink v2.0.
// Standard cards, buttons, inputs, and banners remain strictly flat (ElevationNone).
type Elevation uint8

const (
	ElevationNone Elevation = iota // Flat paper-stack default (cards, buttons, inputs, banners)
	ElevationSM                    // Tooltip, Popover, Dropdown (y+3, spread 7)
	ElevationMD                    // Toast, Notification, Floating toolbar (y+6, spread 14)
	ElevationLG                    // Modal, Drawer (y+10, spread 24)
)

// ShadowDirection controls whether overlay shadows fall straight down (v2.0 default) or diagonally.
type ShadowDirection uint8

const (
	ShadowDown     ShadowDirection = iota // (0, +offset) — v2.0 locked default
	ShadowDiagonal                        // (+offset, +offset)
)

// Palette defines the restrained, mature dual-polarity printmaking color system.
// Light: Neutral Cotton Paper + Slate-Navy Ink + single Cobalt spot accent.
// Dark: Pure Neutral Charcoal + darker-than-ground borders and shadows.
type Palette struct {
	Name string
	Dark bool

	Background     ui.Color
	Surface        ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color
	SurfaceSunken  ui.Color

	// Secondary control faces (lifted above Surface in dark mode so buttons balance beside Accent).
	Control        ui.Color
	ControlHover   ui.Color
	ControlPressed ui.Color
	ControlRim     ui.Color

	Border       ui.Color // Structural outline (darker than background in dark mode)
	BorderSubtle ui.Color // Hairline inner rim on dark surfaces
	BorderOnInk  ui.Color // Readable text color placed directly on Border swatches
	Divider      ui.Color

	ShadowSM ui.Color // Near solid, darker
	ShadowMD ui.Color // Mid solid, softer (22% in light mode)
	ShadowLG ui.Color // Far halftone, deeper
	ShadowXL ui.Color // Highest halftone, lighter

	Text      ui.Color
	TextMuted ui.Color

	Accent        ui.Color // Restrained Cobalt Blue primary ink
	AccentHover   ui.Color
	AccentPressed ui.Color
	AccentText    ui.Color

	Stamp     ui.Color // Restrained coral-vermilion reserved for proof stamps only
	StampText ui.Color

	Success       ui.Color
	SuccessText   ui.Color
	Warning       ui.Color
	WarningText   ui.Color
	Danger        ui.Color
	DangerHover   ui.Color
	DangerPressed ui.Color
	DangerText    ui.Color

	Selection   ui.Color
	Inverse     ui.Color
	InverseText ui.Color

	HalftoneInk ui.Color // Header bands, tracks, subtle ghost hovers
	HatchInk    ui.Color // 45° diagonal hatch for disabled controls
	Scrim       ui.Color // Modal / Drawer translucent backdrop scrim
}

// Typography holds font families and scale metrics tuned for CJK + Latin desktop apps.
type Typography struct {
	Sans  string
	Serif string
	Mono  string

	DisplaySize float32
	TitleSize   float32
	SectionSize float32
	BodySize    float32
	ControlSize float32
	CaptionSize float32
	MicroSize   float32

	BodyLineHeight float32
}

// Metrics holds sharp zero-radius geometry, ink stroke widths, global pixel scale,
// and the 3-tier overlay-only shadow distances & spreads.
type Metrics struct {
	SpaceUnit float32

	RadiusSm float32 // All sharp 0px die-cut corners
	RadiusMd float32
	RadiusLg float32

	BorderThin    float32 // 1px internal dividers
	BorderDefault float32 // 1.5px cards, inputs, secondary buttons
	BorderStrong  float32 // 2px selected / focal frames

	CellSize       float32 // Global default E-Ink pixel grid scale (1.5px)
	ShadowCellSize float32 // Sub-DIP shadow dot cell size (0.85px)

	ShadowSM float32 // 3px tooltip / popover
	ShadowMD float32 // 6px toast / notification
	ShadowLG float32 // 10px modal / drawer

	ShadowSpreadSM float32 // 7px
	ShadowSpreadMD float32 // 14px
	ShadowSpreadLG float32 // 24px
}

// Motion configures instant zero-flash e-ink state switches with tactile press-down.
type Motion struct {
	Instant       bool
	EInkStep      time.Duration
	PressCollapse float32
}

// Tokens aggregates the complete visual design contract for mygo-ink.
type Tokens struct {
	Palette         Palette
	Typography      Typography
	Metrics         Metrics
	Motion          Motion
	GrainOpacity    float32
	ShadowDirection ShadowDirection
}

// Space returns n units of the base 4px spacing grid.
func (t Tokens) Space(n float32) float32 {
	u := t.Metrics.SpaceUnit
	if u <= 0 {
		u = 4
	}
	return n * u
}

// ShadowOffset returns (dx, dy) for the given overlay elevation respecting ShadowDirection.
func (t Tokens) ShadowOffset(elev Elevation) (dx, dy float32) {
	var d float32
	switch elev {
	case ElevationSM:
		d = t.Metrics.ShadowSM
	case ElevationMD:
		d = t.Metrics.ShadowMD
	case ElevationLG:
		d = t.Metrics.ShadowLG
	default:
		return 0, 0
	}
	if t.ShadowDirection == ShadowDiagonal {
		return d, d
	}
	return 0, d
}

// DefaultTypography returns cross-platform font stacks tailored for CJK + Latin reading.
func DefaultTypography() Typography {
	sans := "Segoe UI"
	serif := "Georgia"
	mono := "Cascadia Mono"
	switch runtime.GOOS {
	case "darwin":
		sans = "PingFang SC"
		serif = "Songti SC"
		mono = "SF Mono"
	case "linux":
		sans = "Noto Sans SC"
		serif = "Noto Serif SC"
		mono = "JetBrains Mono"
	}
	return Typography{
		Sans:           sans,
		Serif:          serif,
		Mono:           mono,
		DisplaySize:    28,
		TitleSize:      20,
		SectionSize:    16,
		BodySize:       14,
		ControlSize:    13,
		CaptionSize:    12,
		MicroSize:      11,
		BodyLineHeight: 1.55,
	}
}

// DefaultMetrics returns sharp 0px die-cut geometry, 1.5px default scale, and 3-tier overlay shadows.
func DefaultMetrics() Metrics {
	return Metrics{
		SpaceUnit:      4,
		RadiusSm:       0,
		RadiusMd:       0,
		RadiusLg:       0,
		BorderThin:     1,
		BorderDefault:  1.5,
		BorderStrong:   2,
		CellSize:       1.5,
		ShadowCellSize: 0.85,
		ShadowSM:       3,
		ShadowMD:       6,
		ShadowLG:       10,
		ShadowSpreadSM: 7,
		ShadowSpreadMD: 14,
		ShadowSpreadLG: 24,
	}
}

// DefaultMotion returns instant zero-delay state switches.
func DefaultMotion() Motion {
	return Motion{
		Instant:       true,
		EInkStep:      0,
		PressCollapse: 1.5,
	}
}

// LightPaper returns the mature daytime edition: Neutral Cotton Paper + Slate Ink + single Cobalt accent.
func LightPaper() Tokens {
	return Tokens{
		Palette: Palette{
			Name:           "亮色",
			Dark:           false,
			Background:     ui.Hex("#ECEBE7"),
			Surface:        ui.Hex("#F9F9F6"),
			SurfaceHover:   ui.Hex("#F0F0EC"),
			SurfacePressed: ui.Hex("#E5E5E0"),
			SurfaceSunken:  ui.Hex("#E4E4DF"),
			Control:        ui.Hex("#F9F9F6"),
			ControlHover:   ui.Hex("#F0F0EC"),
			ControlPressed: ui.Hex("#E5E5E0"),
			ControlRim:     ui.Transparent,
			Border:         ui.Hex("#1A1C20"),
			BorderSubtle:   ui.Hex("#D4D4CE"),
			BorderOnInk:    ui.Hex("#F9F9F6"),
			Divider:        ui.Hex("#C7C7C0"),

			// 4-tier physical shadow ramp: sm solid dark -> md solid 22% -> lg halftone deeper -> xl halftone lighter.
			ShadowSM: ui.RGBA(26, 28, 32, 0.42),
			ShadowMD: ui.RGBA(26, 28, 32, 0.22),
			ShadowLG: ui.RGBA(26, 28, 32, 0.48),
			ShadowXL: ui.RGBA(26, 28, 32, 0.28),

			Text:      ui.Hex("#17181B"),
			TextMuted: ui.Hex("#56585E"),

			Accent:        ui.Hex("#1E4FE0"),
			AccentHover:   ui.Hex("#1640BD"),
			AccentPressed: ui.Hex("#103299"),
			AccentText:    ui.Hex("#F9FAFC"),

			Stamp:     ui.Hex("#C83E24"),
			StampText: ui.Hex("#FFFFFF"),

			Success:       ui.Hex("#1E6E50"),
			SuccessText:   ui.Hex("#F9FAFC"),
			Warning:       ui.Hex("#965808"),
			WarningText:   ui.Hex("#F9FAFC"),
			Danger:        ui.Hex("#BE2A2A"),
			DangerHover:   ui.Hex("#A52323"),
			DangerPressed: ui.Hex("#8D1C1C"),
			DangerText:    ui.Hex("#F9FAFC"),
			Selection:     ui.RGBA(30, 79, 224, 0.16),
			Inverse:       ui.Hex("#17181B"),
			InverseText:   ui.Hex("#F9F9F6"),
			HalftoneInk:   ui.RGBA(26, 28, 32, 0.30),
			HatchInk:      ui.RGBA(86, 88, 94, 0.25),
			Scrim:         ui.RGBA(23, 24, 27, 0.36),
		},
		Typography:      DefaultTypography(),
		Metrics:         DefaultMetrics(),
		Motion:          DefaultMotion(),
		GrainOpacity:    0.068,
		ShadowDirection: ShadowDown,
	}
}

// DarkCarbon returns the pure neutral dark edition (darker borders & shadows).
func DarkCarbon() Tokens {
	return Tokens{
		Palette: Palette{
			Name:           "暗色",
			Dark:           true,
			Background:     ui.Hex("#161616"),
			Surface:        ui.Hex("#202020"),
			SurfaceHover:   ui.Hex("#292929"),
			SurfacePressed: ui.Hex("#323232"),
			SurfaceSunken:  ui.Hex("#111111"),
			Control:        ui.Hex("#2E2E2E"),
			ControlHover:   ui.Hex("#383838"),
			ControlPressed: ui.Hex("#434343"),
			ControlRim:     ui.Hex("#4A4A4A"),
			Border:         ui.Hex("#090909"),
			BorderSubtle:   ui.Hex("#383838"),
			BorderOnInk:    ui.Hex("#ECECE8"),
			Divider:        ui.Hex("#303030"),

			ShadowSM: ui.RGBA(0, 0, 0, 0.68),
			ShadowMD: ui.RGBA(0, 0, 0, 0.42),
			ShadowLG: ui.RGBA(0, 0, 0, 0.72),
			ShadowXL: ui.RGBA(0, 0, 0, 0.48),

			Text:      ui.Hex("#ECECE8"),
			TextMuted: ui.Hex("#9B9B96"),

			Accent:        ui.Hex("#3465F2"),
			AccentHover:   ui.Hex("#4B78F5"),
			AccentPressed: ui.Hex("#2452D6"),
			AccentText:    ui.Hex("#F9FAFC"),

			Stamp:     ui.Hex("#DF5638"),
			StampText: ui.Hex("#141414"),

			Success:       ui.Hex("#4EB087"),
			SuccessText:   ui.Hex("#141414"),
			Warning:       ui.Hex("#E3A842"),
			WarningText:   ui.Hex("#141414"),
			Danger:        ui.Hex("#E65C5C"),
			DangerHover:   ui.Hex("#EB7373"),
			DangerPressed: ui.Hex("#CF4848"),
			DangerText:    ui.Hex("#141414"),
			Selection:     ui.RGBA(52, 101, 242, 0.28),
			Inverse:       ui.Hex("#ECECE8"),
			InverseText:   ui.Hex("#161616"),
			HalftoneInk:   ui.RGBA(0, 0, 0, 0.55),
			HatchInk:      ui.RGBA(155, 155, 150, 0.25),
			Scrim:         ui.RGBA(0, 0, 0, 0.58),
		},
		Typography:      DefaultTypography(),
		Metrics:         DefaultMetrics(),
		Motion:          DefaultMotion(),
		GrainOpacity:    0.042,
		ShadowDirection: ShadowDown,
	}
}

// WithShadowDirection returns a copy using diagonal or straight-down shadow direction.
func (t Tokens) WithShadowDirection(dir ShadowDirection) Tokens {
	t.ShadowDirection = dir
	return t
}

// WithGrainOpacity returns a copy of tokens with paper grain opacity clamped to [0, 0.12].
func (t Tokens) WithGrainOpacity(a float32) Tokens {
	if a < 0 {
		a = 0
	}
	if a > 0.12 {
		a = 0.12
	}
	t.GrainOpacity = a
	return t
}

// WithInstantMotion returns a copy of tokens with instant zero-animation mode toggled.
func (t Tokens) WithInstantMotion(on bool) Tokens {
	t.Motion.Instant = on
	return t
}

// StepDuration returns the effective transition duration (0 when Instant mode is enabled).
func (t Tokens) StepDuration() time.Duration {
	if t.Motion.Instant {
		return 0
	}
	return t.Motion.EInkStep
}

// ToUITheme bridges mygo-ink tokens into MyGo's native ui.Theme.
func (t Tokens) ToUITheme() ui.Theme {
	p := t.Palette
	return ui.Theme{
		Dark:               p.Dark,
		DisableAutoDimming: true,
		Background:         p.Background,
		Surface:            p.Surface,
		SurfaceHover:       p.SurfaceHover,
		SurfacePressed:     p.SurfacePressed,
		Border:             p.Border,
		Text:               p.Text,
		TextMuted:          p.TextMuted,
		Accent:             p.Accent,
		AccentHover:        p.AccentHover,
		AccentPressed:      p.AccentPressed,
		AccentText:         p.AccentText,
		InactiveAccent:     p.TextMuted,
		Danger:             p.Danger,
		Warning:            p.Warning,
		Success:            p.Success,
		Selection:          p.Selection,
		Focus:              p.Accent,
		FocusRingWidth:     2,
		FocusRingOffset:    2,
		Inverse:            p.Inverse,
		InverseText:        p.InverseText,
		Scrollbar:          p.Divider,
		ScrollbarWidth:     8,
		Radius:             0,
		Spacing:            t.Metrics.SpaceUnit,
		FontSize:           t.Typography.BodySize,
		Font:               t.Typography.Sans,
	}
}

// WithAlpha returns c with its alpha channel replaced by alpha (clamped to [0, 1]).
func WithAlpha(c ui.Color, alpha float32) ui.Color {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	return ui.RGBA(c.R, c.G, c.B, alpha)
}

// ContrastRatio returns the WCAG 2.1 contrast ratio between two opaque colors.
func ContrastRatio(a, b ui.Color) float64 {
	la := relativeLuminance(a)
	lb := relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func relativeLuminance(c ui.Color) float64 {
	lin := func(u uint8) float64 {
		s := float64(u) / 255.0
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

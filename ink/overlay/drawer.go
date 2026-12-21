package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// DrawerSide controls which edge the drawer docks against.
type DrawerSide uint8

const (
	DrawerRight DrawerSide = iota
	DrawerLeft
)

// DrawerBuilder configures an edge-anchored side-sheet drawer before emitting children.
type DrawerBuilder struct {
	c          *ui.Context
	tok        theme.Tokens
	open       *bool
	title      string
	indexLabel string
	width      float32
	side       DrawerSide
	footer     func()
}

// Drawer creates a side-sheet drawer builder using ElevationLG IGN Bloom shadow.
func Drawer(c *ui.Context, open *bool) *DrawerBuilder {
	return &DrawerBuilder{c: c, tok: theme.FromUI(c), open: open, width: 380, side: DrawerRight}
}

func (db *DrawerBuilder) Title(s string) *DrawerBuilder       { db.title = s; return db }
func (db *DrawerBuilder) IndexLabel(s string) *DrawerBuilder  { db.indexLabel = s; return db }
func (db *DrawerBuilder) Width(w float32) *DrawerBuilder      { db.width = w; return db }
func (db *DrawerBuilder) Left() *DrawerBuilder                { db.side = DrawerLeft; return db }
func (db *DrawerBuilder) Right() *DrawerBuilder               { db.side = DrawerRight; return db }
func (db *DrawerBuilder) Side(s DrawerSide) *DrawerBuilder    { db.side = s; return db }
func (db *DrawerBuilder) Footer(fn func()) *DrawerBuilder     { db.footer = fn; return db }
func (db *DrawerBuilder) Tokens(t theme.Tokens) *DrawerBuilder { db.tok = t; return db }

// Children renders the drawer when *open is true. Returns true if dismissed this frame.
func (db *DrawerBuilder) Children(body func()) bool {
	if db.open == nil || !*db.open {
		return false
	}
	c := db.c
	t := db.tok
	pal := t.Palette
	m := t.Metrics
	w := db.width
	if w <= 0 {
		w = 380
	}
	if c.Shortcut(0, ui.KeyEscape) {
		*db.open = false
		return true
	}
	dismissed := false
	scrim := ui.Row(c.Key("ink-drawer-scrim")).
		Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(190).
		Background(pal.Scrim)
	if db.side == DrawerRight {
		scrim.Justify(ui.End)
	} else {
		scrim.Justify(ui.Start)
	}

	scrim.Children(func() {
		hit := ui.ButtonBase(c.Key("ink-drawer-backdrop-hit")).
			Absolute().Top(0).Left(0).Right(0).Bottom(0).
			ZIndex(0).
			Label("Dismiss drawer")
		if hit.Clicked() {
			*db.open = false
			dismissed = true
		}

		sheet := ui.Column(c.Key("ink-drawer-panel")).
			ZIndex(1).
			Width(w).
			MaxWidthPercent(90).
			FillHeight().
			Role(ui.RoleDialog).
			Label(db.title).
			Draw(func(p *ui.Painter, r ui.Rect) {
				vfx.DrawElevationShadow(p, r, theme.ElevationLG, t)
				p.Fill(r, pal.Surface, 0)
				edgeCol := pal.Border
				if pal.Dark {
					edgeCol = pal.BorderSubtle
				}
				if db.side == DrawerRight {
					p.Line(r.X+0.75, r.Y, r.X+0.75, r.Y+r.H, m.BorderDefault, edgeCol)
				} else {
					p.Line(r.X+r.W-0.75, r.Y, r.X+r.W-0.75, r.Y+r.H, m.BorderDefault, edgeCol)
				}
			})

		sheet.Children(func() {
			ui.Row(c).
				FillWidth().
				Padding(t.Space(3.5), t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Line(r.X+2, r.Y+r.H-0.5, r.X+r.W-2, r.Y+r.H-0.5, m.BorderThin, pal.Divider)
				}).
				Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						if db.indexLabel != "" {
							ui.Text(c, db.indexLabel).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
						}
						ui.Text(c, db.title).Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
					})
					if actions.IconButton(c.Key("drawer-close"), lucide.X(), "Close drawer").Ghost().Tokens(t).Clicked() {
						*db.open = false
						dismissed = true
					}
				})

			ui.Scroll(c).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(body)
			})

			if db.footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Justify(ui.End).
					AlignItems(ui.Center).
					Gap(t.Space(2.5)).
					Draw(func(p *ui.Painter, r ui.Rect) {
						p.Line(r.X+2, r.Y+0.5, r.X+r.W-2, r.Y+0.5, m.BorderThin, pal.Divider)
					}).
					Children(db.footer)
			}
		})
	})

	return dismissed
}

package main

import (
	"strings"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type codeCache struct {
	code string
	st   *editor.State
}

// renderCodeBlock uses MyGo's native ui/editor following the active global polarity
// on the shared pal.Background token (identical to CONTROLS), with line numbers and an IconButton copy action.
func (a *storybookApp) renderCodeBlock(c *ui.Context, key, code string) {
	t := theme.FromUI(c)
	pal := t.Palette

	copied := a.copiedKey == key && time.Since(a.copiedAt) < 1600*time.Millisecond
	if copied {
		c.After(250 * time.Millisecond)
	}

	if a.codeEditors == nil {
		a.codeEditors = map[string]*codeCache{}
	}
	entry, ok := a.codeEditors[key]
	if !ok || entry.code != code {
		buf := editor.NewBuffer(code)
		buf.SetLanguage(editor.LanguageFor("snippet.go"))
		st := &editor.State{
			Buffer:          buf,
			Font:            ui.Font{Family: t.Typography.Mono, Size: 12},
			LineHeight:      1.55,
			LineNumbers:     editor.LineNumbersOn,
			ReadOnly:        true,
			FitContent:      true,
			NoFolding:       true,
			NoActiveLine:    true,
			NoIndentGuides:  true,
			NoScrollPastEnd: true,
			NoScrollbars:    true,
			SoftWrap:        true,
			Label:           "Go code snippet",
		}
		entry = &codeCache{code: code, st: st}
		a.codeEditors[key] = entry
	}
	// Follow global light/dark theme and share pal.Background with CONTROLS.
	edTheme := editor.DefaultTheme(c.Theme())
	edTheme.Background = pal.Background
	edTheme.Text = pal.Text
	edTheme.Selection = pal.Selection
	edTheme.InactiveSelection = pal.Selection
	edTheme.LineNumber = pal.TextMuted
	edTheme.ActiveLineNumber = pal.TextMuted
	entry.st.Theme = edTheme

	align := ui.Center
	if strings.Contains(code, "\n") {
		align = ui.Start
	}
	ui.Row(c.Key("code-"+key)).
		FillWidth().
		Background(pal.Background).
		BorderWidth(t.Metrics.BorderDefault, 0, 0, 0).
		BorderColor(pal.Border).
		AlignItems(align).
		Padding(t.Space(2), t.Space(2.5), t.Space(2), t.Space(1.5)).
		Gap(t.Space(2)).
		Children(func() {
			ui.Box(c).Grow(1).Children(func() {
				editor.View(c, entry.st).FillWidth()
			})

			lbl := "复制代码"
			ic := lucide.Copy()
			fg := pal.TextMuted
			bg := ui.Transparent
			if copied {
				lbl = "已复制"
				ic = lucide.Check()
				fg = pal.InverseText
				bg = pal.Inverse
			}
			cp := ui.ButtonBase(c.Key("cp-"+key)).
				Role(ui.RoleButton).
				Label(lbl).
				Cursor(ui.CursorPointer).
				Padding(5).
				Background(bg).
				Center()
			if cp.Hovered() && !copied {
				cp.Background(pal.SurfaceHover)
				fg = pal.Text
			}
			cp.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Icon(ic, ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: r.H - 10}, fg)
			}).Size(24, 24)
			if cp.Clicked() {
				c.WriteClipboard(code)
				a.copiedKey = key
				a.copiedAt = time.Now()
			}
		})
}

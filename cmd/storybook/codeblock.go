package main

import (
	"strings"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type codeCache struct {
	code string
	st   *editor.State
}

// renderCodeBlock uses MyGo's native ui/editor in dark polarity with line numbers,
// vertically centered single/multi-line snippets, and a compact dark-tinted Copy action.
func (a *storybookApp) renderCodeBlock(c *ui.Context, key, code string) {
	t := theme.FromUI(c)
	pal := t.Palette
	darkTok := theme.DarkCarbon()
	dpal := darkTok.Palette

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
	// Always render code snippets on dark carbon editor surface for strong code-vs-UI contrast.
	edTheme := editor.DefaultTheme(ui.DarkTheme())
	edTheme.Background = dpal.SurfaceSunken
	edTheme.Text = dpal.Text
	edTheme.Selection = dpal.Selection
	edTheme.InactiveSelection = dpal.Selection
	edTheme.LineNumber = dpal.TextMuted
	edTheme.ActiveLineNumber = dpal.TextMuted
	entry.st.Theme = edTheme

	ui.Divider(c).Background(pal.Divider)
	align := ui.Center
	if strings.Contains(code, "\n") {
		align = ui.Start
	}
	ui.Row(c.Key("code-"+key)).
		FillWidth().
		Background(dpal.SurfaceSunken).
		AlignItems(align).
		Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1.5)).
		Gap(t.Space(2)).
		Children(func() {
			ui.Box(c).Grow(1).Children(func() {
				editor.View(c, entry.st).FillWidth()
			})

			lbl := "复制代码"
			fg := dpal.TextMuted
			bg := ui.Transparent
			if copied {
				lbl = "已复制 ✓"
				fg = dpal.InverseText
				bg = dpal.Inverse
			}
			cp := ui.ButtonBase(c.Key("cp-"+key)).
				Role(ui.RoleButton).
				Label(lbl).
				Cursor(ui.CursorPointer).
				Padding(4, 10).
				Background(bg).
				Center()
			if cp.Hovered() && !copied {
				cp.Background(dpal.SurfaceHover)
				fg = dpal.Text
			}
			cp.Children(func() {
				ui.Text(c, lbl).
					Font(t.Typography.Sans).
					FontSize(t.Typography.CaptionSize).
					FontWeight(500).
					SingleLine().
					TextColor(fg)
			})
			if cp.Clicked() {
				c.WriteClipboard(code)
				a.copiedKey = key
				a.copiedAt = time.Now()
			}
		})
}

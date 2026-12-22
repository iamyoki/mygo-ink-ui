package main

import (
	"strings"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// collapsedCodeHeight shows two strong mono lines followed by a generous
// gradient fade zone, so the collapsed snippet never ends in a hard cut.
const collapsedCodeHeight = 76

type cachedEditor struct {
	code string
	st   *editor.State
}

// codeBlockCache owns editor state and copy-confirmation state independently of storybookApp.
type codeBlockCache struct {
	editors   map[string]*cachedEditor
	copiedKey string
	copiedAt  time.Time
}

// body renders the syntax-highlighted editor row and its copy action without
// panel chrome, so callers can clip or mask it while collapsed.
func (cb *codeBlockCache) body(c *ui.Context, t theme.Tokens, key, code string) {
	pal := t.Palette

	copied := cb.copiedKey == key && time.Since(cb.copiedAt) < 1600*time.Millisecond
	if copied {
		c.After(250 * time.Millisecond)
	}

	if cb.editors == nil {
		cb.editors = map[string]*cachedEditor{}
	}
	entry, ok := cb.editors[key]
	if !ok || entry.code != code {
		buf := editor.NewBuffer(code)
		buf.SetLanguage(editor.LanguageFor("snippet.go"))
		st := &editor.State{
			Buffer:          buf,
			Font:            ui.Font{Family: t.Typography.Mono, Size: t.Typography.CaptionSize},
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
		entry = &cachedEditor{code: code, st: st}
		cb.editors[key] = entry
	}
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
		AlignItems(align).
		Padding(t.Space(2), t.Space(2.5), t.Space(2), t.Space(1.5)).
		Gap(t.Space(2)).
		Children(func() {
			ui.Box(c).Grow(1).Children(func() {
				editor.View(c, entry.st).FillWidth()
			})

			lbl := "复制代码"
			ic := lucide.Copy()
			if copied {
				lbl = "已复制"
				ic = lucide.Check()
			}
			if actions.IconButton(c.Key("cp-"+key), ic, lbl, actions.ButtonProps{
				Variant: actions.Ghost,
				Active:  copied,
				Compact: true,
				Tokens:  &t,
			}).Clicked() {
				c.WriteClipboard(code)
				cb.copiedKey = key
				cb.copiedAt = time.Now()
			}
		})
}

// panel renders a collapsible code panel. Collapsed panels show a two-line
// masked preview; both states keep the toggle centered in a footer row so the
// "查看代码" / "收起代码" action never jumps to a different corner.
func (cb *codeBlockCache) panel(c *ui.Context, t theme.Tokens, key, code string, open bool, toggle func()) {
	if strings.TrimSpace(code) == "" {
		return
	}
	pal := t.Palette
	bw := t.Metrics.BorderDefault
	panel := ui.Column(c).
		FillWidth().
		Background(pal.Background).
		BorderWidth(bw, 0, 0, 0).
		BorderColor(pal.Border)
	panel.Children(func() {
		if open {
			cb.body(c, t, key, code)
		} else {
			ui.Box(c).
				FillWidth().
				Height(collapsedCodeHeight).
				Clip().
				MaskLinearGradient(ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: ui.RGB(0, 0, 0), At: 0},
						{Color: ui.RGB(0, 0, 0), At: 0.36},
						{Color: ui.RGBA(0, 0, 0, 0.5), At: 0.68},
						{Color: ui.Transparent, At: 1},
					},
				}).
				Children(func() {
					cb.body(c, t, key, code)
				})
		}

		lbl := "查看代码"
		ic := lucide.ChevronDown()
		if open {
			lbl = "收起代码"
			ic = lucide.ChevronUp()
		}
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(t.Space(1.5), t.Space(2), t.Space(2), t.Space(2)).
			Children(func() {
				if actions.Button(c.Key("code-toggle-"+key), lbl, actions.ButtonProps{
					Variant: actions.Secondary,
					Compact: true,
					Icon:    ic,
				}).Clicked() && toggle != nil {
					toggle()
				}
			})
	})
}

// render displays a standalone full code block (kept for callers that do not
// need collapse chrome).
func (cb *codeBlockCache) render(c *ui.Context, t theme.Tokens, key, code string) {
	pal := t.Palette
	ui.Column(c).
		FillWidth().
		Background(pal.Background).
		BorderWidth(t.Metrics.BorderDefault, 0, 0, 0).
		BorderColor(pal.Border).
		Children(func() {
			cb.body(c, t, key, code)
		})
}

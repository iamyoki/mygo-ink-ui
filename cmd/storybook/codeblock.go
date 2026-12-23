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
const (
	collapsedCodeHeight = 76
	copyConfirmDuration = 1600 * time.Millisecond
	copyConfirmTick     = 250 * time.Millisecond
)

type copyFeedback struct {
	key string
	at  time.Time
}

func (cf *copyFeedback) active(c *ui.Context, key string) bool {
	if cf.at.IsZero() || cf.key != key {
		return false
	}
	if c.Now().Sub(cf.at) >= copyConfirmDuration {
		return false
	}
	c.After(copyConfirmTick)
	return true
}

func (cf *copyFeedback) write(c *ui.Context, key, text string) {
	now := c.Now()
	c.WriteClipboardThen(text, func(err error) {
		if err == nil {
			cf.key = key
			cf.at = now
		} else if cf.key == key {
			cf.key = ""
			cf.at = time.Time{}
		}
	})
}

type cachedEditor struct {
	code string
	st   *editor.State
}

// codeBlockCache owns editor state and copy-confirmation state independently of storybookApp.
type codeBlockCache struct {
	editors map[string]*cachedEditor
	copy    copyFeedback
}

// body renders the syntax-highlighted editor row and its copy action without
// panel chrome, so callers can clip or mask it while collapsed.
func (cb *codeBlockCache) body(c *ui.Context, t theme.Tokens, key, code string) {
	pal := t.Palette
	copied := cb.copy.active(c, key)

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

			lbl := tr(c, "Copy code", "复制代码")
			ic := lucide.Copy()
			if copied {
				lbl = tr(c, "Copied", "已复制")
				ic = lucide.Check()
			}
			if actions.IconButton(c.Key("cp-"+key), ic, lbl, actions.ButtonProps{
				Variant: actions.Ghost,
				Active:  copied,
				Compact: true,
				Tokens:  &t,
			}).Clicked() {
				cb.copy.write(c, key, code)
			}
		})
}

// panel renders a collapsible code panel. Collapsed panels show a two-line
// preview that fades into the panel background; both states keep the toggle
// centered in a footer row so "查看代码" / "收起代码" never jumps corners.
//
// The fade is painted as an overlay gradient rather than MaskLinearGradient:
// MyGo's gradient mask re-renders a mask layer on the GPU every scroll frame,
// which dropped the storybook to ~30fps when several panels were visible.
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
			// Keep short expanded snippets at least as tall as the collapsed
			// preview so expanding never shrinks the panel.
			ui.Box(c).
				FillWidth().
				MinHeight(collapsedCodeHeight).
				Children(func() {
					cb.body(c, t, key, code)
				})
		} else {
			ui.Box(c).
				FillWidth().
				Height(collapsedCodeHeight).
				Clip().
				DrawOver(func(p *ui.Painter, r ui.Rect) {
					fadeH := t.Space(12)
					if fadeH > r.H {
						fadeH = r.H
					}
					p.FillGradient(ui.Rect{
						X: r.X,
						Y: r.Y + r.H - fadeH,
						W: r.W,
						H: fadeH,
					}, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: ui.Transparent, At: 0},
							{Color: pal.Background, At: 1},
						},
					}, 0)
				}).
				Children(func() {
					cb.body(c, t, key, code)
				})
		}

		lbl := tr(c, "View code", "查看代码")
		ic := lucide.ChevronDown()
		if open {
			lbl = tr(c, "Hide code", "收起代码")
			ic = lucide.ChevronUp()
		}
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(t.Space(1.5), t.Space(2), t.Space(2), t.Space(2)).
			Children(func() {
				if actions.Button(c.Key("code-toggle-"+key), lbl, actions.ButtonProps{
					Variant: actions.Ghost,
					Compact: true,
					Icon:    ic,
				}).Clicked() && toggle != nil {
					toggle()
				}
			})
	})
}

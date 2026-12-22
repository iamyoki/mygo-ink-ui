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

// render displays syntax-highlighted Go code using MyGo's native ui/editor
// and composes actions.IconButton for the copy action.
func (cb *codeBlockCache) render(c *ui.Context, t theme.Tokens, key, code string) {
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

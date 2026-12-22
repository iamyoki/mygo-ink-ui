package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

type dialogShellConfig struct {
	KeyPrefix     string
	ZIndex        int
	Title         string
	IndexLabel    string
	ShowClose     bool
	CloseLabel    string
	DismissLabel  string
	HeaderDraw    func(painter *ui.Painter, r ui.Rect)
	HeaderPadV    float32
	ScrollBody    bool
	ConfigureRoot func(scrim ui.Element)
	StylePanel    func(panel ui.Element)
	Body          func()
	Footer        func()
}

func renderDialogShell(c *ui.Context, open *bool, t theme.Tokens, cfg dialogShellConfig) ui.Element {
	if open == nil || !*open {
		return ui.Box(c)
	}
	if c.Shortcut(0, ui.KeyEscape) {
		*open = false
		return ui.Box(c)
	}
	pal := t.Palette
	m := t.Metrics

	scrim := ui.Row(c.Key(cfg.KeyPrefix + "-scrim")).
		Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(cfg.ZIndex).
		Background(pal.Scrim)
	if cfg.ConfigureRoot != nil {
		cfg.ConfigureRoot(scrim)
	}

	scrim.Children(func() {
		hit := ui.ButtonBase(c.Key(cfg.KeyPrefix + "-backdrop-hit")).
			Absolute().Top(0).Left(0).Right(0).Bottom(0).
			ZIndex(0).
			Label(cfg.DismissLabel)
		if hit.Clicked() {
			*open = false
		}

		panel := ui.Column(c.Key(cfg.KeyPrefix + "-panel")).
			ZIndex(1).
			Role(ui.RoleDialog).
			Label(cfg.Title)
		if cfg.StylePanel != nil {
			cfg.StylePanel(panel)
		}

		panel.Children(func() {
			padV := cfg.HeaderPadV
			if padV <= 0 {
				padV = t.Space(3)
			}
			hdr := ui.Row(c).
				FillWidth().
				Padding(padV, t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				BorderWidth(0, 0, m.BorderDefault, 0).
				BorderColor(pal.Border)
			if cfg.HeaderDraw != nil {
				hdr.Draw(cfg.HeaderDraw)
			}
			hdr.Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					if cfg.IndexLabel != "" {
						ui.Text(c, cfg.IndexLabel).
							Font(t.Typography.Mono).
							FontSize(t.Typography.CaptionSize).
							FontWeight(600).
							LetterSpacing(0.6).
							TextColor(pal.TextMuted)
					}
					ui.Text(c, cfg.Title).
						Font(t.Typography.Sans).
						FontSize(t.Typography.SectionSize).
						FontWeight(600).
						TextColor(pal.Text)
				})
				if cfg.ShowClose {
					if actions.IconButton(c.Key(cfg.KeyPrefix+"-close"), lucide.X(), cfg.CloseLabel, actions.ButtonProps{Variant: actions.Ghost, Tokens: &t}).Clicked() {
						*open = false
					}
				}
			})

			if cfg.ScrollBody {
				ui.Scroll(c).Grow(1).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(cfg.Body)
				})
			} else {
				ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(cfg.Body)
			}

			if cfg.Footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Justify(ui.End).
					AlignItems(ui.Center).
					Gap(t.Space(2.5)).
					BorderWidth(m.BorderDefault, 0, 0, 0).
					BorderColor(pal.Border).
					Children(cfg.Footer)
			}
		})
	})

	return scrim
}

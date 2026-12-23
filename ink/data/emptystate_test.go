package data

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestEmptyStateActionClick(t *testing.T) {
	tok := theme.LightPaper()
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			EmptyState(c, EmptyStateProps{
				Title:       "No documents",
				Description: "Create your first document to get started.",
				ActionLabel: "New document",
				OnAction:    func() { clicks++ },
			})
		})
	}, 420, 280)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "New document"); !ok {
		t.Fatal("expected action rendered as accessible button named New document")
	}
	if err := tt.Click("New document"); err != nil {
		t.Fatalf("click New document: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("expected action clicks=1, got %d", clicks)
	}
}

func TestEmptyStateNoAction(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			EmptyState(c, EmptyStateProps{
				Title:       "Nothing here",
				Description: "Rows will appear once synced.",
			})
		})
	}, 420, 280)
	tt.Frame()

	if !tt.HasText("Nothing here") || !tt.HasText("Rows will appear once synced.") {
		t.Fatal("expected title and description rendered without an action")
	}
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton {
			t.Fatalf("expected no button rendered when ActionLabel is empty, found %q", info.Name)
		}
	}
}

func TestEmptyStateActionKeyboard(t *testing.T) {
	tok := theme.LightPaper()
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			EmptyState(c, EmptyStateProps{
				Title:       "No documents",
				ActionLabel: "New document",
				OnAction:    func() { clicks++ },
			})
		})
	}, 420, 280)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("New document") {
		t.Fatal("expected Tab to focus the empty-state action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("expected Enter to activate action once, got %d", clicks)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if clicks != 2 {
		t.Fatalf("expected Space to activate action again, got %d", clicks)
	}
}

func TestEmptyStateCompactVariant(t *testing.T) {
	tok := theme.LightPaper()
	titleY := func(compact bool) float32 {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(0).Children(func() {
				EmptyState(c, EmptyStateProps{
					Icon:        lucide.Inbox(),
					Title:       "No messages",
					Description: "Inbox body copy.",
					ActionLabel: "Compose",
					Compact:     compact,
				})
			})
		}, 320, 320)
		tt.Frame()
		if !tt.HasText("No messages") || !tt.HasText("Inbox body copy.") {
			t.Fatal("expected empty state to render title and description")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Compose"); !ok {
			t.Fatal("expected empty state action as accessible button")
		}
		rect, ok := tt.Find("Inbox body copy.")
		if !ok {
			t.Fatal("could not find empty state description")
		}
		return rect.Y
	}

	regularY := titleY(false)
	compactY := titleY(true)
	if compactY >= regularY {
		t.Fatalf("expected compact description to sit higher than regular: compact=%.1f regular=%.1f", compactY, regularY)
	}
}

func TestEmptyStateOptionalIcon(t *testing.T) {
	tok := theme.LightPaper()
	descY := func(icon *ui.SVG) float32 {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(0).Children(func() {
				EmptyState(c, EmptyStateProps{
					Icon:        icon,
					Title:       "Nothing yet",
					Description: "Body copy.",
				})
			})
		}, 320, 240)
		tt.Frame()
		rect, ok := tt.Find("Body copy.")
		if !ok {
			t.Fatal("could not find empty state description")
		}
		return rect.Y
	}

	without := descY(nil)
	with := descY(lucide.Inbox())
	if with <= without {
		t.Fatalf("expected icon to occupy space above description: with=%.1f without=%.1f", with, without)
	}
}

func TestEmptyStateTokensOverride(t *testing.T) {
	light := theme.LightPaper()
	dark := theme.DarkCarbon()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, light)
		ui.Column(c).Fill().Padding(0).Children(func() {
			EmptyState(c, EmptyStateProps{Title: "Dark block", Tokens: &dark})
		})
	}, 320, 200)
	tt.Frame()

	r, g, b, _ := tt.Image().At(4, 4).RGBA()
	want := dark.Palette.Surface
	if channelDiff(r, want.R) > 2 || channelDiff(g, want.G) > 2 || channelDiff(b, want.B) > 2 {
		t.Fatalf("expected empty state background from Tokens override %v, got rgb(%d,%d,%d)", want, r>>8, g>>8, b>>8)
	}
}

func TestEmptyStateContrastLightDark(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", theme.LightPaper()},
		{"dark", theme.DarkCarbon()},
	} {
		pal := tc.tok.Palette
		if ratio := theme.ContrastRatio(pal.Text, pal.Surface); ratio < 4.5 {
			t.Errorf("%s title contrast %.2f < 4.5", tc.name, ratio)
		}
		if ratio := theme.ContrastRatio(pal.TextMuted, pal.Surface); ratio < 4.5 {
			t.Errorf("%s description contrast %.2f < 4.5", tc.name, ratio)
		}
	}
}

func channelDiff(a uint32, b uint8) uint32 {
	av, bv := a>>8, uint32(b)
	if av > bv {
		return av - bv
	}
	return bv - av
}

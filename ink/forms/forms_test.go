package forms

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestCheckboxAndToggle(t *testing.T) {
	tok := theme.LightPaper()
	chk := false
	tog := true

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Gap(8).Children(func() {
			Checkbox(c, "Accept", &chk).Changed()
			Toggle(c, "Paper grain", &tog).Changed()
		})
	}, 320, 140)
	tt.Frame()

	if err := tt.Click("Accept"); err != nil {
		t.Fatalf("click Accept: %v", err)
	}
	if !chk {
		t.Fatal("expected checkbox to be checked")
	}

	if err := tt.Click("Paper grain"); err != nil {
		t.Fatalf("click Paper grain: %v", err)
	}
	if tog {
		t.Fatal("expected toggle to turn off")
	}
}

func TestInputSelectAllOnFocus(t *testing.T) {
	tok := theme.LightPaper()
	val := "确认提交"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Padding(16).Children(func() {
			Input(c, &val).Label("按钮文案").SelectAllOnFocus().Render()
		})
	}, 320, 90)
	tt.Frame()

	if err := tt.Click("按钮文案"); err != nil {
		t.Fatalf("click input: %v", err)
	}
	tt.Frame()
	tt.Type("新文案")
	if val != "新文案" {
		t.Fatalf("expected typing after focus to replace selected text, got %q", val)
	}
}

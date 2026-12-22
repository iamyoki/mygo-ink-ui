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
			Checkbox(c, "Accept", &chk)
			Switch(c, "Paper grain", &tog)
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
			Input(c, &val, InputProps{Label: "按钮文案", SelectAllFocus: true})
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

func TestSelectChooseOption(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := []SelectOption{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
		{Value: "c", Label: "Gamma", Disabled: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Select(c, "demo", &val, opts, SelectProps{Label: "Choose"})
		})
	}, 320, 220)
	tt.Frame()

	if err := tt.Click("Choose"); err != nil {
		t.Fatalf("open select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("select Beta: %v", err)
	}
	if val != "b" {
		t.Fatalf("expected value=b, got %q", val)
	}
}

func TestRadioGroupAndTextarea(t *testing.T) {
	tok := theme.LightPaper()
	choice := "opt1"
	note := "initial"
	opts := []RadioOption{
		{Value: "opt1", Label: "First"},
		{Value: "opt2", Label: "Second"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			RadioGroup(c, &choice, opts)
			Textarea(c, &note, TextareaProps{Label: "Notes", Placeholder: "Write..."})
		})
	}, 360, 240)
	tt.Frame()

	if err := tt.Click("Second"); err != nil {
		t.Fatalf("click radio Second: %v", err)
	}
	if choice != "opt2" {
		t.Fatalf("expected opt2, got %q", choice)
	}
}

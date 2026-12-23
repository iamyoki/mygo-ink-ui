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

func TestDisabledControlsIgnoreInput(t *testing.T) {
	tok := theme.LightPaper()
	chk := false
	sw := false
	choice := "opt1"
	selVal := "a"
	sliderVal := float32(0.25)

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			Checkbox(c, "DisChk", &chk, CheckProps{Disabled: true})
			Switch(c, "DisSw", &sw, CheckProps{Disabled: true})
			RadioGroup(c, &choice, []RadioOption{
				{Value: "opt1", Label: "DisR1"},
				{Value: "opt2", Label: "DisR2"},
			}, RadioGroupProps{Disabled: true})
			Select(c, "dis-sel", &selVal, []SelectOption{
				{Value: "a", Label: "Alpha"},
				{Value: "b", Label: "Beta"},
			}, SelectProps{Label: "DisSel", Disabled: true})
			Slider(c, "dis-sl", &sliderVal, SliderProps{Label: "DisSl", Disabled: true})
		})
	}, 360, 260)
	tt.Frame()

	_ = tt.Click("DisChk")
	_ = tt.Click("DisSw")
	_ = tt.Click("DisR2")
	_ = tt.Click("DisSel")
	tt.Frame()
	if tt.HasText("Beta") {
		t.Fatal("disabled Select should not open popup")
	}
	if chk || sw || choice != "opt1" {
		t.Fatalf("disabled controls mutated state: chk=%v sw=%v choice=%q", chk, sw, choice)
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "DisSl"); ok {
		x := info.Bounds.X + info.Bounds.W*0.9
		y := info.Bounds.Y + info.Bounds.H*0.5
		tt.Press(x, y)
		tt.Move(x, y)
		tt.Release(x, y)
		if sliderVal != 0.25 {
			t.Fatalf("disabled Slider should stay 0.25, got %v", sliderVal)
		}
	}
}

func TestCompactControlsMeetMinimumHitTarget(t *testing.T) {
	tok := theme.LightPaper()
	val := "Ada"
	on := true

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			Input(c, &val, InputProps{Label: "Name", Clearable: true})
			Switch(c, "Paper grain", &on)
		})
	}, 320, 180)
	tt.Frame()

	clear, ok := tt.AccessByRole(ui.RoleButton, "Clear")
	if !ok {
		t.Fatal("Clear button not accessible")
	}
	if clear.Bounds.W < 24 || clear.Bounds.H < 24 {
		t.Errorf("Clear hit target should be at least 24x24, got %.1fx%.1f", clear.Bounds.W, clear.Bounds.H)
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Paper grain")
	if !ok {
		t.Fatal("Switch not accessible")
	}
	if sw.Bounds.H < 28 {
		t.Errorf("Switch hit target height should be at least 28, got %.1f", sw.Bounds.H)
	}
}

func TestSliderPointerDrag(t *testing.T) {
	tok := theme.LightPaper()
	val := float32(0.1)

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Slider(c, "gain", &val, SliderProps{Label: "GAIN", Min: 0, Max: 1})
		})
	}, 360, 90)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSlider, "GAIN")
	if !ok {
		t.Fatal("could not locate slider accessibility node GAIN")
	}
	cy := info.Bounds.Y + info.Bounds.H*0.5
	startX := info.Bounds.X + info.Bounds.W*0.2
	endX := info.Bounds.X + info.Bounds.W*0.8
	tt.Press(startX, cy)
	tt.Move(endX, cy)
	tt.Frame()
	tt.Release(endX, cy)
	if val < 0.65 {
		t.Fatalf("expected Slider drag to move value near 0.8, got %v", val)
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

	clickRole(t, tt, ui.RoleTextField, "按钮文案")
	tt.Frame()
	tt.Type("新文案")
	if val != "新文案" {
		t.Fatalf("expected typing after focus to replace selected text, got %q", val)
	}
}

func TestInputAndTextareaDisabledDimmedChrome(t *testing.T) {
	tok := theme.LightPaper()
	vDis := "Disabled text"
	vErr := "Error text"
	wantDisabled := disabledInk(tok.Palette)

	fc := resolveFieldChrome(tok, true, StateError, true)
	if fc.Text != wantDisabled {
		t.Fatalf("expected disabled field chrome text %v, got %v", wantDisabled, fc.Text)
	}
	if fc.Border != tok.Palette.Divider {
		t.Fatalf("expected disabled border to override error/focus with Divider, got %v", fc.Border)
	}
	if errChrome := resolveFieldChrome(tok, false, StateError, true); errChrome.Border != tok.Palette.Danger {
		t.Fatalf("expected error border to override focus accent, got %v", errChrome.Border)
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			Input(c, &vDis, InputProps{Label: "DisInput", Disabled: true})
			Input(c, &vErr, InputProps{Label: "ErrInput", State: StateError})
			Textarea(c, &vDis, TextareaProps{Label: "DisArea", Disabled: true})
		})
	}, 320, 240)
	tt.Frame()
	// Confirm disabled Input/Textarea do not accept typing.
	clickRole(t, tt, ui.RoleTextField, "DisInput")
	tt.Type("nope")
	if vDis != "Disabled text" {
		t.Fatalf("disabled input should ignore typing, got %q", vDis)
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

	clickRole(t, tt, ui.RolePopUpButton, "Choose")
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("select Beta: %v", err)
	}
	if val != "b" {
		t.Fatalf("expected value=b, got %q", val)
	}
}

func TestSelectDefaultPlaceholder(t *testing.T) {
	tok := theme.LightPaper()
	val := ""
	opts := []SelectOption{
		{Value: "a", Label: "Alpha"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Select(c, "placeholder", &val, opts, SelectProps{Label: "Item"})
		})
	}, 320, 120)
	tt.Frame()

	if !tt.HasText("Select...") {
		t.Fatalf("expected English default placeholder %q, texts=%q", "Select...", tt.Texts())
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

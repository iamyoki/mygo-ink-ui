package forms

import (
	"strings"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func comboboxTestOptions() []SelectOption {
	return []SelectOption{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
		{Value: "c", Label: "Gamma"},
	}
}

func TestComboboxFilterAndChoose(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "fruit", &val, opts, ComboboxProps{
				Label:       "Favorite",
				Placeholder: "Choose a fruit...",
			})
		})
	}, 320, 300)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Favorite")
	if !ok {
		t.Fatalf("combobox accessible node Favorite not found, texts=%q", tt.Texts())
	}
	if info.Value != "Alpha" {
		t.Fatalf("expected selected label Alpha in the input, got value %q", info.Value)
	}
	if err := tt.Click("Favorite"); err != nil {
		t.Fatalf("open combobox: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"Beta", "Gamma"} {
		if !tt.HasText(want) {
			t.Errorf("expected popup option %q, texts=%q", want, tt.Texts())
		}
	}

	// Typing replaces the selected label (select-all on open) and filters options.
	tt.Type("ga")
	tt.Frame()
	if !tt.HasText("Gamma") {
		t.Fatalf("filter should keep Gamma, texts=%q", tt.Texts())
	}
	if tt.HasText("Beta") {
		t.Errorf("filter should hide Beta, texts=%q", tt.Texts())
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "c" {
		t.Fatalf("Enter on filtered Gamma should set value c, got %q", val)
	}
	if !tt.Focused("Favorite") {
		t.Error("input should keep focus after choosing")
	}
	if tt.HasText("Beta") {
		t.Error("popup should close after choosing")
	}
}

func TestComboboxKeyboardNavigationAndEscape(t *testing.T) {
	tok := theme.LightPaper()
	val := ""
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "nav", &val, opts, ComboboxProps{Label: "Pick"})
		})
	}, 320, 300)
	tt.Frame()

	if err := tt.Click("Pick"); err != nil {
		t.Fatalf("open combobox: %v", err)
	}
	tt.Frame()
	// Down highlights the first option, then the second; Enter chooses it.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "b" {
		t.Fatalf("Down Down Enter should choose Beta, got %q", val)
	}
	if tt.HasText("Gamma") {
		t.Error("popup should close after Enter")
	}

	// Reopen and close with Escape without changing the value.
	if err := tt.Click("Pick"); err != nil {
		t.Fatalf("reopen combobox: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Gamma") {
		t.Fatalf("reopened popup should show Gamma, texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Gamma") {
		t.Error("Escape should close the popup")
	}
	if val != "b" {
		t.Fatalf("Escape should not change value, got %q", val)
	}
}

func TestComboboxClear(t *testing.T) {
	tok := theme.LightPaper()
	val := "b"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "clear", &val, opts, ComboboxProps{Label: "Fruit"})
		})
	}, 320, 220)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox accessible node Fruit not found")
	}
	if info.Value != "Beta" {
		t.Fatalf("expected selected label Beta, got value %q", info.Value)
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click Clear: %v", err)
	}
	tt.Frame()
	if val != "" {
		t.Fatalf("Clear should empty value, got %q", val)
	}
	info, ok = tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox should keep its accessible name after clearing")
	}
	if info.Value != "" {
		t.Errorf("Clear should empty the input text, got value %q", info.Value)
	}
	// External value changes sync back into the input text.
	val = "c"
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox accessible node Fruit not found after external set")
	}
	if info.Value != "Gamma" {
		t.Errorf("external value c should show Gamma, got %q", info.Value)
	}
}

func TestComboboxDisabled(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "disabled", &val, opts, ComboboxProps{Label: "Locked", Disabled: true})
		})
	}, 320, 220)
	tt.Frame()

	_ = tt.Click("Locked")
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if tt.HasText("Beta") || tt.HasText("Gamma") {
		t.Errorf("disabled combobox should not open, texts=%q", tt.Texts())
	}
	if val != "a" {
		t.Fatalf("disabled combobox should not mutate value, got %q", val)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear"); ok {
		t.Error("disabled combobox should not show a Clear action")
	}
}

func TestComboboxErrorAndMetadata(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(12).Children(func() {
			Combobox(c, "error", &val, opts, ComboboxProps{
				Label:       "ErrCombo",
				Description: "选择一项有效内容",
				Error:       "该项不在列表中",
				State:       StateWarning,
				Width:       220,
			})
		})
	}, 360, 240)
	tt.Frame()

	for _, want := range []string{"选择一项有效内容", "该项不在列表中"} {
		if !tt.HasText(want) {
			t.Errorf("expected metadata text %q to render", want)
		}
	}
	info, ok := tt.AccessByRole(ui.RoleComboBox, "ErrCombo")
	if !ok {
		t.Fatal("combobox accessible node ErrCombo not found")
	}
	if !info.Invalid {
		t.Error("combobox with Error should be Invalid for assistive technology")
	}
	if !strings.Contains(info.Description, "该项不在列表中") || !strings.Contains(info.Description, "选择一项有效内容") {
		t.Errorf("expected error and description in accessible Description, got %q", info.Description)
	}
	img := tt.Image()
	if !rectHasColorPad(img, info.Bounds, tok.Palette.Danger, 12, 12) {
		t.Error("combobox with Error should render Danger border")
	}
}

func TestComboboxNoMatchEmptyState(t *testing.T) {
	tok := theme.LightPaper()
	val := ""
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "empty", &val, opts, ComboboxProps{
				Label:       "Search",
				Placeholder: "Search...",
			})
		})
	}, 320, 260)
	tt.Frame()

	if err := tt.Click("Search"); err != nil {
		t.Fatalf("open combobox: %v", err)
	}
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("无匹配结果") {
		t.Fatalf("no match should show compact empty state, texts=%q", tt.Texts())
	}
	if tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Errorf("no match should hide all options, texts=%q", tt.Texts())
	}
	// Keys have nothing to choose and Escape closes the empty popup.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "" {
		t.Fatalf("Enter with no match should keep value empty, got %q", val)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("无匹配结果") {
		t.Error("Escape should close the empty popup")
	}
}

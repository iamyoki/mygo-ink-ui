package forms

import (
	"strings"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func checkboxGroupSelected(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func TestCheckboxGroupMultiSelectToggle(t *testing.T) {
	tok := theme.LightPaper()
	selected := []string{"email"}
	options := []CheckboxOption{
		{Value: "email", Label: "Email alerts"},
		{Value: "sms", Label: "SMS alerts"},
		{Value: "push", Label: "Push alerts", Disabled: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			CheckboxGroup(c, &selected, options, CheckboxGroupProps{Label: "Notifications"})
		})
	}, 360, 240)
	tt.Frame()

	group, ok := tt.AccessByRole(ui.RoleGroup, "Notifications")
	if !ok {
		t.Fatal("expected accessible group named Notifications")
	}
	_ = group

	emailInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Email alerts")
	if !ok {
		t.Fatal("expected accessible Email alerts checkbox")
	}
	if !emailInfo.Checked {
		t.Error("Email alerts should reflect initial selected value")
	}

	if err := tt.Click("SMS alerts"); err != nil {
		t.Fatalf("click SMS alerts: %v", err)
	}
	tt.Frame()
	if !checkboxGroupSelected(selected, "sms") {
		t.Fatalf("clicking SMS alerts should add sms, got %v", selected)
	}
	smsInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "SMS alerts")
	if !ok || !smsInfo.Checked {
		t.Error("SMS alerts should be checked after click")
	}

	if err := tt.Click("Email alerts"); err != nil {
		t.Fatalf("click Email alerts: %v", err)
	}
	tt.Frame()
	if checkboxGroupSelected(selected, "email") {
		t.Fatalf("clicking Email alerts should remove email, got %v", selected)
	}
	if len(selected) != 1 || selected[0] != "sms" {
		t.Fatalf("expected only sms selected, got %v", selected)
	}

	if err := tt.Click("Push alerts"); err != nil {
		t.Fatalf("click disabled Push alerts: %v", err)
	}
	tt.Frame()
	if checkboxGroupSelected(selected, "push") {
		t.Fatalf("disabled option should not be selectable, got %v", selected)
	}
}

func TestCheckboxGroupDisabledPropagation(t *testing.T) {
	tok := theme.LightPaper()
	selected := []string{"a"}
	options := []CheckboxOption{
		{Value: "a", Label: "Locked A"},
		{Value: "b", Label: "Locked B"},
		{Value: "c", Label: "Locked C"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			CheckboxGroup(c, &selected, options, CheckboxGroupProps{Label: "Locked", Disabled: true})
		})
	}, 320, 220)
	tt.Frame()

	for _, name := range []string{"Locked A", "Locked B", "Locked C"} {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok {
			t.Fatalf("expected accessible checkbox %q", name)
		}
		if !info.Disabled {
			t.Errorf("option %q should be disabled when group is disabled", name)
		}
	}

	_ = tt.Click("Locked B")
	_ = tt.Click("Locked A")
	tt.Frame()
	if len(selected) != 1 || selected[0] != "a" {
		t.Fatalf("group-level Disabled should block all toggles, got %v", selected)
	}
}

func TestCheckboxGroupKeyboardToggle(t *testing.T) {
	tok := theme.LightPaper()
	selected := []string{}
	options := []CheckboxOption{
		{Value: "paper", Label: "Paper grain"},
		{Value: "ink", Label: "Ink dither"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			CheckboxGroup(c, &selected, options, CheckboxGroupProps{Label: "Effects", Horizontal: true})
		})
	}, 360, 160)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Paper grain") {
		t.Fatalf("Tab should focus first option, focused=%v", tt.Focused("Paper grain"))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !checkboxGroupSelected(selected, "paper") {
		t.Fatalf("Space should toggle focused option, got %v", selected)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !checkboxGroupSelected(selected, "ink") {
		t.Fatalf("Enter should toggle second option, got %v", selected)
	}
}

func TestCheckboxGroupFieldErrorState(t *testing.T) {
	tok := theme.LightPaper()
	selected := []string{}
	options := []CheckboxOption{
		{Value: "terms", Label: "Accept terms"},
		{Value: "news", Label: "Subscribe"},
	}
	const desc = "请选择至少一项"
	const errText = "至少选择一项"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			CheckboxGroup(c, &selected, options, CheckboxGroupProps{
				Label:       "Preferences",
				Description: desc,
				Error:       errText,
				State:       StateWarning,
				Width:       240,
			})
			CheckboxGroup(c, &selected, []CheckboxOption{
				{Value: "w", Label: "Warned option"},
			}, CheckboxGroupProps{
				Label: "WarnOnly",
				State: StateWarning,
			})
		})
	}, 360, 320)
	tt.Frame()

	if !tt.HasText(desc) {
		t.Fatal("expected description text to render")
	}
	if !tt.HasText(errText) {
		t.Fatal("expected error text to render")
	}

	img := tt.Image()
	errRect, ok := tt.Find(errText)
	if !ok {
		t.Fatal("error text rect not found")
	}
	if !rectHasColor(img, errRect, tok.Palette.Danger, 12) {
		t.Error("error text should render in Danger color")
	}
	descRect, ok := tt.Find(desc)
	if !ok {
		t.Fatal("description text rect not found")
	}
	if descRect.Y >= errRect.Y {
		t.Errorf("description should render above error: desc y=%.1f, error y=%.1f", descRect.Y, errRect.Y)
	}

	// Non-empty Error escalates StateWarning to danger chrome on option boxes.
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	if !ok {
		t.Fatal("Accept terms checkbox not found")
	}
	if !rectHasColor(img, info.Bounds, tok.Palette.Danger, 12) {
		t.Error("errored group option should render Danger border")
	}

	group, ok := tt.AccessByRole(ui.RoleGroup, "Preferences")
	if !ok {
		t.Fatal("Preferences group not found")
	}
	if !group.Invalid {
		t.Error("group with Error should be Invalid for assistive technology")
	}
	if !strings.Contains(group.Description, errText) || !strings.Contains(group.Description, desc) {
		t.Errorf("expected error and description on group, got %q", group.Description)
	}

	// Warning state without Error keeps the Warning border on options.
	warnInfo, ok := tt.AccessByRole(ui.RoleCheckBox, "Warned option")
	if !ok {
		t.Fatal("Warned option checkbox not found")
	}
	if !rectHasColor(img, warnInfo.Bounds, tok.Palette.Warning, 12) {
		t.Error("warning group option should render Warning border")
	}
}

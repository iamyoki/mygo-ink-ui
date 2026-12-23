package forms

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func colorNear(px color.Color, target ui.Color, tol int) bool {
	r, g, b, _ := px.RGBA()
	dr := int(r>>8) - int(target.R)
	dg := int(g>>8) - int(target.G)
	db := int(b>>8) - int(target.B)
	return dr*dr+dg*dg+db*db <= tol*tol
}

func rectHasColorPad(img image.Image, rect ui.Rect, target ui.Color, tol, pad int) bool {
	b := img.Bounds()
	x0 := max(b.Min.X, int(rect.X)-pad)
	y0 := max(b.Min.Y, int(rect.Y)-pad)
	x1 := min(b.Max.X, int(rect.X+rect.W)+pad)
	y1 := min(b.Max.Y, int(rect.Y+rect.H)+pad)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if colorNear(img.At(x, y), target, tol) {
				return true
			}
		}
	}
	return false
}

func rectHasColor(img image.Image, rect ui.Rect, target ui.Color, tol int) bool {
	return rectHasColorPad(img, rect, target, tol, 2)
}

func clickRole(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("accessible %v %q not found", role, name)
	}
	tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
}

func TestFieldDescriptionAndErrorRender(t *testing.T) {
	tok := theme.LightPaper()
	email := "bad"
	note := "x"
	themeVal := "cobalt"
	choice := "opt1"
	opts := []SelectOption{
		{Value: "cobalt", Label: "Cobalt"},
		{Value: "pine", Label: "Pine"},
	}
	radioOpts := []RadioOption{
		{Value: "opt1", Label: "First"},
		{Value: "opt2", Label: "Second"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			Input(c, &email, InputProps{
				Label:       "Email",
				Description: "我们不会公开你的邮箱",
				Error:       "邮箱格式不正确",
				State:       StateWarning,
				Width:       240,
			})
			Textarea(c, &note, TextareaProps{
				Label:       "Bio",
				Description: "最多 200 字",
				Error:       "内容过短",
				Width:       240,
			})
			Select(c, "ff-sel", &themeVal, opts, SelectProps{
				Label:       "Theme",
				Description: "选择主题色",
				Error:       "请选择有效项",
				State:       StateWarning,
				Width:       240,
			})
			RadioGroup(c, &choice, radioOpts, RadioGroupProps{
				Label:       "Plan",
				Description: "可随时取消",
				Error:       "必须选择一项",
				State:       StateWarning,
				Width:       240,
			})
		})
	}, 360, 640)
	tt.Frame()

	for _, want := range []string{
		"我们不会公开你的邮箱", "邮箱格式不正确",
		"最多 200 字", "内容过短",
		"选择主题色", "请选择有效项",
		"可随时取消", "必须选择一项",
	} {
		if !tt.HasText(want) {
			t.Errorf("expected metadata text %q to render", want)
		}
	}

	// Error text uses the Danger token.
	img := tt.Image()
	for _, errText := range []string{"邮箱格式不正确", "内容过短", "请选择有效项", "必须选择一项"} {
		r, ok := tt.Find(errText)
		if !ok {
			t.Fatalf("error text %q not found", errText)
		}
		if !rectHasColor(img, r, tok.Palette.Danger, 12) {
			t.Errorf("error text %q should render in Danger color", errText)
		}
	}
	// Description text uses the muted caption token.
	if r, ok := tt.Find("我们不会公开你的邮箱"); !ok {
		t.Fatal("description text not found")
	} else if !rectHasColor(img, r, tok.Palette.TextMuted, 12) {
		t.Error("description should render in TextMuted color")
	}
}

func TestFieldErrorAutoStateChrome(t *testing.T) {
	tok := theme.LightPaper()
	email := "bad"
	note := "x"
	themeVal := "cobalt"
	choice := "opt1"
	opts := []SelectOption{{Value: "cobalt", Label: "Cobalt"}}
	radioOpts := []RadioOption{
		{Value: "opt1", Label: "First"},
		{Value: "opt2", Label: "Second"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			Input(c, &email, InputProps{Label: "ErrInput", Error: "bad email", State: StateWarning})
			Textarea(c, &note, TextareaProps{Label: "ErrArea", Error: "bad note", State: StateWarning})
			Select(c, "err-sel", &themeVal, opts, SelectProps{Label: "ErrSelect", Error: "bad theme", State: StateWarning})
			RadioGroup(c, &choice, radioOpts, RadioGroupProps{State: StateError})
		})
	}, 360, 420)
	tt.Frame()

	img := tt.Image()
	for _, name := range []string{"ErrInput", "ErrArea", "ErrSelect"} {
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("accessible node %q not found", name)
		}
		if !rectHasColorPad(img, info.Bounds, tok.Palette.Danger, 12, 12) {
			t.Errorf("%s with non-empty Error should render Danger border", name)
		}
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, "First")
	if !ok {
		t.Fatal("radio First not found")
	}
	if !rectHasColor(img, info.Bounds, tok.Palette.Danger, 12) {
		t.Error("RadioGroup StateError should render Danger radio border")
	}
}

func TestFieldStatePrecedence(t *testing.T) {
	tok := theme.LightPaper()
	cases := []struct {
		state ValidationState
		err   string
		want  ValidationState
	}{
		{StateDefault, "", StateDefault},
		{StateWarning, "", StateWarning},
		{StateError, "", StateError},
		{StateDefault, "required", StateError},
		{StateWarning, "required", StateError},
		{StateError, "required", StateError},
	}
	for _, tc := range cases {
		if got := effectiveState(tc.state, tc.err); got != tc.want {
			t.Errorf("effectiveState(%v, %q) = %v, want %v", tc.state, tc.err, got, tc.want)
		}
	}

	// Disabled wins over error, error wins over focus, warning wins over focus.
	if fc := resolveFieldChrome(tok, true, StateError, true); fc.Border != tok.Palette.Divider || fc.Text != disabledInk(tok.Palette) {
		t.Errorf("disabled should override error/focus, got %+v", fc)
	}
	if fc := resolveFieldChrome(tok, false, StateError, true); fc.Border != tok.Palette.Danger {
		t.Errorf("error should override focus, got %v", fc.Border)
	}
	if fc := resolveFieldChrome(tok, false, StateWarning, true); fc.Border != tok.Palette.Warning {
		t.Errorf("warning should override focus, got %v", fc.Border)
	}
	if fc := resolveFieldChrome(tok, false, StateDefault, true); fc.Border != tok.Palette.Accent {
		t.Errorf("focus should use accent border in default state, got %v", fc.Border)
	}
	// A non-empty Error escalates warning to error chrome.
	meta := fieldMeta{State: StateWarning, Error: "required"}
	if fc := resolveFieldChrome(tok, false, meta.state(), false); fc.Border != tok.Palette.Danger {
		t.Errorf("meta.Error should escalate to error border, got %v", fc.Border)
	}
}

func TestFieldMetadataWidthAlignsToControl(t *testing.T) {
	tok := theme.LightPaper()
	val := "value"
	desc := "这是一段足够长的字段说明文案，用于验证元数据文本与控件同宽并自动换行显示在控件下方。"
	errText := "这是一段足够长的错误提示文案，用于验证错误提示与控件同宽。"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Input(c, &val, InputProps{Label: "Sized", Description: desc, Error: errText, Width: 180})
		})
	}, 420, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleTextField, "Sized")
	if !ok {
		t.Fatal("Sized input not found")
	}
	dr, ok := tt.Find(desc)
	if !ok {
		t.Fatal("description text not found")
	}
	if dr.Y < info.Bounds.Y+info.Bounds.H-1 {
		t.Errorf("description should render below the control: control bottom %.1f, description top %.1f", info.Bounds.Y+info.Bounds.H, dr.Y)
	}
	// Width constrains the frame: metadata text stays inside the 180 DIP control width.
	if dr.W > 181 {
		t.Errorf("description should not exceed control width 180, got %.1f", dr.W)
	}
	if dr.X < 15 || dr.X > 17 {
		t.Errorf("description should align with control left edge 16, got x=%.1f", dr.X)
	}
	er, ok := tt.Find(errText)
	if !ok {
		t.Fatal("error text not found")
	}
	if er.Y < dr.Y+dr.H-1 {
		t.Errorf("error should render below description: description bottom %.1f, error top %.1f", dr.Y+dr.H, er.Y)
	}
	if er.W > 181 {
		t.Errorf("error should not exceed control width 180, got %.1f", er.W)
	}
	if er.X < 15 || er.X > 17 {
		t.Errorf("error should align with control left edge 16, got x=%.1f", er.X)
	}
	// Locate the Danger border box: Width should still constrain the control body to 180.
	img := tt.Image()
	b := img.Bounds()
	bx0, bx1 := b.Max.X, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if colorNear(img.At(x, y), tok.Palette.Danger, 12) {
				if x < bx0 {
					bx0 = x
				}
				if x > bx1 {
					bx1 = x
				}
			}
		}
	}
	if bx1 < 0 {
		t.Fatal("could not locate Danger control border")
	}
	if got := bx1 - bx0 + 1; got < 179 || got > 182 {
		t.Fatalf("control body plus border should be 180 wide, got %d", got)
	}
}

func TestInputSuffixLayoutAndInteraction(t *testing.T) {
	tok := theme.LightPaper()
	val := "12"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Input(c, &val, InputProps{Label: "Amount", Prefix: "$", Suffix: "kg", Clearable: true, Width: 220})
		})
	}, 320, 120)
	tt.Frame()

	if !tt.HasText("$") || !tt.HasText("kg") {
		t.Fatal("expected both Prefix and Suffix to render")
	}
	pre, okPre := tt.Find("$")
	suf, okSuf := tt.Find("kg")
	if !okPre || !okSuf {
		t.Fatal("prefix/suffix text rects not found")
	}
	if suf.X <= pre.X {
		t.Fatalf("suffix should sit after prefix: prefix x=%.1f, suffix x=%.1f", pre.X, suf.X)
	}

	// Clicking the field still focuses it (suffix does not steal focus).
	clickRole(t, tt, ui.RoleTextField, "Amount")
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "Amount")
	if !ok {
		t.Fatal("Amount input not found")
	}
	if !info.Focused {
		t.Error("input should be focused after click")
	}
	// Suffix stays rendered in focused state and clearable remains clickable.
	if !tt.HasText("kg") {
		t.Error("suffix disappeared in focused state")
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click Clear: %v", err)
	}
	tt.Frame()
	if val != "" {
		t.Fatalf("Clearable should clear value even with suffix, got %q", val)
	}
	if !tt.HasText("kg") {
		t.Error("suffix should remain after clearing")
	}
	// Typing still works after clearing.
	clickRole(t, tt, ui.RoleTextField, "Amount")
	tt.Type("7")
	if val != "7" {
		t.Fatalf("expected typed value 7, got %q", val)
	}
}

func TestFieldLabelRendersAboveControl(t *testing.T) {
	tok := theme.LightPaper()
	val := "12"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Input(c, &val, InputProps{
				Label:       "Weight",
				Description: "Used on receipts",
				Error:       "Must be positive",
				Width:       240,
			})
		})
	}, 420, 240)
	tt.Frame()

	control, ok := tt.AccessByRole(ui.RoleTextField, "Weight")
	if !ok {
		t.Fatal("Weight input not found")
	}
	label, ok := tt.Find("Weight")
	if !ok {
		t.Fatal("visible field label not found")
	}
	if label.Y+label.H > control.Bounds.Y+1 {
		t.Errorf("label should render above control: label bottom %.1f, control top %.1f", label.Y+label.H, control.Bounds.Y)
	}
	if label.X < 15 || label.X > 17 {
		t.Errorf("label should align with control left edge 16, got x=%.1f", label.X)
	}
	img := tt.Image()
	if !rectHasColor(img, label, tok.Palette.Text, 12) {
		t.Error("enabled field label should render in Text color")
	}
	desc, ok := tt.Find("Used on receipts")
	if !ok {
		t.Fatal("description not found")
	}
	errRect, ok := tt.Find("Must be positive")
	if !ok {
		t.Fatal("error not found")
	}
	if desc.Y < control.Bounds.Y+control.Bounds.H-1 {
		t.Errorf("description should render below control: control bottom %.1f, desc top %.1f", control.Bounds.Y+control.Bounds.H, desc.Y)
	}
	if errRect.Y < desc.Y+desc.H-1 {
		t.Errorf("error should render below description: desc bottom %.1f, error top %.1f", desc.Y+desc.H, errRect.Y)
	}
}

func TestDisabledFieldDimsLabelAndError(t *testing.T) {
	tok := theme.LightPaper()
	val := "0"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Input(c, &val, InputProps{
				Label:       "Locked weight",
				Description: "Quiet helper copy",
				Error:       "Quiet error copy",
				Disabled:    true,
				Width:       240,
			})
		})
	}, 420, 240)
	tt.Frame()

	img := tt.Image()
	dim := disabledInk(tok.Palette)
	for _, text := range []string{"Locked weight", "Quiet helper copy", "Quiet error copy"} {
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("disabled field text %q not found", text)
		}
		if rectHasColor(img, r, tok.Palette.Danger, 12) {
			t.Errorf("disabled field text %q must not render in Danger color", text)
		}
		if !rectHasColor(img, r, dim, 18) {
			t.Errorf("disabled field text %q should render in disabled ink", text)
		}
	}
}

func TestFieldAccessibilityLabelFallbackAndMetadata(t *testing.T) {
	tok := theme.LightPaper()
	v1 := "a"
	v2 := "b"
	note := "c"
	sel := "opt1"
	choice := "r1"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			Input(c, &v1, InputProps{Placeholder: "邮箱地址", Description: "用于登录", Error: "邮箱格式不正确"})
			Input(c, &v2, InputProps{Prefix: "PRE"})
			Input(c, &v2, InputProps{})
			Textarea(c, &note, TextareaProps{})
			Select(c, "a11y-sel", &sel, []SelectOption{{Value: "opt1", Label: "Opt1"}})
			RadioGroup(c, &choice, []RadioOption{{Value: "r1", Label: "R1"}, {Value: "r2", Label: "R2"}}, RadioGroupProps{
				Description: "选择套餐",
				Error:       "必须选择一项",
			})
		})
	}, 360, 520)
	tt.Frame()

	for _, tc := range []struct {
		role ui.Role
		name string
	}{
		{ui.RoleTextField, "邮箱地址"},
		{ui.RoleTextField, "PRE"},
		{ui.RoleTextField, "Input"},
		{ui.RoleTextField, "Textarea"},
		{ui.RolePopUpButton, "Select"},
		{ui.RoleRadioGroup, "RadioGroup"},
	} {
		if _, ok := tt.AccessByRole(tc.role, tc.name); !ok {
			t.Errorf("expected accessible %v named %q", tc.role, tc.name)
		}
	}

	info, ok := tt.AccessByRole(ui.RoleTextField, "邮箱地址")
	if !ok {
		t.Fatal("fallback-labeled input not found")
	}
	if !info.Invalid {
		t.Error("input with Error should be Invalid for assistive technology")
	}
	if !strings.Contains(info.Description, "邮箱格式不正确") || !strings.Contains(info.Description, "用于登录") {
		t.Errorf("expected error and description in accessible Description, got %q", info.Description)
	}

	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "RadioGroup")
	if !ok {
		t.Fatal("radio group accessible node not found")
	}
	if !group.Invalid {
		t.Error("radio group with Error should be Invalid for assistive technology")
	}
}

func TestFieldMetadataControlsStayInteractive(t *testing.T) {
	tok := theme.LightPaper()
	sel := "a"
	choice := "opt1"
	opts := []SelectOption{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
	}
	radioOpts := []RadioOption{
		{Value: "opt1", Label: "First"},
		{Value: "opt2", Label: "Second"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			Select(c, "meta-sel", &sel, opts, SelectProps{
				Label:       "Choose",
				Description: "选择一项",
				Error:       "必选项",
			})
			RadioGroup(c, &choice, radioOpts, RadioGroupProps{
				Label:       "Plan",
				Description: "选择套餐",
				Error:       "必须选择一项",
			})
		})
	}, 360, 320)
	tt.Frame()

	clickRole(t, tt, ui.RolePopUpButton, "Choose")
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("select Beta with metadata: %v", err)
	}
	if sel != "b" {
		t.Fatalf("expected select value b, got %q", sel)
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatalf("click radio with metadata: %v", err)
	}
	if choice != "opt2" {
		t.Fatalf("expected radio value opt2, got %q", choice)
	}
}

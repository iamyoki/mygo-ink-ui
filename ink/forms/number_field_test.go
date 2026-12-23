package forms

import (
	"strings"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func numberFieldPtr[T any](v T) *T { return &v }

func TestNumberFieldStepperAndBounds(t *testing.T) {
	tok := theme.LightPaper()
	val := 1.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			NumberField(c, "qty", &val, NumberFieldProps{Label: "Quantity", Min: numberFieldPtr(0.0), Max: numberFieldPtr(2.0), Step: 1})
		})
	}, 320, 120)
	tt.Frame()

	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase: %v", err)
	}
	if val != 2 {
		t.Fatalf("Increase from 1 should reach 2, got %v", val)
	}
	tt.Frame()
	if up, ok := tt.Access("Increase"); !ok || !up.Disabled {
		t.Errorf("Increase should be disabled at Max: %+v ok=%v", up, ok)
	}
	_ = tt.Click("Increase")
	if val != 2 {
		t.Fatalf("Increase at Max should keep 2, got %v", val)
	}

	if err := tt.Click("Decrease"); err != nil {
		t.Fatalf("click Decrease: %v", err)
	}
	if err := tt.Click("Decrease"); err != nil {
		t.Fatalf("click Decrease again: %v", err)
	}
	tt.Frame()
	if val != 0 {
		t.Fatalf("Decrease twice from 2 should clamp to 0, got %v", val)
	}
	if down, ok := tt.Access("Decrease"); !ok || !down.Disabled {
		t.Errorf("Decrease should be disabled at Min: %+v ok=%v", down, ok)
	}
	_ = tt.Click("Decrease")
	if val != 0 {
		t.Fatalf("Decrease at Min should keep 0, got %v", val)
	}
}

func TestNumberFieldKeyboardSteppingAndTyping(t *testing.T) {
	tok := theme.LightPaper()
	val := 5.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			NumberField(c, "count", &val, NumberFieldProps{Label: "Count", Min: numberFieldPtr(0.0), Max: numberFieldPtr(10.0), Step: 1})
		})
	}, 320, 120)
	tt.Frame()

	if err := tt.Click("Count"); err != nil {
		t.Fatalf("click Count: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	if val != 6 {
		t.Fatalf("Up from 5 should step to 6, got %v", val)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if val != 4 {
		t.Fatalf("Down twice from 6 should reach 4, got %v", val)
	}

	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("7")
	if val != 7 {
		t.Fatalf("typed 7 should apply, got %v", val)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99")
	if val != 7 {
		t.Fatalf("typed 99 is out of range and should keep 7, got %v", val)
	}
	tt.Key(0, ui.KeyUp)
	if val != 8 {
		t.Fatalf("Up after rejected input should step from legal value 7 to 8, got %v", val)
	}
}

func TestNumberFieldPrecisionSuffixAndClamp(t *testing.T) {
	tok := theme.LightPaper()
	val := 1.5
	hi := 99.0
	lo := -5.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			NumberField(c, "weight", &val, NumberFieldProps{
				Label:  "Weight",
				Suffix: "kg",
				Min:    numberFieldPtr(0.0),
				Max:    numberFieldPtr(10.0),
				Step:   0.25,
			})
			NumberField(c, "hi", &hi, NumberFieldProps{Label: "High", Min: numberFieldPtr(0.0), Max: numberFieldPtr(10.0), Step: 1, Precision: numberFieldPtr(1)})
			NumberField(c, "lo", &lo, NumberFieldProps{Label: "Low", Min: numberFieldPtr(0.0), Max: numberFieldPtr(10.0), Step: 1})
		})
	}, 360, 260)
	tt.Frame()

	if hi != 10 {
		t.Errorf("initial value above Max should clamp to 10, got %v", hi)
	}
	if lo != 0 {
		t.Errorf("initial value below Min should clamp to 0, got %v", lo)
	}
	if !tt.HasText("kg") {
		t.Fatal("suffix kg should render")
	}
	suf, ok := tt.Find("kg")
	if !ok {
		t.Fatal("suffix rect not found")
	}
	up, ok := tt.Access("Increase")
	if !ok {
		t.Fatal("Increase button not found")
	}
	if suf.X+suf.W > up.Bounds.X+1 {
		t.Errorf("suffix should sit before stepper buttons: suffix right %.1f, Increase left %.1f", suf.X+suf.W, up.Bounds.X)
	}

	weight, ok := tt.AccessByRole(ui.RoleTextField, "Weight")
	if !ok {
		t.Fatal("Weight field not accessible")
	}
	if weight.Value != "1.50" {
		t.Errorf("Weight should format with inferred precision 2, got %q", weight.Value)
	}
	high, ok := tt.AccessByRole(ui.RoleTextField, "High")
	if !ok {
		t.Fatal("High field not accessible")
	}
	if high.Value != "10.0" {
		t.Errorf("High should format with explicit Precision 1, got %q", high.Value)
	}
	low, ok := tt.AccessByRole(ui.RoleTextField, "Low")
	if !ok {
		t.Fatal("Low field not accessible")
	}
	if low.Value != "0" {
		t.Errorf("Low should format with precision 0, got %q", low.Value)
	}

	// Arrow key stepping uses the configured Step and inferred precision.
	if err := tt.Click("Weight"); err != nil {
		t.Fatalf("click Weight: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	if val != 1.75 {
		t.Fatalf("Up from 1.5 with Step 0.25 should reach 1.75, got %v", val)
	}
}

func TestNumberFieldSingleSidedMin(t *testing.T) {
	tok := theme.LightPaper()
	val := 2.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			NumberField(c, "min-only", &val, NumberFieldProps{
				Label: "MinOnly",
				Min:   numberFieldPtr(0.0),
				Step:  1,
			})
		})
	}, 320, 140)
	tt.Frame()

	if err := tt.Click("MinOnly"); err != nil {
		t.Fatalf("click MinOnly: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if val != 0 {
		t.Fatalf("single-sided Min should clamp at 0, got %v", val)
	}
	tt.Frame()
	if down, ok := tt.Access("Decrease"); !ok || !down.Disabled {
		t.Errorf("Decrease should disable at single-sided Min: %+v ok=%v", down, ok)
	}
	if up, ok := tt.Access("Increase"); !ok || up.Disabled {
		t.Errorf("Increase should stay enabled with only Min set: %+v ok=%v", up, ok)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("-1")
	tt.Frame()
	if val != 0 {
		t.Fatalf("typing below single-sided Min should be rejected, got %v", val)
	}
}

func TestNumberFieldSingleSidedMax(t *testing.T) {
	tok := theme.LightPaper()
	val := 9.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			NumberField(c, "max-only", &val, NumberFieldProps{
				Label: "MaxOnly",
				Max:   numberFieldPtr(10.0),
				Step:  1,
			})
		})
	}, 320, 140)
	tt.Frame()

	if err := tt.Click("MaxOnly"); err != nil {
		t.Fatalf("click MaxOnly: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	if val != 10 {
		t.Fatalf("single-sided Max should clamp at 10, got %v", val)
	}
	tt.Frame()
	if inc, ok := tt.Access("Increase"); !ok || !inc.Disabled {
		t.Errorf("Increase should disable at single-sided Max: %+v ok=%v", inc, ok)
	}
	if down, ok := tt.Access("Decrease"); !ok || down.Disabled {
		t.Errorf("Decrease should stay enabled with only Max set: %+v ok=%v", down, ok)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if val != 8 {
		t.Fatalf("single-sided Max should allow stepping below, got %v", val)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99")
	tt.Frame()
	if val != 8 {
		t.Fatalf("typing above single-sided Max should be rejected, got %v", val)
	}
}

func TestNumberFieldEqualBoundsAndPrecisionZero(t *testing.T) {
	tok := theme.LightPaper()
	exact := 9.0
	whole := 1.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			NumberField(c, "exact", &exact, NumberFieldProps{
				Label: "Exact",
				Min:   numberFieldPtr(5.0),
				Max:   numberFieldPtr(5.0),
				Step:  1,
			})
			NumberField(c, "whole", &whole, NumberFieldProps{
				Label:     "Whole",
				Step:      0.6,
				Precision: numberFieldPtr(0),
			})
		})
	}, 340, 220)
	tt.Frame()

	// Equal Min/Max clamps to that exact value and disables both steppers.
	if exact != 5 {
		t.Fatalf("equal bounds should clamp initial 9 to 5, got %v", exact)
	}
	tt.Frame()
	exactDec, ok := tt.Access("Decrease")
	if !ok || !exactDec.Disabled {
		t.Errorf("Decrease should disable at equal bounds: %+v ok=%v", exactDec, ok)
	}
	exactInc, ok := tt.Access("Increase")
	if !ok || !exactInc.Disabled {
		t.Errorf("Increase should disable at equal bounds: %+v ok=%v", exactInc, ok)
	}
	if err := tt.Click("Exact"); err != nil {
		t.Fatalf("click Exact: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("6")
	tt.Frame()
	if exact != 5 {
		t.Fatalf("typing above equal bounds should be rejected, got %v", exact)
	}

	// Explicit Precision 0 is honored even when Step has decimals.
	wholeInfo, ok := tt.AccessByRole(ui.RoleTextField, "Whole")
	if !ok {
		t.Fatal("Whole field not accessible")
	}
	if wholeInfo.Value != "1" {
		t.Fatalf("Precision 0 should format without decimals, got %q", wholeInfo.Value)
	}
	if err := tt.Click("Whole"); err != nil {
		t.Fatalf("click Whole: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if whole != 2 {
		t.Fatalf("Up from 1 with Step 0.6 and Precision 0 should round to 2, got %v", whole)
	}
	wholeInfo, _ = tt.AccessByRole(ui.RoleTextField, "Whole")
	if wholeInfo.Value != "2" {
		t.Fatalf("Precision 0 should keep formatting integer, got %q", wholeInfo.Value)
	}
}

func TestNumberFieldDisabledAndErrorState(t *testing.T) {
	tok := theme.LightPaper()
	disVal := 4.0
	errVal := 3.0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			NumberField(c, "disabled", &disVal, NumberFieldProps{
				Label:    "DisabledQty",
				Min:      numberFieldPtr(0.0),
				Max:      numberFieldPtr(10.0),
				Step:     1,
				Disabled: true,
			})
			NumberField(c, "error", &errVal, NumberFieldProps{
				Label:       "ErrorQty",
				Description: "请输入有效数量",
				Error:       "数量超出库存",
				State:       StateWarning,
				Min:         numberFieldPtr(0.0),
				Max:         numberFieldPtr(10.0),
				Step:        1,
			})
		})
	}, 360, 260)
	tt.Frame()

	dis, ok := tt.AccessByRole(ui.RoleTextField, "DisabledQty")
	if !ok {
		t.Fatal("DisabledQty not accessible")
	}
	if !dis.Disabled {
		t.Error("DisabledQty should be disabled for assistive technology")
	}
	if inc, ok := tt.Access("Increase"); !ok || !inc.Disabled {
		t.Errorf("stepper buttons should be disabled with the field: %+v ok=%v", inc, ok)
	}
	_ = tt.Click("Increase")
	tt.Frame()
	if disVal != 4 {
		t.Fatalf("disabled field should ignore step click, got %v", disVal)
	}
	if err := tt.Click("DisabledQty"); err == nil {
		tt.Type("9")
		tt.Frame()
		if disVal != 4 {
			t.Fatalf("disabled field should ignore typing, got %v", disVal)
		}
	}

	if !tt.HasText("请输入有效数量") || !tt.HasText("数量超出库存") {
		t.Fatal("description and error text should render")
	}
	errInfo, ok := tt.AccessByRole(ui.RoleTextField, "ErrorQty")
	if !ok {
		t.Fatal("ErrorQty not accessible")
	}
	if !errInfo.Invalid {
		t.Error("field with Error should be Invalid for assistive technology")
	}
	if !strings.Contains(errInfo.Description, "数量超出库存") || !strings.Contains(errInfo.Description, "请输入有效数量") {
		t.Errorf("accessible Description should include error and description, got %q", errInfo.Description)
	}
	img := tt.Image()
	if !rectHasColorPad(img, errInfo.Bounds, tok.Palette.Danger, 12, 16) {
		t.Error("field with non-empty Error should render Danger border")
	}
	if r, ok := tt.Find("数量超出库存"); !ok {
		t.Fatal("error text not found")
	} else if !rectHasColor(img, r, tok.Palette.Danger, 12) {
		t.Error("error text should render in Danger color")
	}
	if r, ok := tt.Find("请输入有效数量"); !ok {
		t.Fatal("description text not found")
	} else if !rectHasColor(img, r, tok.Palette.TextMuted, 12) {
		t.Error("description text should render in TextMuted color")
	}
}

package feedback

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestAlertAndToastDismiss(t *testing.T) {
	tok := theme.LightPaper()
	alertClosed := false
	toastClosed := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			if Alert(c, "Check ink levels").Title("Notice").Info().Dismissible().Render() {
				alertClosed = true
			}
			if Toast(c, "Saved").Code("OK").Success().Closable().Render() {
				toastClosed = true
			}
		})
	}, 480, 240)
	tt.Frame()

	if err := tt.Click("Dismiss alert"); err != nil {
		t.Fatalf("dismiss alert: %v", err)
	}
	if !alertClosed {
		t.Fatal("expected alert to dismiss")
	}
	if err := tt.Click("Close toast"); err != nil {
		t.Fatalf("close toast: %v", err)
	}
	if !toastClosed {
		t.Fatal("expected toast to dismiss")
	}
}

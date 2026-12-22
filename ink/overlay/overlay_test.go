package overlay

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestModalAndDrawerClose(t *testing.T) {
	tok := theme.LightPaper()
	openModal := true
	openDrawer := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Children(func() {
			Modal(c, &openModal, func() {
				ui.Text(c, "Body")
			}, ModalProps{Title: "Confirm", ShowClose: true})
			Drawer(c, &openDrawer, func() {
				ui.Text(c, "Side")
			}, DrawerProps{Title: "Inspector"})
		})
	}, 640, 480)
	tt.Frame()

	if err := tt.Click("Close dialog"); err != nil {
		t.Fatalf("close modal: %v", err)
	}
	if openModal {
		t.Fatal("expected modal to close")
	}

	openDrawer = true
	tt.Frame()
	if err := tt.Click("Close drawer"); err != nil {
		t.Fatalf("close drawer: %v", err)
	}
	if openDrawer {
		t.Fatal("expected drawer to close")
	}
}

func TestMenuAndPopover(t *testing.T) {
	tok := theme.LightPaper()
	menuOpen := false
	popOpen := false
	copied := false

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Row(c).Fill().Padding(16).Gap(12).Children(func() {
			Menu(c, &menuOpen, "Actions", []MenuItem{
				{Label: "Duplicate", Shortcut: "⌘D", OnClick: func() { copied = true }},
				{Separator: true},
				{Label: "Delete", Danger: true},
			})
			anchor := actionsBtn(c, "Info", func() { popOpen = !popOpen })
			Popover(c, anchor, &popOpen, func() {
				ui.Text(c, "Popover content")
			})
		})
	}, 480, 260)
	tt.Frame()

	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("open menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatalf("click Duplicate: %v", err)
	}
	if !copied {
		t.Fatal("expected Duplicate callback to fire")
	}
}

func actionsBtn(c *ui.Context, lbl string, onClick func()) ui.Element {
	el := ui.ButtonBase(c).Label(lbl).Padding(6, 12).Children(func() { ui.Text(c, lbl) })
	if el.Clicked() && onClick != nil {
		onClick()
	}
	return el
}

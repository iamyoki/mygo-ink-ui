package data

import (
	"sort"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestTableEmptyState(t *testing.T) {
	tok := theme.LightPaper()
	cols := []TableColumn{{Title: "Name", Sortable: true}}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "empty", cols, 0, func(row, col int) {}, TableProps{
				Label: "Files",
				Empty: EmptyStateProps{
					Icon:        lucide.Inbox(),
					Title:       "No files",
					Description: "Drop a file to get started.",
				},
			}).FillWidth()
		})
	}, 460, 300)
	tt.Frame()

	if !tt.HasText("No files") || !tt.HasText("Drop a file to get started.") {
		t.Fatalf("expected EmptyState copy rendered, got %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "No files"); !ok {
		t.Fatal("empty table should expose the EmptyState group")
	}
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name"); ok {
		t.Fatal("empty table should not render column headers")
	}
}

func TestTableRendersColumnsAndRows(t *testing.T) {
	tok := theme.LightPaper()
	cols := []TableColumn{
		{Title: "Name", Sortable: true},
		{Title: "Kind", Width: 90},
		{Title: "Size", Width: 72, Align: ui.End, Sortable: true, Numeric: true},
	}
	names := []string{"alpha.txt", "beta.txt", "gamma.txt"}
	sizes := []string{"12 KB", "3 KB", "104 KB"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "files", cols, len(names), func(row, col int) {
				switch col {
				case 0:
					ui.Text(c, names[row])
				case 1:
					ui.Text(c, "Document")
				case 2:
					ui.Text(c, sizes[row])
				}
			}, TableProps{Label: "Files"}).FillWidth()
		})
	}, 460, 300)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleTable, "Files"); !ok {
		t.Fatal("expected an accessible table named Files")
	}
	for _, header := range []string{"Name", "Kind", "Size"} {
		if _, ok := tt.AccessByRole(ui.RoleColumnHeader, header); !ok {
			t.Fatalf("expected column header %q", header)
		}
	}
	for _, want := range []string{"alpha.txt", "beta.txt", "gamma.txt", "12 KB", "104 KB"} {
		if !tt.HasText(want) {
			t.Fatalf("expected cell %q rendered, got %v", want, tt.Texts())
		}
	}
	nameRect, _ := tt.Find("alpha.txt")
	sizeRect, _ := tt.Find("12 KB")
	if sizeRect.X <= nameRect.X {
		t.Fatalf("expected Size column to the right of Name: name=%v size=%v", nameRect, sizeRect)
	}
}

func TestTableSorting(t *testing.T) {
	tok := theme.LightPaper()
	cols := []TableColumn{
		{Title: "Name", Sortable: true},
		{Title: "Kind", Width: 90},
		{Title: "Size", Width: 72, Align: ui.End, Sortable: true, Numeric: true},
	}
	sort := TableSort{Column: "Name"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "sort", cols, 3, func(row, col int) {
				ui.Text(c, []string{"alpha", "beta", "gamma"}[row])
			}, TableProps{Label: "Sortable", Sort: &sort}).FillWidth().Height(200)
		})
	}, 460, 300)
	tt.Frame()

	if err := tt.Click("Name"); err != nil {
		t.Fatalf("click Name header: %v", err)
	}
	tt.Frame()
	if sort != (TableSort{Column: "Name", Descending: true}) {
		t.Fatalf("after clicking active Name header, sort = %+v", sort)
	}
	if err := tt.Click("Size"); err != nil {
		t.Fatalf("click Size header: %v", err)
	}
	tt.Frame()
	if sort != (TableSort{Column: "Size"}) {
		t.Fatalf("after clicking Size header, sort = %+v", sort)
	}
	if err := tt.Click("Size"); err != nil {
		t.Fatalf("click Size header again: %v", err)
	}
	tt.Frame()
	if sort != (TableSort{Column: "Size", Descending: true}) {
		t.Fatalf("after second Size click, sort = %+v", sort)
	}
	if err := tt.Click("Kind"); err != nil {
		t.Fatalf("click Kind header: %v", err)
	}
	tt.Frame()
	if sort != (TableSort{Column: "Size", Descending: true}) {
		t.Fatalf("clicking a non-sortable header changed sort to %+v", sort)
	}
	sort = TableSort{Column: "Name"}
	tt.Frame()
	if err := tt.Click("Name"); err != nil {
		t.Fatalf("click Name after external sort change: %v", err)
	}
	tt.Frame()
	if sort != (TableSort{Column: "Name", Descending: true}) {
		t.Fatalf("external sort state not reflected: %+v", sort)
	}
}

func tablePixelMatches(tt *ui.Tester, x, y int, want ui.Color) bool {
	r, g, b, _ := tt.Image().At(x, y).RGBA()
	return channelDiff(r, want.R) <= 2 && channelDiff(g, want.G) <= 2 && channelDiff(b, want.B) <= 2
}

func TestTableSingleSelectionAndActivation(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	cols := []TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 72, Align: ui.End, Numeric: true}}
	names := []string{"alpha", "beta", "gamma"}
	selected := -1
	activated := []int{}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "single", cols, len(names), func(row, col int) {
				if col == 0 {
					ui.Text(c, names[row])
				} else {
					ui.Text(c, "1 KB")
				}
			}, TableProps{
				Label:      "Selectable",
				Selected:   &selected,
				OnActivate: func(row int) { activated = append(activated, row) },
			}).FillWidth().Height(220)
		})
	}, 460, 320)
	tt.Frame()

	if err := tt.Click("beta"); err != nil {
		t.Fatalf("click beta row: %v", err)
	}
	tt.Frame()
	if selected != 1 {
		t.Fatalf("after clicking beta, selected = %d, want 1", selected)
	}
	if len(activated) != 1 || activated[0] != 1 {
		t.Fatalf("click activation = %v, want [1]", activated)
	}

	beta, _ := tt.Find("beta")
	alpha, _ := tt.Find("alpha")
	if !tablePixelMatches(tt, int(beta.X)+80, int(beta.Y+beta.H/2), pal.Surface) {
		t.Fatal("selected row should use lifted Surface plate")
	}
	if !tablePixelMatches(tt, int(alpha.X)+80, int(alpha.Y+alpha.H/2), pal.Background) {
		t.Fatal("unselected row should sit on the Background paper ground")
	}
	if !tablePixelMatches(tt, int(beta.X)-10, int(beta.Y+beta.H/2), pal.Accent) {
		t.Fatal("selected row should show a 5px cobalt square dot")
	}
	if tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) {
		t.Fatal("unselected row should not show a cobalt dot")
	}

	activated = nil
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(activated) != 1 || activated[0] != 1 {
		t.Fatalf("Enter activation = %v, want [1]", activated)
	}

	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if selected != 2 {
		t.Fatalf("Down should choose next row, selected = %d", selected)
	}
	if len(activated) != 1 {
		t.Fatalf("arrow navigation should not activate, got %v", activated)
	}
	activated = nil
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(activated) != 1 || activated[0] != 2 {
		t.Fatalf("Enter after Down activation = %v, want [2]", activated)
	}
}

func TestTableKeyedSingleSelectionFollowsSort(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	cols := []TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 72, Align: ui.End, Numeric: true}}
	names := []string{"alpha", "beta", "gamma"}
	ordered := func(sortOrder TableSort) []string {
		out := append([]string(nil), names...)
		if sortOrder.Column == "" {
			return out
		}
		sort.SliceStable(out, func(i, j int) bool {
			if sortOrder.Descending {
				return out[i] > out[j]
			}
			return out[i] < out[j]
		})
		return out
	}
	sortOrder := TableSort{Column: "Name"}
	selectedKey := "beta"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		rows := ordered(sortOrder)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "keyed-single", cols, len(rows), func(row, col int) {
				if col == 0 {
					ui.Text(c, rows[row])
				} else {
					ui.Text(c, "1 KB")
				}
			}, TableProps{
				Label:       "Keyed selectable",
				Sort:        &sortOrder,
				RowKey:      func(row int) string { return rows[row] },
				SelectedKey: &selectedKey,
			}).FillWidth().Height(220)
		})
	}, 460, 320)
	tt.Frame()

	// Clicking around the selected record still updates the key.
	if err := tt.Click("beta"); err != nil {
		t.Fatalf("click beta: %v", err)
	}
	tt.Frame()
	if selectedKey != "beta" {
		t.Fatalf("clicking beta should keep SelectedKey beta, got %q", selectedKey)
	}
	beta, _ := tt.Find("beta")
	alpha, _ := tt.Find("alpha")
	if !tablePixelMatches(tt, int(beta.X)-10, int(beta.Y+beta.H/2), pal.Accent) {
		t.Fatal("selected key beta should show a cobalt dot")
	}
	if tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) {
		t.Fatal("unselected alpha should not show a cobalt dot")
	}

	// Clicking the Name header sorts descending; the keyed selection must stay
	// on the beta row now that rows have been reordered.
	if err := tt.Click("Name"); err != nil {
		t.Fatalf("click Name header: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sortOrder.Descending {
		t.Fatalf("expected descending sort after header click, got %+v", sortOrder)
	}
	if selectedKey != "beta" {
		t.Fatalf("sorting should keep SelectedKey beta, got %q", selectedKey)
	}
	beta, _ = tt.Find("beta")
	alpha, _ = tt.Find("alpha")
	if !tablePixelMatches(tt, int(beta.X)-10, int(beta.Y+beta.H/2), pal.Accent) {
		t.Fatal("beta should stay selected after sorting descending")
	}
	if tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) {
		t.Fatal("alpha should not become selected after sorting")
	}

	// Choosing a different record updates SelectedKey and stays keyed on the next sort.
	if err := tt.Click("alpha"); err != nil {
		t.Fatalf("click alpha: %v", err)
	}
	tt.Frame()
	if selectedKey != "alpha" {
		t.Fatalf("clicking alpha should set SelectedKey alpha, got %q", selectedKey)
	}
	if err := tt.Click("Name"); err != nil {
		t.Fatalf("click Name header to sort ascending: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if sortOrder.Descending || selectedKey != "alpha" {
		t.Fatalf("ascending sort should keep SelectedKey alpha, got sort=%+v key=%q", sortOrder, selectedKey)
	}
	alpha, _ = tt.Find("alpha")
	beta, _ = tt.Find("beta")
	if !tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) {
		t.Fatal("alpha should stay selected after sorting back ascending")
	}
	if tablePixelMatches(tt, int(beta.X)-10, int(beta.Y+beta.H/2), pal.Accent) {
		t.Fatal("beta should not be selected after choosing alpha")
	}
}

func TestTableMultiSelection(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	cols := []TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 72, Align: ui.End, Numeric: true}}
	names := []string{"alpha", "beta", "gamma"}
	selectedKeys := []string{"alpha", "gamma"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "multi", cols, len(names), func(row, col int) {
				if col == 0 {
					ui.Text(c, names[row])
				} else {
					ui.Text(c, "1 KB")
				}
			}, TableProps{
				Label:        "Multi selectable",
				Multi:        true,
				SelectedKeys: &selectedKeys,
				RowKey:       func(row int) string { return names[row] },
			}).FillWidth().Height(220)
		})
	}, 460, 320)
	tt.Frame()

	alpha, _ := tt.Find("alpha")
	beta, _ := tt.Find("beta")
	gamma, _ := tt.Find("gamma")
	if !tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) ||
		!tablePixelMatches(tt, int(gamma.X)-10, int(gamma.Y+gamma.H/2), pal.Accent) {
		t.Fatal("initially selected keys should show cobalt dots")
	}
	if tablePixelMatches(tt, int(beta.X)-10, int(beta.Y+beta.H/2), pal.Accent) {
		t.Fatal("unselected row should not show a cobalt dot")
	}

	if err := tt.Click("beta"); err != nil {
		t.Fatalf("click beta: %v", err)
	}
	tt.Frame()
	if len(selectedKeys) != 1 || selectedKeys[0] != "beta" {
		t.Fatalf("plain click in multi mode should select only beta, got %v", selectedKeys)
	}
	if err := tt.ClickWith(ui.Cmd, "gamma"); err != nil {
		t.Fatalf("Cmd-click gamma: %v", err)
	}
	tt.Frame()
	if len(selectedKeys) != 2 || selectedKeys[0] != "beta" || selectedKeys[1] != "gamma" {
		t.Fatalf("Cmd-click should add gamma, got %v", selectedKeys)
	}
	if err := tt.ClickWith(ui.Cmd, "beta"); err != nil {
		t.Fatalf("Cmd-click beta: %v", err)
	}
	tt.Frame()
	if len(selectedKeys) != 1 || selectedKeys[0] != "gamma" {
		t.Fatalf("Cmd-click should remove beta, got %v", selectedKeys)
	}

	selectedKeys = []string{"alpha"}
	tt.Frame()
	if !tablePixelMatches(tt, int(alpha.X)-10, int(alpha.Y+alpha.H/2), pal.Accent) {
		t.Fatal("externally set selection keys should be reflected")
	}
	if tablePixelMatches(tt, int(gamma.X)-10, int(gamma.Y+gamma.H/2), pal.Accent) {
		t.Fatal("cleared selection key should lose its dot")
	}
}

func TestTableDisabled(t *testing.T) {
	tok := theme.LightPaper()
	cols := []TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 72, Align: ui.End, Sortable: true, Numeric: true}}
	names := []string{"alpha", "beta", "gamma"}
	selected := 1
	sort := TableSort{Column: "Name"}
	activated := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Table(c, "disabled", cols, len(names), func(row, col int) {
				if col == 0 {
					ui.Text(c, names[row])
				} else {
					ui.Text(c, "1 KB")
				}
			}, TableProps{
				Label:      "Disabled table",
				Selected:   &selected,
				Sort:       &sort,
				Disabled:   true,
				OnActivate: func(row int) { activated++ },
			}).FillWidth().Height(200)
		})
	}, 460, 300)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleTable, "Disabled table")
	if !ok || !info.Disabled {
		t.Fatalf("expected disabled accessible table, got %+v (ok=%v)", info, ok)
	}
	if !tt.HasText("beta") {
		t.Fatal("disabled table should still render rows")
	}
	_ = tt.Click("beta")
	_ = tt.Click("Size")
	tt.Frame()
	if selected != 1 || activated != 0 {
		t.Fatalf("disabled table changed selection/activation: selected=%d activated=%d", selected, activated)
	}
	if sort != (TableSort{Column: "Name"}) {
		t.Fatalf("disabled table changed sort: %+v", sort)
	}
}

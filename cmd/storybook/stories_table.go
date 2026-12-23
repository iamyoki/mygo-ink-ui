package main

import (
	"fmt"
	"sort"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/forms"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

type tableFile struct {
	Name string
	Kind string
	Size int
}

func tableFileRows() []tableFile {
	return []tableFile{
		{Name: "README.md", Kind: "Document", Size: 12},
		{Name: "specimen.png", Kind: "Image", Size: 248},
		{Name: "index.go", Kind: "Source", Size: 7},
		{Name: "notes.txt", Kind: "Document", Size: 3},
		{Name: "cover.pdf", Kind: "Document", Size: 104},
	}
}

func sortTableFiles(rows []tableFile, order data.TableSort) []tableFile {
	sorted := append([]tableFile(nil), rows...)
	if order.Column == "" {
		return sorted
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		cmp := 0
		switch order.Column {
		case "Kind":
			switch {
			case a.Kind < b.Kind:
				cmp = -1
			case a.Kind > b.Kind:
				cmp = 1
			}
		case "Size":
			switch {
			case a.Size < b.Size:
				cmp = -1
			case a.Size > b.Size:
				cmp = 1
			}
		default:
			switch {
			case a.Name < b.Name:
				cmp = -1
			case a.Name > b.Name:
				cmp = 1
			}
		}
		if order.Descending {
			return cmp > 0
		}
		return cmp < 0
	})
	return sorted
}

func tableFileColumns() []data.TableColumn {
	return []data.TableColumn{
		{Title: "Name", Sortable: true},
		{Title: "Kind", Width: 100},
		{Title: "Size", Width: 84, Align: ui.End, Sortable: true, Numeric: true},
	}
}

func findTableFileName(rows []tableFile, name string) (int, bool) {
	for i := range rows {
		if rows[i].Name == name {
			return i, true
		}
	}
	return -1, false
}

func tableFileCells(c *ui.Context, rows []tableFile) func(row, col int) {
	return func(row, col int) {
		r := rows[row]
		switch col {
		case 0:
			ui.Text(c, r.Name)
		case 1:
			ui.Text(c, r.Kind)
		case 2:
			ui.Text(c, fmt.Sprintf("%d KB", r.Size))
		}
	}
}

func tableStory() storyModule {
	tableSort := data.TableSort{Column: "Name"}
	tableSelectedKey := "README.md"
	tableKeys := []string{"index.go", "notes.txt"}
	tableMulti := true
	tableEmpty := false
	tableHeight := float32(220)
	tableActivated := ""

	matSingleKey := "specimen.png"
	matMultiKeys := []string{"specimen.png", "index.go"}
	matDisabled := 0

	exKeys := []string{"design.md"}
	exSort := data.TableSort{Column: "Size", Descending: true}
	exActivated := ""

	code := func() string {
		fields := []string{
			snippetField("Label", `"Files"`),
			"Sort: &sort",
		}
		if tableMulti {
			fields = append(fields, "Multi: true", "SelectedKeys: &keys")
		} else {
			fields = append(fields, "SelectedKey: &selectedKey")
		}
		if tableEmpty {
			fields = append(fields, `Empty: data.EmptyStateProps{Title: "No files", Description: "Drop a file to get started."}`)
		}
		fields = append(fields,
			"RowKey: func(row int) string { return rows[row].Name }",
			"OnActivate: func(row int) { open(rows[row].Name) }",
		)
		if tableHeight != 220 {
			fields = append(fields, snippetField("Height", snippetFloat(tableHeight)))
		}
		prelude := `rows := []tableFile{
	{Name: "README.md", Kind: "Document", Size: 12},
	{Name: "specimen.png", Kind: "Image", Size: 248},
	{Name: "index.go", Kind: "Source", Size: 7},
	{Name: "notes.txt", Kind: "Document", Size: 3},
	{Name: "cover.pdf", Kind: "Document", Size: 104},
}
cols := []data.TableColumn{
	{Title: "Name", Sortable: true},
	{Title: "Kind", Width: 100},
	{Title: "Size", Width: 84, Align: ui.End, Sortable: true, Numeric: true},
}
sort := data.TableSort{Column: ` + fmt.Sprintf("%q", tableSort.Column)
		if tableSort.Descending {
			prelude += ", Descending: true"
		}
		prelude += "}\n"
		if tableMulti {
			quoted := ""
			for i, k := range tableKeys {
				if i > 0 {
					quoted += ", "
				}
				quoted += fmt.Sprintf("%q", k)
			}
			prelude += "keys := []string{" + quoted + "}\n"
		} else {
			prelude += fmt.Sprintf("selectedKey := %q\n", tableSelectedKey)
		}
		call := `data.Table(c, "files", cols, len(rows), func(row, col int) {
	// cells from rows[row]
}`
		return prelude + snippetCall(call, "data.TableProps", fields...)
	}

	return storyModule{
		ID:       "table",
		Category: "DATA",
		Name:     "Table",
		Pkg:      "ink/data",
		Summary:   "Data table backed by ui.Table and ListState with sortable columns, keyed single/multi selection, row activation, tabular-nums, and EmptyState.",
		SummaryZH: "数据表格（基于 ui.Table / ListState）：列标题/宽度/对齐/排序、单选与多选、行激活回调、数字列 tabular-nums，0 行时显示 EmptyState。",
		Render: func(c *ui.Context, host *storybookApp, t theme.Tokens) {
			pal := t.Palette
			preview := func() {
				rows := sortTableFiles(tableFileRows(), tableSort)
				n := len(rows)
				if tableEmpty {
					n = 0
				}
				props := data.TableProps{
					Label:  "Files",
					Sort:   &tableSort,
					RowKey: func(row int) string { return rows[row].Name },
					Height: tableHeight,
					OnActivate: func(row int) {
						if row >= 0 && row < len(rows) {
							tableActivated = rows[row].Name
						}
					},
				}
				if tableEmpty {
					props.Empty = data.EmptyStateProps{
						Title:       "No files",
						Description: "Drop a file to get started.",
					}
				}
				if tableMulti {
					props.Multi = true
					props.SelectedKeys = &tableKeys
				} else {
					if _, ok := findTableFileName(rows, tableSelectedKey); !ok && len(rows) > 0 {
						tableSelectedKey = rows[0].Name
					}
					props.SelectedKey = &tableSelectedKey
				}
				data.Table(c, "files", tableFileColumns(), n, tableFileCells(c, rows), props).Width(520)
				status := tr(c, "Click a row or press Enter to activate; click headers to sort; selection tracks RowKey", "点击行或按 Enter 激活；点击表头切换排序，选中行按 RowKey 跟随记录")
				if tableActivated != "" {
					status = tr(c, "Activated: ", "已激活：") + tableActivated
				}
				ui.Text(c, status).
					Font(t.Typography.Mono).
					FontSize(t.Typography.CaptionSize).
					TextColor(pal.TextMuted)
			}

			sectionTitle(c, t, "Usage")
			host.usageCard(c, t, "table-usage", code, func() {
				tableSort = data.TableSort{Column: "Name"}
				tableSelectedKey = "README.md"
				tableKeys = []string{"index.go", "notes.txt"}
				tableMulti = true
				tableEmpty = false
				tableHeight = 220
				tableActivated = ""
			}, func() {
				controlSwitch(c, t, "Multi", "tb-multi", &tableMulti)
				controlSwitch(c, t, "Empty", "tb-empty", &tableEmpty)
				controlRow(c, t, "Height", func() {
					forms.Slider(c, "tb-height", &tableHeight, forms.SliderProps{Min: 200, Max: 320, ValueText: snippetFloat(tableHeight) + "px"})
				})
			}, preview)

			sectionTitle(c, t, "Examples")
			matRows := tableFileRows()[:3]
			host.matrixCard(c, t, "table-matrix", `data.Table(c, "single", cols, len(rows), cell, data.TableProps{Label: "Files", RowKey: key, SelectedKey: &selectedKey})
data.Table(c, "multi", cols, len(rows), cell, data.TableProps{Label: "Files", Multi: true, SelectedKeys: &keys, RowKey: key})
data.Table(c, "empty", cols, 0, cell, data.TableProps{Empty: data.EmptyStateProps{Title: "No files"}})
data.Table(c, "disabled", cols, len(rows), cell, data.TableProps{Disabled: true, Selected: &selected})`, 2, []matrixCell{
				{tr(c, "Single", "单选"), func() {
					data.Table(c, "mx-single", tableFileColumns(), len(matRows), tableFileCells(c, matRows), data.TableProps{
						Label:       "Single select table",
						RowKey:      func(row int) string { return matRows[row].Name },
						SelectedKey: &matSingleKey,
						Height:      150,
					}).FillWidth()
				}},
				{tr(c, "Multi", "多选"), func() {
					data.Table(c, "mx-multi", tableFileColumns(), len(matRows), tableFileCells(c, matRows), data.TableProps{
						Label:        "Multi select table",
						Multi:        true,
						SelectedKeys: &matMultiKeys,
						RowKey:       func(row int) string { return matRows[row].Name },
						Height:       150,
					}).FillWidth()
				}},
				{tr(c, "Empty", "空态"), func() {
					data.Table(c, "mx-empty", tableFileColumns(), 0, func(row, col int) {}, data.TableProps{
						Label: "Empty table",
						Empty: data.EmptyStateProps{
							Title:       "No files",
							Description: "Drop a file to get started.",
							Compact:     true,
						},
					}).FillWidth()
				}},
				{tr(c, "Disabled", "禁用"), func() {
					data.Table(c, "mx-disabled", tableFileColumns(), len(matRows), tableFileCells(c, matRows), data.TableProps{
						Label:    "Disabled table",
						Selected: &matDisabled,
						Disabled: true,
						Height:   150,
					}).FillWidth()
				}},
			})

			host.exampleCard(c, t, "table-multisort", tr(c, "TABLE · Sortable + multi-select", "TABLE · 可排序 + 多选"), `sort := data.TableSort{Column: "Size", Descending: true}
keys := []string{"design.md"}
data.Table(c, "files", cols, len(rows), cell, data.TableProps{
	Label:        "Design files",
	Sort:         &sort,
	Multi:        true,
	SelectedKeys: &keys,
	RowKey:       func(row int) string { return rows[row].Name },
	OnActivate:   func(row int) { open(rows[row].Name) },
})`, func() {
				exRows := tableFileRows()[:4]
				exRows[0] = tableFile{Name: "design.md", Kind: "Document", Size: 18}
				rows := sortTableFiles(exRows, exSort)
				data.Table(c, "ex-files", tableFileColumns(), len(rows), tableFileCells(c, rows), data.TableProps{
					Label:        "Design files",
					Sort:         &exSort,
					Multi:        true,
					SelectedKeys: &exKeys,
					RowKey:       func(row int) string { return rows[row].Name },
					Height:       200,
					OnActivate: func(row int) {
						if row >= 0 && row < len(rows) {
							exActivated = rows[row].Name
						}
					},
				}).Width(520)
				if exActivated != "" {
					ui.Text(c, tr(c, "Activated: ", "已激活：")+exActivated).
						Font(t.Typography.Mono).
						FontSize(t.Typography.CaptionSize).
						TextColor(pal.TextMuted)
				}
			})
		},
	}
}

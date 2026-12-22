package data

import (
	"sort"
	"strconv"

	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

// TableColumn configures a column of Table.
type TableColumn struct {
	Title    string
	Width    float32
	Align    ui.Align
	Sortable bool
	Numeric  bool // Numeric columns default to Mono + tabular numerals.
}

// TableSort describes the active sort column. Column matches a TableColumn
// Title; an empty Column means the rows are unsorted.
type TableSort struct {
	Column     string
	Descending bool
}

// TableProps configures optional properties for Table.
type TableProps struct {
	Label    string
	Sort     *TableSort
	Selected *int
	// SelectedKey selects one record by its RowKey value when RowKey is set.
	// It is keyed rather than index-based so the selected record follows
	// sorting/reordering; it takes precedence over Selected in single mode.
	SelectedKey  *string
	Multi        bool
	SelectedKeys *[]string
	RowKey       func(row int) string
	RowLabel     func(row int) string
	OnActivate   func(row int)
	RowHeight    float32
	Height       float32
	Disabled     bool
	Empty        EmptyStateProps
	Tokens       *theme.Tokens
}

// Table renders a data table backed by MyGo's native ui.Table and ListState.
//
// Columns define Title, Width, Align, Sortable and Numeric (Mono + tabular
// numerals). Clicking a sortable header toggles Sort for the app to reorder
// rows by; Selected controls single selection by row index, SelectedKey
// controls single selection by RowKey so the chosen record follows sorting,
// and Multi with SelectedKeys controls multi selection by RowKey. OnActivate
// fires on row click and Enter. When n is zero, Table renders EmptyState
// instead. TableLayout persistence and HeaderMenu are intentionally not
// exposed in this first version; columns stay fixed so no hidden layout state
// is mutated.
func Table(c *ui.Context, key string, columns []TableColumn, n int, cell func(row, col int), props ...TableProps) ui.Element {
	var p TableProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	if n <= 0 || len(columns) == 0 {
		empty := p.Empty
		if empty.Icon == nil && empty.Title == "" && empty.Description == "" && empty.ActionLabel == "" {
			empty.Icon = lucide.Inbox()
			empty.Title = "No rows"
			empty.Description = "There is nothing to display yet."
		}
		empty.Tokens = &t
		return EmptyState(c, empty).FillWidth()
	}

	a11y := p.Label
	if a11y == "" {
		a11y = "Data table"
	}

	ink := pal.Text
	muted := pal.TextMuted
	border := pal.Border
	bodyBg := pal.SurfaceSunken
	headerBg := pal.Surface
	shellBg := pal.Surface
	if p.Disabled {
		ink = chrome.DisabledInk(pal)
		muted = ink
		border = pal.Divider
		shellBg = pal.SurfaceSunken
		headerBg = pal.SurfaceSunken
	}

	root := ui.Column(c.Key("ink-table-"+key)).
		FillWidth().
		Background(shellBg).
		Border(m.BorderDefault, border)
	if p.Height > 0 {
		root.Height(p.Height)
	}
	chrome.ApplyDarkInnerRim(root, t, m.BorderDefault)

	nativeCols := make([]ui.TableColumn, len(columns))
	for i, col := range columns {
		nativeCols[i] = ui.TableColumn{
			Title:    col.Title,
			Width:    col.Width,
			Align:    col.Align,
			Sortable: col.Sortable,
			Fixed:    true,
		}
	}

	state := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	state.Key = nil
	state.Selected = nil
	state.Selection = nil
	state.Sort = nil
	state.CellsStyle = ui.CellsStyle{}
	if p.RowKey != nil {
		keyFn := p.RowKey
		state.Key = func(i int) any { return keyFn(i) }
	}
	if p.RowLabel != nil {
		state.Label = p.RowLabel
	} else {
		state.Label = nil
	}
	state.RowHeight = p.RowHeight

	rowKey := p.RowKey
	if rowKey == nil {
		rowKey = func(row int) string { return strconv.Itoa(row) }
	}

	var multiSel *ui.Selection[string]
	if p.Multi {
		multiSel = ui.Local(root, "selection", func() ui.Selection[string] { return ui.Selection[string]{} })
		if !p.Disabled {
			if p.SelectedKeys != nil {
				multiSel.Clear()
				for _, k := range *p.SelectedKeys {
					multiSel.Add(k)
				}
			}
			state.Selection = multiSel
			keyFn := rowKey
			state.Key = func(i int) any { return keyFn(i) }
		}
	}

	cursorLocal := ui.Local(root, "selected", func() int { return -1 })
	selPtr := cursorLocal
	keyed := !p.Multi && p.SelectedKey != nil
	var keyLast *string
	if keyed {
		keyLast = ui.Local(root, "selected-key", func() string { return "\x00" })
		if *p.SelectedKey != *keyLast {
			*keyLast = *p.SelectedKey
			*cursorLocal = -1
			if *keyLast != "" {
				for i := range n {
					if rowKey(i) == *keyLast {
						*cursorLocal = i
						break
					}
				}
			}
		}
		// With RowKey also set as state.Key, native ListState sync keeps the
		// cursor on this record as rows are reordered by the app's sort.
		state.Key = func(i int) any { return rowKey(i) }
	} else if p.Selected != nil {
		selPtr = p.Selected
	}
	if !p.Disabled {
		state.Selected = selPtr
	}

	nativeSort := ui.Local(root, "sort", func() ui.SortOrder { return ui.SortOrder{} })
	if p.Sort != nil {
		nativeSort.Column = p.Sort.Column
		nativeSort.Descending = p.Sort.Descending
	}
	if !p.Disabled {
		state.Sort = nativeSort
	}

	ut := nativeTableTheme(t, p.Disabled, ink, muted, border)

	activated := -1
	doubleClicked := false
	buildCell := func(row, col int) {
		colDef := columns[col]
		selected := false
		if !p.Disabled {
			if p.Multi && multiSel != nil {
				selected = multiSel.Has(rowKey(row))
			} else if selPtr != nil {
				selected = row == *selPtr
			}
		}
		font := t.Typography.Sans
		numeric := colDef.Numeric
		if numeric {
			font = t.Typography.Mono
		}
		align := colDef.Align
		wrap := ui.Row(c).FillWidth().AlignItems(ui.Center)
		if col == 0 {
			wrap.Gap(t.Space(2))
		}
		wrap.Font(font).FontSize(t.Typography.BodySize).FontWeight(400).TextColor(ink)
		if numeric {
			wrap.FontFeatures("tnum")
		}
		if col == 0 {
			wrap.Children(func() {
				dot := ui.Box(c).Size(5, 5).Shrink(0)
				if selected {
					dot.Background(pal.Accent)
				}
				content := ui.Row(c).Grow(1).AlignItems(ui.Center).Justify(align)
				content.Children(func() { cell(row, col) })
			})
		} else {
			wrap.Justify(align)
			wrap.Children(func() { cell(row, col) })
		}
		if !p.Disabled {
			if wrap.RowDoubleClicked() {
				doubleClicked = true
			}
			if wrap.RowClicked() && activated < 0 {
				activated = row
			}
		}
	}

	var table ui.Element
	root.Children(func() {
		ui.Themed(c, &ut).FillWidth().Grow(1).Children(func() {
			table = ui.Table(c.Key("ink-table-"+key+"-body"), state, nativeCols, n, buildCell).
				Label(a11y).
				FillWidth().
				Grow(1).
				FocusRingColor(pal.Accent).
				Background(bodyBg).
				Draw(func(painter *ui.Painter, r ui.Rect) {
					if r.H > 0 {
						painter.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: min(t.Space(8), r.H)}, headerBg, 0)
					}
				})
			// Native ui.Table draws its header separator as a 1px coreDivider
			// element. The header is a fixed-height row at the top of the table,
			// so overlay the v2.0 1.5px structural rule on that boundary without
			// touching native scrolling or virtualization.
			table.DrawOver(func(painter *ui.Painter, r ui.Rect) {
				if r.H <= 0 {
					return
				}
				headerH := min(t.Space(8), r.H)
				ruleH := m.BorderDefault
				painter.Fill(ui.Rect{
					X: r.X,
					Y: r.Y + headerH - (ruleH-1)/2,
					W: r.W,
					H: ruleH,
				}, border, 0)
			})
			if p.Disabled {
				table.Disabled(true).DimDisabled(false)
			}
		})
	})
	if keyed && !p.Disabled && *cursorLocal >= 0 && *cursorLocal < n {
		k := rowKey(*cursorLocal)
		if *p.SelectedKey != k {
			*p.SelectedKey = k
		}
		*keyLast = k
	}
	if p.Sort != nil {
		p.Sort.Column = nativeSort.Column
		p.Sort.Descending = nativeSort.Descending
	}
	if p.Multi && !p.Disabled && multiSel != nil && p.SelectedKeys != nil {
		keys := make([]string, 0, multiSel.Len())
		for k := range multiSel.All() {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		*p.SelectedKeys = keys
	}
	if !p.Disabled && p.OnActivate != nil {
		if activated < 0 && !doubleClicked && table.Submitted() && selPtr != nil {
			if r := *selPtr; r >= 0 && r < n {
				activated = r
			}
		}
		if activated >= 0 {
			p.OnActivate(activated)
		}
	}
	return root
}

// nativeTableTheme returns the scoped ui.Theme used around the native
// ui.Table. MyGo paints chosen rows with Theme.Accent as the row background
// and AccentText as its text; ink's selection pattern is instead a borderless
// lifted pal.Surface plate with a 5px cobalt square dot (DESIGN §6), so this
// override intentionally maps Accent/InactiveAccent to pal.Surface
// (pal.SurfaceSunken when disabled) and keeps AccentText at the body ink.
func nativeTableTheme(t theme.Tokens, disabled bool, ink, muted, border ui.Color) ui.Theme {
	pal := t.Palette
	ut := t.ToUITheme()
	ut.Border = border
	ut.Text = ink
	ut.TextMuted = muted
	ut.Accent = pal.Surface
	ut.InactiveAccent = pal.Surface
	ut.AccentText = ink
	if disabled {
		ut.Accent = pal.SurfaceSunken
		ut.InactiveAccent = pal.SurfaceSunken
		ut.SurfaceHover = pal.SurfaceSunken
		ut.SurfacePressed = pal.SurfaceSunken
		ut.Border = pal.Divider
	}
	return ut
}

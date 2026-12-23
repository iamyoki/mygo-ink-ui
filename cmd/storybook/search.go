package main

import (
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

type sidebarSearch struct {
	query         string
	lastQuery     string
	highlight     int
	scrollPending bool
	focus         ui.Handle
}

func newSidebarSearch() sidebarSearch {
	return sidebarSearch{highlight: -1}
}

func (s *sidebarSearch) clear() {
	s.query = ""
	s.lastQuery = ""
	s.highlight = -1
	s.scrollPending = false
}

func (s *sidebarSearch) syncQuery(q string) {
	if q == s.lastQuery {
		return
	}
	s.lastQuery = q
	if strings.TrimSpace(q) == "" {
		s.highlight = -1
	} else {
		s.highlight = 0
	}
}

func (s *sidebarSearch) clampHighlight(n int) {
	if n == 0 {
		s.highlight = -1
		return
	}
	if s.highlight >= n {
		s.highlight = n - 1
	}
	if s.highlight < -1 {
		s.highlight = -1
	}
}

func (s *sidebarSearch) moveHighlight(delta, count int) {
	if count == 0 {
		s.highlight = -1
		return
	}
	switch {
	case s.highlight < 0 && delta > 0:
		s.highlight = 0
	case s.highlight < 0 && delta < 0:
		s.highlight = count - 1
	default:
		s.highlight = (s.highlight + delta + count) % count
	}
	s.scrollPending = true
}

func (s *sidebarSearch) isHighlighted(c *ui.Context, pos int) bool {
	if s.highlight != pos {
		return false
	}
	return s.focus.Focused(c) || strings.TrimSpace(s.query) != ""
}

func (s *sidebarSearch) consumeScrollPending(pos int) bool {
	if s.scrollPending && s.highlight == pos {
		s.scrollPending = false
		return true
	}
	return false
}

func searchShortcutHint() string {
	if ui.Cmd == ui.Super {
		return "⌘K"
	}
	return "Ctrl+K"
}

func (s *sidebarSearch) registerShortcuts(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		s.focus.SelectAll(c)
	}
	if !c.FocusTakesText() && c.Shortcut(0, ui.KeySlash) {
		s.focus.Focus(c)
	}
	if s.query != "" && c.Shortcut(0, ui.KeyEscape) {
		s.clear()
	}
}

func (s *sidebarSearch) filteredStories(stories []storyModule) []int {
	s.syncQuery(s.query)
	out := filteredStoriesFor(stories, s.query)
	s.clampHighlight(len(out))
	return out
}

func filteredStoriesFor(stories []storyModule, query string) []int {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]int, 0, len(stories))
	for i, st := range stories {
		if q == "" || storyMatchesQuery(st, q) {
			out = append(out, i)
		}
	}
	return out
}

func storyMatchesQuery(st storyModule, q string) bool {
	fields := []string{
		st.Name,
		st.ID,
		st.Pkg,
		st.Category,
		categoryLabelZH(st.Category),
		st.Summary,
		st.SummaryZH,
	}
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

func (s *sidebarSearch) handleTextKey(k ui.TextKey, stories []storyModule, onSelect func(int)) bool {
	if k.Mods != 0 {
		return false
	}
	text := k.Text()
	switch k.Key {
	case ui.KeyDown:
		s.syncQuery(text)
		s.moveHighlight(1, len(filteredStoriesFor(stories, text)))
		return true
	case ui.KeyUp:
		s.syncQuery(text)
		s.moveHighlight(-1, len(filteredStoriesFor(stories, text)))
		return true
	case ui.KeyEnter:
		s.syncQuery(text)
		matches := filteredStoriesFor(stories, text)
		if len(matches) == 0 {
			return true
		}
		pick := s.highlight
		if pick < 0 || pick >= len(matches) {
			pick = 0
		}
		s.highlight = pick
		if onSelect != nil {
			onSelect(matches[pick])
		}
		return true
	case ui.KeyEscape:
		if text == "" && s.query == "" && s.highlight < 0 {
			return false
		}
		k.SetText("")
		s.clear()
		return true
	default:
		return false
	}
}

func (s *sidebarSearch) renderInput(c *ui.Context, t theme.Tokens, stories []storyModule, onSelect func(int)) {
	pal := t.Palette
	label := tr(c, "Search components", "搜索组件")
	placeholder := tr(c, "Search...", "搜索组件...")

	ui.Column(c).
		FillWidth().
		Padding(t.Space(3), t.Space(3), t.Space(1), t.Space(3)).
		Children(func() {
			box := ui.Row(c.Key("sb-search-box")).
				FillWidth().
				AlignItems(ui.Center).
				Gap(t.Space(1.5)).
				Padding(t.Space(1.5), t.Space(2)).
				Background(pal.SurfaceSunken)

			focused := false
			box.Children(func() {
				ui.Icon(c, lucide.Search()).
					Size(14, 14).
					TextColor(pal.TextMuted)

				inp := ui.TextInputBase(c.Key("sb-search"), &s.query).
					Grow(1).
					MinWidth(0).
					Label(label).
					Placeholder(placeholder).
					PlaceholderColor(pal.TextMuted).
					Font(t.Typography.Sans).
					FontSize(t.Typography.BodySize).
					TextColor(pal.Text).
					FocusRing(false).
					OnTextKey(func(k ui.TextKey) bool {
						if s.handleTextKey(k, stories, onSelect) {
							c.Invalidate()
							return true
						}
						return false
					})
				inp.Bind(&s.focus)
				focused = inp.Focused()

				if s.query != "" {
					clr := ui.ButtonBase(c.Key("sb-search-clear")).
						Role(ui.RoleButton).
						Label(tr(c, "Clear search", "清空搜索")).
						Size(20, 20).
						Center().
						Cursor(ui.CursorPointer)
					if clr.Hovered() {
						clr.Background(pal.SurfaceHover)
					}
					clr.Children(func() {
						ui.Icon(c, lucide.X()).Size(12, 12).TextColor(pal.TextMuted)
					})
					if clr.Clicked() {
						s.clear()
						s.focus.Focus(c)
					}
				} else {
					ui.Text(c, searchShortcutHint()).
						Font(t.Typography.Mono).
						FontSize(t.Typography.CaptionSize).
						TextColor(pal.TextMuted).
						SingleLine()
				}
			})

			border := pal.Border
			switch {
			case focused:
				border = pal.Accent
			case pal.Dark:
				border = pal.BorderSubtle
			}
			box.Border(t.Metrics.BorderDefault, border)
		})
}

func (s *sidebarSearch) renderEmptyState(c *ui.Context, t theme.Tokens) {
	data.EmptyState(c.Key("sb-search-empty"), data.EmptyStateProps{
		Icon:        lucide.Search(),
		Title:       tr(c, "No matching stories", "无匹配组件"),
		Description: tr(c, "Try a different name, package, or category.", "请尝试其他名称、包名或分类。"),
		ActionLabel: tr(c, "Clear search", "清空搜索"),
		OnAction: func() {
			s.clear()
			s.focus.Focus(c)
		},
		Compact: true,
		Tokens:  &t,
	})
}

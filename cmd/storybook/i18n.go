package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// isZH reports whether the active MyGo UI locale is Chinese.
// Empty or unrecognized locales (including Tester's default "") fall back to English.
func isZH(c *ui.Context) bool {
	return strings.HasPrefix(strings.ToLower(c.Locale()), "zh")
}

// tr returns zh when the active locale is Chinese, otherwise en.
func tr(c *ui.Context, en, zh string) string {
	if isZH(c) {
		return zh
	}
	return en
}

// categoryLabel returns the localized display label for a Storybook category key.
func categoryLabel(c *ui.Context, cat string) string {
	if !isZH(c) {
		return cat
	}
	return categoryLabelZH(cat)
}

func categoryLabelZH(cat string) string {
	switch cat {
	case "ACTIONS":
		return "操作"
	case "FORMS":
		return "表单"
	case "DATA":
		return "数据"
	case "NAVIGATION":
		return "导航"
	case "OVERLAY":
		return "浮层"
	case "FEEDBACK":
		return "反馈"
	case "VFX":
		return "视觉特效"
	default:
		return cat
	}
}

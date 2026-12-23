package main

import (
	"embed"
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
)

// DiceBear 11.x sample SVGs for seed "ada", one per curated style, so the
// Storybook Avatar showcase renders real styles offline without a network
// request. Regenerate by fetching https://api.dicebear.com/11.x/<style>/svg?seed=ada.
//
//go:embed assets/avatars/*.svg
var avatarSVGFS embed.FS

func init() {
	for _, style := range data.DiceBearStyles() {
		body, err := avatarSVGFS.ReadFile("assets/avatars/" + style + ".svg")
		if err != nil {
			panic(fmt.Sprintf("storybook avatar asset %s: %v", style, err))
		}
		if err := data.RegisterAvatarSVG("", style, "ada", body); err != nil {
			panic(fmt.Sprintf("storybook avatar asset %s: %v", style, err))
		}
	}
}

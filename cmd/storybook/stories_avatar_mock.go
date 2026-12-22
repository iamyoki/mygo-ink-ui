package main

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
)

var avatarStoryBaseURL = sync.OnceValue(func() string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "http://127.0.0.1:1"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 2 || parts[1] != "svg" {
			http.NotFound(w, r)
			return
		}
		style, seed := parts[0], r.URL.Query().Get("seed")
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprint(w, storyAvatarSVG(style, seed))
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String()
})

// storyAvatarSVG renders an offline deterministic stand-in for a DiceBear avatar,
// so Storybook previews need no external network and stay stable per style+seed.
func storyAvatarSVG(style, seed string) string {
	h := uint32(2166136261)
	for _, b := range []byte(style + "|" + seed) {
		h = (h ^ uint32(b)) * 16777619
	}
	bg := fmt.Sprintf("#%02x%02x%02x", 36+int(h&0x3f), 36+int((h>>8)&0x3f), 36+int((h>>16)&0x3f))
	fg := fmt.Sprintf("#%02x%02x%02x", 168+int((h>>4)&0x3f), 168+int((h>>12)&0x3f), 168+int((h>>20)&0x3f))
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="%s"/><rect x="10" y="10" width="44" height="44" fill="%s"/><circle cx="32" cy="32" r="13" fill="%s"/></svg>`, bg, fg, bg)
}

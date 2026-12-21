// Package lucide provides Lucide icons as lazy-parsed *ui.SVG functions.
// Each icon is parsed only on first call via sync.Once, and unused icons are
// dead-code eliminated by the Go linker.
//
//go:generate go run ../../cmd/gen-lucide -npm lucide-static@1.94.0 -out ./lucide.go
package lucide

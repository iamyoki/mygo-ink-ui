package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAndIdent(t *testing.T) {
	if got := toExportedIdent("arrow-up-right"); got != "ArrowUpRight" {
		t.Fatalf("got %q", got)
	}
	if got := toExportedIdent("file-text"); got != "FileText" {
		t.Fatalf("got %q", got)
	}
	if got := toExportedIdent("123-test"); got != "Icon123Test" {
		t.Fatalf("got %q", got)
	}

	dir := t.TempDir()
	sample := `<!-- comment --><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
  <circle cx="12" cy="12" r="10"/>
</svg>`
	if err := os.WriteFile(filepath.Join(dir, "search-check.svg"), []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	src, count, err := generate(dir, "lucide", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 icon, got %d", count)
	}
	text := string(src)
	if !strings.Contains(text, "func SearchCheck() *ui.SVG") {
		t.Fatalf("missing exported function in:\n%s", text)
	}
	if !strings.Contains(text, "sync.Once") || !strings.Contains(text, "ui.MustParseSVG") {
		t.Fatalf("missing lazy sync.Once parsing in:\n%s", text)
	}
}

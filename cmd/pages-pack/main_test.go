package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleIndexHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>mygo-ink Storybook</title>
  </head>
  <body>
    <script src="wasm_exec.js"></script>
  </body>
</html>
`

func setupPackDirs(t *testing.T, repoDocs map[string][]byte) (webDir, repoDir string) {
	t.Helper()
	webDir = filepath.Join(t.TempDir(), "web")
	repoDir = t.TempDir()
	if err := os.MkdirAll(webDir, 0o755); err != nil {
		t.Fatalf("mkdir webDir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte(sampleIndexHTML), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	for name, data := range repoDocs {
		if err := os.WriteFile(filepath.Join(repoDir, name), data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return webDir, repoDir
}

func TestCopiesAvailableDocsAndSkipsAbsent(t *testing.T) {
	readmeBytes := []byte("# mygo-ink-ui\n\nEnglish readme.\n")
	designBytes := []byte("# Design System\n\nSharp Print Brutalism.\n")
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md": readmeBytes,
		"DESIGN.md": designBytes,
		// README.zh-CN.md intentionally omitted.
	})

	err := run([]string{"-web-dir", webDir, "-repo-dir", repoDir})
	if err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	gotReadme, err := os.ReadFile(filepath.Join(webDir, "README.md"))
	if err != nil {
		t.Fatalf("read copied README.md: %v", err)
	}
	if !bytes.Equal(gotReadme, readmeBytes) {
		t.Fatalf("copied README.md mismatch: got %q want %q", gotReadme, readmeBytes)
	}

	gotDesign, err := os.ReadFile(filepath.Join(webDir, "DESIGN.md"))
	if err != nil {
		t.Fatalf("read copied DESIGN.md: %v", err)
	}
	if !bytes.Equal(gotDesign, designBytes) {
		t.Fatalf("copied DESIGN.md mismatch: got %q want %q", gotDesign, designBytes)
	}

	if _, err := os.Stat(filepath.Join(webDir, "README.zh-CN.md")); !os.IsNotExist(err) {
		t.Fatalf("expected README.zh-CN.md to be absent, stat err = %v", err)
	}
}

func TestGeneratesLLMsTxtForCopiedDocsOnly(t *testing.T) {
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md": []byte("# README\n"),
		"DESIGN.md": []byte("# DESIGN\n"),
	})

	// Omit trailing slash to verify canonical URL normalization.
	if err := run([]string{"-web-dir", webDir, "-repo-dir", repoDir, "-base-url", "https://example.com/mygo-ink-ui"}); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(webDir, "llms.txt"))
	if err != nil {
		t.Fatalf("read llms.txt: %v", err)
	}
	content := string(raw)

	for _, want := range []string{
		"# mygo-ink-ui",
		"> ",
		"## Docs",
		"https://example.com/mygo-ink-ui/README.md",
		"https://example.com/mygo-ink-ui/DESIGN.md",
		"https://github.com/iamyoki/mygo-ink-ui",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("llms.txt missing %q\ncontent:\n%s", want, content)
		}
	}

	if strings.Contains(content, "README.zh-CN.md") {
		t.Errorf("llms.txt should omit absent README.zh-CN.md\ncontent:\n%s", content)
	}
	if strings.Contains(content, "(/README.md)") || strings.Contains(content, "(/DESIGN.md)") || strings.Contains(content, "(/llms.txt)") {
		t.Errorf("llms.txt must not contain bare root-relative links\ncontent:\n%s", content)
	}
}

func TestGeneratesLLMsTxtWithAllDocs(t *testing.T) {
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md":       []byte("# README\n"),
		"README.zh-CN.md": []byte("# 中文 README\n"),
		"DESIGN.md":       []byte("# DESIGN\n"),
	})

	if err := run([]string{"-web-dir", webDir, "-repo-dir", repoDir}); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(webDir, "llms.txt"))
	if err != nil {
		t.Fatalf("read llms.txt: %v", err)
	}
	content := string(raw)
	for _, doc := range []string{"README.md", "README.zh-CN.md", "DESIGN.md"} {
		want := "https://iamyoki.github.io/mygo-ink-ui/" + doc
		if !strings.Contains(content, want) {
			t.Errorf("llms.txt missing %q\ncontent:\n%s", want, content)
		}
	}
}

func TestInjectsMetadataAlternateLinksAndNoscript(t *testing.T) {
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md": []byte("# README\n"),
		"DESIGN.md": []byte("# DESIGN\n"),
	})

	if err := run([]string{"-web-dir", webDir, "-repo-dir", repoDir}); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(webDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	html := string(raw)

	headEnd := strings.Index(html, "</head>")
	bodyEnd := strings.Index(html, "</body>")
	if headEnd < 0 || bodyEnd < 0 || bodyEnd < headEnd {
		t.Fatalf("malformed index.html structure:\n%s", html)
	}
	head := html[:headEnd]
	body := html[headEnd:bodyEnd]

	for _, want := range []string{
		`<meta name="description" content="`,
		`<meta property="og:title" content="mygo-ink Storybook"`,
		`<meta property="og:description" content="`,
		`<meta property="og:type" content="website"`,
		`<meta property="og:url" content="https://iamyoki.github.io/mygo-ink-ui/"`,
		`<link rel="alternate" type="text/markdown" href="https://iamyoki.github.io/mygo-ink-ui/README.md" title="README (English)"`,
		`<link rel="alternate" type="text/markdown" href="https://iamyoki.github.io/mygo-ink-ui/DESIGN.md" title="Design System"`,
		`<link rel="alternate" type="text/plain" href="https://iamyoki.github.io/mygo-ink-ui/llms.txt" title="LLMs Index"`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("<head> missing %s\nhead:\n%s", want, head)
		}
	}
	if strings.Contains(head, "README.zh-CN.md") {
		t.Errorf("<head> should omit absent README.zh-CN.md\nhead:\n%s", head)
	}

	for _, want := range []string{
		"<noscript>",
		"</noscript>",
		`href="README.md"`,
		`href="DESIGN.md"`,
		`href="llms.txt"`,
		`href="https://github.com/iamyoki/mygo-ink-ui"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("<body> missing %s\nbody:\n%s", want, body)
		}
	}
	if strings.Contains(body, "README.zh-CN.md") {
		t.Errorf("<body> should omit absent README.zh-CN.md\nbody:\n%s", body)
	}
	for _, bare := range []string{`href="/README.md"`, `href="/DESIGN.md"`, `href="/llms.txt"`} {
		if strings.Contains(html, bare) {
			t.Errorf("index.html must not contain bare root-relative link %s", bare)
		}
	}
}

func TestEscapesHTMLInInjectedAttributes(t *testing.T) {
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md": []byte("# README\n"),
	})

	unsafeBase := `https://example.com/a"b?x=1&y=2`
	if err := run([]string{"-web-dir", webDir, "-repo-dir", repoDir, "-base-url", unsafeBase}); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(webDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	html := string(raw)
	if !strings.Contains(html, `content="https://example.com/a&#34;b?x=1&amp;y=2/"`) {
		t.Errorf("expected escaped og:url in index.html:\n%s", html)
	}
}

func TestRunIsIdempotent(t *testing.T) {
	webDir, repoDir := setupPackDirs(t, map[string][]byte{
		"README.md":       []byte("# README\n"),
		"README.zh-CN.md": []byte("# 中文 README\n"),
		"DESIGN.md":       []byte("# DESIGN\n"),
	})

	args := []string{"-web-dir", webDir, "-repo-dir", repoDir}
	if err := run(args); err != nil {
		t.Fatalf("first run() failed: %v", err)
	}
	firstHTML, err := os.ReadFile(filepath.Join(webDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html after first run: %v", err)
	}
	firstLLMs, err := os.ReadFile(filepath.Join(webDir, "llms.txt"))
	if err != nil {
		t.Fatalf("read llms.txt after first run: %v", err)
	}

	if err := run(args); err != nil {
		t.Fatalf("second run() failed: %v", err)
	}
	secondHTML, err := os.ReadFile(filepath.Join(webDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html after second run: %v", err)
	}
	secondLLMs, err := os.ReadFile(filepath.Join(webDir, "llms.txt"))
	if err != nil {
		t.Fatalf("read llms.txt after second run: %v", err)
	}

	if !bytes.Equal(firstHTML, secondHTML) {
		t.Fatalf("index.html changed on second run:\n--- first ---\n%s\n--- second ---\n%s", firstHTML, secondHTML)
	}
	if !bytes.Equal(firstLLMs, secondLLMs) {
		t.Fatalf("llms.txt changed on second run:\n--- first ---\n%s\n--- second ---\n%s", firstLLMs, secondLLMs)
	}
	if got := strings.Count(string(secondHTML), "<noscript>"); got != 1 {
		t.Errorf("expected exactly 1 <noscript> tag, got %d", got)
	}
	if got := strings.Count(string(secondHTML), `name="description"`); got != 1 {
		t.Errorf("expected exactly 1 description meta tag, got %d", got)
	}
}

func TestRunErrorsOnMissingWebDirOrIndex(t *testing.T) {
	if err := run(nil); err == nil {
		t.Fatal("expected error when -web-dir is omitted")
	}

	emptyWeb := filepath.Join(t.TempDir(), "web")
	if err := os.MkdirAll(emptyWeb, 0o755); err != nil {
		t.Fatalf("mkdir emptyWeb: %v", err)
	}
	if err := run([]string{"-web-dir", emptyWeb, "-repo-dir", t.TempDir()}); err == nil {
		t.Fatal("expected error when index.html is missing")
	}
}

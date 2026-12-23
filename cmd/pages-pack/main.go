package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultBaseURL = "https://iamyoki.github.io/mygo-ink-ui/"
	repoURL        = "https://github.com/iamyoki/mygo-ink-ui"
	siteTitle      = "mygo-ink Storybook"
	siteSummary    = "A pure Go desktop component library built on MyGo Native UI with a Sharp Print Brutalism and Restrained E-Ink visual language."

	headStartMarker     = "<!-- pages-pack:head:start -->"
	headEndMarker       = "<!-- pages-pack:head:end -->"
	noscriptStartMarker = "<!-- pages-pack:noscript:start -->"
	noscriptEndMarker   = "<!-- pages-pack:noscript:end -->"
)

type docEntry struct {
	File        string
	Title       string
	Description string
}

var candidateDocs = []docEntry{
	{
		File:        "README.md",
		Title:       "README (English)",
		Description: "Installation, component catalog, theme switching, and Quick Start",
	},
	{
		File:        "README.zh-CN.md",
		Title:       "README (Chinese)",
		Description: "Chinese companion README with installation and Quick Start",
	},
	{
		File:        "DESIGN.md",
		Title:       "Design System",
		Description: "v2.0 visual contract: palette tokens, elevation tiers, typography, VFX, and anti-patterns",
	},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "pages-pack: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("pages-pack", flag.ContinueOnError)
	webDir := fs.String("web-dir", "", "path to the built web output directory containing index.html")
	repoDir := fs.String("repo-dir", ".", "path to the repository root containing Markdown docs")
	baseURL := fs.String("base-url", defaultBaseURL, "canonical base URL for the published GitHub Pages site")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*webDir) == "" {
		return errors.New("-web-dir is required")
	}
	if strings.TrimSpace(*baseURL) == "" {
		return errors.New("-base-url must not be empty")
	}
	canonicalBase := strings.TrimRight(strings.TrimSpace(*baseURL), "/") + "/"

	copied, err := copyDocs(*repoDir, *webDir)
	if err != nil {
		return err
	}
	if err := writeLLMsTxt(*webDir, canonicalBase, copied); err != nil {
		return err
	}
	return injectIndexHTML(*webDir, canonicalBase, copied)
}

func injectIndexHTML(webDir, baseURL string, docs []docEntry) error {
	path := filepath.Join(webDir, "index.html")
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	content := string(raw)
	headBlock := buildHeadBlock(baseURL, docs)
	noscriptBlock := buildNoscriptBlock(docs)

	content, err = upsertBeforeClosingTag(content, "</head>", headStartMarker, headEndMarker, headBlock)
	if err != nil {
		return fmt.Errorf("inject head into %s: %w", path, err)
	}
	content, err = upsertBeforeClosingTag(content, "</body>", noscriptStartMarker, noscriptEndMarker, noscriptBlock)
	if err != nil {
		return fmt.Errorf("inject noscript into %s: %w", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func buildHeadBlock(baseURL string, docs []docEntry) string {
	escTitle := html.EscapeString(siteTitle)
	escSummary := html.EscapeString(siteSummary)
	escBase := html.EscapeString(baseURL)

	var b strings.Builder
	fmt.Fprintf(&b, "    %s\n", headStartMarker)
	fmt.Fprintf(&b, "    <meta name=\"description\" content=\"%s\" />\n", escSummary)
	fmt.Fprintf(&b, "    <meta property=\"og:title\" content=\"%s\" />\n", escTitle)
	fmt.Fprintf(&b, "    <meta property=\"og:description\" content=\"%s\" />\n", escSummary)
	b.WriteString("    <meta property=\"og:type\" content=\"website\" />\n")
	fmt.Fprintf(&b, "    <meta property=\"og:url\" content=\"%s\" />\n", escBase)
	for _, doc := range docs {
		fmt.Fprintf(&b, "    <link rel=\"alternate\" type=\"text/markdown\" href=\"%s%s\" title=\"%s\" />\n",
			escBase, html.EscapeString(doc.File), html.EscapeString(doc.Title))
	}
	fmt.Fprintf(&b, "    <link rel=\"alternate\" type=\"text/plain\" href=\"%sllms.txt\" title=\"LLMs Index\" />\n", escBase)
	fmt.Fprintf(&b, "    %s", headEndMarker)
	return b.String()
}

func buildNoscriptBlock(docs []docEntry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "    %s\n", noscriptStartMarker)
	b.WriteString("    <noscript>\n")
	b.WriteString("      <main style=\"max-width:680px;padding:24px;line-height:1.5\">\n")
	fmt.Fprintf(&b, "        <h1>%s</h1>\n", html.EscapeString(siteTitle))
	fmt.Fprintf(&b, "        <p>%s</p>\n", html.EscapeString(siteSummary))
	b.WriteString("        <p>This interactive Storybook requires WebAssembly and JavaScript. Readable documentation:</p>\n")
	b.WriteString("        <ul>\n")
	for _, doc := range docs {
		fmt.Fprintf(&b, "          <li><a href=\"%s\">%s</a></li>\n",
			html.EscapeString(doc.File), html.EscapeString(doc.Title))
	}
	b.WriteString("          <li><a href=\"llms.txt\">LLMs Index (llms.txt)</a></li>\n")
	fmt.Fprintf(&b, "          <li><a href=\"%s\">GitHub Repository</a></li>\n", html.EscapeString(repoURL))
	b.WriteString("        </ul>\n")
	b.WriteString("      </main>\n")
	b.WriteString("    </noscript>\n")
	fmt.Fprintf(&b, "    %s", noscriptEndMarker)
	return b.String()
}

func upsertBeforeClosingTag(content, closingTag, startMarker, endMarker, block string) (string, error) {
	if startIdx := strings.Index(content, startMarker); startIdx >= 0 {
		endIdx := strings.Index(content[startIdx:], endMarker)
		if endIdx < 0 {
			return "", fmt.Errorf("found %s without matching %s", startMarker, endMarker)
		}
		endIdx += startIdx + len(endMarker)
		// Preserve any leading indentation immediately preceding the start marker.
		lineStart := strings.LastIndexByte(content[:startIdx], '\n') + 1
		if strings.TrimSpace(content[lineStart:startIdx]) == "" {
			startIdx = lineStart
		}
		return content[:startIdx] + block + content[endIdx:], nil
	}

	lower := strings.ToLower(content)
	tagIdx := strings.Index(lower, strings.ToLower(closingTag))
	if tagIdx < 0 {
		return "", fmt.Errorf("missing %s tag", closingTag)
	}
	lineStart := strings.LastIndexByte(content[:tagIdx], '\n') + 1
	if strings.TrimSpace(content[lineStart:tagIdx]) == "" {
		return content[:lineStart] + block + "\n" + content[lineStart:], nil
	}
	return content[:tagIdx] + "\n" + block + "\n" + content[tagIdx:], nil
}

func writeLLMsTxt(webDir, baseURL string, docs []docEntry) error {
	var b strings.Builder
	b.WriteString("# mygo-ink-ui\n\n")
	b.WriteString("> ")
	b.WriteString(siteSummary)
	b.WriteString("\n\n")
	b.WriteString("This site hosts the interactive ")
	b.WriteString(siteTitle)
	b.WriteString(" compiled to WebAssembly. ")
	b.WriteString("Because the canvas UI renders inside WebAssembly, the same-origin Markdown documentation below provides crawlable text for agents and HTML-only readers.\n\n")
	b.WriteString("## Docs\n\n")
	for _, doc := range docs {
		fmt.Fprintf(&b, "- [%s](%s%s): %s\n", doc.Title, baseURL, doc.File, doc.Description)
	}
	fmt.Fprintf(&b, "- [GitHub Repository](%s): Source code, issues, and releases\n", repoURL)

	dst := filepath.Join(webDir, "llms.txt")
	if err := os.WriteFile(dst, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return nil
}

func copyDocs(repoDir, webDir string) ([]docEntry, error) {
	var copied []docEntry
	for _, doc := range candidateDocs {
		src := filepath.Join(repoDir, doc.File)
		data, err := os.ReadFile(src)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", src, err)
		}
		dst := filepath.Join(webDir, doc.File)
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", dst, err)
		}
		copied = append(copied, doc)
	}
	return copied, nil
}

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "release-notes: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("release-notes", flag.ContinueOnError)
	tag := fs.String("tag", "", "release tag to extract from CHANGELOG.md (for example v0.1.0)")
	file := fs.String("file", "CHANGELOG.md", "path to CHANGELOG.md")
	check := fs.Bool("check", false, "validate the changelog section without printing release notes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*tag) == "" {
		return fmt.Errorf("-tag is required")
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		return fmt.Errorf("read %s: %w", *file, err)
	}

	version := strings.TrimPrefix(strings.TrimSpace(*tag), "v")
	versionHeading := regexp.MustCompile(`^## \[` + regexp.QuoteMeta(version) + `\](.*)$`)
	dateSuffix := regexp.MustCompile(`^ - (\d{4}-\d{2}-\d{2})$`)
	linkReference := regexp.MustCompile(`^\[[^\]]+\]:\s+\S+`)

	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	start := -1
	for i, line := range lines {
		m := versionHeading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		suffix := strings.TrimRight(m[1], " \t")
		if strings.TrimSpace(suffix) == "" {
			return fmt.Errorf("CHANGELOG.md heading for tag %s is missing date (expected '## [%s] - YYYY-MM-DD')", *tag, version)
		}
		dateMatch := dateSuffix.FindStringSubmatch(suffix)
		if dateMatch == nil {
			return fmt.Errorf("CHANGELOG.md heading for tag %s has invalid date %q (expected YYYY-MM-DD)", *tag, strings.TrimSpace(suffix))
		}
		if _, err := time.Parse("2006-01-02", dateMatch[1]); err != nil {
			return fmt.Errorf("CHANGELOG.md heading for tag %s has invalid date %q: %v", *tag, dateMatch[1], err)
		}
		start = i + 1
		break
	}
	if start < 0 {
		return fmt.Errorf("CHANGELOG.md has no '## [%s] - YYYY-MM-DD' section for tag %s", version, *tag)
	}

	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") || linkReference.MatchString(lines[i]) {
			end = i
			break
		}
	}

	body := strings.TrimSpace(strings.Join(lines[start:end], "\n"))
	if *check {
		return nil
	}
	if _, err := io.WriteString(stdout, body+"\n"); err != nil {
		return err
	}
	return nil
}

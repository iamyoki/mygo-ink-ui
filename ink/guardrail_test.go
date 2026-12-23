package ink_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

const repoRoot = ".."

func walkGoFiles(t *testing.T, dirs []string, fn func(relPath string, fset *token.FileSet, file *ast.File, lines []string)) {
	t.Helper()
	fset := token.NewFileSet()
	for _, dir := range dirs {
		root := filepath.Join(repoRoot, dir)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if rel == "ink/lucide/lucide.go" {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			parsed, err := parser.ParseFile(fset, path, src, parser.ParseComments)
			if err != nil {
				t.Errorf("parse %s: %v", rel, err)
				return nil
			}
			fn(rel, fset, parsed, strings.Split(string(src), "\n"))
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
}

func TestNoHardcodedColors(t *testing.T) {
	walkGoFiles(t, []string{"ink"}, func(rel string, fset *token.FileSet, file *ast.File, lines []string) {
		if strings.HasPrefix(rel, "ink/theme/") {
			return
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || ident.Name != "ui" {
				return true
			}
			if sel.Sel.Name != "Hex" && sel.Sel.Name != "RGB" && sel.Sel.Name != "RGBA" {
				return true
			}
			pos := fset.Position(call.Pos())
			line := ""
			if pos.Line-1 >= 0 && pos.Line-1 < len(lines) {
				line = lines[pos.Line-1]
			}
			if strings.Contains(line, "guardrail:allow-color") {
				return true
			}
			t.Errorf("%s:%d: hardcoded color ui.%s(...) outside ink/theme (use theme.Palette or theme.WithAlpha)", rel, pos.Line, sel.Sel.Name)
			return true
		})
	})
}

func callBodyDrawsShadow(call *ast.CallExpr) bool {
	found := false
	for _, arg := range call.Args {
		ast.Inspect(arg, func(n ast.Node) bool {
			if found {
				return false
			}
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := c.Fun.(type) {
			case *ast.SelectorExpr:
				if fun.Sel.Name == "DrawElevationShadow" || fun.Sel.Name == "DrawShadow" || fun.Sel.Name == "PaintFloating" {
					found = true
				}
			case *ast.Ident:
				if fun.Name == "DrawElevationShadow" || fun.Name == "DrawShadow" || fun.Name == "PaintFloating" {
					found = true
				}
			}
			return !found
		})
	}
	return found
}

func receiverChainHasBackground(expr ast.Expr) bool {
	cur := expr
	for cur != nil {
		call, ok := cur.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		if sel.Sel.Name == "Background" {
			return true
		}
		cur = sel.X
	}
	return false
}

func TestShadowDrawOrder(t *testing.T) {
	walkGoFiles(t, []string{"ink", "cmd"}, func(rel string, fset *token.FileSet, file *ast.File, _ []string) {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Draw" {
				return true
			}
			if !callBodyDrawsShadow(call) {
				return true
			}
			if receiverChainHasBackground(sel.X) {
				pos := fset.Position(call.Pos())
				t.Errorf("%s:%d: .Background(...) chained before .Draw(...) containing DrawElevationShadow/DrawShadow; paint Shadow -> Fill -> Stroke inside a single Draw callback", rel, pos.Line)
			}
			return true
		})
	})
}

func TestShaderLocalCoordinates(t *testing.T) {
	forbidden := []string{"Anchor", "pos + r.", "pos+r."}
	walkGoFiles(t, []string{"ink/vfx"}, func(rel string, fset *token.FileSet, file *ast.File, _ []string) {
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			val, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.Contains(val, "Fragment(") {
				return true
			}
			pos := fset.Position(lit.Pos())
			for _, bad := range forbidden {
				if strings.Contains(val, bad) {
					t.Errorf("%s:%d: shader Fragment source contains %q; keep coordinates rect-local (p := pos)", rel, pos.Line, bad)
				}
			}
			return true
		})
	})
}

func TestNoDeprecatedV1References(t *testing.T) {
	checkLine := func(rel string, lineNum int, line string, terms []string) {
		for _, term := range terms {
			if strings.Contains(line, term) {
				t.Errorf("%s:%d: deprecated v1 reference %q", rel, lineNum, term)
			}
		}
	}

	codeTerms := []string{"ink/icon", "ink/texture", "ElevationXL", "ShadowXL"}
	zhTerms := []string{"粉粒", "棉质", "中性暗色"}

	docs := []string{"README.md", "CONTRIBUTING.md", "CODING_STANDARDS.md", "DESIGN.md"}
	for _, doc := range docs {
		data, err := os.ReadFile(filepath.Join(repoRoot, doc))
		if err != nil {
			t.Errorf("read %s: %v", doc, err)
			continue
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			checkLine(doc, i+1, line, codeTerms)
			if doc == "DESIGN.md" && strings.Contains(line, "not ") {
				continue
			}
			checkLine(doc, i+1, line, zhTerms)
		}
	}

	allTerms := append(append([]string{}, codeTerms...), zhTerms...)
	walkGoFiles(t, []string{"ink", "cmd"}, func(rel string, _ *token.FileSet, _ *ast.File, lines []string) {
		for i, line := range lines {
			checkLine(rel, i+1, line, allTerms)
		}
	})
}

func TestVfxTokenAgnostic(t *testing.T) {
	walkGoFiles(t, []string{"ink/vfx"}, func(rel string, fset *token.FileSet, file *ast.File, _ []string) {
		for _, imp := range file.Imports {
			if strings.Contains(imp.Path.Value, "ink/theme") {
				pos := fset.Position(imp.Pos())
				t.Errorf("%s:%d: ink/vfx must stay token-agnostic and must not import %s", rel, pos.Line, imp.Path.Value)
			}
		}
	})
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
			(r >= 0x3000 && r <= 0x303F) ||
			(r >= 0xFF00 && r <= 0xFFEF) {
			return true
		}
	}
	return false
}

func TestNoHardcodedCJKStrings(t *testing.T) {
	walkGoFiles(t, []string{"ink"}, func(rel string, fset *token.FileSet, file *ast.File, _ []string) {
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			val, err := strconv.Unquote(lit.Value)
			if err != nil {
				val = lit.Value
			}
			if containsCJK(val) {
				pos := fset.Position(lit.Pos())
				t.Errorf("%s:%d: hardcoded CJK string %q in non-test ink/ source (use explicit props with English defaults; ADR-0004)", rel, pos.Line, val)
			}
			return true
		})
	})
}

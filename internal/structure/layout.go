package structure

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/hatem-faysal/go-laravel-structure/templates/generator"
)

// A rule moves a package folder that laravel new writes to its place in Laravel PHP.
type rule struct {
	from, to string
}

// rules are the folders that move. Each keeps its package name, so code reads as it did:
// models.User is still models.User, from app/Models.
var rules = []rule{
	{"handlers", "app/Http/Controllers"},
	{"models", "app/Models"},
	{"commands", "app/Console/Commands"},
	{"events", "app/Events"},
	{"listeners", "app/Listeners"},
	{"jobs", "app/Jobs"},
	{"services", "app/Services"},
	{"policies", "app/Policies"},
	{"mail", "app/Mail"},
	{"notifications", "app/Notifications"},
}

// skipped are the folders the tool never reads.
var skipped = map[string]bool{".git": true, "node_modules": true, "vendor": true, "storage": true, "public": true}

// planMoves adds every file in a folder that moves, and fails before anything changes when a
// file is already where one would move to.
func planMoves(p *Plan) error {
	for _, r := range rules {
		dir := p.abs(r.from)
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			from := p.relative(path)
			to := r.to + strings.TrimPrefix(from, r.from)
			to = filepath.ToSlash(filepath.Join(filepath.Dir(to), laravelName(path)))
			if _, err := os.Stat(p.abs(to)); err == nil {
				return fmt.Errorf("%s already exists; move it away first so %s can take its place", to, from)
			}
			for _, move := range p.Moves {
				if move.To == to {
					return fmt.Errorf("%s and %s would both move to %s; rename one of them first", move.From, from, to)
				}
			}
			p.Moves = append(p.Moves, Move{From: from, To: to})
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// laravelName returns a file's name in its Laravel place: a Go file named after the type it
// declares takes the type's name, as in Laravel PHP, so models/user.go is app/Models/User.go.
// Other files keep their names.
func laravelName(path string) string {
	name := filepath.Base(path)
	stem, ok := strings.CutSuffix(name, ".go")
	if !ok || strings.HasSuffix(stem, "_test") {
		return name
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return name
	}
	class := generator.PascalCase(stem)
	for _, decl := range parsed.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.TYPE {
			continue
		}
		for _, spec := range decl.Specs {
			if spec.(*ast.TypeSpec).Name.Name == class {
				return class + ".go"
			}
		}
	}
	return name
}

// planImports points every import of a package that moves at its new path: app/models is
// app/app/Models. It reads only each file's imports, so it is fast on a large application.
func planImports(p *Plan) error {
	renames := map[string]string{}
	for _, r := range rules {
		renames[p.module+"/"+r.from] = p.module + "/" + r.to
	}

	return p.walk(func(path string) error {
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		target := path
		if to := p.movedTo(path); to != "" {
			target = to
		}
		source := p.current(target)
		updated, err := rewriteImports(source, renames)
		if err != nil {
			return fmt.Errorf("%s can't be read: %w", path, err)
		}
		if !bytes.Equal(updated, source) {
			p.set(target, updated)
		}
		return nil
	})
}

// rewriteImports returns source with each import path in renames, or below one, replaced.
func rewriteImports(source []byte, renames map[string]string) ([]byte, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}

	edited := source
	changed := false
	for i := len(parsed.Imports) - 1; i >= 0; i-- {
		literal := parsed.Imports[i].Path
		path, _ := strconv.Unquote(literal.Value)
		renamed, ok := renamePath(path, renames)
		if !ok {
			continue
		}
		start, end := int(literal.Pos()-parsed.FileStart), int(literal.End()-parsed.FileStart)
		edited = append(edited[:start:start], append([]byte(strconv.Quote(renamed)), edited[end:]...)...)
		changed = true
	}
	if !changed {
		return source, nil
	}
	// gofmt sorts the imports again.
	return format.Source(edited)
}

func renamePath(path string, renames map[string]string) (string, bool) {
	for from, to := range renames {
		if path == from {
			return to, true
		}
		if rest, ok := strings.CutPrefix(path, from+"/"); ok {
			return to + "/" + rest, true
		}
	}
	return "", false
}

// planDocs updates the paths in Markdown files, such as AGENTS.md and the agents' skills, so
// they describe the new structure.
func planDocs(p *Plan) error {
	type replacement struct {
		pattern *regexp.Regexp
		with    string
	}
	var replacements []replacement
	add := func(from, to string) {
		end := "\\b"
		if strings.HasSuffix(from, "/") {
			end = ""
		}
		pattern := regexp.MustCompile("(^|[\\s`\"'(\\[])" + regexp.QuoteMeta(from) + end)
		replacements = append(replacements, replacement{pattern, "${1}" + to})
	}
	for _, move := range p.Moves {
		if filepath.Base(move.From) != filepath.Base(move.To) {
			add(move.From, move.To)
		}
	}
	for _, r := range rules {
		add(p.module+"/"+r.from, p.module+"/"+r.to)
		add(r.from+"/", r.to+"/")
	}

	return p.walk(func(path string) error {
		if !strings.HasSuffix(path, ".md") || strings.EqualFold(filepath.Base(path), "CHANGELOG.md") {
			return nil
		}
		if to := p.movedTo(path); to != "" {
			path = to
		}
		source := p.current(path)
		updated := source
		for _, r := range replacements {
			updated = r.pattern.ReplaceAll(updated, []byte(r.with))
		}
		if !bytes.Equal(updated, source) {
			p.set(path, updated)
		}
		return nil
	})
}

// planBinary removes the app binary that go build writes, which would be in the way of the app
// folder, and the .gitignore line that would hide the app folder from Git.
func planBinary(p *Plan) error {
	if info, err := os.Lstat(p.abs("app")); err == nil && info.Mode().IsRegular() {
		p.Removes = append(p.Removes, "app")
	}
	ignore := p.current(".gitignore")
	if ignore == nil {
		return nil
	}
	var kept [][]byte
	for _, line := range bytes.SplitAfter(ignore, []byte("\n")) {
		if string(bytes.TrimSpace(line)) != "/app" {
			kept = append(kept, line)
		}
	}
	p.set(".gitignore", bytes.Join(kept, nil))
	return nil
}

// walk calls fn with each file of the application, relative to its folder, skipping the
// folders that hold no source.
func (p *Plan) walk(fn func(path string) error) error {
	return filepath.WalkDir(p.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != p.root && (skipped[entry.Name()] || strings.HasPrefix(entry.Name(), ".") && entry.Name() != ".agents") {
				return filepath.SkipDir
			}
			return nil
		}
		return fn(p.relative(path))
	})
}

func (p *Plan) movedTo(path string) string {
	for _, move := range p.Moves {
		if move.From == path {
			return move.To
		}
	}
	return ""
}

func (p *Plan) relative(path string) string {
	relative, _ := filepath.Rel(p.root, path)
	return filepath.ToSlash(relative)
}

package structure

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/hatem-faysal/go-laravel-structure/templates"
	"github.com/hatem-faysal/go-laravel-structure/templates/generator"
)

const (
	commandsDir   = "app/Console/Commands"
	migrationsDir = "database/migrations"
)

// commands are the commands this package adds, as they are listed in All.
var commands = []string{"&MakeModel{}", "&MakeController{}", "&MakeRequest{}", "&MakeMiddleware{}", "&MakeRollback{}", "&MigrateRollback{}"}

// planCommands installs the make:* commands and migrate:rollback in app/Console/Commands, where
// Laravel PHP keeps an application's own commands, and lists them in All.
func planCommands(p *Plan) error {
	list := p.listFile(commandsDir)
	if list == "" {
		p.Warnings = append(p.Warnings, commandsDir+" has no All list; the make:* and migrate:rollback commands were not installed")
		return nil
	}

	install(p, commandsDir+"/generator/generator.go", templates.Generator)
	install(p, commandsDir+"/Make.go", p.template(templates.Make))
	install(p, commandsDir+"/MigrateRollback.go", p.template(templates.MigrateRollback))

	updated, err := addToAll(p.current(list), commands)
	if err != nil {
		return fmt.Errorf("%s: %w", list, err)
	}
	p.set(list, updated)
	return planRollbacks(p)
}

// planRollbacks gives the migrations that laravel new wrote the rollback function that Laravel
// PHP gives them as down(), while they are as it wrote them, and lists them in Rollbacks.
func planRollbacks(p *Plan) error {
	listPath := migrationsDir + "/migrations.go"
	list := p.current(listPath)
	if list == nil {
		p.Warnings = append(p.Warnings, listPath+" not found; migrate:rollback needs its Rollbacks map")
		return nil
	}

	updated, err := generator.EnsureRollbacks(list)
	if err != nil {
		return err
	}
	for _, migration := range templates.StockMigrations() {
		path := migrationsDir + "/" + migration.Name + ".go"
		if string(p.current(path)) != migration.Stock {
			continue
		}
		p.set(path, []byte(migration.WithRollback))
		if updated, err = generator.AddRollback(updated, migration.Name, migration.Rollback); err != nil {
			return err
		}
	}
	p.set(listPath, updated)
	return nil
}

// listFile returns the Go file in dir that declares var All, as the plan leaves dir, or "".
func (p *Plan) listFile(dir string) string {
	var paths []string
	for _, move := range p.Moves {
		if path.Dir(move.To) == dir {
			paths = append(paths, move.To)
		}
	}
	entries, _ := os.ReadDir(p.abs(dir))
	for _, entry := range entries {
		paths = append(paths, dir+"/"+entry.Name())
	}
	slices.Sort(paths)

	for _, file := range paths {
		if strings.HasSuffix(file, ".go") && !strings.HasSuffix(file, "_test.go") && bytes.Contains(p.current(file), []byte("var All")) {
			return file
		}
	}
	return ""
}

// addToAll returns source with entries added to the end of its All list, except those it has.
func addToAll(source []byte, entries []string) ([]byte, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	list := findAll(file)
	if list == nil {
		return nil, fmt.Errorf("no var All list")
	}
	present := map[string]bool{}
	for _, element := range list.Elts {
		present[text(source, file, element)] = true
	}
	var missing []string
	for _, entry := range entries {
		if !present[entry] {
			missing = append(missing, entry+",")
		}
	}
	if len(missing) == 0 {
		return source, nil
	}

	return format.Source(insertLine(source, offset(file, list.Rbrace), strings.Join(missing, "\n")))
}

func findAll(file *ast.File) *ast.CompositeLit {
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)
			for i, name := range spec.Names {
				if name.Name == "All" && i < len(spec.Values) {
					if list, ok := spec.Values[i].(*ast.CompositeLit); ok {
						return list
					}
				}
			}
		}
	}
	return nil
}

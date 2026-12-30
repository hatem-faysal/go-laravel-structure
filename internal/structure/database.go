package structure

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/hatem-faysal/go-laravel-structure/internal/generated"
	"github.com/hatem-faysal/go-laravel-structure/templates"
	"github.com/hatem-faysal/go-laravel-structure/templates/generator"
)

const (
	bootstrapApp   = "bootstrap/app.go"
	configDatabase = "config/database.go"
	configAlias    = "appconfig"
)

// drivers are Laravel for Go's database drivers, by DB_CONNECTION and DATABASE_URL scheme.
var drivers = map[string]string{
	"mysql": "mysql", "mariadb": "mysql",
	"pgsql": "postgres", "postgres": "postgres", "postgresql": "postgres",
	"sqlite": "sqlite",
}

const driverPackage = "go.laravel.com/db/"

// planDatabase sets the database up the way Laravel PHP does: config/database.go reads DB_*
// from .env, bootstrap/app.go uses it, and the driver matches DB_CONNECTION.
func planDatabase(p *Plan) error {
	env := readEnv(p.current(".env"))
	install(p, configDatabase, p.template(templates.Database))

	app := p.current(bootstrapApp)
	if app == nil {
		p.Warnings = append(p.Warnings, bootstrapApp+" not found; set the database up by hand")
		return nil
	}
	updated, warning, err := useDatabaseConfig(app, p.module)
	if err != nil {
		return fmt.Errorf("%s: %w", bootstrapApp, err)
	}
	if warning != "" {
		p.Warnings = append(p.Warnings, warning)
	}

	connection := env["DB_CONNECTION"]
	if connection == "" {
		connection, _, _ = strings.Cut(env["DATABASE_URL"], ":")
	}
	driver, known := drivers[strings.ToLower(connection)]
	switch {
	case connection == "":
		p.Database = "DATABASE_URL is empty: set DB_CONNECTION and DB_* in .env"
	case !known:
		p.Warnings = append(p.Warnings, fmt.Sprintf("DB_CONNECTION %q isn't mysql, mariadb, pgsql or sqlite; the driver was left as it is", connection))
	default:
		var changed bool
		if updated, changed, err = useDriver(updated, driver); err != nil {
			return fmt.Errorf("%s: %w", bootstrapApp, err)
		}
		p.Tidy = p.Tidy || changed
		p.Database = fmt.Sprintf("%s, with the %s driver", connection, driver)
	}
	p.set(bootstrapApp, updated)

	// DATABASE_URL wins over DB_*, so it goes once DB_* says where the database is.
	if env["DB_CONNECTION"] != "" && (env["DB_DATABASE"] != "" || driver == "sqlite") {
		p.set(".env", withoutLine(p.current(".env"), "DATABASE_URL"))
		p.Database += ", from DB_* in .env"
	}
	return nil
}

// useDatabaseConfig makes Options in bootstrap/app.go call appconfig.Database, unless it has a
// Configure function of its own, which it then names in the warning.
func useDatabaseConfig(source []byte, module string) ([]byte, string, error) {
	file, options, err := parseOptions(source)
	if err != nil {
		return nil, "", err
	}
	if value := field(options, "Configure"); value != nil {
		if text(source, file, value) == configAlias+".Database" {
			return source, "", nil
		}
		return source, bootstrapApp + " has its own Configure function; call " + configAlias + ".Database(cfg, env) at its start to read DB_* from .env", nil
	}

	edited := insertLine(source, offset(file, options.Rbrace), "Configure: "+configAlias+".Database,")
	if edited, err = generator.AddImport(edited, configAlias, module+"/config"); err != nil {
		return nil, "", err
	}
	formatted, err := format.Source(edited)
	return formatted, "", err
}

// useDriver makes Drivers in bootstrap/app.go list driver. A list of one of Laravel's drivers
// switches to it; a longer list gains it.
func useDriver(source []byte, driver string) ([]byte, bool, error) {
	file, options, err := parseOptions(source)
	if err != nil {
		return nil, false, err
	}
	list, ok := field(options, "Drivers").(*ast.CompositeLit)
	if !ok {
		return source, false, fmt.Errorf("Options has no Drivers list")
	}

	imported := map[string]string{} // package name → import path, for Laravel's drivers
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if name, ok := strings.CutPrefix(path, driverPackage); ok {
			if spec.Name != nil {
				name = spec.Name.Name
			}
			imported[name] = path
		}
	}
	for _, element := range list.Elts {
		if selector, ok := element.(*ast.SelectorExpr); ok && imported[identName(selector.X)] == driverPackage+driver {
			return source, false, nil
		}
	}

	var edited []byte
	if len(list.Elts) == 1 && isDriver(list.Elts[0], imported) {
		old := list.Elts[0].(*ast.SelectorExpr)
		oldPath := imported[identName(old.X)]
		edited = slices.Concat(source[:offset(file, old.Pos())], []byte(driver+".Driver"), source[offset(file, old.End()):])
		edited = withoutImport(edited, oldPath)
	} else {
		at := offset(file, list.Rbrace)
		separator := ", "
		if len(list.Elts) == 0 {
			separator = ""
		}
		edited = slices.Concat(source[:at], []byte(separator+driver+".Driver"), source[at:])
	}
	if edited, err = generator.AddImport(edited, "", driverPackage+driver); err != nil {
		return nil, false, err
	}
	formatted, err := format.Source(edited)
	return formatted, true, err
}

// insertLine inserts line on a line of its own before at, which is a closing brace.
func insertLine(source []byte, at int, line string) []byte {
	start := at
	for start > 0 && (source[start-1] == ' ' || source[start-1] == '\t') {
		start--
	}
	if start > 0 && source[start-1] == '\n' {
		return slices.Concat(source[:start], []byte(line+"\n"), source[start:])
	}
	return slices.Concat(source[:at], []byte("\n"+line+"\n"), source[at:])
}

func isDriver(expr ast.Expr, imported map[string]string) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "Driver" && imported[identName(selector.X)] != ""
}

// withoutImport removes the import of path and its line.
func withoutImport(source []byte, path string) []byte {
	file, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ImportsOnly)
	if err != nil {
		return source
	}
	for _, spec := range file.Imports {
		if spec.Path.Value != strconv.Quote(path) {
			continue
		}
		start, end := offset(file, spec.Pos()), offset(file, spec.End())
		for start > 0 && (source[start-1] == '\t' || source[start-1] == ' ') {
			start--
		}
		if end < len(source) && source[end] == '\n' {
			end++
		}
		return slices.Concat(source[:start], source[end:])
	}
	return source
}

// parseOptions finds the laravel.Options literal that Options in bootstrap/app.go returns.
func parseOptions(source []byte) (*ast.File, *ast.CompositeLit, error) {
	file, err := parser.ParseFile(token.NewFileSet(), bootstrapApp, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, err
	}
	for _, decl := range file.Decls {
		function, ok := decl.(*ast.FuncDecl)
		if !ok || function.Name.Name != "Options" || function.Body == nil {
			continue
		}
		for _, statement := range function.Body.List {
			if ret, ok := statement.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				if options, ok := ret.Results[0].(*ast.CompositeLit); ok {
					return file, options, nil
				}
			}
		}
	}
	return nil, nil, fmt.Errorf("no `return laravel.Options{...}` in func Options")
}

// field returns the value of key in a struct literal, or nil.
func field(literal *ast.CompositeLit, key string) ast.Expr {
	for _, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok && identName(pair.Key) == key {
			return pair.Value
		}
	}
	return nil
}

func identName(expr ast.Expr) string {
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func offset(file *ast.File, pos token.Pos) int {
	return int(pos - file.FileStart)
}

func text(source []byte, file *ast.File, node ast.Node) string {
	return string(source[offset(file, node.Pos()):offset(file, node.End())])
}

// readEnv reads KEY=value lines, without quotes. Later lines win, as in a shell.
func readEnv(contents []byte) map[string]string {
	env := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if unquoted, err := strconv.Unquote(value); err == nil {
			value = unquoted
		} else {
			value = strings.Trim(value, "'")
		}
		env[strings.TrimSpace(key)] = value
	}
	return env
}

// withoutLine removes the KEY= line from .env.
func withoutLine(contents []byte, key string) []byte {
	var kept [][]byte
	for _, line := range bytes.SplitAfter(contents, []byte("\n")) {
		if !bytes.HasPrefix(bytes.TrimSpace(line), []byte(key+"=")) {
			kept = append(kept, line)
		}
	}
	return bytes.Join(kept, nil)
}

// install writes an installed file, or updates it, unless you edited it.
func install(p *Plan, path, template string) {
	var existing *string
	if contents := p.current(path); contents != nil {
		existing = new(string)
		*existing = string(contents)
	}
	switch action, diff := generated.Decide(path, existing, template); action {
	case generated.Write:
		p.set(path, []byte(generated.Stamp(template)))
	case generated.KeepEdited:
		p.Kept = append(p.Kept, Kept{Path: path, Diff: diff})
	}
}

// template returns a template with its imports of the app module pointed at this
// application's module.
func (p *Plan) template(source string) string {
	if p.module == "app" {
		return source
	}
	return strings.ReplaceAll(source, `"app/`, `"`+p.module+`/`)
}

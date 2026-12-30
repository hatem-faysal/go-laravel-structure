package structure

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// newApp copies the stock Laravel for Go application in testdata/app to a temporary folder, as
// laravel new --go leaves it: with a .env and the app binary that laravel dev builds.
func newApp(t *testing.T, env ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/app")); err != nil {
		t.Fatal(err)
	}
	contents := read(t, root, ".env.example")
	for _, line := range env {
		contents = setEnv(contents, line)
	}
	write(t, root, ".env", contents)
	write(t, root, "app", "binary")
	return root
}

// setEnv sets the KEY=value line in an env file, uncommenting the key when it is commented out.
func setEnv(contents, line string) string {
	key, _, _ := strings.Cut(line, "=")
	lines := strings.Split(contents, "\n")
	for i, existing := range lines {
		if strings.HasPrefix(strings.TrimLeft(existing, "# "), key+"=") {
			lines[i] = line
			return strings.Join(lines, "\n")
		}
	}
	return contents + line + "\n"
}

func read(t *testing.T, root, path string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func write(t *testing.T, root, path, contents string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(root, path string) bool {
	_, err := os.Stat(filepath.Join(root, path))
	return err == nil
}

// snapshot hashes every file and folder under root, to tell whether anything changed.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	hash := sha256.New()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fmt.Fprintln(hash, path)
		if entry.Type().IsRegular() {
			contents, err := os.ReadFile(path)
			hash.Write(contents)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func convert(t *testing.T, root string) *Plan {
	t.Helper()
	p, err := Run(Options{Root: root, NoCheck: true})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConvert(t *testing.T) {
	root := newApp(t)
	p := convert(t, root)

	for _, path := range []string{
		"app/Http/Controllers/welcome/welcome.go",
		"app/Models/User.go",
		"app/Console/Commands/commands.go",
		"app/Events/example.go",
		"app/Listeners/listeners.go",
		"app/Jobs/jobs.go",
		"app/Services/Services.go",
		"app/Console/Commands/Make.go",
		"app/Console/Commands/MigrateRollback.go",
		"app/Console/Commands/generator/generator.go",
		"config/database.go",
	} {
		if !exists(root, path) {
			t.Errorf("%s is missing", path)
		}
	}
	for _, path := range []string{"handlers", "models", "commands", "events", "listeners", "jobs", "services"} {
		if exists(root, path) {
			t.Errorf("%s is still there", path)
		}
	}
	if !slices.ContainsFunc(p.Moves, func(m Move) bool { return m.From == "models/user.go" && m.To == "app/Models/User.go" }) {
		t.Errorf("models/user.go didn't move to app/Models/User.go: %v", p.Moves)
	}

	if web := read(t, root, "routes/web.go"); !strings.Contains(web, `"app/app/Http/Controllers/welcome"`) {
		t.Errorf("routes/web.go still imports the old folder:\n%s", web)
	}
	bootstrap := read(t, root, "bootstrap/app.go")
	for _, want := range []string{`"app/app/Models"`, `"app/app/Console/Commands"`, "appconfig.Database,", `appconfig "app/config"`} {
		if !strings.Contains(bootstrap, want) {
			t.Errorf("bootstrap/app.go has no %s:\n%s", want, bootstrap)
		}
	}
	if commands := read(t, root, "app/Console/Commands/commands.go"); !strings.Contains(commands, "&MigrateRollback{}") || !strings.Contains(commands, "&MakeModel{}") {
		t.Errorf("the commands aren't registered:\n%s", commands)
	}
	migrations := read(t, root, "database/migrations/migrations.go")
	if !regexp.MustCompile(`"0001_01_01_000000_create_users_table": +rollbackCreateUsersTable,`).MatchString(migrations) {
		t.Errorf("the stock rollbacks aren't registered:\n%s", migrations)
	}
	if users := read(t, root, "database/migrations/0001_01_01_000000_create_users_table.go"); !strings.Contains(users, "func rollbackCreateUsersTable(") {
		t.Errorf("the users migration has no rollback:\n%s", users)
	}

	if exists(root, "app/app") || strings.Contains(read(t, root, ".gitignore"), "/app\n") {
		t.Error("the app binary or its .gitignore line is still there")
	}
	if readme := read(t, root, "README.md"); strings.Contains(readme, "handlers/") {
		t.Errorf("README.md still names handlers/:\n%s", readme)
	}

	for _, path := range p.Written() {
		if !strings.HasSuffix(path, ".go") {
			continue
		}
		contents := read(t, root, path)
		if formatted, err := format.Source([]byte(contents)); err != nil || string(formatted) != contents {
			t.Errorf("%s isn't formatted as gofmt does (%v)", path, err)
		}
	}

	if again := convert(t, root); !again.Empty() {
		t.Errorf("a second run changed something: %+v %v", again.Moves, again.Written())
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	root := newApp(t)
	before := snapshot(t, root)

	p, err := Run(Options{Root: root, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if p.Empty() || len(p.Changes()) == 0 {
		t.Error("the dry run found nothing to change")
	}
	if snapshot(t, root) != before {
		t.Error("the dry run changed files")
	}
}

func TestFailedCheckPutsTheProjectBack(t *testing.T) {
	root := newApp(t)
	before := snapshot(t, root)

	p, err := work(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := apply(p, func() error { return errors.New("the build failed") }); err == nil || !strings.Contains(err.Error(), "put back") {
		t.Fatalf("apply returned %v", err)
	}
	if snapshot(t, root) != before {
		t.Error("the project wasn't put back as it was")
	}
}

func TestDestinationThatExistsStopsTheRun(t *testing.T) {
	root := newApp(t)
	if err := os.Remove(filepath.Join(root, "app")); err != nil {
		t.Fatal(err)
	}
	write(t, root, "app/Models/User.go", "package models\n")
	before := snapshot(t, root)

	if _, err := Run(Options{Root: root, NoCheck: true}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("Run returned %v", err)
	}
	if snapshot(t, root) != before {
		t.Error("files changed")
	}
}

func TestEditedFileIsKept(t *testing.T) {
	root := newApp(t)
	convert(t, root)
	edited := read(t, root, "config/database.go") + "// mine\n"
	write(t, root, "config/database.go", edited)

	p := convert(t, root)
	if len(p.Kept) != 1 || p.Kept[0].Path != "config/database.go" || !strings.Contains(p.Kept[0].Diff, "-// mine") {
		t.Errorf("Kept = %+v", p.Kept)
	}
	if read(t, root, "config/database.go") != edited {
		t.Error("the edited file was overwritten")
	}
}

func TestDatabaseDriver(t *testing.T) {
	for _, test := range []struct{ connection, driver string }{
		{"sqlite", "sqlite.Driver"},
		{"mysql", "mysql.Driver"},
		{"mariadb", "mysql.Driver"},
		{"pgsql", "postgres.Driver"},
	} {
		t.Run(test.connection, func(t *testing.T) {
			root := newApp(t, "DB_CONNECTION="+test.connection, "DB_DATABASE=laravel")
			p, err := Run(Options{Root: root, DryRun: true})
			if err != nil {
				t.Fatal(err)
			}
			bootstrap := string(p.current("bootstrap/app.go"))
			if !strings.Contains(bootstrap, "[]db.Driver{"+test.driver+"}") {
				t.Errorf("bootstrap/app.go doesn't use %s:\n%s", test.driver, bootstrap)
			}
			if p.Tidy != (test.driver != "postgres.Driver") {
				t.Errorf("Tidy = %v", p.Tidy)
			}
			if strings.Contains(string(p.current(".env")), "\nDATABASE_URL=") {
				t.Error("DATABASE_URL is still in .env, and it would win over DB_*")
			}
		})
	}
}

func TestOnlyChangesLaravelApplications(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module example.com/other\n\ngo 1.24\n")
	if _, err := Run(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "go.laravel.com") {
		t.Errorf("Run returned %v", err)
	}
	if _, err := Run(Options{Root: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "no go.mod") {
		t.Errorf("Run returned %v", err)
	}
}

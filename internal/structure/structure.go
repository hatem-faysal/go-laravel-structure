// Package structure gives a Laravel for Go application the folders of Laravel PHP, sets its
// database up from DB_* in .env, and installs the make:* and migrate:rollback commands.
package structure

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Options say where and how to run.
type Options struct {
	// Root is the application's folder.
	Root string
	// DryRun works out the changes without making them.
	DryRun bool
	// NoCheck skips building the application after the changes.
	NoCheck bool
}

// Run works out every change, then makes them unless the options say not to. The plan it
// returns lists the changes.
func Run(options Options) (*Plan, error) {
	root, err := filepath.Abs(options.Root)
	if err != nil {
		return nil, err
	}
	p, err := work(root)
	if err != nil || options.DryRun || p.Empty() {
		return p, err
	}

	var verify func() error
	if !options.NoCheck {
		verify = func() error { return check(root) }
	}
	return p, apply(p, verify)
}

// work works out the plan for the application in root, changing nothing.
func work(root string) (*Plan, error) {
	module, err := laravelModule(root)
	if err != nil {
		return nil, err
	}

	p := newPlan(root, module)
	for _, step := range []func(*Plan) error{planMoves, planImports, planDocs, planBinary, planDatabase, planCommands} {
		if err := step(p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// laravelModule reads the module path from go.mod, and fails unless the module requires
// Laravel for Go, so the tool never changes another kind of project.
func laravelModule(root string) (string, error) {
	contents, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("no go.mod in %s; run laravel-structure in a Laravel for Go application", root)
	}
	if err != nil {
		return "", err
	}

	var module string
	requiresLaravel := false
	for line := range strings.Lines(string(contents)) {
		fields := strings.Fields(line)
		switch {
		case len(fields) >= 2 && fields[0] == "module":
			module = strings.Trim(fields[1], `"`)
		case len(fields) >= 2 && (fields[0] == "go.laravel.com" || fields[0] == "require" && fields[1] == "go.laravel.com"):
			requiresLaravel = true
		}
	}
	if module == "" {
		return "", errors.New("go.mod has no module line")
	}
	if !requiresLaravel {
		return "", errors.New("this module doesn't require go.laravel.com; laravel-structure only changes a Laravel for Go application")
	}
	return module, nil
}

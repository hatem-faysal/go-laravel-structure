package structure

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// apply makes the plan's changes, then runs check. If a change or the check fails, it puts every
// file back as it was.
func apply(p *Plan, check func() error) error {
	t := &transaction{root: p.root, saved: map[string]bool{}}
	err := t.run(p, check)
	if err == nil {
		return t.commit()
	}
	if restoreErr := t.restore(); restoreErr != nil {
		return fmt.Errorf("%w\nputting the files back also failed: %v", err, restoreErr)
	}
	return fmt.Errorf("%w\nyour project was put back as it was", err)
}

// A transaction records each file it changes, so it can put them back.
type transaction struct {
	root    string
	files   []savedFile
	saved   map[string]bool
	created []string // folders it created, outermost first
	removed []string // folders it removed, innermost first
}

// A savedFile is a file as it was before the transaction changed it.
type savedFile struct {
	path     string
	contents []byte
	mode     fs.FileMode
	existed  bool
	backup   string // where a removed file waits, for a large file such as the app binary
}

func (t *transaction) run(p *Plan, check func() error) error {
	for _, path := range p.Removes {
		if err := t.removeLarge(path); err != nil {
			return err
		}
	}
	for _, move := range p.Moves {
		if err := t.write(move.To, p.current(move.To)); err != nil {
			return err
		}
	}
	for _, path := range p.Written() {
		if err := t.write(path, p.writes[path]); err != nil {
			return err
		}
	}
	for _, move := range p.Moves {
		if err := t.remove(move.From); err != nil {
			return err
		}
	}
	if err := t.removeEmptyFolders(p); err != nil {
		return err
	}

	if p.Tidy {
		for _, path := range []string{"go.mod", "go.sum"} {
			if err := t.save(path); err != nil {
				return err
			}
		}
		if err := goCommand(p.root, "mod", "tidy"); err != nil {
			return err
		}
	}
	if check != nil {
		return check()
	}
	return nil
}

func (t *transaction) write(path string, contents []byte) error {
	if err := t.save(path); err != nil {
		return err
	}
	abs := t.abs(path)
	if err := t.mkdirAll(filepath.Dir(abs)); err != nil {
		return err
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(abs); err == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(abs, contents, mode)
}

func (t *transaction) remove(path string) error {
	if err := t.save(path); err != nil {
		return err
	}
	return os.Remove(t.abs(path))
}

// removeLarge moves a file aside instead of keeping its contents in memory.
func (t *transaction) removeLarge(path string) error {
	abs := t.abs(path)
	backup := abs + ".laravel-structure-backup"
	if err := os.Rename(abs, backup); err != nil {
		return err
	}
	t.files = append(t.files, savedFile{path: path, existed: true, backup: backup})
	t.saved[path] = true
	return nil
}

// save records a file as it is, the first time the transaction touches it.
func (t *transaction) save(path string) error {
	if t.saved[path] {
		return nil
	}
	t.saved[path] = true
	info, err := os.Stat(t.abs(path))
	if errors.Is(err, fs.ErrNotExist) {
		t.files = append(t.files, savedFile{path: path})
		return nil
	}
	if err != nil {
		return err
	}
	contents, err := os.ReadFile(t.abs(path))
	if err != nil {
		return err
	}
	t.files = append(t.files, savedFile{path: path, contents: contents, mode: info.Mode().Perm(), existed: true})
	return nil
}

func (t *transaction) mkdirAll(dir string) error {
	var missing []string
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(d); err == nil {
			break
		}
		missing = append(missing, d)
		if d == filepath.Dir(d) {
			break
		}
	}
	slices.Reverse(missing)
	for _, d := range missing {
		if err := os.Mkdir(d, 0o755); err != nil {
			return err
		}
		t.created = append(t.created, d)
	}
	return nil
}

// removeEmptyFolders removes the folders the moves left empty, such as handlers/.
func (t *transaction) removeEmptyFolders(p *Plan) error {
	for _, r := range rules {
		root := t.abs(r.from)
		if _, err := os.Stat(root); err != nil {
			continue
		}
		var dirs []string
		filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.IsDir() {
				dirs = append(dirs, path)
			}
			return nil
		})
		slices.Reverse(dirs) // innermost first
		for _, dir := range dirs {
			if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
				if err := os.Remove(dir); err != nil {
					return err
				}
				t.removed = append(t.removed, dir)
			}
		}
	}
	return nil
}

// commit removes what the transaction kept to put back.
func (t *transaction) commit() error {
	for _, file := range t.files {
		if file.backup != "" {
			if err := os.Remove(file.backup); err != nil {
				return err
			}
		}
	}
	return nil
}

// restore puts every file and folder back as it was.
func (t *transaction) restore() error {
	var errs []error
	for i := len(t.removed) - 1; i >= 0; i-- {
		errs = append(errs, os.MkdirAll(t.removed[i], 0o755))
	}
	for i := len(t.files) - 1; i >= 0; i-- {
		file := t.files[i]
		abs := t.abs(file.path)
		switch {
		case file.backup != "":
			os.RemoveAll(abs) // the folder that took its place, if the transaction made one
			errs = append(errs, os.Rename(file.backup, abs))
		case !file.existed:
			if err := os.Remove(abs); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
		default:
			errs = append(errs, os.MkdirAll(filepath.Dir(abs), 0o755), os.WriteFile(abs, file.contents, file.mode))
		}
	}
	for i := len(t.created) - 1; i >= 0; i-- {
		if entries, err := os.ReadDir(t.created[i]); err == nil && len(entries) == 0 {
			errs = append(errs, os.Remove(t.created[i]))
		}
	}
	return errors.Join(errs...)
}

func (t *transaction) abs(path string) string {
	return filepath.Join(t.root, filepath.FromSlash(path))
}

// check builds the application and compiles its tests without running them, as cargo check
// --all-targets does.
func check(root string) error {
	if err := goCommand(root, "build", "./..."); err != nil {
		return err
	}
	return goCommand(root, "test", "-count=1", "-run=^$", "./...")
}

// goCommand runs go with args in root, and returns its output when it fails.
func goCommand(root string, args ...string) error {
	command := exec.Command(goBinary(), args...)
	command.Dir = root
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go %s failed:\n%s", strings.Join(args, " "), strings.TrimSpace(string(output)))
	}
	return nil
}

// goBinary finds go: on the PATH, or else in the Go that built this tool.
func goBinary() string {
	if path, err := exec.LookPath("go"); err == nil {
		return path
	}
	return filepath.Join(runtime.GOROOT(), "bin", "go")
}

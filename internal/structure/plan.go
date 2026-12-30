package structure

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
)

// A Plan is every change to make, worked out before any file changes.
type Plan struct {
	// Moves are the files that move, in the order they were found.
	Moves []Move
	// Removes are files to delete, such as the old app binary.
	Removes []string
	// Kept are installed files you edited, which were left as they are.
	Kept []Kept
	// Warnings are things the tool couldn't do and you may want to.
	Warnings []string
	// Database says which database the application uses.
	Database string
	// Tidy runs go mod tidy, after the database driver changed.
	Tidy bool

	root   string
	module string
	writes map[string][]byte
	order  []string
}

// A Move is a file moving to its Laravel place. Its contents may change too.
type Move struct {
	From, To string
}

// Kept is an installed file you edited, with the diff of the update it didn't get.
type Kept struct {
	Path, Diff string
}

// A Change is one file the plan writes: its path, and its contents before and after.
type Change struct {
	Path     string
	From     string // where it was, for a file that moves
	Old, New []byte
}

func newPlan(root, module string) *Plan {
	return &Plan{root: root, module: module, writes: map[string][]byte{}}
}

// Empty reports whether the plan changes nothing.
func (p *Plan) Empty() bool {
	return len(p.Moves) == 0 && len(p.writes) == 0 && len(p.Removes) == 0 && !p.Tidy
}

// Written returns the files the plan writes that don't move: new and edited files.
func (p *Plan) Written() []string {
	var written []string
	for _, path := range p.order {
		if p.movedFrom(path) == "" {
			written = append(written, path)
		}
	}
	return written
}

// Changes returns every file the plan writes, with its contents before and after, for the diffs
// that --dry-run prints.
func (p *Plan) Changes() []Change {
	var changes []Change
	for _, move := range p.Moves {
		old, _ := os.ReadFile(p.abs(move.From))
		changes = append(changes, Change{Path: move.To, From: move.From, Old: old, New: p.current(move.To)})
	}
	for _, path := range p.Written() {
		old, _ := os.ReadFile(p.abs(path))
		changes = append(changes, Change{Path: path, Old: old, New: p.writes[path]})
	}
	return changes
}

// current returns a file's contents as the plan leaves it so far, or nil when it has none.
func (p *Plan) current(path string) []byte {
	if contents, ok := p.writes[path]; ok {
		return contents
	}
	if p.isMovedAway(path) {
		return nil
	}
	if from := p.movedFrom(path); from != "" {
		path = from
	}
	contents, err := os.ReadFile(p.abs(path))
	if err != nil {
		return nil
	}
	return contents
}

// set makes the plan leave the file with contents. Setting a file to what it already holds
// changes nothing.
func (p *Plan) set(path string, contents []byte) {
	if _, ok := p.writes[path]; !ok {
		if bytes.Equal(p.current(path), contents) && p.movedFrom(path) == "" {
			return
		}
		p.order = append(p.order, path)
	}
	p.writes[path] = contents
}

func (p *Plan) movedFrom(path string) string {
	for _, move := range p.Moves {
		if move.To == path {
			return move.From
		}
	}
	return ""
}

func (p *Plan) isMovedAway(path string) bool {
	return slices.ContainsFunc(p.Moves, func(move Move) bool { return move.From == path })
}

func (p *Plan) abs(path string) string {
	return filepath.Join(p.root, filepath.FromSlash(path))
}

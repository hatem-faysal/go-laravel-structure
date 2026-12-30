// Command laravel-structure gives a Laravel for Go application the folder structure of Laravel
// PHP, sets its database up from DB_* in .env, and adds the make:* and migrate:rollback
// commands.
//
//	go install github.com/hatem-faysal/go-laravel-structure/cmd/laravel-structure@latest
//	laravel-structure
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hatem-faysal/go-laravel-structure/internal/structure"
	"github.com/hatem-faysal/go-laravel-structure/templates/generator"
)

const version = "0.1.1"

func main() {
	options := structure.Options{}
	showVersion := false
	flag.StringVar(&options.Root, "path", ".", "The application's `folder`")
	flag.BoolVar(&options.DryRun, "dry-run", false, "Print every change and its diff, without making it")
	flag.BoolVar(&options.NoCheck, "no-check", false, "Don't build the application after the changes")
	flag.BoolVar(&showVersion, "version", false, "Print the version")
	flag.Parse()

	if showVersion {
		fmt.Println("laravel-structure", version)
		return
	}

	plan, err := structure.Run(options)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	report(os.Stdout, plan, options.DryRun)
}

func report(out io.Writer, plan *structure.Plan, dryRun bool) {
	if plan.Empty() {
		printKept(out, plan)
		printWarnings(out, plan)
		fmt.Fprintln(out, "This application already uses the Laravel structure and its database settings are up to date. Nothing to do.")
		return
	}

	if len(plan.Moves) > 0 {
		fmt.Fprintln(out, "Move:")
		for _, move := range plan.Moves {
			fmt.Fprintf(out, "  %s → %s\n", move.From, move.To)
		}
		fmt.Fprintln(out)
	}
	if written := plan.Written(); len(written) > 0 {
		fmt.Fprintln(out, "Update:")
		for _, path := range written {
			fmt.Fprintln(out, "  "+path)
		}
		fmt.Fprintln(out)
	}
	if len(plan.Removes) > 0 {
		fmt.Fprintln(out, "Remove:")
		for _, path := range plan.Removes {
			fmt.Fprintf(out, "  %s (the binary that go build writes, which would be in the way of the app folder)\n", path)
		}
		fmt.Fprintln(out)
	}
	if plan.Database != "" {
		fmt.Fprintf(out, "Database: %s\n\n", plan.Database)
	}
	printKept(out, plan)
	printWarnings(out, plan)

	if dryRun {
		fmt.Fprintln(out, "Changes:")
		for _, change := range plan.Changes() {
			label := change.Path
			if change.From != "" && change.From != change.Path {
				label = change.From + " → " + change.Path
			}
			if diff := generator.UnifiedDiff(label, string(change.Old), string(change.New)); diff != "" {
				fmt.Fprint(out, diff)
			}
		}
		fmt.Fprintln(out, "\nDry run: nothing was changed.")
		return
	}
	fmt.Fprintln(out, "Done.")
}

func printKept(out io.Writer, plan *structure.Plan) {
	for _, kept := range plan.Kept {
		fmt.Fprintf(out, "Kept %s: you edited it, so it was not updated. The update would change:\n%s", kept.Path, kept.Diff)
		fmt.Fprintln(out, "To take the update, delete the file and run laravel-structure again.")
		fmt.Fprintln(out)
	}
}

func printWarnings(out io.Writer, plan *structure.Plan) {
	for _, warning := range plan.Warnings {
		fmt.Fprintln(out, "Warning: "+warning)
	}
	if len(plan.Warnings) > 0 {
		fmt.Fprintln(out)
	}
}

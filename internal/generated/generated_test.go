package generated

import (
	"go/format"
	"strings"
	"testing"
)

const template = Marker + "\n\npackage commands\n"

func decide(existing *string) (Action, string) {
	return Decide("Make.go", existing, template)
}

func TestNewFileIsWritten(t *testing.T) {
	if action, _ := decide(nil); action != Write {
		t.Errorf("got %v", action)
	}
}

func TestUpToDateFileIsKept(t *testing.T) {
	current := Stamp(template)
	if action, _ := decide(&current); action != Keep {
		t.Errorf("got %v", action)
	}
}

func TestUneditedOlderVersionIsUpdated(t *testing.T) {
	older := Stamp(Marker + "\n\npackage commands // older\n")
	if action, _ := decide(&older); action != Write {
		t.Errorf("got %v", action)
	}
}

func TestEditedFileIsKeptWithTheDiff(t *testing.T) {
	edited := strings.Replace(Stamp(template), "package commands", "package commands // my edit", 1)
	action, diff := decide(&edited)
	if action != KeepEdited {
		t.Fatalf("got %v", action)
	}
	if !strings.Contains(diff, "-package commands // my edit") || !strings.Contains(diff, "+package commands") {
		t.Errorf("diff:\n%s", diff)
	}
}

func TestYourOwnFileIsKept(t *testing.T) {
	mine := "package commands\n"
	if action, _ := decide(&mine); action != Keep {
		t.Errorf("got %v", action)
	}
}

func TestUneditedFileFrom010IsUpdated(t *testing.T) {
	// 0.1.0 wrote the checksum line right after the code, without a blank line.
	old := template + checksumPrefix + checksum(template) + "\n"
	if action, _ := Decide("Make.go", &old, template+"// new\n"); action != Write {
		t.Errorf("got %v", action)
	}
}

func TestStampedFileIsFormatted(t *testing.T) {
	stamped := Stamp(template)
	formatted, err := format.Source([]byte(stamped))
	if err != nil {
		t.Fatal(err)
	}
	if string(formatted) != stamped {
		t.Errorf("gofmt changes the file:\n%s", formatted)
	}
}

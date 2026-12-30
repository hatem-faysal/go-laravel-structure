package generated

import (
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

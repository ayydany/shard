package adapters

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

func TestLinux(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	adapter, err := For("linux")
	if err != nil {
		t.Fatal(err)
	}
	got := adapter.TerminalCommand("/w/my app", []string{"hi"})
	want := []string{"kitty", "--single-instance", "--directory", "/w/my app", "/bin/zsh", "-lic", "claude hi; exec /bin/zsh -l"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	if _, err := adapter.Ask("Add:"); err == nil {
		t.Fatal("there is no dialog here")
	}
}

func TestUnknownSystemIsRefused(t *testing.T) {
	if _, err := For("windows"); err == nil {
		t.Fatal("accepted")
	}
}

func TestCoreKnowsNoDesktop(t *testing.T) {
	files, _ := filepath.Glob("../core/*.go")
	if len(files) == 0 {
		t.Fatal("no files")
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if found := regexp.MustCompile(`GOOS|shard/adapters`).Find(text); found != nil {
			t.Errorf("%s has %s", file, found)
		}
	}
}

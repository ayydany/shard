package macos

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ayydany/shard/core"
)

func TestTerminals(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	real := kittyApps
	t.Cleanup(func() { kittyApps = real })
	last := func(command []string) string { return command[len(command)-1] }

	kittyApps = []string{"/"}
	kitty := Adapter{}.TerminalCommand("/w/my app", []string{"it's"})
	if !slices.Equal(kitty[:4], []string{"open", "-na", "kitty", "--args"}) || last(kitty) != `claude 'it'"'"'s'; exec /bin/zsh -l` {
		t.Fatal(kitty)
	}
	kittyApps = nil
	if plain := (Adapter{}).TerminalCommand("/w/my app", []string{"it's"}); last(plain) != `cd '/w/my app' && claude 'it'"'"'s'` {
		t.Fatal(plain)
	}
}

func TestNotificationURL(t *testing.T) {
	want := "swiftbar://notify?name=shard&title=A%20%26%20B&body=Wants%20to%20use%20Bash"
	if got := swiftbarURLs("A & B", "Wants to use Bash"); len(got) != 2 || got[1] != want {
		t.Fatal(got)
	}
}

func menu(live map[string]core.Live) string {
	sessions := []core.WorkSession{{Key: "k", Title: "Fix: the thing", Next: "Review | merge", Session: "one"}}
	inbox := core.Snapshot{Groups: []core.Group{{Label: "Today", Tasks: []core.TaskView{
		{ID: "id", Rendered: core.Rendered{Plain: "Do a|b", Tags: []string{"claude"}}}}}}}
	return Menu(sessions, live, map[string]string{"k": "/w/app"}, inbox, "/bin/shard", time.Unix(1000, 0))
}

func TestMenu(t *testing.T) {
	text := menu(nil)
	for _, want := range []string{"\nFix: the thing | length=60 emojize=false symbolize=false\n--Next: Review ¦ merge |",
		"\n--Resume in Claude | sfimage=play.fill bash=/bin/shard param1=resume param2=k terminal=false",
		"\n--Start with Claude |", "\nDo a¦b (today) |"} {
		if !strings.Contains(text, want) {
			t.Errorf("expected %q in:\n%s", want, text)
		}
	}
	for line := range strings.Lines(text) {
		if strings.Count(line, "|") > 1 {
			t.Error(line)
		}
	}
}

func TestMenuCountsBlockedSessions(t *testing.T) {
	text := menu(map[string]core.Live{
		"one":   {State: core.State{State: "waiting", Detail: "Wants to use Bash"}, Since: 700, Cwd: "/w/app"},
		"other": {State: core.State{State: "running"}, Since: 990, Cwd: "/w/tool"}})
	if !strings.HasPrefix(text, "1 | ") || !strings.Contains(text, "Wants to use Bash · 5 min") ||
		strings.Contains(text, "--Resume in Claude") || !strings.Contains(text, "\ntool | ") {
		t.Fatal(text)
	}
}

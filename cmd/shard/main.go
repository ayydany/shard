// Command shard joins the core to the adapter for this desktop. The widget and
// the menu do everything through it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/ayydany/shard/adapters"
	"github.com/ayydany/shard/adapters/macos"
	"github.com/ayydany/shard/core"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	all := commands(stdin, stdout)
	if len(args) == 0 {
		fmt.Fprintln(stderr, overallHelp(all))
		return 2
	}
	if args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintln(stdout, overallHelp(all))
		return 0
	}
	at := slices.IndexFunc(all, func(c command) bool { return c.name == args[0] })
	if at < 0 {
		fmt.Fprintf(stderr, "shard: there is no command %q. See shard --help.\n", args[0])
		return 2
	}
	call, err := all[at].parse(args[1:])
	if err == nil {
		err = all[at].run(call)
	}
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.Is(err, wantsHelp{}):
		fmt.Fprintln(stdout, all[at].fullHelp())
		return 0
	case errors.As(err, &usage):
		fmt.Fprintln(stderr, "shard:", err)
		return 2
	}
	fmt.Fprintln(stderr, err)
	return 1
}

func commands(stdin io.Reader, stdout io.Writer) []command {
	profile := option{"profile", "personal", "which inbox", []string{"personal", "work"}}
	// inbox is for commands that change tasks. They print the token for undo,
	// which the widget reads from this line too.
	inbox := func(change func(inbox core.Inbox, call call, today time.Time) (string, error)) func(call) error {
		return func(call call) error {
			vault, err := findVault()
			if err != nil {
				return err
			}
			token, err := change(core.OpenInbox(vault, call.options["profile"]), call, core.DateOf(time.Now()))
			if err != nil {
				return err
			}
			if token == "" {
				fmt.Fprintln(stdout, "Nothing changed.")
			} else {
				fmt.Fprintln(stdout, "Undo with: shard undo "+token)
			}
			return nil
		}
	}
	setDone := func(done bool) func(call) error {
		return inbox(func(inbox core.Inbox, call call, _ time.Time) (string, error) {
			return inbox.SetDone(call.args[0], done)
		})
	}
	return []command{
		{"list", "print everything the widget shows as JSON", nil,
			[]option{{"max-age", "300", "seconds before asking Obsidian for reminders again", nil}},
			func(call call) error { return list(stdout, call.options["max-age"]) }},
		{"add", "add a task", []string{"text"},
			[]option{{"date", "today", "today, tomorrow, a weekday or YYYY-MM-DD", nil}, profile},
			inbox(func(inbox core.Inbox, call call, today time.Time) (string, error) {
				date, err := core.ParseDay(call.options["date"], today)
				if err != nil {
					return "", err
				}
				return inbox.Add(call.args[0], date)
			})},
		{"done", "tick a task", []string{"id"}, []option{profile}, setDone(true)},
		{"undone", "untick a task", []string{"id"}, []option{profile}, setDone(false)},
		{"edit", "change a task's text", []string{"id", "text"}, []option{profile},
			inbox(func(inbox core.Inbox, call call, _ time.Time) (string, error) {
				return inbox.Edit(call.args[0], call.args[1])
			})},
		{"delete", "delete a task and its subtasks", []string{"id"}, []option{profile},
			inbox(func(inbox core.Inbox, call call, _ time.Time) (string, error) { return inbox.Delete(call.args[0]) })},
		{"undo", "take back the last inbox change", []string{"token"}, nil,
			func(call call) error { return core.Undo(call.args[0]) }},
		{"move", "move a task to another day", []string{"id", "date"}, []option{profile},
			inbox(func(inbox core.Inbox, call call, today time.Time) (string, error) {
				date, err := core.ParseDay(call.args[1], today)
				if err != nil {
					return "", err
				}
				return inbox.Move(call.args[0], date)
			})},
		{"clear", "remove ticked tasks", nil, []option{{"tag", "", "only the ones with this tag", nil}, profile},
			inbox(func(inbox core.Inbox, call call, _ time.Time) (string, error) {
				return inbox.Clear(call.options["tag"])
			})},
		{"profile", "choose what this machine shows: launchpad (follow it), personal, work or both", []string{"choice"}, nil,
			func(call call) error { return core.ChooseProfile(call.args[0]) }},
		{"journal", "add to the daily note", []string{"text"},
			[]option{{"date", "today", "today, yesterday or YYYY-MM-DD", nil}},
			func(call call) error { return writeJournal(call.args[0], call.options["date"]) }},
		{"dismiss", "dismiss a reminder", []string{"key"}, nil, func(call call) error {
			vault, err := findVault()
			if err != nil {
				return err
			}
			return core.OpenObsidian(vault).Dismiss(call.args[0])
		}},
		{"ask", "add a task from a macOS dialog", nil, []option{profile},
			inbox(func(inbox core.Inbox, _ call, today time.Time) (string, error) {
				adapter, err := adapters.For(runtime.GOOS)
				if err != nil {
					return "", err
				}
				text, err := adapter.Ask("Add to " + inbox.Name() + ":")
				if err != nil || text == "" {
					return "", err
				}
				return inbox.Add(text, today)
			})},
		{"alarms", "ring for tasks with a time that has come", nil,
			[]option{{"as", "ring", "ring, or json to print them for a view that rings by itself", []string{"ring", "json"}}},
			func(call call) error { return ringAlarms(stdout, call.options["as"] == "json") }},
		{"snooze", "ring for a task again in 10 minutes", []string{"id"}, []option{profile}, func(call call) error {
			return core.Alarm{Inbox: call.options["profile"], ID: call.args[0]}.Snooze(time.Now())
		}},
		{"ring", "show a task's alarm and wait for an answer", []string{"id"}, []option{profile}, func(call call) error {
			return ring(core.Alarm{Inbox: call.options["profile"], ID: call.args[0]})
		}},
		{"start", "open Claude on a task", []string{"id"}, []option{profile},
			func(call call) error { return start(call.options["profile"], call.args[0]) }},
		{"sessions", "print active work sessions as JSON", nil, nil, func(call) error { return printSessions(stdout) }},
		{"resume", "resume a work session in Claude", []string{"key"}, nil, func(call call) error { return resume(call.args[0]) }},
		{"swiftbar", "print the macOS menu", nil, nil, func(call) error { return swiftbar(stdout) }},
		{"update", "install the latest release", nil, []option{{"check", "no", "yes only says whether there is one", []string{"no", "yes"}}},
			func(call call) error { return update(stdout, call.options["check"] == "yes") }},
		{"hook", "record a Claude Code hook event from stdin", nil, nil, func(call) error {
			hook(stdin)
			return nil
		}},
		{"hooks", "add or remove the hooks in Claude's settings", []string{"install|remove"}, nil, func(call call) error {
			if call.args[0] != "install" && call.args[0] != "remove" {
				return usageError("expected shard hooks install|remove")
			}
			said, err := core.UpdateHooks(call.args[0] == "install")
			if err == nil {
				fmt.Fprintln(stdout, said)
			}
			return err
		}},
	}
}

func findVault() (string, error) {
	adapter, err := adapters.For(runtime.GOOS)
	if err != nil {
		return "", err
	}
	return core.FindVault(adapter.ObsidianConfig())
}

func printJSON(out io.Writer, value any) error {
	data, err := core.Encode(value)
	if err == nil {
		_, err = fmt.Fprintln(out, string(data))
	}
	return err
}

func list(out io.Writer, maxAge string) error {
	age, err := strconv.ParseFloat(maxAge, 64)
	if err != nil {
		return usageError("--max-age must be a number of seconds")
	}
	vault, err := findVault()
	if err != nil {
		return err
	}
	lookForUpdate()
	now := time.Now()
	facts, err := core.OpenObsidian(vault).Load(age, now)
	if err != nil {
		return err
	}
	shown, err := core.Overview(vault, now, facts)
	if err != nil {
		return err
	}
	return printJSON(out, shown)
}

func writeJournal(text, day string) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	today := core.DateOf(time.Now())
	date, err := core.ParseDay(day, today)
	if err != nil {
		return err
	}
	if date.After(today) {
		return core.Problem("That day hasn't happened yet.")
	}
	if err := core.OpenJournal(vault).Add(text, date); err != nil {
		return err
	}
	return core.OpenObsidian(vault).Forget()
}

func printSessions(out io.Writer) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	live, err := core.LiveSessions()
	if err != nil {
		return err
	}
	type session struct {
		core.WorkSession
		Live *core.Live `json:"live"`
	}
	shown := []session{}
	for _, work := range core.WorkSessions(vault) {
		entry := session{WorkSession: work}
		if found, ok := live[work.Session]; ok {
			entry.Live = &found
		}
		shown = append(shown, entry)
	}
	return printJSON(out, shown)
}

func swiftbar(out io.Writer) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	live, err := core.LiveSessions()
	if err != nil {
		return err
	}
	inbox, err := core.OpenInbox(vault, "work").Snapshot(core.DateOf(time.Now()))
	if err != nil {
		return err
	}
	// The link that the menu was started through, which outlives a rebuild.
	launcher, err := exec.LookPath(os.Args[0])
	if err == nil {
		launcher, err = filepath.Abs(launcher)
	}
	if err != nil {
		return err
	}
	sessions := core.WorkSessions(vault)
	folders := map[string]string{}
	for _, session := range sessions {
		if session.Session != "" {
			folders[session.Key] = core.SessionFolder(session.Session)
		}
	}
	menu := macos.Menu(sessions, live, folders, inbox, launcher, time.Now())
	lookForUpdate()
	if version := core.AvailableUpdate(); version != "" {
		menu += macos.UpdateItem(version, launcher)
	}
	_, err = fmt.Fprintln(out, menu)
	return err
}

// lookForUpdate asks GitHub now and then, in a process of its own, so that the
// views never wait for it. They see the answer the next time.
func lookForUpdate() {
	if !core.TakeUpdateCheck(time.Now()) {
		return
	}
	if self, err := os.Executable(); err == nil {
		_ = adapters.Detach([]string{self, "update", "--check", "yes"})
	}
}

func update(out io.Writer, onlyCheck bool) error {
	release, err := core.LatestRelease()
	if err != nil {
		return err
	}
	if !release.Newer() {
		_, err = fmt.Fprintf(out, "Shard %s is the latest version.\n", core.Version)
		return err
	}
	if onlyCheck {
		_, err = fmt.Fprintf(out, "Shard %s is out. This is %s.\n", release.Version, core.Version)
		return err
	}
	adapter, err := adapters.For(runtime.GOOS)
	if err != nil {
		return err
	}
	folder, err := core.UpdateFolder()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Updating Shard from %s to %s…\n", core.Version, release.Version)
	if err := release.Download(adapter.Download(), folder); err != nil {
		return err
	}
	if err := adapter.Install(folder); err != nil {
		return err
	}
	fmt.Fprintln(out, "Done.")
	return nil
}

func resume(key string) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	sessions := core.WorkSessions(vault)
	at := slices.IndexFunc(sessions, func(s core.WorkSession) bool { return s.Key == key })
	if at < 0 || sessions[at].Session == "" {
		return core.Problem("That work session is no longer active.")
	}
	live, err := core.LiveSessions()
	if err != nil {
		return err
	}
	if _, open := live[sessions[at].Session]; open {
		return core.Problem("That session is already open in a terminal.")
	}
	folder := core.SessionFolder(sessions[at].Session)
	if folder == "" {
		return core.Problem("That session isn't on this machine.")
	}
	return openClaude(folder, "--resume", sessions[at].Session)
}

func start(profile, id string) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	inbox := core.OpenInbox(vault, profile)
	task, err := inbox.Task(id)
	if err != nil {
		return err
	}
	return openClaude(reposFolder(), fmt.Sprintf("Work on this task from my %s (%s): %s\n\n"+
		"Read the vault's agent guidelines first. Tick the task only once it is verified done.",
		inbox.Name(), inbox.Path, task.Text))
}

func openClaude(folder string, args ...string) error {
	adapter, err := adapters.For(runtime.GOOS)
	if err != nil {
		return err
	}
	return adapters.OpenClaude(adapter, folder, args...)
}

// ringAlarms leaves every alarm to its own process, because each waits for an
// answer and the widget can't.
func ringAlarms(out io.Writer, asJSON bool) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	due, err := core.TakeAlarms(vault, time.Now())
	if err != nil {
		return err
	}
	if asJSON {
		return printAlarms(out, vault, due)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	var problems []error
	for _, alarm := range due {
		problems = append(problems, adapters.Detach([]string{self, "ring", "--profile", alarm.Inbox, alarm.ID}))
	}
	return errors.Join(problems...)
}

func printAlarms(out io.Writer, vault string, due []core.Alarm) error {
	type shown struct {
		core.Alarm
		Title string `json:"title"`
		Text  string `json:"text"`
	}
	all := []shown{}
	for _, alarm := range due {
		title, text, err := alarm.Text(vault)
		if err != nil {
			return err
		}
		if text != "" {
			all = append(all, shown{alarm, title, text})
		}
	}
	return printJSON(out, all)
}

func ring(alarm core.Alarm) error {
	vault, err := findVault()
	if err != nil {
		return err
	}
	title, text, err := alarm.Text(vault)
	if err != nil || text == "" {
		return err
	}
	adapter, err := adapters.For(runtime.GOOS)
	if err != nil {
		return err
	}
	answer, err := adapter.Ring(title, text)
	if err != nil {
		return err
	}
	switch answer {
	case core.AnswerDone:
		_, err = core.OpenInbox(vault, alarm.Inbox).SetDone(alarm.ID, true)
	case core.AnswerSnooze:
		err = alarm.Snooze(time.Now())
	}
	return err
}

func reposFolder() string {
	for _, folder := range []string{os.Getenv("SHARD_REPOS"), "~/repos", "~/Repos", "~"} {
		folder = core.ExpandHome(folder)
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return folder
		}
	}
	return "/"
}

// hook must never get in Claude's way: no output, always success. Even a crash
// would count, because Claude takes exit code 2 as an order to stop.
func hook(stdin io.Reader) {
	err := func() (err error) {
		defer func() {
			if crash := recover(); crash != nil {
				err = fmt.Errorf("crashed: %v", crash)
			}
		}()
		return recordHook(stdin)
	}()
	if err != nil && os.Getenv("SHARD_DEBUG") != "" {
		fmt.Fprintln(os.Stderr, "shard:", err)
	}
}

func recordHook(stdin io.Reader) error {
	var event core.HookEvent
	if err := json.NewDecoder(stdin).Decode(&event); err != nil {
		return err
	}
	changed, entry, notice, err := core.Record(event, time.Now())
	if err != nil || !changed && notice == "" {
		return err
	}
	title := ""
	if notice != "" {
		title = entry.Title
		if title == "" && entry.Cwd != "" {
			title = filepath.Base(entry.Cwd)
		}
		vault, err := findVault()
		if err != nil {
			return err
		}
		for _, session := range core.WorkSessions(vault) {
			if session.Session == event.Session() {
				title = session.Title
			}
		}
	}
	adapter, err := adapters.For(runtime.GOOS)
	if err != nil {
		return err
	}
	return adapter.SessionsChanged(title, notice)
}

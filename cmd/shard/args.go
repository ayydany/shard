package main

import (
	"fmt"
	"slices"
	"strings"
)

// command is one of Shard's commands. Options can come before or after its
// arguments, which is how the widget and the menu write them.
type command struct {
	name, help string
	args       []string
	options    []option
	run        func(call) error
}

type option struct {
	name, fallback, help string
	choices              []string
}

// call is a command with what was typed.
type call struct {
	args    []string
	options map[string]string
}

// usageError is a mistake in how a command was typed.
type usageError string

func (e usageError) Error() string { return string(e) }

// wantsHelp is not a failure, but it does end the parsing.
type wantsHelp struct{}

func (wantsHelp) Error() string { return "help" }

func (c command) parse(typed []string) (call, error) {
	found := call{options: map[string]string{}}
	for _, option := range c.options {
		found.options[option.name] = option.fallback
	}
	for len(typed) > 0 {
		arg := typed[0]
		typed = typed[1:]
		if arg == "--" {
			found.args = append(found.args, typed...)
			break
		}
		if arg == "-h" || arg == "--help" {
			return found, wantsHelp{}
		}
		name, value, given := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		at := slices.IndexFunc(c.options, func(o option) bool { return o.name == name })
		if !strings.HasPrefix(arg, "--") || at < 0 {
			// Text may start with a dash, but a lone word like that is a mistake.
			if len(arg) > 1 && arg[0] == '-' && !strings.Contains(arg, " ") {
				return found, usageError("unknown option " + arg + " (put -- before text that starts with a dash)")
			}
			found.args = append(found.args, arg)
			continue
		}
		if !given {
			if len(typed) == 0 {
				return found, usageError("--" + name + " needs a value")
			}
			value, typed = typed[0], typed[1:]
		}
		if choices := c.options[at].choices; choices != nil && !slices.Contains(choices, value) {
			return found, usageError(fmt.Sprintf("--%s must be one of: %s", name, strings.Join(choices, ", ")))
		}
		found.options[name] = value
	}
	if len(found.args) != len(c.args) {
		return found, usageError("expected " + c.usage())
	}
	return found, nil
}

func (c command) usage() string {
	line := "shard " + c.name
	for _, option := range c.options {
		line += " [--" + option.name + " " + strings.ToUpper(option.name) + "]"
	}
	for _, arg := range c.args {
		line += " " + arg
	}
	return line
}

func (c command) fullHelp() string {
	text := "usage: " + c.usage() + "\n\n" + c.help + "\n"
	for _, option := range c.options {
		text += fmt.Sprintf("\n  --%-9s %s (default: %s)", option.name, option.help, option.fallback)
	}
	return text
}

func overallHelp(commands []command) string {
	text := "usage: shard command ...\n\n" +
		"Inbox tasks, journal, reminders and Claude work sessions from the Obsidian vault.\n\ncommands:\n"
	for _, command := range commands {
		text += fmt.Sprintf("  %-9s %s\n", command.name, command.help)
	}
	return text + "\nshard <command> --help says more about one."
}

# Obsidian Buddy

Reach parts of an Obsidian vault without opening Obsidian.

- **Linux (Plasma 6):** a gem in the panel, and an app window with the same tabs.
  It opens on Today: what is due, what needs attention, and whether you wrote in
  the journal. A personal machine also has tabs for tasks, reminders and the
  journal. A work machine has tasks and agent sessions.
- **macOS:** a SwiftBar menu for Claude Code work sessions. It shows which ones
  need an answer, what comes next in each, and resumes them in a terminal. It
  also has the Work Inbox.

## Install

```bash
./install.sh
```

Run it again after pulling changes. The checkout has to stay where it is, because
`~/.local/bin/obsidian-buddy` links to it.

On Linux, add **Obsidian Buddy** to a panel and set its shortcut in the widget's
settings. The cursor starts in the field of the open tab. **Obsidian Buddy** is in
the application menu too.

Each machine follows its own Launchpad profile. The button beside the tabs, or
`obsidian-buddy profile`, can fix it to personal, work or both.

On macOS, first run `brew install swiftbar`, open it and choose a plugin folder.
The script then adds the menu, and adds hooks to `~/.claude/settings.json` (the
old file is kept as `settings.json.before-obsidian-buddy`). Python comes from Apple's
command line tools: `xcode-select --install`.

## In the panel

The gem is dimmed when nothing is due, yellow when there is a warning and red when
something is urgent. Next to it, today's tasks and urgent reminders take turns.
Without any, only the gem shows. Point at it to see everything.

The settings change the icon, when text shows, its width, and how it scrolls.

Double-click a task to edit it, or right-click it for more. Editing, moving,
deleting and clearing can be undone for a few seconds, as long as nothing else has
changed the inbox since.

Reminders come from the vault's own `AttentionModel`, so Obsidian has to be open to
update them. Tasks and the journal work without it.

## Live status

The hooks record only the state, folder, title and process ID of each open
session in `~/.local/state/obsidian-buddy`. The menu shows a count when a session is
blocked, and a notification appears when Claude has been waiting for you.

If the menu never shows live sessions, hooks may be switched off by a managed
Claude Code policy.

To stop: `obsidian-buddy hooks remove`, then delete the SwiftBar plugin.

## Settings

Environment variables, only needed when the defaults are wrong:

- `OBSIDIAN_BUDDY_VAULT`: the vault folder. Default: the first vault Obsidian knows
  that has a `00 Inbox` folder.
- `OBSIDIAN_BUDDY_REPOS`: where Claude opens for a `#claude` inbox task. Default:
  `~/repos`.

Run `obsidian-buddy --help` for the commands. Agents can use them too:

```bash
obsidian-buddy add --profile work --date tomorrow "Check the rollout"
```

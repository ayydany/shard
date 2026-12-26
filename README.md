# Obsidian Buddy

Reach parts of an Obsidian vault without opening Obsidian.

- **Linux (Plasma 6):** a panel widget for the Personal and Work inbox. Add tasks,
  tick them and their subtasks, move them to another day, clear completed ones.
- **macOS:** a SwiftBar menu for Claude Code work sessions. It shows which ones
  need an answer, what comes next in each, and resumes them in a terminal. It
  also has the Work Inbox.

## Install

```bash
./install.sh
```

Run it again after pulling changes. The checkout has to stay where it is, because
`~/.local/bin/obsidian-buddy` links to it.

On Linux, add **Obsidian Buddy** to a panel. Set its shortcut in the widget's settings;
the cursor starts in the add field. The same settings choose the icon, when the
next task shows in the panel (by default only when it is for today), its maximum
width, and how long tasks scroll and fade.

On macOS, first run `brew install swiftbar`, open it and choose a plugin folder.
The script then adds the menu, and adds hooks to `~/.claude/settings.json` (the
old file is kept as `settings.json.before-obsidian-buddy`). Python comes from Apple's
command line tools: `xcode-select --install`.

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

<p align="center">
  <img src="adapters/kde/plasmoid/contents/icons/shard.svg" alt="" width="88" height="88">
</p>

<h1 align="center">Shard</h1>

<p align="center">
  <strong>A small piece of your Obsidian vault, on the desktop.</strong><br>
  Tasks, reminders and the journal in the KDE panel or the Windows tray. Claude Code work sessions in the Mac menu bar.
</p>

<p align="center">
  <img alt="Shard's Today page: a reminder, an overdue task, today's tasks and a prompt to write in the journal, with a sidebar on the left." src="docs/today.webp" width="640">
</p>

## Features

- **Today:** what is due, what needs attention and whether you wrote in the journal.
- **Tasks:** add, edit, tick, move, delete and clear, with undo. Click a `#tag` to see only its tasks, and **Clear done** then clears only those.
- **Alarms, on KDE and Windows:** put a time in a task, like `Call the bank 15:30`, and it rings on that day until you press Done or Snooze.
- **Journal and reminders:** write to the daily note, and see the vault's own reminders.
- **Panel icon:** dimmed when all is quiet, yellow for a warning, red when urgent. Today's tasks scroll beside it. On Windows it is a tray icon with a coloured dot.
- **Work sessions:** what comes next in each, which ones wait for an answer, and a way to resume them.

Each machine follows its Launchpad profile in Obsidian, personal or work. The button at the bottom of the sidebar overrides it.

## Install

Each [release](https://github.com/ayydany/shard/releases/latest) has one download per system, with everything in it. Shard looks for a newer one a few times a day and then offers an **Update** button, which installs it. You can also run `shard update`. Nothing installs without you.

### Linux

For Plasma 6. On an ARM computer, use `arm64` instead of `amd64`.

```sh
curl -L https://github.com/ayydany/shard/releases/latest/download/shard-linux-amd64.tar.gz | tar -xz
shard/install.sh
```

Add **Shard** to a panel or open it from the application menu.

### macOS

Needs [SwiftBar](https://github.com/swiftbar/SwiftBar) with a plugin folder. On an Intel Mac, use `amd64` instead of `arm64`.

```sh
curl -L https://github.com/ayydany/shard/releases/latest/download/shard-macos-arm64.tar.gz | tar -xz
shard/install.sh
```

This also adds hooks to `~/.claude/settings.json` for live status, and keeps a backup.

On both systems, you can delete the `shard` folder afterwards.

### Windows

For Windows 11. Download `shard-windows-amd64.zip` from the [latest release](https://github.com/ayydany/shard/releases/latest), extract it and run this in that folder:

```powershell
powershell -ExecutionPolicy Bypass -File install.ps1
```

Shard then lives in the tray and starts when you sign in. Windows may put the icon behind the `^` arrow, and you can drag it out. The programs are not signed, so Windows may warn about them.

## Command line

```sh
shard add --date tomorrow "Water the plants"
shard journal "Finished the book"
shard profile work
shard update
shard --help
```

## Good to know

- An update on Linux restarts Plasma, so the panel is gone for a few seconds. Your windows stay open.
- To look for updates, Shard asks GitHub for the latest release. That request has nothing about you or your vault in it.
- Tasks and the journal work with Obsidian closed. Reminders need it open to update.
- Alarms need the widget, the window or the Windows tray app to be running. One that passes while the computer is asleep or off rings later that day.
- Undo covers the latest change to an inbox, and refuses if the tasks have changed since.
- Shard finds the vault by its `00 Inbox` folder. Set `SHARD_VAULT` to use another one, and `SHARD_REPOS` for where Claude opens inbox tasks.
- To remove the Claude Code hooks, run `shard hooks remove`.

## Development

The helper is written in Go, with only the standard library. `core/` holds the logic and is the same on every system. `adapters/` has a folder for each desktop, `kde`, `macos` and `windows`, with its views and installer. `cmd/shard/` is the command that joins them. See [`AGENTS.md`](AGENTS.md) for the rules and how to run the tests.

**CI** runs the tests on every push, on Linux, macOS and Windows, and with Plasma's own libraries. To publish a version, run **Release** from the Actions tab on `main` and pick patch, minor or major. It repeats the checks, tags `vX.Y.Z`, lists the merged pull requests and attaches the downloads. `scripts/package.sh` builds the ones for Linux and macOS, and `adapters/windows/package.sh` the one for Windows, which also needs the .NET 10 SDK.

To run Shard from a checkout on Linux or macOS, install Go and run `./install.sh`. `~/.local/bin/shard` then links to the checkout, so keep it where it is. It does not look for updates.

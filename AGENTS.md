# AGENTS.md

Desktop access to an Obsidian vault: a Plasma widget for tasks, reminders and the
journal on Linux, and a SwiftBar menu for Claude work sessions on the work Mac. See `README.md` for use.

## Layout

- `cmd/shard/`: the command. It joins the core to the current adapter. All logic
  is in Go, with the standard library only, and the views only call this.
- `core/`: what is the same on every system. `sessions.go` has the handoff notes
  and the live state that the Claude Code hooks write.
- `adapters/`: one folder per desktop, with its views and its `install.sh`.
  `adapters.go` says what an adapter provides and `For` picks one.
  - `kde/plasmoid/`: the widget. `main.qml` is the panel widget, `App.qml` the
    window, and both get their data from `Backend.qml`. The other files, except
    `ConfigPanel.qml`, get everything through `shard`, so tests can load them
    without Plasma.
  - `macos/swiftbar.go`: the menu text.
- `bin/shard` is the built helper that `~/.local/bin/shard` links to. It is not in
  Git, so build it again after a change.

## Rules

- `core` never imports from `adapters` or checks the platform. What differs per
  system goes in `adapters.Adapter`, and `cmd/shard` passes it in.
- The vault's own guidelines apply to anything written there. Only the two inbox
  notes and daily notes are written, always through `editNote`, and never
  `date_modified`. Dismissing a reminder goes through the vault's AttentionModel.
- Address tasks by ID, never by line number. Sync and agents edit the notes too.
- Reminder rules belong in the vault. `obsidian.go` only asks for the result, so
  do not repeat them here. It is the only module that talks to the running app.
- `overview.go` decides the profile, the tabs and what the panel shows. The QML
  draws tabs and rows by `kind` and `type`, and must not know about profiles.
- Views change the vault only through `Actions.qml`.
- Every inbox change goes through `Inbox.change`, which keeps what `undo` needs.
  Undo must refuse rather than overwrite a newer edit.
- `core/alarms.go` decides what rings. Each alarm must ring once, even with the
  widget and the window both asking, so only `TakeAlarms` hands them out.
- Lists in the JSON must be `[]` when empty, never `null`. The widget loops over
  them without checking.
- Task IDs must stay the same between versions, and JSON output must be identical
  when nothing changed.
- In QML, never start a property name with `on`: it is read as a signal handler.
- `shard hook` must print nothing and exit 0. Claude reads the output of
  some hooks as context.
- Keep employer names, links and note contents out of this repository, including
  tests and screenshots.
- No coloured edge or stripe borders in the UI. Use flat tints of the theme's own
  colours, so it follows the colour scheme.
- Check looks with an off-screen render, not by opening windows or taking
  screenshots of the user's screen.

## Testing

Never test writes against the real vault: set `SHARD_VAULT` to a copy with a
`00 Inbox` folder, and `XDG_STATE_HOME` to an empty folder.

```bash
go vet ./... && go test ./...
scripts/smoke-test.sh
QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests
plasmawindowed com.ayydany.shard   # after ./install.sh, to look at it
```

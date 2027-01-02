# AGENTS.md

Desktop access to an Obsidian vault: a Plasma widget for tasks, reminders and the
journal on Linux, and a SwiftBar menu for Claude work sessions on the work Mac. See `README.md` for use.

## Layout

- `bin/shard` and `shard/`: the helper. All logic is here and the views only call
  it. Standard library only, and it must run on Python 3.9, which is what macOS
  ships.
- `shard/core/`: what is the same on every system. `sessions.py` has the handoff
  notes and the live state that the Claude Code hooks write.
- `shard/adapters/`: one folder per desktop, with its views and its `install.sh`.
  `base.py` says what an adapter provides and `current()` picks one.
  - `kde/plasmoid/`: the widget. `main.qml` is the panel widget, `App.qml` the
    window, and both get their data from `Backend.qml`. The other files, except
    `ConfigPanel.qml`, get everything through `shard`, so tests can load them
    without Plasma.
  - `macos/swiftbar.py`: the menu text.
- `shard/cli.py`: the commands. It joins the core to the current adapter.

## Rules

- `core` never imports from `adapters` or checks the platform. What differs per
  system goes in `base.Adapter`, and `cli.py` passes it in.
- The vault's own guidelines apply to anything written there. Only the two inbox
  notes and daily notes are written, always through `vault.edit`, and never
  `date_modified`. Dismissing a reminder goes through the vault's AttentionModel.
- Address tasks by ID, never by line number. Sync and agents edit the notes too.
- Reminder rules belong in the vault. `obsidian.py` only asks for the result, so
  do not repeat them here. It is the only module that talks to the running app.
- `overview.py` decides the profile, the tabs and what the panel shows. The QML
  draws tabs and rows by `kind` and `type`, and must not know about profiles.
- Views change the vault only through `Actions.qml`.
- Every inbox change goes through `Inbox._change`, which keeps what `undo` needs.
  Undo must refuse rather than overwrite a newer edit.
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
python3 tests/test_shard.py
uv run --no-project --python 3.9 python tests/test_shard.py
QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests
plasmawindowed com.ayydany.shard   # after ./install.sh, to look at it
```

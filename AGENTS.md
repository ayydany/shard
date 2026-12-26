# AGENTS.md

Desktop access to an Obsidian vault: a Plasma widget for the inbox on Linux, and a
SwiftBar menu for Claude work sessions on the work Mac. See `README.md` for use.

## Layout

- `bin/vault-desk` and `vaultdesk/`: the helper. It holds all the logic; both
  front ends only call it. Standard library only, and it must run on Python 3.9,
  which is what macOS ships.
- `plasmoid/`: the widget. `main.qml` talks to Plasma and the helper.
  `PanelButton.qml`, `InboxView.qml` and `TaskRow.qml` get everything through `desk`, so tests can
  load them without Plasma.
- `vaultdesk/swiftbar.py`: the menu text. `vaultdesk/sessions.py`: handoff notes
  and the live state that the Claude Code hooks write.

## Rules

- The vault's own guidelines apply to anything written there. Only the two inbox
  notes are ever written, always through `vault.edit`, and never `date_modified`.
- Address tasks by ID, never by line number. Sync and agents edit the notes too.
- `vault-desk hook` must print nothing and exit 0. Claude reads the output of
  some hooks as context.
- Keep employer names, links and note contents out of this repository, including
  tests and screenshots.
- No coloured edge or stripe borders in the UI.

## Testing

Never test writes against the real vault: set `VAULT_DESK_VAULT` to a copy with a
`00 Inbox` folder, and `XDG_STATE_HOME` to an empty folder.

```bash
python3 tests/test_vault_desk.py
uv run --no-project --python 3.9 python tests/test_vault_desk.py
QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests
plasmawindowed com.ayydany.vaultdesk   # after ./install.sh, to look at it
```

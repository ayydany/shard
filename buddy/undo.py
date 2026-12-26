"""Take back the last change to an inbox.

The vault has no version history to fall back on, so every change keeps the note
as it was. Only the latest one can be undone, and only while the tasks are still
as that change left them.
"""
from __future__ import annotations

import json
import secrets
from pathlib import Path

from . import BuddyError
from .vault import edit, read_text, state_dir, write_text


def _file() -> Path:
    return state_dir() / "undo.json"


def _split(text: str) -> tuple[str, str]:
    """Frontmatter and the rest. The Linter updates date_modified after an edit,
    and that must not get in the way."""
    if text.startswith("---"):
        end = text.find("\n---", 3)
        if end >= 0:
            return text[:end + 4], text[end + 4:]
    return "", text


def _tasks(text: str) -> list[str]:
    return [line.rstrip() for line in _split(text)[1].splitlines() if line.strip()]


def remember(path: Path, before: str, after: str) -> str:
    """Returns the token that undoes this change."""
    token = secrets.token_hex(4)
    write_text(_file(), json.dumps({"token": token, "path": str(path), "before": before, "after": after}))
    return token


def undo(token: str) -> None:
    try:
        saved = json.loads(read_text(_file()))
    except (OSError, ValueError):
        saved = {}
    if not saved or saved["token"] != token:
        raise BuddyError("Something else has changed since, so that can't be undone any more.")

    def change(text):
        if _tasks(text) != _tasks(saved["after"]):
            raise BuddyError("The inbox has changed since, so that can't be undone any more.")
        return _split(text)[0] + _split(saved["before"])[1], None

    edit(Path(saved["path"]), change)
    _file().unlink(missing_ok=True)

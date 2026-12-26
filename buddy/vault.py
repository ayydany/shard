"""Finding the vault, linking into it, and writing to it safely."""
from __future__ import annotations

import contextlib
import fcntl
import json
import os
import sys
import tempfile
from pathlib import Path
from urllib.parse import quote

from . import BuddyError

INBOX_DIR = "00 Inbox"


def state_dir() -> Path:
    base = os.environ.get("XDG_STATE_HOME") or Path.home() / ".local/state"
    path = Path(base) / "obsidian-buddy"
    path.mkdir(parents=True, exist_ok=True, mode=0o700)
    return path


def find_vault() -> Path:
    override = os.environ.get("OBSIDIAN_BUDDY_VAULT")
    if override:
        return Path(override).expanduser()
    if sys.platform == "darwin":
        config = Path.home() / "Library/Application Support/obsidian/obsidian.json"
    else:
        config = Path.home() / ".config/obsidian/obsidian.json"
    try:
        vaults = json.loads(config.read_text(encoding="utf-8")).get("vaults", {})
    except (OSError, ValueError):
        vaults = {}
    for entry in vaults.values():
        path = Path(entry.get("path", ""))
        if (path / INBOX_DIR).is_dir():
            return path
    raise BuddyError("No Obsidian vault with a '00 Inbox' folder was found. Set OBSIDIAN_BUDDY_VAULT.")


def note_url(vault: Path, target: str) -> str:
    target = target[:-3] if target.endswith(".md") else target
    return f"obsidian://open?vault={quote(vault.name, safe='')}&file={quote(target, safe='')}"


@contextlib.contextmanager
def lock(name: str):
    with open(state_dir() / f"{name}.lock", "w") as handle:
        fcntl.flock(handle, fcntl.LOCK_EX)
        yield


def read_text(path: Path) -> str:
    # newline="" keeps the file's own line endings.
    with open(path, encoding="utf-8", newline="") as handle:
        return handle.read()


def write_text(path: Path, text: str) -> None:
    """Replace a file in one step, so a reader never sees half of it."""
    path = Path(os.path.realpath(path))
    fd, temp = tempfile.mkstemp(prefix=".obsidian-buddy-", dir=path.parent)
    try:
        with os.fdopen(fd, "w", encoding="utf-8", newline="") as handle:
            handle.write(text)
        if path.exists():
            os.chmod(temp, path.stat().st_mode & 0o777)
        os.replace(temp, path)
    except BaseException:
        with contextlib.suppress(OSError):
            os.unlink(temp)
        raise


def edit(path: Path, change):
    """Apply change(text) -> (new_text, result). Obsidian, Sync and agents write
    these files too, so start again if the file moved on in the meantime."""
    with lock("vault"):
        for _ in range(5):
            before = read_text(path)
            after, result = change(before)
            if after == before:
                return result
            if read_text(path) == before:
                write_text(path, after)
                return result
    raise BuddyError(f"{path.name} keeps changing. Try again in a moment.")

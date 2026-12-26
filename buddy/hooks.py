"""Add or remove the live-status hooks in Claude Code's settings.json."""
from __future__ import annotations

import json
import re
import shutil
import subprocess

from . import BuddyError
from .sessions import claude_dir
from .vault import read_text, write_text

COMMAND = "~/.local/bin/obsidian-buddy hook"
EVENTS = ["SessionStart", "UserPromptSubmit", "PermissionRequest", "PostToolUse",
          "Notification", "Stop", "StopFailure", "SessionEnd"]
INTERRUPT_SINCE = (2, 1, 335)


def _events() -> list[str]:
    """Interrupt only exists in newer versions; without it, a turn stopped with
    Esc shows as running until Claude's idle notification."""
    try:
        out = subprocess.run(["claude", "--version"], capture_output=True, text=True, timeout=20).stdout
        version = tuple(map(int, re.match(r"(\d+)\.(\d+)\.(\d+)", out).groups()))
    except (OSError, AttributeError, subprocess.TimeoutExpired):
        return EVENTS
    return EVENTS + ["Interrupt"] if version >= INTERRUPT_SINCE else EVENTS


def _without_ours(hooks: dict) -> dict:
    cleaned = {}
    for event, groups in hooks.items():
        kept = []
        for group in groups:
            others = [hook for hook in group.get("hooks", []) if hook.get("command") != COMMAND]
            if others:
                kept.append({**group, "hooks": others})
        if kept:
            cleaned[event] = kept
    return cleaned


def update(install: bool) -> str:
    path = claude_dir() / "settings.json"
    before = read_text(path) if path.exists() else ""
    try:
        settings = json.loads(before) if before.strip() else {}
    except ValueError:
        raise BuddyError(f"{path} is not valid JSON, so it was left alone.") from None
    hooks = _without_ours(settings.get("hooks", {}))
    if install:
        for event in _events():
            hook = {"type": "command", "command": COMMAND, "timeout": 10}
            if event == "PostToolUse":
                hook["async"] = True
            hooks.setdefault(event, []).append({"hooks": [hook]})
    if hooks == settings.get("hooks", {}):
        return f"No hook changes needed in {path}."
    if hooks:
        settings["hooks"] = hooks
    else:
        settings.pop("hooks", None)
    if before:
        shutil.copy2(path, path.with_name("settings.json.before-obsidian-buddy"))
    path.parent.mkdir(parents=True, exist_ok=True)
    write_text(path, json.dumps(settings, indent=2, ensure_ascii=False) + "\n")
    return f"{'Added' if install else 'Removed'} the obsidian-buddy hooks in {path}."

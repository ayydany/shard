"""macOS, with a SwiftBar menu. Its text is made in `swiftbar.py`."""
from __future__ import annotations

import shlex
import subprocess
from pathlib import Path

from ..base import Adapter, kitty_arguments
from .swiftbar import urls

KITTY_APPS = [Path("/Applications/kitty.app"), Path.home() / "Applications/kitty.app"]


class MacOS(Adapter):
    def obsidian_config(self) -> Path:
        return Path.home() / "Library/Application Support/obsidian/obsidian.json"

    def terminal_command(self, folder: str, claude_args: list[str]) -> list[str]:
        if any(app.exists() for app in KITTY_APPS):
            return ["open", "-na", "kitty", "--args", *kitty_arguments(folder, claude_args)]
        line = f"cd {shlex.quote(folder)} && {shlex.join(['claude', *claude_args])}"
        return ["osascript", "-e", "on run argv", "-e", 'tell application "Terminal"', "-e", "activate",
                "-e", "do script (item 1 of argv)", "-e", "end tell", "-e", "end run", line]

    def ask(self, prompt: str) -> str | None:
        result = subprocess.run(
            ["osascript", "-e", "on run argv", "-e", "activate",
             "-e", 'text returned of (display dialog (item 1 of argv) default answer "" with title "Shard" '
                   'buttons {"Cancel", "Add"} default button "Add")', "-e", "end run", prompt],
            capture_output=True, text=True)
        return result.stdout.strip() or None if result.returncode == 0 else None

    def sessions_changed(self, title: str | None, notice: str | None) -> None:
        for url in urls(title, notice):
            subprocess.run(["open", "-g", url], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=5)

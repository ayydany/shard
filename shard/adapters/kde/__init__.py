"""KDE Plasma on Linux. The widget itself is in `plasmoid/`."""
from __future__ import annotations

from pathlib import Path

from ..base import Adapter, kitty_arguments


class Kde(Adapter):
    def obsidian_config(self) -> Path:
        return Path.home() / ".config/obsidian/obsidian.json"

    def terminal_command(self, folder: str, claude_args: list[str]) -> list[str]:
        return ["kitty", *kitty_arguments(folder, claude_args)]

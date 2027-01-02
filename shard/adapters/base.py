"""What the command needs from the desktop it runs on."""
from __future__ import annotations

import os
import shlex
import subprocess
from abc import ABC, abstractmethod
from pathlib import Path

from ..core import ShardError


class Adapter(ABC):
    @abstractmethod
    def obsidian_config(self) -> Path:
        """Obsidian's own list of vaults."""

    @abstractmethod
    def terminal_command(self, folder: str, claude_args: list[str]) -> list[str]:
        """The command that opens Claude in a new terminal window."""

    def open_claude(self, folder: str, *claude_args: str) -> None:
        try:
            subprocess.Popen(self.terminal_command(folder, list(claude_args)), start_new_session=True,
                             stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        except FileNotFoundError:
            raise ShardError("No supported terminal was found.") from None

    def ask(self, prompt: str) -> str | None:
        """A one-line dialog. None when cancelled."""
        raise ShardError("The add dialog only exists on macOS.")

    def sessions_changed(self, title: str | None, notice: str | None) -> None:
        """A Claude session has a new state, and maybe something to notify about.
        Nothing to do where the view asks for the state itself."""


def kitty_arguments(folder: str, claude_args: list[str]) -> list[str]:
    """A login shell gives Claude the usual PATH, and the window stays open when
    Claude exits."""
    shell = os.environ.get("SHELL") or "/bin/zsh"
    script = f"{shlex.join(['claude', *claude_args])}; exec {shlex.quote(shell)} -l"
    return ["--single-instance", "--directory", folder, shell, "-lic", script]

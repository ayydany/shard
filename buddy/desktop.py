"""Opening terminals and dialogs, and talking to SwiftBar."""
from __future__ import annotations

import os
import shlex
import subprocess
import sys
from pathlib import Path
from urllib.parse import quote, urlencode

from . import BuddyError

PLUGIN = "obsidian-buddy"
KITTY_APPS = [Path("/Applications/kitty.app"), Path.home() / "Applications/kitty.app"]


def terminal_command(folder: str, claude_args: list[str], platform: str = sys.platform, kitty: bool | None = None) -> list[str]:
    """Open Claude in a new terminal. A login shell gives it the usual PATH, and
    the window stays open when Claude exits."""
    shell = os.environ.get("SHELL") or "/bin/zsh"
    script = f"{shlex.join(['claude', *claude_args])}; exec {shlex.quote(shell)} -l"
    in_kitty = ["--single-instance", "--directory", folder, shell, "-lic", script]
    if platform != "darwin":
        return ["kitty", *in_kitty]
    if kitty if kitty is not None else any(app.exists() for app in KITTY_APPS):
        return ["open", "-na", "kitty", "--args", *in_kitty]
    line = f"cd {shlex.quote(folder)} && {shlex.join(['claude', *claude_args])}"
    return ["osascript", "-e", "on run argv", "-e", 'tell application "Terminal"', "-e", "activate",
            "-e", "do script (item 1 of argv)", "-e", "end tell", "-e", "end run", line]


def open_claude(folder: str, *claude_args: str) -> None:
    try:
        subprocess.Popen(terminal_command(folder, list(claude_args)), start_new_session=True,
                         stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    except FileNotFoundError:
        raise BuddyError("No supported terminal was found.") from None


def repos_folder() -> str:
    for folder in (os.environ.get("OBSIDIAN_BUDDY_REPOS"), "~/repos", "~/Repos", "~"):
        if folder and os.path.isdir(os.path.expanduser(folder)):
            return os.path.expanduser(folder)
    return "/"


def ask(prompt: str) -> str | None:
    """A one-line macOS dialog. None when cancelled."""
    if sys.platform != "darwin":
        raise BuddyError("The add dialog only exists on macOS.")
    result = subprocess.run(
        ["osascript", "-e", "on run argv", "-e", "activate",
         "-e", 'text returned of (display dialog (item 1 of argv) default answer "" with title "Obsidian Buddy" '
               'buttons {"Cancel", "Add"} default button "Add")', "-e", "end run", prompt],
        capture_output=True, text=True)
    return result.stdout.strip() or None if result.returncode == 0 else None


def swiftbar_urls(title: str | None = None, body: str | None = None) -> list[str]:
    urls = ["swiftbar://refreshplugin?" + urlencode({"name": PLUGIN})]
    if body:
        query = urlencode({"name": PLUGIN, "title": title or "Claude", "body": body}, quote_via=quote)
        urls.append("swiftbar://notify?" + query)
    return urls


def tell_swiftbar(title: str | None = None, body: str | None = None) -> None:
    if sys.platform != "darwin":
        return
    for url in swiftbar_urls(title, body):
        subprocess.run(["open", "-g", url], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=5)

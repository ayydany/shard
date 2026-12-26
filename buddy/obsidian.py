"""What only the running Obsidian knows: its reminders, Launchpad's daily
briefing, and this device's Launchpad profile.

Their rules live in the vault's own models, so this asks for the results
instead of repeating them. The last answer is kept for when Obsidian is
closed.
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import time
from pathlib import Path

from . import BuddyError
from .markup import render
from .vault import read_text, state_dir, write_text

LEVELS = ["danger", "warning", "info"]
RETRY = 30  # seconds to wait after a failed attempt
LOAD = """
const { AttentionModel } = await cJS();
const dv = app.plugins.plugins.dataview.localApi("10 Operations/Data/Notification Data.md", null, null);
const { notifications } = await AttentionModel.load(dv);
"""
# The briefing is a nicety, so its failure must not cost the reminders.
FACTS = LOAD + """
const profile = localStorage.getItem("vault-profile");
let briefing = null;
try {
    const { DailyBriefing, GamingModel, PersonalLaunchpadModel } = await cJS();
    const now = dv.date("now");
    const prepared = PersonalLaunchpadModel.prepare(dv, { now });
    const gaming = await GamingModel.load(dv, { now, pages: prepared.games });
    const { heading, memory, focus, fact } = await DailyBriefing.load(dv, { now, gaming, prepared });
    briefing = { heading, memory, focus, fact };
} catch (error) { console.warn("Obsidian Buddy: no briefing", error); }
return JSON.stringify({ reminders: notifications, profile, briefing });
"""


def _ask(vault: Path, code: str):
    command = shutil.which("obsidian") or os.path.expanduser("~/.local/bin/obsidian")
    try:
        result = subprocess.run([command, f"vault={vault.name}", "eval", f"code={code}"],
                                capture_output=True, text=True, timeout=15, stdin=subprocess.DEVNULL)
    except (OSError, subprocess.TimeoutExpired):
        raise BuddyError("Obsidian did not answer.") from None
    answer = result.stdout.strip()
    if "unable to find Obsidian" in answer + result.stderr:
        raise BuddyError("Obsidian is closed.")
    try:
        return json.loads(answer[answer.index("=>") + 2:])
    except ValueError:
        raise BuddyError("Obsidian could not work out your reminders.") from None


def _cache() -> Path:
    return state_dir() / "obsidian.json"


def load(vault: Path, max_age: float, now: float | None = None) -> dict:
    """`profile`, `reminders`, today's `briefing` if there is one, and an `error`
    when these are from an earlier time."""
    now = now or time.time()
    try:
        cached = json.loads(read_text(_cache()))
    except (OSError, ValueError):
        cached = {"reminders": [], "profile": None, "time": None, "tried": 0, "error": None}
    wait = RETRY if cached["error"] else max_age
    if not 0 <= now - cached["tried"] < wait:
        cached["tried"] = now
        try:
            cached.update(_ask(vault, FACTS), time=now, error=None)
        except BuddyError as error:
            cached["error"] = str(error)
        write_text(_cache(), json.dumps(cached))
    reminders = [
        {"key": item.get("key"), "level": item["type"] if item.get("type") in LEVELS else "info", **render(item["text"], vault)}
        for item in cached["reminders"]
    ]
    def day(moment):
        return time.localtime(moment)[:3]

    # Yesterday's memory is no use today.
    fresh = cached["time"] and day(cached["time"]) == day(now)
    briefing = (cached.get("briefing") if fresh else None) or {}
    return {
        "briefing": {key: render(text, vault) for key, text in briefing.items() if text},
        "profile": "work" if cached["profile"] == "work" else "personal",  # Launchpad's own rule
        "reminders": sorted(reminders, key=lambda item: LEVELS.index(item["level"])),
        "error": cached["error"],
        # Only told when it matters, so an unchanged answer stays identical.
        "checked": time.strftime("%a %H:%M", time.localtime(cached["time"])) if cached["error"] and cached["time"] else None,
    }


def forget() -> None:
    """Ask Obsidian again next time."""
    _cache().unlink(missing_ok=True)


def dismiss(vault: Path, key: str) -> None:
    code = LOAD + f"""
const item = notifications.find(entry => entry.key === {json.dumps(key)});
if (item) await AttentionModel.dismiss(item);
return JSON.stringify(Boolean(item));
"""
    if not _ask(vault, code):
        raise BuddyError("That reminder is already gone.")
    forget()

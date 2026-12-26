"""Add to the daily note's "What Happened Today" section."""
from __future__ import annotations

import datetime as dt
import json
import re
from pathlib import Path

from . import BuddyError
from .inbox import MONTHS, WEEKDAYS
from .markup import render
from .vault import edit, lock, note_url, read_text, write_text

HEADING = "## What Happened Today"
DAYS_SHOWN = 4
MONTH_NAMES = ["January", "February", "March", "April", "May", "June", "July",
               "August", "September", "October", "November", "December"]
FORMAT_TOKEN = re.compile(r"\[([^\]]*)\]|YYYY|MMMM|MMM|MM|DD|dddd|ddd|HH|mm|ss|[A-Za-z]")
PLACEHOLDER = re.compile(r"\{\{\s*(date|time|title)([+-]\d+)?(d)?(?::([^}]+))?\s*\}\}")


def _format(when: dt.datetime, pattern: str) -> str:
    """The parts of Moment's date format that the vault uses. Anything else is
    refused, because a wrong file name would create a second daily note."""
    values = {
        "YYYY": f"{when.year:04}", "MMMM": MONTH_NAMES[when.month - 1], "MMM": MONTHS[when.month - 1],
        "MM": f"{when.month:02}", "DD": f"{when.day:02}", "dddd": WEEKDAYS[when.weekday()],
        "ddd": WEEKDAYS[when.weekday()][:3], "HH": f"{when.hour:02}", "mm": f"{when.minute:02}",
        "ss": f"{when.second:02}", "T": "T",
    }

    def replace(match):
        if match[1] is not None:
            return match[1]
        if match[0] not in values:
            raise BuddyError(f"The daily note format uses '{match[0]}', which Obsidian Buddy doesn't know.")
        return values[match[0]]

    return FORMAT_TOKEN.sub(replace, pattern)


class Journal:
    def __init__(self, vault: Path):
        self.vault = vault
        try:
            self.settings = json.loads((vault / ".obsidian/daily-notes.json").read_text(encoding="utf-8"))
        except (OSError, ValueError):
            self.settings = {}

    def note(self, date: dt.date) -> str:
        when = dt.datetime.combine(date, dt.time())
        name = _format(when, self.settings.get("format") or "YYYY-MM-DD")
        return f"{self.settings.get('folder') or ''}/{name}.md".lstrip("/")

    def _new_note(self, date: dt.date) -> str:
        template = self.settings.get("template")
        if not template:
            raise BuddyError("There is no daily note yet, and no template to make one from.")
        path = self.vault / (template if template.endswith(".md") else f"{template}.md")
        try:
            text = read_text(path)
        except FileNotFoundError:
            raise BuddyError(f"The daily note template '{template}' was not found.") from None
        if "<%" in text:
            raise BuddyError("The daily note template needs Templater. Create today's note in Obsidian first.")
        now = dt.datetime.combine(date, dt.datetime.now().time())

        def fill(match):
            if match[1] == "title":
                return Path(self.note(date)).stem
            when = now + dt.timedelta(days=int(match[2] or 0))
            return _format(when, match[4] or ("HH:mm" if match[1] == "time" else "YYYY-MM-DD"))

        return PLACEHOLDER.sub(fill, text)

    def add(self, text: str, date: dt.date) -> None:
        paragraphs = [" ".join(part.split()) for part in re.split(r"\n\s*\n", text) if part.strip()]
        if not paragraphs:
            raise BuddyError("Write something to add first.")
        # Either of these at the start of a line would end the section.
        paragraphs = [re.sub(r"^(#{1,6} |---)", r"\\\1", part) for part in paragraphs]
        path = self.vault / self.note(date)
        with lock("vault"):
            if not path.exists():
                note = self._new_note(date)
                path.parent.mkdir(parents=True, exist_ok=True)
                write_text(path, note)

        def change(before):
            newline = "\r\n" if "\r\n" in before else "\n"
            lines = before.split(newline)
            start, end = _section(lines)
            if start is None:
                raise BuddyError(f"{path.name} has no '{HEADING[3:]}' heading.")
            body = lines[start + 1:end]
            while body and not body[-1].strip():
                body.pop()
            for part in paragraphs:
                body += ["", part]
            return newline.join(lines[:start + 1] + body + [""] + lines[end:]), None

        edit(path, change)

    def snapshot(self, today: dt.date) -> list[dict]:
        days = []
        for ago in range(DAYS_SHOWN):
            date = today - dt.timedelta(days=ago)
            note = self.note(date)
            try:
                lines = read_text(self.vault / note).splitlines()
                start, end = _section(lines)
                body = "\n".join(lines[start + 1:end]) if start is not None else ""
                exists = True
            except FileNotFoundError:
                body, exists = "", False
            days.append({
                "date": date.isoformat(),
                "label": ["Today", "Yesterday"][ago] if ago < 2 else f"{WEEKDAYS[date.weekday()][:3]} {date.day} {MONTHS[date.month - 1]}",
                "url": note_url(self.vault, note) if exists else None,
                "paragraphs": [render(part, self.vault)["html"] for part in re.split(r"\n\s*\n", body) if part.strip()],
            })
        return days


def _section(lines: list[str]) -> tuple[int | None, int]:
    """The same section that the vault's AttentionModel checks for an entry."""
    start = next((i for i, line in enumerate(lines) if line.strip().lower() == HEADING.lower()), None)
    if start is None:
        return None, len(lines)
    for i in range(start + 1, len(lines)):
        if re.match(r"##\s", lines[i]) or re.match(r"---\s*$", lines[i]):
            return start, i
    return start, len(lines)

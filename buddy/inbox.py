"""Read and change the inbox notes.

Tasks sit under `## YYYY-MM-DD Weekday` headings. Each task gets an ID made from
its heading and text, not its line number, so an ID still points at the right
task after someone else has edited the note.
"""
from __future__ import annotations

import datetime as dt
import hashlib
import re
from dataclasses import dataclass, field
from pathlib import Path

from . import BuddyError
from .markup import render
from .vault import INBOX_DIR, edit, note_url, read_text

PROFILES = {
    "personal": f"{INBOX_DIR}/Personal Inbox.md",
    "work": f"{INBOX_DIR}/Work Inbox.md",
}
WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"]
TASK = re.compile(r"^([ \t]*)[-*+] \[(.)\] ?(.*)$")
HEADING = re.compile(r"^#{1,2} ")
DATE_HEADING = re.compile(r"^## (\d{4}-\d{2}-\d{2})\b")


@dataclass
class Task:
    id: str
    text: str
    done: bool
    line: int
    end: int  # first line after the task and everything indented under it
    indent: int
    children: list = field(default_factory=list)


@dataclass
class Section:
    heading: str
    date: dt.date | None
    line: int  # -1 for text before the first heading
    end: int
    tasks: list = field(default_factory=list)


def _split(text: str) -> tuple[list[str], str]:
    newline = "\r\n" if "\r\n" in text else "\n"
    return text.split(newline), newline


def _date(line: str) -> dt.date | None:
    match = DATE_HEADING.match(line)
    if not match:
        return None
    try:
        return dt.date.fromisoformat(match[1])
    except ValueError:
        return None


def parse(lines: list[str]) -> list[Section]:
    starts = [i for i, line in enumerate(lines) if HEADING.match(line)]
    bounds = list(zip([-1] + starts, starts + [len(lines)]))
    sections = []
    seen: dict[str, int] = {}
    for start, end in bounds:
        heading = lines[start] if start >= 0 else ""
        section = Section(heading, _date(heading), start, end)
        stack: list[tuple[Task, str]] = []
        for i in range(start + 1, end):
            match = TASK.match(lines[i])
            if not match:
                continue
            indent = len(match[1].expandtabs(4))
            while stack and stack[-1][0].indent >= indent:
                stack.pop()
            text = match[3].strip()
            path = (stack[-1][1] if stack else heading) + "\x1f" + text
            count = seen[path] = seen.get(path, 0) + 1
            digest = hashlib.sha1(f"{path}\x1f{count}".encode()).hexdigest()[:12]
            stop = i + 1
            while stop < end and lines[stop].strip():
                if len(re.match(r"[ \t]*", lines[stop])[0].expandtabs(4)) <= indent:
                    break
                stop += 1
            task = Task(digest, text, match[2] in "xX", i, stop, indent)
            (stack[-1][0].children if stack else section.tasks).append(task)
            stack.append((task, path))
        sections.append(section)
    return sections


def _find(sections: list[Section], task_id: str) -> tuple[Section, Task]:
    def walk(tasks):
        for task in tasks:
            yield task
            yield from walk(task.children)

    for section in sections:
        for task in walk(section.tasks):
            if task.id == task_id:
                return section, task
    raise BuddyError("That task has changed or is no longer in the inbox.")


def _insert(lines: list[str], date: dt.date, block: list[str]) -> list[str]:
    """Put a block at the end of a date's section, adding the section in date
    order when it is missing."""
    sections = parse(lines)
    for section in sections:
        if section.date == date:
            at = section.end
            while not lines[at - 1].strip():
                at -= 1
            gap = [""] if at == section.line + 1 else []
            return lines[:at] + gap + block + lines[at:]
    heading = f"## {date.isoformat()} {WEEKDAYS[date.weekday()]}"
    later = next((s.line for s in sections if s.date and s.date > date), None)
    if later is not None:
        return lines[:later] + [heading, "", *block, ""] + lines[later:]
    body = list(lines)
    while body and not body[-1].strip():
        body.pop()
    return body + ([""] if body else []) + [heading, "", *block, ""]


def _drop_empty_sections(lines: list[str], only: dt.date | None = None) -> list[str]:
    for section in reversed(parse(lines)):
        if not section.heading.startswith("## ") or (only and section.date != only):
            continue
        if not any(line.strip() for line in lines[section.line + 1:section.end]):
            lines = lines[:section.line] + lines[section.end:]
    return lines


def parse_date(value: str, today: dt.date) -> dt.date:
    value = value.strip().lower()
    if value == "today":
        return today
    if value == "tomorrow":
        return today + dt.timedelta(days=1)
    names = [name.lower() for name in WEEKDAYS]
    if value in names:
        ahead = (names.index(value) - today.weekday()) % 7 or 7
        return today + dt.timedelta(days=ahead)
    try:
        return dt.date.fromisoformat(value)
    except ValueError:
        raise BuddyError("Use today, tomorrow, a weekday or a date like 2026-12-31.") from None


class Inbox:
    def __init__(self, vault: Path, profile: str):
        self.vault = vault
        self.profile = profile
        self.path = vault / PROFILES[profile]

    def _change(self, change):
        def on_text(text):
            lines, newline = _split(text)
            lines, result = change(lines)
            return newline.join(lines), result

        try:
            return edit(self.path, on_text)
        except FileNotFoundError:
            raise BuddyError(f"{self.path.name} was not found in the vault.") from None

    def add(self, text: str, date: dt.date) -> None:
        text = " ".join(text.split())
        if not text:
            raise BuddyError("Write something to add first.")
        self._change(lambda lines: (_insert(lines, date, [f"- [ ] {text}"]), None))

    def set_done(self, task_id: str, done: bool) -> None:
        def change(lines):
            _, task = _find(parse(lines), task_id)
            if task.done != done:
                mark = "x" if done else " "
                lines[task.line] = re.sub(r"\[.\]", f"[{mark}]", lines[task.line], count=1)
            return lines, None

        self._change(change)

    def move(self, task_id: str, date: dt.date) -> None:
        def change(lines):
            section, task = _find(parse(lines), task_id)
            if task not in section.tasks:
                raise BuddyError("Only a whole task can move, not a subtask.")
            if section.date == date:
                return lines, None
            block = lines[task.line:task.end]
            rest = lines[:task.line] + lines[task.end:]
            if section.date:
                rest = _drop_empty_sections(rest, section.date)
            return _insert(rest, date, block), None

        self._change(change)

    def clear(self) -> int:
        """Same rule as the vault's own clear_completed_tasks.js: a ticked task
        goes together with everything under it."""
        def change(lines):
            finished = [t for s in parse(lines) for t in s.tasks if t.done and not t.indent]
            for task in reversed(finished):
                lines = lines[:task.line] + lines[task.end:]
            return (_drop_empty_sections(lines) if finished else lines), len(finished)

        return self._change(change)

    def task(self, task_id: str) -> Task:
        return _find(parse(_split(read_text(self.path))[0]), task_id)[1]

    def snapshot(self, today: dt.date) -> dict:
        try:
            sections = parse(_split(read_text(self.path))[0])
        except FileNotFoundError:
            raise BuddyError(f"{self.path.name} was not found in the vault.") from None

        def export(task: Task) -> dict:
            return {
                "id": task.id,
                "done": task.done,
                **render(task.text, self.vault),
                "children": [export(child) for child in task.children],
            }

        groups: dict[str, dict] = {}
        dated = sorted((s for s in sections if s.tasks and s.date), key=lambda s: s.date)
        undated = [s for s in sections if s.tasks and not s.date]
        for section in dated + undated:
            label = _label(section.date, today)
            group = groups.setdefault(label, {"label": label, "tasks": []})
            group["tasks"] += [
                {**export(task), "date": section.date.isoformat() if section.date else None}
                for task in section.tasks
            ]
        waiting = [(s, t) for s in dated + undated for t in s.tasks if not t.done]
        due = [(s, t) for s, t in waiting if not s.date or s.date <= today]
        upcoming = None
        if waiting:
            # Today first, so an old task never hides that something is due today.
            for_today = [(s, t) for s, t in due if s.date == today]
            section, task = (for_today or due or waiting)[0]
            upcoming = {
                "plain": render(task.text, self.vault)["plain"],
                "label": _label(section.date, today) if section.date else None,
            }
        return {
            "profile": self.profile,
            "url": note_url(self.vault, PROFILES[self.profile]),
            "due": len(due),
            "next": upcoming,
            "completed": sum(task.done for s in sections for task in s.tasks),
            "groups": list(groups.values()),
        }


def _label(date: dt.date | None, today: dt.date) -> str:
    if date is None:
        return "No date"
    days = (date - today).days
    if days < 0:
        return "Earlier"
    if days < 2:
        return ["Today", "Tomorrow"][days]
    return f"{WEEKDAYS[date.weekday()][:3]} {date.day} {MONTHS[date.month - 1]}"

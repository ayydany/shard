"""What the buddy shows on this machine: its tabs, and its place in the panel.

The profile is decided here and nowhere else. A tab is either the journal or a
list of rows, and each row says what `type` it is: heading, task, reminder,
session, link, note, clear (nothing left to do) or story. The views only draw them.
"""
from __future__ import annotations

import datetime as dt
import json
import os
from pathlib import Path

from . import BuddyError, days, obsidian
from .inbox import Inbox
from .journal import Journal
from .sessions import work_sessions
from .vault import read_text, write_text

# The same split as Launchpad's two profiles: which inboxes, and which other tabs.
PROFILES = {
    "personal": (["personal"], ["reminders", "journal"]),
    "work": (["work"], ["sessions"]),
    "both": (["personal", "work"], ["reminders", "journal"]),
}
# The parts of Launchpad's briefing that fill an empty day.
STORIES = [("memory", "view-history"), ("focus", "starred-symbolic"), ("fact", "help-about-symbolic")]
FOLLOW = "launchpad"
CHOICES = [FOLLOW, *PROFILES]


def _settings() -> Path:
    return Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config") / "obsidian-buddy.json"


def profile_choice() -> str:
    try:
        choice = json.loads(read_text(_settings())).get("profile")
    except (OSError, ValueError, AttributeError):
        choice = None
    return choice if choice in CHOICES else FOLLOW


def choose_profile(choice: str) -> None:
    if choice not in CHOICES:
        raise BuddyError(f"Choose one of: {', '.join(CHOICES)}.")
    _settings().parent.mkdir(parents=True, exist_ok=True)
    write_text(_settings(), json.dumps({"profile": choice}) + "\n")


def overview(vault: Path, today: dt.date, max_age: float, hour: int | None = None) -> dict:
    facts = obsidian.load(vault, max_age)
    choice = profile_choice()
    names, pages = PROFILES[facts["profile"] if choice == FOLLOW else choice]
    inboxes = [
        {"name": name, "label": name.title(), **Inbox(vault, name).snapshot(today)} for name in names
    ]
    reminders = facts["reminders"] if "reminders" in pages else []
    journal = Journal(vault).snapshot(today) if "journal" in pages else None
    sessions = work_sessions(vault) if "sessions" in pages else None

    tabs = [_today_tab(inboxes, facts, reminders, journal, sessions, today)]
    tabs[0]["title"] = _greeting(dt.datetime.now().hour if hour is None else hour)
    for inbox in inboxes:
        # No count: the Today tab beside it already has one.
        tabs.append({
            "name": inbox["name"], "kind": "list", "label": inbox["label"] if len(inboxes) > 1 else "Tasks",
            "count": 0, "completed": inbox["completed"], "url": inbox["url"], "inboxes": _choices([inbox]),
            "rows": [row for group in inbox["groups"] for row in _group(group["label"], [_task(task, inbox) for task in group["tasks"]])],
            "empty": "Nothing in this inbox",
            "title": f"{inbox['label']} tasks",
            "subtitle": _amount(sum(not task["done"] for group in inbox["groups"] for task in group["tasks"]), "open task"),
        })
    if "reminders" in pages:
        stale = [{"type": "note", "text": _stale(facts)}] if facts["error"] else []
        tabs.append({"name": "reminders", "kind": "list", "label": "Reminders", "count": len(reminders),
                     "rows": stale + [_reminder(item, facts) for item in reminders], "empty": "Nothing needs your attention",
                     "title": "Reminders", "subtitle": "From your vault"})
    if journal is not None:
        tabs.append({"name": "journal", "kind": "journal", "label": "Journal", "count": 0, "days": journal,
                     "title": "What happened?", "subtitle": f"{sum(bool(day['paragraphs']) for day in journal)} of the last {len(journal)} days written"})
    if sessions is not None:
        tabs.append({"name": "sessions", "kind": "list", "label": "Sessions", "count": len(sessions),
                     "rows": [_session(item) for item in sessions], "empty": "No active sessions",
                     "title": "Sessions", "subtitle": _amount(len(sessions), "active session")})
    return {
        "profile": {"choice": choice, "launchpad": facts["profile"]},
        "tabs": tabs,
        "bar": bar(inboxes, reminders, today),
    }


def _amount(count: int, thing: str) -> str:
    return f"{count or 'No'} {thing}{'' if count == 1 else 's'}"


def _greeting(hour: int) -> str:
    if hour < 5 or hour >= 22:
        return "Still up?"
    return "Good morning" if hour < 12 else "Good afternoon" if hour < 19 else "Good evening"


# --- Rows ------------------------------------------------------------------

def _choices(inboxes: list[dict]) -> list[dict]:
    """Where a new task can go. The first is the default."""
    return [{"name": inbox["name"], "label": inbox["label"]} for inbox in inboxes]


def _group(label: str, rows: list[dict]) -> list[dict]:
    return [{"type": "heading", "text": label}, *rows] if rows else []


def _task(task: dict, inbox: dict, tag: bool = False) -> dict:
    # Among mixed tasks, only those outside the main inbox say where they are from.
    return {"type": "task", "inbox": inbox["name"], "task": task, "tag": inbox["label"] if tag else ""}


def _reminder(item: dict, facts: dict) -> dict:
    # Obsidian does the dismissing, so that only works while it answers.
    return {"type": "reminder", "level": item["level"], "html": item["html"],
            "key": item["key"] if not facts["error"] else None, "journal": _about_journal(item)}


def _about_journal(item: dict) -> bool:
    return str(item["key"]).startswith("journal-")


def _session(item: dict) -> dict:
    links = [{"label": "Open note", "url": item["url"]}, *item["pulls"], *item["files"]]
    return {"type": "session", "title": item["title"], "next": item["next"], "links": links}


def _stale(facts: dict) -> str:
    seen = f"Last checked {facts['checked']}." if facts["checked"] else "Open it to load your reminders."
    return f"{facts['error']} {seen}"


def _today_tab(inboxes, facts, reminders, journal, sessions, today: dt.date) -> dict:
    """Everything that matters today, and nothing that can wait."""
    iso = today.isoformat()
    tasks = [(task, inbox) for inbox in inboxes for group in inbox["groups"] for task in group["tasks"]]

    def rows_for(wanted):
        return [_task(task, inbox, inbox is not inboxes[0]) for task, inbox in tasks if wanted(task)]

    pressing = [item for item in reminders if item["level"] != "info" and not _about_journal(item)]
    overdue = rows_for(lambda task: task["date"] and task["date"] < iso and not task["done"])
    undated = rows_for(lambda task: not task["date"] and not task["done"])
    # What you finished today stays in sight.
    now = rows_for(lambda task: task["date"] == iso)
    rows = _group("Needs attention", [_reminder(item, facts) for item in pressing])
    rows += _group("Earlier", overdue) + _group("Today", now) + _group("No date", undated)
    waiting = sum(not row["task"]["done"] for row in overdue + now + undated)
    idle = not waiting and not pressing
    briefing = facts["briefing"] if journal is not None else {}
    if idle:
        rows.insert(0, {"type": "clear", "text": briefing["heading"]["plain"] if "heading" in briefing else "All clear for today."})
    if not waiting:
        ahead = [(task, inbox) for task, inbox in tasks if task["date"] and task["date"] > iso and not task["done"]]
        if ahead:
            rows.append({"type": "heading", "text": "Up next"})
            task, inbox = min(ahead, key=lambda pair: pair[0]["date"])
            when = days.label(dt.date.fromisoformat(task["date"]), today)
            rows.append({"type": "link", "text": f"{when}: {task['plain']}", "icon": "view-calendar-day", "action": "Show", "tab": inbox["name"]})
    if journal is not None:
        missing = next((item["plain"] for item in reminders if _about_journal(item)), None)
        written = bool(journal[0]["paragraphs"])
        rows += _group("Journal", [{
            "type": "link", "tab": "journal", "action": "Add more" if written else "Write",
            "icon": "checkmark" if written else "document-edit",
            "text": "You wrote today" if written else missing or "Nothing written today yet",
        }])
    if sessions:
        rows += _group("Sessions", [
            {"type": "link", "tab": "sessions", "action": "Show", "icon": "dialog-messages", "text": item["title"]} for item in sessions
        ])
    if idle:
        rows += _group("While you're here", [
            {"type": "story", "icon": icon, "html": briefing[key]["html"]} for key, icon in STORIES if key in briefing
        ])
    return {"name": "today", "kind": "list", "label": "Today", "count": waiting + len(pressing),
            "inboxes": _choices(inboxes), "rows": rows, "empty": "",
            "subtitle": f"{days.weekday(today)} {today.day} {days.MONTHS[today.month - 1]} · {_amount(waiting, 'task')} left"}


# --- Panel -----------------------------------------------------------------

def bar(inboxes: list[dict], needs: list[dict], today: dt.date) -> dict:
    """The panel takes turns between today's tasks and urgent reminders. When
    there are none, it gets the one task that comes next, marked as not `now`."""
    tasks = [
        {"label": group["label"], "plain": task["plain"], "date": task["date"]}
        for inbox in inboxes for group in inbox["groups"] for task in group["tasks"] if not task["done"]
    ]
    iso = today.isoformat()
    due = [task for task in tasks if not task["date"] or task["date"] <= iso]
    urgent = [item for item in needs if item["level"] == "danger"]

    def text(task: dict) -> str:
        return f"{task['label']}: {task['plain']}" if task["date"] else task["plain"]

    items = [text(task) for task in due if task["date"] == iso] + [item["plain"] for item in urgent]
    now = bool(items)
    if not now and tasks:
        # The oldest overdue task, else the nearest one ahead. Undated ones last.
        items = [text(min(due or tasks, key=lambda task: task["date"] or "9999"))]
    if urgent:
        level = "danger"
    elif any(item["level"] == "warning" for item in needs):
        level = "warning"
    else:
        level = "due" if due else "idle"
    return {
        "items": items,
        "now": now,
        "count": len(due) + len(urgent),
        "level": level,
        "summary": [text(task) for task in sorted(due, key=lambda task: task["date"] != iso)] + [item["plain"] for item in needs],
    }

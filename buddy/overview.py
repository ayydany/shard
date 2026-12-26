"""Everything the widget shows, and what is worth a place in the panel."""
from __future__ import annotations

import datetime as dt
from pathlib import Path

from . import attention
from .inbox import PROFILES, Inbox
from .journal import Journal


def overview(vault: Path, today: dt.date, max_age: float) -> dict:
    inboxes = [Inbox(vault, profile).snapshot(today) for profile in PROFILES]
    needs = attention.load(vault, max_age)
    return {
        "today": today.isoformat(),
        "inboxes": inboxes,
        "attention": needs,
        "journal": Journal(vault).snapshot(today),
        "bar": bar(inboxes, needs["items"], today),
    }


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

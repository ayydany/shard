"""How dates are named, shown and typed. English, whatever the system language,
because the vault's headings and file names are."""
from __future__ import annotations

import datetime as dt

from . import BuddyError

WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
MONTHS = ["January", "February", "March", "April", "May", "June", "July",
          "August", "September", "October", "November", "December"]
NEAR = {-1: "Yesterday", 0: "Today", 1: "Tomorrow"}


def weekday(date: dt.date) -> str:
    return WEEKDAYS[date.weekday()]


def label(date: dt.date, today: dt.date) -> str:
    return NEAR.get((date - today).days) or f"{weekday(date)[:3]} {date.day} {MONTHS[date.month - 1][:3]}"


def parse(value: str, today: dt.date) -> dt.date:
    value = value.strip().lower()
    for days, name in NEAR.items():
        if value == name.lower():
            return today + dt.timedelta(days=days)
    names = [name.lower() for name in WEEKDAYS]
    if value in names:
        ahead = (names.index(value) - today.weekday()) % 7 or 7
        return today + dt.timedelta(days=ahead)
    try:
        return dt.date.fromisoformat(value)
    except ValueError:
        raise BuddyError("Use today, tomorrow, a weekday or a date like 2026-12-31.") from None

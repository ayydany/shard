"""The menu in SwiftBar's text format, and the links that talk to SwiftBar."""
from __future__ import annotations

import os
import textwrap
import time
from urllib.parse import quote, urlencode

PLUGIN = "shard"
ORDER = ["waiting", "failed", "done", "running", "ready"]
LOOK = {
    "waiting": ("Needs an answer", "exclamationmark.bubble.fill", "#df8e1d"),
    "failed": ("Stopped with an error", "xmark.octagon.fill", "#d20f39"),
    "done": ("Finished, your turn", "checkmark.circle.fill", "#40a02b"),
    "running": ("Running", "circle.dotted", "#1e66f5"),
    "ready": ("Open, nothing asked yet", "circle", "#7c7f93"),
}


def urls(title: str | None = None, body: str | None = None) -> list[str]:
    """Links that refresh the menu and, with a body, show a notification."""
    found = ["swiftbar://refreshplugin?" + urlencode({"name": PLUGIN})]
    if body:
        query = urlencode({"name": PLUGIN, "title": title or "Claude", "body": body}, quote_via=quote)
        found.append("swiftbar://notify?" + query)
    return found


def clean(text: str) -> str:
    """Titles end at '|', and a leading '-' would mean a submenu or separator."""
    return " ".join(str(text).replace("|", "¦").split()).lstrip("-").strip() or "Untitled"


def item(title: str, depth: int = 0, **params) -> str:
    params = {**params, "emojize": "false", "symbolize": "false"}
    return "--" * depth + clean(title) + " | " + " ".join(f"{key}={value}" for key, value in params.items())


def ago(since: float | None, now: float) -> str:
    minutes = int((now - (since or now)) // 60)
    if minutes < 1:
        return "just now"
    return f"{minutes} min" if minutes < 60 else f"{minutes // 60} h"


def menu(sessions: list[dict], live: dict[str, dict], folders: dict[str, str | None], inbox: dict, command: str, now: float | None = None) -> str:
    now = now or time.time()

    def run(*args: str) -> dict:
        action = {"bash": command}
        action.update({f"param{i}": arg for i, arg in enumerate(args, 1)})
        return {**action, "terminal": "false", "refresh": "true"}

    def status(entry: dict, depth: int) -> str:
        label, icon, color = LOOK[entry["state"]]
        text = f"{entry.get('detail') or label} · {ago(entry.get('since'), now)}"
        return item(text, depth, sfimage=icon, sfcolor=color, size=12, length=70)

    blocked = sum(entry["state"] in ("waiting", "failed") for entry in live.values())
    running = any(entry["state"] == "running" for entry in live.values())
    if blocked:
        out = [f"{blocked} | sfimage=exclamationmark.bubble.fill"]
    else:
        out = [f"| sfimage={'ellipsis.bubble' if running else 'bubble.left'}"]
    out.append("---")

    out.append(item("Work sessions", size=12))
    if not sessions:
        out.append(item("No active sessions in the vault"))
    rank = {state: i for i, state in enumerate(ORDER)}
    for session in sorted(sessions, key=lambda s: rank.get(live.get(s["session"], {}).get("state"), len(rank))):
        entry = live.get(session["session"])
        out.append(item(session["title"], length=60))
        # A submenu belongs to the line just above it, so it comes before the status.
        menu_lines = []
        if session["next"]:
            menu_lines += [item(line, 1, size=12) for line in textwrap.wrap("Next: " + clean(session["next"]), 70)]
            menu_lines.append("-----")
        if entry:
            menu_lines.append(item(f"Open in a terminal: {os.path.basename(entry.get('cwd') or '') or 'unknown folder'}", 1))
        elif folders.get(session["key"]):
            menu_lines.append(item("Resume in Claude", 1, sfimage="play.fill", **run("resume", session["key"])))
        else:
            menu_lines.append(item("Can't resume: the session isn't on this Mac", 1))
        menu_lines += [item(f"Open {pull['label']}", 1, sfimage="arrow.triangle.pull", href=pull["url"]) for pull in session["pulls"]]
        menu_lines.append(item("Open session note", 1, sfimage="doc.text", href=session["url"]))
        menu_lines += [item(file["label"], 1, sfimage="doc", href=file["url"]) for file in session["files"]]
        out += menu_lines
        if entry:
            out.append(status(entry, 0))
        elif session["next"]:
            out.append(item(session["next"], size=12, length=70))

    known = {session["session"] for session in sessions}
    others = {key: entry for key, entry in live.items() if key not in known}
    if others:
        out += ["---", item("Other Claude sessions", size=12)]
        for entry in sorted(others.values(), key=lambda e: rank[e["state"]]):
            folder = os.path.basename(entry.get("cwd") or "") or "Unknown folder"
            out.append(item(f"{folder}: {entry['title']}" if entry.get("title") else folder, length=60))
            out.append(status(entry, 0))

    out += ["---", item("Work inbox", size=12)]
    out.append(item("Add a task…", sfimage="plus", **run("ask", "--profile", "work")))
    for group in inbox["groups"]:
        for task in group["tasks"]:
            if task["done"]:
                continue
            out.append(item(f"{task['plain']} ({group['label'].lower()})", sfimage="square", length=70))
            if "claude" in task["tags"]:
                out.append(item("Start with Claude", 1, sfimage="play.fill", **run("start", task["id"], "--profile", "work")))
            out.append(item("Mark as done", 1, sfimage="checkmark", **run("done", task["id"], "--profile", "work")))
            out += [item(f"Open {link['label']}", 1, sfimage="link", href=link["url"]) for link in task["links"]]
    out.append(item("Open Work Inbox", sfimage="tray", href=inbox["url"]))
    return "\n".join(out)

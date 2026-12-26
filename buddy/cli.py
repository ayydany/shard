from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import sys

from . import BuddyError, days
from .inbox import PROFILES, Inbox
from .vault import find_vault


def _parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="obsidian-buddy", description="Inbox tasks, journal, reminders and Claude work sessions from the Obsidian vault.")
    commands = parser.add_subparsers(dest="command", required=True, metavar="command")

    def command(name, help_text, *arguments, profile="personal"):
        sub = commands.add_parser(name, help=help_text)
        for argument in arguments:
            sub.add_argument(argument)
        if profile:
            sub.add_argument("--profile", choices=list(PROFILES), default=profile)
        return sub

    command("list", "print everything the widget shows as JSON", profile=None).add_argument(
        "--max-age", type=float, default=300, help="seconds before asking Obsidian for reminders again")
    command("add", "add a task", "text").add_argument("--date", default="today", help="today, tomorrow, a weekday or YYYY-MM-DD")
    command("done", "tick a task", "id")
    command("undone", "untick a task", "id")
    command("edit", "change a task's text", "id", "text")
    command("delete", "delete a task and its subtasks", "id")
    command("undo", "take back the last inbox change", "token", profile=None)
    command("move", "move a task to another day", "id", "date")
    command("clear", "remove ticked tasks")
    command("profile", "choose what this machine shows: launchpad (follow it), personal, work or both", "choice", profile=None)
    command("journal", "add to the daily note", "text", profile=None).add_argument(
        "--date", default="today", help="today, yesterday or YYYY-MM-DD")
    command("dismiss", "dismiss a reminder", "key", profile=None)
    command("ask", "add a task from a macOS dialog")
    command("start", "open Claude on a task", "id")
    command("sessions", "print active work sessions as JSON", profile=None)
    command("resume", "resume a work session in Claude", "key", profile=None)
    command("swiftbar", "print the macOS menu", profile=None)
    command("hook", "record a Claude Code hook event from stdin", profile=None)
    hooks = command("hooks", "add or remove the hooks in Claude's settings", profile=None)
    hooks.add_argument("action", choices=["install", "remove"])
    return parser


def _print(data) -> None:
    print(json.dumps(data, ensure_ascii=False))


def _hook() -> None:
    from .desktop import tell_swiftbar
    from .sessions import record, work_sessions

    event = json.load(sys.stdin)
    changed, entry, notice = record(event)
    title = None
    if notice and sys.platform == "darwin":
        names = {s["session"]: s["title"] for s in work_sessions(find_vault())}
        title = names.get(event["session_id"]) or entry.get("title") or os.path.basename(entry.get("cwd") or "")
    if changed or notice:
        tell_swiftbar(title, notice)


def _swiftbar() -> None:
    from .sessions import live_sessions, session_folder, work_sessions
    from .swiftbar import menu

    vault = find_vault()
    sessions = work_sessions(vault)
    folders = {s["key"]: session_folder(s["session"]) if s["session"] else None for s in sessions}
    launcher = os.path.abspath(sys.argv[0])
    print(menu(sessions, live_sessions(), folders, Inbox(vault, "work").snapshot(dt.date.today()), launcher))


def _resume(key: str) -> None:
    from .desktop import open_claude
    from .sessions import live_sessions, session_folder, work_sessions

    match = next((s for s in work_sessions(find_vault()) if s["key"] == key), None)
    if not match or not match["session"]:
        raise BuddyError("That work session is no longer active.")
    if match["session"] in live_sessions():
        raise BuddyError("That session is already open in a terminal.")
    folder = session_folder(match["session"])
    if not folder:
        raise BuddyError("That session isn't on this machine.")
    open_claude(folder, "--resume", match["session"])


def _start(inbox: Inbox, task_id: str) -> None:
    from .desktop import open_claude, repos_folder

    task = inbox.task(task_id)
    open_claude(repos_folder(), (
        f"Work on this task from my {inbox.path.stem} ({inbox.path}): {task.text}\n\n"
        "Read the vault's agent guidelines first. Tick the task only once it is verified done."
    ))


def main(argv: list[str] | None = None) -> int:
    args = _parser().parse_args(argv)
    if args.command == "hook":
        # A hook must never get in Claude's way: no output, always success.
        try:
            _hook()
        except Exception as error:  # noqa: BLE001
            if os.environ.get("OBSIDIAN_BUDDY_DEBUG"):
                print(f"obsidian-buddy: {error}", file=sys.stderr)
        return 0
    try:
        _run(args)
    except BuddyError as error:
        print(error, file=sys.stderr)
        return 1
    return 0


def _run(args) -> None:
    today = dt.date.today()
    if args.command == "hooks":
        from .hooks import update

        print(update(args.action == "install"))
        return
    if args.command == "swiftbar":
        return _swiftbar()
    if args.command == "resume":
        return _resume(args.key)
    if args.command == "profile":
        from .overview import choose_profile

        choose_profile(args.choice)
        return
    if args.command == "undo":
        from .undo import undo

        undo(args.token)
        return
    vault = find_vault()
    if args.command == "list":
        from .overview import overview

        _print(overview(vault, today, args.max_age))
        return
    if args.command == "journal":
        from . import obsidian
        from .journal import Journal

        date = days.parse(args.date, today)
        if date > today:
            raise BuddyError("That day hasn't happened yet.")
        Journal(vault).add(args.text, date)
        obsidian.forget()
        return
    if args.command == "dismiss":
        from .obsidian import dismiss

        dismiss(vault, args.key)
        return
    if args.command == "sessions":
        from .sessions import live_sessions, work_sessions

        live = live_sessions()
        _print([{**s, "live": live.get(s["session"])} for s in work_sessions(vault)])
        return
    inbox = Inbox(vault, args.profile)
    if args.command == "start":
        _start(inbox, args.id)
        return
    token = None
    if args.command == "add":
        token = inbox.add(args.text, days.parse(args.date, today))
    elif args.command in ("done", "undone"):
        token = inbox.set_done(args.id, args.command == "done")
    elif args.command == "edit":
        token = inbox.edit(args.id, args.text)
    elif args.command == "delete":
        token = inbox.delete(args.id)
    elif args.command == "move":
        token = inbox.move(args.id, days.parse(args.date, today))
    elif args.command == "clear":
        token = inbox.clear()
    elif args.command == "ask":
        from .desktop import ask

        text = ask(f"Add to {inbox.path.stem}:")
        if text:
            token = inbox.add(text, today)
    # The widget reads the token from this line too.
    print(f"Undo with: obsidian-buddy undo {token}" if token else "Nothing changed.")

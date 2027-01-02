"""Work sessions: the LOG.md handoff notes in the vault, joined with what Claude
Code is doing on this machine right now."""
from __future__ import annotations

import hashlib
import json
import os
import re
import time
from pathlib import Path

from . import ShardError
from .vault import INBOX_DIR, lock, note_url, state_dir, write_text

SESSION_ROOTS = ["20 Active Efforts/Work/Sessions", INBOX_DIR]
PULL_REQUEST = re.compile(r"https://github\.com/([\w.-]+/[\w.-]+)/pull/(\d+)")
SESSION_ID = re.compile(r"[0-9A-Za-z-]{8,64}")
SHELLS = {"sh", "bash", "zsh", "dash", "fish"}
# These get their answer added to their input, so only the name can be compared.
ASKING_TOOLS = {"AskUserQuestion", "ExitPlanMode"}
WAITING_NOTICES = {"permission_prompt", "elicitation_dialog", "elicitation_url_dialog", "agent_needs_input"}


# --- Handoff notes ---------------------------------------------------------

def frontmatter(text: str) -> dict:
    """The YAML that Obsidian writes for these notes: strings and flat lists."""
    lines = text.splitlines()
    if not lines or lines[0].strip() != "---":
        return {}
    data: dict = {}
    key = None
    for line in lines[1:]:
        if line.strip() == "---":
            break
        pair = re.match(r"^([\w-]+):(?:\s+(.*))?$", line)
        if pair:
            key, value = pair[1], (pair[2] or "").strip()
            data[key] = "" if re.fullmatch(r"[>|][+-]?", value) else _scalar(value)
        elif key and re.match(r"^\s*- ", line):
            if not isinstance(data[key], list):
                data[key] = []
            data[key].append(_scalar(line.strip()[2:].strip()))
        elif key and line.strip() and isinstance(data[key], str):
            data[key] = f"{data[key]} {line.strip()}".strip()
    return data


def _scalar(value: str) -> str:
    if len(value) > 1 and value[0] == value[-1] == '"':
        try:
            return json.loads(value)
        except ValueError:
            return value[1:-1]
    if len(value) > 1 and value[0] == value[-1] == "'":
        return value[1:-1].replace("''", "'")
    return value


def work_sessions(vault: Path) -> list[dict]:
    """Active work handoffs, most recently edited first."""
    found = []
    for root in SESSION_ROOTS:
        for note in (vault / root).glob("*/LOG.md"):
            try:
                text = note.read_text(encoding="utf-8")
                modified = note.stat().st_mtime
            except OSError:
                continue
            meta = frontmatter(text)
            if meta.get("status") != "active" or "work" not in (meta.get("tags") or []):
                continue
            relative = note.relative_to(vault).as_posix()
            pulls = dict.fromkeys(PULL_REQUEST.findall(f"{meta.get('summary')} {meta.get('next')}"))
            session = meta.get("session")
            found.append({
                "key": hashlib.sha1(relative.encode()).hexdigest()[:12],
                "title": meta.get("title") or note.parent.name,
                "next": meta.get("next") or "",
                "session": session if isinstance(session, str) and SESSION_ID.fullmatch(session) else None,
                "url": note_url(vault, relative),
                "files": [
                    {"label": other.stem, "url": note_url(vault, other.relative_to(vault).as_posix())}
                    for other in sorted(note.parent.glob("*.md")) if other != note
                ],
                "pulls": [
                    {"label": f"{repo}#{number}", "url": f"https://github.com/{repo}/pull/{number}"}
                    for repo, number in pulls
                ],
                "modified": modified,
            })
    return sorted(found, key=lambda item: item["modified"], reverse=True)


# --- Claude's own session files --------------------------------------------

def claude_dir() -> Path:
    return Path(os.environ.get("CLAUDE_CONFIG_DIR") or Path.home() / ".claude")


def session_folder(session: str) -> str | None:
    """The folder a session was started in, which `claude --resume` needs."""
    for transcript in (claude_dir() / "projects").glob(f"*/{session}.jsonl"):
        with open(transcript, encoding="utf-8", errors="replace") as handle:
            for line in handle:
                if '"cwd"' not in line:
                    continue
                try:
                    folder = json.loads(line).get("cwd")
                except ValueError:
                    continue
                if folder:
                    return folder if os.path.isdir(folder) else None
    return None


# --- Live state, written by the Claude Code hooks ---------------------------

def _live_dir() -> Path:
    path = state_dir() / "live"
    path.mkdir(exist_ok=True, mode=0o700)
    return path


def _claude_pid() -> int | None:
    """The process that ran this hook, skipping the shell in between."""
    import subprocess

    pid = os.getppid()
    for _ in range(4):
        out = subprocess.run(["ps", "-o", "ppid=,comm=", "-p", str(pid)], capture_output=True, text=True).stdout.split(None, 1)
        if len(out) < 2:
            return None
        if os.path.basename(out[1].strip()).lstrip("-") not in SHELLS:
            return pid
        pid = int(out[0])
    return None


def _alive(pid: int | None) -> bool:
    if not pid:
        return True
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        pass
    return True


def live_sessions() -> dict[str, dict]:
    """Sessions still running here. Files left by a closed terminal are removed."""
    found = {}
    for path in _live_dir().glob("*.json"):
        try:
            entry = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        if _alive(entry.get("pid")):
            found[path.stem] = entry
        else:
            path.unlink(missing_ok=True)
    return found


def _pending(event: dict) -> str:
    tool = event.get("tool_name", "")
    if tool in ASKING_TOOLS:
        return tool
    raw = json.dumps(event.get("tool_input"), sort_keys=True)
    return f"{tool}:{hashlib.sha1(raw.encode()).hexdigest()}"


def next_state(entry: dict, event: dict) -> tuple[dict, str | None]:
    """The new state for a hook event, and what to notify about, if anything.

    States: ready, running, waiting (blocked on an answer), failed, done.
    """
    name = event.get("hook_event_name")
    notice = event.get("notification_type")
    if name == "SessionStart":
        # Compaction happens in the middle of a turn, so it changes nothing.
        return (entry if event.get("source") == "compact" and entry else {"state": "ready"}), None
    if name == "UserPromptSubmit":
        return {"state": "running"}, None
    if name == "PermissionRequest":
        tool = event.get("tool_name", "")
        detail = "Has a question for you" if tool in ASKING_TOOLS else f"Wants to use {tool}"
        return {"state": "waiting", "detail": detail, "pending": _pending(event)}, None
    if name == "PostToolUse":
        # This hook runs in the background and can arrive late, so it may only
        # end the wait that it belongs to.
        if entry.get("state") == "waiting" and entry.get("pending") in (None, _pending(event)):
            return {"state": "running"}, None
        return entry, None
    if name == "Notification" and notice in WAITING_NOTICES:
        detail = entry.get("detail") or event.get("message") or "Needs an answer"
        return {**entry, "state": "waiting", "detail": detail}, detail
    if name == "Notification" and notice == "idle_prompt":
        if entry.get("state") == "waiting":
            return entry, None
        return {"state": "done"}, "Finished, your turn"
    if name in ("Stop", "Interrupt"):
        return {"state": "done"}, None
    if name == "StopFailure":
        detail = "Stopped: " + str(event.get("error") or "unknown error").replace("_", " ")
        return {"state": "failed", "detail": detail}, detail
    return entry, None


def record(event: dict) -> tuple[bool, dict, str | None]:
    """Store one hook event. Returns (state changed, entry, notification)."""
    session = event.get("session_id") or ""
    if not SESSION_ID.fullmatch(session):
        raise ShardError("The hook event has no usable session ID.")
    path = _live_dir() / f"{session}.json"
    with lock("live"):
        try:
            entry = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            entry = {}
        if event.get("hook_event_name") == "SessionEnd":
            path.unlink(missing_ok=True)
            return bool(entry), entry, None
        kept = {key: entry.pop(key, None) for key in ("pid", "cwd", "title", "since")}
        state, notice = next_state(entry, event)
        if not state:
            return False, entry, None
        changed = state != entry
        new = {
            **state,
            "pid": kept["pid"] or _claude_pid(),
            "cwd": kept["cwd"] or event.get("cwd"),
            "title": event.get("session_title") or kept["title"],
            "since": time.time() if changed else kept["since"],
        }
        if changed or new["title"] != kept["title"]:
            write_text(path, json.dumps(new))
    return changed, new, notice

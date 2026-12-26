import contextlib
import datetime as dt
import io
import json
import os
import shutil
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from vaultdesk import DeskError, desktop, hooks, sessions, swiftbar  # noqa: E402
from vaultdesk.cli import main  # noqa: E402
from vaultdesk.inbox import Inbox, parse_date  # noqa: E402
from vaultdesk.markup import render  # noqa: E402

TODAY = dt.date(2026, 12, 26)
NOTE = """---
title: Inbox
---

# Inbox

## 2026-12-20 Sunday

- [ ] Old task

## 2026-12-26 Saturday

- [x] Finished [[Some/Note|Note]] #claude
\t- [ ] Loose end
- [ ] Same
- [ ] Same

## 2026-12-28 Monday

- [ ] Parent
\t- [ ] Child
\t\tA detail line
"""
SESSION = "11111111-2222-3333-4444-555555555555"
LOG = f"""---
title: "Fix: the thing"
status: active
summary: "Draft in https://github.com/acme/app/pull/7"
next: "Review | merge"
session: {SESSION}
tags:
  - work
---
"""


class Case(unittest.TestCase):
    def setUp(self):
        self.root = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.root)
        self.vault = self.root / "My Vault"
        (self.vault / "00 Inbox").mkdir(parents=True)
        self.note = self.vault / "00 Inbox/Personal Inbox.md"
        self.note.write_text(NOTE)
        (self.vault / "00 Inbox/Work Inbox.md").write_text("# Inbox\n")
        env = {"XDG_STATE_HOME": str(self.root / "state"), "VAULT_DESK_VAULT": str(self.vault),
               "CLAUDE_CONFIG_DIR": str(self.root / "claude")}
        patcher = mock.patch.dict(os.environ, env)
        patcher.start()
        self.addCleanup(patcher.stop)
        self.inbox = Inbox(self.vault, "personal")

    def tasks(self):
        return [t for g in self.inbox.snapshot(TODAY)["groups"] for t in g["tasks"]]

    def id(self, plain, nth=0):
        return [t["id"] for t in self.tasks() if t["plain"] == plain][nth]


class InboxTest(Case):
    def test_snapshot(self):
        data = self.inbox.snapshot(TODAY)
        self.assertEqual([g["label"] for g in data["groups"]], ["Earlier", "Today", "Mon 28 Dec"])
        self.assertEqual((data["due"], data["completed"]), (3, 1))
        self.assertEqual(self.tasks()[-1]["children"][0]["plain"], "Child")

    def test_next_task(self):
        def upcoming():
            return self.inbox.snapshot(TODAY)["next"]

        self.assertEqual(upcoming(), {"plain": "Same", "label": "Today"})
        self.inbox.set_done(self.id("Same", 0), True)
        self.inbox.set_done(self.id("Same", 1), True)
        self.assertEqual(upcoming(), {"plain": "Old task", "label": "Earlier"})
        self.inbox.set_done(self.id("Old task"), True)
        self.assertEqual(upcoming(), {"plain": "Parent", "label": "Mon 28 Dec"})
        self.inbox.set_done(self.id("Parent"), True)
        self.assertIsNone(upcoming())
        self.note.write_text("- [ ] Loose\n")
        self.assertEqual(upcoming(), {"plain": "Loose", "label": None})

    def test_done_changes_only_its_own_line(self):
        self.inbox.set_done(self.id("Same", 1), True)
        self.assertEqual(self.note.read_text(), NOTE.replace("- [ ] Same\n- [ ] Same", "- [ ] Same\n- [x] Same"))
        self.inbox.set_done(self.id("Same", 1), False)
        self.assertEqual(self.note.read_text(), NOTE)

    def test_id_survives_edits_elsewhere(self):
        task = self.id("Old task")
        self.note.write_text(NOTE.replace("# Inbox\n", "# Inbox\n\nNew text above\n", 1))
        self.inbox.set_done(task, True)
        self.assertIn("- [x] Old task", self.note.read_text())

    def test_changed_task_is_refused(self):
        task = self.id("Old task")
        self.note.write_text(NOTE.replace("Old task", "Old task, reworded"))
        with self.assertRaises(DeskError):
            self.inbox.set_done(task, True)

    def test_add_to_existing_section(self):
        self.inbox.add("  New\nthing ", TODAY)
        self.assertEqual(self.note.read_text(), NOTE.replace("- [ ] Same\n\n", "- [ ] Same\n- [ ] New thing\n\n"))

    def test_add_creates_sections_in_date_order(self):
        self.inbox.add("Middle", dt.date(2026, 12, 27))
        self.inbox.add("Last", dt.date(2027, 1, 1))
        text = self.note.read_text()
        self.assertIn("- [ ] Same\n\n## 2026-12-27 Sunday\n\n- [ ] Middle\n\n## 2026-12-28 Monday\n", text)
        self.assertTrue(text.endswith("A detail line\n\n## 2027-01-01 Friday\n\n- [ ] Last\n"))

    def test_add_to_empty_inbox(self):
        Inbox(self.vault, "work").add("First", TODAY)
        self.assertEqual((self.vault / "00 Inbox/Work Inbox.md").read_text(), "# Inbox\n\n## 2026-12-26 Saturday\n\n- [ ] First\n")

    def test_move_takes_the_whole_task_and_drops_the_empty_day(self):
        self.inbox.move(self.id("Parent"), TODAY)
        text = self.note.read_text()
        self.assertTrue(text.rstrip().endswith("- [ ] Same\n- [ ] Parent\n\t- [ ] Child\n\t\tA detail line"))
        self.assertNotIn("2026-12-28", text)

    def test_move_there_and_back(self):
        self.inbox.move(self.id("Old task"), dt.date(2026, 12, 27))
        self.inbox.move(self.id("Old task"), dt.date(2026, 12, 20))
        self.assertEqual(self.note.read_text(), NOTE)

    def test_clear(self):
        self.assertEqual(self.inbox.clear(), 1)
        self.assertEqual(self.note.read_text(), NOTE.replace("- [x] Finished [[Some/Note|Note]] #claude\n\t- [ ] Loose end\n", ""))

    def test_keeps_windows_line_endings_and_mode(self):
        self.note.write_bytes(NOTE.replace("\n", "\r\n").encode())
        self.note.chmod(0o640)
        self.inbox.set_done(self.id("Old task"), True)
        self.assertEqual(self.note.read_bytes(), NOTE.replace("[ ] Old", "[x] Old").replace("\n", "\r\n").encode())
        self.assertEqual(self.note.stat().st_mode & 0o777, 0o640)
        self.assertEqual([p.name for p in self.note.parent.glob(".*")], [])

    def test_retries_when_the_note_changes_mid_edit(self):
        from vaultdesk import vault
        real, calls = vault.read_text, []

        def racing(path):
            calls.append(path)
            if len(calls) == 2:
                self.note.write_text(NOTE + "- [ ] Synced in\n")
            return real(path)

        task = self.id("Old task")
        with mock.patch.object(vault, "read_text", racing):
            self.inbox.set_done(task, True)
        self.assertIn("- [x] Old task", self.note.read_text())
        self.assertIn("Synced in", self.note.read_text())

    def test_dates(self):
        self.assertEqual(parse_date("tomorrow", TODAY), dt.date(2026, 12, 27))
        self.assertEqual(parse_date("Monday", TODAY), dt.date(2026, 12, 28))
        self.assertEqual(parse_date("saturday", TODAY), dt.date(2027, 1, 2))
        with self.assertRaises(DeskError):
            parse_date("someday", TODAY)

    def test_markup(self):
        out = render("Run `a <b>` in [[X/Y|Z & co]], see [t](file:///etc) https://e.com/p#frag **now** #claude", self.vault)
        self.assertEqual(out["tags"], ["claude"])
        self.assertEqual([link["url"] for link in out["links"]], ["obsidian://open?vault=My%20Vault&file=X%2FY", "https://e.com/p#frag"])
        self.assertIn("<code>a &lt;b&gt;</code>", out["html"])
        self.assertNotIn("file:", out["html"])

    def test_cli(self):
        self.assertEqual(main(["add", "--date", "2026-12-29", "Via CLI"]), 0)
        self.assertIn("## 2026-12-29 Tuesday\n\n- [ ] Via CLI", self.note.read_text())
        with contextlib.redirect_stderr(io.StringIO()) as err:
            self.assertEqual(main(["done", "nope"]), 1)
        self.assertIn("no longer in the inbox", err.getvalue())


class SessionTest(Case):
    def setUp(self):
        super().setUp()
        folder = self.vault / "20 Active Efforts/Work/Sessions/Thing"
        folder.mkdir(parents=True)
        (folder / "LOG.md").write_text(LOG)
        (folder / "Messages.md").write_text("hi")

    def fire(self, name, session=SESSION, **fields):
        with mock.patch.object(sessions, "_claude_pid", return_value=os.getpid()):
            return sessions.record({"hook_event_name": name, "session_id": session, "cwd": "/w/app", **fields})

    def state(self):
        return sessions.live_sessions()[SESSION]["state"]

    def test_reads_notes(self):
        personal = self.vault / "00 Inbox/Mine"
        personal.mkdir()
        (personal / "LOG.md").write_text(LOG.replace("- work", "- personal"))
        [found] = sessions.work_sessions(self.vault)
        self.assertEqual((found["title"], found["next"], found["session"]), ("Fix: the thing", "Review | merge", SESSION))
        self.assertEqual(found["pulls"][0]["label"], "acme/app#7")
        self.assertEqual([f["label"] for f in found["files"]], ["Messages"])

    def test_permission_wait_ends_with_its_own_tool(self):
        self.fire("UserPromptSubmit")
        self.fire("PermissionRequest", tool_name="Bash", tool_input={"command": "b"})
        self.assertEqual(self.state(), "waiting")
        self.fire("PostToolUse", tool_name="Bash", tool_input={"command": "a"})
        self.assertEqual(self.state(), "waiting")
        self.assertEqual(self.fire("Notification", notification_type="permission_prompt", message="m")[2], "Wants to use Bash")
        self.fire("PostToolUse", tool_name="Bash", tool_input={"command": "b"})
        self.assertEqual(self.state(), "running")

    def test_answered_question(self):
        self.fire("PermissionRequest", tool_name="AskUserQuestion", tool_input={"q": 1})
        self.fire("PostToolUse", tool_name="AskUserQuestion", tool_input={"q": 1, "answers": {}})
        self.assertEqual(self.state(), "running")

    def test_late_tool_event_does_not_reopen_a_finished_turn(self):
        self.fire("UserPromptSubmit")
        self.fire("Stop")
        self.fire("PostToolUse", tool_name="Bash", tool_input={})
        self.assertEqual(self.state(), "done")

    def test_notifies_only_when_left_alone(self):
        self.assertIsNone(self.fire("Stop")[2])
        self.assertEqual(self.fire("Notification", notification_type="idle_prompt")[2], "Finished, your turn")
        self.assertIsNone(self.fire("Notification", notification_type="auth_success")[2])
        self.assertEqual(self.fire("StopFailure", error="rate_limit")[2], "Stopped: rate limit")

    def test_compaction_keeps_the_state(self):
        self.fire("UserPromptSubmit")
        self.fire("SessionStart", source="compact")
        self.assertEqual(self.state(), "running")

    def test_ended_and_crashed_sessions_disappear(self):
        self.fire("SessionStart", source="startup")
        self.fire("SessionEnd", reason="other")
        self.assertEqual(sessions.live_sessions(), {})
        self.fire("SessionStart", source="startup")
        with mock.patch.object(sessions, "_alive", return_value=False):
            self.assertEqual(sessions.live_sessions(), {})

    def test_session_id_cannot_leave_the_state_folder(self):
        with self.assertRaises(DeskError):
            self.fire("Stop", session="../../../etc/passwd")

    def test_hook_is_silent_even_on_bad_input(self):
        for text in ("not json", "[]", '{"session_id": 3}', json.dumps({"hook_event_name": "Stop", "session_id": SESSION})):
            with mock.patch("sys.stdin", io.StringIO(text)), contextlib.redirect_stdout(io.StringIO()) as out, \
                    contextlib.redirect_stderr(io.StringIO()) as err:
                self.assertEqual(main(["hook"]), 0)
            self.assertEqual(out.getvalue() + err.getvalue(), "")

    def test_resume_folder(self):
        work = self.root / "app"
        work.mkdir()
        project = self.root / "claude/projects/-app"
        project.mkdir(parents=True)
        (project / f"{SESSION}.jsonl").write_text('{"type":"mode"}\n' + json.dumps({"cwd": str(work)}) + "\n")
        self.assertEqual(sessions.session_folder(SESSION), str(work))
        work.rmdir()
        self.assertIsNone(sessions.session_folder(SESSION))

    def menu(self, live=None):
        found = sessions.work_sessions(self.vault)
        Inbox(self.vault, "work").add("Do a|b #claude", TODAY)
        return swiftbar.menu(found, live or {}, {found[0]["key"]: "/w/app"}, Inbox(self.vault, "work").snapshot(TODAY), "/bin/vd", now=1000)

    def test_menu(self):
        lines = self.menu().split("\n")
        title = next(i for i, line in enumerate(lines) if line.startswith("Fix: the thing"))
        self.assertTrue(lines[title + 1].startswith("--Next: Review ¦ merge |"))
        self.assertTrue(any(line.startswith("--Resume in Claude") for line in lines))
        self.assertTrue(any(line.startswith("--Start with Claude") for line in lines))
        for line in lines:
            self.assertLessEqual(line.count("|"), 1, line)

    def test_menu_counts_blocked_sessions(self):
        live = {SESSION: {"state": "waiting", "detail": "Wants to use Bash", "since": 700, "cwd": "/w/app"},
                "other-session": {"state": "running", "since": 990, "cwd": "/w/tool", "title": None}}
        text = self.menu(live)
        self.assertTrue(text.startswith("1 | "))
        self.assertIn("Wants to use Bash · 5 min", text)
        self.assertNotIn("--Resume in Claude", text)
        self.assertIn("\ntool | ", text)


class SettingsTest(Case):
    def test_install_and_remove_keep_other_settings(self):
        path = self.root / "claude/settings.json"
        path.parent.mkdir()
        other = {"theme": "dark", "hooks": {"Stop": [{"hooks": [{"type": "command", "command": "mine"}]}]}}
        path.write_text(json.dumps(other))
        hooks.update(True)
        first = path.read_text()
        installed = json.loads(first)
        self.assertEqual(len(installed["hooks"]["Stop"]), 2)
        self.assertTrue(installed["hooks"]["PostToolUse"][0]["hooks"][0]["async"])
        hooks.update(True)
        self.assertEqual(path.read_text(), first)
        hooks.update(False)
        self.assertEqual(json.loads(path.read_text()), other)

    def test_broken_settings_are_left_alone(self):
        path = self.root / "claude/settings.json"
        path.parent.mkdir()
        path.write_text("{ nope")
        with self.assertRaises(DeskError):
            hooks.update(True)
        self.assertEqual(path.read_text(), "{ nope")


class DesktopTest(unittest.TestCase):
    def test_mac_terminals(self):
        with mock.patch.dict(os.environ, {"SHELL": "/bin/zsh"}):
            kitty = desktop.terminal_command("/w/my app", ["it's"], "darwin", kitty=True)
            plain = desktop.terminal_command("/w/my app", ["it's"], "darwin", kitty=False)
        self.assertEqual(kitty[:4], ["open", "-na", "kitty", "--args"])
        self.assertEqual(kitty[-1], "claude 'it'\"'\"'s'; exec /bin/zsh -l")
        self.assertEqual(plain[-1], "cd '/w/my app' && claude 'it'\"'\"'s'")

    def test_notification_url(self):
        self.assertEqual(desktop.swiftbar_urls("A & B", "Wants to use Bash")[1],
                         "swiftbar://notify?name=vault-desk&title=A%20%26%20B&body=Wants%20to%20use%20Bash")


if __name__ == "__main__":
    unittest.main()

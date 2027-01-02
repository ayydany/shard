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

from shard.adapters import current, macos  # noqa: E402
from shard.adapters.macos import swiftbar  # noqa: E402
from shard.cli import main  # noqa: E402
from shard.core import ShardError, days, hooks, obsidian, overview, sessions  # noqa: E402
from shard.core.inbox import Inbox  # noqa: E402
from shard.core.journal import Journal  # noqa: E402
from shard.core.markup import render  # noqa: E402
from shard.core.undo import undo  # noqa: E402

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
        env = {"XDG_STATE_HOME": str(self.root / "state"), "XDG_CONFIG_HOME": str(self.root / "config"), "SHARD_VAULT": str(self.vault),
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
        with self.assertRaises(ShardError):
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

    def test_edit(self):
        self.inbox.edit(self.id("Finished Note"), " Now  *different* ")
        self.assertEqual(self.note.read_text(), NOTE.replace("- [x] Finished [[Some/Note|Note]] #claude", "- [x] Now *different*"))
        child = self.tasks()[-1]["children"][0]["id"]
        self.inbox.edit(child, "Kid")
        self.assertIn("\t- [ ] Kid\n\t\tA detail line", self.note.read_text())
        with self.assertRaises(ShardError):
            self.inbox.edit(self.id("Old task"), "  ")

    def test_delete_and_undo(self):
        token = self.inbox.delete(self.id("Parent"))
        self.assertNotIn("Monday", self.note.read_text())
        self.assertNotIn("Child", self.note.read_text())
        # The Linter touches the frontmatter and blank lines after an edit.
        linted = self.note.read_text().replace("title: Inbox", "title: Inbox\ndate_modified: now").rstrip("\n") + "\n\n\n"
        self.note.write_text(linted)
        undo(token)
        self.assertEqual(self.note.read_text(), NOTE.replace("title: Inbox", "title: Inbox\ndate_modified: now"))
        with self.assertRaises(ShardError):
            undo(token)

    def test_delete_a_subtask(self):
        self.inbox.delete(self.tasks()[-1]["children"][0]["id"])
        self.assertTrue(self.note.read_text().endswith("- [ ] Parent\n"))

    def test_undo_never_overwrites_newer_changes(self):
        token = self.inbox.delete(self.id("Old task"))
        changed = self.note.read_text() + "- [ ] Synced in\n"
        self.note.write_text(changed)
        with self.assertRaises(ShardError):
            undo(token)
        self.assertEqual(self.note.read_text(), changed)
        first = self.inbox.delete(self.id("Parent"))
        self.inbox.set_done(self.id("Same"), True)
        with self.assertRaises(ShardError):
            undo(first)

    def test_clear(self):
        self.assertTrue(self.inbox.clear())
        self.assertEqual(self.note.read_text(), NOTE.replace("- [x] Finished [[Some/Note|Note]] #claude\n\t- [ ] Loose end\n", ""))

    def test_keeps_windows_line_endings_and_mode(self):
        self.note.write_bytes(NOTE.replace("\n", "\r\n").encode())
        self.note.chmod(0o640)
        self.inbox.set_done(self.id("Old task"), True)
        self.assertEqual(self.note.read_bytes(), NOTE.replace("[ ] Old", "[x] Old").replace("\n", "\r\n").encode())
        self.assertEqual(self.note.stat().st_mode & 0o777, 0o640)
        self.assertEqual([p.name for p in self.note.parent.glob(".*")], [])

    def test_retries_when_the_note_changes_mid_edit(self):
        from shard.core import vault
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
        self.assertEqual(days.parse("tomorrow", TODAY), dt.date(2026, 12, 27))
        self.assertEqual(days.parse("Monday", TODAY), dt.date(2026, 12, 28))
        self.assertEqual(days.parse("saturday", TODAY), dt.date(2027, 1, 2))
        with self.assertRaises(ShardError):
            days.parse("someday", TODAY)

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


TEMPLATE = """---
title: {{date:YYYY-MM-DD, dddd}}
date_created: {{date:YYYY-MM-DDTHH:mm:ss}}
---

# {{date:YYYY-MM-DD, dddd}}

> [[{{date-1d:YYYY-MM-DD dddd}}|Yesterday]] [[{{date+1d:YYYY-MM-DD dddd}}|Tomorrow]]

## What Happened Today



---

```dataviewjs
await dv.view("x")
```
"""


class JournalTest(Case):
    def setUp(self):
        super().setUp()
        (self.vault / ".obsidian").mkdir()
        self.configure()
        (self.vault / "Template.md").write_text(TEMPLATE)
        self.day = self.vault / "40 Chronology/2026/12 December/2026-12-26 Saturday.md"
        self.journal = Journal(self.vault)

    def configure(self, pattern="YYYY/MM MMMM/YYYY-MM-DD dddd"):
        (self.vault / ".obsidian/daily-notes.json").write_text(
            json.dumps({"format": pattern, "folder": "40 Chronology", "template": "Template.md"}))

    def test_creates_the_note_then_adds_paragraphs(self):
        self.journal.add("Went  for a\nwalk", TODAY)
        text = self.day.read_text()
        self.assertIn("title: 2026-12-26, Saturday\n", text)
        self.assertRegex(text, r"date_created: 2026-12-26T\d\d:\d\d:\d\d\n")
        self.assertIn("[[2026-12-25 Friday|Yesterday]] [[2026-12-27 Sunday|Tomorrow]]", text)
        self.assertIn("## What Happened Today\n\nWent for a walk\n\n---\n", text)
        self.journal.add("Second\n\n--- third", TODAY)
        self.assertIn("Went for a walk\n\nSecond\n\n\\--- third\n\n---\n\n```dataviewjs", self.day.read_text())
        self.assertNotIn("{{", text)

    def test_snapshot(self):
        self.journal.add("A [[Place]]", TODAY - dt.timedelta(days=1))
        days = self.journal.snapshot(TODAY)
        self.assertEqual([day["label"] for day in days], ["Today", "Yesterday", "Thu 24 Dec", "Wed 23 Dec"])
        self.assertEqual((days[0]["url"], days[0]["paragraphs"]), (None, []))
        self.assertIn(">Place</a>", days[1]["paragraphs"][0])

    def test_refuses_what_it_cannot_do_safely(self):
        self.configure("gggg-[W]ww")
        with self.assertRaises(ShardError):
            Journal(self.vault).add("x", TODAY)
        self.configure()
        (self.vault / "Template.md").write_text("<% tp.date.now() %>")
        with self.assertRaises(ShardError):
            Journal(self.vault).add("x", TODAY)
        self.assertFalse(self.day.exists())
        self.day.parent.mkdir(parents=True)
        self.day.write_text("# No section\n")
        with self.assertRaises(ShardError):
            Journal(self.vault).add("x", TODAY)
        self.assertEqual(self.day.read_text(), "# No section\n")

    def test_cli_refuses_the_future(self):
        with contextlib.redirect_stderr(io.StringIO()):
            self.assertEqual(main(["journal", "--date", "2999-01-01", "x"]), 1)


class ObsidianTest(Case):
    FOUND = [{"text": "**Yuki** backup due", "type": "warning", "key": "b"}, {"text": "IUC overdue", "type": "danger", "key": "a"}]
    FACTS = {"reminders": FOUND, "profile": "work", "briefing": {"heading": "Hi", "memory": "See [[A|b]]", "fact": ""}}

    def test_caches_and_survives_a_closed_obsidian(self):
        with mock.patch.object(obsidian, "_ask", return_value=self.FACTS) as ask:
            first = obsidian.load(self.vault, 300, now=1000)
            obsidian.load(self.vault, 300, now=1200)
            self.assertEqual(ask.call_count, 1)
        self.assertEqual([item["plain"] for item in first["reminders"]], ["IUC overdue", "Yuki backup due"])
        with mock.patch.object(obsidian, "_ask", side_effect=ShardError("Obsidian is closed.")) as ask:
            later = obsidian.load(self.vault, 300, now=1400)
            obsidian.load(self.vault, 300, now=1410)
            self.assertEqual(ask.call_count, 1)
            obsidian.load(self.vault, 300, now=1440)
            self.assertEqual(ask.call_count, 2)
        self.assertEqual((later["error"], len(later["reminders"])), ("Obsidian is closed.", 2))
        self.assertTrue(later["checked"])
        self.assertIsNone(first["checked"])
        self.assertEqual(later["profile"], "work")

    def test_the_briefing_is_only_for_today(self):
        noon = dt.datetime(2026, 12, 26, 12).timestamp()
        with mock.patch.object(obsidian, "_ask", return_value=self.FACTS):
            found = obsidian.load(self.vault, 300, now=noon)["briefing"]
        self.assertEqual((sorted(found), found["memory"]["plain"]), (["heading", "memory"], "See b"))
        with mock.patch.object(obsidian, "_ask", side_effect=ShardError("Obsidian is closed.")):
            self.assertTrue(obsidian.load(self.vault, 300, now=noon + 3600)["briefing"])
            self.assertEqual(obsidian.load(self.vault, 300, now=noon + 86400)["briefing"], {})

    def test_reads_the_command_output(self):
        def answer(stdout):
            return mock.patch("subprocess.run", return_value=mock.Mock(stdout=stdout, stderr=""))

        with answer('=> [{"text": "a => b"}]\n'):
            self.assertEqual(obsidian._ask(self.vault, ""), [{"text": "a => b"}])
        for bad in ("The CLI is unable to find Obsidian. Please", "Error: cJS is not defined", "=> undefined"):
            with answer(bad), self.assertRaises(ShardError):
                obsidian._ask(self.vault, "")

    def test_dismiss_quotes_the_key(self):
        with mock.patch.object(obsidian, "_ask", return_value=False) as ask, self.assertRaises(ShardError):
            obsidian.dismiss(self.vault, 'x"); evil("')
        self.assertIn('=== "x\\"); evil(\\""', ask.call_args[0][1])


class BarTest(Case):
    briefing = {}

    def show(self, choice, launchpad="personal", *needs):
        overview.choose_profile(choice)
        facts = {"profile": launchpad, "error": None, "checked": None, "briefing": self.briefing,
                 "reminders": [{"plain": text, "html": text, "level": level, "key": text} for text, level in needs]}
        with mock.patch.object(obsidian, "load", return_value=facts):
            return overview.overview(self.vault, TODAY, 300)

    def bar(self, *needs):
        return self.show("both", "personal", *needs)["bar"]

    def test_follows_launchpad_until_told_otherwise(self):
        def tabs(*args):
            return [(tab["name"], tab["label"]) for tab in self.show(*args)["tabs"]]

        self.assertEqual(overview.profile_choice(), "launchpad")
        personal = [("today", "Today"), ("personal", "Tasks"), ("reminders", "Reminders"), ("journal", "Journal")]
        work = [("today", "Today"), ("work", "Tasks"), ("sessions", "Sessions")]
        self.assertEqual(tabs("launchpad", "personal"), personal)
        self.assertEqual(tabs("launchpad", "work"), work)
        self.assertEqual(tabs("personal", "work"), personal)
        self.assertEqual([label for _, label in tabs("both")], ["Today", "Personal", "Work", "Reminders", "Journal"])
        with self.assertRaises(ShardError):
            overview.choose_profile("home")

    def rows(self, *args):
        """The Today page, as `type: text`."""
        def text(row):
            return row["task"]["plain"] if row["type"] == "task" else row.get("text") or row.get("html")

        return [f"{row['type']}: {text(row)}" for row in self.show(*args)["tabs"][0]["rows"]]

    def test_today_page(self):
        found = self.rows("personal", "personal", ("IUC overdue", "danger"), ("A nice memory", "info"), ("journal-1", "warning"))
        self.assertEqual(found, [
            "heading: Needs attention", "reminder: IUC overdue", "heading: Earlier", "task: Old task",
            "heading: Today", "task: Finished Note", "task: Same", "task: Same", "heading: Journal", "link: journal-1"])
        self.assertEqual(self.show("personal", "personal", ("IUC overdue", "danger"))["tabs"][0]["count"], 4)

    def test_today_page_when_all_is_done(self):
        self.note.write_text("## 2026-12-26 Saturday\n\n- [x] Done\n\n## 2026-12-28 Monday\n\n- [ ] Later\n")
        Path(self.vault / "Day.md").write_text("## What Happened Today\n\nThings\n")
        with mock.patch.object(Journal, "note", return_value="Day.md"):
            found = self.rows("personal")
        self.assertEqual(found, ["clear: All clear for today.", "heading: Today", "task: Done", "heading: Up next", "link: Mon 28 Dec: Later",
                                 "heading: Journal", "link: You wrote today"])
        self.note.write_text("# Inbox\n")
        self.briefing = {key: render(f"A {key}", self.vault) for key in ("heading", "memory", "fact")}
        self.assertEqual(self.rows("work"), ["clear: All clear for today."])
        found = self.rows("personal")
        self.assertEqual((found[0], found[-3:]), ("clear: A heading", ["heading: While you're here", "story: A memory", "story: A fact"]))
        self.assertNotIn("clear", str(self.rows("personal", "personal", ("IUC overdue", "danger"))))
        self.assertEqual(self.show("work")["tabs"][0]["subtitle"], "Saturday 26 December · No tasks left")

    def test_greeting(self):
        self.assertEqual([overview._greeting(hour) for hour in (3, 8, 12, 19, 23)],
                         ["Still up?", "Good morning", "Good afternoon", "Good evening", "Still up?"])

    def test_both_inboxes_are_told_apart(self):
        Inbox(self.vault, "work").add("Work thing", TODAY)
        page = self.show("both")["tabs"][0]
        self.assertEqual([choice["name"] for choice in page["inboxes"]], ["personal", "work"])
        [row] = [row for row in page["rows"] if row.get("inbox") == "work"]
        self.assertEqual((row["tag"], row["task"]["plain"]), ("Work", "Work thing"))

    def test_reminders_from_a_closed_obsidian(self):
        facts = {"profile": "personal", "error": "Obsidian is closed.", "checked": "Sat 21:40", "briefing": {},
                 "reminders": [{"plain": "x", "html": "x", "level": "warning", "key": "k"}]}
        with mock.patch.object(obsidian, "load", return_value=facts):
            tab = next(tab for tab in overview.overview(self.vault, TODAY, 300)["tabs"] if tab["name"] == "reminders")
        self.assertEqual(tab["rows"][0], {"type": "note", "text": "Obsidian is closed. Last checked Sat 21:40."})
        self.assertIsNone(tab["rows"][1]["key"])

    def test_the_bar_only_covers_the_profile(self):
        Inbox(self.vault, "work").add("Work thing", TODAY)
        found = self.show("work", "personal", ("IUC overdue", "danger"))["bar"]
        self.assertEqual((found["items"], found["level"]), (["Today: Work thing"], "due"))
        self.assertNotIn("Today: Work thing", self.show("personal")["bar"]["items"])

    def test_today_from_both_inboxes_then_urgent(self):
        Inbox(self.vault, "work").add("Work thing", TODAY)
        found = self.bar(("IUC overdue", "danger"), ("Backup soon", "warning"))
        self.assertEqual(found["items"], ["Today: Same", "Today: Same", "Today: Work thing", "IUC overdue"])
        self.assertEqual((found["now"], found["count"], found["level"]), (True, 5, "danger"))
        self.assertEqual(found["summary"][-3:], ["Earlier: Old task", "IUC overdue", "Backup soon"])

    def test_falls_back_to_the_next_task(self):
        self.note.write_text(NOTE.replace("- [ ] Same\n", ""))
        found = self.bar(("Backup soon", "warning"))
        self.assertEqual((found["items"], found["now"], found["level"]), (["Earlier: Old task"], False, "warning"))
        self.note.write_text("## 2026-12-28 Monday\n\n- [ ] Later\n")
        found = self.bar()
        self.assertEqual((found["items"], found["now"], found["count"], found["level"]), (["Mon 28 Dec: Later"], False, 0, "idle"))
        self.note.write_text("# Inbox\n")
        self.assertEqual(self.bar()["items"], [])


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
        with self.assertRaises(ShardError):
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
        with self.assertRaises(ShardError):
            hooks.update(True)
        self.assertEqual(path.read_text(), "{ nope")


class AdapterTest(unittest.TestCase):
    def test_mac_terminals(self):
        with mock.patch.dict(os.environ, {"SHELL": "/bin/zsh"}):
            with mock.patch.object(macos, "KITTY_APPS", [Path("/")]):
                kitty = current("darwin").terminal_command("/w/my app", ["it's"])
            with mock.patch.object(macos, "KITTY_APPS", []):
                plain = current("darwin").terminal_command("/w/my app", ["it's"])
        self.assertEqual(kitty[:4], ["open", "-na", "kitty", "--args"])
        self.assertEqual(kitty[-1], "claude 'it'\"'\"'s'; exec /bin/zsh -l")
        self.assertEqual(plain[-1], "cd '/w/my app' && claude 'it'\"'\"'s'")

    def test_linux(self):
        with mock.patch.dict(os.environ, {"SHELL": "/bin/zsh"}):
            command = current("linux").terminal_command("/w/my app", ["hi"])
        self.assertEqual(command, ["kitty", "--single-instance", "--directory", "/w/my app", "/bin/zsh", "-lic",
                                   "claude hi; exec /bin/zsh -l"])
        with self.assertRaises(ShardError):
            current("linux").ask("Add:")

    def test_unknown_system_is_refused(self):
        with self.assertRaises(ShardError):
            current("win32")

    def test_core_knows_no_desktop(self):
        for path in Path(days.__file__).parent.glob("*.py"):
            self.assertNotRegex(path.read_text(), r"sys\.platform|adapters|from \.\.", path.name)

    def test_notification_url(self):
        self.assertEqual(swiftbar.urls("A & B", "Wants to use Bash")[1],
                         "swiftbar://notify?name=shard&title=A%20%26%20B&body=Wants%20to%20use%20Bash")


if __name__ == "__main__":
    unittest.main()

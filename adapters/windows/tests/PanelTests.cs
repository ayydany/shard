using System.IO;
using System.Text.Json;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Input;

namespace Shard.Tests;

public class PanelTests
{
    private static object Heading(string text) => new { type = "heading", text };

    private static object Item(string id, string[]? tags = null, bool done = false, object[]? children = null) =>
        new { id, done, text = id, plain = id, html = id, tags = tags ?? [], children = children ?? [] };

    private static object Task(object task, string inbox = "personal", string tag = "") => new { type = "task", inbox, tag, task };

    private static object Box(string name, int completed = 0, params string[] doneTags) =>
        new { name, label = char.ToUpper(name[0]) + name[1..], completed, doneTags };

    private static object Tab(string name, object[] rows, params object[] inboxes) =>
        new { name, kind = "list", label = name, title = name, subtitle = "", count = 1, empty = "Nothing", inboxes, rows };

    private static string Content(params object[] tabs) => JsonSerializer.Serialize(new
    {
        profile = new { choice = "launchpad", launchpad = "personal" }, tabs,
        bar = new { items = Array.Empty<string>(), summary = Array.Empty<string>(), count = 0, level = "idle", now = false },
    });

    /// <summary>Runs a test on a panel that is open off the side of the screen.</summary>
    private static void On(string content, Action<PanelView, FakeHelper> test, string? tab = null) => Ui.Run(() =>
    {
        var helper = new FakeHelper(content);
        var backend = new Backend(helper);
        var view = new PanelView(backend);
        var window = new Window { Content = view, Height = 600, Left = -2000, ShowInTaskbar = false, Width = 440, WindowStyle = WindowStyle.None };
        window.Show();
        try
        {
            _ = backend.Reload();
            if (tab != null)
            {
                view.OpenTab(tab);
            }
            Ui.Settle();
            test(view, helper);
        }
        finally
        {
            window.Close();
        }
    });

    private static void Press(UIElement element, Key key) =>
        element.RaiseEvent(new KeyEventArgs(Keyboard.PrimaryDevice, PresentationSource.FromVisual(element)!, 0, key) { RoutedEvent = Keyboard.KeyDownEvent });

    private static string[] Checks(PanelView view) =>
        [.. Ui.All<CheckBox>(view, "check").Select(System.Windows.Automation.AutomationProperties.GetName)];

    [Fact]
    public void AddsToTheChosenDayAndInbox() => On(Content(Tab("today", [], Box("personal"), Box("work"))), (view, helper) =>
    {
        var field = Ui.All<TextBox>(view, "field").Single();
        Assert.Empty(Ui.All<RadioButton>(view, "addDay"));
        field.Text = " -buy it's milk ";
        Ui.Settle();
        Ui.Click(view, "addDay", 1);
        Ui.Click(view, "addInbox", 1);
        Press(field, Key.Enter);
        Assert.Equal(["add --profile work --date tomorrow -- -buy it's milk"], helper.Calls);
        Assert.Equal("", field.Text);
        Press(field, Key.Enter);
        Assert.Single(helper.Calls);
    });

    [Fact]
    public void TicksUnticksAndOpensSubtasks() => On(
        Content(Tab("today", [Task(Item("a")), Task(Item("b", done: true)), Task(Item("c", children: [Item("c1")]))], Box("personal"))), (view, helper) =>
    {
        Ui.Click(view, "check");
        Ui.Click(view, "check", 1);
        Ui.Click(view, "expand");
        Assert.Equal(["a", "b", "c", "c1"], Checks(view));
        Ui.Click(view, "check", 3);
        Assert.Equal(["done --profile personal a", "undone --profile personal b", "done --profile personal c1"], helper.Calls);
    });

    [Fact]
    public void MovesDeletesAndUndoes() => On(Content(Tab("today", [Task(Item("a"))], Box("personal"))), (view, helper) =>
    {
        ContextMenu Menu() => Ui.All<Button>(view, "more").Single().ContextMenu!;
        Ui.Choose(Menu(), "Move to Tomorrow");
        Ui.Choose(Menu(), "Delete");
        Assert.Equal("Deleted “a”", Ui.All<TextBlock>(view, "undoText").Single().Text);
        Ui.Click(view, "undo");
        Assert.Equal(["move --profile personal a tomorrow", "delete --profile personal a", "undo tok1"], helper.Calls);
        Assert.Empty(Ui.All<Button>(view, "undo"));
    });

    [Fact]
    public void EditSurvivesARefresh() => On(Content(Tab("today", [Task(Item("a"))], Box("personal"))), (view, helper) =>
    {
        Ui.Choose(Ui.All<Button>(view, "more").Single().ContextMenu!, "Edit");
        Ui.All<TextBox>(view, "editField").Single().Text = "ab";
        view.OpenTab("today");
        Ui.Settle();
        var field = Ui.All<TextBox>(view, "editField").Single();
        Assert.Equal("ab", field.Text);
        Press(field, Key.Enter);
        Assert.Equal(["edit --profile personal -- a ab"], helper.Calls);
        Ui.Choose(Ui.All<Button>(view, "more").Single().ContextMenu!, "Edit");
        Assert.True(view.Escape());
        Assert.False(view.Escape());
        Assert.Single(helper.Calls);
    });

    [Fact]
    public void TagsFilterAndClear() => On(Content(Tab("today",
        [Heading("Today"), Task(Item("a", ["Home", "x"])), Task(Item("b", done: true)), Heading("Later"), Task(Item("c")),
            Heading("Last"), Task(Item("d", children: [Item("d1", ["home"])]))], Box("personal", 2, "x"))), (view, helper) =>
    {
        Ui.Click(view, "tag");
        Assert.Equal(["a", "d"], Checks(view));
        Assert.Empty(Ui.All<Button>(view, "clear"));
        Ui.Click(view, "showAll");
        Assert.Equal(4, Checks(view).Length);
        Ui.Click(view, "tag", 1);
        Ui.Click(view, "clear");
        Ui.Click(view, "pickedTag");
        Ui.Click(view, "clear");
        Assert.Equal(["clear --profile personal --tag x", "clear --profile personal"], helper.Calls);
    });

    [Fact]
    public void ClearAsksWhichInbox() => On(Content(Tab("today", [], Box("personal", 1), Box("work", 2))), (view, helper) =>
    {
        Ui.Click(view, "clear");
        Assert.Empty(helper.Calls);
        Ui.Choose(Ui.All<Button>(view, "clear").Single().ContextMenu!, "Work");
        Assert.Equal(["clear --profile work"], helper.Calls);
    });

    [Fact]
    public void RemindersSessionsAndLinks() => On(Content(Tab("today", [
        new { type = "note", text = "Obsidian is closed." },
        new { type = "reminder", key = "journal-1", level = "warning", html = "Write", journal = true },
        new { type = "reminder", key = (string?)null, level = "danger", html = "<b>Old</b> &amp; <a href=\"https://x\">x</a>", journal = false },
        new { type = "session", title = "Thing", next = "Merge it", links = new[] { new { label = "app#7", url = "https://x" } } },
        new { type = "story", icon = "view-history", html = "Remember" },
        new { type = "link", text = "Nothing yet", icon = "document-edit", action = "Show", tab = "work" }]), Tab("work", [], Box("work"))), (view, helper) =>
    {
        Assert.Empty(Ui.All<TextBox>(view, "field"));
        Assert.Single(Ui.All<Button>(view, "dismiss"));
        Ui.Click(view, "dismiss");
        Assert.Equal(["dismiss -- journal-1"], helper.Calls);
        Assert.Single(Ui.All<Button>(view, "link"));
        Ui.Click(view, "go");
        Assert.Equal("work", Ui.All<TextBlock>(view, "title").Single().Text);
    });

    [Fact]
    public void WritesInTheJournal() => On(Content(new
    {
        name = "journal", kind = "journal", label = "Journal", title = "What happened?", subtitle = "", count = 0, days = new object[]
        {
            new { date = "2026-12-26", label = "Today", url = "obsidian://x", paragraphs = Array.Empty<string>() },
            new { date = "2026-12-25", label = "Yesterday", url = (string?)null, paragraphs = new[] { "Ate cake" } },
        },
    }), (view, helper) =>
    {
        var editor = Ui.All<TextBox>(view, "editor").Single();
        editor.Text = "A day\r\n\r\nand more";
        Ui.Settle();
        Ui.Click(view, "save");
        Assert.Equal("", editor.Text);
        Ui.Click(view, "day", 1);
        Assert.Single(Ui.All<TextBlock>(view, "entry"));
        editor.Text = "Late";
        Ui.Settle();
        Ui.Click(view, "save");
        Assert.Equal(["journal --date 2026-12-26 -- A day\n\nand more", "journal --date 2026-12-25 -- Late"], helper.Calls);
    });

    [Fact]
    public void OffersAnUpdateOnTheFirstPage() => On(
        Content(Tab("today", []), Tab("work", [])).Replace("{\"profile\"", "{\"update\":\"v9.0.0\",\"profile\""), (view, helper) =>
    {
        view.OpenTab("work");
        Ui.Settle();
        Assert.Empty(Ui.All<Button>(view, "update"));
        view.OpenTab("today");
        Ui.Settle();
        Assert.Equal("Shard v9.0.0 is out", Ui.All<TextBlock>(view, "updateText").Single().Text);
        Ui.Click(view, "update");
        Assert.Equal(["update"], helper.Calls);
        Assert.False(Ui.All<Button>(view, "update").Single().IsEnabled);
    });

    [Fact]
    public void ChoosesAProfile() => On(Content(Tab("today", [])), (view, helper) =>
    {
        Ui.Choose(Ui.All<Button>(view, "profile").Single().ContextMenu!, "Work");
        Assert.Equal(["profile work"], helper.Calls);
    });

    [Fact]
    public void AlarmsReadAndDescribe()
    {
        var helper = new FakeHelper("") { Alarms = """[{"inbox":"work","id":"x","title":"Task for 15:30","text":"Fish & <chips>"}]""" };
        Ui.Run(() =>
        {
            var alarm = new Backend(helper).TakeAlarms().Result.Single();
            var xml = Alarms.Describe(alarm).GetXml();
            Assert.Contains("<text>Task for 15:30</text>", xml);
            Assert.Contains("Fish &amp; &lt;chips&gt;", xml);
            Assert.Contains("arguments=\"snooze\"", xml);
        });
    }

    /// <summary>Shows a real notification, so this only runs where SHARD_TOAST is set.</summary>
    [Fact]
    public void AlarmReachesWindows()
    {
        if (Environment.GetEnvironmentVariable("SHARD_TOAST") is not { Length: > 0 })
        {
            return;
        }
        const string name = "ayydany.Shard.Tests";
        var helper = new FakeHelper("") { Alarms = """[{"inbox":"work","id":"x","title":"Task for 15:30","text":"Fish"}]""" };
        var backend = new Backend(helper);
        Ui.Run(() => _ = new Alarms(backend, name).Look());
        var history = Windows.UI.Notifications.ToastNotificationManager.History;
        Assert.True(SpinWait.SpinUntil(() => history.GetHistory(name).Count == 1 || backend.Error != "", 5000));
        Ui.Settle();
        Assert.Equal("", backend.Error);
        history.Clear(name);
    }

    [Fact]
    public void TrayTipFits()
    {
        Assert.Equal("Nothing needs you right now", Tray.Tip([]));
        Assert.Equal("a\nb", Tray.Tip(["a", "b"]));
        Assert.Equal(127, Tray.Tip([new string('x', 300)]).Length);
        Assert.True(Tray.Tip([.. Enumerable.Repeat(new string('x', 50), 9)]).Length <= 127);
    }

    /// <summary>What the real helper says about a small vault, as pictures.</summary>
    [Fact]
    public void Pictures()
    {
        if (Environment.GetEnvironmentVariable("SHARD_LIST") is not { Length: > 0 } list)
        {
            return;
        }
        var content = File.ReadAllText(list);
        foreach (var (name, theme) in new[] { ("light", ThemeMode.Light), ("dark", ThemeMode.Dark) })
        {
            Ui.Run(() => Application.Current.ThemeMode = theme);
            On(content, (view, _) => Ui.Picture(view, name + "-today"));
            On(content, (view, _) =>
            {
                Ui.Click(view, "tag");
                Ui.All<TextBox>(view, "field").Single().Text = "Something new";
                Ui.Picture(view, name + "-tag");
            }, "personal");
            On(content, (view, _) => Ui.Picture(view, name + "-journal"), "journal");
        }
        Ui.Run(() => Application.Current.ThemeMode = ThemeMode.Light);
    }
}

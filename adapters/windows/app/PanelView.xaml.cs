using System.Globalization;
using System.Windows;
using System.Windows.Automation;
using System.Windows.Controls;
using System.Windows.Controls.Primitives;
using System.Windows.Input;
using System.Windows.Media;

namespace Shard;

/// <summary>Draws what the helper says there is: tabs by kind, and rows by type.</summary>
public partial class PanelView : UserControl
{
    private readonly Backend backend;
    private string openTab = "today";
    private string day = "today";
    private string inbox = "";
    private string pickedTag = "";
    private string journalDate = "";
    private readonly HashSet<string> openTasks = [];
    // The one task being edited, and its text so far. It survives a refresh.
    private (string Id, string Text)? editing;

    public PanelView(Backend backend)
    {
        this.backend = backend;
        InitializeComponent();
        Id(Field, "field");
        Id(Editor, "editor");
        Id(Heading, "title");
        Field.TextChanged += (_, _) => DrawAdd();
        Field.KeyDown += (_, e) =>
        {
            if (e.Key == Key.Enter)
            {
                _ = Add();
            }
        };
        Editor.TextChanged += (_, _) => DrawJournal();
        Editor.PreviewKeyDown += (_, e) =>
        {
            if (e.Key == Key.Enter && Keyboard.Modifiers == ModifierKeys.Control)
            {
                e.Handled = true;
                _ = Save();
            }
        };
        backend.Changed += Draw;
        Draw();
    }

    private Tab? Current => backend.Content?.Tabs.FirstOrDefault(tab => tab.Name == openTab) ?? backend.Content?.Tabs.FirstOrDefault();

    private Inbox[] Inboxes => Current?.Inboxes ?? [];

    /// <summary>A picked tag only counts on a page that has it, so clearing the last
    /// one shows everything again.</summary>
    private string ShownTag => pickedTag != "" && (Current?.Rows ?? []).Any(row => row.Task?.Has(pickedTag) == true) ? pickedTag : "";

    public void FocusField()
    {
        if (Current?.Kind == "journal")
        {
            Editor.Focus();
        }
        else
        {
            Field.Focus();
        }
    }

    /// <summary>Returns whether there was something to leave before the panel itself.</summary>
    public bool Escape()
    {
        if (editing is null && Field.Text == "")
        {
            return false;
        }
        editing = null;
        Field.Clear();
        Draw();
        return true;
    }

    public void OpenTab(string name)
    {
        openTab = name;
        Draw();
        ListPlace.ScrollToTop();
        FocusField();
    }

    private void Draw()
    {
        var journal = Current?.Kind == "journal";
        DrawSidebar();
        DrawHeader();
        Show(ErrorText, backend.Error != "");
        ErrorText.Text = backend.Error;
        DrawAdd();
        DrawFilter();
        Show(ListPlace, !journal);
        Show(JournalPlace, journal);
        if (journal)
        {
            DrawJournal();
        }
        else
        {
            DrawRows();
        }
        DrawUpdate();
        DrawUndo();
    }

    // --- Sidebar and header ---

    private void DrawSidebar()
    {
        Sidebar.Children.Clear();
        foreach (var tab in backend.Content?.Tabs ?? [])
        {
            var button = IconButton("tab", TabIcon(tab.Name), tab.Label, () => OpenTab(tab.Name));
            button.Height = 40;
            button.Margin = new(0, 0, 0, 4);
            button.HorizontalAlignment = HorizontalAlignment.Stretch;
            if (tab.Name == Current?.Name)
            {
                button.SetResourceReference(BackgroundProperty, "SubtleFillColorSecondaryBrush");
                button.SetResourceReference(ForegroundProperty, "AccentTextFillColorPrimaryBrush");
            }
            var place = new Grid();
            place.Children.Add(button);
            if (tab.Count > 0)
            {
                place.Children.Add(Badge(tab.Count));
            }
            Sidebar.Children.Add(place);
        }
        var profile = backend.Content?.Profile;
        ProfilePlace.Content = profile is null ? null : WithMenu(IconButton("profile", "\uE77B", "What this PC shows"),
        [
            ProfileChoice($"Like Launchpad ({profile.Launchpad})", "launchpad", profile.Choice),
            ProfileChoice("Personal", "personal", profile.Choice),
            ProfileChoice("Work", "work", profile.Choice),
            ProfileChoice("Both", "both", profile.Choice),
        ]);
    }

    private MenuItem ProfileChoice(string label, string name, string chosen)
    {
        var item = Item(label, () => backend.ChooseProfile(name));
        item.IsChecked = name == chosen;
        return item;
    }

    private static Border Badge(int count)
    {
        var text = new TextBlock { FontSize = 10, FontWeight = FontWeights.SemiBold, HorizontalAlignment = HorizontalAlignment.Center, Text = count.ToString() };
        text.SetResourceReference(TextBlock.ForegroundProperty, "AccentButtonForeground");
        var badge = new Border
        {
            Child = text, CornerRadius = new(8), Height = 16, HorizontalAlignment = HorizontalAlignment.Right, IsHitTestVisible = false,
            MinWidth = 16, Padding = new(4, 0, 4, 0), VerticalAlignment = VerticalAlignment.Top,
        };
        badge.SetResourceReference(Border.BackgroundProperty, "AccentFillColorDefaultBrush");
        return badge;
    }

    private void DrawHeader()
    {
        Heading.Text = Current?.Title ?? "Shard";
        Subheading.Text = Current?.Subtitle ?? "";
        HeaderButtons.Children.Clear();
        var clearable = Inboxes.Where(box => ShownTag == "" ? box.Completed > 0 : box.DoneTags.Contains(ShownTag.ToLowerInvariant())).ToArray();
        if (clearable.Length > 0)
        {
            var tag = ShownTag;
            var label = new StackPanel { Orientation = Orientation.Horizontal };
            label.Children.Add(Glyph("\uEA99"));
            label.Children.Add(new TextBlock { Margin = new(8, 0, 0, 0), Text = "Clear done" });
            var clear = new Button { Content = label };
            Id(clear, "clear");
            AutomationProperties.SetName(clear, "Clear done");
            clear.ToolTip = tag == "" ? "Remove completed tasks, on every day" : $"Remove completed tasks with #{tag}, on every day";
            // Undo covers one inbox, so with two of them it asks which.
            if (clearable.Length == 1)
            {
                clear.Click += (_, _) => _ = backend.Clear(clearable[0].Name, tag);
            }
            else
            {
                WithMenu(clear, clearable.Select(box => Item(box.Label, () => backend.Clear(box.Name, tag))));
            }
            HeaderButtons.Children.Add(clear);
        }
        if (Current?.Url is { Length: > 0 } url)
        {
            var open = IconButton("open", "\uE8A7", "Open in Obsidian", () => Backend.Open(url));
            open.Margin = new(4, 0, 0, 0);
            HeaderButtons.Children.Add(open);
        }
    }

    // --- Adding a task ---

    private string Target => Inboxes.FirstOrDefault(box => box.Name == inbox)?.Name ?? Inboxes.FirstOrDefault()?.Name ?? "";

    private void DrawAdd()
    {
        Show(AddPlace, Inboxes.Length > 0);
        Show(FieldHint, Field.Text == "");
        // The day, and the inbox when there are two, are asked only once there is
        // something to add.
        var filled = Field.Text.Trim() != "";
        Show(AddChoices, filled);
        AddChoices.Children.Clear();
        if (!filled)
        {
            return;
        }
        foreach (var name in new[] { "Today", "Tomorrow", "Monday" })
        {
            AddChoices.Children.Add(Choice("addDay", name, day == name.ToLowerInvariant(), () => SetDay(name.ToLowerInvariant())));
        }
        var other = day.Contains('-');
        var date = Choice("addOther", other ? ShortDate(day) : "Other…", other, () => { });
        date.Click += (_, _) => PickDay(date, SetDay);
        AddChoices.Children.Add(date);
        if (Inboxes.Length > 1)
        {
            foreach (var box in Inboxes)
            {
                AddChoices.Children.Add(Choice("addInbox", box.Label, Target == box.Name, () =>
                {
                    inbox = box.Name;
                    DrawAdd();
                    Field.Focus();
                }));
            }
        }
        var add = new Button { Content = "Add", Margin = new(0, 0, 0, 4) };
        add.SetResourceReference(StyleProperty, "AccentButtonStyle");
        add.Click += (_, _) => _ = Add();
        AddChoices.Children.Add(Id(add, "add"));
    }

    private void SetDay(string name)
    {
        day = name;
        DrawAdd();
        Field.Focus();
    }

    private async Task Add()
    {
        var text = Field.Text.Trim();
        if (text != "" && Target != "" && await backend.Add(Target, text, day))
        {
            day = "today";
            // The new task might not have the tag, and would seem to be lost.
            pickedTag = "";
            Field.Clear();
            Draw();
        }
    }

    private static string ShortDate(string iso) =>
        DateTime.ParseExact(iso, "yyyy-MM-dd", CultureInfo.InvariantCulture).ToString("d MMM", CultureInfo.InvariantCulture);

    private static void PickDay(UIElement near, Action<string> chosen)
    {
        var calendar = Id(new System.Windows.Controls.Calendar { DisplayDateStart = DateTime.Today }, "calendar");
        var popup = new Popup { AllowsTransparency = true, Child = calendar, PlacementTarget = near, StaysOpen = false };
        calendar.SelectedDatesChanged += (_, _) =>
        {
            // The calendar keeps the mouse, so the next click would be lost.
            Mouse.Capture(null);
            popup.IsOpen = false;
            chosen(calendar.SelectedDate!.Value.ToString("yyyy-MM-dd", CultureInfo.InvariantCulture));
        };
        popup.IsOpen = true;
    }

    // --- Rows ---

    private void DrawFilter()
    {
        FilterPlace.Children.Clear();
        Show(FilterPlace, ShownTag != "");
        if (ShownTag == "")
        {
            return;
        }
        var all = new Button { Content = "Show all" };
        all.Click += (_, _) => Pick("");
        DockPanel.SetDock(all, Dock.Right);
        FilterPlace.Children.Add(Id(all, "showAll"));
        var only = Quiet(new TextBlock { Margin = new(0, 0, 6, 0), Text = "Only", VerticalAlignment = VerticalAlignment.Center });
        FilterPlace.Children.Add(only);
        var chip = TagChip(ShownTag, "pickedTag", () => Pick(""));
        chip.HorizontalAlignment = HorizontalAlignment.Left;
        FilterPlace.Children.Add(chip);
    }

    private void Pick(string tag)
    {
        pickedTag = tag;
        Draw();
    }

    private void DrawRows()
    {
        List.Children.Clear();
        var rows = Current?.Rows ?? [];
        if (ShownTag != "")
        {
            // A heading stays while there is still a task under it.
            var kept = rows.Where(row => row.Type == "heading" || row.Task?.Has(ShownTag) == true).ToArray();
            rows = [.. kept.Where((row, i) => row.Type == "task" || i + 1 < kept.Length && kept[i + 1].Type == "task")];
        }
        // Rows between two headings share one card.
        StackPanel? card = null;
        foreach (var row in rows)
        {
            if (row.Type is "heading" or "note" or "clear")
            {
                card = null;
                List.Children.Add(Loose(row));
                continue;
            }
            if (card is null)
            {
                card = new StackPanel();
                var around = new Border { Child = card, CornerRadius = new(8), Padding = new(6, 4, 6, 4) };
                around.SetResourceReference(Border.BackgroundProperty, "CardBackgroundFillColorDefaultBrush");
                List.Children.Add(around);
            }
            if (row.Type == "task")
            {
                AddTask(card, row, row.Task!, 0);
            }
            else
            {
                card.Children.Add(InCard(row));
            }
        }
        if (rows.Length == 0 && Current?.Empty is { Length: > 0 } empty)
        {
            List.Children.Add(Quiet(new TextBlock { HorizontalAlignment = HorizontalAlignment.Center, Margin = new(0, 80, 0, 0), Text = empty }));
        }
    }

    private static TextBlock Loose(Row row) => row.Type switch
    {
        "heading" => Quiet(new TextBlock { FontSize = 12, FontWeight = FontWeights.SemiBold, Margin = new(4, 12, 0, 6), Text = row.Text }),
        "note" => Id(Quiet(new TextBlock { Margin = new(4, 8, 0, 8), Text = row.Text, TextWrapping = TextWrapping.Wrap }), "note"),
        _ => Id(new TextBlock
        {
            FontSize = 16, HorizontalAlignment = HorizontalAlignment.Center, Margin = new(0, 32, 0, 32), Text = row.Text,
            TextAlignment = TextAlignment.Center, TextWrapping = TextWrapping.Wrap,
        }, "clearText"),
    };

    private FrameworkElement InCard(Row row)
    {
        var line = new DockPanel { Margin = new(6, 4, 2, 4), MinHeight = 28 };
        void Right(UIElement element)
        {
            DockPanel.SetDock(element, Dock.Right);
            line.Children.Add(element);
        }
        void Left(string glyph, string? brush = null)
        {
            var icon = Glyph(glyph);
            icon.Margin = new(0, 2, 10, 0);
            icon.VerticalAlignment = row.Type == "link" ? VerticalAlignment.Center : VerticalAlignment.Top;
            if (brush != null)
            {
                icon.SetResourceReference(TextBlock.ForegroundProperty, brush);
            }
            line.Children.Add(icon);
        }
        switch (row.Type)
        {
            case "link":
                Right(Id(TextButton(row.Action!, () => OpenTab(row.Tab!)), "go"));
                Left(RowIcon(row.Icon));
                line.Children.Add(new TextBlock { Text = row.Text, TextTrimming = TextTrimming.CharacterEllipsis, VerticalAlignment = VerticalAlignment.Center });
                break;
            case "reminder":
                if (row.Key is { Length: > 0 } key)
                {
                    Right(IconButton("dismiss", "\uE711", "Dismiss", () => backend.Dismiss(key)));
                }
                if (row.Journal)
                {
                    Right(Id(TextButton("Write", () => OpenTab("journal")), "write"));
                }
                Left(row.Level == "info" ? "\uE946" : "\uE7BA",
                    row.Level switch { "danger" => "SystemFillColorCriticalBrush", "warning" => "SystemFillColorCautionBrush", _ => null });
                line.Children.Add(Text(row.Html!));
                break;
            case "session":
                var session = new StackPanel();
                session.Children.Add(new TextBlock { FontWeight = FontWeights.SemiBold, Text = row.Title, TextWrapping = TextWrapping.Wrap });
                if (row.Next is { Length: > 0 })
                {
                    session.Children.Add(Quiet(new TextBlock { Text = row.Next, TextWrapping = TextWrapping.Wrap }));
                }
                var links = new WrapPanel { Margin = new(0, 4, 0, 0) };
                foreach (var link in row.Links ?? [])
                {
                    var open = TextButton(link.Label, () => Backend.Open(link.Url));
                    open.Margin = new(0, 0, 4, 4);
                    links.Children.Add(Id(open, "link"));
                }
                session.Children.Add(links);
                line.Children.Add(session);
                break;
            default:
                Left(RowIcon(row.Icon));
                line.Children.Add(Text(row.Html ?? ""));
                break;
        }
        return line;
    }

    private void AddTask(Panel card, Row row, TaskItem task, int depth)
    {
        card.Children.Add(TaskRow(row, task, depth));
        if (openTasks.Contains(task.Id))
        {
            foreach (var child in task.Children)
            {
                AddTask(card, row, child, depth + 1);
            }
        }
    }

    private Grid TaskRow(Row row, TaskItem task, int depth)
    {
        var box = row.Inbox!;
        var line = new Grid { Background = Brushes.Transparent, Margin = new(6 + depth * 20, 2, 2, 2) };
        line.ColumnDefinitions.Add(new() { Width = GridLength.Auto });
        line.ColumnDefinitions.Add(new());
        line.ColumnDefinitions.Add(new() { Width = GridLength.Auto });

        var check = Id(new CheckBox { IsChecked = task.Done, Margin = new(0, 2, 4, 0), MinWidth = 0, VerticalAlignment = VerticalAlignment.Top }, "check");
        AutomationProperties.SetName(check, task.Plain);
        check.Click += (_, _) => _ = backend.SetDone(box, task.Id, check.IsChecked == true);
        line.Children.Add(check);

        var middle = new StackPanel { Margin = new(0, 7, 4, 5) };
        Grid.SetColumn(middle, 1);
        line.Children.Add(middle);
        if (editing is { } edit && edit.Id == task.Id)
        {
            middle.Margin = new(0);
            middle.Children.Add(EditField(box, task, edit.Text));
            return line;
        }
        var text = Text(task.Html);
        if (task.Done)
        {
            middle.Opacity = 0.6;
            text.TextDecorations = TextDecorations.Strikethrough;
        }
        text.MouseLeftButtonDown += (_, e) =>
        {
            if (e.ClickCount == 2)
            {
                StartEdit(task);
            }
        };
        middle.Children.Add(text);
        if (task.Tags.Length > 0)
        {
            var tags = new WrapPanel { Margin = new(0, 4, 0, 0) };
            foreach (var tag in task.Tags)
            {
                tags.Children.Add(TagChip(tag, "tag", () => Pick(tag.ToLowerInvariant())));
            }
            middle.Children.Add(tags);
        }

        var right = new StackPanel { Orientation = Orientation.Horizontal, VerticalAlignment = VerticalAlignment.Top };
        Grid.SetColumn(right, 2);
        line.Children.Add(right);
        if (depth == 0 && row.Tag is { Length: > 0 })
        {
            right.Children.Add(Quiet(new TextBlock { Margin = new(4, 0, 4, 0), Text = row.Tag, VerticalAlignment = VerticalAlignment.Center }));
        }
        if (task.Children.Length > 0)
        {
            var count = $"{task.Children.Count(child => child.Done)}/{task.Children.Length}";
            right.Children.Add(Id(TextButton(count, () =>
            {
                if (!openTasks.Remove(task.Id))
                {
                    openTasks.Add(task.Id);
                }
                DrawRows();
            }), "expand"));
        }
        var more = IconButton("more", "\uE712", "Task actions");
        WithMenu(more, TaskMenu(box, task, depth, more));
        // It keeps its space, so text does not rewrap under the pointer.
        more.Opacity = 0;
        line.MouseEnter += (_, _) => more.Opacity = 1;
        line.MouseLeave += (_, _) => more.Opacity = more.IsKeyboardFocused ? 1 : 0;
        more.GotKeyboardFocus += (_, _) => more.Opacity = 1;
        more.LostKeyboardFocus += (_, _) => more.Opacity = line.IsMouseOver ? 1 : 0;
        line.ContextMenu = more.ContextMenu;
        right.Children.Add(more);
        return line;
    }

    private IEnumerable<Control> TaskMenu(string box, TaskItem task, int depth, UIElement near)
    {
        yield return Item("Edit", () => StartEdit(task));
        yield return new Separator();
        if (depth == 0)
        {
            foreach (var name in new[] { "Today", "Tomorrow", "Monday" })
            {
                yield return Item($"Move to {name}", () => backend.Move(box, task.Id, name.ToLowerInvariant()));
            }
            yield return Item("Move to a date…", () => PickDay(near, date => _ = backend.Move(box, task.Id, date)));
            yield return new Separator();
        }
        yield return Item(task.Children.Length > 0 ? "Delete with subtasks" : "Delete", () => backend.Delete(box, task));
    }

    private void StartEdit(TaskItem task)
    {
        editing = (task.Id, task.Text);
        DrawRows();
    }

    private TextBox EditField(string box, TaskItem task, string text)
    {
        var field = Id(new TextBox { Text = text }, "editField");
        field.TextChanged += (_, _) => editing = (task.Id, field.Text);
        field.KeyDown += (_, e) =>
        {
            if (e.Key != Key.Enter)
            {
                return;
            }
            var typed = field.Text.Trim();
            editing = null;
            DrawRows();
            if (typed != "" && typed != task.Text)
            {
                _ = backend.Edit(box, task.Id, typed);
            }
        };
        field.Loaded += (_, _) =>
        {
            field.Focus();
            field.CaretIndex = field.Text.Length;
        };
        return field;
    }

    // --- Journal ---

    private Day? Written => Current?.Days?.FirstOrDefault(one => one.Date == journalDate) ?? Current?.Days?.FirstOrDefault();

    private void DrawJournal()
    {
        if (Written is not { } written)
        {
            return;
        }
        Days.Children.Clear();
        foreach (var one in Current!.Days!)
        {
            Days.Children.Add(Choice("day", one.Paragraphs.Length > 0 ? one.Label + " ✓" : one.Label, one == written, () =>
            {
                journalDate = one.Date;
                DrawJournal();
                Editor.Focus();
            }));
        }
        JournalButtons.Children.Clear();
        var save = new Button { Content = "Add to the journal", IsEnabled = Editor.Text.Trim() != "", ToolTip = "Ctrl+Enter" };
        save.SetResourceReference(StyleProperty, "AccentButtonStyle");
        save.Click += (_, _) => _ = Save();
        DockPanel.SetDock(save, Dock.Right);
        JournalButtons.Children.Add(Id(save, "save"));
        if (written.Url is { Length: > 0 } url)
        {
            JournalButtons.Children.Add(TextButton("Open in Obsidian", () => Backend.Open(url)));
        }
        Entry.Children.Clear();
        foreach (var paragraph in written.Paragraphs)
        {
            var text = Text(paragraph);
            text.Margin = new(0, 0, 0, 10);
            Entry.Children.Add(Id(text, "entry"));
        }
        if (written.Paragraphs.Length == 0)
        {
            Entry.Children.Add(Quiet(new TextBlock { Text = "Nothing written for this day yet" }));
        }
    }

    private async Task Save()
    {
        if (Written is { } written && Editor.Text.Trim() != ""
            && await backend.WriteJournal(written.Date, Editor.Text.ReplaceLineEndings("\n")))
        {
            Editor.Clear();
        }
    }

    // --- Update and undo ---

    private void DrawUpdate()
    {
        UpdatePlace.Children.Clear();
        // Only on the first page, so it is not in the way everywhere.
        var version = Current == backend.Content?.Tabs.FirstOrDefault() ? backend.Content?.Update ?? "" : "";
        Show(UpdatePlace, version != "");
        if (version == "")
        {
            return;
        }
        var update = new Button { Content = "Update", IsEnabled = !backend.Updating, ToolTip = "Shard restarts at the end" };
        update.Click += (_, _) => _ = backend.Update();
        DockPanel.SetDock(update, Dock.Right);
        UpdatePlace.Children.Add(Id(update, "update"));
        UpdatePlace.Children.Add(Id(new TextBlock
        {
            Text = backend.Updating ? $"Updating to {version}…" : $"Shard {version} is out", VerticalAlignment = VerticalAlignment.Center,
        }, "updateText"));
    }

    private void DrawUndo()
    {
        UndoPlace.Children.Clear();
        Show(UndoPlace, backend.UndoToken != "");
        if (backend.UndoToken == "")
        {
            return;
        }
        var undo = new Button { Content = "Undo" };
        undo.Click += (_, _) => _ = backend.Undo();
        DockPanel.SetDock(undo, Dock.Right);
        UndoPlace.Children.Add(Id(undo, "undo"));
        UndoPlace.Children.Add(Id(new TextBlock
        {
            Text = backend.UndoText, TextTrimming = TextTrimming.CharacterEllipsis, VerticalAlignment = VerticalAlignment.Center,
        }, "undoText"));
    }

    // --- Small parts ---

    private static T Id<T>(T element, string id) where T : DependencyObject
    {
        AutomationProperties.SetAutomationId(element, id);
        return element;
    }

    private static void Show(UIElement element, bool visible) => element.Visibility = visible ? Visibility.Visible : Visibility.Collapsed;

    private static TextBlock Quiet(TextBlock text)
    {
        text.SetResourceReference(TextBlock.ForegroundProperty, "TextFillColorSecondaryBrush");
        return text;
    }

    private static TextBlock Text(string html)
    {
        var text = new TextBlock { TextWrapping = TextWrapping.Wrap };
        text.Inlines.AddRange(Markup.Read(html));
        return text;
    }

    private static TextBlock Glyph(string glyph)
    {
        var icon = new TextBlock { FontSize = 16, Text = glyph, VerticalAlignment = VerticalAlignment.Center };
        icon.SetResourceReference(TextBlock.FontFamilyProperty, "SymbolThemeFontFamily");
        return icon;
    }

    private static Button IconButton(string id, string glyph, string name, Action? action = null)
    {
        var button = TextButton(Glyph(glyph), action ?? (() => { }));
        button.Padding = new(8, 6, 8, 6);
        button.ToolTip = name;
        AutomationProperties.SetName(button, name);
        return Id(button, id);
    }

    /// <summary>A button without a box around it until someone points at it.</summary>
    private static Button TextButton(object content, Action action)
    {
        var button = new Button { Background = Brushes.Transparent, BorderBrush = Brushes.Transparent, Content = content, Padding = new(8, 4, 8, 4) };
        button.Click += (_, _) => action();
        return button;
    }

    private static RadioButton Choice(string id, string label, bool chosen, Action action)
    {
        var choice = new RadioButton { Content = label, IsChecked = chosen, Margin = new(0, 0, 4, 4), Padding = new(10, 4, 10, 4) };
        choice.SetResourceReference(StyleProperty, typeof(ToggleButton));
        choice.Click += (_, _) => action();
        return Id(choice, id);
    }

    private static Button TagChip(string tag, string id, Action action)
    {
        var chip = TextButton("#" + tag, action);
        chip.FontSize = 12;
        chip.Margin = new(0, 0, 4, 0);
        chip.MinHeight = 0;
        chip.Padding = new(8, 1, 8, 2);
        chip.SetResourceReference(BackgroundProperty, "SystemFillColorAttentionBackgroundBrush");
        return Id(chip, id);
    }

    private static MenuItem Item(string label, Action action)
    {
        var item = new MenuItem { Header = label };
        item.Click += (_, _) => action();
        return item;
    }

    private static MenuItem Item(string label, Func<Task> action) => Item(label, () => { _ = action(); });

    /// <summary>Opens a menu under a button.</summary>
    private static Button WithMenu(Button button, IEnumerable<Control> items)
    {
        var menu = new ContextMenu();
        foreach (var item in items)
        {
            menu.Items.Add(item);
        }
        button.ContextMenu = menu;
        button.Click += (_, _) =>
        {
            menu.Placement = PlacementMode.Bottom;
            menu.PlacementTarget = button;
            menu.IsOpen = true;
        };
        return button;
    }

    private static string TabIcon(string name) => name switch
    {
        "today" => "\uE706",
        "reminders" => "\uEA8F",
        "journal" => "\uE70F",
        "sessions" => "\uE8BD",
        "work" => "\uE821",
        _ => "\uE73A",
    };

    // The helper names icons as Linux desktops do.
    private static string RowIcon(string? name) => name switch
    {
        "checkmark" => "\uE73E",
        "document-edit" => "\uE70F",
        "view-calendar-day" => "\uE787",
        "dialog-messages" => "\uE8BD",
        "view-history" => "\uE81C",
        "starred-symbolic" => "\uE734",
        _ => "\uE946",
    };
}

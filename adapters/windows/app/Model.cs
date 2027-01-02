using System.Text.Json;

namespace Shard;

// What `shard list` prints. The helper decides what there is to show, and core/overview.go
// says what each kind of tab and type of row has.

public record Shown(Profile Profile, Tab[] Tabs, Bar Bar, string? Update)
{
    private static readonly JsonSerializerOptions Options = new(JsonSerializerDefaults.Web);

    public static T Parse<T>(string json) => JsonSerializer.Deserialize<T>(json, Options)!;
}

public record Profile(string Choice, string Launchpad);

public record Bar(string[] Items, string[] Summary, int Count, string Level, bool Now);

public record Tab(string Name, string Kind, string Label, string Title, string Subtitle, int Count, string? Url, string? Empty,
    Inbox[]? Inboxes, Row[]? Rows, Day[]? Days);

public record Inbox(string Name, string Label, int Completed, string[] DoneTags);

public record Row(string Type, string? Text, string? Html, string? Icon, string? Action, string? Tab, string? Inbox, string? Tag,
    string? Level, string? Key, bool Journal, string? Title, string? Next, Link[]? Links, TaskItem? Task);

public record Link(string Label, string Url);

public record Day(string Date, string Label, string? Url, string[] Paragraphs);

public record TaskItem(string Id, bool Done, string Text, string Plain, string Html, string[] Tags, TaskItem[] Children)
{
    /// <summary>Like Obsidian, this does not tell #Home from #home.</summary>
    public bool Has(string tag) =>
        Tags.Contains(tag, StringComparer.OrdinalIgnoreCase) || Children.Any(child => child.Has(tag));
}

/// <summary>A task whose time has come, from `shard alarms --as json`.</summary>
public record Alarm(string Inbox, string Id, string Title, string Text);
